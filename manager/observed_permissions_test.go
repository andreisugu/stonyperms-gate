package manager

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestDefaultKnownPermissionsExcludesThirdPartyPlugins(t *testing.T) {
	known := defaultKnownPermissions()
	for _, forbidden := range []string{
		"bettertab.admin",
		"discord4gate.admin",
		"hybridforwarding.admin",
		"simplewhitelist.admin",
		"skinschanger.admin",
		"smartlimbo.admin",
		"gate.command.alert",
		"gate.command.find",
		"gate.command.ping",
	} {
		if slices.Contains(known, forbidden) {
			t.Fatalf("defaultKnownPermissions should not hardcode %q", forbidden)
		}
	}
	for _, expected := range []string{
		"*",
		"gate.*",
		"gate.command.server",
		"gate.command.glist",
		"gate.command.send",
		"stonyperms.admin",
	} {
		if !slices.Contains(known, expected) {
			t.Fatalf("defaultKnownPermissions missing %q", expected)
		}
	}
}

func TestGatePermissionFuncRecordsObservedPermissions(t *testing.T) {
	mgr := newTestManager(t, nil)
	fn := mgr.GatePermissionFunc(uuid.New(), nil)
	_ = fn("custom.plugin.fly")
	_ = fn("   ")
	_ = fn(strings.Repeat("a", maxEditorPermLen+1))

	observed := mgr.ObservedPermissions()
	if !slices.Contains(observed, "custom.plugin.fly") {
		t.Fatalf("expected observed permission custom.plugin.fly, got %v", observed)
	}
	if len(observed) != 1 {
		t.Fatalf("expected invalid/empty permissions to be skipped, got %v", observed)
	}
}

func TestEditorAndTreeSessionsIncludeObservedAndExcludeRemovedDefaults(t *testing.T) {
	mgr := newWebTestManager(t)
	mgr.SetWebConfig(WebConfig{BaseURL: "http://127.0.0.1:8737", DefaultGroup: "default", LiveSave: true})
	mgr.RecordObservedPermission("obs.plugin.use")
	mgr.RegisterBackendCatalog("survival", []string{"backend.plugin.fly"}, nil)

	editor, err := mgr.CreateEditorSession(WebSessionCreateOptions{
		Actor:        "Tester",
		CommandAlias: "spg",
		TargetType:   "all",
	})
	if err != nil {
		t.Fatalf("CreateEditorSession: %v", err)
	}
	session, ok := mgr.GetEditorSession(editor.Token)
	if !ok {
		t.Fatal("expected editor session to exist")
	}
	for _, want := range []string{"obs.plugin.use", "backend.plugin.fly", "stonyperms.admin", "gate.command.glist"} {
		if !slices.Contains(session.KnownPermissions, want) {
			t.Fatalf("editor knownPermissions missing %q: %v", want, session.KnownPermissions)
		}
	}
	for _, forbidden := range []string{"bettertab.admin", "minecraft.command.gamemode", "gate.command.alert", "gate.command.ping"} {
		if slices.Contains(session.KnownPermissions, forbidden) {
			t.Fatalf("editor knownPermissions must not contain %q", forbidden)
		}
	}

	tree, err := mgr.CreateTreeSessionForPlayer(".", "Tester", "spg", nil, "", nil)
	if err != nil {
		t.Fatalf("CreateTreeSessionForPlayer: %v", err)
	}
	treeData, ok := mgr.GetTreeSession(tree.Token)
	if !ok {
		t.Fatal("expected tree session to exist")
	}
	for _, want := range []string{"obs.plugin.use", "backend.plugin.fly"} {
		if !slices.Contains(treeData.Permissions, want) {
			t.Fatalf("tree permissions missing %q: %v", want, treeData.Permissions)
		}
	}
	for _, forbidden := range []string{"bettertab.admin", "minecraft.command.gamemode", "gate.command.ping"} {
		if slices.Contains(treeData.Permissions, forbidden) {
			t.Fatalf("tree permissions must not contain %q", forbidden)
		}
	}
}
