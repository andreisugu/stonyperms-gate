package relay_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreisugu/stonyperms-gate/manager"
)

func pickFreePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen free port: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func waitForRelayHealth(t *testing.T, baseURL string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 500 * time.Millisecond}
	for time.Now().Before(deadline) {
		resp, err := client.Get(baseURL + "/v1/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("stonyperms-relay did not become healthy at %s within %s", baseURL, timeout)
}

func TestLiveRelayCrossLanguageE2E(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node binary not available; skipping cross-language WebCrypto E2E test")
	}

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	tmpDir := t.TempDir()
	relayBin := filepath.Join(tmpDir, "stonyperms-relay")
	buildCmd := exec.Command("go", "build", "-o", relayBin, "./cmd/stonyperms-relay")
	buildCmd.Dir = repoRoot
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build stonyperms-relay: %v\n%s", err, out)
	}

	port := pickFreePort(t)
	listenAddr := fmt.Sprintf("127.0.0.1:%d", port)
	baseURL := "http://" + listenAddr

	relayCtx, cancelRelay := context.WithCancel(context.Background())
	defer cancelRelay()
	relayCmd := exec.CommandContext(relayCtx, relayBin, "-listen", listenAddr, "-ttl-seconds", "300")
	var relayLogs bytes.Buffer
	relayCmd.Stdout = &relayLogs
	relayCmd.Stderr = &relayLogs
	if err := relayCmd.Start(); err != nil {
		t.Fatalf("start stonyperms-relay: %v", err)
	}
	defer func() {
		cancelRelay()
		_ = relayCmd.Wait()
	}()

	waitForRelayHealth(t, baseURL, 5*time.Second)

	client, err := manager.NewPasteRelayClient(baseURL)
	if err != nil {
		t.Fatalf("NewPasteRelayClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 1. Go seals & uploads 0x01 (editor-session), 0x03 (tree-session), 0x04 (verbose-session).
	editorJSON := []byte(`{"token":"portable","metadata":{"commandAlias":"sp","actor":"GateE2E","defaultGroup":"default","liveSave":false},"groups":[{"name":"vip","weight":50,"nodes":[{"key":"e2e.seed","value":true}]}],"tracks":[],"users":[],"knownPermissions":["e2e.seed","e2e.applied"],"potentialContexts":{}}`)
	treeJSON := []byte(`{"metadata":{"uploadedBy":"GateE2E","root":"."},"permissions":["gate.command.server","e2e.applied"]}`)
	verboseJSON := []byte(`{"metadata":{"uploadedBy":"GateE2E","totalCount":1},"entries":[{"subject":"Alex","permission":"e2e.applied","result":"true","source":"group:vip"}]}`)

	edID, edKey, err := client.Upload(ctx, manager.PastePurposeEditorSession, editorJSON)
	if err != nil {
		t.Fatalf("upload 0x01: %v\nrelay logs:\n%s", err, relayLogs.String())
	}
	treeID, treeKey, err := client.Upload(ctx, manager.PastePurposeTreeSession, treeJSON)
	if err != nil {
		t.Fatalf("upload 0x03: %v", err)
	}
	verbID, verbKey, err := client.Upload(ctx, manager.PastePurposeVerboseSession, verboseJSON)
	if err != nil {
		t.Fatalf("upload 0x04: %v", err)
	}

	// 2. Node WebCrypto (using real functions from web/app.js) fetches all 3, verifies exact JSON,
	//    seals a 0x02 (editor-apply) edit, uploads it to the real relay, and returns p1_<id>.<key>.
	applyPayload := `{"groups":[{"name":"vip","weight":50,"nodes":[{"key":"e2e.seed","value":true},{"key":"e2e.applied","value":true}]}],"tracks":[],"users":[],"deletedGroups":[],"deletedTracks":[],"deletedUsers":[],"baseRevision":0,"actor":"BrowserE2E"}`
	nodeScript := filepath.Join(tmpDir, "e2e_client.mjs")
	scriptSrc := fmt.Sprintf(`
import assert from "node:assert/strict";
import { webcrypto } from "node:crypto";
import fs from "node:fs";
import vm from "node:vm";

const appJs = fs.readFileSync(%q, "utf8");
function extract(name) {
  for (const re of [new RegExp("async\\s+function\\s+" + name + "\\s*\\("), new RegExp("function\\s+" + name + "\\s*\\(")]) {
    const m = re.exec(appJs);
    if (!m) continue;
    let i = appJs.indexOf("{", m.index);
    let depth = 0;
    let q = "";
    for (; i < appJs.length; i++) {
      const ch = appJs[i];
      if (q) {
        if (ch === "\\") { i++; continue; }
        if (ch === q) q = "";
        continue;
      }
      if (ch === "'" || ch === '"' || ch === "` + "`" + `") { q = ch; continue; }
      if (ch === "/" && appJs[i + 1] === "/") { i = appJs.indexOf("\n", i); continue; }
      if (ch === "/" && appJs[i + 1] === "*") { i = appJs.indexOf("*/", i + 2) + 1; continue; }
      if (ch === "{") depth++;
      else if (ch === "}" && --depth === 0) return appJs.slice(m.index, i + 1);
    }
  }
  throw new Error("missing " + name);
}
const consts = ["SP1E_MIN_BYTES", "SP1E_MAX_BYTES", "SP1E_MAX_SESSION_JSON_BYTES", "SP1E_MAX_APPLY_JSON_BYTES"]
  .map(n => appJs.match(new RegExp("const " + n + " = [^;]+;"))[0]);
const helpers = vm.runInNewContext([
  ...consts,
  extract("bytesToBase64Url"),
  extract("base64UrlToBytes"),
  extract("decodeStrictPasteKey"),
  extract("gzipBytes"),
  extract("gunzipBytesCapped"),
  extract("sealSp1eEnvelope"),
  extract("openSp1eEnvelope"),
  "({ bytesToBase64Url, decodeStrictPasteKey, sealSp1eEnvelope, openSp1eEnvelope })"
].join("\n;\n"), {
  crypto: webcrypto, TextEncoder, TextDecoder, Uint8Array, Response,
  CompressionStream, DecompressionStream, btoa, atob,
});

const relay = %q;
async function check(id, keyB64, purpose, expectedJson) {
  const resp = await fetch(relay + "/v1/pastes/" + id);
  assert.equal(resp.status, 200);
  const raw = new Uint8Array(await resp.arrayBuffer());
  const got = await helpers.openSp1eEnvelope(raw, helpers.decodeStrictPasteKey(keyB64), purpose, 4 * 1024 * 1024);
  assert.equal(got, expectedJson);
}
await check(%q, %q, 0x01, %q);
await check(%q, %q, 0x03, %q);
await check(%q, %q, 0x04, %q);

const applyKey = webcrypto.getRandomValues(new Uint8Array(32));
const applyEnv = await helpers.sealSp1eEnvelope(0x02, applyKey, %q);
const post = await fetch(relay + "/v1/pastes", {
  method: "POST",
  headers: { "Content-Type": "application/octet-stream" },
  body: applyEnv,
});
assert.equal(post.status, 201);
const created = await post.json();
console.log("p1_" + created.id + "." + helpers.bytesToBase64Url(applyKey));
`,
		filepath.Join(repoRoot, "web", "app.js"),
		baseURL,
		edID, edKey, string(editorJSON),
		treeID, treeKey, string(treeJSON),
		verbID, verbKey, string(verboseJSON),
		applyPayload,
	)
	if err := os.WriteFile(nodeScript, []byte(scriptSrc), 0o600); err != nil {
		t.Fatalf("write node e2e script: %v", err)
	}

	nodeCmd := exec.CommandContext(ctx, nodeBin, nodeScript)
	nodeOut, err := nodeCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node WebCrypto E2E failed: %v\noutput:\n%s\nrelay logs:\n%s", err, nodeOut, relayLogs.String())
	}
	applyCode := strings.TrimSpace(string(nodeOut))
	applyID, applyKey, ok := manager.ParsePasteApplyCode(applyCode)
	if !ok {
		t.Fatalf("invalid apply code returned by node: %q", applyCode)
	}

	// 3. Go downloads & decrypts 0x02 apply paste from the real relay and verifies the exact edit.
	gotApply, err := client.Download(ctx, applyID, applyKey, manager.PastePurposeEditorApply, manager.MaxPasteApplyJSONBytes)
	if err != nil {
		t.Fatalf("download 0x02: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(gotApply, &parsed); err != nil {
		t.Fatalf("unmarshal apply JSON: %v", err)
	}
	if string(gotApply) != applyPayload {
		t.Fatalf("apply payload mismatch:\ngot:  %s\nwant: %s", gotApply, applyPayload)
	}

	// 4. Go deletes the 0x02 apply paste and verifies subsequent GET returns 404 (ErrPasteNotFound).
	client.DeleteApplyPaste(ctx, applyID)

	_, err = client.Download(ctx, applyID, applyKey, manager.PastePurposeEditorApply, manager.MaxPasteApplyJSONBytes)
	if !errors.Is(err, manager.ErrPasteNotFound) {
		t.Fatalf("expected ErrPasteNotFound after deleting 0x02 paste, got: %v", err)
	}

	// Session views (0x01) must remain readable (and relay must refuse DELETE on 0x01).
	delReq, _ := http.NewRequestWithContext(ctx, http.MethodDelete, baseURL+"/v1/pastes/"+edID, nil)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("delete 0x01 request: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 deleting 0x01 paste, got %d", delResp.StatusCode)
	}
}
