package command

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.minekube.com/gate/pkg/command"

	"github.com/andreisugu/stonyperms-gate/manager"
)

const (
	bulkConfirmTTL        = 60 * time.Second
	maxPendingBulkUpdates = 256
)

type pendingBulkEntry struct {
	opts      manager.BulkUpdateOptions
	summary   manager.BulkUpdateSummary
	actor     string
	expiresAt time.Time
}

var (
	pendingBulkMu      sync.Mutex
	pendingBulkUpdates = make(map[string]pendingBulkEntry)
)

func prunePendingBulkLocked(now time.Time) {
	for k, v := range pendingBulkUpdates {
		if !now.Before(v.expiresAt) {
			delete(pendingBulkUpdates, k)
		}
	}
	for len(pendingBulkUpdates) >= maxPendingBulkUpdates {
		oldestKey := ""
		var oldest time.Time
		for k, v := range pendingBulkUpdates {
			if oldestKey == "" || v.expiresAt.Before(oldest) {
				oldestKey = k
				oldest = v.expiresAt
			}
		}
		if oldestKey == "" {
			break
		}
		delete(pendingBulkUpdates, oldestKey)
	}
}

func storePendingBulk(opts manager.BulkUpdateOptions, summary manager.BulkUpdateSummary, actor string) string {
	now := time.Now()
	pendingBulkMu.Lock()
	prunePendingBulkLocked(now)
	code := ""
	for attempt := 0; attempt < 8; attempt++ {
		var b [3]byte
		if _, err := rand.Read(b[:]); err != nil {
			b[0] = byte(time.Now().UnixNano())
			b[1] = byte(time.Now().UnixNano() >> 8)
			b[2] = byte(time.Now().UnixNano() >> 16)
		}
		candidate := strings.ToLower(hex.EncodeToString(b[:]))
		if _, exists := pendingBulkUpdates[candidate]; !exists {
			code = candidate
			break
		}
	}
	if code == "" {
		code = strings.ToLower(hex.EncodeToString([]byte(time.Now().UTC().Format("150405"))))
	}
	pendingBulkUpdates[code] = pendingBulkEntry{
		opts:      opts,
		summary:   summary,
		actor:     strings.TrimSpace(actor),
		expiresAt: now.Add(bulkConfirmTTL),
	}
	pendingBulkMu.Unlock()
	return code
}

func takePendingBulk(code string, actor string) (pendingBulkEntry, bool) {
	key := strings.ToLower(strings.TrimSpace(code))
	now := time.Now()
	pendingBulkMu.Lock()
	defer pendingBulkMu.Unlock()
	prunePendingBulkLocked(now)
	entry, ok := pendingBulkUpdates[key]
	if !ok {
		return pendingBulkEntry{}, false
	}
	if !strings.EqualFold(strings.TrimSpace(entry.actor), strings.TrimSpace(actor)) {
		return pendingBulkEntry{}, false
	}
	delete(pendingBulkUpdates, key)
	return entry, true
}

// HandleSearch executes /spg search <permission|group.<group>> [page].
func HandleSearch(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return src.SendMessage(Msg(Prefix + "&cUsage: /spg search <permission|group.<group>> [page]&r"))
	}

	page := 1
	query := args[0]
	if len(args) >= 2 {
		if p, err := strconv.Atoi(args[len(args)-1]); err == nil && p > 0 {
			page = p
			if len(args) > 2 {
				query = strings.Join(args[:len(args)-1], " ")
			}
		} else {
			query = strings.Join(args, " ")
		}
	}

	res := mgr.Search(query)
	hits := make([]manager.SearchHit, 0, len(res.GroupHits)+len(res.UserHits))
	hits = append(hits, res.GroupHits...)
	hits = append(hits, res.UserHits...)

	const perPage = 15
	total := len(hits)
	totalPages := (total + perPage - 1) / perPage
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	lines := []string{
		Header(fmt.Sprintf("Search: %s (Page %d/%d - %d hits)", res.Query, page, totalPages, total)),
	}
	if total == 0 {
		lines = append(lines, "  &7(no matching permissions or parents found)&r")
	} else {
		start := (page - 1) * perPage
		end := start + perPage
		if end > total {
			end = total
		}
		for _, h := range hits[start:end] {
			tag := "&e[G] " + h.Target
			if h.TargetType == "user" {
				tag = "&b[U] " + h.Target
			}
			sign := "&a+"
			if !h.Value {
				sign = "&c-"
			}
			exp := ""
			if h.Expiry > 0 {
				if remaining := FormatDuration(time.Until(time.Unix(h.Expiry, 0))); remaining == "expired" {
					exp = " &e(expired)&r"
				} else {
					exp = fmt.Sprintf(" &e(expires in %s)&r", remaining)
				}
			}
			lines = append(lines, fmt.Sprintf("  %s&r &8->&r %s &f%s&r%s %s", tag, sign, h.NodeKey, exp, FormatContexts(h.Contexts)))
		}
	}
	lines = append(lines, Separator())
	for _, l := range lines {
		_ = src.SendMessage(MsgPlain(l))
	}

	if totalPages > 1 {
		_ = src.SendMessage(PaginationForAudience(isPlayerSource(src), "/spg search "+res.Query, page, totalPages))
	}
	return nil
}

// HandleBulkUpdate executes /spg bulkupdate <all|users|groups> <update|delete> [field value] [constraints...] [--confirm]
// or /spg bulkupdate confirm <code>.
func HandleBulkUpdate(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return sendBulkUsage(src)
	}

	if strings.EqualFold(args[0], "confirm") {
		if len(args) < 2 {
			return src.SendMessage(Msg(Prefix + "&cUsage: /spg bulkupdate confirm <code>&r"))
		}
		entry, ok := takePendingBulk(args[1], getActorName(src))
		if !ok {
			return src.SendMessage(Msg(Prefix + "&cInvalid or expired confirmation code (codes expire after 60s).&r"))
		}
		summary, err := mgr.BulkUpdate(entry.opts, getActorName(src))
		if err != nil {
			return src.SendMessage(Msg(Prefix+"&cBulk update failed: %v&r", err))
		}
		return sendBulkSummary(src, summary)
	}

	if len(args) < 2 {
		return sendBulkUsage(src)
	}

	scope := strings.ToLower(args[0])
	action := strings.ToLower(args[1])
	rest := args[2:]

	confirmNow := false
	filtered := make([]string, 0, len(rest))
	for _, tok := range rest {
		if strings.EqualFold(tok, "--confirm") {
			confirmNow = true
			continue
		}
		filtered = append(filtered, tok)
	}

	var field, value string
	constraintTokens := filtered
	if action == "update" {
		if len(filtered) < 2 {
			return SendErrorWithHint(src,
				"Usage: /spg bulkupdate <all|users|groups> update <field> <value> [constraints...] [--confirm]",
				"bulkupdate",
				bulkUpdateHintExamples())
		}
		field = filtered[0]
		value = filtered[1]
		constraintTokens = filtered[2:]
	}

	constraints, err := parseBulkConstraints(constraintTokens)
	if err != nil {
		return SendErrorWithHint(src, err.Error(), "bulkupdate", bulkUpdateHintExamples())
	}

	opts := manager.BulkUpdateOptions{
		Scope:       scope,
		Action:      action,
		Field:       field,
		Value:       value,
		Constraints: constraints,
	}

	if confirmNow {
		summary, err := mgr.BulkUpdate(opts, getActorName(src))
		if err != nil {
			return src.SendMessage(Msg(Prefix+"&cBulk update failed: %v&r", err))
		}
		return sendBulkSummary(src, summary)
	}

	preview, err := mgr.PreviewBulkUpdate(opts)
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cInvalid bulk update: %v&r", err))
	}
	if preview.NodesAffected == 0 {
		return src.SendMessage(Msg(Prefix + "&7Bulk update preview: &e0&7 matching nodes found; nothing to change.&r"))
	}

	code := storePendingBulk(opts, preview, getActorName(src))
	_ = src.SendMessage(Msg(Prefix+"&eBulk update preview (expires in 60s): &b%d&e groups, &b%d&e users, &a%d&e nodes matched.&r", preview.GroupsChanged, preview.UsersChanged, preview.NodesAffected))

	// Audience-aware confirm prompt: players get a clickable RunCommand button
	// (with the literal confirm command visible in the prefix), console senders
	// get the clean plain "Run /spg bulkupdate confirm <code> ..." line.
	confirmCmd := "/spg bulkupdate confirm " + code
	_ = src.SendMessage(ButtonRowForAudience(isPlayerSource(src),
		fmt.Sprintf("&7Run &f%s &7within 60s to apply, or click: ", confirmCmd),
		[]ChatButton{{
			Label:      "Confirm Bulk Update",
			Command:    confirmCmd,
			Hover:      "&aClick to apply this bulk update now (expires in 60s)",
			RunOnClick: true,
		}},
		fmt.Sprintf("Run %s within 60s to apply.", confirmCmd)))
	return nil
}

func bulkUpdateHintExamples() []CommandExample {
	return []CommandExample{
		{Command: "/spg bulkupdate groups update server survival where server == lobby", Description: "Mass-update a field with a where constraint"},
		{Command: "/spg bulkupdate all delete where permission ~~ oldplugin.*", Description: "Delete nodes matching a contains constraint"},
		{Command: "/spg bulkupdate users update world creative --confirm", Description: "Apply immediately without a confirmation code"},
	}
}

func sendBulkUsage(src command.Source) error {
	return SendErrorWithHint(src,
		`Usage: /spg bulkupdate <all|users|groups> <update <field> <value>|delete> [where] ["<field> <==|!=|~~|!~> <pattern>"...] [--confirm] | confirm <code>`,
		"bulkupdate",
		bulkUpdateHintExamples())
}

func sendBulkSummary(src command.Source, s manager.BulkUpdateSummary) error {
	return src.SendMessage(Msg(Prefix+"&aBulk update complete: &e%d&a groups, &e%d&a users, &b%d&a nodes updated &7(rev=%d)&a.&r", s.GroupsChanged, s.UsersChanged, s.NodesAffected, s.Revision))
}

func sendImportUsage(src command.Source) error {
	return SendErrorWithHint(src,
		"Usage: /spg import [luckperms] <filename> [--replace]",
		"general",
		[]CommandExample{
			{Command: "/spg import backup.json", Description: "Import a StonyPerms snapshot"},
			{Command: "/spg import luckperms lp-export.json.gz --replace", Description: "Import a LuckPerms export, replacing existing data"},
		})
}

func parseBulkConstraints(tokens []string) ([]manager.BulkConstraint, error) {
	if len(tokens) > 0 && strings.EqualFold(tokens[0], "where") {
		tokens = tokens[1:]
		if len(tokens) == 0 {
			return nil, fmt.Errorf("expected constraint after 'where' (expected '<field> <==|!=|~~|!~> <pattern>')")
		}
	}
	var out []manager.BulkConstraint
	for i := 0; i < len(tokens); {
		// Skip optional clause keywords between constraints ("and" chains
		// constraints, a repeated "where" is tolerated) for parity with the
		// Java and Pumpkin implementations.
		if tok := strings.TrimSpace(tokens[i]); strings.EqualFold(tok, "and") || strings.EqualFold(tok, "where") {
			i++
			continue
		}
		parts := strings.Fields(tokens[i])
		if i == 0 && len(parts) == 4 && strings.EqualFold(parts[0], "where") {
			parts = parts[1:]
		}
		if len(parts) == 3 {
			out = append(out, manager.BulkConstraint{
				Field:    parts[0],
				Operator: parts[1],
				Pattern:  parts[2],
			})
			i++
			continue
		}
		if len(parts) == 1 && i+2 < len(tokens) {
			out = append(out, manager.BulkConstraint{
				Field:    tokens[i],
				Operator: tokens[i+1],
				Pattern:  tokens[i+2],
			})
			i += 3
			continue
		}
		return nil, fmt.Errorf("invalid constraint near %q (expected '<field> <==|!=|~~|!~> <pattern>')", tokens[i])
	}
	return out, nil
}

// HandleExport executes /spg export <filename>.
func HandleExport(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return SendErrorWithHint(src,
			"Usage: /spg export <filename.json|filename.json.gz>",
			"editor",
			[]CommandExample{
				{Command: "/spg export backup.json", Description: "Export a plain JSON snapshot"},
				{Command: "/spg export backup.json.gz", Description: "Export a compressed snapshot"},
			})
	}
	path, bundle, err := mgr.ExportToFile(args[0], getActorName(src))
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cExport failed: %v&r", err))
	}
	return src.SendMessage(Msg(Prefix+"&aExported &e%d&a groups, &e%d&a tracks, &e%d&a users to &b%s&a.&r", len(bundle.Groups), len(bundle.Tracks), len(bundle.Users), filepath.Base(path)))
}

// HandleImport executes /spg import [luckperms] <filename> [--replace].
func HandleImport(mgr *manager.Manager, src command.Source, args []string) error {
	if len(args) < 1 {
		return sendImportUsage(src)
	}
	replace := false
	forceLuckPerms := false
	filename := ""
	for _, a := range args {
		if strings.EqualFold(a, "--replace") {
			replace = true
			continue
		}
		if filename == "" && !forceLuckPerms && (strings.EqualFold(a, "luckperms") || strings.EqualFold(a, "lp")) {
			forceLuckPerms = true
			continue
		}
		if filename == "" {
			filename = a
		}
	}
	if filename == "" {
		return sendImportUsage(src)
	}
	var (
		summary manager.ImportSummary
		err     error
	)
	if forceLuckPerms {
		summary, err = mgr.ImportLuckPermsFromFile(filename, replace, getActorName(src))
	} else {
		summary, err = mgr.ImportFromFile(filename, replace, getActorName(src))
	}
	if err != nil {
		return src.SendMessage(Msg(Prefix+"&cImport failed: %v&r", err))
	}
	formatTag := ""
	if summary.Format != "" && summary.Format != "stonyperms" {
		formatTag = "format=" + summary.Format + ", "
	}
	return src.SendMessage(Msg(Prefix+"&aImported &e%d&a groups, &e%d&a tracks, &e%d&a users &7(%sreplace=%v, rev=%d)&a.&r",
		summary.Groups, summary.Tracks, summary.Users, formatTag, summary.Replaced, summary.Revision))
}
