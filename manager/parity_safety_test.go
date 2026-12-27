package manager

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
	"github.com/andreisugu/stonyperms-gate/storage"
)

func TestTransitiveInheritanceCycleDetection(t *testing.T) {
	mgr := newWebTestManager(t)
	for _, name := range []string{"a", "b", "c"} {
		if _, _, err := mgr.CreateGroupWithActor(name, 10, "", "test"); err != nil {
			t.Fatalf("create group %s: %v", name, err)
		}
	}

	a := mgr.GetGroupCopy("a")
	a.AddParent(model.NewInheritance("b"))
	if err := mgr.SaveGroup(a); err != nil {
		t.Fatalf("save a->b: %v", err)
	}
	b := mgr.GetGroupCopy("b")
	b.AddParent(model.NewInheritance("a"))
	if err := mgr.SaveGroup(b); !errors.Is(err, ErrInheritanceCycle) {
		t.Fatalf("expected ErrInheritanceCycle for b->a, got %v", err)
	}

	if _, _, err := mgr.CreateTrackWithActor("rank", []string{"a", "b"}, "test"); err != nil {
		t.Fatalf("create track: %v", err)
	}
	if _, err := mgr.SetGroupTrackParent("b", "rank", "a", nil, "test"); !errors.Is(err, ErrInheritanceCycle) {
		t.Fatalf("expected ErrInheritanceCycle from SetGroupTrackParent, got %v", err)
	}
	if _, _, err := mgr.CreateTrackWithActor("solo", []string{"c"}, "test"); err != nil {
		t.Fatalf("create solo track: %v", err)
	}
	if _, err := mgr.SetGroupTrackParent("c", "solo", "c", nil, "test"); !errors.Is(err, ErrInheritanceCycle) {
		t.Fatalf("expected self-parent cycle error, got %v", err)
	}
}

func TestLegacySavePersistsBeforePublishing(t *testing.T) {
	base, err := storage.NewJSONStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := New(failingGroupStorage{StorageProvider: base, err: errors.New("disk full")})
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()

	revBefore := mgr.Revision()
	if err := mgr.SaveGroup(model.NewGroup("ghost", 10)); err == nil {
		t.Fatal("expected SaveGroup persistence failure")
	}
	if mgr.GetGroup("ghost") != nil {
		t.Fatal("SaveGroup published a group after storage failure")
	}
	if mgr.Revision() != revBefore {
		t.Fatalf("revision changed after failed save: %d -> %d", revBefore, mgr.Revision())
	}
}

func TestImportReplaceProtectsConfiguredDefaultGroup(t *testing.T) {
	mgr := newWebTestManager(t)
	if _, _, err := mgr.CreateGroupWithActor("member", 5, "", "test"); err != nil {
		t.Fatal(err)
	}
	mgr.SetDefaultGroup("member")

	exportDir := t.TempDir()
	mgr.SetExportDir(exportDir)
	bundle := ExportBundle{
		SchemaVersion: exportSchemaVersion,
		Groups:        []*model.Group{model.NewGroup("vip", 10)},
		Tracks:        []*model.Track{},
		Users:         []*model.User{},
	}
	data, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(exportDir, "bundle.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportFromFile("bundle", true, "test"); err != nil {
		t.Fatalf("ImportFromFile: %v", err)
	}
	if mgr.GetGroup("member") == nil {
		t.Fatal("configured default group was deleted by import --replace")
	}
	if mgr.GetGroup("default") != nil {
		t.Fatal("hardcoded 'default' group was kept/recreated when configured defaultGroup is 'member'")
	}
}

func TestImportSanitizesEntitiesAndRespectsDefaultGroup(t *testing.T) {
	mgr := newWebTestManager(t)
	if _, _, err := mgr.CreateGroupWithActor("member", 5, "", "test"); err != nil {
		t.Fatal(err)
	}
	mgr.SetDefaultGroup("member")

	exportDir := t.TempDir()
	mgr.SetExportDir(exportDir)

	writeBundle := func(name string, b ExportBundle) {
		t.Helper()
		data, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(exportDir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Invalid group name must be rejected without modifying live state.
	writeBundle("bad-group-name.json", ExportBundle{
		SchemaVersion: exportSchemaVersion,
		Groups:        []*model.Group{model.NewGroup("bad name!", 1)},
	})
	if _, err := mgr.ImportFromFile("bad-group-name.json", false, "test"); err == nil {
		t.Fatal("expected invalid group name import to fail")
	}

	// Oversized displayName (> maxEditorTextLen) must be rejected.
	longGrp := model.NewGroup("vip", 10)
	longGrp.DisplayName = string(bytes.Repeat([]byte("x"), maxEditorTextLen+1))
	writeBundle("bad-display.json", ExportBundle{
		SchemaVersion: exportSchemaVersion,
		Groups:        []*model.Group{longGrp},
	})
	if _, err := mgr.ImportFromFile("bad-display.json", false, "test"); err == nil {
		t.Fatal("expected oversized displayName import to fail")
	}
	if mgr.GetGroup("vip") != nil {
		t.Fatal("failed import mutated live groups")
	}

	// Track referencing unknown group must be rejected.
	badTrack := model.NewTrack("ranks")
	badTrack.Groups = []string{"nonexistent"}
	writeBundle("bad-track.json", ExportBundle{
		SchemaVersion: exportSchemaVersion,
		Groups:        []*model.Group{model.NewGroup("vip", 10)},
		Tracks:        []*model.Track{badTrack},
	})
	if _, err := mgr.ImportFromFile("bad-track.json", false, "test"); err == nil {
		t.Fatal("expected track referencing unknown group to fail")
	}

	// Valid user with empty primaryGroup inherits configured defaultGroup.
	uid := uuid.New()
	u := model.NewUser(uid, "ImportedNoPrimary")
	u.PrimaryGroup = ""
	writeBundle("valid-user.json", ExportBundle{
		SchemaVersion: exportSchemaVersion,
		Groups:        []*model.Group{model.NewGroup("vip", 10)},
		Users:         []*model.User{u},
	})
	if _, err := mgr.ImportFromFile("valid-user.json", false, "test"); err != nil {
		t.Fatalf("valid import failed: %v", err)
	}
	got := mgr.GetUser(uid)
	if got == nil || got.PrimaryGroup != "member" {
		t.Fatalf("expected imported user primaryGroup=member, got %+v", got)
	}
}

func TestImportGzipBombRejected(t *testing.T) {
	mgr := newWebTestManager(t)
	exportDir := t.TempDir()
	mgr.SetExportDir(exportDir)

	var raw bytes.Buffer
	gz := gzip.NewWriter(&raw)
	if _, err := gz.Write(bytes.Repeat([]byte("A"), maxImportFileBytes+1024)); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(exportDir, "bomb.json.gz"), raw.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportFromFile("bomb", false, "test"); err == nil {
		t.Fatal("expected oversized decompressed import to be rejected")
	}
}

func TestSymlinkEscapesRejectedForExportImportAndApplyFile(t *testing.T) {
	mgr := newWebTestManager(t)
	root := t.TempDir()
	exportDir := filepath.Join(root, "exports")
	importDir := filepath.Join(root, "imports")
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(importDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mgr.SetExportDir(exportDir)
	mgr.SetImportDir(importDir)

	outside := filepath.Join(root, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"schemaVersion":1,"groups":[],"tracks":[],"users":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(outside, filepath.Join(exportDir, "escape.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportFromFile("escape", false, "test"); err == nil {
		t.Fatal("expected symlink import to be rejected")
	}

	if err := os.Symlink(outside, filepath.Join(exportDir, "evil.json")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := mgr.ExportToFile("evil", "test"); err == nil {
		t.Fatal("expected symlink export target to be rejected")
	}
	if err := os.Symlink(outside, filepath.Join(exportDir, "good.json.tmp")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := mgr.ExportToFile("good", "test"); err == nil {
		t.Fatal("expected symlink tmp export target to be rejected")
	}

	if err := os.Symlink(outside, filepath.Join(importDir, "payload.spedit")); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ApplyEditFile("test", "payload"); err == nil {
		t.Fatal("expected symlink .spedit read to be rejected")
	}
}

func TestDeleteGroupCascadesReferencesWithoutZombieRevival(t *testing.T) {
	mgr := newWebTestManager(t)
	for _, name := range []string{"vip", "child", "other"} {
		if _, _, err := mgr.CreateGroupWithActor(name, 10, "", "test"); err != nil {
			t.Fatalf("create group %s: %v", name, err)
		}
	}
	child := mgr.GetGroupCopy("child")
	child.AddParent(model.NewInheritance("vip"))
	if err := mgr.SaveGroup(child); err != nil {
		t.Fatalf("save child parent: %v", err)
	}
	if _, _, err := mgr.CreateTrackWithActor("up", []string{"default", "vip", "other"}, "test"); err != nil {
		t.Fatalf("create track: %v", err)
	}
	uid := uuid.New()
	if _, _, _, err := mgr.ResolveOrCreateUser(uid, "CascadeUser", "vip", "test"); err != nil {
		t.Fatalf("create user: %v", err)
	}
	u := mgr.GetUserCopy(uid)
	u.AddParent(model.NewInheritance("vip"))
	if err := mgr.SaveUser(u); err != nil {
		t.Fatalf("save user parent: %v", err)
	}

	if _, err := mgr.DeleteGroupWithActor("vip", "test"); err != nil {
		t.Fatalf("DeleteGroupWithActor: %v", err)
	}

	checkClean := func(stage string) {
		t.Helper()
		gotUser, _, _ := mgr.UserSnapshot(uid)
		if gotUser.PrimaryGroup != "default" {
			t.Fatalf("%s: primaryGroup = %q, want default", stage, gotUser.PrimaryGroup)
		}
		for _, p := range gotUser.Parents {
			if p.Group == "vip" {
				t.Fatalf("%s: user still has dangling vip parent", stage)
			}
		}
		gotChild, ok, _ := mgr.GroupSnapshot("child")
		if !ok {
			t.Fatalf("%s: child group missing", stage)
		}
		for _, p := range gotChild.Parents {
			if p.Group == "vip" {
				t.Fatalf("%s: child group still has dangling vip parent", stage)
			}
		}
		gotTrack, ok, _ := mgr.TrackSnapshot("up")
		if !ok {
			t.Fatalf("%s: track missing", stage)
		}
		for _, g := range gotTrack.Groups {
			if g == "vip" {
				t.Fatalf("%s: track still references vip: %v", stage, gotTrack.Groups)
			}
		}
	}
	checkClean("after delete")

	if _, _, err := mgr.CreateGroupWithActor("vip", 10, "", "test"); err != nil {
		t.Fatalf("recreate vip: %v", err)
	}
	checkClean("after recreate")

	if err := mgr.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	checkClean("after reload")
}

func TestImportRejectsUnsupportedSchemaVersionButAllowsLuckPerms(t *testing.T) {
	mgr := newWebTestManager(t)
	exportDir := t.TempDir()
	mgr.SetExportDir(exportDir)

	for _, sv := range []int{0, 2, 99} {
		data, err := json.Marshal(map[string]any{
			"schemaVersion": sv,
			"groups":        []any{},
			"tracks":        []any{},
			"users":         []any{},
		})
		if err != nil {
			t.Fatal(err)
		}
		name := "bad-schema-" + string(rune('0'+sv)) + ".json"
		if err := os.WriteFile(filepath.Join(exportDir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := mgr.ImportFromFile(name, false, "test"); err == nil {
			t.Fatalf("schemaVersion %d import succeeded, want error", sv)
		}
	}

	valid := ExportBundle{SchemaVersion: 1, Groups: []*model.Group{}, Tracks: []*model.Track{}, Users: []*model.User{}}
	data, err := json.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(exportDir, "valid.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportFromFile("valid.json", false, "test"); err != nil {
		t.Fatalf("valid schemaVersion 1 import failed: %v", err)
	}

	lpData := []byte(`{"groups":{},"tracks":{},"users":{}}`)
	if err := os.WriteFile(filepath.Join(exportDir, "luckperms.json"), lpData, 0o600); err != nil {
		t.Fatal(err)
	}
	summary, err := mgr.ImportFromFile("luckperms.json", false, "test")
	if err != nil {
		t.Fatalf("auto-detected LuckPerms import failed: %v", err)
	}
	if summary.Format != "luckperms" {
		t.Fatalf("LuckPerms import format = %q, want luckperms", summary.Format)
	}
}

func TestPromoteSkipsExpiredAndContextualParents(t *testing.T) {
	mgr := newWebTestManager(t)
	if _, _, err := mgr.CreateGroupWithActor("vip", 10, "", "test"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := mgr.CreateGroupWithActor("admin2", 20, "", "test"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := mgr.CreateTrackWithActor("up", []string{"default", "vip", "admin2"}, "test"); err != nil {
		t.Fatal(err)
	}
	uid := uuid.New()
	if _, _, _, err := mgr.ResolveOrCreateUser(uid, "TrackUser", "default", "test"); err != nil {
		t.Fatal(err)
	}
	u := mgr.GetUserCopy(uid)
	u.PrimaryGroup = "default"
	u.Parents = []model.Inheritance{
		{Group: "vip", Expiry: time.Now().Add(-time.Minute).Unix()},
		{Group: "vip", Contexts: map[string]string{"server": "creative"}},
	}
	if err := mgr.SaveUser(u); err != nil {
		t.Fatal(err)
	}

	updated, from, to, _, err := mgr.PromoteUserByID(uid, "up", "test")
	if err != nil {
		t.Fatalf("promote: %v", err)
	}
	if from != "default" || to != "vip" || updated.PrimaryGroup != "vip" {
		t.Fatalf("promote got from=%q to=%q primary=%q, want default->vip", from, to, updated.PrimaryGroup)
	}
	var newParent *model.Inheritance
	for i := range updated.Parents {
		p := updated.Parents[i]
		if p.Group == "vip" && len(p.Contexts) == 0 && p.Expiry > 0 {
			t.Fatalf("new vip parent inherited expiry from expired parent: %+v", p)
		}
		if p.Group == "vip" && len(p.Contexts) == 0 && p.Expiry == 0 {
			cp := p
			newParent = &cp
		}
	}
	if newParent == nil {
		t.Fatalf("expected permanent global vip parent after promote, got %+v", updated.Parents)
	}
}

func TestApplyEditorPayloadProtectsConfiguredDefaultGroup(t *testing.T) {
	mgr := newWebTestManager(t)
	if _, _, err := mgr.CreateGroupWithActor("member", 5, "", "test"); err != nil {
		t.Fatal(err)
	}
	mgr.SetDefaultGroup("member")
	if _, err := mgr.ApplyEditorPayload("Console", EditorSavePayload{DeletedGroups: []string{"member"}}); !errors.Is(err, ErrCannotDeleteDefault) {
		t.Fatalf("expected ErrCannotDeleteDefault, got %v", err)
	}
}
