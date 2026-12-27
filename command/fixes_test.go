package command

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
)

func TestParseContextsRejectsInvalidTokens(t *testing.T) {
	ctxs, err := ParseContexts([]string{"server=lobby", "world=hub"})
	if err != nil || ctxs["server"] != "lobby" || ctxs["world"] != "hub" {
		t.Fatalf("valid contexts failed: %v %v", ctxs, err)
	}
	badCases := [][]string{
		{"server:lobby"},
		{"server=lobby", "typo"},
		{"server="},
		{"=lobby"},
		{"bad key=x"},
		{"server=" + strings.Repeat("a", maxCommandContextVal+1)},
	}
	for _, tc := range badCases {
		if _, err := ParseContexts(tc); err == nil {
			t.Fatalf("expected error for %v", tc)
		}
	}
}

func TestReadOnlyUserCommandsDoNotAutoProvision(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &dummySource{}

	cases := [][]string{
		{"user", "Ghost", "info"},
		{"user", "Ghost", "permission", "info"},
		{"user", "Ghost", "permission", "check", "foo.bar"},
		{"user", "Ghost", "parent", "info"},
		{"user", "Ghost", "meta", "info"},
		{"user", "Ghost", "showtracks"},
	}
	for _, args := range cases {
		src.messages = nil
		if err := Dispatch(mgr, src, args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if mgr.GetUserByName("Ghost") != nil {
			t.Fatalf("%v created a bogus offline user", args)
		}
		joined := strings.ToLower(strings.Join(src.messages, "\n"))
		if !strings.Contains(joined, "not found") {
			t.Fatalf("%v expected not-found message, got %v", args, src.messages)
		}
	}
}

func TestPermissionSetDurationAndStrictContexts(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &dummySource{}
	id := uuid.New()
	_ = mgr.GetOrCreateUser(id, "TempGuy")

	if err := Dispatch(mgr, src, []string{"user", "TempGuy", "permission", "set", "temp.fly", "1h"}); err != nil {
		t.Fatalf("permission set with duration: %v", err)
	}
	u := mgr.GetUser(id)
	var expiry int64
	for _, n := range u.Nodes {
		if n.Key == "temp.fly" {
			expiry = n.Expiry
		}
	}
	if expiry <= time.Now().Unix() || expiry > time.Now().Add(2*time.Hour).Unix() {
		t.Fatalf("expected ~1h temporary expiry, got %d", expiry)
	}

	src.messages = nil
	_ = Dispatch(mgr, src, []string{"user", "TempGuy", "permission", "set", "should.not.exist", "true", "server:lobby"})
	u = mgr.GetUser(id)
	for _, n := range u.Nodes {
		if n.Key == "should.not.exist" {
			t.Fatal("typo context widened permission to global scope")
		}
	}
	if len(src.messages) == 0 || !strings.Contains(strings.ToLower(src.messages[0]), "invalid context") {
		t.Fatalf("expected invalid context message, got %v", src.messages)
	}
}

func TestParentSetContextualPreservesGlobalAndPrimary(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	_, _ = mgr.CreateGroup("vip", 10, "")
	_, _ = mgr.CreateGroup("mvp", 20, "")

	id := uuid.New()
	_ = mgr.GetOrCreateUser(id, "CtxUser")
	u := mgr.GetUserCopy(id)
	u.PrimaryGroup = "vip"
	u.Parents = []model.Inheritance{model.NewInheritance("vip")}
	if err := mgr.SaveUser(u); err != nil {
		t.Fatal(err)
	}
	src := &dummySource{}
	if err := Dispatch(mgr, src, []string{"user", "CtxUser", "parent", "set", "mvp", "server=lobby"}); err != nil {
		t.Fatalf("parent set contextual: %v", err)
	}
	got := mgr.GetUser(id)
	if got.PrimaryGroup != "vip" {
		t.Fatalf("contextual parent set clobbered primaryGroup: %q", got.PrimaryGroup)
	}
	hasGlobalVip := false
	hasMvpLobby := false
	for _, p := range got.Parents {
		if p.Group == "vip" && len(p.Contexts) == 0 {
			hasGlobalVip = true
		}
		if p.Group == "mvp" && p.Contexts["server"] == "lobby" {
			hasMvpLobby = true
		}
	}
	if !hasGlobalVip || !hasMvpLobby {
		t.Fatalf("expected global vip + contextual mvp, got %+v", got.Parents)
	}
}

func TestLogNotifyReachableWithNotifierPermissionOnly(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &limitedSource{perms: map[string]bool{"stonyperms.log.notify": true}}
	if err := Dispatch(mgr, src, []string{"log", "notify", "off"}); err != nil {
		t.Fatal(err)
	}
	if mgr.LogNotifyEnabled("Console") {
		t.Fatalf("log notify permission was not honored; messages=%v", src.messages)
	}
}

func TestPendingBulkConfirmBoundedAndActorBound(t *testing.T) {
	pendingBulkMu.Lock()
	pendingBulkUpdates = make(map[string]pendingBulkEntry)
	pendingBulkMu.Unlock()

	opts := manager.BulkUpdateOptions{Scope: "all", Action: "delete"}
	for i := 0; i < maxPendingBulkUpdates+50; i++ {
		_ = storePendingBulk(opts, manager.BulkUpdateSummary{}, "Alice")
		pendingBulkMu.Lock()
		size := len(pendingBulkUpdates)
		pendingBulkMu.Unlock()
		if size > maxPendingBulkUpdates {
			t.Fatalf("pendingBulkUpdates grew to %d, exceeds cap %d", size, maxPendingBulkUpdates)
		}
	}

	code := storePendingBulk(opts, manager.BulkUpdateSummary{}, "Alice")
	if _, ok := takePendingBulk(code, "Bob"); ok {
		t.Fatal("another actor stole Alice's bulk confirmation code")
	}
	if _, ok := takePendingBulk(code, "Alice"); !ok {
		t.Fatal("Alice could not confirm her own bulk update after Bob's failed attempt")
	}
	if _, ok := takePendingBulk(code, "Alice"); ok {
		t.Fatal("confirmation code was reusable after consumption")
	}
}

func TestReloadConfigHookInvoked(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	called := false
	SetConfigReloadHook(func() error {
		called = true
		return nil
	})
	defer SetConfigReloadHook(nil)

	src := &dummySource{}
	if err := Dispatch(mgr, src, []string{"reloadconfig"}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("reloadconfig did not invoke registered config reload hook")
	}
}
