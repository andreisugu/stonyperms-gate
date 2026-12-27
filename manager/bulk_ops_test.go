package manager

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
	"github.com/andreisugu/stonyperms-gate/storage"
)

func TestSearchBulkUpdateExportImportAndTracks(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := storage.NewJSONStorage(filepath.Join(tmpDir, "sp"))
	if err != nil {
		t.Fatalf("NewJSONStorage: %v", err)
	}
	mgr, err := New(store)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer mgr.Close()

	_, _ = mgr.CreateGroup("vip", 100, "&a[VIP]")
	_, _ = mgr.CreateGroup("mvp", 200, "&b[MVP]")
	tr, _ := mgr.CreateTrack("donors")
	trCopy := mgr.GetTrackCopy(tr.Name)
	trCopy.Append("default")
	trCopy.Append("vip")
	trCopy.Append("mvp")
	_ = mgr.SaveTrack(trCopy)

	uid := uuid.New()
	_ = mgr.GetOrCreateUser(uid, "ParityUser")
	if _, err := mgr.SetUserTrackGroup(uid, "donors", "vip", nil, "Console"); err != nil {
		t.Fatalf("SetUserTrackGroup: %v", err)
	}

	// Search by permission and group.<name>
	u := mgr.GetUserCopy(uid)
	n := model.NewNode("essentials.home", true)
	n.Contexts = map[string]string{"server": "survival"}
	u.AddNode(n)
	_ = mgr.SaveUser(u)

	searchPerm := mgr.Search("essentials.home")
	if len(searchPerm.UserHits) != 1 || searchPerm.UserHits[0].Target != "ParityUser" {
		t.Fatalf("unexpected permission search result: %+v", searchPerm)
	}
	searchGroup := mgr.Search("group.vip")
	if len(searchGroup.UserHits) == 0 {
		t.Fatalf("expected user hit for group.vip")
	}

	// BulkUpdate permission rename
	sum, err := mgr.BulkUpdate(BulkUpdateOptions{
		Scope:  "users",
		Action: "update",
		Field:  "permission",
		Value:  "essential_commands.home",
		Constraints: []BulkConstraint{
			{Field: "permission", Operator: "==", Pattern: "essentials.home"},
			{Field: "server", Operator: "==", Pattern: "survival"},
		},
	}, "Console")
	if err != nil {
		t.Fatalf("BulkUpdate: %v", err)
	}
	if sum.UsersChanged != 1 || sum.NodesAffected != 1 {
		t.Fatalf("unexpected bulk summary: %+v", sum)
	}
	if got := mgr.Search("essential_commands.home"); len(got.UserHits) != 1 {
		t.Fatalf("expected updated node in search, got %+v", got)
	}

	// Export and Import into a clean second manager
	if _, _, err := mgr.ExportToFile("backup.json.gz", "Console"); err != nil {
		t.Fatalf("ExportToFile: %v", err)
	}

	secondDir := t.TempDir()
	secondStore, _ := storage.NewJSONStorage(filepath.Join(secondDir, "sp2"))
	secondMgr, err := New(secondStore)
	if err != nil {
		t.Fatalf("New secondMgr: %v", err)
	}
	defer secondMgr.Close()
	secondMgr.SetExportDir(mgr.ExportDir())

	imp, err := secondMgr.ImportFromFile("backup", true, "Console")
	if err != nil {
		t.Fatalf("ImportFromFile: %v", err)
	}
	if imp.Users != 1 || secondMgr.GetUserByName("ParityUser") == nil {
		t.Fatalf("expected ParityUser imported into secondMgr, got %+v", imp)
	}

	// ClearUserTrack removes track membership & resets PrimaryGroup
	if _, cleared, err := mgr.ClearUserTrack(uid, "donors", nil, "Console"); err != nil || !cleared {
		t.Fatalf("ClearUserTrack failed: cleared=%v err=%v", cleared, err)
	}
	if got := mgr.GetUser(uid); got.PrimaryGroup != "default" {
		t.Fatalf("expected primary group reset to default, got %q", got.PrimaryGroup)
	}
}

func TestImportBundleRejectsTransitiveCycle(t *testing.T) {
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
		t.Fatal(err)
	}
	mgr.SetExportDir(exportDir)

	cyclicBundle := `{
  "schemaVersion": 1,
  "groups": [
    { "name": "a", "parents": [{ "group": "b" }] },
    { "name": "b", "parents": [{ "group": "c" }] },
    { "name": "c", "parents": [{ "group": "a" }] }
  ],
  "tracks": [],
  "users": []
}`
	if err := os.WriteFile(filepath.Join(exportDir, "cycle.json"), []byte(cyclicBundle), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportFromFile("cycle.json", false, "tester"); !errors.Is(err, ErrInheritanceCycle) {
		t.Fatalf("expected ErrInheritanceCycle, got %v", err)
	}
}

func TestImportLuckPermsOmittedPrimaryGroupAndLongAffix(t *testing.T) {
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

	mgr.SetDefaultGroup("member")
	exportDir := filepath.Join(dir, "exports")
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mgr.SetExportDir(exportDir)

	longPrefix := strings.Repeat("x", 200)
	lpJSON := `{
  "metadata": { "generatedBy": "Console" },
  "groups": {
    "member": { "nodes": [{ "type": "weight", "key": "weight.1", "value": true }] },
    "grad": {
      "nodes": [
        { "type": "weight", "key": "weight.20", "value": true },
        { "type": "prefix", "key": "prefix.20.` + longPrefix + `", "value": true }
      ]
    }
  },
  "tracks": { "ladder": { "groups": ["member", "grad"] } },
  "users": {
    "11111111-2222-3333-4444-555555555555": {
      "username": "NoPrimary",
      "nodes": [{ "type": "permission", "key": "test.ok", "value": true }]
    }
  }
}`
	if err := os.WriteFile(filepath.Join(exportDir, "lp-long.json"), []byte(lpJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	summary, err := mgr.ImportFromFile("lp-long.json", true, "tester")
	if err != nil {
		t.Fatalf("ImportFromFile lp-long.json: %v", err)
	}
	if summary.Tracks != 1 || mgr.GetTrack("ladder") == nil || len(mgr.GetTrack("ladder").Groups) != 2 {
		t.Fatalf("expected track ladder preserved, got %+v", mgr.GetTrack("ladder"))
	}
	grad := mgr.GetGroup("grad")
	if grad == nil || len(grad.Prefixes) != 1 || len(grad.Prefixes[0].Value) != 200 {
		t.Fatalf("expected 200-byte prefix preserved, got %+v", grad)
	}
	u := mgr.GetUser(uuid.MustParse("11111111-2222-3333-4444-555555555555"))
	if u == nil || u.PrimaryGroup != "member" {
		t.Fatalf("expected omitted primaryGroup to default to configured 'member', got %+v", u)
	}

	tooLongPrefix := strings.Repeat("y", 257)
	lpTooLong := strings.Replace(lpJSON, longPrefix, tooLongPrefix, 1)
	if err := os.WriteFile(filepath.Join(exportDir, "lp-toolong.json"), []byte(lpTooLong), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportFromFile("lp-toolong.json", false, "tester"); err == nil {
		t.Fatal("expected 257-byte prefix to be rejected")
	}
}
