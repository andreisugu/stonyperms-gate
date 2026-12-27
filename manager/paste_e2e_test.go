package manager

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/andreisugu/stonyperms-gate/engine"
	"github.com/andreisugu/stonyperms-gate/model"
)

type pasteConformanceFile struct {
	SchemaVersion int                       `json:"schemaVersion"`
	Format        string                    `json:"format"`
	Version       int                       `json:"version"`
	Vectors       []pastePositiveVector     `json:"vectors"`
	Negative      []pasteNegativeTestVector `json:"negative"`
}

type pastePositiveVector struct {
	Name              string `json:"name"`
	Purpose           byte   `json:"purpose"`
	PurposeName       string `json:"purposeName"`
	PasteID           string `json:"pasteId"`
	KeyBase64URL      string `json:"keyBase64Url"`
	NonceHex          string `json:"nonceHex"`
	PlaintextJSON     string `json:"plaintextJson"`
	GzipHex           string `json:"gzipHex"`
	EnvelopeBase64URL string `json:"envelopeBase64Url"`
	EnvelopeHex       string `json:"envelopeHex"`
	BrowserFragment   string `json:"browserFragment"`
	ApplyCode         string `json:"applyCode"`
}

type pasteNegativeTestVector struct {
	Name            string `json:"name"`
	ExpectedPurpose byte   `json:"expectedPurpose"`
	KeyBase64URL    string `json:"keyBase64Url"`
	EnvelopeHex     string `json:"envelopeHex"`
	Reason          string `json:"reason"`
}

func loadPasteConformance(t *testing.T) pasteConformanceFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "spec", "conformance", "paste_e2e.json"))
	if err != nil {
		t.Fatalf("read paste_e2e.json: %v", err)
	}
	var doc pasteConformanceFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal paste_e2e.json: %v", err)
	}
	return doc
}

func TestPasteConformanceVectors(t *testing.T) {
	doc := loadPasteConformance(t)
	if doc.Format != PasteMagic || doc.Version != int(PasteVersion) {
		t.Fatalf("unexpected conformance header: format=%q version=%d", doc.Format, doc.Version)
	}
	if len(doc.Vectors) == 0 || len(doc.Negative) == 0 {
		t.Fatal("expected non-empty positive and negative vectors")
	}

	for _, vec := range doc.Vectors {
		t.Run("positive/"+vec.Name, func(t *testing.T) {
			key, err := DecodePasteKey(vec.KeyBase64URL)
			if err != nil {
				t.Fatalf("DecodePasteKey: %v", err)
			}
			nonce, err := hex.DecodeString(vec.NonceHex)
			if err != nil {
				t.Fatalf("decode nonce hex: %v", err)
			}
			wantEnv, err := hex.DecodeString(vec.EnvelopeHex)
			if err != nil {
				t.Fatalf("decode envelope hex: %v", err)
			}

			// 1. Open canonical envelope.
			opened, err := OpenPasteEnvelope(wantEnv, key, vec.Purpose, maxJSONForPurpose(vec.Purpose))
			if err != nil {
				t.Fatalf("OpenPasteEnvelope: %v", err)
			}
			if string(opened) != vec.PlaintextJSON {
				t.Fatalf("plaintext mismatch:\ngot:  %s\nwant: %s", string(opened), vec.PlaintextJSON)
			}

			// 2. Verify base64url matches hex.
			if gotB64 := base64.RawURLEncoding.EncodeToString(wantEnv); gotB64 != vec.EnvelopeBase64URL {
				t.Fatalf("envelope base64url mismatch: got %q want %q", gotB64, vec.EnvelopeBase64URL)
			}

			// 3. Re-seal with exact nonce; check deterministic equality when gzip stream matches,
			//    and always verify roundtrip via OpenPasteEnvelope.
			sealed, err := sealPasteEnvelopeWithNonce(vec.Purpose, key, nonce, []byte(vec.PlaintextJSON))
			if err != nil {
				t.Fatalf("sealPasteEnvelopeWithNonce: %v", err)
			}
			if !bytes.Equal(sealed, wantEnv) {
				// Header and nonce must always match identically.
				if !bytes.Equal(sealed[:pasteHeaderLen+pasteNonceLen], wantEnv[:pasteHeaderLen+pasteNonceLen]) {
					t.Fatalf("sealed header+nonce mismatch")
				}
				reopened, err := OpenPasteEnvelope(sealed, key, vec.Purpose, maxJSONForPurpose(vec.Purpose))
				if err != nil || string(reopened) != vec.PlaintextJSON {
					t.Fatalf("reopened sealed envelope mismatch: err=%v got=%s", err, string(reopened))
				}
			}

			// 4. Verify fragment or apply code parsing.
			if vec.BrowserFragment != "" {
				if got := buildPasteFragment(vec.PasteID, vec.KeyBase64URL, DefaultPublicPasteURL); got != vec.BrowserFragment {
					t.Fatalf("browserFragment mismatch: got %q want %q", got, vec.BrowserFragment)
				}
			}
			if vec.ApplyCode != "" {
				id, parsedKey, ok := ParsePasteApplyCode(vec.ApplyCode)
				if !ok || id != vec.PasteID || !bytes.Equal(parsedKey, key) {
					t.Fatalf("ParsePasteApplyCode(%q) = (%q, %x, %v)", vec.ApplyCode, id, parsedKey, ok)
				}
			}
		})
	}

	for _, neg := range doc.Negative {
		t.Run("negative/"+neg.Name, func(t *testing.T) {
			key, err := DecodePasteKey(neg.KeyBase64URL)
			if err != nil {
				t.Fatalf("DecodePasteKey: %v", err)
			}
			env, err := hex.DecodeString(neg.EnvelopeHex)
			if err != nil {
				t.Fatalf("decode envelope hex: %v", err)
			}
			if _, err := OpenPasteEnvelope(env, key, neg.ExpectedPurpose, maxJSONForPurpose(neg.ExpectedPurpose)); err == nil {
				t.Fatalf("expected error for %s (%s), got nil", neg.Name, neg.Reason)
			}
		})
	}
}

func TestNormalizePasteURLAndKeyAndCodeValidation(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"   ", "", false},
		{"disabled", "", false},
		{"NONE", "", false},
		{"Off", "", false},
		{DefaultPublicPasteURL, DefaultPublicPasteURL, false},
		{"https://paste.example.com///", "https://paste.example.com", false},
		{"http://127.0.0.1:8787/", "http://127.0.0.1:8787", false},
		{"http://localhost:8787", "http://localhost:8787", false},
		{"http://[::1]:8787/", "http://[::1]:8787", false},
		{"http://paste.example.com", "", true},
		{"http://127.0.0.1.evil.example:8787", "", true},
		{"https://user:pass@paste.example.com", "", true},
		{"https://@example.com", "", true},
		{"https://:@example.com", "", true},
		{"https://example.com:0", "", true},
		{"https://example.com:70000", "", true},
		{"https://example.com:", "", true},
		{"https://example.com\\evil", "", true},
		{"https://example.com\t", "", true},
		{"https://example.com\n", "", true},
		{"https://exa mple.com", "", true},
		{"https://paste.example.com?a=1", "", true},
		{"https://paste.example.com?", "", true},
		{"https://paste.example.com#frag", "", true},
		{"https://paste.example.com#", "", true},
		{"ftp://paste.example.com", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizePasteURL(tc.raw)
		if tc.wantErr {
			if err == nil {
				t.Errorf("NormalizePasteURL(%q) = %q, want error", tc.raw, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("NormalizePasteURL(%q) = (%q, %v), want (%q, nil)", tc.raw, got, err, tc.want)
		}
	}

	// Reject padded or wrong-length keys.
	if _, err := DecodePasteKey("EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk="); err == nil {
		t.Fatal("expected padded key rejected")
	}
	if _, err := DecodePasteKey("short"); err == nil {
		t.Fatal("expected short key rejected")
	}
	// Valid 43-char string with non-canonical trailing bits must be rejected by Strict().
	if _, err := DecodePasteKey("EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4ul"); err == nil {
		t.Fatal("expected non-canonical base64url key rejected")
	}

	// Invalid apply codes.
	for _, bad := range []string{
		"",
		"p1_short.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk",
		"p1_Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk=",
		"p1_Ab3xK9mQ2pLw.badkey",
		"p2_Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk",
	} {
		if _, _, ok := ParsePasteApplyCode(bad); ok {
			t.Errorf("expected ParsePasteApplyCode(%q) invalid", bad)
		}
	}
}

func TestOpenPasteEnvelopeGzipBombCap(t *testing.T) {
	key, _, err := GeneratePasteKey()
	if err != nil {
		t.Fatal(err)
	}
	// Build an envelope whose decompressed plaintext exceeds maxJSONBytes (64 KiB cap test) while staying < 1 MiB wire.
	big := bytes.Repeat([]byte("a"), MaxPasteApplyJSONBytes+1024)
	var gzBuf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&gzBuf, gzip.BestCompression)
	_, _ = gz.Write(big)
	_ = gz.Close()

	// Bypass SealPasteEnvelope's plaintext check to test OpenPasteEnvelope's decompression cap directly.
	nonce := bytes.Repeat([]byte{0x42}, pasteNonceLen)
	env := sealRawCompressedForTest(t, PastePurposeEditorApply, key, nonce, gzBuf.Bytes())
	if _, err := OpenPasteEnvelope(env, key, PastePurposeEditorApply, MaxPasteApplyJSONBytes); err == nil {
		t.Fatal("expected decompression cap error for oversized gzip payload")
	}
}

func sealRawCompressedForTest(t *testing.T, purpose byte, key, nonce, compressed []byte) []byte {
	t.Helper()
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	header := []byte{PasteMagic[0], PasteMagic[1], PasteMagic[2], PasteMagic[3], PasteVersion, purpose}
	out := make([]byte, pasteHeaderLen+pasteNonceLen)
	copy(out[:pasteHeaderLen], header)
	copy(out[pasteHeaderLen:], nonce)
	return gcm.Seal(out, nonce, compressed, header)
}

func TestPasteRelayClientEndToEndAndSecurity(t *testing.T) {
	var (
		mu      sync.Mutex
		nextSeq int
		store   = map[string][]byte{}
		deleted = map[string]bool{}
	)
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/pastes":
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			nextSeq++
			id := fmt.Sprintf("PasteId_%04d", nextSeq)
			store[id] = body
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "ttlSeconds": 3600, "bytes": len(body)})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/pastes/"):
			id := strings.TrimPrefix(r.URL.Path, "/v1/pastes/")
			mu.Lock()
			blob, ok := store[id]
			mu.Unlock()
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(blob)
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/pastes/"):
			id := strings.TrimPrefix(r.URL.Path, "/v1/pastes/")
			mu.Lock()
			blob, ok := store[id]
			if !ok {
				mu.Unlock()
				http.NotFound(w, r)
				return
			}
			if blob[5] != PastePurposeEditorApply {
				mu.Unlock()
				w.WriteHeader(http.StatusForbidden)
				return
			}
			delete(store, id)
			deleted[id] = true
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/redirect":
			http.Redirect(w, r, "http://127.0.0.1:1/never-follow", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer relay.Close()

	// 1. Manager creates encrypted editor, tree, and verbose session URLs pointing at custom relay.
	mgr := newWebTestManager(t)
	mgr.SetWebConfig(WebConfig{
		BaseURL:      DefaultPublicWebURL,
		DefaultGroup: "default",
		LiveSave:     false,
		PasteURL:     relay.URL,
	})

	ed, err := mgr.CreateEditorSession(WebSessionCreateOptions{Actor: "Console", TargetType: "group", Target: "default"})
	if err != nil {
		t.Fatalf("CreateEditorSession: %v", err)
	}
	if !strings.Contains(ed.URL, "/editor?target=group%3Adefault#p=") || !strings.Contains(ed.URL, "&relay=") {
		t.Fatalf("unexpected encrypted editor URL: %s", ed.URL)
	}

	tr, err := mgr.CreateTreeSession("gate", "Console", "sp", []string{"gate.command.ping"})
	if err != nil || !strings.Contains(tr.URL, "/tree#p=") {
		t.Fatalf("unexpected encrypted tree URL: %+v err=%v", tr, err)
	}

	vb, err := mgr.CreateVerboseSession(engine.VerboseRecording{Actor: "Console"}, "Console", "sp")
	if err != nil || !strings.Contains(vb.URL, "/verbose#p=") {
		t.Fatalf("unexpected encrypted verbose URL: %+v err=%v", vb, err)
	}

	// Verify stored paste is ciphertext (does not leak plaintext) and can be decrypted with fragment key.
	frag := ed.URL[strings.Index(ed.URL, "#p=")+3:]
	pair := strings.SplitN(frag, "&", 2)[0]
	parts := strings.SplitN(pair, ".", 2)
	mu.Lock()
	rawBlob := store[parts[0]]
	mu.Unlock()
	if strings.Contains(string(rawBlob), "default") {
		t.Fatal("stored SP1E envelope must not contain plaintext")
	}
	key, err := DecodePasteKey(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewPasteRelayClient(relay.URL)
	if err != nil {
		t.Fatal(err)
	}
	opened, err := client.Download(context.Background(), parts[0], key, PastePurposeEditorSession, MaxPasteSessionJSONBytes)
	if err != nil || !strings.Contains(string(opened), `"default"`) {
		t.Fatalf("download/open editor session failed: err=%v body=%s", err, string(opened))
	}

	// 2. Upload editor-apply blob and redeem via manager.ApplyEditCode, confirming delete-after-apply.
	vip := model.NewGroup("vip", 30)
	vip.AddNode(model.NewNode("chat.color", true))
	applyJSON, err := json.Marshal(EditorSavePayload{Groups: []model.Group{*vip}, Actor: "Steve"})
	if err != nil {
		t.Fatal(err)
	}
	applyID, applyKeyB64, err := client.Upload(context.Background(), PastePurposeEditorApply, applyJSON)
	if err != nil {
		t.Fatalf("upload apply paste: %v", err)
	}
	summary, err := mgr.ApplyEditCode("", PasteApplyPrefix+applyID+"."+applyKeyB64)
	if err != nil {
		t.Fatalf("ApplyEditCode p1_: %v", err)
	}
	if summary.GroupsUpdated != 1 || mgr.GetGroup("vip") == nil {
		t.Fatalf("expected vip group created, summary=%+v", summary)
	}
	// DeleteApplyPaste runs asynchronously after ApplyEditorPayload succeeds; poll briefly.
	deadline := time.Now().Add(2 * time.Second)
	var wasDeleted bool
	for time.Now().Before(deadline) {
		mu.Lock()
		wasDeleted = deleted[applyID]
		mu.Unlock()
		if wasDeleted {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !wasDeleted {
		t.Fatal("expected async DELETE /v1/pastes/{id} after applying p1_ edits")
	}
	if _, err := mgr.ApplyEditCode("", PasteApplyPrefix+applyID+"."+applyKeyB64); !errors.Is(err, ErrPasteNotFound) {
		t.Fatalf("expected ErrPasteNotFound on second redeem, got %v", err)
	}

	// 3. Disabled relay rejects p1_ codes clearly and falls back to #data=sp1_... for sessions.
	mgr.SetWebConfig(WebConfig{BaseURL: DefaultPublicWebURL, LiveSave: false, PasteURL: ""})
	if _, err := mgr.ApplyEditCode("Console", PasteApplyPrefix+applyID+"."+applyKeyB64); !errors.Is(err, ErrPasteRelayDisabled) {
		t.Fatalf("expected ErrPasteRelayDisabled when disabled, got %v", err)
	}
	fallback, err := mgr.CreateEditorSession(WebSessionCreateOptions{Actor: "Console"})
	if err != nil || !strings.Contains(fallback.URL, "/editor#data=sp1_") {
		t.Fatalf("expected #data=sp1_ fallback when disabled, got %+v err=%v", fallback, err)
	}

	// 4. Redirect rejection.
	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, relay.URL+"/v1/pastes/Ab3xK9mQ2pLw", http.StatusFound)
	}))
	defer redirectSrv.Close()
	redirClient, err := NewPasteRelayClient(redirectSrv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := redirClient.Upload(context.Background(), PastePurposeEditorApply, []byte(`{}`)); err == nil || !strings.Contains(err.Error(), "302") {
		t.Fatalf("expected HTTP 302 redirect rejection on upload, got %v", err)
	}
	if _, err := redirClient.Download(context.Background(), "Ab3xK9mQ2pLw", key, PastePurposeEditorSession, MaxPasteSessionJSONBytes); err == nil || !strings.Contains(err.Error(), "302") {
		t.Fatalf("expected HTTP 302 redirect rejection on download, got %v", err)
	}

	// 5. Oversized response rejection (> 1 MiB).
	bigSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(bytes.Repeat([]byte("X"), MaxPasteCiphertextBytes+16))
	}))
	defer bigSrv.Close()
	bigClient, err := NewPasteRelayClient(bigSrv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bigClient.Download(context.Background(), "Ab3xK9mQ2pLw", key, PastePurposeEditorSession, MaxPasteSessionJSONBytes); err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected oversized envelope rejection, got %v", err)
	}

	// 6. Offline / HTTP 500 fallback to #data=sp1_... without failing CreateEditorSession.
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failSrv.Close()
	mgr.SetWebConfig(WebConfig{BaseURL: DefaultPublicWebURL, LiveSave: false, PasteURL: failSrv.URL})
	errFallback, err := mgr.CreateEditorSession(WebSessionCreateOptions{Actor: "Console"})
	if err != nil {
		t.Fatalf("CreateEditorSession must fall back on 500, got err=%v", err)
	}
	if !strings.Contains(errFallback.URL, "/editor#data=sp1_") {
		t.Fatalf("expected #data=sp1_ fallback on HTTP 500, got %s", errFallback.URL)
	}

	// Timeout check sanity (client configured with finite 8s timeout).
	if client.httpClient.Timeout != 8*time.Second {
		t.Fatalf("expected 8s client timeout, got %v", client.httpClient.Timeout)
	}
}

func TestOpenPasteEnvelopeUTF8AndCapClamp(t *testing.T) {
	key, _, err := GeneratePasteKey()
	if err != nil {
		t.Fatal(err)
	}
	nonce := bytes.Repeat([]byte{0x11}, pasteNonceLen)

	// Invalid UTF-8 inside valid gzip + AES-GCM must be rejected.
	var gzBad bytes.Buffer
	gz := gzip.NewWriter(&gzBad)
	_, _ = gz.Write([]byte{0xff, 0xfe, 0xfd})
	_ = gz.Close()
	badEnv := sealRawCompressedForTest(t, PastePurposeEditorApply, key, nonce, gzBad.Bytes())
	if _, err := OpenPasteEnvelope(badEnv, key, PastePurposeEditorApply, 0); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Fatalf("expected UTF-8 validation error, got %v", err)
	}

	// maxJSONBytes <= 0 or > maxJSONForPurpose clamps cleanly to purpose limit (1 MiB for apply).
	overApply := bytes.Repeat([]byte("a"), MaxPasteApplyJSONBytes+16)
	var gzOver bytes.Buffer
	gzo, _ := gzip.NewWriterLevel(&gzOver, gzip.BestCompression)
	_, _ = gzo.Write(overApply)
	_ = gzo.Close()
	overEnv := sealRawCompressedForTest(t, PastePurposeEditorApply, key, nonce, gzOver.Bytes())
	if _, err := OpenPasteEnvelope(overEnv, key, PastePurposeEditorApply, MaxPasteSessionJSONBytes); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected clamped apply JSON cap error even when caller passed 4 MiB, got %v", err)
	}
}

func TestUploadResponseCapAndOversizedFallbackError(t *testing.T) {
	// Upload caps JSON response at 64 KiB.
	hugeRespSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(bytes.Repeat([]byte(" "), maxPasteUploadResponseBytes+16))
	}))
	defer hugeRespSrv.Close()
	client, err := NewPasteRelayClient(hugeRespSrv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.Upload(context.Background(), PastePurposeEditorApply, []byte(`{}`)); err == nil || !errors.Is(err, ErrPasteRelayError) {
		t.Fatalf("expected ErrPasteRelayError on >64 KiB upload response, got %v", err)
	}

	// Fallback #data=sp1_ refuses payloads > 64 KiB with actionable error.
	mgr := newWebTestManager(t)
	mgr.SetWebConfig(WebConfig{BaseURL: DefaultPublicWebURL, LiveSave: false, PasteURL: ""})
	bigPerms := make([]string, 0, 1800)
	for i := 0; i < 1800; i++ {
		bigPerms = append(bigPerms, fmt.Sprintf("example.permission.node.number.%05d", i))
	}
	if _, err := mgr.CreateTreeSession(".", "Console", "sp", bigPerms); err == nil || !strings.Contains(err.Error(), "web_paste_url") {
		t.Fatalf("expected actionable >64 KiB fallback error mentioning web_paste_url, got %v", err)
	}
}

func TestPasteRelayClientCachingAndCloseCleanup(t *testing.T) {
	mgr := newWebTestManager(t)
	c1, err := mgr.getPasteRelayClient("https://paste.example.com/")
	if err != nil {
		t.Fatal(err)
	}
	c2, err := mgr.getPasteRelayClient("https://paste.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Fatal("expected cached PasteRelayClient instance to be reused for identical normalized URL")
	}
	c3, err := mgr.getPasteRelayClient("https://other.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if c3 == c1 {
		t.Fatal("expected distinct PasteRelayClient when relay URL changes")
	}

	st := mgr.getWebState()
	delCtx := st.deleteCtx
	if delCtx.Err() != nil {
		t.Fatal("expected deleteCtx to be active before Close()")
	}
	mgr.Close()
	if delCtx.Err() == nil {
		t.Fatal("expected deleteCtx to be cancelled after Close()")
	}
	if _, ok := webStateMap.Load(mgr); ok {
		t.Fatal("expected closed Manager to be removed from webStateMap")
	}
}
