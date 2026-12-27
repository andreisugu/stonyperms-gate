package command

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"go.minekube.com/brigodier"
	c "go.minekube.com/common/minecraft/component"
	"go.minekube.com/gate/pkg/command"
	"go.minekube.com/gate/pkg/util/permission"

	"github.com/andreisugu/stonyperms-gate/model"
)

// qolPlayerSource simulates an in-game player sender (Username() present so
// isPlayerSource() reports true) and retains raw components for click assertions.
type qolPlayerSource struct {
	components []c.Component
	texts      []string
}

func (p *qolPlayerSource) Username() string { return "QolTester" }

func (p *qolPlayerSource) SendMessage(message c.Component, opts ...command.MessageOption) error {
	p.components = append(p.components, message)
	p.texts = append(p.texts, fmtComponent(message))
	return nil
}

func (p *qolPlayerSource) HasPermission(perm string) bool { return true }

func (p *qolPlayerSource) PermissionValue(perm string) permission.TriState { return permission.True }

func (p *qolPlayerSource) joined() string { return strings.Join(p.texts, "\n") }

func (p *qolPlayerSource) clicks() []c.ClickEvent {
	var out []c.ClickEvent
	for _, comp := range p.components {
		collectClickEvents(comp, &out)
	}
	return out
}

// qolConsoleSource simulates a console sender (no Username()) and retains raw
// components so tests can assert zero click events.
type qolConsoleSource struct {
	components []c.Component
	texts      []string
}

func (p *qolConsoleSource) SendMessage(message c.Component, opts ...command.MessageOption) error {
	p.components = append(p.components, message)
	p.texts = append(p.texts, fmtComponent(message))
	return nil
}

func (p *qolConsoleSource) HasPermission(perm string) bool { return true }

func (p *qolConsoleSource) PermissionValue(perm string) permission.TriState { return permission.True }

func (p *qolConsoleSource) joined() string { return strings.Join(p.texts, "\n") }

func (p *qolConsoleSource) clicks() []c.ClickEvent {
	var out []c.ClickEvent
	for _, comp := range p.components {
		collectClickEvents(comp, &out)
	}
	return out
}

func assertNoConsoleBracketSpam(t *testing.T, out string) {
	t.Helper()
	for _, bracket := range []string{"[◀ Prev]", "[Next ▶]", "[Insert]", "[Run]", "[Help:"} {
		if strings.Contains(out, bracket) {
			t.Fatalf("console output must not contain %q, got:\n%s", bracket, out)
		}
	}
}

// TestHelpAllTopicsAndPagesAudience verifies every canonical help topic,
// numeric page, alias, and the unknown-topic error render clickable components
// for players and bracket-free plain text for console.
func TestHelpAllTopicsAndPagesAudience(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	topics := []string{
		// Page 1 - general
		"general", "gen", "overview", "1",
		// Page 2 - user
		"user", "users", "u", "2",
		// Page 3 - group
		"group", "groups", "g", "3",
		// Page 4 - track
		"track", "tracks", "t", "4",
		// Topic: meta
		"meta", "affix", "affixes", "prefix", "suffix", "m",
		// Topic: bulkupdate
		"bulkupdate", "bulk", "bu",
		// Topic: editor
		"editor", "ed", "web", "applyedits", "tree",
		// Topic: log
		"log", "logs", "history", "audit",
		// Topic: contexts
		"contexts", "context", "ctx", "duration", "temp",
	}

	for _, topic := range topics {
		player := &qolPlayerSource{}
		if err := Dispatch(mgr, player, []string{"help", topic}); err != nil {
			t.Fatalf("help %s (player): %v", topic, err)
		}
		if len(player.components) == 0 {
			t.Fatalf("help %s (player): returned no messages", topic)
		}
		if len(player.clicks()) == 0 {
			t.Fatalf("help %s (player): expected clickable components, got none", topic)
		}

		console := &qolConsoleSource{}
		if err := Dispatch(mgr, console, []string{"help", topic}); err != nil {
			t.Fatalf("help %s (console): %v", topic, err)
		}
		out := console.joined()
		if strings.TrimSpace(out) == "" {
			t.Fatalf("help %s (console): returned no messages", topic)
		}
		assertNoConsoleBracketSpam(t, out)
		if len(console.clicks()) != 0 {
			t.Fatalf("help %s (console): expected zero click events", topic)
		}
	}

	// Case-insensitive aliases resolve to the same rich output.
	for _, topic := range []string{"GENERAL", "User", "Meta", "BULK", "Log", "CTX"} {
		console := &qolConsoleSource{}
		if err := Dispatch(mgr, console, []string{"help", topic}); err != nil {
			t.Fatalf("help %s: %v", topic, err)
		}
		if strings.TrimSpace(console.joined()) == "" {
			t.Fatalf("help %s: empty output", topic)
		}
	}

	// Unknown topic: red error + [Help Index] chip (player) / plain topics (console).
	player := &qolPlayerSource{}
	if err := Dispatch(mgr, player, []string{"help", "nope"}); err != nil {
		t.Fatalf("help unknown (player): %v", err)
	}
	pjoined := player.joined()
	if !strings.Contains(pjoined, "Unknown help topic") || !strings.Contains(pjoined, "nope") {
		t.Fatalf("expected unknown-topic error naming 'nope', got:\n%s", pjoined)
	}
	if !strings.Contains(pjoined, "[Help Index]") {
		t.Fatalf("expected [Help Index] chip, got:\n%s", pjoined)
	}
	foundHelpIndex := false
	for _, ce := range player.clicks() {
		if ce.Value() == "/spg help" {
			foundHelpIndex = true
		}
	}
	if !foundHelpIndex {
		t.Fatal("expected Help Index click command pointing at /spg help")
	}

	console := &qolConsoleSource{}
	if err := Dispatch(mgr, console, []string{"help", "nope"}); err != nil {
		t.Fatalf("help unknown (console): %v", err)
	}
	cjoined := console.joined()
	if !strings.Contains(cjoined, "Unknown help topic") || !strings.Contains(cjoined, "Valid topics") {
		t.Fatalf("expected unknown-topic error + valid topic list for console, got:\n%s", cjoined)
	}
	assertNoConsoleBracketSpam(t, cjoined)
}

// TestSuggestionsQoLTopicsHistoryBulkupdate verifies the upgraded tab
// completion for help topics, the history alias, bulkupdate constraint
// clauses, group/track list, and quote-aware argument offsets.
func TestSuggestionsQoLTopicsHistoryBulkupdate(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	suggester := buildSuggestions(nil, mgr)

	suggestFor := func(input string) *brigodier.Suggestions {
		builder := &brigodier.SuggestionsBuilder{
			Input:          input,
			InputLowerCase: strings.ToLower(input),
			Start:          5, // "/spg " literal occupies indices 0..4
			Remaining:      input[5:],
		}
		return suggester(nil, builder)
	}

	texts := func(s *brigodier.Suggestions) []string {
		out := make([]string, 0, len(s.Suggestions))
		for _, sg := range s.Suggestions {
			out = append(out, sg.Text)
		}
		return out
	}

	contains := func(list []string, want string) bool {
		for _, v := range list {
			if v == want {
				return true
			}
		}
		return false
	}

	// help / ? suggest numeric pages and all 9 canonical topics.
	for _, root := range []string{"/spg help ", "/spg ? "} {
		got := texts(suggestFor(root))
		for _, want := range []string{"1", "2", "3", "4", "general", "user", "group", "track", "meta", "bulkupdate", "editor", "log", "contexts"} {
			if !contains(got, want) {
				t.Fatalf("help suggestions for %q missing %q, got %v", root, want, got)
			}
		}
	}

	// history alias completes log subcommands.
	got := texts(suggestFor("/spg history "))
	for _, want := range []string{"recent", "search", "userhistory", "grouphistory", "trackhistory", "notify"} {
		if !contains(got, want) {
			t.Fatalf("history suggestions missing %q, got %v", want, got)
		}
	}

	// bulkupdate deep constraint completion.
	got = texts(suggestFor("/spg bulkupdate all delete "))
	for _, want := range []string{"where", "--confirm", "permission", "value", "server", "world"} {
		if !contains(got, want) {
			t.Fatalf("bulkupdate delete start missing %q, got %v", want, got)
		}
	}

	got = texts(suggestFor("/spg bulkupdate all delete where "))
	if !contains(got, "permission") || !contains(got, "server") {
		t.Fatalf("bulkupdate after 'where' missing constraint fields, got %v", got)
	}
	if contains(got, "where") {
		t.Fatalf("bulkupdate after 'where' should not re-suggest 'where', got %v", got)
	}

	got = texts(suggestFor("/spg bulkupdate all delete where permission "))
	for _, want := range []string{"==", "!=", "~~", "!~"} {
		if !contains(got, want) {
			t.Fatalf("bulkupdate after field missing operator %q, got %v", want, got)
		}
	}

	got = texts(suggestFor("/spg bulkupdate all delete where permission == old.* "))
	for _, want := range []string{"where", "and", "--confirm"} {
		if !contains(got, want) {
			t.Fatalf("bulkupdate after full constraint missing %q, got %v", want, got)
		}
	}

	got = texts(suggestFor("/spg bulkupdate all delete where permission == old.* and "))
	if !contains(got, "permission") || !contains(got, "world") {
		t.Fatalf("bulkupdate after 'and' missing constraint fields, got %v", got)
	}

	got = texts(suggestFor("/spg bulkupdate all update permission essentials.fly "))
	if !contains(got, "where") || !contains(got, "--confirm") {
		t.Fatalf("bulkupdate update constraints missing where/--confirm, got %v", got)
	}

	// group list / track list completions.
	if got := texts(suggestFor("/spg group ")); !contains(got, "list") {
		t.Fatalf("group suggestions missing 'list', got %v", got)
	}
	if got := texts(suggestFor("/spg track ")); !contains(got, "list") {
		t.Fatalf("track suggestions missing 'list', got %v", got)
	}

	// Quote-aware splitting keeps argument offsets aligned: a quoted affix
	// value must not shift the meta action position (strings.Fields would
	// split it into two tokens and land in the wrong switch case).
	quoted := suggestFor("/spg group vip meta setprefix \"&7[A] \" ")
	if len(quoted.Suggestions) == 0 {
		t.Fatal("expected prefix templates after quoted setprefix argument, got none")
	}
	for _, sg := range quoted.Suggestions {
		if !strings.HasPrefix(sg.Text, "\"") {
			t.Fatalf("expected quoted prefix template suggestions, got %q", sg.Text)
		}
		if sg.Range.Start != len("/spg group vip meta setprefix \"&7[A] \" ") {
			t.Fatalf("expected suggestion Range.Start %d, got %d", len("/spg group vip meta setprefix \"&7[A] \" "), sg.Range.Start)
		}
	}

	// permissions/perms aliases complete permission actions.
	got = texts(suggestFor("/spg user Steve permissions "))
	if !contains(got, "set") || !contains(got, "settemp") {
		t.Fatalf("permissions alias suggestions missing actions, got %v", got)
	}

	// permanent duration token + world/gamemode context hints.
	got = texts(suggestFor("/spg user Steve parent addtemp vip "))
	if !contains(got, "permanent") || !contains(got, "1h") {
		t.Fatalf("addtemp duration suggestions missing permanent/1h, got %v", got)
	}
	got = texts(suggestFor("/spg user Steve permission set fly.use true "))
	if !contains(got, "server=lobby") || !contains(got, "world=hub") || !contains(got, "gamemode=survival") {
		t.Fatalf("context suggestions missing server/world/gamemode hints, got %v", got)
	}

	// settemp modifier offset when [true|false] is omitted: after the
	// duration, suggest modifiers/contexts rather than more durations.
	got = texts(suggestFor("/spg user Steve permission settemp fly.use 1h "))
	if !contains(got, "accumulate") || !contains(got, "deny") {
		t.Fatalf("settemp without boolean should suggest modifiers after duration, got %v", got)
	}
	// With the boolean present, the duration slot still comes first.
	got = texts(suggestFor("/spg user Steve permission settemp fly.use true "))
	if !contains(got, "1h") || !contains(got, "permanent") {
		t.Fatalf("settemp with boolean should suggest durations, got %v", got)
	}
}

// TestBulkUpdateAndKeywordAndConfirmAudience verifies the optional "and"
// keyword between where constraints and the audience-aware confirm prompt.
func TestBulkUpdateAndKeywordAndConfirmAudience(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	_, _ = mgr.CreateGroup("vip", 20, "")
	setup := &dummySource{}
	_ = Dispatch(mgr, setup, []string{"group", "vip", "permission", "set", "essentials.fly", "true"})
	_ = Dispatch(mgr, setup, []string{"user", "Bob", "permission", "set", "essentials.fly", "true"})
	_ = Dispatch(mgr, setup, []string{"user", "Carol", "permission", "set", "essentials.fly", "true"})

	// Console: preview with "and" chaining two constraints, then confirm.
	console := &dummySource{}
	err := Dispatch(mgr, console, []string{"bulkupdate", "all", "update", "permission", "essentials.fly.v2",
		"where", "permission", "==", "essentials.fly", "and", "value", "==", "true"})
	if err != nil {
		t.Fatalf("bulkupdate preview with and: %v", err)
	}
	joined := strings.Join(console.messages, "\n")
	if !strings.Contains(joined, "nodes matched") {
		t.Fatalf("expected bulk preview summary, got:\n%s", joined)
	}
	idx := strings.Index(joined, "/spg bulkupdate confirm ")
	if idx < 0 {
		t.Fatalf("expected plain confirm prompt for console, got:\n%s", joined)
	}
	codePart := strings.Fields(joined[idx+len("/spg bulkupdate confirm "):])[0]
	code := strings.TrimRight(codePart, "]")

	if err := Dispatch(mgr, console, []string{"bulkupdate", "confirm", code}); err != nil {
		t.Fatalf("bulkupdate confirm: %v", err)
	}
	bob := mgr.GetUserByName("Bob")
	if !mgr.HasPermission(bob, "essentials.fly.v2", nil) {
		t.Fatal("expected and-chained bulk update to apply essentials.fly.v2 to Bob")
	}
	if mgr.HasPermission(bob, "essentials.fly", nil) {
		t.Fatal("expected original essentials.fly node to be renamed away")
	}

	// Player: clickable RunCommand confirm button with the code visible.
	player := &qolPlayerSource{}
	if err := Dispatch(mgr, player, []string{"bulkupdate", "all", "update", "permission", "essentials.fly.v3",
		"where", "permission", "==", "essentials.fly.v2"}); err != nil {
		t.Fatalf("player bulkupdate preview: %v", err)
	}
	pjoined := player.joined()
	if !strings.Contains(pjoined, "/spg bulkupdate confirm ") {
		t.Fatalf("expected confirm command visible for player, got:\n%s", pjoined)
	}
	foundConfirm := false
	var confirmCmd string
	for _, ce := range player.clicks() {
		if ce.Action().Name() == "run_command" && strings.HasPrefix(ce.Value(), "/spg bulkupdate confirm ") {
			foundConfirm = true
			confirmCmd = ce.Value()
		}
	}
	if !foundConfirm {
		t.Fatalf("expected clickable RunCommand confirm button for player, clicks: %v", player.clicks())
	}
	pidx := strings.Index(pjoined, "/spg bulkupdate confirm ")
	pcode := strings.TrimRight(strings.Fields(pjoined[pidx+len("/spg bulkupdate confirm "):])[0], "]")
	if confirmCmd != "/spg bulkupdate confirm "+pcode {
		t.Fatalf("confirm button command %q does not match visible code %q", confirmCmd, pcode)
	}
	if err := Dispatch(mgr, player, []string{"bulkupdate", "confirm", pcode}); err != nil {
		t.Fatalf("player bulkupdate confirm: %v", err)
	}
	carol := mgr.GetUserByName("Carol")
	if !mgr.HasPermission(carol, "essentials.fly.v3", nil) {
		t.Fatal("expected player-confirmed bulk update to apply essentials.fly.v3 to Carol")
	}
}

// TestPaginationForAudienceWindowing verifies single-page, full, and compact
// windowed pagination rendering for both audiences.
func TestPaginationForAudienceWindowing(t *testing.T) {
	// Single page: player bar without windowing, console emits nothing.
	one := fmtComponent(PaginationForAudience(true, "/spg help", 1, 1))
	if strings.Contains(one, "...") {
		t.Fatalf("single page must not window: %s", one)
	}
	if got := fmtComponent(PaginationForAudience(false, "/spg help", 1, 1)); got != "" {
		t.Fatalf("console single page should be empty, got %q", got)
	}

	// Four pages: every page button present, active page highlighted.
	four := fmtComponent(PaginationForAudience(true, "/spg help", 2, 4))
	for _, want := range []string{"[1]", "[2]", "[3]", "[4]"} {
		if !strings.Contains(four, want) {
			t.Fatalf("expected %s in 4-page footer: %s", want, four)
		}
	}
	consoleFour := fmtComponent(PaginationForAudience(false, "/spg help", 2, 4))
	if !strings.Contains(consoleFour, "Page 2/4") || !strings.Contains(consoleFour, "/spg help 3") {
		t.Fatalf("console footer must hint the next page: %q", consoleFour)
	}
	if strings.Contains(consoleFour, "[") {
		t.Fatalf("console footer must not contain brackets: %q", consoleFour)
	}

	// Ten pages from page 5: compact window with ellipses.
	ten := fmtComponent(PaginationForAudience(true, "/spg help", 5, 10))
	for _, want := range []string{"[1]", "[4]", "[5]", "[6]", "[10]", "..."} {
		if !strings.Contains(ten, want) {
			t.Fatalf("expected %s in windowed footer: %s", want, ten)
		}
	}
	for _, unwanted := range []string{"[2]", "[3]", "[7]", "[8]", "[9]"} {
		if strings.Contains(ten, unwanted) {
			t.Fatalf("unexpected %s in windowed footer: %s", unwanted, ten)
		}
	}
	consoleTen := fmtComponent(PaginationForAudience(false, "/spg help", 5, 10))
	if !strings.Contains(consoleTen, "Page 5/10") || !strings.Contains(consoleTen, "/spg help 6") {
		t.Fatalf("console windowed footer must stay plain: %q", consoleTen)
	}
	if strings.Contains(consoleTen, "[") {
		t.Fatalf("console footer must not contain brackets: %q", consoleTen)
	}
}

// TestSendErrorWithHintAudience verifies clickable examples + help chip for
// players and clean Try/See plain lines for console.
func TestSendErrorWithHintAudience(t *testing.T) {
	examples := []CommandExample{
		{Command: "/spg bulkupdate groups update server survival where server == lobby", Description: "Mass-update with a where constraint"},
	}

	player := &qolPlayerSource{}
	if err := SendErrorWithHint(player, "invalid constraint near 'foo'", "bulkupdate", examples); err != nil {
		t.Fatalf("player hint: %v", err)
	}
	if len(player.texts) == 0 || !strings.Contains(player.texts[0], "invalid constraint near 'foo'") {
		t.Fatalf("expected primary error line first, got:\n%s", player.joined())
	}
	if !strings.Contains(player.joined(), "[Help: bulkupdate]") {
		t.Fatalf("expected [Help: bulkupdate] chip, got:\n%s", player.joined())
	}
	var foundSuggest, foundHelp bool
	for _, ce := range player.clicks() {
		switch ce.Value() {
		case "/spg bulkupdate groups update server survival where server == lobby":
			foundSuggest = true
		case "/spg help bulkupdate":
			foundHelp = true
		}
	}
	if !foundSuggest {
		t.Fatal("expected SuggestCommand example line for player")
	}
	if !foundHelp {
		t.Fatal("expected RunCommand help chip for player")
	}

	console := &qolConsoleSource{}
	if err := SendErrorWithHint(console, "invalid constraint near 'foo'", "bulkupdate", examples); err != nil {
		t.Fatalf("console hint: %v", err)
	}
	cjoined := console.joined()
	if !strings.Contains(cjoined, "invalid constraint near 'foo'") {
		t.Fatalf("expected primary error line for console, got:\n%s", cjoined)
	}
	if !strings.Contains(cjoined, "Try: /spg bulkupdate groups update server survival where server == lobby") {
		t.Fatalf("expected plain Try line, got:\n%s", cjoined)
	}
	if !strings.Contains(cjoined, "See: /spg help bulkupdate") {
		t.Fatalf("expected plain See line, got:\n%s", cjoined)
	}
	assertNoConsoleBracketSpam(t, cjoined)
	if len(console.clicks()) != 0 {
		t.Fatal("console hint must not emit click events")
	}
}

// TestUserQoLAliasesShowTracksAndList verifies user perms/primarygroup
// shortcuts, showtracks inherited-parent filtering, and group/track list.
func TestUserQoLAliasesShowTracksAndList(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	_, _ = mgr.CreateGroup("default", 0, "")
	_, _ = mgr.CreateGroup("vip", 20, "")
	_, _ = mgr.CreateGroup("mvp", 30, "")

	donors, _ := mgr.CreateTrack("donors")
	_ = donors.Append("vip")
	_ = donors.Append("mvp")
	_ = mgr.SaveTrack(donors)
	staff, _ := mgr.CreateTrack("staff")
	_ = staff.Append("mvp")
	_ = mgr.SaveTrack(staff)

	src := &dummySource{}

	// perms alias sets a direct permission.
	id := uuid.New()
	_ = mgr.GetOrCreateUser(id, "QolUser")
	if err := Dispatch(mgr, src, []string{"user", "QolUser", "perms", "set", "fly.use", "true"}); err != nil {
		t.Fatalf("perms alias: %v", err)
	}
	if u := mgr.GetUser(id); u == nil || !mgr.HasPermission(u, "fly.use", nil) {
		t.Fatal("expected perms alias to set fly.use")
	}

	// permissions alias works too.
	if err := Dispatch(mgr, src, []string{"user", "QolUser", "permissions", "set", "kit.vip", "true"}); err != nil {
		t.Fatalf("permissions alias: %v", err)
	}
	if u := mgr.GetUser(id); u == nil || !mgr.HasPermission(u, "kit.vip", nil) {
		t.Fatal("expected permissions alias to set kit.vip")
	}

	// primarygroup / setprimarygroup shortcuts.
	if err := Dispatch(mgr, src, []string{"user", "QolUser", "primarygroup", "vip"}); err != nil {
		t.Fatalf("primarygroup: %v", err)
	}
	if u := mgr.GetUser(id); u == nil || u.PrimaryGroup != "vip" {
		t.Fatalf("expected primary group vip, got %+v", u)
	}
	if err := Dispatch(mgr, src, []string{"user", "QolUser", "setprimarygroup", "mvp"}); err != nil {
		t.Fatalf("setprimarygroup: %v", err)
	}
	if u := mgr.GetUser(id); u == nil || u.PrimaryGroup != "mvp" {
		t.Fatalf("expected primary group mvp, got %+v", u)
	}

	// showtracks: membership via primary group OR active inherited parents.
	heirID := uuid.New()
	_ = mgr.GetOrCreateUser(heirID, "Heir")
	heir := mgr.GetUserCopy(heirID)
	heir.PrimaryGroup = "default"
	heir.Parents = []model.Inheritance{model.NewInheritance("vip")}
	_ = mgr.SaveUser(heir)

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"user", "Heir", "showtracks"}); err != nil {
		t.Fatalf("showtracks: %v", err)
	}
	out := strings.Join(src.messages, "\n")
	if !strings.Contains(out, "donors") || !strings.Contains(out, "[vip]") {
		t.Fatalf("expected Heir to belong to donors via inherited vip parent, got:\n%s", out)
	}
	if strings.Contains(out, "staff") {
		t.Fatalf("Heir must not be listed in staff (no mvp membership), got:\n%s", out)
	}

	// Expired parents do not confer track membership. Use a primary group
	// that is not part of any seeded or created track so only the expired
	// mvp parent could possibly match.
	expiredID := uuid.New()
	_ = mgr.GetOrCreateUser(expiredID, "ExpiredGuy")
	expired := mgr.GetUserCopy(expiredID)
	expired.PrimaryGroup = "orphan"
	expiredInh := model.NewInheritance("mvp")
	expiredInh.Expiry = time.Now().Add(-time.Hour).Unix()
	expired.Parents = []model.Inheritance{expiredInh}
	_ = mgr.SaveUser(expired)

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"user", "ExpiredGuy", "showtracks"}); err != nil {
		t.Fatalf("showtracks expired: %v", err)
	}
	out = strings.Join(src.messages, "\n")
	if !strings.Contains(out, "does not belong to any track") {
		t.Fatalf("expected clear no-track message for expired-only membership, got:\n%s", out)
	}
	if strings.Contains(out, "donors") || strings.Contains(out, "staff") {
		t.Fatalf("expired parent must not list tracks, got:\n%s", out)
	}

	// group list / track list parity dispatch.
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"group", "list"}); err != nil {
		t.Fatalf("group list: %v", err)
	}
	gout := strings.Join(src.messages, "\n")
	if !strings.Contains(gout, "Groups (") || !strings.Contains(gout, "vip") || !strings.Contains(gout, "mvp") {
		t.Fatalf("group list output missing groups:\n%s", gout)
	}

	src.messages = nil
	if err := Dispatch(mgr, src, []string{"track", "list"}); err != nil {
		t.Fatalf("track list: %v", err)
	}
	tout := strings.Join(src.messages, "\n")
	if !strings.Contains(tout, "Tracks (") || !strings.Contains(tout, "donors") || !strings.Contains(tout, "staff") {
		t.Fatalf("track list output missing tracks:\n%s", tout)
	}

	// Players get clickable chips on group list and clickable names on track list.
	player := &qolPlayerSource{}
	if err := Dispatch(mgr, player, []string{"group", "list"}); err != nil {
		t.Fatalf("group list (player): %v", err)
	}
	foundGroupInfo := false
	for _, ce := range player.clicks() {
		if ce.Value() == "/spg group vip info" || ce.Value() == "/spg group mvp listmembers" {
			foundGroupInfo = true
		}
	}
	if !foundGroupInfo {
		t.Fatalf("expected clickable group Info/Members chips, clicks: %v", player.clicks())
	}

	player = &qolPlayerSource{}
	if err := Dispatch(mgr, player, []string{"track", "list"}); err != nil {
		t.Fatalf("track list (player): %v", err)
	}
	foundTrackInfo := false
	for _, ce := range player.clicks() {
		if ce.Value() == "/spg track donors info" {
			foundTrackInfo = true
		}
	}
	if !foundTrackInfo {
		t.Fatalf("expected clickable track name -> /spg track donors info, clicks: %v", player.clicks())
	}
}

// TestLogPaginationAndMultiwordSearch verifies the log pagination footer and
// multi-word log search queries.
func TestLogPaginationAndMultiwordSearch(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	for i := 0; i < 10; i++ {
		mgr.LogAction("Tester", "user", "Steve", "audit entry number")
	}
	mgr.LogAction("Tester", "user", "Steve", "Set permission fly.use for Steve")

	// 10 entries with pageSize 8 -> 2 pages.
	console := &qolConsoleSource{}
	if err := Dispatch(mgr, console, []string{"log", "recent"}); err != nil {
		t.Fatalf("log recent: %v", err)
	}
	cjoined := console.joined()
	if !strings.Contains(cjoined, "Page 1/2") {
		t.Fatalf("expected 2-page log header, got:\n%s", cjoined)
	}
	if !strings.Contains(cjoined, "run /spg log recent 2 for more.") {
		t.Fatalf("expected plain next-page hint, got:\n%s", cjoined)
	}
	assertNoConsoleBracketSpam(t, cjoined)

	player := &qolPlayerSource{}
	if err := Dispatch(mgr, player, []string{"log", "recent"}); err != nil {
		t.Fatalf("log recent (player): %v", err)
	}
	foundNext := false
	for _, ce := range player.clicks() {
		if ce.Value() == "/spg log recent 2" {
			foundNext = true
		}
	}
	if !foundNext {
		t.Fatalf("expected clickable next-page button, clicks: %v", player.clicks())
	}

	// Multi-word search query (trailing positive int = page).
	src := &dummySource{}
	if err := Dispatch(mgr, src, []string{"log", "search", "permission", "fly"}); err != nil {
		t.Fatalf("log search multiword: %v", err)
	}
	out := strings.Join(src.messages, "\n")
	if !strings.Contains(out, "Search Log: 'permission fly'") || !strings.Contains(out, "fly.use") {
		t.Fatalf("expected multi-word search match, got:\n%s", out)
	}

	// Trailing page number is consumed as the page, not the query.
	src.messages = nil
	if err := Dispatch(mgr, src, []string{"log", "search", "permission", "fly", "2"}); err != nil {
		t.Fatalf("log search paged: %v", err)
	}
	out = strings.Join(src.messages, "\n")
	if !strings.Contains(out, "Search Log: 'permission fly'") {
		t.Fatalf("expected trailing int to be parsed as page, got:\n%s", out)
	}
}
