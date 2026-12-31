package manager

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
	"github.com/andreisugu/stonyperms-gate/storage"
)

const sampleLuckPermsExportJSON = `{
  "metadata": {
    "generatedBy": "Console",
    "generatedAt": "2026-12-26 10:00:00 UTC"
  },
  "groups": {
    "default": {
      "nodes": [
        { "type": "weight", "key": "weight.10", "value": true },
        { "type": "permission", "key": "essentials.spawn", "value": true }
      ]
    },
    "vip": {
      "nodes": [
        { "type": "weight", "key": "weight.50", "value": true },
        { "type": "display_name", "key": "displayname.VIP+", "value": true },
        { "type": "inheritance", "key": "group.default", "value": true },
        { "type": "prefix", "key": "prefix.50.&6[VIP\\.] ", "value": true },
        { "type": "suffix", "key": "suffix.10. &e★", "value": true, "context": { "server": "hub" } },
        { "type": "meta", "key": "meta.chat\\.color.&a", "value": true },
        { "type": "meta", "key": "meta.home_limit.5", "value": true, "context": { "server": "survival" } },
        { "type": "permission", "key": "essentials.fly", "value": true, "context": { "server": ["hub", "lobby"] } },
        { "type": "permission", "key": "essentials.tnt", "value": false },
        { "type": "regex_permission", "key": "r=essentials\\.home\\..*", "value": true }
      ]
    }
  },
  "tracks": {
    "donors": {
      "groups": ["default", "vip"]
    }
  },
  "users": {
    "e6b5c088-0680-44df-9e1b-9bf9dc792290": {
      "username": "Alex",
      "primaryGroup": "vip",
      "nodes": [
        { "type": "inheritance", "key": "group.vip", "value": true, "expiry": 1999999999 },
        { "type": "permission", "key": "worldedit.wand", "value": true }
      ]
    }
  }
}`

func TestConvertLuckPermsUppercaseRegexPrefixPreservesPatternCase(t *testing.T) {
	raw := []byte(`{"groups":{"vip":{"nodes":[{"type":"regex_permission","key":"R=kit\\D","value":true}]}}}`)
	bundle, err := ConvertLuckPermsExport(raw)
	if err != nil {
		t.Fatalf("ConvertLuckPermsExport: %v", err)
	}
	if len(bundle.Groups) != 1 || len(bundle.Groups[0].Nodes) != 1 {
		t.Fatalf("unexpected converted groups: %+v", bundle.Groups)
	}
	node := bundle.Groups[0].Nodes[0]
	if node.Key != `r=kit\D` {
		t.Fatalf("converted regex key = %q, want %q", node.Key, `r=kit\D`)
	}
	if matched, _, _ := model.EvaluateNodeMatch(node.Key, "kitA"); !matched {
		t.Fatalf("uppercase-prefix regex %q did not match kitA", node.Key)
	}
	if matched, _, _ := model.EvaluateNodeMatch(node.Key, "kit1"); matched {
		t.Fatalf("regex %q lost its uppercase \\D pattern case and matched kit1", node.Key)
	}
}

func TestConvertAndImportLuckPermsExportGzip(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewJSONStorage(dir)
	if err != nil {
		t.Fatalf("NewJSONStorage: %v", err)
	}
	mgr, err := New(store)
	if err != nil {
		t.Fatalf("manager.New: %v", err)
	}
	defer mgr.Close()

	exportDir := filepath.Join(dir, "exports")
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		t.Fatalf("mkdir exports: %v", err)
	}
	mgr.SetExportDir(exportDir)

	var gzBuf bytes.Buffer
	gz := gzip.NewWriter(&gzBuf)
	if _, err := gz.Write([]byte(sampleLuckPermsExportJSON)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	if err := os.WriteFile(filepath.Join(exportDir, "lp-backup.json.gz"), gzBuf.Bytes(), 0o600); err != nil {
		t.Fatalf("write lp-backup.json.gz: %v", err)
	}

	summary, err := mgr.ImportFromFile("lp-backup.json.gz", true, "Console")
	if err != nil {
		t.Fatalf("ImportFromFile(luckperms): %v", err)
	}
	if summary.Format != "luckperms" {
		t.Fatalf("summary.Format = %q, want luckperms", summary.Format)
	}
	if summary.Groups != 2 || summary.Tracks != 1 || summary.Users != 1 {
		t.Fatalf("unexpected counts: %+v", summary)
	}

	vip := mgr.GetGroup("vip")
	if vip == nil {
		t.Fatal("vip group missing")
	}
	if vip.Weight != 50 || vip.DisplayName != "VIP+" {
		t.Fatalf("vip weight=%d displayName=%q, want 50 / VIP+", vip.Weight, vip.DisplayName)
	}
	if len(vip.Prefixes) != 1 || vip.Prefixes[0].Priority != 50 || vip.Prefixes[0].Value != "&6[VIP.] " {
		t.Fatalf("unexpected vip prefixes: %+v", vip.Prefixes)
	}
	if vip.Meta["chat.color"] != "&a" {
		t.Fatalf("vip meta[chat.color] = %q, want &a", vip.Meta["chat.color"])
	}

	alexID := uuid.MustParse("e6b5c088-0680-44df-9e1b-9bf9dc792290")
	alex := mgr.GetUser(alexID)
	if alex == nil {
		t.Fatal("Alex user missing after import")
	}
	rawGroups, _ := mgr.GroupsSnapshot()
	groupsMap := make(map[string]*model.Group, len(rawGroups))
	for _, g := range rawGroups {
		if g != nil {
			groupsMap[g.Name] = g
		}
	}
	// Multi-context server=["hub","lobby"] should grant essentials.fly in both hub and lobby, not survival.
	now := time.Unix(1_800_000_000, 0)
	if got := mgr.Engine().EvaluateAt(alex, groupsMap, "essentials.fly", map[string]string{"server": "hub"}, now).Result; got != model.True {
		t.Fatalf("essentials.fly on hub = %v, want true", got)
	}
	if got := mgr.Engine().EvaluateAt(alex, groupsMap, "essentials.fly", map[string]string{"server": "lobby"}, now).Result; got != model.True {
		t.Fatalf("essentials.fly on lobby = %v, want true", got)
	}
	if got := mgr.Engine().EvaluateAt(alex, groupsMap, "essentials.fly", map[string]string{"server": "survival"}, now).Result; got != model.Undefined {
		t.Fatalf("essentials.fly on survival = %v, want undefined", got)
	}
	if got := mgr.Engine().EvaluateAt(alex, groupsMap, "essentials.home.base", nil, now).Result; got != model.True {
		t.Fatalf("regex essentials.home.base = %v, want true", got)
	}
	if got := mgr.Engine().EvaluateAt(alex, groupsMap, "essentials.tnt", nil, now).Result; got != model.False {
		t.Fatalf("negated essentials.tnt = %v, want false", got)
	}
	if got := mgr.Engine().EvaluateAt(alex, groupsMap, "worldedit.wand", nil, now).Result; got != model.True {
		t.Fatalf("direct worldedit.wand = %v, want true", got)
	}
}
