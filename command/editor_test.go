package command

import (
	"strings"
	"testing"

	c "go.minekube.com/common/minecraft/component"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
	"github.com/andreisugu/stonyperms-gate/storage"
)

func newCommandTestManager(t *testing.T) *manager.Manager {
	t.Helper()
	store, err := storage.NewJSONStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewJSONStorage: %v", err)
	}
	mgr, err := manager.New(store)
	if err != nil {
		t.Fatalf("manager.New: %v", err)
	}
	t.Cleanup(mgr.Close)
	mgr.SetWebConfig(manager.WebConfig{
		BaseURL:  "http://127.0.0.1:8737",
		LiveSave: true,
	})
	return mgr
}

func TestWebCommandsDispatchAndPermissions(t *testing.T) {
	mgr := newCommandTestManager(t)
	if _, _, err := mgr.CreateGroupWithActor("vip", 30, "&a[VIP]", "Console"); err != nil {
		t.Fatalf("CreateGroupWithActor: %v", err)
	}
	src := &dummySource{}

	if err := Dispatch(mgr, src, []string{"editor"}); err != nil {
		t.Fatalf("Dispatch editor: %v", err)
	}
	joined := strings.Join(src.messages, "\n")
	if !strings.Contains(joined, "http://127.0.0.1:8737/editor?session=") {
		t.Fatalf("expected editor link in messages, got: %s", joined)
	}

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"group", "vip", "editor"}); err != nil {
		t.Fatalf("Dispatch group editor: %v", err)
	}
	joined = strings.Join(src.messages, "\n")
	if !strings.Contains(joined, "target=group%3Avip") {
		t.Fatalf("expected group target query in link, got: %s", joined)
	}

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"user", "Larryy_", "editor"}); err != nil {
		t.Fatalf("Dispatch user editor: %v", err)
	}
	joined = strings.Join(src.messages, "\n")
	if !strings.Contains(joined, "target=user%3A") {
		t.Fatalf("expected user target query in link, got: %s", joined)
	}

	src.messages = nil
	code, err := manager.EncodePortableApplyCode(manager.EditorSavePayload{
		Groups: []model.Group{*model.NewGroup("helper", 70)},
	})
	if err != nil {
		t.Fatalf("EncodePortableApplyCode: %v", err)
	}
	if err := Dispatch(mgr, src, []string{"applyedits", code}); err != nil {
		t.Fatalf("Dispatch applyedits: %v", err)
	}
	if mgr.GetGroup("helper") == nil {
		t.Fatal("expected helper group created by /sp applyedits")
	}

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"verbose", "record", "stonyperms.*"}); err != nil {
		t.Fatalf("Dispatch verbose record: %v", err)
	}
	_ = mgr.PermissionValue(mgr.GetUserByName("Larryy_"), "stonyperms.editor", nil)
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"verbose", "paste"}); err != nil {
		t.Fatalf("Dispatch verbose paste: %v", err)
	}
	joined = strings.Join(src.messages, "\n")
	if !strings.Contains(joined, "http://127.0.0.1:8737/verbose?session=") {
		t.Fatalf("expected verbose link in messages, got: %s", joined)
	}

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"tree", "gate"}); err != nil {
		t.Fatalf("Dispatch tree: %v", err)
	}
	joined = strings.Join(src.messages, "\n")
	if !strings.Contains(joined, "http://127.0.0.1:8737/tree?session=") {
		t.Fatalf("expected tree link in messages, got: %s", joined)
	}

	limited := &limitedSource{perms: map[string]bool{"stonyperms.use": true}}
	if err := Dispatch(mgr, limited, []string{"editor"}); err != nil {
		t.Fatalf("Dispatch denied: %v", err)
	}
	if len(limited.messages) == 0 || !strings.Contains(strings.ToLower(limited.messages[0]), "permission") {
		t.Fatalf("expected permission denial message, got: %v", limited.messages)
	}
}

func collectClickEvents(comp c.Component, out *[]c.ClickEvent) {
	if comp == nil {
		return
	}
	if st := comp.Style(); st != nil && st.ClickEvent != nil {
		*out = append(*out, st.ClickEvent)
	}
	for _, child := range comp.Children() {
		collectClickEvents(child, out)
	}
}

func TestClickableURLForAudienceCompactAndConsole(t *testing.T) {
	portableURL := "https://stonyperms.192015145.xyz/editor#data=sp1_" + strings.Repeat("A", 300)

	// Player receives compact [Open Web Editor] + [Copy URL] buttons with full URL in click events.
	playerComp := ClickableURLForAudience(true, "Open Web Editor", portableURL, "Open in browser")
	playerText := fmtComponent(playerComp)
	if !strings.Contains(playerText, "[Open Web Editor]") || !strings.Contains(playerText, "[Copy URL]") {
		t.Fatalf("expected compact buttons for player portable URL, got: %q", playerText)
	}
	if strings.Contains(playerText, "#data=sp1_") {
		t.Fatalf("expected raw portable blob hidden from player chat display text, got: %q", playerText)
	}
	var events []c.ClickEvent
	collectClickEvents(playerComp, &events)
	var sawOpen, sawCopy bool
	for _, ev := range events {
		if ev.Action() == c.OpenUrlAction && ev.Value() == portableURL {
			sawOpen = true
		}
		if ev.Action() == c.CopyToClipboardAction && ev.Value() == portableURL {
			sawCopy = true
		}
	}
	if !sawOpen || !sawCopy {
		t.Fatalf("expected both open_url and copy_to_clipboard events with full portable URL, sawOpen=%v sawCopy=%v", sawOpen, sawCopy)
	}

	// Short live-session URL displays directly with open_url + [Copy].
	liveURL := "https://stonyperms.192015145.xyz/editor?session=abc123"
	liveComp := ClickableURLForAudience(true, "Open Web Editor", liveURL, "Open in browser")
	liveText := fmtComponent(liveComp)
	if !strings.Contains(liveText, liveURL) || !strings.Contains(liveText, "[Copy]") {
		t.Fatalf("expected live URL + [Copy] for player, got: %q", liveText)
	}

	// Console sender still receives the raw URL verbatim.
	consoleComp := ClickableURLForAudience(false, "Open Web Editor", portableURL, "Open in browser")
	consoleText := fmtComponent(consoleComp)
	if !strings.Contains(consoleText, portableURL) {
		t.Fatalf("expected raw portable URL for console sender, got: %q", consoleText)
	}
}
