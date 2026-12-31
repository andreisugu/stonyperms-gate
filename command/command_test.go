package command

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.minekube.com/brigodier"
	c "go.minekube.com/common/minecraft/component"
	"go.minekube.com/gate/pkg/command"
	"go.minekube.com/gate/pkg/util/permission"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
	"github.com/andreisugu/stonyperms-gate/storage"
)

type dummySource struct {
	messages []string
}

func (d *dummySource) SendMessage(message c.Component, opts ...command.MessageOption) error {
	d.messages = append(d.messages, fmtComponent(message))
	return nil
}

func (d *dummySource) HasPermission(perm string) bool {
	return true
}

func (d *dummySource) PermissionValue(perm string) permission.TriState {
	return permission.True
}

type limitedSource struct {
	messages []string
	perms    map[string]bool
}

func (l *limitedSource) SendMessage(message c.Component, opts ...command.MessageOption) error {
	l.messages = append(l.messages, fmtComponent(message))
	return nil
}

func (l *limitedSource) HasPermission(perm string) bool {
	return l.perms[perm]
}

func (l *limitedSource) PermissionValue(perm string) permission.TriState {
	if l.perms[perm] {
		return permission.True
	}
	return permission.False
}

func fmtComponent(comp c.Component) string {
	if comp == nil {
		return ""
	}
	if t, ok := comp.(*c.Text); ok {
		var b strings.Builder
		b.WriteString(t.Content)
		for _, child := range t.Extra {
			b.WriteString(fmtComponent(child))
		}
		return b.String()
	}
	return ""
}

func setupTestManager(t *testing.T) (*manager.Manager, func()) {
	tmpDir, err := os.MkdirTemp("", "stonyperms_cmd_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	store, err := storage.NewJSONStorage(filepath.Join(tmpDir, "stonyperms"))
	if err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}

	mgr, err := manager.New(store)
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	cleanup := func() {
		mgr.Close()
		_ = os.RemoveAll(tmpDir)
	}

	return mgr, cleanup
}

func TestParseCommandLine(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{"user Andrei permission set gate.command.server true", []string{"user", "Andrei", "permission", "set", "gate.command.server", "true"}},
		{"user Andrei meta setprefix 100 \"&c[Admin] \"", []string{"user", "Andrei", "meta", "setprefix", "100", "&c[Admin] "}},
		{"group vip permission settemp 'gate.fly' true 2h server=lobby", []string{"group", "vip", "permission", "settemp", "gate.fly", "true", "2h", "server=lobby"}},
	}

	for _, tc := range cases {
		got := ParseCommandLine(tc.input)
		if len(got) != len(tc.expected) {
			t.Fatalf("for %q, expected %d args, got %d: %v", tc.input, len(tc.expected), len(got), got)
		}
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Fatalf("for %q, arg[%d] expected %q, got %q", tc.input, i, tc.expected[i], got[i])
			}
		}
	}
}

func TestParseDuration(t *testing.T) {
	d, err := ParseDuration("10s")
	if err != nil || d != 10*time.Second {
		t.Fatalf("expected 10s, got %v (%v)", d, err)
	}

	d, err = ParseDuration("5m")
	if err != nil || d != 5*time.Minute {
		t.Fatalf("expected 5m, got %v (%v)", d, err)
	}

	d, err = ParseDuration("2h")
	if err != nil || d != 2*time.Hour {
		t.Fatalf("expected 2h, got %v (%v)", d, err)
	}

	d, err = ParseDuration("7d")
	if err != nil || d != 7*24*time.Hour {
		t.Fatalf("expected 7d, got %v (%v)", d, err)
	}
}

func TestCommandDispatchFullFlow(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	src := &dummySource{}

	// 1. /sp
	if err := Dispatch(mgr, src, []string{}); err != nil {
		t.Fatalf("failed root dispatch: %v", err)
	}

	// 2. /sp info
	if err := Dispatch(mgr, src, []string{"info"}); err != nil {
		t.Fatalf("failed info dispatch: %v", err)
	}

	// 3. /sp creategroup vip 50 &aVIP
	if err := Dispatch(mgr, src, []string{"creategroup", "vip", "50", "&aVIP"}); err != nil {
		t.Fatalf("failed creategroup: %v", err)
	}

	// 4. /sp group vip permission set gate.command.server true
	if err := Dispatch(mgr, src, []string{"group", "vip", "permission", "set", "gate.command.server", "true"}); err != nil {
		t.Fatalf("failed group perm set: %v", err)
	}

	// 5. /sp user Andrei parent add vip
	if err := Dispatch(mgr, src, []string{"user", "Andrei", "parent", "add", "vip"}); err != nil {
		t.Fatalf("failed user parent add: %v", err)
	}

	// 6. /sp user Andrei permission set gate.chat.color true
	if err := Dispatch(mgr, src, []string{"user", "Andrei", "permission", "set", "gate.chat.color", "true"}); err != nil {
		t.Fatalf("failed user perm set: %v", err)
	}

	// 7. /sp check Andrei gate.command.server
	if err := Dispatch(mgr, src, []string{"check", "Andrei", "gate.command.server"}); err != nil {
		t.Fatalf("failed check: %v", err)
	}

	// 8. /sp log recent
	if err := Dispatch(mgr, src, []string{"log", "recent"}); err != nil {
		t.Fatalf("failed log recent: %v", err)
	}

	// Verify user permissions evaluated
	u := mgr.GetUserByName("Andrei")
	if u == nil {
		t.Fatalf("expected user Andrei to exist")
	}
	if !mgr.HasPermission(u, "gate.command.server", nil) {
		t.Fatalf("expected user Andrei to have inherited gate.command.server from vip group")
	}
	if !mgr.HasPermission(u, "gate.chat.color", nil) {
		t.Fatalf("expected user Andrei to have direct gate.chat.color")
	}
}

func TestSuggestionsExactRange(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	// Provision user "RestlessStone"
	_ = mgr.GetOrCreateUser([16]byte{1, 2, 3, 4}, "RestlessStone")

	suggester := buildSuggestions(nil, mgr)

	// Case 0: "/sp " -> should suggest root subcommands (user, group, info, etc.) starting at index 4
	builder0 := &brigodier.SuggestionsBuilder{
		Input:          "/sp ",
		InputLowerCase: "/sp ",
		Start:          4,
		Remaining:      "",
	}
	res0 := suggester(nil, builder0)
	if len(res0.Suggestions) == 0 {
		t.Fatalf("expected suggestions for root '/sp '")
	}
	if res0.Range.Start != 4 {
		t.Fatalf("expected root suggestion Range.Start to be 4, got %d", res0.Range.Start)
	}

	// Case 1: "/sp user " -> should suggest "RestlessStone" starting at index 9 (after "user ")
	builder1 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user ",
		InputLowerCase: "/sp user ",
		Start:          4, // start of args
		Remaining:      "user ",
	}
	res1 := suggester(nil, builder1)
	if len(res1.Suggestions) == 0 {
		t.Fatalf("expected suggestions for '/sp user '")
	}
	if res1.Range.Start != 9 {
		t.Fatalf("expected suggestion Range.Start to be 9, got %d", res1.Range.Start)
	}

	// Case 2: "/sp group " -> should suggest "admin" starting at index 10 (after "group ")
	builder2 := &brigodier.SuggestionsBuilder{
		Input:          "/sp group ",
		InputLowerCase: "/sp group ",
		Start:          4,
		Remaining:      "group ",
	}
	res2 := suggester(nil, builder2)
	if len(res2.Suggestions) == 0 {
		t.Fatalf("expected suggestions for '/sp group '")
	}
	if res2.Range.Start != 10 {
		t.Fatalf("expected suggestion Range.Start to be 10, got %d", res2.Range.Start)
	}

	// Case 3: "/sp user Rest" -> should suggest "RestlessStone" replacing from index 9 to 13
	builder3 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user Rest",
		InputLowerCase: "/sp user rest",
		Start:          4,
		Remaining:      "user Rest",
	}
	res3 := suggester(nil, builder3)
	if len(res3.Suggestions) == 0 {
		t.Fatalf("expected suggestions for '/sp user Rest'")
	}
	if res3.Range.Start != 9 || res3.Range.End != 13 {
		t.Fatalf("expected suggestion Range {9, 13}, got {%d, %d}", res3.Range.Start, res3.Range.End)
	}
	// Case 4: "/sp user RestlessStone " -> should suggest user subcommands
	builder4 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user RestlessStone ",
		InputLowerCase: "/sp user restlessstone ",
		Start:          4,
		Remaining:      "user RestlessStone ",
	}
	res4 := suggester(nil, builder4)
	if len(res4.Suggestions) < 5 {
		t.Fatalf("expected subcommands for user, got %d", len(res4.Suggestions))
	}
	if res4.Range.Start != len(builder4.Input) {
		t.Fatalf("expected suggestion start at end of input %d, got %d", len(builder4.Input), res4.Range.Start)
	}

	// Case 5: "/sp user RestlessStone permission " -> should suggest "set", "unset", "settemp", etc.
	builder5 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user RestlessStone permission ",
		InputLowerCase: "/sp user restlessstone permission ",
		Start:          4,
		Remaining:      "user RestlessStone permission ",
	}
	res5 := suggester(nil, builder5)
	if len(res5.Suggestions) == 0 || res5.Suggestions[0].Text != "set" {
		t.Fatalf("expected 'set' as first permission action, got %v", res5.Suggestions)
	}

	// Case 6: "/sp user RestlessStone permission set " -> should suggest permission nodes
	builder6 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user RestlessStone permission set ",
		InputLowerCase: "/sp user restlessstone permission set ",
		Start:          4,
		Remaining:      "user RestlessStone permission set ",
	}
	res6 := suggester(nil, builder6)
	if len(res6.Suggestions) == 0 {
		t.Fatalf("expected permission nodes suggestions")
	}

	// Case 7: "/sp user RestlessStone permission set gate.command.server " -> should suggest "true", "false"
	builder7 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user RestlessStone permission set gate.command.server ",
		InputLowerCase: "/sp user restlessstone permission set gate.command.server ",
		Start:          4,
		Remaining:      "user RestlessStone permission set gate.command.server ",
	}
	res7 := suggester(nil, builder7)
	if len(res7.Suggestions) != 2 || res7.Suggestions[0].Text != "true" || res7.Suggestions[1].Text != "false" {
		t.Fatalf("expected ['true', 'false'], got %v", res7.Suggestions)
	}

	// Case 8: "/sp user RestlessStone permission set gate.command.server true " -> should suggest "server=..."
	builder8 := &brigodier.SuggestionsBuilder{
		Input:          "/sp user RestlessStone permission set gate.command.server true ",
		InputLowerCase: "/sp user restlessstone permission set gate.command.server true ",
		Start:          4,
		Remaining:      "user RestlessStone permission set gate.command.server true ",
	}
	res8 := suggester(nil, builder8)
	if len(res8.Suggestions) == 0 || !strings.HasPrefix(res8.Suggestions[0].Text, "server=") {
		t.Fatalf("expected context suggestions starting with 'server=', got %v", res8.Suggestions)
	}
}

func TestHelpPagesClickable(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	src := &dummySource{}

	for page := 1; page <= 4; page++ {
		src.messages = nil
		err := Dispatch(mgr, src, []string{"help", strconv.Itoa(page)})
		if err != nil {
			t.Fatalf("help page %d failed: %v", page, err)
		}
		if len(src.messages) == 0 {
			t.Fatalf("help page %d returned no messages", page)
		}
	}
}

func TestGranularPermissionEnforcement(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	// 1. User with no permissions is blocked from /sp user
	userNoPerm := &limitedSource{perms: map[string]bool{}}
	_ = Dispatch(mgr, userNoPerm, []string{"user", "Steve", "info"})
	if len(userNoPerm.messages) == 0 || !strings.Contains(userNoPerm.messages[0], "do not have permission") {
		t.Fatalf("expected permission denial message, got: %v", userNoPerm.messages)
	}

	// 2. User with stonyperms.info can run /sp info but not /sp user
	userInfoOnly := &limitedSource{perms: map[string]bool{"stonyperms.info": true}}
	_ = Dispatch(mgr, userInfoOnly, []string{"info"})
	if len(userInfoOnly.messages) == 0 || strings.Contains(userInfoOnly.messages[0], "do not have permission") {
		t.Fatalf("expected /sp info to succeed, got: %v", userInfoOnly.messages)
	}

	userInfoOnly.messages = nil
	_ = Dispatch(mgr, userInfoOnly, []string{"user", "Steve", "info"})
	if len(userInfoOnly.messages) == 0 || !strings.Contains(userInfoOnly.messages[0], "do not have permission") {
		t.Fatalf("expected /sp user to be denied for info-only user")
	}

	// 3. User with stonyperms.admin can run everything
	userAdmin := &limitedSource{perms: map[string]bool{"stonyperms.admin": true}}
	_ = Dispatch(mgr, userAdmin, []string{"user", "Steve", "info"})
	if len(userAdmin.messages) > 0 && strings.Contains(userAdmin.messages[0], "do not have permission") {
		t.Fatalf("admin user should not be denied")
	}
}

func TestRefreshReloadsAndReports(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	src := &dummySource{}
	if err := Dispatch(mgr, src, []string{"creategroup", "vip", "50", "&aVIP"}); err != nil {
		t.Fatalf("failed creategroup: %v", err)
	}
	if err := Dispatch(mgr, src, []string{"user", "Andrei", "parent", "add", "vip"}); err != nil {
		t.Fatalf("failed user parent add: %v", err)
	}

	// /spg refresh <user> reports the refreshed user after reloading storage.
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"refresh", "Andrei"}); err != nil {
		t.Fatalf("failed refresh user: %v", err)
	}
	if len(src.messages) == 0 || !strings.Contains(src.messages[len(src.messages)-1], "Refreshed") || !strings.Contains(src.messages[len(src.messages)-1], "Andrei") {
		t.Fatalf("expected refresh report for Andrei, got: %v", src.messages)
	}

	// /spg refresh without a user reports storage-wide counts.
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"refresh"}); err != nil {
		t.Fatalf("failed refresh all: %v", err)
	}
	if len(src.messages) == 0 || !strings.Contains(src.messages[len(src.messages)-1], "Refreshed permissions storage") {
		t.Fatalf("expected storage refresh report, got: %v", src.messages)
	}

	// Unknown users are reported, not silently refreshed.
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"refresh", "NoSuchUser"}); err != nil {
		t.Fatalf("failed refresh unknown user: %v", err)
	}
	if len(src.messages) == 0 || !strings.Contains(src.messages[len(src.messages)-1], "not found") {
		t.Fatalf("expected not-found report, got: %v", src.messages)
	}

	// Refresh follows the info read tier: info-only may refresh, no-perm may not.
	infoOnly := &limitedSource{perms: map[string]bool{"stonyperms.info": true}}
	_ = Dispatch(mgr, infoOnly, []string{"refresh"})
	if len(infoOnly.messages) == 0 || strings.Contains(infoOnly.messages[0], "do not have permission") {
		t.Fatalf("expected info-only user to refresh, got: %v", infoOnly.messages)
	}
	noPerm := &limitedSource{perms: map[string]bool{}}
	_ = Dispatch(mgr, noPerm, []string{"refresh"})
	if len(noPerm.messages) == 0 || !strings.Contains(noPerm.messages[0], "do not have permission") {
		t.Fatalf("expected permission denial for refresh, got: %v", noPerm.messages)
	}
}

func TestGroupDispatchMutatesACopy(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	published, err := mgr.CreateGroup("vip", 10, "")
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	old := mgr.GetGroup("vip")
	if old != published {
		t.Fatal("expected the published group pointer")
	}

	src := &dummySource{}
	if err := HandleGroupDispatch(mgr, src, []string{"vip", "setweight", "50"}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	if old.Weight != 10 {
		t.Fatal("command mutated the published group record")
	}
	if got := mgr.GetGroup("vip"); got == nil || got.Weight != 50 {
		t.Fatalf("saved copy not published, got %+v", got)
	}
}

func TestGateCommandAliasesDoNotShadowBackendCommands(t *testing.T) {
	aliases := GateCommandAliases()
	want := map[string]bool{
		"spg":            true,
		"stonypermsgate": true,
	}
	if len(aliases) != len(want) {
		t.Fatalf("expected %d aliases, got %v", len(want), aliases)
	}
	for _, alias := range aliases {
		if !want[alias] {
			t.Fatalf("unexpected Gate command alias %q in %v", alias, aliases)
		}
		switch alias {
		case "sp", "stonyperms", "perm", "perms", "spb", "spv", "stonypermsvelocity":
			t.Fatalf("Gate must not shadow %q", alias)
		}
	}
}

func TestPermissionSuggestionsExcludeHardcodedAndIncludeObservedAndCatalog(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	mgr.RecordObservedPermission("obs.plugin.use")
	mgr.RegisterBackendCatalog("survival", []string{"backend.plugin.fly"}, nil)

	suggester := buildSuggestions(nil, mgr)
	builder := &brigodier.SuggestionsBuilder{
		Input:          "/spg user Alice permission set ",
		InputLowerCase: "/spg user alice permission set ",
		Start:          5,
		Remaining:      "user Alice permission set ",
	}
	res := suggester(nil, builder)
	got := make(map[string]bool, len(res.Suggestions))
	for _, s := range res.Suggestions {
		got[s.Text] = true
	}
	for _, want := range []string{"obs.plugin.use", "backend.plugin.fly", "stonyperms.admin", "gate.command.glist"} {
		if !got[want] {
			t.Fatalf("expected permission suggestion %q, got %v", want, res.Suggestions)
		}
	}
	for _, forbidden := range []string{
		"bettertab.admin",
		"simplewhitelist.admin",
		"skinschanger.admin",
		"minecraft.command.gamemode",
		"minecraft.command.teleport",
		"gate.command.alert",
		"gate.command.find",
		"gate.command.ping",
	} {
		if got[forbidden] {
			t.Fatalf("permission suggestions must not hardcode %q", forbidden)
		}
	}

	// Stored group/user nodes must also appear in /spg autocomplete (matching StonyPermsWeb).
	def := mgr.GetGroup("default")
	def.AddNode(model.NewNode("minecraft:command.gamemode", true))
	def.AddNode(model.NewNode("minecraft.", true))
	if err := mgr.SaveGroup(def); err != nil {
		t.Fatalf("save default group: %v", err)
	}
	resStored := buildSuggestions(nil, mgr)(nil, builder)
	gotStored := make(map[string]bool, len(resStored.Suggestions))
	for _, s := range resStored.Suggestions {
		gotStored[s.Text] = true
	}
	for _, want := range []string{"minecraft:command.gamemode", "minecraft."} {
		if !gotStored[want] {
			t.Fatalf("expected stored permission %q in /spg suggestions, got %v", want, resStored.Suggestions)
		}
	}

	mgr.SetWebConfig(manager.WebConfig{BaseURL: "http://127.0.0.1:8737", PluginVersion: "0.5.9", LiveSave: true})
	src := &dummySource{}
	if err := HandleInfo(mgr, src); err != nil {
		t.Fatalf("HandleInfo: %v", err)
	}
	infoText := strings.Join(src.messages, "\n")
	for _, want := range []string{"v0.5.9", "Gate", "json", "Observed Perms:", "Backend Catalogs:"} {
		if !strings.Contains(infoText, want) {
			t.Fatalf("HandleInfo missing %q in:\n%s", want, infoText)
		}
	}
	if strings.Contains(infoText, "JSON Flat-File") {
		t.Fatalf("HandleInfo should report real storage target instead of hardcoded JSON Flat-File:\n%s", infoText)
	}
}

func TestWriteScopeHealthPrefixAliasAndWordingParity(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	if _, err := mgr.CreateGroup("vip", 50, "VIP"); err != nil {
		t.Fatalf("create vip: %v", err)
	}

	// stonyperms.write-only allows read/write commands + health, denies admin commands.
	writer := &limitedSource{perms: map[string]bool{"stonyperms.write": true}}
	for _, allowed := range [][]string{
		{"info"},
		{"health"},
		{"listgroups"},
		{"group", "vip", "info"},
		{"group", "vip", "prefix", "set", "100", "&a[VIP] "},
		{"group", "vip", "perm", "set", "minecraft.command.gamemode", "true"},
	} {
		writer.messages = nil
		if err := Dispatch(mgr, writer, allowed); err != nil {
			t.Fatalf("dispatch %v: %v", allowed, err)
		}
		joined := strings.Join(writer.messages, "\n")
		if strings.Contains(joined, "do not have permission") {
			t.Fatalf("write-only should be allowed %v, got: %s", allowed, joined)
		}
		if strings.Contains(joined, "Unknown group subcommand") || strings.Contains(joined, "Unknown subcommand") {
			t.Fatalf("unexpected unknown subcommand for %v: %s", allowed, joined)
		}
	}

	// Verify prefix shorthand persisted on vip.
	vip := mgr.GetGroup("vip")
	if vip == nil || len(vip.Prefixes) != 1 || vip.Prefixes[0].Value != "&a[VIP] " || vip.Prefixes[0].Priority != 100 {
		t.Fatalf("expected prefix shorthand to save [100]='&a[VIP] ', got: %+v", vip)
	}

	// Verify no trailing whitespace on perm set without contexts.
	if len(writer.messages) == 0 || strings.HasSuffix(writer.messages[0], " ") {
		t.Fatalf("perm set message should not have trailing space: %q", writer.messages)
	}

	// Admin-only commands must be denied for stonyperms.write-only.
	for _, denied := range [][]string{
		{"sync"},
		{"reload"},
		{"reloadconfig"},
		{"networksync"},
		{"log", "recent"},
		{"export", "backup.json"},
		{"import", "backup.json"},
	} {
		writer.messages = nil
		if err := Dispatch(mgr, writer, denied); err != nil {
			t.Fatalf("dispatch %v: %v", denied, err)
		}
		joined := strings.Join(writer.messages, "\n")
		if !strings.Contains(joined, "do not have permission") {
			t.Fatalf("write-only must be denied %v, got: %s", denied, joined)
		}
	}

	// Health output contains expected summary.
	admin := &dummySource{}
	if err := Dispatch(mgr, admin, []string{"health"}); err != nil {
		t.Fatalf("health: %v", err)
	}
	if len(admin.messages) == 0 || !strings.Contains(admin.messages[0], "Hub health: ok") {
		t.Fatalf("unexpected health output: %v", admin.messages)
	}

	// Bad duration must not stutter "invalid duration ... invalid duration".
	admin.messages = nil
	if err := Dispatch(mgr, admin, []string{"group", "vip", "perm", "settemp", "foo.bar", "true", "notaduration"}); err != nil {
		t.Fatalf("settemp bad duration: %v", err)
	}
	errOut := strings.Join(admin.messages, "\n")
	if strings.Count(strings.ToLower(errOut), "invalid duration") != 1 {
		t.Fatalf("expected single 'invalid duration' without stutter, got: %s", errOut)
	}

	// deletegroup / deletetrack on missing entities must report an error, not success.
	admin.messages = nil
	if err := Dispatch(mgr, admin, []string{"deletegroup", "nosuchgroup"}); err != nil {
		t.Fatalf("deletegroup missing: %v", err)
	}
	if got := strings.Join(admin.messages, "\n"); !strings.Contains(got, "Failed to delete group") {
		t.Fatalf("expected failure deleting missing group, got: %s", got)
	}

	admin.messages = nil
	if err := Dispatch(mgr, admin, []string{"deletetrack", "nosuchtrack"}); err != nil {
		t.Fatalf("deletetrack missing: %v", err)
	}
	if got := strings.Join(admin.messages, "\n"); !strings.Contains(got, "Failed to delete track") {
		t.Fatalf("expected failure deleting missing track, got: %s", got)
	}

	// applyedits file on missing file must not leak host filesystem paths.
	admin.messages = nil
	if err := Dispatch(mgr, admin, []string{"applyedits", "file", "nonexistent.spedit"}); err != nil {
		t.Fatalf("applyedits missing file: %v", err)
	}
	if got := strings.Join(admin.messages, "\n"); strings.Contains(got, "/tmp/") || !strings.Contains(got, "not found") {
		t.Fatalf("applyedits missing file should be clean and not leak paths, got: %s", got)
	}

	// group info must display configured prefixes.
	admin.messages = nil
	if err := Dispatch(mgr, admin, []string{"group", "vip", "info"}); err != nil {
		t.Fatalf("group vip info: %v", err)
	}
	if got := strings.Join(admin.messages, "\n"); !strings.Contains(got, "Prefixes (1)") || !strings.Contains(got, "[VIP]") {
		t.Fatalf("expected group info to show prefixes, got: %s", got)
	}

	// perm set with bad value gives clear value/duration error instead of invalid context.
	admin.messages = nil
	if err := Dispatch(mgr, admin, []string{"group", "vip", "perm", "set", "foo.bar", "notabool"}); err != nil {
		t.Fatalf("perm set bad bool: %v", err)
	}
	if got := strings.Join(admin.messages, "\n"); !strings.Contains(got, "Invalid value or duration 'notabool'") {
		t.Fatalf("expected clear value/duration error, got: %s", got)
	}
}
