package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
)

func TestJSONStorageOperations(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "stonyperms_storage_test_*")
	if err != nil {
		t.Fatalf("failed to create tmp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	js, err := NewJSONStorage(filepath.Join(tmpDir, "stonyperms"))
	if err != nil {
		t.Fatalf("failed to init json storage: %v", err)
	}

	bundle, err := js.LoadAll()
	if err != nil {
		t.Fatalf("failed to load all: %v", err)
	}

	// Verify defaults
	def, ok := bundle.Groups["default"]
	if !ok {
		t.Fatalf("expected default group to be created")
	}
	if len(def.Nodes) != 0 {
		t.Fatalf("expected default group to start with no seeded permission nodes, got %+v", def.Nodes)
	}
	if _, ok := bundle.Groups["admin"]; !ok {
		t.Fatalf("expected admin group to be created")
	}
	if _, ok := bundle.Tracks["ranks"]; !ok {
		t.Fatalf("expected ranks track to be created")
	}

	// Test user save and load
	u := model.NewUser(uuid.New(), "Alex")
	u.AddNode(model.NewNode("test.node", true))
	if err := js.SaveUser(u); err != nil {
		t.Fatalf("failed to save user: %v", err)
	}

	reloaded, err := js.LoadAll()
	if err != nil {
		t.Fatalf("failed to reload: %v", err)
	}
	loadedUser, ok := reloaded.Users[u.UUID]
	if !ok {
		t.Fatalf("expected user to be loaded")
	}
	if loadedUser.Username != "Alex" || len(loadedUser.Nodes) != 1 {
		t.Fatalf("mismatched user data: %+v", loadedUser)
	}

	// Test group creation and delete
	modGroup := model.NewGroup("moderator", 50)
	if err := js.SaveGroup(modGroup); err != nil {
		t.Fatalf("failed to save group: %v", err)
	}

	reloaded, _ = js.LoadAll()
	if _, ok := reloaded.Groups["moderator"]; !ok {
		t.Fatalf("expected moderator group in reloaded")
	}

	if err := js.DeleteGroup("moderator"); err != nil {
		t.Fatalf("failed to delete group: %v", err)
	}

	reloaded, _ = js.LoadAll()
	if _, ok := reloaded.Groups["moderator"]; ok {
		t.Fatalf("expected moderator group to be deleted")
	}
}

func TestJSONStorageSurfacesCorruptFiles(t *testing.T) {
	dir := t.TempDir()
	js, err := NewJSONStorage(dir)
	if err != nil {
		t.Fatalf("NewJSONStorage: %v", err)
	}

	groupsPath := filepath.Join(dir, "groups.json")
	const corrupt = "{not valid json"
	if err := os.WriteFile(groupsPath, []byte(corrupt), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := js.LoadAll(); err == nil {
		t.Fatal("expected LoadAll to return an error for corrupt groups.json")
	}
	if err := js.SaveGroup(model.NewGroup("vip", 10)); err == nil {
		t.Fatal("expected SaveGroup to return an error for corrupt groups.json")
	}
	data, err := os.ReadFile(groupsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != corrupt {
		t.Fatal("corrupt groups.json was overwritten with empty state")
	}

	userPath := filepath.Join(dir, "users", uuid.New().String()+".json")
	if err := os.WriteFile(userPath, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := js.LoadAll(); err == nil {
		t.Fatal("expected LoadAll to return an error for corrupt user file")
	}
}

func TestJSONStorageRejectsLiteralNullFiles(t *testing.T) {
	for _, name := range []string{"groups.json", "tracks.json", "logs.json"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			js, err := NewJSONStorage(dir)
			if err != nil {
				t.Fatalf("NewJSONStorage: %v", err)
			}
			target := filepath.Join(dir, name)
			if err := os.WriteFile(target, []byte("  null\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := js.LoadAll(); err == nil {
				t.Fatalf("expected LoadAll to reject literal JSON null in %s", name)
			}
		})
	}
}
