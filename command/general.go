package command

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	c "go.minekube.com/common/minecraft/component"
	"go.minekube.com/gate/pkg/command"

	"github.com/andreisugu/stonyperms-gate/engine"
	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
)

// HandleRoot displays StonyPerms version, stats, and quick overview or specific help page.
func HandleRoot(mgr *manager.Manager, src command.Source) error {
	return HandleHelp(mgr, src, nil)
}

// HandleHelp displays paginated, comprehensive command documentation with clickable commands.
func HandleHelp(mgr *manager.Manager, src command.Source, args []string) error {
	page := 1
	if len(args) > 0 {
		if p, err := strconv.Atoi(args[0]); err == nil && p > 0 {
			page = p
		}
	}
	if page > 4 {
		page = 4
	}

	uCount, gCount, tCount, _ := mgr.Stats()

	var components []c.Component

	switch page {
	case 1:
		components = append(components,
			MsgPlain(Header("StonyPerms Commands (Page 1/4 - General)")),
			MsgPlain(fmt.Sprintf("&7Proxy:&r &bMinekube Gate&r  &7•&r  &7Loaded:&r &e%d users&7, &e%d groups&7, &e%d tracks&r", uCount, gCount, tCount)),
			MsgPlain(Separator()),
			ClickableRunCmd("&b/spg info&r", "/spg info", "Display system diagnostic statistics & storage health"),
			ClickableRunCmd("&b/spg sync&r", "/spg sync", "Hot-reload all permissions data from disk"),
			ClickableRunCmd("&b/spg networksync&r", "/spg networksync", "Sync permissions across Gate and connected backends"),
			ClickableCmd("&b/spg search <query> [page]&r", "/spg search ", "Search users and groups by permission or parent"),
			ClickableCmd("&b/spg bulkupdate <scope> <update|delete> ...&r", "/spg bulkupdate ", "Mass update or delete matching nodes"),
			ClickableCmd("&b/spg export <file>&r", "/spg export ", "Export full permissions snapshot to JSON/.json.gz"),
			ClickableCmd("&b/spg import <file> [--replace]&r", "/spg import ", "Import permissions snapshot from file"),
			ClickableCmd("&b/spg check <user> <perm> [context...]&r", "/spg check ", "Evaluate permission with trace"),
			ClickableRunCmd("&b/spg editor [filter]&r", "/spg editor", "Open the interactive StonyPermsWeb editor"),
			ClickableCmd("&b/spg applyedits <code|file <name>>&r", "/spg applyedits ", "Apply saved edits from the web editor or a .spedit file"),
			ClickableCmd("&b/spg log notify <on|off>&r", "/spg log notify ", "Toggle LuckPerms-style editor diff broadcasts"),
			ClickableRunCmd("&b/spg tree [root]&r", "/spg tree", "Open the interactive Permission Tree viewer"),
			ClickableCmd("&b/spg verbose <on|off|record|paste> [filter]&r", "/spg verbose ", "Stream or record permission checks for web viewer"),
			ClickableCmd("&b/spg creategroup <group> [weight] [displayName]&r", "/spg creategroup ", "Create a new permission group"),
			ClickableCmd("&b/spg deletegroup <group>&r", "/spg deletegroup ", "Delete an existing group"),
			ClickableRunCmd("&b/spg listgroups&r", "/spg listgroups", "List all configured groups ordered by weight"),
			ClickableCmd("&b/spg createtrack <track>&r", "/spg createtrack ", "Create a new promotion track"),
			ClickableCmd("&b/spg deletetrack <track>&r", "/spg deletetrack ", "Delete a promotion track"),
			ClickableRunCmd("&b/spg listtracks&r", "/spg listtracks", "List all configured promotion tracks"),
			MsgPlain(Separator()),
			makeHelpNavFooter(1, 4),
		)

	case 2:
		components = append(components,
			MsgPlain(Header("StonyPerms Commands (Page 2/4 - Users)")),
			MsgPlain("&eBase Syntax:&r &b/spg user <user> <subcommand>&r  &7(Click to insert)&r"),
			MsgPlain(Separator()),
			ClickableCmd("&b/spg user <user> info&r", "/spg user ", "Display user UUID, primary group, parents, and nodes"),
			ClickableCmd("&b/spg user <user> permission set <node> [true/false] [context...]&r", "/spg user ", "Set permission node"),
			ClickableCmd("&b/spg user <user> permission unset <node> [context...]&r", "/spg user ", "Remove direct node"),
			ClickableCmd("&b/spg user <user> permission info [page]&r", "/spg user ", "List direct permission nodes"),
			ClickableCmd("&b/spg user <user> permission settemp <node> [val] <dur> [accumulate|replace|deny] [ctx]&r", "/spg user ", "Set temporary permission"),
			ClickableCmd("&b/spg user <user> permission unsettemp <node> [context...]&r", "/spg user ", "Remove temporary permission"),
			ClickableCmd("&b/spg user <user> parent add <group> [context...]&r", "/spg user ", "Add inherited parent group"),
			ClickableCmd("&b/spg user <user> parent set <group> [context...]&r", "/spg user ", "Set sole parent & primary group"),
			ClickableCmd("&b/spg user <user> parent remove <group> [context...]&r", "/spg user ", "Remove inherited parent group"),
			ClickableCmd("&b/spg user <user> parent switchprimarygroup <group>&r", "/spg user ", "Switch primary group"),
			ClickableCmd("&b/spg user <user> parent addtemp <group> <dur> [mod] [ctx]&r", "/spg user ", "Add temporary parent"),
			ClickableCmd("&b/spg user <user> parent removetemp <group> [ctx]&r", "/spg user ", "Remove temporary parent"),
			ClickableCmd("&b/spg user <user> parent settrack <track> <group> [ctx]&r", "/spg user ", "Set sole parent on track"),
			ClickableCmd("&b/spg user <user> meta <set|settemp|addprefix|setprefix> ...&r", "/spg user ", "Manage meta keys & stacked affixes"),
			ClickableCmd("&b/spg user <user> promote <track>&r", "/spg user ", "Progress player up a track"),
			ClickableCmd("&b/spg user <user> demote <track>&r", "/spg user ", "Demote player down a track"),
			ClickableCmd("&b/spg user <user> showtracks&r", "/spg user ", "Show user position in all tracks"),
			ClickableCmd("&b/spg user <user> clone <target>&r", "/spg user ", "Clone user data to another user"),
			ClickableCmd("&b/spg user <user> clear&r", "/spg user ", "Clear all permissions, parents, and metadata"),
			MsgPlain(Separator()),
			makeHelpNavFooter(2, 4),
		)

	case 3:
		components = append(components,
			MsgPlain(Header("StonyPerms Commands (Page 3/4 - Groups)")),
			MsgPlain("&eBase Syntax:&r &b/spg group <group> <subcommand>&r  &7(Click to insert)&r"),
			MsgPlain(Separator()),
			ClickableCmd("&b/spg group <group> info&r", "/spg group ", "Display group details, display name, weight, and nodes"),
			ClickableCmd("&b/spg group <group> setweight <weight>&r", "/spg group ", "Set group weight priority"),
			ClickableCmd("&b/spg group <group> setdisplayname <name>&r", "/spg group ", "Set colored display name"),
			ClickableCmd("&b/spg group <group> permission set <node> [true/false] [context...]&r", "/spg group ", "Set group permission"),
			ClickableCmd("&b/spg group <group> permission unset <node> [context...]&r", "/spg group ", "Remove group permission"),
			ClickableCmd("&b/spg group <group> permission settemp <node> <val> <duration> [context...]&r", "/spg group ", "Set temporary group permission"),
			ClickableCmd("&b/spg group <group> parent add <parentGroup> [context...]&r", "/spg group ", "Inherit from parent group"),
			ClickableCmd("&b/spg group <group> parent remove <parentGroup> [context...]&r", "/spg group ", "Remove parent group"),
			ClickableCmd("&b/spg group <group> meta setprefix [priority] <prefix>&r", "/spg group ", "Set group prefix"),
			ClickableCmd("&b/spg group <group> meta setsuffix [priority] <suffix>&r", "/spg group ", "Set group suffix"),
			ClickableCmd("&b/spg group <group> rename <newName>&r", "/spg group ", "Rename group"),
			ClickableCmd("&b/spg group <group> clone <newName>&r", "/spg group ", "Clone group to a new group"),
			ClickableCmd("&b/spg group <group> listmembers&r", "/spg group ", "List all users in this group"),
			ClickableCmd("&b/spg group <group> showtracks&r", "/spg group ", "Show tracks containing this group"),
			ClickableCmd("&b/spg group <group> clear&r", "/spg group ", "Clear all nodes and parents on this group"),
			MsgPlain(Separator()),
			makeHelpNavFooter(3, 4),
		)

	case 4:
		components = append(components,
			MsgPlain(Header("StonyPerms Commands (Page 4/4 - Tracks/Logs)")),
			MsgPlain("&eTrack Commands:&r &b/spg track <track> <subcommand>&r"),
			ClickableCmd("&b/spg track <track> info&r", "/spg track ", "View progression sequence of groups in track"),
			ClickableCmd("&b/spg track <track> append <group>&r", "/spg track ", "Append a group to end of track"),
			ClickableCmd("&b/spg track <track> insert <group> <pos>&r", "/spg track ", "Insert a group at position (1-based)"),
			ClickableCmd("&b/spg track <track> remove <group>&r", "/spg track ", "Remove a group from track"),
			ClickableCmd("&b/spg track <track> rename <newName>&r", "/spg track ", "Rename the track"),
			ClickableCmd("&b/spg track <track> clone <newName>&r", "/spg track ", "Clone track to a new track"),
			ClickableCmd("&b/spg track <track> editor&r", "/spg track ", "Open track in the web editor"),
			ClickableCmd("&b/spg track <track> clear&r", "/spg track ", "Clear all groups from track"),
			MsgPlain(Separator()),
			MsgPlain("&eAudit Log Commands:&r &b/spg log <subcommand>&r"),
			ClickableRunCmd("&b/spg log recent [page]&r", "/spg log recent", "View recent administrative actions"),
			ClickableCmd("&b/spg log search <query> [page]&r", "/spg log search ", "Search audit action logs"),
			ClickableCmd("&b/spg log userhistory <user> [page]&r", "/spg log userhistory ", "View changes for specific user"),
			ClickableCmd("&b/spg log grouphistory <group> [page]&r", "/spg log grouphistory ", "View changes for specific group"),
			ClickableCmd("&b/spg log trackhistory <track> [page]&r", "/spg log trackhistory ", "View changes for specific track"),
			MsgPlain(Separator()),
			makeHelpNavFooter(4, 4),
		)
	}

	for _, comp := range components {
		_ = src.SendMessage(comp)
	}
	return nil
}

func makeHelpNavFooter(currentPage, totalPages int) c.Component {
	var extra []c.Component

	// Prev button
	if currentPage > 1 {
		prevBtn := PageButton("&8[&b◀ Prev&8]&r", fmt.Sprintf("/spg help %d", currentPage-1), fmt.Sprintf("&eClick to go to Page %d", currentPage-1))
		extra = append(extra, prevBtn, Msg("  "))
	} else {
		extra = append(extra, Msg("&8[◀ Prev]&r  "))
	}

	// Direct Page numbers: [1] [2] [3] [4]
	for p := 1; p <= totalPages; p++ {
		if p == currentPage {
			extra = append(extra, Msg(fmt.Sprintf("&e&l[%d]&r ", p)))
		} else {
			btn := PageButton(fmt.Sprintf("&b[%d]&r ", p), fmt.Sprintf("/spg help %d", p), fmt.Sprintf("&eClick to open Page %d", p))
			extra = append(extra, btn)
		}
	}

	// Next button
	if currentPage < totalPages {
		nextBtn := PageButton("&8[&bNext ▶&8]&r", fmt.Sprintf("/spg help %d", currentPage+1), fmt.Sprintf("&eClick to go to Page %d", currentPage+1))
		extra = append(extra, Msg(" "), nextBtn)
	} else {
		extra = append(extra, Msg(" &8[Next ▶]&r"))
	}

	return &c.Text{
		Content: "",
		Extra:   extra,
	}
}

// HandleInfo displays detailed system diagnostic information.
func HandleInfo(mgr *manager.Manager, src command.Source) error {
	uCount, gCount, tCount, lCount := mgr.Stats()
	stackCfg := mgr.Engine().GetStackConfig()

	lines := []string{
		Header("StonyPerms System Info"),
		"&bStorage Type:&r &fJSON Flat-File&r",
		"&bStorage Status:&r &aConnected & Healthy&r",
		fmt.Sprintf("&bDefault Group:&r &e%s&r", mgr.DefaultGroup()),
		fmt.Sprintf("&bPrimary Group Calc:&r &e%s&r", mgr.Engine().GetPrimaryGroupCalculation()),
		fmt.Sprintf("&bPrefix/Suffix Stacking:&r &7prefix=%v, suffix=%v&r", stackCfg.PrefixEnabled, stackCfg.SuffixEnabled),
		fmt.Sprintf("&bAudit Logging:&r %s&r", FormatBool(mgr.IsAuditLogEnabled())),
		fmt.Sprintf("&bRevision:&r &e#%d&r", mgr.Revision()),
		fmt.Sprintf("&bActive Users (Cached):&r &e%d&r", uCount),
		fmt.Sprintf("&bLoaded Groups:&r &e%d&r", gCount),
		fmt.Sprintf("&bLoaded Tracks:&r &e%d&r", tCount),
		fmt.Sprintf("&bAudit Log Entries:&r &e%d&r", lCount),
		fmt.Sprintf("&bVerbose Logging:&r %s&r", FormatBool(mgr.Engine().IsVerboseActive())),
		Separator(),
	}

	for _, line := range lines {
		_ = src.SendMessage(MsgPlain(line))
	}
	return nil
}

// HandleNetworkSync reloads storage and broadcasts a live SSE update with actor audit metadata.
func HandleNetworkSync(mgr *manager.Manager, src command.Source) error {
	_ = src.SendMessage(Msg(Prefix + "&7Synchronizing network permissions state...&r"))
	if err := mgr.ReloadWithActor(getActorName(src)); err != nil {
		return src.SendMessage(Msg(Prefix+"&cNetwork sync failed: %v&r", err))
	}
	uCount, gCount, tCount, _ := mgr.Stats()
	return src.SendMessage(Msg(Prefix+"&aNetwork sync complete! &7(&e%d&7 users, &e%d&7 groups, &e%d&7 tracks, rev &b%d&7)&r", uCount, gCount, tCount, mgr.Revision()))
}

// HandleSync reloads data from disk.
func HandleSync(mgr *manager.Manager, src command.Source) error {
	_ = src.SendMessage(Msg(Prefix + "&7Reloading permissions from storage...&r"))
	if err := mgr.Reload(); err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to reload data: %v&r", err))
	}
	uCount, gCount, tCount, _ := mgr.Stats()
	mgr.LogAction(getActorName(src), "general", "system", "Reloaded storage data")
	return src.SendMessage(Msg(Prefix+"&aSuccessfully reloaded! &7(&e%d&7 users, &e%d&7 groups, &e%d&7 tracks)&r", uCount, gCount, tCount))
}

var (
	configReloadHookMu sync.RWMutex
	configReloadHook   func() (string, error)
)

// SetConfigReloadHook registers the runtime callback used by /spg reloadconfig
// to re-read config/stonyperms.toml and apply it to the live manager.
func SetConfigReloadHook(fn func() error) {
	if fn == nil {
		SetConfigReloadHookWithSummary(nil)
		return
	}
	SetConfigReloadHookWithSummary(func() (string, error) {
		return "", fn()
	})
}

// SetConfigReloadHookWithSummary registers a config reload callback that also
// returns a human-readable summary of applied changes and restart notes.
func SetConfigReloadHookWithSummary(fn func() (string, error)) {
	configReloadHookMu.Lock()
	configReloadHook = fn
	configReloadHookMu.Unlock()
}

func currentConfigReloadHook() func() (string, error) {
	configReloadHookMu.RLock()
	defer configReloadHookMu.RUnlock()
	return configReloadHook
}

// HandleReloadConfig reloads config/stonyperms.toml through the registered
// runtime hook and then refreshes storage data.
func HandleReloadConfig(mgr *manager.Manager, src command.Source) error {
	hook := currentConfigReloadHook()
	if hook == nil {
		if err := mgr.Reload(); err != nil {
			return src.SendMessage(Msg(Prefix+"&cFailed to reload data: %v&r", err))
		}
		return src.SendMessage(Msg(Prefix + "&7Reloaded storage data (no config reload hook is registered).&r"))
	}
	summary, err := hook()
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to reload configuration: %v&r", err))
	}
	if err := mgr.Reload(); err != nil {
		return src.SendMessage(Msg(Prefix+"&cConfiguration reloaded, but failed to reload storage data: %v&r", err))
	}
	mgr.LogAction(getActorName(src), "general", "system", "Reloaded configuration from config/stonyperms.toml")
	if strings.TrimSpace(summary) != "" {
		return src.SendMessage(Msg(Prefix+"&aReloaded configuration and permissions data!&r &7%s&r", summary))
	}
	return src.SendMessage(Msg(Prefix + "&aReloaded configuration and permissions data!&r"))
}

// HandleCheck evaluates a permission for a user and displays the decision trace.
func HandleCheck(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 2 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg check <user> <permission> [context...]&r"))
	}

	userName := args[0]
	perm := args[1]
	contexts, err := ParseContexts(args[2:])
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&c%v&r", err))
	}

	user := mgr.GetUserByName(userName)
	if user == nil {
		return src.SendMessage(Msg(Prefix+"&cUser '&e%s&c' not found in cache or storage.&r", userName))
	}

	groups := make(map[string]*model.Group)
	for _, g := range mgr.GetGroups() {
		groups[g.Name] = g
	}

	res := mgr.Engine().Evaluate(user, groups, perm, contexts)

	var valStr string
	switch res.Result {
	case model.True:
		valStr = "&a&lTRUE&r"
	case model.False:
		valStr = "&c&lFALSE&r"
	default:
		valStr = "&7&lUNDEFINED (false)&r"
	}

	lines := []string{
		Header("Permission Check"),
		fmt.Sprintf("&bTarget User:&r &e%s&r &8(%s)&r", user.Username, user.UUID),
		fmt.Sprintf("&bPermission:&r &f%s&r", perm),
		fmt.Sprintf("&bContexts:&r %s", FormatContexts(contexts)),
		fmt.Sprintf("&bResult:&r %s", valStr),
		fmt.Sprintf("&bDecision Source:&r &d%s&r", res.Source),
		Separator(),
	}

	for _, line := range lines {
		_ = src.SendMessage(MsgPlain(line))
	}
	return nil
}

const verboseChatMaxPerSec = 20

type verboseChatLimiter struct {
	mu           sync.Mutex
	maxPerSec    int
	windowStart  time.Time
	sentInWindow int
	suppressed   int64
}

func newVerboseChatLimiter(maxPerSec int) *verboseChatLimiter {
	if maxPerSec <= 0 {
		maxPerSec = verboseChatMaxPerSec
	}
	return &verboseChatLimiter{maxPerSec: maxPerSec}
}

func (l *verboseChatLimiter) allow(now time.Time) (emit bool, suppressedBefore int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.windowStart.IsZero() || now.Sub(l.windowStart) >= time.Second {
		suppressedBefore = l.suppressed
		l.windowStart = now
		l.sentInWindow = 1
		l.suppressed = 0
		return true, suppressedBefore
	}
	if l.sentInWindow < l.maxPerSec {
		l.sentInWindow++
		return true, 0
	}
	l.suppressed++
	return false, 0
}

// HandleVerbose toggles or filters real-time permission check logging.
func HandleVerbose(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) == 0 {
		status := "&cOFF&r"
		if mgr.Engine().IsVerboseActive() {
			status = "&aON&r"
		} else if mgr.Engine().IsVerboseRecording() {
			status = "&aRECORDING&r"
		}
		return src.SendMessage(Msg(Prefix+"&bVerbose mode is currently %s&b. Use &e/spg verbose <on|off|record|paste> [filter]&b.&r", status))
	}

	parseVerboseFilter := func(rest []string) engine.VerboseFilter {
		var filter engine.VerboseFilter
		if len(rest) == 1 {
			filter.Query = rest[0]
		} else if len(rest) > 1 {
			filter.Target = rest[0]
			filter.Query = rest[1]
		}
		return filter
	}

	action := strings.ToLower(args[0])
	switch action {
	case "on", "enable":
		limiter := newVerboseChatLimiter(verboseChatMaxPerSec)
		mgr.Engine().SetVerbose(true, parseVerboseFilter(args[1:]), func(subject string, permission string, result model.Tristate, source string) {
			emit, suppressed := limiter.allow(time.Now())
			if !emit {
				return
			}
			if suppressed > 0 {
				_ = src.SendMessage(MsgPlain(fmt.Sprintf("&7[SP:V] &8(suppressed %d checks to prevent chat flood)&r", suppressed)))
			}
			resColor := "&cFAIL"
			if result == model.True {
				resColor = "&aPASS"
			}
			msg := fmt.Sprintf("&7[SP:V] &e%s &7checked &b%s &7-> %s &8(%s)&r", subject, permission, resColor, source)
			_ = src.SendMessage(MsgPlain(msg))
		})

		return src.SendMessage(Msg(Prefix + "&aVerbose logging enabled! Permission checks will now stream to your chat.&r"))

	case "record":
		mgr.Engine().StartVerboseRecording(getActorName(src), parseVerboseFilter(args[1:]))
		return src.SendMessage(Msg(Prefix + "&aVerbose recording started! Run &e/spg verbose paste&a to upload to the web viewer.&r"))

	case "paste", "upload":
		rec := mgr.Engine().StopVerboseRecording()
		created, err := mgr.CreateVerboseSession(rec, getActorName(src), "spg")
		if err != nil {
			return src.SendMessage(Msg(Prefix+"&cFailed to upload verbose log: %v&r", err))
		}
		if err := src.SendMessage(MsgPlain(Prefix + fmt.Sprintf("&aUploaded &e%d&a recorded permission checks:&r", created.Count))); err != nil {
			return err
		}
		return src.SendMessage(ClickableURLForAudience(isPlayerSource(src), "Open Verbose Viewer", created.URL, "Open the recorded checks in Verbose Viewer"))

	case "off", "disable", "stop":
		mgr.Engine().SetVerbose(false, engine.VerboseFilter{}, nil)
		mgr.Engine().StopVerboseRecording()
		return src.SendMessage(Msg(Prefix + "&cVerbose logging and recording disabled.&r"))

	default:
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg verbose <on|off|record|paste> [filter]&r"))
	}
}

// HandleCreateGroup creates a new group.
func HandleCreateGroup(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg creategroup <name> [weight] [displayName]&r"))
	}

	name := strings.ToLower(strings.TrimSpace(args[0]))
	if !entityNamePattern.MatchString(name) {
		return src.SendMessage(Msg(Prefix + "&cGroup name must match ^[a-z0-9_+-]{1,64}$.&r"))
	}
	weight := 0
	displayName := ""

	if len(args) > 1 {
		if w, err := strconv.Atoi(args[1]); err == nil {
			weight = w
		} else {
			displayName = args[1]
		}
	}
	if len(args) > 2 {
		displayName = strings.Join(args[2:], " ")
	}

	g, err := mgr.CreateGroup(name, weight, displayName)
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to create group: %v&r", err))
	}

	mgr.LogAction(getActorName(src), "group", name, fmt.Sprintf("Created group '%s' (weight: %d)", name, weight))
	return src.SendMessage(Msg(Prefix+"&aSuccessfully created group &e%s&a (weight: &e%d&a)!&r", g.Name, g.Weight))
}

// HandleDeleteGroup deletes an existing group.
func HandleDeleteGroup(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg deletegroup <name>&r"))
	}

	name := strings.ToLower(args[0])
	if err := mgr.DeleteGroup(name); err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to delete group: %v&r", err))
	}

	mgr.LogAction(getActorName(src), "group", name, fmt.Sprintf("Deleted group '%s'", name))
	return src.SendMessage(Msg(Prefix+"&aSuccessfully deleted group &e%s&a!&r", name))
}

// HandleListGroups lists all groups sorted by weight.
func HandleListGroups(mgr *manager.Manager, src command.Source) error {
	groups := mgr.GetGroups()
	if len(groups) == 0 {
		return src.SendMessage(Msg(Prefix + "&7No groups configured.&r"))
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Weight > groups[j].Weight
	})

	lines := []string{
		Header(fmt.Sprintf("Groups (%d)", len(groups))),
	}

	for _, g := range groups {
		parents := make([]string, 0, len(g.Parents))
		for _, p := range g.Parents {
			parents = append(parents, p.Group)
		}
		parentStr := ""
		if len(parents) > 0 {
			parentStr = fmt.Sprintf(" &8[inherits: %s]&r", strings.Join(parents, ", "))
		}

		lines = append(lines, fmt.Sprintf("  &6• &e%s &7(weight: &b%d&7, nodes: &a%d&7)%s&r", g.Name, g.Weight, len(g.Nodes), parentStr))
	}

	lines = append(lines, Separator())
	for _, line := range lines {
		_ = src.SendMessage(MsgPlain(line))
	}
	return nil
}

// HandleCreateTrack creates a new promotion track.
func HandleCreateTrack(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg createtrack <name>&r"))
	}

	name := strings.ToLower(strings.TrimSpace(args[0]))
	if !entityNamePattern.MatchString(name) {
		return src.SendMessage(Msg(Prefix + "&cTrack name must match ^[a-z0-9_+-]{1,64}$.&r"))
	}
	t, err := mgr.CreateTrack(name)
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to create track: %v&r", err))
	}

	mgr.LogAction(getActorName(src), "track", name, fmt.Sprintf("Created track '%s'", name))
	return src.SendMessage(Msg(Prefix+"&aSuccessfully created track &e%s&a!&r", t.Name))
}

// HandleDeleteTrack deletes a promotion track.
func HandleDeleteTrack(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg deletetrack <name>&r"))
	}

	name := strings.ToLower(args[0])
	if err := mgr.DeleteTrack(name); err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to delete track: %v&r", err))
	}

	mgr.LogAction(getActorName(src), "track", name, fmt.Sprintf("Deleted track '%s'", name))
	return src.SendMessage(Msg(Prefix+"&aSuccessfully deleted track &e%s&a!&r", name))
}

// HandleListTracks lists all configured promotion tracks.
func HandleListTracks(mgr *manager.Manager, src command.Source) error {
	tracks := mgr.GetTracks()
	if len(tracks) == 0 {
		return src.SendMessage(Msg(Prefix + "&7No tracks configured.&r"))
	}

	lines := []string{
		Header(fmt.Sprintf("Tracks (%d)", len(tracks))),
	}

	for _, t := range tracks {
		chain := "&7empty&r"
		if len(t.Groups) > 0 {
			chain = "&e" + strings.Join(t.Groups, " &7-> &e") + "&r"
		}
		lines = append(lines, fmt.Sprintf("  &6• &b%s&7: %s", t.Name, chain))
	}

	lines = append(lines, Separator())
	for _, line := range lines {
		_ = src.SendMessage(MsgPlain(line))
	}
	return nil
}

func isPlayerSource(src command.Source) bool {
	if src == nil {
		return false
	}
	_, ok := src.(interface{ Username() string })
	return ok
}

func getActorName(src command.Source) string {
	if src == nil {
		return "Console"
	}
	if p, ok := src.(interface{ Username() string }); ok {
		return p.Username()
	}
	return "Console"
}
