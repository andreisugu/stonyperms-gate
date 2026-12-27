package manager

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// DefaultPublicPasteURL is the default zero-knowledge E2E-encrypted ephemeral paste relay origin.
	DefaultPublicPasteURL = "https://paste.stonyperms.192015145.xyz"

	// PasteApplyPrefix identifies E2E-encrypted apply codes fetched from standalone.web_paste_url.
	PasteApplyPrefix = "p1_"

	// MaxPasteCiphertextBytes is the maximum SP1E envelope size allowed on the wire (1 MiB).
	MaxPasteCiphertextBytes = 1 << 20
	// MaxPasteSessionJSONBytes is the maximum decompressed JSON size for session views (4 MiB).
	MaxPasteSessionJSONBytes = 4 << 20
	// MaxPasteApplyJSONBytes is the maximum decompressed JSON size for editor-apply blobs (1 MiB).
	MaxPasteApplyJSONBytes = 1 << 20

	// MinPasteEnvelopeBytes is the smallest valid SP1E envelope: 6-byte header + 12-byte nonce + 1-byte ciphertext + 16-byte GCM tag.
	MinPasteEnvelopeBytes = 35

	// PasteMagic is the 4-byte ASCII protocol identifier for SP1E envelopes.
	PasteMagic = "SP1E"
	// PasteVersion is the supported SP1E envelope format version.
	PasteVersion byte = 1

	// PastePurposeEditorSession identifies encrypted EditorSessionData payloads.
	PastePurposeEditorSession byte = 0x01
	// PastePurposeEditorApply identifies encrypted EditorSavePayload payloads.
	PastePurposeEditorApply byte = 0x02
	// PastePurposeTreeSession identifies encrypted TreeSessionData payloads.
	PastePurposeTreeSession byte = 0x03
	// PastePurposeVerboseSession identifies encrypted VerboseSessionData payloads.
	PastePurposeVerboseSession byte = 0x04

	pasteHeaderLen              = 6
	pasteNonceLen               = 12
	pasteKeyLen                 = 32
	pasteTagLen                 = 16
	pasteRelayTimeout           = 8 * time.Second
	maxPasteUploadResponseBytes = 64 << 10
)

var (
	// ErrPasteRelayDisabled is returned when attempting to use the paste relay while it is disabled.
	ErrPasteRelayDisabled = errors.New("paste relay is disabled")
	// ErrPasteNotFound is returned when a paste ID does not exist or has expired (HTTP 404).
	ErrPasteNotFound = errors.New("paste not found or expired")
	// ErrPasteRelayError is returned when the upstream paste relay fails due to transport, redirect, or non-2xx/404 status.
	ErrPasteRelayError = errors.New("paste relay error")

	pasteIDPattern        = regexp.MustCompile(`^[A-Za-z0-9_-]{8,32}$`)
	pasteKeyPattern       = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	pasteApplyCodePattern = regexp.MustCompile(`^p1_([A-Za-z0-9_-]{8,32})\.([A-Za-z0-9_-]{43})$`)
)

func isValidPastePurpose(purpose byte) bool {
	switch purpose {
	case PastePurposeEditorSession, PastePurposeEditorApply, PastePurposeTreeSession, PastePurposeVerboseSession:
		return true
	default:
		return false
	}
}

func maxJSONForPurpose(purpose byte) int {
	if purpose == PastePurposeEditorApply {
		return MaxPasteApplyJSONBytes
	}
	return MaxPasteSessionJSONBytes
}

// DecodePasteKey strictly decodes a 43-character unpadded base64url string into a 32-byte AES-256 key.
func DecodePasteKey(keyB64 string) ([]byte, error) {
	if !pasteKeyPattern.MatchString(keyB64) {
		return nil, errors.New("paste key must be 43 unpadded base64url characters")
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("invalid paste key encoding: %w", err)
	}
	if len(key) != pasteKeyLen {
		return nil, fmt.Errorf("paste key must decode to %d bytes, got %d", pasteKeyLen, len(key))
	}
	return key, nil
}

// GeneratePasteKey creates a cryptographically random 32-byte AES-256 key and its unpadded base64url representation.
func GeneratePasteKey() ([]byte, string, error) {
	key := make([]byte, pasteKeyLen)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, "", fmt.Errorf("generate paste key: %w", err)
	}
	return key, base64.RawURLEncoding.EncodeToString(key), nil
}

// SealPasteEnvelope gzip-compresses plaintextJSON and encrypts it into an SP1E binary envelope.
func SealPasteEnvelope(purpose byte, key []byte, plaintextJSON []byte) ([]byte, error) {
	nonce := make([]byte, pasteNonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate paste nonce: %w", err)
	}
	return sealPasteEnvelopeWithNonce(purpose, key, nonce, plaintextJSON)
}

func sealPasteEnvelopeWithNonce(purpose byte, key, nonce, plaintextJSON []byte) ([]byte, error) {
	if !isValidPastePurpose(purpose) {
		return nil, fmt.Errorf("invalid SP1E purpose: 0x%02x", purpose)
	}
	if len(key) != pasteKeyLen {
		return nil, fmt.Errorf("SP1E key must be %d bytes, got %d", pasteKeyLen, len(key))
	}
	if len(nonce) != pasteNonceLen {
		return nil, fmt.Errorf("SP1E nonce must be %d bytes, got %d", pasteNonceLen, len(nonce))
	}
	maxJSON := maxJSONForPurpose(purpose)
	if len(plaintextJSON) > maxJSON {
		return nil, fmt.Errorf("SP1E plaintext JSON exceeds %d bytes", maxJSON)
	}

	var gzBuf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&gzBuf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("create gzip writer: %w", err)
	}
	if _, err := gz.Write(plaintextJSON); err != nil {
		_ = gz.Close()
		return nil, fmt.Errorf("gzip plaintext: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, fmt.Errorf("finalize gzip plaintext: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}

	header := [pasteHeaderLen]byte{PasteMagic[0], PasteMagic[1], PasteMagic[2], PasteMagic[3], PasteVersion, purpose}
	out := make([]byte, pasteHeaderLen+pasteNonceLen, pasteHeaderLen+pasteNonceLen+gzBuf.Len()+pasteTagLen)
	copy(out[:pasteHeaderLen], header[:])
	copy(out[pasteHeaderLen:], nonce)
	out = gcm.Seal(out, nonce, gzBuf.Bytes(), header[:])

	if len(out) < MinPasteEnvelopeBytes || len(out) > MaxPasteCiphertextBytes {
		return nil, fmt.Errorf("SP1E envelope size %d out of bounds [%d, %d]", len(out), MinPasteEnvelopeBytes, MaxPasteCiphertextBytes)
	}
	return out, nil
}

// OpenPasteEnvelope verifies the SP1E header, authenticates and decrypts the payload, and strictly gunzips it.
func OpenPasteEnvelope(envelope []byte, key []byte, expectedPurpose byte, maxJSONBytes int) ([]byte, error) {
	if !isValidPastePurpose(expectedPurpose) {
		return nil, fmt.Errorf("invalid expected SP1E purpose: 0x%02x", expectedPurpose)
	}
	if len(key) != pasteKeyLen {
		return nil, fmt.Errorf("SP1E key must be %d bytes, got %d", pasteKeyLen, len(key))
	}
	purposeMaxJSON := maxJSONForPurpose(expectedPurpose)
	if maxJSONBytes <= 0 || maxJSONBytes > purposeMaxJSON {
		maxJSONBytes = purposeMaxJSON
	}
	if len(envelope) < MinPasteEnvelopeBytes {
		return nil, fmt.Errorf("SP1E envelope too short: %d bytes (min %d)", len(envelope), MinPasteEnvelopeBytes)
	}
	if len(envelope) > MaxPasteCiphertextBytes {
		return nil, fmt.Errorf("SP1E envelope too large: %d bytes (max %d)", len(envelope), MaxPasteCiphertextBytes)
	}
	if string(envelope[:4]) != PasteMagic {
		return nil, errors.New("invalid SP1E magic header")
	}
	if envelope[4] != PasteVersion {
		return nil, fmt.Errorf("unsupported SP1E version: %d", envelope[4])
	}
	if envelope[5] != expectedPurpose {
		return nil, fmt.Errorf("SP1E purpose mismatch: got 0x%02x, want 0x%02x", envelope[5], expectedPurpose)
	}

	aad := envelope[:pasteHeaderLen]
	nonce := envelope[pasteHeaderLen : pasteHeaderLen+pasteNonceLen]
	ciphertext := envelope[pasteHeaderLen+pasteNonceLen:]

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}

	compressed, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, fmt.Errorf("SP1E decryption/authentication failed: %w", err)
	}

	gz, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("invalid SP1E gzip payload: %w", err)
	}
	defer func() { _ = gz.Close() }()

	decompressed, err := io.ReadAll(io.LimitReader(gz, int64(maxJSONBytes)+1))
	if err != nil {
		return nil, fmt.Errorf("failed decompressing SP1E payload: %w", err)
	}
	if len(decompressed) > maxJSONBytes {
		return nil, fmt.Errorf("SP1E decompressed JSON exceeds %d bytes", maxJSONBytes)
	}
	if !utf8.Valid(decompressed) {
		return nil, errors.New("SP1E decompressed payload is not valid UTF-8")
	}
	return decompressed, nil
}

// NormalizePasteURL validates and normalizes standalone.web_paste_url.
// Empty strings, "disabled", "none", and "off" return "", nil.
func NormalizePasteURL(raw string) (string, error) {
	for i := 0; i < len(raw); i++ {
		if raw[i] <= 0x1f || raw[i] == 0x7f {
			return "", errors.New("web_paste_url must not contain control characters")
		}
	}
	trimmed := strings.TrimSpace(raw)
	switch strings.ToLower(trimmed) {
	case "", "disabled", "none", "off":
		return "", nil
	}
	for _, r := range trimmed {
		if unicode.IsSpace(r) {
			return "", errors.New("web_paste_url must not contain whitespace")
		}
	}
	if strings.ContainsRune(trimmed, '\\') {
		return "", errors.New("web_paste_url must not contain backslashes")
	}
	if strings.ContainsAny(trimmed, "?#") {
		return "", errors.New("web_paste_url must not contain a query or fragment")
	}
	schemeSep := strings.Index(trimmed, "://")
	if schemeSep <= 0 {
		return "", errors.New("web_paste_url must be an absolute https:// URL (or loopback http://)")
	}
	afterScheme := trimmed[schemeSep+3:]
	authority := afterScheme
	if slashIdx := strings.IndexByte(afterScheme, '/'); slashIdx >= 0 {
		authority = afterScheme[:slashIdx]
	}
	if authority == "" || strings.ContainsRune(authority, '@') {
		return "", errors.New("web_paste_url must not contain credentials or userinfo")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", errors.New("web_paste_url must be an absolute https:// URL (or loopback http://)")
	}
	if parsed.User != nil {
		return "", errors.New("web_paste_url must not contain credentials")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("web_paste_url must not contain a query or fragment")
	}
	if portStr := parsed.Port(); portStr != "" {
		portNum, convErr := strconv.Atoi(portStr)
		if convErr != nil || portNum < 1 || portNum > 65535 {
			return "", errors.New("web_paste_url port must be between 1 and 65535")
		}
	}
	// Reject trailing empty colon like https://example.com:
	if strings.HasSuffix(authority, ":") && !strings.HasSuffix(authority, "::") {
		return "", errors.New("web_paste_url contains an empty port")
	}
	scheme := strings.ToLower(parsed.Scheme)
	host := strings.ToLower(parsed.Hostname())
	switch scheme {
	case "https":
		// Allowed for any valid host.
	case "http":
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return "", errors.New("web_paste_url must use https:// (http:// is only allowed for loopback hosts)")
		}
	default:
		return "", errors.New("web_paste_url must use https:// (or loopback http://)")
	}
	normPath := strings.TrimRight(parsed.EscapedPath(), "/")
	return scheme + "://" + parsed.Host + normPath, nil
}

// ParsePasteApplyCode parses a p1_{id}.{key} command code and strictly decodes the 32-byte key.
func ParsePasteApplyCode(code string) (id string, key []byte, ok bool) {
	matches := pasteApplyCodePattern.FindStringSubmatch(strings.TrimSpace(code))
	if len(matches) != 3 {
		return "", nil, false
	}
	decoded, err := DecodePasteKey(matches[2])
	if err != nil {
		return "", nil, false
	}
	return matches[1], decoded, true
}

func buildPasteFragment(id, keyB64, relayURL string) string {
	frag := "#p=" + id + "." + keyB64
	if relayURL != "" && !strings.EqualFold(strings.TrimRight(relayURL, "/"), DefaultPublicPasteURL) {
		frag += "&relay=" + url.QueryEscape(strings.TrimRight(relayURL, "/"))
	}
	return frag
}

// PasteRelayClient speaks the SP1E ephemeral paste relay HTTP protocol without following redirects.
type PasteRelayClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewPasteRelayClient constructs a PasteRelayClient for rawURL after validating it with NormalizePasteURL.
func NewPasteRelayClient(rawURL string) (*PasteRelayClient, error) {
	normalized, err := NormalizePasteURL(rawURL)
	if err != nil {
		return nil, err
	}
	if normalized == "" {
		return nil, ErrPasteRelayDisabled
	}
	return &PasteRelayClient{
		baseURL: normalized,
		httpClient: &http.Client{
			Timeout: pasteRelayTimeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// BaseURL returns the normalized relay origin used by this client.
func (c *PasteRelayClient) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

type pasteUploadResponse struct {
	ID string `json:"id"`
}

// Upload encrypts plaintextJSON with a fresh 256-bit key and uploads the SP1E envelope to /v1/pastes.
func (c *PasteRelayClient) Upload(ctx context.Context, purpose byte, plaintextJSON []byte) (string, string, error) {
	if c == nil || c.baseURL == "" {
		return "", "", ErrPasteRelayDisabled
	}
	key, keyB64, err := GeneratePasteKey()
	if err != nil {
		return "", "", err
	}
	envelope, err := SealPasteEnvelope(purpose, key, plaintextJSON)
	if err != nil {
		return "", "", err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/pastes", bytes.NewReader(envelope))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrPasteRelayError, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", "", fmt.Errorf("%w: upload failed: HTTP %d", ErrPasteRelayError, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPasteUploadResponseBytes+1))
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrPasteRelayError, err)
	}
	if len(body) > maxPasteUploadResponseBytes {
		return "", "", fmt.Errorf("%w: response exceeded %d bytes", ErrPasteRelayError, maxPasteUploadResponseBytes)
	}

	var parsed pasteUploadResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", "", fmt.Errorf("%w: invalid upload response: %v", ErrPasteRelayError, err)
	}
	if !pasteIDPattern.MatchString(parsed.ID) {
		return "", "", fmt.Errorf("%w: returned invalid paste id", ErrPasteRelayError)
	}
	return parsed.ID, keyB64, nil
}

// Download fetches an encrypted paste from /v1/pastes/{id}, authenticates it, and strictly gunzips it.
func (c *PasteRelayClient) Download(ctx context.Context, id string, key []byte, expectedPurpose byte, maxJSONBytes int) ([]byte, error) {
	if c == nil || c.baseURL == "" {
		return nil, ErrPasteRelayDisabled
	}
	if !pasteIDPattern.MatchString(id) {
		return nil, errors.New("invalid paste id")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/pastes/"+id, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/octet-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPasteRelayError, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, ErrPasteNotFound
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("%w: download failed: HTTP %d", ErrPasteRelayError, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxPasteCiphertextBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPasteRelayError, err)
	}
	if len(body) > MaxPasteCiphertextBytes {
		return nil, fmt.Errorf("%w: paste envelope exceeded %d bytes", ErrPasteRelayError, MaxPasteCiphertextBytes)
	}
	return OpenPasteEnvelope(body, key, expectedPurpose, maxJSONBytes)
}

// DeleteApplyPaste sends a best-effort DELETE /v1/pastes/{id} to consume an editor-apply blob immediately.
func (c *PasteRelayClient) DeleteApplyPaste(ctx context.Context, id string) {
	if c == nil || c.baseURL == "" || !pasteIDPattern.MatchString(id) {
		return
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), pasteRelayTimeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+"/v1/pastes/"+id, nil)
	if err != nil {
		return
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
}
