package relay

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	// MinPasteBytes is the minimum valid SP1E envelope length.
	MinPasteBytes = 35
	// MaxPasteBytes is the maximum SP1E envelope length allowed on the wire (1 MiB).
	MaxPasteBytes = 1 << 20
	// DefaultTTL is the default paste retention lifetime (1 hour).
	DefaultTTL = time.Hour
	// DefaultMaxTotalBytes is the default bounded memory budget for stored pastes (64 MiB).
	DefaultMaxTotalBytes = 64 << 20
	// DefaultMaxBytesPerIP is the default per-IP active ciphertext byte quota (16 MiB).
	DefaultMaxBytesPerIP = 16 << 20
	// DefaultMaxEntriesPerIP is the default per-IP active paste entry quota.
	DefaultMaxEntriesPerIP = 32
	// DefaultRateWindow is the sliding window duration for per-IP rate limiting.
	DefaultRateWindow = time.Minute
	// DefaultRateMaxWrites is the default POST/DELETE limit per IP per window.
	DefaultRateMaxWrites = 60
	// DefaultRateMaxReads is the default GET limit per IP per window.
	DefaultRateMaxReads = 240
	// ServiceName is reported by GET /v1/health.
	ServiceName = "stonyperms-paste-relay"

	pasteHeaderLen       = 6
	maxRateBucketsFamily = 2048
)

var pasteIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,32}$`)

// Config tunes the zero-dependency in-memory SP1E relay server.
type Config struct {
	TTL                 time.Duration
	MaxTotalBytes       int64
	MaxEntries          int
	MaxBytesPerIP       int64
	MaxEntriesPerIP     int
	RateWindow          time.Duration
	RateMaxWrites       int
	RateMaxReads        int
	TrustCFConnectingIP bool
	TrustXForwardedFor  bool
	SweepInterval       time.Duration
	NowFunc             func() time.Time
}

func (c Config) withDefaults() Config {
	if c.TTL <= 0 {
		c.TTL = DefaultTTL
	}
	if c.MaxTotalBytes <= 0 {
		c.MaxTotalBytes = DefaultMaxTotalBytes
	}
	if c.MaxEntries <= 0 {
		c.MaxEntries = 4096
	}
	if c.MaxBytesPerIP <= 0 {
		c.MaxBytesPerIP = DefaultMaxBytesPerIP
	}
	if c.MaxEntriesPerIP <= 0 {
		c.MaxEntriesPerIP = DefaultMaxEntriesPerIP
	}
	if c.RateWindow <= 0 {
		c.RateWindow = DefaultRateWindow
	}
	if c.RateMaxWrites <= 0 {
		c.RateMaxWrites = DefaultRateMaxWrites
	}
	if c.RateMaxReads <= 0 {
		c.RateMaxReads = DefaultRateMaxReads
	}
	if c.SweepInterval <= 0 {
		c.SweepInterval = time.Minute
	}
	if c.NowFunc == nil {
		c.NowFunc = time.Now
	}
	return c
}

type pasteEntry struct {
	data      []byte
	purpose   byte
	ownerIP   string
	expiresAt time.Time
}

// Server implements the SP1E ephemeral paste relay HTTP contract using bounded in-memory storage.
type Server struct {
	cfg Config

	mu         sync.Mutex
	entries    map[string]*pasteEntry
	totalBytes int64
	ipBytes    map[string]int64
	ipEntries  map[string]int
	ratesV4    map[string][]time.Time
	ratesV6    map[string][]time.Time

	stopCh   chan struct{}
	stopOnce sync.Once
	doneCh   chan struct{}
}

// NewServer constructs a relay Server and starts its background TTL sweeper goroutine.
func NewServer(cfg Config) *Server {
	c := cfg.withDefaults()
	s := &Server{
		cfg:       c,
		entries:   make(map[string]*pasteEntry),
		ipBytes:   make(map[string]int64),
		ipEntries: make(map[string]int),
		ratesV4:   make(map[string][]time.Time),
		ratesV6:   make(map[string][]time.Time),
		stopCh:    make(chan struct{}),
		doneCh:    make(chan struct{}),
	}
	go s.sweepLoop()
	return s
}

// Close stops the background TTL sweeper goroutine.
func (s *Server) Close() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		<-s.doneCh
	})
}

func (s *Server) sweepLoop() {
	defer close(s.doneCh)
	ticker := time.NewTicker(s.cfg.SweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.sweepExpired(s.cfg.NowFunc())
		}
	}
}

func (s *Server) removeEntryLocked(id string, entry *pasteEntry) {
	if entry == nil {
		return
	}
	s.totalBytes -= int64(len(entry.data))
	if s.totalBytes < 0 {
		s.totalBytes = 0
	}
	if entry.ownerIP != "" {
		if b := s.ipBytes[entry.ownerIP] - int64(len(entry.data)); b > 0 {
			s.ipBytes[entry.ownerIP] = b
		} else {
			delete(s.ipBytes, entry.ownerIP)
		}
		if n := s.ipEntries[entry.ownerIP] - 1; n > 0 {
			s.ipEntries[entry.ownerIP] = n
		} else {
			delete(s.ipEntries, entry.ownerIP)
		}
	}
	delete(s.entries, id)
}

func (s *Server) sweepExpiredEntriesLocked(now time.Time) {
	for id, entry := range s.entries {
		if !now.Before(entry.expiresAt) {
			s.removeEntryLocked(id, entry)
		}
	}
}

func sweepRateMap(m map[string][]time.Time, cutoff time.Time) {
	for key, hits := range m {
		pruned := pruneHits(hits, cutoff)
		if len(pruned) == 0 {
			delete(m, key)
		} else {
			m[key] = pruned
		}
	}
}

func (s *Server) sweepExpired(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepExpiredEntriesLocked(now)
	cutoff := now.Add(-s.cfg.RateWindow)
	sweepRateMap(s.ratesV4, cutoff)
	sweepRateMap(s.ratesV6, cutoff)
}

func pruneHits(hits []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(hits) && !hits[idx].After(cutoff) {
		idx++
	}
	if idx == 0 {
		return hits
	}
	return append(hits[:0], hits[idx:]...)
}

func (s *Server) allow(ip string, isIPv6 bool, kind string, now time.Time) bool {
	maxHits := s.cfg.RateMaxWrites
	if kind == "read" {
		maxHits = s.cfg.RateMaxReads
	}
	key := kind + ":" + ip
	cutoff := now.Add(-s.cfg.RateWindow)

	s.mu.Lock()
	defer s.mu.Unlock()
	// Separate IPv4 and IPv6 bucket budgets so an IPv6 /64 flood cannot lock out IPv4 clients.
	target := s.ratesV4
	if isIPv6 {
		target = s.ratesV6
	}
	if _, exists := target[key]; !exists && len(target) >= maxRateBucketsFamily {
		sweepRateMap(target, cutoff)
		if len(target) >= maxRateBucketsFamily {
			return false
		}
	}
	hits := pruneHits(target[key], cutoff)
	if len(hits) >= maxHits {
		target[key] = hits
		return false
	}
	target[key] = append(hits, now)
	return true
}

func normalizeAddr(addr netip.Addr) (string, bool) {
	addr = addr.WithZone("").Unmap()
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String(), true
	}
	return addr.String(), false
}

func (s *Server) clientIP(r *http.Request) (string, bool) {
	if s.cfg.TrustCFConnectingIP {
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
			if addr, err := netip.ParseAddr(cf); err == nil {
				return normalizeAddr(addr)
			}
		}
	}
	if s.cfg.TrustXForwardedFor {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				hop := strings.TrimSpace(parts[i])
				if hop == "" {
					continue
				}
				if addr, err := netip.ParseAddr(hop); err == nil {
					return normalizeAddr(addr)
				}
				break
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if addr, err := netip.ParseAddr(strings.TrimSpace(host)); err == nil {
		return normalizeAddr(addr)
	}
	return "unknown", false
}

func setSecurityHeaders(h http.Header) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Access-Control-Allow-Origin", "*")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	setSecurityHeaders(w.Header())
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": code, "message": msg})
}

func generatePasteID() (string, error) {
	var b [9]byte // 9 bytes -> 12 base64url chars (72 bits entropy)
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func validatePrefix(prefix []byte) (purpose byte, status int, code string, err error) {
	if len(prefix) < pasteHeaderLen {
		return 0, http.StatusBadRequest, "invalid_envelope", errors.New("SP1E envelope too short")
	}
	if prefix[0] != 'S' || prefix[1] != 'P' || prefix[2] != '1' || prefix[3] != 'E' {
		return 0, http.StatusBadRequest, "invalid_magic", errors.New("magic header must be SP1E")
	}
	if prefix[4] != 0x01 {
		return 0, http.StatusBadRequest, "unsupported_version", errors.New("version byte must be 0x01")
	}
	if prefix[5] < 1 || prefix[5] > 4 {
		return 0, http.StatusBadRequest, "invalid_purpose", errors.New("purpose byte must be 0x01..0x04")
	}
	return prefix[5], 0, "", nil
}

func validateEnvelope(data []byte) (purpose byte, status int, code string, err error) {
	if len(data) < MinPasteBytes {
		return 0, http.StatusBadRequest, "invalid_envelope", errors.New("SP1E envelope too short")
	}
	if len(data) > MaxPasteBytes {
		return 0, http.StatusRequestEntityTooLarge, "payload_too_large", errors.New("SP1E envelope exceeds 1 MiB")
	}
	return validatePrefix(data[:pasteHeaderLen])
}

// ServeHTTP handles all SP1E relay HTTP endpoints.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w.Header())
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
		w.Header().Set("Access-Control-Max-Age", "86400")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	now := s.cfg.NowFunc()
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/health":
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":         true,
			"service":    ServiceName,
			"format":     "SP1E",
			"version":    1,
			"maxBytes":   MaxPasteBytes,
			"ttlSeconds": int(s.cfg.TTL / time.Second),
			"backend":    "memory",
		})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/pastes":
		s.handleCreate(w, r, now)
	case strings.HasPrefix(r.URL.Path, "/v1/pastes/"):
		id := strings.TrimPrefix(r.URL.Path, "/v1/pastes/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusNotFound, "not_found", "Not found")
			return
		}
		switch r.Method {
		case http.MethodGet:
			s.handleGet(w, r, id, now)
		case http.MethodDelete:
			s.handleDelete(w, r, id, now)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		}
	default:
		writeError(w, http.StatusNotFound, "not_found", "Not found")
	}
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request, now time.Time) {
	ip, isV6 := s.clientIP(r)
	if !s.allow(ip, isV6, "write", now) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	if r.ContentLength > MaxPasteBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "SP1E envelope exceeds 1 MiB")
		return
	}
	var prefix [pasteHeaderLen]byte
	if _, err := io.ReadFull(r.Body, prefix[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			writeError(w, http.StatusBadRequest, "invalid_envelope", "SP1E envelope too short")
			return
		}
		writeError(w, http.StatusBadRequest, "read_error", "Failed reading request body")
		return
	}
	purpose, status, code, valErr := validatePrefix(prefix[:])
	if valErr != nil {
		writeError(w, status, code, valErr.Error())
		return
	}
	rest, err := io.ReadAll(io.LimitReader(r.Body, MaxPasteBytes-pasteHeaderLen+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "read_error", "Failed reading request body")
		return
	}
	body := make([]byte, pasteHeaderLen+len(rest))
	copy(body[:pasteHeaderLen], prefix[:])
	copy(body[pasteHeaderLen:], rest)
	if _, status, code, valErr = validateEnvelope(body); valErr != nil {
		writeError(w, status, code, valErr.Error())
		return
	}
	expiresAt := now.Add(s.cfg.TTL)

	s.mu.Lock()
	// Only sweep expired entries when near global or per-IP capacity.
	if len(s.entries) >= s.cfg.MaxEntries ||
		s.totalBytes+int64(len(body)) > s.cfg.MaxTotalBytes ||
		s.ipEntries[ip] >= s.cfg.MaxEntriesPerIP ||
		s.ipBytes[ip]+int64(len(body)) > s.cfg.MaxBytesPerIP {
		s.sweepExpiredEntriesLocked(now)
	}
	if s.ipEntries[ip] >= s.cfg.MaxEntriesPerIP || s.ipBytes[ip]+int64(len(body)) > s.cfg.MaxBytesPerIP {
		s.mu.Unlock()
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "ip_quota_exceeded", "Per-IP storage quota reached")
		return
	}
	if len(s.entries) >= s.cfg.MaxEntries || s.totalBytes+int64(len(body)) > s.cfg.MaxTotalBytes {
		s.mu.Unlock()
		writeError(w, http.StatusInsufficientStorage, "storage_full", "Relay storage capacity reached")
		return
	}
	var id string
	for attempt := 0; attempt < 4; attempt++ {
		candidate, genErr := generatePasteID()
		if genErr != nil {
			s.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "internal_error", "Failed generating paste id")
			return
		}
		if _, exists := s.entries[candidate]; !exists {
			id = candidate
			break
		}
	}
	if id == "" {
		s.mu.Unlock()
		writeError(w, http.StatusInternalServerError, "internal_error", "Failed allocating unique paste id")
		return
	}
	s.entries[id] = &pasteEntry{
		data:      body,
		purpose:   purpose,
		ownerIP:   ip,
		expiresAt: expiresAt,
	}
	s.totalBytes += int64(len(body))
	s.ipBytes[ip] += int64(len(body))
	s.ipEntries[ip]++
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         id,
		"expiresAt":  expiresAt.UTC().Format(time.RFC3339),
		"ttlSeconds": int(s.cfg.TTL / time.Second),
		"bytes":      len(body),
	})
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request, id string, now time.Time) {
	ip, isV6 := s.clientIP(r)
	if !s.allow(ip, isV6, "read", now) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	if !pasteIDPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "Paste not found or expired")
		return
	}
	s.mu.Lock()
	entry, ok := s.entries[id]
	if !ok || !now.Before(entry.expiresAt) {
		if ok {
			s.removeEntryLocked(id, entry)
		}
		s.mu.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Paste not found or expired")
		return
	}
	cp := append([]byte(nil), entry.data...)
	s.mu.Unlock()

	setSecurityHeaders(w.Header())
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(cp)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request, id string, now time.Time) {
	ip, isV6 := s.clientIP(r)
	if !s.allow(ip, isV6, "write", now) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}
	if !pasteIDPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "Paste not found or expired")
		return
	}
	s.mu.Lock()
	entry, ok := s.entries[id]
	if !ok || !now.Before(entry.expiresAt) {
		if ok {
			s.removeEntryLocked(id, entry)
		}
		s.mu.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Paste not found or expired")
		return
	}
	if entry.purpose != 0x02 {
		s.mu.Unlock()
		writeError(w, http.StatusForbidden, "forbidden", "Only editor-apply (0x02) pastes may be deleted")
		return
	}
	s.removeEntryLocked(id, entry)
	s.mu.Unlock()

	setSecurityHeaders(w.Header())
	w.WriteHeader(http.StatusNoContent)
}
