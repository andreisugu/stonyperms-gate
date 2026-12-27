package manager

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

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
