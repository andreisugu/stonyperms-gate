package relay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func makeTestEnvelope(purpose byte, payloadLen int) []byte {
	out := make([]byte, 6+12+payloadLen)
	copy(out[:6], []byte{'S', 'P', '1', 'E', 0x01, purpose})
	return out
}

func TestRelayServerContract(t *testing.T) {
	var (
		mu  sync.Mutex
		now = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	)
	srv := NewServer(Config{
		TTL:           time.Hour,
		MaxTotalBytes: 256,
		RateMaxWrites: 10,
		RateMaxReads:  10,
		SweepInterval: time.Hour,
		NowFunc: func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return now
		},
	})
	defer srv.Close()

	// OPTIONS CORS preflight + security headers.
	optReq := httptest.NewRequest(http.MethodOptions, "/v1/pastes", nil)
	optRec := httptest.NewRecorder()
	srv.ServeHTTP(optRec, optReq)
	if optRec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want 204", optRec.Code)
	}
	if optRec.Header().Get("Access-Control-Allow-Origin") != "*" ||
		optRec.Header().Get("X-Content-Type-Options") != "nosniff" ||
		optRec.Header().Get("Cache-Control") != "no-store" ||
		optRec.Header().Get("X-Robots-Tag") != "noindex, nofollow" ||
		optRec.Header().Get("Referrer-Policy") != "no-referrer" ||
		optRec.Header().Get("Content-Security-Policy") != "default-src 'none'; sandbox" {
		t.Fatalf("missing security/CORS headers: %v", optRec.Header())
	}

	// GET /v1/health.
	healthRec := httptest.NewRecorder()
	srv.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
	if healthRec.Code != http.StatusOK {
		t.Fatalf("health status = %d", healthRec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(healthRec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["format"] != "SP1E" || health["version"] != float64(1) {
		t.Fatalf("unexpected health payload: %v", health)
	}

	// POST + GET + DELETE 0x02.
	applyBlob := makeTestEnvelope(0x02, 100) // 118 bytes
	postRec := httptest.NewRecorder()
	postReq := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(applyBlob))
	postReq.RemoteAddr = "192.0.2.1:1234"
	srv.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d body=%s", postRec.Code, postRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(postRec.Body.Bytes(), &created); err != nil || len(created.ID) < 12 {
		t.Fatalf("unexpected create response: %s err=%v", postRec.Body.String(), err)
	}

	getRec := httptest.NewRecorder()
	srv.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/v1/pastes/"+created.ID, nil))
	if getRec.Code != http.StatusOK || !bytes.Equal(getRec.Body.Bytes(), applyBlob) {
		t.Fatalf("GET failed: code=%d len=%d", getRec.Code, getRec.Body.Len())
	}

	// Memory cap check (118 + 200 > 256 -> 507).
	capRec := httptest.NewRecorder()
	capReq := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x01, 182)))
	capReq.RemoteAddr = "192.0.2.2:1234"
	srv.ServeHTTP(capRec, capReq)
	if capRec.Code != http.StatusInsufficientStorage {
		t.Fatalf("expected 507 when exceeding MaxTotalBytes, got %d", capRec.Code)
	}

	// DELETE 0x02 succeeds -> 204, then GET -> 404.
	delRec := httptest.NewRecorder()
	delReq := httptest.NewRequest(http.MethodDelete, "/v1/pastes/"+created.ID, nil)
	delReq.RemoteAddr = "192.0.2.1:1234"
	srv.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE 0x02 status = %d, want 204", delRec.Code)
	}
	goneRec := httptest.NewRecorder()
	srv.ServeHTTP(goneRec, httptest.NewRequest(http.MethodGet, "/v1/pastes/"+created.ID, nil))
	if goneRec.Code != http.StatusNotFound {
		t.Fatalf("GET after DELETE status = %d, want 404", goneRec.Code)
	}

	// Purpose 0x01 DELETE returns 403 and expires after TTL.
	sessRec := httptest.NewRecorder()
	sessReq := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x01, 40)))
	sessReq.RemoteAddr = "192.0.2.3:1234"
	srv.ServeHTTP(sessRec, sessReq)
	var sess struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(sessRec.Body.Bytes(), &sess)
	forbidRec := httptest.NewRecorder()
	forbidReq := httptest.NewRequest(http.MethodDelete, "/v1/pastes/"+sess.ID, nil)
	forbidReq.RemoteAddr = "192.0.2.3:1234"
	srv.ServeHTTP(forbidRec, forbidReq)
	if forbidRec.Code != http.StatusForbidden {
		t.Fatalf("DELETE 0x01 status = %d, want 403", forbidRec.Code)
	}

	mu.Lock()
	now = now.Add(time.Hour)
	mu.Unlock()
	expRec := httptest.NewRecorder()
	srv.ServeHTTP(expRec, httptest.NewRequest(http.MethodGet, "/v1/pastes/"+sess.ID, nil))
	if expRec.Code != http.StatusNotFound {
		t.Fatalf("GET expired status = %d, want 404", expRec.Code)
	}
}

func TestRelayServerValidationAndRateLimit(t *testing.T) {
	srv := NewServer(Config{RateMaxWrites: 2, SweepInterval: time.Hour})
	defer srv.Close()

	badMagic := makeTestEnvelope(0x02, 40)
	badMagic[0] = 'X'
	badVer := makeTestEnvelope(0x02, 40)
	badVer[4] = 0x02
	badPurpose := makeTestEnvelope(0x09, 40)

	cases := []struct {
		name string
		ip   string
		body []byte
		want int
	}{
		{"short", "10.0.0.1:1", make([]byte, 12), http.StatusBadRequest},
		{"bad_magic", "10.0.0.2:1", badMagic, http.StatusBadRequest},
		{"bad_ver", "10.0.0.3:1", badVer, http.StatusBadRequest},
		{"bad_purpose", "10.0.0.4:1", badPurpose, http.StatusBadRequest},
		{"oversized", "10.0.0.5:1", makeTestEnvelope(0x02, MaxPasteBytes), http.StatusRequestEntityTooLarge},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(tc.body))
		req.RemoteAddr = tc.ip
		srv.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, rec.Code, tc.want)
		}
	}

	// Rate limit: 2 allowed, 3rd returns 429.
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
		req.RemoteAddr = "198.51.100.9:1"
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("attempt %d: got %d", i+1, rec.Code)
		}
	}
	limRec := httptest.NewRecorder()
	limReq := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	limReq.RemoteAddr = "198.51.100.9:1"
	srv.ServeHTTP(limRec, limReq)
	if limRec.Code != http.StatusTooManyRequests {
		body, _ := io.ReadAll(limRec.Body)
		t.Fatalf("expected 429, got %d body=%s", limRec.Code, string(body))
	}
}

type trackingReader struct {
	data []byte
	pos  int
	read int
}

func (tr *trackingReader) Read(p []byte) (int, error) {
	if tr.pos >= len(tr.data) {
		return 0, io.EOF
	}
	n := copy(p, tr.data[tr.pos:])
	tr.pos += n
	tr.read += n
	return n, nil
}

func TestRelayEarlySixByteRejection(t *testing.T) {
	srv := NewServer(Config{SweepInterval: time.Hour})
	defer srv.Close()

	bad := make([]byte, 100000)
	copy(bad[:6], []byte{'B', 'A', 'D', '!', 0x01, 0x02})
	tr := &trackingReader{data: bad}
	req := httptest.NewRequest(http.MethodPost, "/v1/pastes", tr)
	req.RemoteAddr = "192.0.2.50:1234"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on bad magic, got %d", rec.Code)
	}
	if tr.read > 6 {
		t.Fatalf("expected early rejection after <=6 bytes, read %d bytes", tr.read)
	}
}

func TestRelayPerIPStorageQuota(t *testing.T) {
	srv := NewServer(Config{
		MaxTotalBytes:   1024 * 1024,
		MaxBytesPerIP:   200,
		MaxEntriesPerIP: 2,
		RateMaxWrites:   20,
		SweepInterval:   time.Hour,
	})
	defer srv.Close()

	// Entry quota: 2 allowed, 3rd from same IP returns 429.
	var firstID string
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40))) // 58 bytes
		req.RemoteAddr = "203.0.113.10:1234"
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("entry %d: got %d body=%s", i+1, rec.Code, rec.Body.String())
		}
		if i == 0 {
			var created struct {
				ID string `json:"id"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &created)
			firstID = created.ID
		}
	}
	recOver := httptest.NewRecorder()
	reqOver := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	reqOver.RemoteAddr = "203.0.113.10:1234"
	srv.ServeHTTP(recOver, reqOver)
	if recOver.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on per-IP entry quota, got %d", recOver.Code)
	}

	// Different IP is unaffected.
	recOther := httptest.NewRecorder()
	reqOther := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 150))) // 168 bytes
	reqOther.RemoteAddr = "203.0.113.11:1234"
	srv.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusCreated {
		t.Fatalf("other IP should succeed, got %d", recOther.Code)
	}
	// Byte quota for 203.0.113.11 (168 + 58 > 200).
	recByteOver := httptest.NewRecorder()
	reqByteOver := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	reqByteOver.RemoteAddr = "203.0.113.11:1234"
	srv.ServeHTTP(recByteOver, reqByteOver)
	if recByteOver.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on per-IP byte quota, got %d", recByteOver.Code)
	}

	// Deleting one entry from 203.0.113.10 frees quota cleanly.
	delRec := httptest.NewRecorder()
	delReq := httptest.NewRequest(http.MethodDelete, "/v1/pastes/"+firstID, nil)
	delReq.RemoteAddr = "203.0.113.10:1234"
	srv.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status=%d", delRec.Code)
	}
	recAfter := httptest.NewRecorder()
	reqAfter := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	reqAfter.RemoteAddr = "203.0.113.10:1234"
	srv.ServeHTTP(recAfter, reqAfter)
	if recAfter.Code != http.StatusCreated {
		t.Fatalf("expected 201 after delete freed quota, got %d", recAfter.Code)
	}
}

func TestRelayProxyHeaderTrustAndIPv6Slash64(t *testing.T) {
	// Untrusted by default: spoofed CF-Connecting-IP and X-Forwarded-For are ignored.
	untrusted := NewServer(Config{RateMaxWrites: 1, SweepInterval: time.Hour})
	defer untrusted.Close()
	r1 := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	r1.RemoteAddr = "198.51.100.20:1"
	r1.Header.Set("CF-Connecting-IP", "1.1.1.1")
	r1.Header.Set("X-Forwarded-For", "2.2.2.2")
	rec1 := httptest.NewRecorder()
	untrusted.ServeHTTP(rec1, r1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("first request got %d", rec1.Code)
	}
	r2 := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	r2.RemoteAddr = "198.51.100.20:2"
	r2.Header.Set("CF-Connecting-IP", "3.3.3.3")
	r2.Header.Set("X-Forwarded-For", "4.4.4.4")
	rec2 := httptest.NewRecorder()
	untrusted.ServeHTTP(rec2, r2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected spoofed proxy headers to be ignored and hit 429, got %d", rec2.Code)
	}

	// Trusted XFF uses rightmost valid hop and ignores spoofed leftmost.
	trustedXFF := NewServer(Config{TrustXForwardedFor: true, RateMaxWrites: 1, SweepInterval: time.Hour})
	defer trustedXFF.Close()
	xr1 := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	xr1.RemoteAddr = "10.0.0.1:1"
	xr1.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.55")
	xrec1 := httptest.NewRecorder()
	trustedXFF.ServeHTTP(xrec1, xr1)
	if xrec1.Code != http.StatusCreated {
		t.Fatalf("xff 1 got %d", xrec1.Code)
	}
	xr2 := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	xr2.RemoteAddr = "10.0.0.1:2"
	xr2.Header.Set("X-Forwarded-For", "9.9.9.9, 203.0.113.55")
	xrec2 := httptest.NewRecorder()
	trustedXFF.ServeHTTP(xrec2, xr2)
	if xrec2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected XFF rightmost hop rate limit 429, got %d", xrec2.Code)
	}

	// Trusted CF-Connecting-IP normalizes IPv6 to /64 and isolates IPv6 floods from IPv4.
	trustedCF := NewServer(Config{TrustCFConnectingIP: true, RateMaxWrites: 1, SweepInterval: time.Hour})
	defer trustedCF.Close()
	v6a := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	v6a.Header.Set("CF-Connecting-IP", "2001:db8:1:2::1")
	v6recA := httptest.NewRecorder()
	trustedCF.ServeHTTP(v6recA, v6a)
	if v6recA.Code != http.StatusCreated {
		t.Fatalf("v6a got %d", v6recA.Code)
	}
	v6b := httptest.NewRequest(http.MethodPost, "/v1/pastes", bytes.NewReader(makeTestEnvelope(0x02, 40)))
	v6b.Header.Set("CF-Connecting-IP", "2001:db8:1:2:ffff::9999")
	v6recB := httptest.NewRecorder()
	trustedCF.ServeHTTP(v6recB, v6b)
	if v6recB.Code != http.StatusTooManyRequests {
		t.Fatalf("expected same /64 to hit 429, got %d", v6recB.Code)
	}

	// Fill IPv6 rate-limit map to capacity; IPv4 must remain completely unaffected.
	now := time.Now()
	for i := 0; i < maxRateBucketsFamily; i++ {
		ip := fmt.Sprintf("2001:db8:%x::/64", i+10)
		trustedCF.allow(ip, true, "write", now)
	}
	if !trustedCF.allow("192.0.2.200", false, "write", now) {
		t.Fatal("IPv6 flood must not lock out IPv4 rate-limit buckets")
	}
}
