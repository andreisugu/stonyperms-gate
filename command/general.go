package command

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.minekube.com/common/minecraft/color"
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

// helpTopicOrder lists the 9 canonical help topics in display order.
var helpTopicOrder = []string{"general", "user", "group", "track", "meta", "bulkupdate", "editor", "log", "contexts"}

// helpTopicAliases maps every accepted numeric page and named topic alias
// (case-insensitive) to its canonical topic.
var helpTopicAliases = map[string]string{
	// Page 1 - general
	"general": "general", "gen": "general", "overview": "general", "1": "general",
	// Page 2 - user
	"user": "user", "users": "user", "u": "user", "2": "user",
	// Page 3 - group
	"group": "group", "groups": "group", "g": "group", "3": "group",
	// Page 4 - track
	"track": "track", "tracks": "track", "t": "track", "4": "track",
	// Topic: meta & affixes
	"meta": "meta", "affix": "meta", "affixes": "meta", "prefix": "meta", "suffix": "meta", "m": "meta",
	// Topic: bulkupdate
	"bulkupdate": "bulkupdate", "bulk": "bulkupdate", "bu": "bulkupdate",
	// Topic: web editor & tree
	"editor": "editor", "ed": "editor", "web": "editor", "applyedits": "editor", "tree": "editor",
	// Topic: audit log
	"log": "log", "logs": "log", "history": "log", "audit": "log",
	// Topic: contexts & durations
	"contexts": "contexts", "context": "contexts", "ctx": "contexts", "duration": "contexts", "temp": "contexts",
}

// helpTopicPage returns the numeric page (1..4) for a canonical topic, or 0
// for topic-only pages that have no numeric page.
func helpTopicPage(topic string) int {
	switch topic {
	case "general":
		return 1
	case "user":
		return 2
	case "group":
		return 3
	case "track":
		return 4
	}
	return 0
}

// helpTopicChipLabel returns the compact chip label for the topic strip.
func helpTopicChipLabel(topic string) string {
	switch topic {
	case "bulkupdate":
		return "bulk"
	case "contexts":
		return "ctx"
	}
	return topic
}

// HandleHelp displays the unified 4-page / 9-topic command documentation.
// Numeric pages (1..4) and named topics (general, user, group, track, meta,
// bulkupdate, editor, log, contexts + aliases) both resolve; in-game players
// receive clickable chips and examples while console senders receive clean
// plain text with zero bracketed buttons.
func HandleHelp(mgr *manager.Manager, src command.Source, args []string) error {
	isPlayer := isPlayerSource(src)

	topic := "general"
	if len(args) > 0 {
		raw := strings.ToLower(strings.TrimSpace(args[0]))
		if raw != "" {
			resolved, ok := helpTopicAliases[raw]
			if !ok {
				return sendHelpUnknownTopic(src, raw, isPlayer)
			}
			topic = resolved
		}
	}

	_ = mgr
	var components []c.Component

	switch topic {
	case "general":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: General (Page 1/4)")),
			ClickableRunCmdForAudience(isPlayer, "&b/spg info&r", "/spg info", "Display system diagnostic statistics & storage health"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg health&r", "/spg health", "Check hub health, schema version, and revision"),
			ClickableCmdForAudience(isPlayer, "&b/spg refresh [user]&r", "/spg refresh ", "Reload permissions storage and report the refreshed state"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg reload&r", "/spg reload", "Reload permissions data from storage without reloading config"),
			ClickableCmdForAudience(isPlayer, "&b/spg reloadconfig&r", "/spg reloadconfig", "Reload config/stonyperms.toml, then permissions data"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg sync&r", "/spg sync", "Reload authoritative permissions data from storage"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg networksync&r", "/spg networksync", "Reload storage and broadcast a live refresh across connected backends"),
			ClickableCmdForAudience(isPlayer, "&b/spg search <query> [page]&r", "/spg search ", "Search users and groups by permission or parent"),
			ClickableCmdForAudience(isPlayer, "&b/spg bulkupdate <scope> <update|delete> ...&r", "/spg bulkupdate ", "Mass update or delete matching nodes"),
			ClickableCmdForAudience(isPlayer, "&b/spg export <file>&r", "/spg export ", "Export full permissions snapshot to JSON/.json.gz"),
			ClickableCmdForAudience(isPlayer, "&b/spg import [luckperms] <file> [--replace]&r", "/spg import ", "Import permissions snapshot from file"),
			ClickableCmdForAudience(isPlayer, "&b/spg check <user> <perm> [context...]&r", "/spg check ", "Evaluate permission with trace"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg editor [filter]&r", "/spg editor", "Open the interactive StonyPermsWeb editor"),
			ClickableCmdForAudience(isPlayer, "&b/spg applyedits <code|file <name>>&r", "/spg applyedits ", "Apply saved edits from the web editor or a .spedit file"),
			ClickableCmdForAudience(isPlayer, "&b/spg log notify <on|off>&r", "/spg log notify ", "Toggle LuckPerms-style editor diff broadcasts"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg tree [root] [player]&r", "/spg tree", "Open the interactive Permission Tree viewer"),
			ClickableCmdForAudience(isPlayer, "&b/spg verbose <on|off|record|paste> [filter]&r", "/spg verbose ", "Stream or record permission checks for web viewer"),
			ClickableCmdForAudience(isPlayer, "&b/spg creategroup <group> [weight] [displayName]&r", "/spg creategroup ", "Create a new permission group"),
			ClickableCmdForAudience(isPlayer, "&b/spg deletegroup <group>&r", "/spg deletegroup ", "Delete an existing group"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg listgroups&r", "/spg listgroups", "List all configured groups ordered by weight"),
			ClickableCmdForAudience(isPlayer, "&b/spg createtrack <track>&r", "/spg createtrack ", "Create a new promotion track"),
			ClickableCmdForAudience(isPlayer, "&b/spg deletetrack <track>&r", "/spg deletetrack ", "Delete a promotion track"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg listtracks&r", "/spg listtracks", "List all configured promotion tracks"),
			MsgPlain(Separator()),
		)

	case "user":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Users (Page 2/4)")),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> info&r", "/spg user ", "Display user UUID, primary group, parents, and nodes"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> permission set <node> [true/false] [context...]&r", "/spg user ", "Set permission node (aliases: perm, permissions, perms, p)"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> permission unset <node> [context...]&r", "/spg user ", "Remove direct node"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> permission info [page]&r", "/spg user ", "List direct permission nodes"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> permission settemp <node> [val] <dur> [accumulate|replace|deny] [ctx]&r", "/spg user ", "Set temporary permission"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> permission unsettemp <node> [context...]&r", "/spg user ", "Remove temporary permission"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent add <group> [context...]&r", "/spg user ", "Add inherited parent group"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent set <group> [context...]&r", "/spg user ", "Set sole parent & primary group"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent remove <group> [context...]&r", "/spg user ", "Remove inherited parent group"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent switchprimarygroup <group>&r", "/spg user ", "Switch primary group (shortcut: primarygroup, setprimarygroup)"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent addtemp <group> <dur> [mod] [ctx]&r", "/spg user ", "Add temporary parent"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent removetemp <group> [ctx]&r", "/spg user ", "Remove temporary parent"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> parent settrack <track> <group> [ctx]&r", "/spg user ", "Set sole parent on track"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> meta <set|settemp|addprefix|setprefix> ...&r", "/spg user ", "Manage meta keys & stacked affixes"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> promote <track>&r", "/spg user ", "Progress player up a track"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> demote <track>&r", "/spg user ", "Demote player down a track"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> showtracks&r", "/spg user ", "Show tracks this user belongs to (primary group or active parents)"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> editor&r", "/spg user ", "Open this user in the web editor"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> clone <target>&r", "/spg user ", "Clone user data to another user"),
			ClickableCmdForAudience(isPlayer, "&b/spg user <user> clear&r", "/spg user ", "Clear all permissions, parents, and metadata"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg user Steve permission set fly.use true", Description: "Grant a permission to a player"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg user Steve parent addtemp vip 7d", Description: "Give a temporary VIP parent for 7 days"}),
			MsgPlain(Separator()),
		)

	case "group":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Groups (Page 3/4)")),
			ClickableRunCmdForAudience(isPlayer, "&b/spg group list&r", "/spg group list", "List all groups (same as /spg listgroups)"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> info&r", "/spg group ", "Display group details, display name, weight, and nodes"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> setweight <weight>&r", "/spg group ", "Set group weight priority"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> setdisplayname <name>&r", "/spg group ", "Set colored display name"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> permission set <node> [true/false] [context...]&r", "/spg group ", "Set group permission (aliases: perm, permissions, perms, p)"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> permission unset <node> [context...]&r", "/spg group ", "Remove group permission"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> permission settemp <node> <val> <duration> [context...]&r", "/spg group ", "Set temporary group permission"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> parent add <parentGroup> [context...]&r", "/spg group ", "Inherit from parent group"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> parent remove <parentGroup> [context...]&r", "/spg group ", "Remove parent group"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> meta setprefix [priority] <prefix>&r", "/spg group ", "Set group prefix"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> meta setsuffix [priority] <suffix>&r", "/spg group ", "Set group suffix"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> rename <newName>&r", "/spg group ", "Rename group"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> clone <newName>&r", "/spg group ", "Clone group to a new group"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> listmembers&r", "/spg group ", "List all users in this group"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> showtracks&r", "/spg group ", "Show tracks containing this group"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> editor&r", "/spg group ", "Open this group in the web editor"),
			ClickableCmdForAudience(isPlayer, "&b/spg group <group> clear&r", "/spg group ", "Clear all nodes and parents on this group"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg creategroup vip 50", Description: "Create a VIP group with weight 50"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg group vip permission set essentials.fly true", Description: "Grant a group permission"}),
			MsgPlain(Separator()),
		)

	case "track":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Tracks (Page 4/4)")),
			ClickableRunCmdForAudience(isPlayer, "&b/spg track list&r", "/spg track list", "List all tracks (same as /spg listtracks)"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> info&r", "/spg track ", "View progression sequence of groups in track"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> append <group>&r", "/spg track ", "Append a group to end of track"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> insert <group> <pos>&r", "/spg track ", "Insert a group at position (1-based)"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> remove <group>&r", "/spg track ", "Remove a group from track"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> rename <newName>&r", "/spg track ", "Rename the track"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> clone <newName>&r", "/spg track ", "Clone track to a new track"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> editor&r", "/spg track ", "Open track in the web editor"),
			ClickableCmdForAudience(isPlayer, "&b/spg track <track> clear&r", "/spg track ", "Clear all groups from track"),
			MsgPlain(Separator()),
			ClickableRunCmdForAudience(isPlayer, "&b/spg log recent&r", "/spg log recent", "Jump to the recent audit log (see /spg help log)"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg createtrack staff", Description: "Create a staff promotion track"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg track staff append vip", Description: "Append the vip group to the staff track"}),
			MsgPlain(Separator()),
		)

	case "meta":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Meta & Affixes")),
			ClickableCmdForAudience(isPlayer, "&b/spg <user|group> <name> meta info&r", "/spg user ", "List meta keys and stacked affixes"),
			ClickableCmdForAudience(isPlayer, "&b/spg <user|group> <name> meta set <key> <value> [ctx]&r", "/spg user ", "Set a meta value"),
			ClickableCmdForAudience(isPlayer, "&b/spg <user|group> <name> meta settemp <key> <value> <dur> [mod] [ctx]&r", "/spg user ", "Set temporary meta"),
			ClickableCmdForAudience(isPlayer, "&b/spg <user|group> <name> meta unset|unsettemp <key> [ctx]&r", "/spg user ", "Remove meta values"),
			ClickableCmdForAudience(isPlayer, "&b/spg <user|group> <name> meta clear [prefix|suffix|meta]&r", "/spg user ", "Clear meta scopes"),
			MsgPlain("&7Stacking rules: &fsetprefix&7 replaces same-context entries; &faddprefix&7 stacks a new priority; &fremoveprefix&7 removes by priority. Temp variants: &faddtempprefix&7/&fsettempprefix&7/&fremovetempprefix&7 (and suffix equivalents).&r"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg group vip meta setprefix 100 \"&a[VIP] \"", Description: "Set a group prefix at priority 100"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg user Steve meta addtempprefix 200 \"&e[EVENT] \" 2h replace", Description: "Stack a temporary event prefix"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg group vip meta addprefix 50 \"&b[Builder] \"", Description: "Stack an additional group prefix"}),
			MsgPlain(Separator()),
		)

	case "bulkupdate":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Bulk Update")),
			MsgPlain("&7Two-step flow: preview stores a code; &fconfirm <code>&7 is valid for 60s; &f--confirm&7 applies immediately.&r"),
			MsgPlain("&7Scopes:&f all|users|groups&r  &7Actions:&f update <permission|server|world> <val> | delete&r"),
			MsgPlain("&7Operators:&f ==&7 exact, &f!=&7 not-equal, &f~~&7 contains/wildcard, &f!~&7 not-contains&r"),
			MsgPlain("&7Constraints:&f where <field> <op> <pattern> [and <field> <op> <pattern>...]&r"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg bulkupdate groups update server survival where server == lobby", Description: "Mass-update a field with a where constraint"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg bulkupdate all delete where permission ~~ oldplugin.*", Description: "Delete nodes matching a contains constraint"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg bulkupdate users update world creative --confirm", Description: "Apply immediately without a confirmation code"}),
			MsgPlain(Separator()),
		)

	case "editor":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Web Editor & Tree")),
			ClickableCmdForAudience(isPlayer, "&b/spg editor [filter]&r", "/spg editor ", "Open the interactive StonyPermsWeb editor"),
			ClickableCmdForAudience(isPlayer, "&b/spg <user|group|track> <name> editor&r", "/spg user ", "Open an entity-scoped editor session"),
			ClickableCmdForAudience(isPlayer, "&b/spg applyedits <code|file <name>>&r", "/spg applyedits ", "Apply saved edits from the web editor or a .spedit file"),
			ClickableRunCmdForAudience(isPlayer, "&b/spg tree [root] [player]&r", "/spg tree", "Open the interactive Permission Tree viewer"),
			MsgPlain("&7Live-save mode applies edits immediately; portable &f#data=&r links embed a full snapshot in the URL.&r"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg editor gate.command", Description: "Open the editor filtered to gate.command nodes"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg tree stonyperms Steve", Description: "View Steve's permission tree under stonyperms"}),
			MsgPlain(Separator()),
		)

	case "log":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Audit Log")),
			ClickableRunCmdForAudience(isPlayer, "&b/spg log recent [page]&r", "/spg log recent", "View recent administrative actions"),
			ClickableCmdForAudience(isPlayer, "&b/spg log search <query> [page]&r", "/spg log search ", "Search audit logs by action, actor, or target (multi-word queries supported)"),
			ClickableCmdForAudience(isPlayer, "&b/spg log userhistory <user> [page]&r", "/spg log userhistory ", "View changes for a specific user"),
			ClickableCmdForAudience(isPlayer, "&b/spg log grouphistory <group> [page]&r", "/spg log grouphistory ", "View changes for a specific group"),
			ClickableCmdForAudience(isPlayer, "&b/spg log trackhistory <track> [page]&r", "/spg log trackhistory ", "View changes for a specific track"),
			ClickableCmdForAudience(isPlayer, "&b/spg log notify <on|off>&r", "/spg log notify ", "Toggle LuckPerms-style editor diff broadcasts"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg log search permission set", Description: "Search logs for multi-word queries"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg log userhistory Steve", Description: "View everything done to Steve"}),
			MsgPlain(Separator()),
		)

	case "contexts":
		components = append(components,
			MsgPlain(Header("StonyPerms Help: Contexts & Durations")),
			MsgPlain("&7Duration tokens:&f 10m, 1h, 7d, 30d12h, 1y&r &7and &fpermanent&7/&fperm&7 (10y cap)&r"),
			MsgPlain("&7Temp modifiers:&f accumulate&7 (add), &freplace&7 (default), &fdeny&7 (reject shorter overlap)&r"),
			MsgPlain("&7Context rules: key=value pairs (up to 16, values up to 128 bytes), e.g. &fserver=lobby world=hub gamemode=survival&r"),
			MsgPlain(Separator()),
			MsgPlain(SubHeader("Examples")),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg user Steve permission settemp fly.use true 1h", Description: "Temporary permission for 1 hour"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg user Steve parent addtemp vip 30d accumulate server=lobby", Description: "Accumulating contextual temporary parent"}),
			helpExampleLine(isPlayer, CommandExample{Command: "/spg group vip permission settemp kit.vip true 7d replace world=survival", Description: "Contextual temporary group permission"}),
			MsgPlain(Separator()),
		)
	}

	components = append(components, makeHelpTopicStrip(isPlayer, topic))
	if page := helpTopicPage(topic); page > 0 {
		components = append(components, makeHelpNavFooter(isPlayer, page, 4))
	}

	for _, comp := range components {
		_ = src.SendMessage(comp)
	}
	return nil
}

// helpExampleLine renders one runnable example for the given audience. The
// command text is built as a literal component in both branches so typed
// color codes inside examples (like "&a[VIP] ") are never decoded by the
// legacy codec and keep showing as literal characters.
func helpExampleLine(isPlayer bool, example CommandExample) c.Component {
	if isPlayer {
		return ClickableCmdComponent(LiteralCmd(example.Command, color.Aqua), example.Command, example.Description)
	}
	return &c.Text{Extra: []c.Component{
		MsgPlain("&7  Example: "),
		LiteralCmd(example.Command, color.Aqua),
	}}
}

// makeHelpTopicStrip renders the compact clickable topic chip row for players
// and a plain comma-separated topic list for console senders.
func makeHelpTopicStrip(isPlayer bool, current string) c.Component {
	if !isPlayer {
		return MsgPlain("&7Topics: &f" + strings.Join(helpTopicOrder, ", ") + "&r")
	}
	chips := make([]ChatButton, 0, len(helpTopicOrder))
	for _, t := range helpTopicOrder {
		chips = append(chips, ChatButton{
			Label:      helpTopicChipLabel(t),
			Command:    "/spg help " + t,
			Hover:      "&eClick to open the &b" + t + "&e help topic",
			RunOnClick: true,
			Active:     t == current,
		})
	}
	return ButtonRowForAudience(true, "&7Topics: ", chips, "")
}

// sendHelpUnknownTopic reports an unrecognized help topic with a clickable
// [Help Index] chip for players and a plain valid-topic list for console.
func sendHelpUnknownTopic(src command.Source, raw string, isPlayer bool) error {
	errMsg := fmt.Sprintf("Unknown help topic '%s'.", raw)
	if err := src.SendMessage(Msg(Prefix + "&c" + errMsg + "&r")); err != nil {
		return err
	}
	if isPlayer {
		if err := src.SendMessage(ButtonRowForAudience(true, "", []ChatButton{{
			Label:      "Help Index",
			Command:    "/spg help",
			Hover:      "&eClick to open the help index",
			RunOnClick: true,
		}}, "")); err != nil {
			return err
		}
		return src.SendMessage(MsgPlain("&7Valid topics: &f" + strings.Join(helpTopicOrder, ", ") + "&r"))
	}
	return src.SendMessage(MsgPlain("&7  Valid topics: &f" + strings.Join(helpTopicOrder, ", ") + "&r"))
}

func makeHelpNavFooter(isPlayer bool, currentPage, totalPages int) c.Component {
	return PaginationForAudience(isPlayer, "/spg help", currentPage, totalPages)
}

// HandleInfo displays detailed system diagnostic information.
func HandleInfo(mgr *manager.Manager, src command.Source) error {
	uCount, gCount, tCount, lCount := mgr.Stats()
	stackCfg := mgr.Engine().GetStackConfig()
	catServers, catPerms := mgr.BackendCatalogStats()
	observedCount := len(mgr.ObservedPermissions())

	lines := []string{
		Header("StonyPerms System Info"),
		fmt.Sprintf("&bVersion:&r &ev%s&r &8| &bPlatform:&r &fGate&r", strings.TrimPrefix(mgr.PluginVersion(), "v")),
		fmt.Sprintf("&bStorage:&r &f%s&r &8(&aConnected & Healthy&8)&r", mgr.StorageTarget()),
		fmt.Sprintf("&bDefault Group:&r &e%s&r", mgr.DefaultGroup()),
		fmt.Sprintf("&bPrimary Group Calc:&r &e%s&r", mgr.Engine().GetPrimaryGroupCalculation()),
		fmt.Sprintf("&bPrefix/Suffix Stacking:&r &7prefix=%v, suffix=%v&r", stackCfg.PrefixEnabled, stackCfg.SuffixEnabled),
		fmt.Sprintf("&bAudit Logging:&r %s&r", FormatBool(mgr.IsAuditLogEnabled())),
		fmt.Sprintf("&bRevision:&r &e#%d&r", mgr.Revision()),
		fmt.Sprintf("&bActive Users (Cached):&r &e%d&r", uCount),
		fmt.Sprintf("&bLoaded Groups:&r &e%d&r", gCount),
		fmt.Sprintf("&bLoaded Tracks:&r &e%d&r", tCount),
		fmt.Sprintf("&bAudit Log Entries:&r &e%d&r", lCount),
		fmt.Sprintf("&bObserved Perms:&r &e%d&r &8| &bBackend Catalogs:&r &e%d&7 server(s), &e%d&7 node(s)&r", observedCount, catServers, catPerms),
		fmt.Sprintf("&bVerbose Logging:&r %s&r", FormatBool(mgr.Engine().IsVerboseActive())),
		Separator(),
	}

	for _, line := range lines {
		_ = src.SendMessage(MsgPlain(line))
	}
	return nil
}

// HandleHealth prints a concise one-line hub health summary matching Java & Pumpkin.
func HandleHealth(mgr *manager.Manager, src command.Source) error {
	return src.SendMessage(Msg(
		Prefix+"&aHub health: &fok &7| schema &f1 &7| revision &f%d &7| storage &f%s&r",
		mgr.Revision(),
		mgr.StorageTarget(),
	))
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

// HandleRefresh reloads permissions from storage and reports the refreshed
// state, optionally for one user. This is the hub-side counterpart of the
// backends' /sp refresh [player] snapshot pull: the hub is the source of
// truth, so refreshing means re-reading storage and reporting fresh counts.
func HandleRefresh(mgr *manager.Manager, src command.Source, args []string) error {
	if err := mgr.Reload(); err != nil {
		return src.SendMessage(Msg(Prefix+"&cRefresh failed: %v&r", err))
	}
	if len(args) > 0 {
		userName := args[0]
		user := mgr.GetUserByName(userName)
		if user == nil {
			return src.SendMessage(Msg(Prefix+"&cUser '&e%s&c' not found in cache or storage.&r", userName))
		}
		return src.SendMessage(Msg(Prefix+"&aRefreshed &e%s&a (primary group &f%s&a, revision &b%d&7)&r", user.Username, user.PrimaryGroup, mgr.Revision()))
	}
	uCount, gCount, tCount, _ := mgr.Stats()
	return src.SendMessage(Msg(Prefix+"&aRefreshed permissions storage &7(&e%d&7 users, &e%d&7 groups, &e%d&7 tracks, rev &b%d&7)&r", uCount, gCount, tCount, mgr.Revision()))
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
		return src.SendMessage(ClickableURLWithPrefixForAudience(
			isPlayerSource(src),
			Prefix+fmt.Sprintf("&aVerbose log (&e%d&a checks):&r", created.Count),
			"Open Verbose Viewer",
			created.URL,
			"Click to open recorded checks in StonyPermsWeb",
		))

	case "off", "disable", "stop":
		mgr.Engine().SetVerbose(false, engine.VerboseFilter{}, nil)
		mgr.Engine().StopVerboseRecording()
		return src.SendMessage(Msg(Prefix + "&cVerbose logging and recording disabled.&r"))

	default:
		return SendErrorWithHint(src,
			"Usage: /spg verbose <on|off|record|paste> [filter]",
			"general",
			[]CommandExample{
				{Command: "/spg verbose record Steve fly.*", Description: "Record permission checks for a target"},
				{Command: "/spg verbose paste", Description: "Upload recorded checks to the web viewer"},
			})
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
	return src.SendMessage(Msg(Prefix+"&aCreated group &e%s&a (weight: &e%d&a) &7(rev %d)&r", g.Name, g.Weight, mgr.Revision()))
}

// HandleDeleteGroup deletes an existing group.
func HandleDeleteGroup(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg deletegroup <name>&r"))
	}

	name := strings.ToLower(strings.TrimSpace(args[0]))
	rev, err := mgr.DeleteGroupWithActor(name, getActorName(src))
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to delete group: %v&r", err))
	}

	return src.SendMessage(Msg(Prefix+"&aDeleted group &e%s&a &7(rev %d)&r", name, rev))
}

// HandleListGroups lists all groups sorted by weight. In-game players receive
// clickable [Info] / [Members] chips next to each group; console senders keep
// the clean plain line.
func HandleListGroups(mgr *manager.Manager, src command.Source) error {
	groups := mgr.GetGroups()
	if len(groups) == 0 {
		return src.SendMessage(Msg(Prefix + "&7No groups configured.&r"))
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Weight > groups[j].Weight
	})

	isPlayer := isPlayerSource(src)
	components := []c.Component{MsgPlain(Header(fmt.Sprintf("Groups (%d)", len(groups))))}

	for _, g := range groups {
		plainLine := fmt.Sprintf("  &6• &e%s &7(weight: &b%d&7, nodes: &a%d&7)&r", g.Name, g.Weight, len(g.Nodes))
		components = append(components, ButtonRowForAudience(isPlayer, plainLine+" ", []ChatButton{
			{
				Label:      "Info",
				Command:    "/spg group " + g.Name + " info",
				Hover:      "&eClick to view details of group &b" + g.Name,
				RunOnClick: true,
			},
			{
				Label:      "Members",
				Command:    "/spg group " + g.Name + " listmembers",
				Hover:      "&eClick to list members of group &b" + g.Name,
				RunOnClick: true,
			},
		}, plainLine))
	}

	components = append(components, MsgPlain(Separator()))
	for _, comp := range components {
		_ = src.SendMessage(comp)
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

	name := strings.ToLower(strings.TrimSpace(args[0]))
	if mgr.GetTrack(name) == nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to delete track: track '%s' does not exist.&r", name))
	}
	if err := mgr.DeleteTrack(name); err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to delete track: %v&r", err))
	}

	mgr.LogAction(getActorName(src), "track", name, fmt.Sprintf("Deleted track '%s'", name))
	return src.SendMessage(Msg(Prefix+"&aSuccessfully deleted track &e%s&a!&r", name))
}

// HandleListTracks lists all configured promotion tracks. In-game players get
// a clickable track name that runs /spg track <name> info; console senders keep
// the clean plain line.
func HandleListTracks(mgr *manager.Manager, src command.Source) error {
	tracks := mgr.GetTracks()
	if len(tracks) == 0 {
		return src.SendMessage(Msg(Prefix + "&7No tracks configured.&r"))
	}

	isPlayer := isPlayerSource(src)
	components := []c.Component{MsgPlain(Header(fmt.Sprintf("Tracks (%d)", len(tracks))))}

	for _, t := range tracks {
		chain := "&7empty&r"
		if len(t.Groups) > 0 {
			chain = "&e" + strings.Join(t.Groups, " &7-> &e") + "&r"
		}
		if isPlayer {
			nameComp := PageButton("&b"+t.Name+"&r", "/spg track "+t.Name+" info", "&eClick to view track &b"+t.Name+"&e info")
			components = append(components, &c.Text{Extra: []c.Component{
				MsgPlain("  &6• "),
				nameComp,
				MsgPlain("&7: " + chain),
			}})
		} else {
			components = append(components, MsgPlain(fmt.Sprintf("  &6• &b%s&7: %s", t.Name, chain)))
		}
	}

	components = append(components, MsgPlain(Separator()))
	for _, comp := range components {
		_ = src.SendMessage(comp)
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
