package stonyperms

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robinbraemer/event"
	javaConfig "go.minekube.com/gate/pkg/edition/java/config"
	"go.minekube.com/gate/pkg/edition/java/proxy"
)

func freeLoopbackAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen 127.0.0.1:0: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

// TestRealGateProxyPluginBootSmoke boots a real Minekube Gate proxy.Proxy with
// stonyperms.Plugin registered and verifies end-to-end plugin initialization:
// SQLite storage, /spg + /stonypermsgate command registration on Gate's brigodier
// dispatcher (without shadowing backend /sp or /stonyperms), HTTP auth tiers
// (401/403/200), live write tier, injected web UI version, SSE connected frame,
// and clean context-cancelled shutdown.
func TestRealGateProxyPluginBootSmoke(t *testing.T) {
	tmpDir := t.TempDir()
	apiAddr := freeLoopbackAddr(t)
	readToken := "gate-smoke-read-token-0123456789abcdef"
	writeToken := "gate-smoke-write-token-fedcba9876543210"

	readTokenPath := filepath.Join(tmpDir, "api.token")
	writeTokenPath := filepath.Join(tmpDir, "api-write.token")
	if err := os.WriteFile(readTokenPath, []byte(readToken+"\n"), 0o600); err != nil {
		t.Fatalf("write read token: %v", err)
	}
	if err := os.WriteFile(writeTokenPath, []byte(writeToken+"\n"), 0o600); err != nil {
		t.Fatalf("write write token: %v", err)
	}

	cfgPath := filepath.Join(tmpDir, "stonyperms.toml")
	dataDir := filepath.Join(tmpDir, "data")
	tomlCfg := fmt.Sprintf(`config_version = %d
storage_type = "sqlite"
storage_dir = %q
default_group = "default"
enable_audit_log = true
apply_gate_permissions = true
apply_server_contexts = true
api_enabled = true
api_listen = %q
api_token_file = %q
api_write_enabled = true
api_write_token_file = %q
api_sse_enabled = true
`, CurrentConfigVersion, dataDir, apiAddr, readTokenPath, writeTokenPath)
	if err := os.WriteFile(cfgPath, []byte(tomlCfg), 0o600); err != nil {
		t.Fatalf("write stonyperms.toml: %v", err)
	}
	t.Setenv("STONYPERMS_CONFIG", cfgPath)

	// Register our plugin alongside Gate's real proxy constructor.
	origPlugins := append([]proxy.Plugin(nil), proxy.Plugins...)
	proxy.Plugins = []proxy.Plugin{Plugin}
	defer func() { proxy.Plugins = origPlugins }()

	gateCfg := javaConfig.DefaultConfig
	gateCfg.OnlineMode = false
	gateCfg.Bind = freeLoopbackAddr(t)

	p, err := proxy.New(proxy.Options{
		Config:   &gateCfg,
		EventMgr: event.New(),
	})
	if err != nil {
		t.Fatalf("proxy.New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := Plugin.Init(ctx, p); err != nil {
		t.Fatalf("Plugin.Init against real Gate proxy: %v", err)
	}

	// 1. Manager & seeded groups
	mgr := GetManager()
	if mgr == nil {
		t.Fatal("GetManager() returned nil after Plugin.Init")
	}
	if mgr.GetGroup("default") == nil || mgr.GetGroup("admin") == nil {
		t.Fatalf("expected seeded default and admin groups")
	}

	// 2. Real Gate brigodier command registration (proxy-only aliases, never shadowing backend /sp or /stonyperms)
	for _, alias := range []string{"spg", "stonypermsgate"} {
		if !p.Command().Has(alias) {
			t.Fatalf("expected Gate command manager to register /%s", alias)
		}
	}
	for _, forbidden := range []string{"sp", "stonyperms", "perm", "perms", "spb", "spv"} {
		if p.Command().Has(forbidden) {
			t.Fatalf("Gate command manager must not shadow backend/other-proxy command /%s", forbidden)
		}
	}

	// 3. Live HTTP API spawned by Plugin.Init
	baseURL := "http://" + apiAddr
	client := &http.Client{Timeout: 5 * time.Second}

	// Wait briefly for listener bind
	var lastErr error
	for i := 0; i < 30; i++ {
		resp, err := client.Get(baseURL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				lastErr = nil
				break
			}
			lastErr = fmt.Errorf("healthz status %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		time.Sleep(50 * time.Millisecond)
	}
	if lastErr != nil {
		t.Fatalf("HTTP /healthz never became ready: %v", lastErr)
	}

	// Unauthenticated /v1/health -> 401
	resp, err := client.Get(baseURL + "/v1/health")
	if err != nil {
		t.Fatalf("GET /v1/health: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /v1/health, got %d", resp.StatusCode)
	}

	// Authenticated read /v1/health -> 200
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/v1/health", nil)
	req.Header.Set("Authorization", "Bearer "+readToken)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("GET /v1/health authed: %v", err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		_ = resp.Body.Close()
		t.Fatalf("decode /v1/health: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || health["status"] != "ok" {
		t.Fatalf("unexpected /v1/health response: %d %+v", resp.StatusCode, health)
	}

	// Read token on write route -> 403
	req, _ = http.NewRequest(http.MethodPost, baseURL+"/v1/groups", strings.NewReader(`{"name":"denied","weight":1}`))
	req.Header.Set("Authorization", "Bearer "+readToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("POST /v1/groups with read token: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for read token on POST /v1/groups, got %d", resp.StatusCode)
	}

	// Write token on write route -> 201
	req, _ = http.NewRequest(http.MethodPost, baseURL+"/v1/groups", strings.NewReader(`{"name":"gatesmoke","weight":42}`))
	req.Header.Set("Authorization", "Bearer "+writeToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("POST /v1/groups with write token: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for write token on POST /v1/groups, got %d", resp.StatusCode)
	}
	if mgr.GetGroup("gatesmoke") == nil {
		t.Fatalf("group created via HTTP API not visible in Gate Manager")
	}

	// Embedded StonyPermsWeb /editor injects window.STONYPERMS_VERSION
	resp, err = client.Get(baseURL + "/editor")
	if err != nil {
		t.Fatalf("GET /editor: %v", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(bodyBytes), "window.STONYPERMS_VERSION=") {
		t.Fatalf("unexpected /editor response: status=%d", resp.StatusCode)
	}

	// SSE /v1/events streams initial connected frame
	sseCtx, sseCancel := context.WithTimeout(ctx, 3*time.Second)
	defer sseCancel()
	req, _ = http.NewRequestWithContext(sseCtx, http.MethodGet, baseURL+"/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+readToken)
	resp, err = (&http.Client{}).Do(req)
	if err != nil {
		t.Fatalf("GET /v1/events: %v", err)
	}
	scanner := bufio.NewScanner(resp.Body)
	sawConnected := false
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), "connected") {
			sawConnected = true
			break
		}
	}
	_ = resp.Body.Close()
	if !sawConnected {
		t.Fatalf("did not receive SSE connected frame from /v1/events")
	}

	// 4. SQLite file persisted on disk
	if _, err := os.Stat(filepath.Join(dataDir, "stonyperms.db")); err != nil {
		t.Fatalf("expected sqlite db in %s: %v", dataDir, err)
	}

	cancel()
}
