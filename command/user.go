package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.minekube.com/gate/pkg/command"

	"github.com/andreisugu/stonyperms-gate/manager"
	"github.com/andreisugu/stonyperms-gate/model"
)

// HandleUserDispatch routes /spg user <user> <subcommand> calls.
func HandleUserDispatch(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg user <username|uuid> <info|permission|parent|meta|promote|demote|clear|clone>&r"))
	}

	userQuery := strings.TrimSpace(args[0])
	subArgs := args[1:]

	subCmd := "info"
	rest := []string(nil)
	if len(subArgs) > 0 {
		subCmd = strings.ToLower(subArgs[0])
		rest = subArgs[1:]
	}

	// Command handlers mutate a copy, never the published record.
	user := mgr.GetUserByNameCopy(userQuery)
	if user == nil {
		if subCmd == "editor" || subCmd == "ed" {
			return openEditorSession(mgr, src, manager.WebSessionCreateOptions{
				Actor:        getActorName(src),
				CommandAlias: "spg",
				TargetType:   "user",
				Target:       userQuery,
			})
		}
		if isReadOnlyUserSubcommand(subCmd, rest) {
			return src.SendMessage(Msg(Prefix + "&cUser lookup failed: user not found&r"))
		}
		// Auto-provision offline users only for mutating commands.
		if parsedUUID, err := uuid.Parse(userQuery); err == nil && parsedUUID != uuid.Nil {
			user = mgr.GetOrCreateUser(parsedUUID, "")
		} else {
			user = mgr.GetOrCreateUser(model.OfflinePlayerUUID(userQuery), userQuery)
		}
		user = mgr.GetUserCopy(user.UUID)
	}

	if len(subArgs) == 0 || strings.EqualFold(subArgs[0], "info") {
		return handleUserInfo(mgr, src, user)
	}

	switch subCmd {
	case "permission", "perm", "permissions", "perms", "p":
		return handleUserPermission(mgr, src, user, rest)
	case "parent", "parents", "group", "groups":
		return handleUserParent(mgr, src, user, rest)
	case "primarygroup", "setprimarygroup":
		return handleUserParent(mgr, src, user, append([]string{"switchprimarygroup"}, rest...))
	case "meta", "m":
		return handleUserMeta(mgr, src, user, rest)
	case "prefix":
		return handleSubjectAffixShorthand(mgr, src, userSubject{u: user, mgr: mgr}, false, rest)
	case "suffix":
		return handleSubjectAffixShorthand(mgr, src, userSubject{u: user, mgr: mgr}, true, rest)
	case "promote":
		return handleUserPromote(mgr, src, user, rest)
	case "demote":
		return handleUserDemote(mgr, src, user, rest)
	case "showtracks":
		return handleUserShowTracks(mgr, src, user)
	case "editor", "ed":
		return openUserEditor(mgr, src, user)
	case "clear":
		user.ClearAll()
		if err := mgr.SaveUser(user); err != nil {
			return src.SendMessage(Msg(Prefix+"&cFailed to save user: %v&r", err))
		}
		mgr.LogAction(getActorName(src), "user", user.Username, "Cleared all data")
		return src.SendMessage(Msg(Prefix+"&aCleared all permissions, parents, and metadata for user &e%s&a.&r", user.Username))
	case "clone":
		if len(rest) < 1 {
			return src.SendMessage(Msg(Prefix + "&cUsage: /spg user <user> clone <target>&r"))
		}
		targetName := strings.TrimSpace(rest[0])
		targetUser := mgr.GetUserByNameCopy(targetName)
		if targetUser == nil {
			var targetUUID uuid.UUID
			if parsed, err := uuid.Parse(targetName); err == nil && parsed != uuid.Nil {
				targetUUID = parsed
				targetUser = mgr.GetOrCreateUser(targetUUID, "")
			} else {
				targetUUID = model.OfflinePlayerUUID(targetName)
				targetUser = mgr.GetOrCreateUser(targetUUID, targetName)
			}
			targetUser = mgr.GetUserCopy(targetUser.UUID)
		}
		cloned := user.Clone(targetUser.UUID, targetUser.Username)
		if err := mgr.SaveUser(cloned); err != nil {
			return src.SendMessage(Msg(Prefix+"&cFailed to clone user: %v&r", err))
		}
		targetLabel := targetUser.Username
		if targetLabel == "" {
			targetLabel = targetUser.UUID.String()
		}
		mgr.LogAction(getActorName(src), "user", targetLabel, fmt.Sprintf("Cloned data from %s", user.Username))
		return src.SendMessage(Msg(Prefix+"&aSuccessfully cloned data from &e%s&a to &e%s&a!&r", user.Username, targetLabel))
	default:
		return src.SendMessage(Msg(Prefix+"&cUnknown user subcommand '&e%s&c'. Available: info, permission, parent, meta, prefix, suffix, promote, demote, showtracks, primarygroup, editor, clear, clone.&r", subCmd))
	}
}

// isReadOnlyUserSubcommand reports whether a user subcommand only inspects data
// and therefore must never auto-provision an offline user record.
func isReadOnlyUserSubcommand(subCmd string, rest []string) bool {
	switch subCmd {
	case "", "info", "showtracks":
		return true
	case "permission", "perm", "permissions", "perms", "p":
		if len(rest) == 0 {
			return true
		}
		action := strings.ToLower(rest[0])
		return action == "info" || action == "check"
	case "parent", "parents", "group", "groups":
		if len(rest) == 0 {
			return true
		}
		return strings.EqualFold(rest[0], "info")
	case "primarygroup", "setprimarygroup":
		// Without a target group this only prints usage, so never auto-provision.
		return len(rest) == 0
	case "meta", "m", "prefix", "suffix":
		if len(rest) == 0 {
			return true
		}
		return strings.EqualFold(rest[0], "info")
	default:
		return false
	}
}

func handleUserInfo(mgr *manager.Manager, src command.Source, u *model.User) error {
	now := time.Now()
	u.CleanExpired(now)

	lines := []string{
		Header(fmt.Sprintf("User Info: %s", u.Username)),
		fmt.Sprintf("&bUUID:&r &7%s&r", u.UUID),
		fmt.Sprintf("&bPrimary Group:&r &e%s&r", u.PrimaryGroup),
		Separator(),
		SubHeader(fmt.Sprintf("Parents (%d)", len(u.Parents))),
	}

	if len(u.Parents) == 0 {
		lines = append(lines, "  &7(none)&r")
	} else {
		for _, p := range u.Parents {
			exp := ""
			if p.Expiry > 0 {
				exp = fmt.Sprintf(" &e(expires in %s)&r", FormatDuration(time.Until(time.Unix(p.Expiry, 0))))
			}
			ctx := FormatContexts(p.Contexts)
			lines = append(lines, fmt.Sprintf("  &6• &e%s&r%s %s", p.Group, exp, ctx))
		}
	}

	lines = append(lines, SubHeader(fmt.Sprintf("Direct Nodes (%d)", len(u.Nodes))))
	if len(u.Nodes) == 0 {
		lines = append(lines, "  &7(none)&r")
	} else {
		for _, n := range u.Nodes {
			valSign := "&a+"
			if !n.Value {
				valSign = "&c-"
			}
			exp := ""
			if n.Expiry > 0 {
				exp = fmt.Sprintf(" &e(expires in %s)&r", FormatDuration(time.Until(time.Unix(n.Expiry, 0))))
			}
			ctx := FormatContexts(n.Contexts)
			lines = append(lines, fmt.Sprintf("  &6• %s &f%s&r%s %s", valSign, n.Key, exp, ctx))
		}
	}

	if len(u.Prefixes) > 0 {
		lines = append(lines, SubHeader(fmt.Sprintf("Prefixes (%d)", len(u.Prefixes))))
		for _, p := range u.Prefixes {
			exp := ""
			if p.Expiry > 0 {
				exp = fmt.Sprintf(" &e(expires in %s)&r", FormatDuration(time.Until(time.Unix(p.Expiry, 0))))
			}
			lines = append(lines, fmt.Sprintf("  &6• &b(priority %d)&r '&f%s&r'%s%s", p.Priority, p.Value, exp, optContextSuffix(p.Contexts)))
		}
	}

	if len(u.Suffixes) > 0 {
		lines = append(lines, SubHeader(fmt.Sprintf("Suffixes (%d)", len(u.Suffixes))))
		for _, sf := range u.Suffixes {
			exp := ""
			if sf.Expiry > 0 {
				exp = fmt.Sprintf(" &e(expires in %s)&r", FormatDuration(time.Until(time.Unix(sf.Expiry, 0))))
			}
			lines = append(lines, fmt.Sprintf("  &6• &b(priority %d)&r '&f%s&r'%s%s", sf.Priority, sf.Value, exp, optContextSuffix(sf.Contexts)))
		}
	}

	lines = append(lines, Separator())
	for _, line := range lines {
		_ = src.SendMessage(MsgPlain(line))
	}
	return nil
}

func handleUserPermission(mgr *manager.Manager, src command.Source, u *model.User, args []string) error {
	return handleSubjectPermission(mgr, src, userSubject{u: u, mgr: mgr}, args)
}

func handleUserParent(mgr *manager.Manager, src command.Source, u *model.User, args []string) error {
	return handleSubjectParent(mgr, src, userSubject{u: u, mgr: mgr}, args)
}

func handleUserMeta(mgr *manager.Manager, src command.Source, u *model.User, args []string) error {
	return handleSubjectMeta(mgr, src, userSubject{u: u, mgr: mgr}, args)
}

func handleUserPromote(mgr *manager.Manager, src command.Source, u *model.User, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg user <user> promote <track>&r"))
	}
	trackName := args[0]
	fromGroup, toGroup, err := mgr.PromoteUser(u, trackName, getActorName(src))
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to promote: %v&r", err))
	}
	return src.SendMessage(Msg(Prefix+"&aPromoted &e%s&a on track &b%s&a: &7%s &a-> &e&l%s&a!&r", u.Username, trackName, fromGroup, toGroup))
}

func handleUserDemote(mgr *manager.Manager, src command.Source, u *model.User, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg user <user> demote <track>&r"))
	}
	trackName := args[0]
	fromGroup, toGroup, err := mgr.DemoteUser(u, trackName, getActorName(src))
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cFailed to demote: %v&r", err))
	}
	return src.SendMessage(Msg(Prefix+"&aDemoted &e%s&a on track &b%s&a: &7%s &a-> &e&l%s&a.&r", u.Username, trackName, fromGroup, toGroup))
}

func handleUserShowTracks(mgr *manager.Manager, src command.Source, u *model.User) error {
	now := time.Now()

	// A user belongs to a track when its primary group or any ACTIVE (non-
	// expired) inherited parent appears in the track's group chain.
	belongsTo := func(gName string) bool {
		if strings.EqualFold(u.PrimaryGroup, gName) {
			return true
		}
		for _, p := range u.Parents {
			if !strings.EqualFold(p.Group, gName) {
				continue
			}
			if p.Expiry > 0 && p.Expiry <= now.Unix() {
				continue
			}
			return true
		}
		return false
	}

	tracks := mgr.GetTracks()
	lines := []string{
		Header(fmt.Sprintf("Tracks for User: %s", u.Username)),
	}

	shown := 0
	for _, t := range tracks {
		pos := -1
		for idx, gName := range t.Groups {
			if strings.EqualFold(u.PrimaryGroup, gName) {
				pos = idx
				break
			}
		}
		if pos < 0 {
			for idx, gName := range t.Groups {
				if belongsTo(gName) {
					pos = idx
					break
				}
			}
		}
		if pos < 0 {
			continue
		}
		shown++
		var parts []string
		for idx, gName := range t.Groups {
			if idx == pos {
				parts = append(parts, fmt.Sprintf("&a&l[%s]&r", gName))
			} else {
				parts = append(parts, fmt.Sprintf("&7%s&r", gName))
			}
		}
		chain := strings.Join(parts, " &8-> ")
		lines = append(lines, fmt.Sprintf("  &6• &b%s&7: %s", t.Name, chain))
	}

	if shown == 0 {
		lines = append(lines, "  &7(user does not belong to any track)&r")
	}

	lines = append(lines, Separator())
	for _, l := range lines {
		_ = src.SendMessage(MsgPlain(l))
	}
	return nil
}
