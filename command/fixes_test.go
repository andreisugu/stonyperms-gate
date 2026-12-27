package command

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"go.minekube.com/brigodier"
	c "go.minekube.com/common/minecraft/component"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
	"github.com/andreisugu/stonyperms-gate/storage"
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

func TestUserCloneUUIDTargetAndLabel(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &dummySource{}

	origID := uuid.New()
	_ = mgr.GetOrCreateUser(origID, "SourceUser")
	u := mgr.GetUserCopy(origID)
	u.AddNode(model.NewNode("custom.clone.perm", true))
	if err := mgr.SaveUser(u); err != nil {
		t.Fatal(err)
	}

	targetID := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	if err := Dispatch(mgr, src, []string{"user", "SourceUser", "clone", targetID.String()}); err != nil {
		t.Fatalf("clone to uuid: %v", err)
	}
	if mgr.GetUser(targetID) == nil {
		t.Fatalf("expected cloned user stored under literal UUID %s", targetID)
	}
	if wrong := mgr.GetUser(model.OfflinePlayerUUID(targetID.String())); wrong != nil {
		t.Fatalf("clone erroneously hashed UUID string as offline username")
	}
	joined := strings.Join(src.messages, "\n")
	if !strings.Contains(joined, targetID.String()) {
		t.Fatalf("expected clone confirmation to mention target UUID %s, got %q", targetID, joined)
	}
}

func TestBulkUpdateOptionalWhereKeyword(t *testing.T) {
	got, err := parseBulkConstraints([]string{"where", "permission", "==", "foo.bar"})
	if err != nil {
		t.Fatalf("parseBulkConstraints with where: %v", err)
	}
	if len(got) != 1 || got[0].Field != "permission" || got[0].Operator != "==" || got[0].Pattern != "foo.bar" {
		t.Fatalf("unexpected constraint with where: %+v", got)
	}

	gotNoWhere, err := parseBulkConstraints([]string{"permission", "==", "foo.bar"})
	if err != nil {
		t.Fatalf("parseBulkConstraints without where: %v", err)
	}
	if len(gotNoWhere) != 1 || gotNoWhere[0] != got[0] {
		t.Fatalf("constraint mismatch without where: %+v vs %+v", gotNoWhere, got)
	}

	gotQuoted, err := parseBulkConstraints([]string{"where permission == foo.bar"})
	if err != nil || len(gotQuoted) != 1 || gotQuoted[0] != got[0] {
		t.Fatalf("parseBulkConstraints quoted where failed: %+v err=%v", gotQuoted, err)
	}

	if _, err := parseBulkConstraints([]string{"where"}); err == nil {
		t.Fatal("expected error for dangling where keyword")
	}

	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &dummySource{}
	if _, err := mgr.CreateGroup("bulkg", 10, ""); err != nil {
		t.Fatal(err)
	}
	g := mgr.GetGroupCopy("bulkg")
	g.AddNode(model.NewNode("foo.bar", true))
	if err := mgr.SaveGroup(g); err != nil {
		t.Fatal(err)
	}

	if err := Dispatch(mgr, src, []string{"bulkupdate", "groups", "delete", "where", "permission", "==", "foo.bar", "--confirm"}); err != nil {
		t.Fatalf("bulkupdate with where failed: %v", err)
	}
	after := mgr.GetGroup("bulkg")
	if len(after.Nodes) != 0 {
		t.Fatalf("expected foo.bar deleted via bulkupdate where, got %+v", after.Nodes)
	}
}

func TestParseDurationCompoundPermanentAndCap(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"permanent", 0},
		{"perm", 0},
		{"PERM", 0},
		{"30d12h", 30*24*time.Hour + 12*time.Hour},
		{"1h30m", 90 * time.Minute},
		{"1w2d3h4m5s", (7+2)*24*time.Hour + 3*time.Hour + 4*time.Minute + 5*time.Second},
		{"2mo", 60 * 24 * time.Hour},
		{"1.5h", 90 * time.Minute},
		{"10y", time.Duration(maxDurationSeconds) * time.Second},
	}
	for _, tc := range cases {
		got, err := ParseDuration(tc.in)
		if err != nil {
			t.Fatalf("ParseDuration(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseDuration(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}

	badCases := []string{
		"",
		"-5m",
		"-2d",
		"10y1s",
		"11y",
		"9999999999y",
		"30dfoo",
		"abc",
	}
	for _, in := range badCases {
		if got, err := ParseDuration(in); err == nil {
			t.Fatalf("ParseDuration(%q) = %v, want error", in, got)
		}
	}

	// Verify permission set permanent and settemp > 10y cap via Dispatch.
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &dummySource{}
	id := uuid.New()
	_ = mgr.GetOrCreateUser(id, "DurUser")
	if err := Dispatch(mgr, src, []string{"user", "DurUser", "permission", "set", "perm.forever", "permanent"}); err != nil {
		t.Fatal(err)
	}
	u := mgr.GetUser(id)
	found := false
	for _, n := range u.Nodes {
		if n.Key == "perm.forever" {
			found = true
			if n.Expiry != 0 {
				t.Fatalf("expected permanent expiry 0, got %d", n.Expiry)
			}
		}
	}
	if !found {
		t.Fatalf("expected perm.forever node saved, got %+v", u.Nodes)
	}

	src.messages = nil
	_ = Dispatch(mgr, src, []string{"user", "DurUser", "permission", "settemp", "too.long", "11y"})
	if len(src.messages) == 0 || !strings.Contains(strings.ToLower(src.messages[0]), "maximum") {
		t.Fatalf("expected max duration cap error, got %v", src.messages)
	}
}

type failingSaveStorage struct {
	storage.StorageProvider
	err error
}

func (f failingSaveStorage) SaveGroup(*model.Group) error { return f.err }
func (f failingSaveStorage) SaveTrack(*model.Track) error { return f.err }

func TestGroupAndTrackNameValidationAndSaveErrors(t *testing.T) {
	base, err := storage.NewJSONStorage(filepath.Join(t.TempDir(), "sp"))
	if err != nil {
		t.Fatal(err)
	}
	okMgr, err := manager.New(base)
	if err != nil {
		t.Fatal(err)
	}
	defer okMgr.Close()

	if _, _, err := okMgr.CreateGroupWithActor("bad!name", 1, "", "test"); err == nil {
		t.Fatal("expected CreateGroupWithActor to reject invalid name")
	}
	if _, _, err := okMgr.CreateTrackWithActor("bad!track", nil, "test"); err == nil {
		t.Fatal("expected CreateTrackWithActor to reject invalid name")
	}

	src := &dummySource{}
	_ = Dispatch(okMgr, src, []string{"group", "bad!name", "info"})
	if len(src.messages) == 0 || !strings.Contains(src.messages[0], "^[a-z0-9_+-]{1,64}$") {
		t.Fatalf("expected entityNamePattern error for group, got %v", src.messages)
	}
	src.messages = nil
	_ = Dispatch(okMgr, src, []string{"track", "bad!track", "info"})
	if len(src.messages) == 0 || !strings.Contains(src.messages[0], "^[a-z0-9_+-]{1,64}$") {
		t.Fatalf("expected entityNamePattern error for track, got %v", src.messages)
	}

	// Failing storage save errors must be reported loudly by group and track commands.
	seedBase, err := storage.NewJSONStorage(filepath.Join(t.TempDir(), "sp-fail"))
	if err != nil {
		t.Fatal(err)
	}
	failMgr, err := manager.New(failingSaveStorage{StorageProvider: seedBase, err: errors.New("disk full")})
	if err != nil {
		t.Fatal(err)
	}
	defer failMgr.Close()

	src.messages = nil
	_ = Dispatch(failMgr, src, []string{"group", "default", "setweight", "42"})
	if len(src.messages) == 0 || !strings.Contains(strings.ToLower(src.messages[0]), "failed to save group") {
		t.Fatalf("expected SaveGroup error message, got %v", src.messages)
	}
	src.messages = nil
	_ = Dispatch(failMgr, src, []string{"track", "ranks", "clear"})
	if len(src.messages) == 0 || !strings.Contains(strings.ToLower(src.messages[0]), "failed to save track") {
		t.Fatalf("expected SaveTrack error message, got %v", src.messages)
	}
}

func TestSetTempAffixProtectsPermanentAffix(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	src := &dummySource{}

	if err := Dispatch(mgr, src, []string{"group", "default", "meta", "setprefix", "100", "[Perm]"}); err != nil {
		t.Fatal(err)
	}
	if err := Dispatch(mgr, src, []string{"group", "default", "meta", "setsuffix", "100", "[SufPerm]"}); err != nil {
		t.Fatal(err)
	}

	// deny must reject overwriting permanent prefix/suffix
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"group", "default", "meta", "settempprefix", "100", "[Temp]", "1h", "deny"}); err != nil {
		t.Fatal(err)
	}
	if g := mgr.GetGroup("default"); len(g.Prefixes) != 1 || g.Prefixes[0].Value != "[Perm]" || g.Prefixes[0].Expiry != 0 {
		t.Fatalf("deny failed to protect permanent prefix: %+v", g.Prefixes)
	}
	if len(src.messages) == 0 || !strings.Contains(src.messages[0], "Cannot set temp prefix") {
		t.Fatalf("expected deny error message, got %v", src.messages)
	}

	// replace must keep permanent expiry (0)
	if err := Dispatch(mgr, src, []string{"group", "default", "meta", "settempprefix", "100", "[NewVal]", "1h", "replace"}); err != nil {
		t.Fatal(err)
	}
	if g := mgr.GetGroup("default"); len(g.Prefixes) != 1 || g.Prefixes[0].Expiry != 0 {
		t.Fatalf("expected permanent prefix expiry preserved (0), got %+v", g.Prefixes)
	}
	if err := Dispatch(mgr, src, []string{"group", "default", "meta", "settempsuffix", "100", "[NewSuf]", "1h", "replace"}); err != nil {
		t.Fatal(err)
	}
	if g := mgr.GetGroup("default"); len(g.Suffixes) != 1 || g.Suffixes[0].Expiry != 0 {
		t.Fatalf("expected permanent suffix expiry preserved (0), got %+v", g.Suffixes)
	}
}

func TestReloadConfigHookWithSummary(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	SetConfigReloadHookWithSummary(func() (string, error) {
		return "(restart required for: HTTP listener/TLS/mode)", nil
	})
	defer SetConfigReloadHook(nil)

	src := &dummySource{}
	if err := Dispatch(mgr, src, []string{"reloadconfig"}); err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(src.messages, "\n")
	if !strings.Contains(joined, "restart required for: HTTP listener/TLS/mode") {
		t.Fatalf("expected reloadconfig summary in output, got %q", joined)
	}
}

// TestHelpMetaExamplesPreserveLiteralColorCodes verifies that the meta help
// topic renders example commands containing typed color codes ("&a[VIP] ")
// as literal text for both player and console audiences, instead of the
// legacy codec consuming the "&a" sequences as color formatting.
func TestHelpMetaExamplesPreserveLiteralColorCodes(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	wants := []string{`"&a[VIP] "`, `"&e[EVENT] "`, `"&b[Builder] "`}

	player := &qolPlayerSource{}
	if err := Dispatch(mgr, player, []string{"help", "meta"}); err != nil {
		t.Fatalf("help meta (player): %v", err)
	}
	for _, want := range wants {
		if !strings.Contains(player.joined(), want) {
			t.Fatalf("player meta help lost literal %s, got:\n%s", want, player.joined())
		}
	}

	console := &qolConsoleSource{}
	if err := Dispatch(mgr, console, []string{"help", "meta"}); err != nil {
		t.Fatalf("help meta (console): %v", err)
	}
	for _, want := range wants {
		if !strings.Contains(console.joined(), want) {
			t.Fatalf("console meta help lost literal %s, got:\n%s", want, console.joined())
		}
	}
}

// TestAffixErrorHintPreservesLiteralColorCodes verifies that affix (prefix /
// suffix) error hints keep literal "&a[Tag] "-style sequences in their
// example commands for both audiences.
func TestAffixErrorHintPreservesLiteralColorCodes(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	if _, err := mgr.CreateGroup("vip", 10, ""); err != nil {
		t.Fatal(err)
	}

	// An invalid trailing context key routes the removeprefix parse error
	// through affixHintExamples.
	args := []string{"group", "vip", "meta", "removeprefix", "100", "my key=x"}

	player := &qolPlayerSource{}
	if err := Dispatch(mgr, player, args); err != nil {
		t.Fatalf("affix hint (player): %v", err)
	}
	for _, want := range []string{`"&a[Tag] "`, `"&e[EVENT] "`} {
		if !strings.Contains(player.joined(), want) {
			t.Fatalf("player affix hint lost literal %s, got:\n%s", want, player.joined())
		}
	}

	console := &qolConsoleSource{}
	if err := Dispatch(mgr, console, args); err != nil {
		t.Fatalf("affix hint (console): %v", err)
	}
	for _, want := range []string{`"&a[Tag] "`, `"&e[EVENT] "`} {
		if !strings.Contains(console.joined(), want) {
			t.Fatalf("console affix hint lost literal %s, got:\n%s", want, console.joined())
		}
	}
}

// TestAffixRemoveHintDoesNotDoubleRemoveVerb verifies the affix-remove usage
// hint never renders a doubled "removeremove" verb and shows the correct
// contextual remove examples for both audiences.
func TestAffixRemoveHintDoesNotDoubleRemoveVerb(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()
	if _, err := mgr.CreateGroup("vip", 10, ""); err != nil {
		t.Fatal(err)
	}

	for _, verb := range []string{"removeprefix", "removesuffix"} {
		player := &qolPlayerSource{}
		console := &qolConsoleSource{}
		if err := Dispatch(mgr, player, []string{"group", "vip", "meta", verb}); err != nil {
			t.Fatalf("affix remove usage (%s, player): %v", verb, err)
		}
		if err := Dispatch(mgr, console, []string{"group", "vip", "meta", verb}); err != nil {
			t.Fatalf("affix remove usage (%s, console): %v", verb, err)
		}
		for _, joined := range []string{player.joined(), console.joined()} {
			if strings.Contains(joined, "removeremove") {
				t.Fatalf("affix remove hint (%s) doubled the remove verb:\n%s", verb, joined)
			}
			if !strings.Contains(joined, "meta "+verb+" 200 server=lobby") {
				t.Fatalf("affix remove hint (%s) missing contextual example:\n%s", verb, joined)
			}
		}
	}
}

// TestSuggestionsUnclosedQuoteTrailingSpace verifies that a trailing space
// inside an unclosed quote (e.g. setprefix 100 "&a[VIP] ) does not start a
// new argument: completion stays at the quoted prefix value position.
func TestSuggestionsUnclosedQuoteTrailingSpace(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	suggester := buildSuggestions(nil, mgr)

	// Inside an unclosed quote the trailing space is part of the quoted
	// argument, so the meta setprefix value templates must be offered.
	unclosed := `user Steve meta setprefix 100 "&a[VIP] `
	unclosedInput := "/spg " + unclosed
	res := suggester(nil, &brigodier.SuggestionsBuilder{
		Input:          unclosedInput,
		InputLowerCase: strings.ToLower(unclosedInput),
		Start:          4,
		Remaining:      unclosed,
	})
	found := false
	for _, s := range res.Suggestions {
		if s.Text == `"&a[VIP] "` {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected literal \"&a[VIP] \" prefix template while inside an unclosed quote, got %d suggestions", len(res.Suggestions))
	}

	// Once the quote is closed, the trailing space is a real argument
	// boundary and completion must advance past the quoted value instead.
	closed := `user Steve meta setprefix 100 "&a[VIP] " `
	closedInput := "/spg " + closed
	closedRes := suggester(nil, &brigodier.SuggestionsBuilder{
		Input:          closedInput,
		InputLowerCase: strings.ToLower(closedInput),
		Start:          4,
		Remaining:      closed,
	})
	if len(closedRes.Suggestions) != 0 {
		t.Fatalf("closed quote with trailing space must advance to the next argument, got %v", closedRes.Suggestions)
	}
}

// clickablesWithTrailingSpace reports whether any clickable component in the
// tree renders text ending with a space (a clickable space).
func clickablesWithTrailingSpace(comp c.Component) bool {
	if t, ok := comp.(*c.Text); ok {
		if st := t.Style(); st != nil && st.ClickEvent != nil && strings.HasSuffix(t.Content, " ") {
			return true
		}
	}
	for _, child := range comp.Children() {
		if clickablesWithTrailingSpace(child) {
			return true
		}
	}
	return false
}

// TestPaginationNoClickableSpaceOrDoubleSpace verifies the pagination footer
// never renders a clickable trailing space inside a page button and never
// produces a double space (e.g. before the [Next ▶] button).
func TestPaginationNoClickableSpaceOrDoubleSpace(t *testing.T) {
	cases := []struct{ page, total int }{
		{1, 1}, {2, 4}, {4, 4}, {5, 10}, {10, 10},
	}
	for _, tc := range cases {
		comp := PaginationForAudience(true, "/spg help", tc.page, tc.total)
		if clickablesWithTrailingSpace(comp) {
			t.Fatalf("page %d/%d: clickable pagination component ends with a space", tc.page, tc.total)
		}
		if rendered := fmtComponent(comp); strings.Contains(rendered, "  ") {
			t.Fatalf("page %d/%d: double space in pagination footer: %q", tc.page, tc.total, rendered)
		}
	}
}
