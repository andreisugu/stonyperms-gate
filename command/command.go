package command

import (
	"sort"
	"strconv"
	"strings"

	"go.minekube.com/brigodier"
	"go.minekube.com/gate/pkg/command"
	"go.minekube.com/gate/pkg/edition/java/proxy"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
)

// SuggestionFunc adapts a function into a brigodier.SuggestionProvider.
type SuggestionFunc func(ctx *brigodier.CommandContext, builder *brigodier.SuggestionsBuilder) *brigodier.Suggestions

// Suggestions implements brigodier.SuggestionProvider.
func (f SuggestionFunc) Suggestions(ctx *brigodier.CommandContext, builder *brigodier.SuggestionsBuilder) *brigodier.Suggestions {
	return f(ctx, builder)
}

// GateCommandAliases returns the command names registered on Minekube Gate.
// Gate intentionally claims only /spg and /stonypermsgate (matching LuckPerms'
// proxy command separation) so /spg and /stonyperms always pass through cleanly
// to backend game servers (Paper, Fabric, NeoForge, Pumpkin).
func GateCommandAliases() []string {
	return []string{"spg", "stonypermsgate"}
}

// RegisterCommands registers /spg and /stonypermsgate into Gate's command registry.
func RegisterCommands(p *proxy.Proxy, mgr *manager.Manager) {
	for _, alias := range GateCommandAliases() {
		p.Command().Register(buildCommandTree(alias, p, mgr))
	}
}

func hasPerm(src command.Source, required ...string) bool {
	if src.HasPermission("stonyperms.admin") || src.HasPermission("stonyperms.*") || src.HasPermission("*") {
		return true
	}
	for _, req := range required {
		if src.HasPermission(req) {
			return true
		}
	}
	return false
}

func checkPerm(src command.Source, required ...string) bool {
	if hasPerm(src, required...) {
		return true
	}
	permName := "stonyperms.admin"
	if len(required) > 0 {
		permName = required[0]
	}
	_ = src.SendMessage(Msg(Prefix+"&cYou do not have permission to execute this command (&e%s&c).", permName))
	return false
}

func buildCommandTree(alias string, p *proxy.Proxy, mgr *manager.Manager) brigodier.LiteralNodeBuilder {
	return brigodier.Literal(alias).
		Requires(command.Requires(func(ctx *command.RequiresContext) bool {
			return hasPerm(ctx.Source, "stonyperms.write", "stonyperms.use", "stonyperms.info", "stonyperms.sync", "stonyperms.check",
				"stonyperms.verbose", "stonyperms.user", "stonyperms.group", "stonyperms.track", "stonyperms.log", "stonyperms.log.notify",
				"stonyperms.listgroups", "stonyperms.creategroup", "stonyperms.deletegroup",
				"stonyperms.listtracks", "stonyperms.createtrack", "stonyperms.deletetrack",
				"stonyperms.editor", "stonyperms.applyedits", "stonyperms.tree", "stonyperms.search", "stonyperms.bulkupdate", "stonyperms.export", "stonyperms.import")
		})).
		Executes(command.Command(func(cmdCtx *command.Context) error {
			return HandleRoot(mgr, cmdCtx.Source)
		})).
		Then(
			brigodier.Argument("args", brigodier.StringPhrase).
				Suggests(buildSuggestions(p, mgr)).
				Executes(command.Command(func(cmdCtx *command.Context) error {
					raw := cmdCtx.String("args")
					args := ParseCommandLine(raw)
					return Dispatch(mgr, cmdCtx.Source, args)
				})),
		)
}

// Dispatch routes parsed command line arguments to the appropriate handlers.
func Dispatch(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) == 0 {
		return HandleRoot(mgr, src)
	}

	root := strings.ToLower(args[0])
	rest := args[1:]

	switch root {
	case "help", "?":
		if !checkPerm(src, "stonyperms.use", "stonyperms.write") {
			return nil
		}
		return HandleHelp(mgr, src, rest)
	case "info", "status":
		if !checkPerm(src, "stonyperms.info", "stonyperms.write") {
			return nil
		}
		return HandleInfo(mgr, src)
	case "health":
		if !checkPerm(src, "stonyperms.info", "stonyperms.write") {
			return nil
		}
		return HandleHealth(mgr, src)
	case "sync", "reload":
		if !checkPerm(src, "stonyperms.sync") {
			return nil
		}
		return HandleSync(mgr, src)
	case "reloadconfig":
		if !checkPerm(src, "stonyperms.sync") {
			return nil
		}
		return HandleReloadConfig(mgr, src)
	case "networksync":
		if !checkPerm(src, "stonyperms.sync") {
			return nil
		}
		return HandleNetworkSync(mgr, src)
	case "check":
		if !checkPerm(src, "stonyperms.check", "stonyperms.write") {
			return nil
		}
		return HandleCheck(mgr, src, rest)
	case "refresh":
		if !checkPerm(src, "stonyperms.info", "stonyperms.write") {
			return nil
		}
		return HandleRefresh(mgr, src, rest)
	case "verbose", "v":
		if !checkPerm(src, "stonyperms.verbose", "stonyperms.write") {
			return nil
		}
		return HandleVerbose(mgr, src, rest)
	case "creategroup":
		if !checkPerm(src, "stonyperms.creategroup", "stonyperms.group", "stonyperms.write") {
			return nil
		}
		return HandleCreateGroup(mgr, src, rest)
	case "deletegroup":
		if !checkPerm(src, "stonyperms.deletegroup", "stonyperms.group", "stonyperms.write") {
			return nil
		}
		return HandleDeleteGroup(mgr, src, rest)
	case "listgroups", "groups":
		if !checkPerm(src, "stonyperms.listgroups", "stonyperms.group", "stonyperms.write") {
			return nil
		}
		return HandleListGroups(mgr, src)
	case "createtrack":
		if !checkPerm(src, "stonyperms.createtrack", "stonyperms.track", "stonyperms.write") {
			return nil
		}
		return HandleCreateTrack(mgr, src, rest)
	case "deletetrack":
		if !checkPerm(src, "stonyperms.deletetrack", "stonyperms.track", "stonyperms.write") {
			return nil
		}
		return HandleDeleteTrack(mgr, src, rest)
	case "listtracks", "tracks":
		if !checkPerm(src, "stonyperms.listtracks", "stonyperms.track", "stonyperms.write") {
			return nil
		}
		return HandleListTracks(mgr, src)
	case "user", "u":
		if !checkPerm(src, "stonyperms.user", "stonyperms.write") {
			return nil
		}
		return HandleUserDispatch(mgr, src, rest)
	case "group", "g":
		if !checkPerm(src, "stonyperms.group", "stonyperms.write") {
			return nil
		}
		return HandleGroupDispatch(mgr, src, rest)
	case "track", "t":
		if !checkPerm(src, "stonyperms.track", "stonyperms.write") {
			return nil
		}
		return HandleTrackDispatch(mgr, src, rest)
	case "log", "logs", "history":
		if len(rest) > 0 && strings.EqualFold(rest[0], "notify") {
			if !checkPerm(src, "stonyperms.log.notify") {
				return nil
			}
		} else if !checkPerm(src, "stonyperms.log") {
			return nil
		}
		return HandleLogDispatch(mgr, src, rest)
	case "editor", "ed":
		return HandleEditor(mgr, src, rest)
	case "applyedits", "applyedit":
		return HandleApplyEdits(mgr, src, rest)
	case "tree":
		return HandleTree(mgr, src, rest)
	case "search":
		if !checkPerm(src, "stonyperms.search", "stonyperms.write") {
			return nil
		}
		return HandleSearch(mgr, src, rest)
	case "bulkupdate":
		if !checkPerm(src, "stonyperms.bulkupdate", "stonyperms.write") {
			return nil
		}
		return HandleBulkUpdate(mgr, src, rest)
	case "export":
		if !checkPerm(src, "stonyperms.export") {
			return nil
		}
		return HandleExport(mgr, src, rest)
	case "import":
		if !checkPerm(src, "stonyperms.import") {
			return nil
		}
		return HandleImport(mgr, src, rest)
	default:
		return src.SendMessage(Msg(Prefix+"&cUnknown subcommand '&e%s&c'. Type &b/spg&c for help.&r", root))
	}
}

// ParseCommandLine splits a command string preserving quotes.
func ParseCommandLine(line string) []string {
	var args []string
	var curr strings.Builder
	inQuotes := false
	var quoteChar rune

	for _, r := range line {
		if (r == '"' || r == '\'') && !inQuotes {
			inQuotes = true
			quoteChar = r
			continue
		}
		if inQuotes && r == quoteChar {
			inQuotes = false
			continue
		}
		if (r == ' ' || r == '\t') && !inQuotes {
			if curr.Len() > 0 {
				args = append(args, curr.String())
				curr.Reset()
			}
			continue
		}
		curr.WriteRune(r)
	}

	if curr.Len() > 0 {
		args = append(args, curr.String())
	}
	return args
}

// endsInsideUnclosedQuote reports whether a command line ends while still
// inside an unclosed quote. Trailing spaces in that state belong to the
// quoted argument being typed (e.g. setprefix 100 "&a[VIP] "), not to a new
// argument, so tab completion must keep completing the quoted token.
func endsInsideUnclosedQuote(line string) bool {
	inQuotes := false
	var quoteChar rune
	for _, r := range line {
		if !inQuotes && (r == '"' || r == '\'') {
			inQuotes = true
			quoteChar = r
			continue
		}
		if inQuotes && r == quoteChar {
			inQuotes = false
		}
	}
	return inQuotes
}

func buildSuggestions(p *proxy.Proxy, mgr *manager.Manager) SuggestionFunc {
	return func(ctx *brigodier.CommandContext, builder *brigodier.SuggestionsBuilder) *brigodier.Suggestions {
		input := builder.Input
		remaining := builder.Remaining
		// Quote-aware splitting keeps argument index offsets aligned with
		// ParseCommandLine (used at dispatch), so quoted strings such as
		// "&a[VIP] " never shift the action/field positions.
		args := ParseCommandLine(remaining)

		// Check if input ends with a space (meaning user finished a token and wants suggestions for next token)
		trailingSpace := strings.HasSuffix(input, " ") || strings.HasSuffix(remaining, " ")
		// A trailing space inside an unclosed quote is part of the quoted
		// argument being typed (e.g. setprefix 100 "&a[VIP] "), so keep
		// completing that token instead of starting the next argument.
		if trailingSpace && endsInsideUnclosedQuote(remaining) {
			trailingSpace = false
		}

		var wordStart int
		var currentWordPrefix string

		if len(args) == 0 {
			// User typed "/spg " -> ready for root subcommand at the cursor
			wordStart = len(input)
			currentWordPrefix = ""
		} else if trailingSpace {
			// User finished previous word and is starting the next word
			wordStart = len(input)
			currentWordPrefix = ""
		} else {
			// User is typing/completing current word
			lastSpace := strings.LastIndex(remaining, " ")
			if lastSpace >= 0 {
				wordStart = builder.Start + lastSpace + 1
				currentWordPrefix = strings.ToLower(remaining[lastSpace+1:])
			} else {
				wordStart = builder.Start
				currentWordPrefix = strings.ToLower(remaining)
			}
		}

		argCount := len(args)
		if trailingSpace {
			argCount++
		}

		var candidates []string

		// Helper to fetch server context suggestions
		serverContextSuggestions := func() []string {
			var list []string
			if p != nil {
				for _, s := range p.Servers() {
					list = append(list, "server="+s.ServerInfo().Name())
				}
			}
			if len(list) == 0 {
				list = append(list, "server=lobby", "server=survival")
			}
			list = append(list, "world=hub", "world=survival", "gamemode=survival", "gamemode=creative")
			return list
		}

		// Helper to fetch common permission nodes
		collectKnownUsers := func(exclude string) []string {
			var list []string
			if p != nil {
				for _, pl := range p.Players() {
					if exclude == "" || !strings.EqualFold(pl.Username(), exclude) {
						list = append(list, pl.Username())
					}
				}
			}
			users, _, _ := mgr.ListUsers("", 0, 200)
			for _, u := range users {
				if u != nil && u.Username != "" && (exclude == "" || !strings.EqualFold(u.Username, exclude)) {
					list = append(list, u.Username)
				}
			}
			return list
		}

		collectMetaKeys := func(meta map[string]string, entries []model.MetaEntry) []string {
			seen := make(map[string]struct{}, len(meta)+len(entries))
			out := make([]string, 0, len(meta)+len(entries))
			for k := range meta {
				if _, ok := seen[k]; !ok {
					seen[k] = struct{}{}
					out = append(out, k)
				}
			}
			for _, me := range entries {
				if _, ok := seen[me.Key]; !ok {
					seen[me.Key] = struct{}{}
					out = append(out, me.Key)
				}
			}
			sort.Strings(out)
			return out
		}

		commonPermNodes := []string{
			"gate.command.server",
			"gate.command.send",
			"gate.command.glist",
			"gate.*",
			"stonyperms.admin",
			"stonyperms.write",
			"stonyperms.use",
			"stonyperms.info",
			"stonyperms.sync",
			"stonyperms.check",
			"stonyperms.search",
			"stonyperms.bulkupdate",
			"stonyperms.export",
			"stonyperms.import",
			"stonyperms.editor",
			"stonyperms.applyedits",
			"stonyperms.tree",
			"stonyperms.verbose",
			"stonyperms.user",
			"stonyperms.group",
			"stonyperms.track",
			"stonyperms.log",
			"stonyperms.creategroup",
			"stonyperms.deletegroup",
			"stonyperms.listgroups",
			"stonyperms.createtrack",
			"stonyperms.deletetrack",
			"stonyperms.listtracks",
			"stonyperms.*",
			"*",
		}
		seenPerm := make(map[string]struct{}, len(commonPermNodes))
		for _, p := range commonPermNodes {
			seenPerm[p] = struct{}{}
		}
		for _, p := range mgr.StoredPermissionKeys() {
			if _, ok := seenPerm[p]; !ok {
				seenPerm[p] = struct{}{}
				commonPermNodes = append(commonPermNodes, p)
			}
		}
		for _, p := range mgr.ObservedPermissions() {
			if _, ok := seenPerm[p]; !ok {
				seenPerm[p] = struct{}{}
				commonPermNodes = append(commonPermNodes, p)
			}
		}
		if catalogPerms, _ := mgr.BackendCatalogSnapshot(); len(catalogPerms) > 0 {
			for _, p := range catalogPerms {
				if _, ok := seenPerm[p]; !ok {
					seenPerm[p] = struct{}{}
					commonPermNodes = append(commonPermNodes, p)
				}
			}
		}

		durations := []string{"10m", "30m", "1h", "6h", "12h", "1d", "3d", "7d", "14d", "30d", "90d", "1y", "permanent"}
		priorities := []string{"10", "25", "50", "100", "500", "1000"}

		switch argCount {
		case 1:
			candidates = []string{
				"help", "info", "health", "refresh", "reload", "reloadconfig", "sync", "networksync", "check", "search", "bulkupdate", "export", "import", "verbose", "editor", "applyedits", "tree",
				"creategroup", "deletegroup", "listgroups", "createtrack", "deletetrack", "listtracks",
				"user", "group", "track", "log",
			}

		case 2:
			root := strings.ToLower(args[0])
			switch root {
			case "help", "?":
				candidates = []string{"1", "2", "3", "4", "general", "user", "group", "track", "meta", "bulkupdate", "editor", "log", "contexts"}
			case "user", "u", "check", "refresh":
				candidates = collectKnownUsers("")
			case "group", "g":
				candidates = append(candidates, "list")
				for _, g := range mgr.GetGroups() {
					candidates = append(candidates, g.Name)
				}
			case "deletegroup":
				for _, g := range mgr.GetGroups() {
					candidates = append(candidates, g.Name)
				}
			case "track", "t":
				candidates = append(candidates, "list")
				for _, t := range mgr.GetTracks() {
					candidates = append(candidates, t.Name)
				}
			case "deletetrack":
				for _, t := range mgr.GetTracks() {
					candidates = append(candidates, t.Name)
				}
			case "verbose", "v":
				candidates = []string{"on", "off", "record", "paste", "upload"}
			case "tree":
				candidates = []string{".", "gate", "stonyperms", "bettertab", "simplewhitelist", "smartlimbo", "skinschanger", "discord4gate"}
			case "import":
				candidates = []string{"luckperms"}
			case "log", "logs", "history":
				candidates = []string{"recent", "search", "userhistory", "grouphistory", "trackhistory", "notify"}
			case "search":
				candidates = append(candidates, commonPermNodes...)
				for _, g := range mgr.GetGroups() {
					candidates = append(candidates, "group."+g.Name)
				}
			case "bulkupdate":
				candidates = []string{"all", "users", "groups", "confirm"}
			case "export":
				candidates = []string{"backup.json", "backup.json.gz"}
			}

		case 3:
			root := strings.ToLower(args[0])
			switch root {
			case "user", "u":
				candidates = []string{"info", "permission", "perm", "permissions", "perms", "p", "parent", "parents", "meta", "m", "promote", "demote", "showtracks", "primarygroup", "setprimarygroup", "editor", "ed", "clone", "clear"}
			case "group", "g":
				candidates = []string{"info", "setweight", "setdisplayname", "permission", "perm", "permissions", "perms", "p", "parent", "parents", "meta", "m", "rename", "clone", "listmembers", "showtracks", "editor", "ed", "clear"}
			case "track", "t":
				candidates = []string{"info", "append", "insert", "remove", "rename", "clone", "editor", "ed", "clear"}
			case "check":
				candidates = commonPermNodes
			case "creategroup":
				candidates = priorities
			case "bulkupdate":
				if len(args) > 1 && !strings.EqualFold(args[1], "confirm") {
					candidates = []string{"update", "delete"}
				}
			case "import":
				candidates = []string{"--replace"}
			case "tree":
				candidates = collectKnownUsers("")
			case "search":
				candidates = []string{"1", "2", "3"}
			case "log", "logs", "history":
				sub := strings.ToLower(args[1])
				switch sub {
				case "recent":
					candidates = []string{"1", "2", "3", "4", "5"}
				case "userhistory", "user":
					candidates = collectKnownUsers("")
				case "grouphistory", "group":
					for _, g := range mgr.GetGroups() {
						candidates = append(candidates, g.Name)
					}
				case "trackhistory", "track":
					for _, t := range mgr.GetTracks() {
						candidates = append(candidates, t.Name)
					}
				case "notify":
					candidates = []string{"on", "off"}
				}
			}

		case 4:
			root := strings.ToLower(args[0])
			sub := strings.ToLower(args[2])
			target := args[1]

			if root == "user" || root == "u" {
				switch sub {
				case "permission", "perm", "permissions", "perms", "p":
					candidates = []string{"set", "unset", "settemp", "unsettemp", "check", "info", "clear"}
				case "parent", "parents":
					candidates = []string{"info", "add", "set", "remove", "switchprimarygroup", "addtemp", "removetemp", "settrack", "cleartrack", "clear"}
				case "meta", "m":
					candidates = []string{"info", "set", "unset", "settemp", "unsettemp", "addprefix", "setprefix", "addtempprefix", "settempprefix", "removeprefix", "removetempprefix", "addsuffix", "setsuffix", "addtempsuffix", "settempsuffix", "removesuffix", "removetempsuffix", "clear"}
				case "primarygroup", "setprimarygroup":
					for _, g := range mgr.GetGroups() {
						candidates = append(candidates, g.Name)
					}
				case "promote", "demote":
					for _, t := range mgr.GetTracks() {
						candidates = append(candidates, t.Name)
					}
				case "clone":
					candidates = collectKnownUsers(target)
				}
			} else if root == "group" || root == "g" {
				switch sub {
				case "permission", "perm", "permissions", "perms", "p":
					candidates = []string{"set", "unset", "settemp", "unsettemp", "check", "info", "clear"}
				case "parent", "parents":
					candidates = []string{"info", "add", "set", "remove", "addtemp", "removetemp", "settrack", "cleartrack", "clear"}
				case "meta", "m":
					candidates = []string{"info", "set", "unset", "settemp", "unsettemp", "addprefix", "setprefix", "addtempprefix", "settempprefix", "removeprefix", "removetempprefix", "addsuffix", "setsuffix", "addtempsuffix", "settempsuffix", "removesuffix", "removetempsuffix", "clear"}
				case "setweight", "weight":
					candidates = priorities
				}
			} else if root == "track" || root == "t" {
				track := mgr.GetTrack(target)
				switch sub {
				case "append", "insert":
					for _, g := range mgr.GetGroups() {
						if track == nil || !containsStr(track.Groups, g.Name) {
							candidates = append(candidates, g.Name)
						}
					}
				case "remove":
					if track != nil {
						candidates = append(candidates, track.Groups...)
					}
				}
			} else if root == "check" {
				candidates = serverContextSuggestions()
			} else if root == "bulkupdate" && strings.EqualFold(args[2], "update") {
				candidates = []string{"permission", "server", "world"}
			} else if root == "log" || root == "logs" || root == "history" {
				candidates = []string{"1", "2", "3", "4", "5"}
			}

		case 5:
			root := strings.ToLower(args[0])
			sub := strings.ToLower(args[2])
			action := strings.ToLower(args[3])
			target := args[1]

			if root == "user" || root == "u" {
				u := mgr.GetUserByName(target)
				if sub == "permission" || sub == "perm" || sub == "permissions" || sub == "perms" || sub == "p" {
					switch action {
					case "set", "settemp", "check":
						candidates = commonPermNodes
					case "unset", "unsettemp":
						if u != nil {
							for _, n := range u.Nodes {
								candidates = append(candidates, n.Key)
							}
						}
						if len(candidates) == 0 {
							candidates = commonPermNodes
						}
					case "clear":
						candidates = serverContextSuggestions()
					}
				} else if sub == "parent" || sub == "parents" {
					switch action {
					case "add", "set", "switchprimarygroup", "addtemp":
						for _, g := range mgr.GetGroups() {
							candidates = append(candidates, g.Name)
						}
					case "remove", "removetemp":
						if u != nil {
							for _, p := range u.Parents {
								candidates = append(candidates, p.Group)
							}
						}
						for _, g := range mgr.GetGroups() {
							candidates = append(candidates, g.Name)
						}
					case "settrack", "cleartrack":
						for _, t := range mgr.GetTracks() {
							candidates = append(candidates, t.Name)
						}
					case "clear":
						candidates = serverContextSuggestions()
					}
				} else if sub == "meta" || sub == "m" {
					switch action {
					case "set", "settemp":
						candidates = []string{"prefix", "suffix", "primary-group", "rank-color", "custom-tag"}
					case "unset", "unsettemp":
						if u != nil {
							candidates = collectMetaKeys(u.Meta, u.MetaEntries)
						}
					case "setprefix", "setsuffix", "addprefix", "addsuffix", "addtempprefix", "settempprefix", "addtempsuffix", "settempsuffix":
						candidates = priorities
					case "removeprefix", "removetempprefix":
						if u != nil {
							for _, p := range u.Prefixes {
								candidates = append(candidates, strconv.Itoa(p.Priority))
							}
						}
						candidates = append(candidates, priorities...)
					case "removesuffix", "removetempsuffix":
						if u != nil {
							for _, s := range u.Suffixes {
								candidates = append(candidates, strconv.Itoa(s.Priority))
							}
						}
						candidates = append(candidates, priorities...)
					}
				}
			} else if root == "group" || root == "g" {
				grp := mgr.GetGroup(target)
				if sub == "permission" || sub == "perm" || sub == "permissions" || sub == "perms" || sub == "p" {
					switch action {
					case "set", "settemp", "check":
						candidates = commonPermNodes
					case "unset", "unsettemp":
						if grp != nil {
							for _, n := range grp.Nodes {
								candidates = append(candidates, n.Key)
							}
						}
						if len(candidates) == 0 {
							candidates = commonPermNodes
						}
					case "clear":
						candidates = serverContextSuggestions()
					}
				} else if sub == "parent" || sub == "parents" {
					switch action {
					case "add", "set", "addtemp":
						for _, g := range mgr.GetGroups() {
							if !strings.EqualFold(g.Name, target) {
								candidates = append(candidates, g.Name)
							}
						}
					case "remove", "removetemp":
						if grp != nil {
							for _, p := range grp.Parents {
								candidates = append(candidates, p.Group)
							}
						}
					}
				} else if sub == "meta" || sub == "m" {
					switch action {
					case "set", "settemp":
						candidates = []string{"prefix", "suffix", "display-name", "color"}
					case "unset", "unsettemp":
						if grp != nil {
							candidates = collectMetaKeys(grp.Meta, grp.MetaEntries)
						}
					case "setprefix", "setsuffix", "addprefix", "addsuffix", "addtempprefix", "settempprefix", "addtempsuffix", "settempsuffix":
						candidates = priorities
					case "removeprefix", "removetempprefix":
						if grp != nil {
							for _, p := range grp.Prefixes {
								candidates = append(candidates, strconv.Itoa(p.Priority))
							}
						}
						candidates = append(candidates, priorities...)
					case "removesuffix", "removetempsuffix":
						if grp != nil {
							for _, s := range grp.Suffixes {
								candidates = append(candidates, strconv.Itoa(s.Priority))
							}
						}
						candidates = append(candidates, priorities...)
					}
				}
			} else if root == "track" || root == "t" {
				if sub == "insert" {
					candidates = []string{"1", "2", "3", "4", "5"}
				}
			}

		case 6:
			root := strings.ToLower(args[0])
			sub := strings.ToLower(args[2])
			action := strings.ToLower(args[3])

			if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "permission" || sub == "perm" || sub == "permissions" || sub == "perms" || sub == "p") {
				if action == "set" {
					candidates = []string{"true", "false"}
				} else if action == "settemp" {
					candidates = append([]string{"true", "false"}, durations...)
				} else if action == "unset" || action == "unsettemp" {
					candidates = serverContextSuggestions()
				}
			} else if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "parent" || sub == "parents") {
				if action == "addtemp" {
					candidates = durations
				} else if action == "add" || action == "set" || action == "remove" {
					candidates = serverContextSuggestions()
				}
			} else if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "meta" || sub == "m") {
				if action == "setprefix" || action == "addprefix" || action == "addtempprefix" || action == "settempprefix" {
					candidates = []string{"\"&7[Member] \"", "\"&a[VIP] \"", "\"&9[Mod] \"", "\"&c[Admin] \""}
				} else if action == "setsuffix" || action == "addsuffix" || action == "addtempsuffix" || action == "settempsuffix" {
					candidates = []string{"\" &7[PRO]\"", "\" &e★\"", "\" &b[MVP]\""}
				}
			}

		case 7:
			root := strings.ToLower(args[0])
			sub := strings.ToLower(args[2])
			action := strings.ToLower(args[3])

			if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "permission" || sub == "perm" || sub == "permissions" || sub == "perms" || sub == "p") {
				if action == "settemp" {
					// When the optional [true|false] value is omitted, the token
					// after the node already is the duration, so the next token is
					// a temp modifier or context rather than another duration.
					if len(args) >= 6 && (strings.EqualFold(args[5], "true") || strings.EqualFold(args[5], "false")) {
						candidates = durations
					} else {
						candidates = append([]string{"accumulate", "replace", "deny"}, serverContextSuggestions()...)
					}
				} else if action == "set" {
					candidates = serverContextSuggestions()
				}
			} else if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "parent" || sub == "parents") {
				if action == "addtemp" {
					candidates = serverContextSuggestions()
				}
			}

		case 8:
			root := strings.ToLower(args[0])
			sub := strings.ToLower(args[2])
			action := strings.ToLower(args[3])

			if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "permission" || sub == "perm" || sub == "permissions" || sub == "perms" || sub == "p") {
				if action == "settemp" {
					candidates = append([]string{"accumulate", "replace", "deny"}, serverContextSuggestions()...)
				}
			} else if (root == "user" || root == "u" || root == "group" || root == "g") && (sub == "parent" || sub == "parents") {
				if action == "addtemp" {
					candidates = append([]string{"accumulate", "replace", "deny"}, serverContextSuggestions()...)
				}
			}
		}

		// Deep bulkupdate constraint completion: where/and clauses, constraint
		// fields, operators, and --confirm at deeper argument positions.
		if len(args) >= 3 && strings.EqualFold(args[0], "bulkupdate") && !strings.EqualFold(args[1], "confirm") {
			action := strings.ToLower(args[2])
			constraintStart := -1
			minPosition := 0
			switch action {
			case "delete":
				// bulkupdate <scope> delete <constraint tokens...>
				constraintStart = 3
				minPosition = 4
			case "update":
				// bulkupdate <scope> update <field> <value> <constraint tokens...>
				constraintStart = 5
				minPosition = 6
			}
			if constraintStart > 0 && argCount >= minPosition {
				completed := args[constraintStart:]
				if !trailingSpace && len(completed) > 0 {
					completed = completed[:len(completed)-1]
				}
				candidates = bulkConstraintCandidates(completed)
			}
		}

		// Filter candidates and build suggestions with the exact word replacement range
		var results []*brigodier.Suggestion
		seen := make(map[string]struct{})
		for _, c := range candidates {
			if _, exists := seen[c]; exists {
				continue
			}
			if strings.HasPrefix(strings.ToLower(c), currentWordPrefix) {
				seen[c] = struct{}{}
				results = append(results, &brigodier.Suggestion{
					Range: brigodier.StringRange{
						Start: wordStart,
						End:   len(builder.Input),
					},
					Text: c,
				})
			}
		}

		return brigodier.CreateSuggestion(builder.Input, results)
	}
}

func containsStr(slice []string, val string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, val) {
			return true
		}
	}
	return false
}

func isBulkConstraintField(tok string) bool {
	switch tok {
	case "permission", "value", "server", "world":
		return true
	}
	return false
}

func isBulkConstraintOperator(tok string) bool {
	switch tok {
	case "==", "!=", "~~", "!~":
		return true
	}
	return false
}

// bulkConstraintCandidates returns the next-token suggestions for a bulkupdate
// where/and constraint clause based on the already-completed constraint tokens.
func bulkConstraintCandidates(completed []string) []string {
	if len(completed) == 0 {
		return []string{"where", "--confirm", "permission", "value", "server", "world"}
	}

	// A completed <field> <operator> <pattern> triple means the next token
	// starts a new clause (or --confirm), regardless of the pattern text.
	if len(completed) >= 3 {
		prev2 := strings.ToLower(strings.TrimSpace(completed[len(completed)-3]))
		prev1 := strings.ToLower(strings.TrimSpace(completed[len(completed)-2]))
		if isBulkConstraintField(prev2) && isBulkConstraintOperator(prev1) {
			return []string{"where", "and", "--confirm"}
		}
	}

	last := strings.ToLower(strings.TrimSpace(completed[len(completed)-1]))
	switch last {
	case "where", "and":
		return []string{"permission", "value", "server", "world", "--confirm"}
	case "permission", "value", "server", "world":
		return []string{"==", "!=", "~~", "!~"}
	case "==", "!=", "~~", "!~":
		return nil
	default:
		return []string{"where", "and", "--confirm"}
	}
}
