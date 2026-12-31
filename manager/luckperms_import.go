package manager

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
)

const maxExpandedLuckPermsContexts = 64

type luckPermsExportDoc struct {
	Metadata json.RawMessage           `json:"metadata"`
	Groups   map[string]luckPermsGroup `json:"groups"`
	Tracks   map[string]luckPermsTrack `json:"tracks"`
	Users    map[string]luckPermsUser  `json:"users"`
}

type luckPermsGroup struct {
	Nodes []luckPermsNode `json:"nodes"`
}

type luckPermsTrack struct {
	Groups []string `json:"groups"`
}

type luckPermsUser struct {
	Username     string          `json:"username"`
	PrimaryGroup string          `json:"primaryGroup"`
	Nodes        []luckPermsNode `json:"nodes"`
}

type luckPermsNode struct {
	Type       string                     `json:"type"`
	Key        string                     `json:"key"`
	Permission string                     `json:"permission"` // legacy v4 fallback
	Value      *bool                      `json:"value"`
	Expiry     int64                      `json:"expiry"`
	Context    map[string]json.RawMessage `json:"context"`
	Contexts   map[string]json.RawMessage `json:"contexts"` // tolerant alias
}

// IsLuckPermsExportData reports whether raw JSON bytes look like a LuckPerms `/lp export`
// document (where groups/tracks/users are JSON objects rather than StonyPerms arrays).
func IsLuckPermsExportData(data []byte) bool {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil || len(top) == 0 {
		return false
	}
	if sv, ok := top["schemaVersion"]; ok {
		var v int
		if json.Unmarshal(sv, &v) == nil && v > 0 {
			return false
		}
	}
	for _, field := range []string{"groups", "tracks", "users"} {
		raw, ok := top[field]
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(string(raw))
		if strings.HasPrefix(trimmed, "{") {
			return true
		}
		if strings.HasPrefix(trimmed, "[") {
			return false
		}
	}
	_, hasMeta := top["metadata"]
	return hasMeta
}

// ConvertLuckPermsExport parses a LuckPerms v5 (or legacy v4) JSON export into a canonical
// StonyPerms ExportBundle.
func ConvertLuckPermsExport(data []byte) (*ExportBundle, error) {
	if !IsLuckPermsExportData(data) {
		return nil, errors.New("input is not a LuckPerms export JSON document")
	}

	var doc luckPermsExportDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid LuckPerms export JSON: %w", err)
	}

	bundle := &ExportBundle{
		SchemaVersion: exportSchemaVersion,
		ExportedAt:    time.Now().UTC().Unix(),
		ExportedBy:    "luckperms-import",
		Groups:        make([]*model.Group, 0, len(doc.Groups)),
		Tracks:        make([]*model.Track, 0, len(doc.Tracks)),
		Users:         make([]*model.User, 0, len(doc.Users)),
	}

	groupNames := make([]string, 0, len(doc.Groups))
	for name := range doc.Groups {
		groupNames = append(groupNames, name)
	}
	sort.Strings(groupNames)
	for _, rawName := range groupNames {
		cleanName := strings.ToLower(strings.TrimSpace(rawName))
		if cleanName == "" {
			continue
		}
		g := model.NewGroup(cleanName, 0)
		hasWeight := false
		for _, n := range doc.Groups[rawName].Nodes {
			applyLuckPermsNodeToGroup(g, n, &hasWeight)
		}
		bundle.Groups = append(bundle.Groups, g)
	}

	trackNames := make([]string, 0, len(doc.Tracks))
	for name := range doc.Tracks {
		trackNames = append(trackNames, name)
	}
	sort.Strings(trackNames)
	for _, rawName := range trackNames {
		cleanName := strings.ToLower(strings.TrimSpace(rawName))
		if cleanName == "" {
			continue
		}
		tr := model.NewTrack(cleanName)
		for _, gn := range doc.Tracks[rawName].Groups {
			cleanGroup := strings.ToLower(strings.TrimSpace(gn))
			if cleanGroup != "" {
				tr.Append(cleanGroup)
			}
		}
		bundle.Tracks = append(bundle.Tracks, tr)
	}

	userIDs := make([]string, 0, len(doc.Users))
	for id := range doc.Users {
		userIDs = append(userIDs, id)
	}
	sort.Strings(userIDs)
	for _, rawID := range userIDs {
		parsedID, err := uuid.Parse(strings.TrimSpace(rawID))
		if err != nil || parsedID == uuid.Nil {
			continue
		}
		lpUser := doc.Users[rawID]
		u := model.NewUser(parsedID, strings.TrimSpace(lpUser.Username))
		// Leave omitted primaryGroup empty so the caller fills in the configured defaultGroup.
		u.PrimaryGroup = strings.ToLower(strings.TrimSpace(lpUser.PrimaryGroup))
		for _, n := range lpUser.Nodes {
			applyLuckPermsNodeToUser(u, n)
		}
		bundle.Users = append(bundle.Users, u)
	}

	return bundle, nil
}

func normalizeLuckPermsRegexKey(key string) string {
	trimmed := strings.TrimSpace(key)
	if strings.HasPrefix(strings.ToLower(trimmed), "r=") {
		return "r=" + strings.TrimSpace(trimmed[2:])
	}
	return "r=" + trimmed
}

func applyLuckPermsNodeToGroup(g *model.Group, n luckPermsNode, hasWeight *bool) {
	key := n.Key
	if strings.TrimSpace(key) == "" {
		key = n.Permission
	}
	if strings.TrimSpace(key) == "" {
		return
	}
	val := true
	if n.Value != nil {
		val = *n.Value
	}
	kind := classifyLuckPermsNode(n.Type, key)
	rawCtx := n.Context
	if len(rawCtx) == 0 {
		rawCtx = n.Contexts
	}
	ctxSets := expandLuckPermsContexts(rawCtx)

	switch kind {
	case "weight":
		if !val {
			return
		}
		parts := splitLuckPermsKey(key, 2)
		if len(parts) == 2 {
			if w, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
				if !*hasWeight || w > g.Weight {
					g.Weight = w
					*hasWeight = true
				}
			}
		}
	case "display_name":
		if !val {
			return
		}
		parts := splitLuckPermsKey(key, 2)
		if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
			g.DisplayName = parts[1]
		}
	case "inheritance":
		if !val {
			return
		}
		parts := splitLuckPermsKey(key, 2)
		if len(parts) == 2 {
			parent := strings.ToLower(strings.TrimSpace(parts[1]))
			if parent != "" && parent != g.Name {
				for _, ctx := range ctxSets {
					g.Parents = append(g.Parents, model.Inheritance{
						Group:    parent,
						Expiry:   n.Expiry,
						Contexts: ctx,
					})
				}
			}
		}
	case "prefix":
		if !val {
			return
		}
		if prio, text, ok := parseLuckPermsAffixKey(key); ok {
			for _, ctx := range ctxSets {
				g.Prefixes = append(g.Prefixes, model.PriorityMeta{
					Priority: prio,
					Value:    text,
					Expiry:   n.Expiry,
					Contexts: ctx,
				})
			}
		}
	case "suffix":
		if !val {
			return
		}
		if prio, text, ok := parseLuckPermsAffixKey(key); ok {
			for _, ctx := range ctxSets {
				g.Suffixes = append(g.Suffixes, model.PriorityMeta{
					Priority: prio,
					Value:    text,
					Expiry:   n.Expiry,
					Contexts: ctx,
				})
			}
		}
	case "meta":
		if !val {
			return
		}
		if mk, mv, ok := parseLuckPermsMetaKey(key); ok {
			for _, ctx := range ctxSets {
				if len(ctx) == 0 && n.Expiry <= 0 {
					if g.Meta == nil {
						g.Meta = make(map[string]string)
					}
					g.Meta[mk] = mv
				} else {
					g.MetaEntries = append(g.MetaEntries, model.MetaEntry{
						Key:      mk,
						Value:    mv,
						Expiry:   n.Expiry,
						Contexts: ctx,
					})
				}
			}
		}
	case "regex_permission":
		rk := normalizeLuckPermsRegexKey(key)
		for _, ctx := range ctxSets {
			g.Nodes = append(g.Nodes, model.Node{
				Key:      rk,
				Value:    val,
				Expiry:   n.Expiry,
				Contexts: ctx,
			})
		}
	default:
		lowerKey := strings.ToLower(strings.TrimSpace(key))
		for _, ctx := range ctxSets {
			g.Nodes = append(g.Nodes, model.Node{
				Key:      lowerKey,
				Value:    val,
				Expiry:   n.Expiry,
				Contexts: ctx,
			})
		}
	}
}

func applyLuckPermsNodeToUser(u *model.User, n luckPermsNode) {
	key := n.Key
	if strings.TrimSpace(key) == "" {
		key = n.Permission
	}
	if strings.TrimSpace(key) == "" {
		return
	}
	val := true
	if n.Value != nil {
		val = *n.Value
	}
	kind := classifyLuckPermsNode(n.Type, key)
	rawCtx := n.Context
	if len(rawCtx) == 0 {
		rawCtx = n.Contexts
	}
	ctxSets := expandLuckPermsContexts(rawCtx)

	switch kind {
	case "weight", "display_name":
		// Group-only metadata in LuckPerms; ignored on users.
	case "inheritance":
		if !val {
			return
		}
		parts := splitLuckPermsKey(key, 2)
		if len(parts) == 2 {
			parent := strings.ToLower(strings.TrimSpace(parts[1]))
			if parent != "" {
				for _, ctx := range ctxSets {
					u.Parents = append(u.Parents, model.Inheritance{
						Group:    parent,
						Expiry:   n.Expiry,
						Contexts: ctx,
					})
				}
			}
		}
	case "prefix":
		if !val {
			return
		}
		if prio, text, ok := parseLuckPermsAffixKey(key); ok {
			for _, ctx := range ctxSets {
				u.Prefixes = append(u.Prefixes, model.PriorityMeta{
					Priority: prio,
					Value:    text,
					Expiry:   n.Expiry,
					Contexts: ctx,
				})
			}
		}
	case "suffix":
		if !val {
			return
		}
		if prio, text, ok := parseLuckPermsAffixKey(key); ok {
			for _, ctx := range ctxSets {
				u.Suffixes = append(u.Suffixes, model.PriorityMeta{
					Priority: prio,
					Value:    text,
					Expiry:   n.Expiry,
					Contexts: ctx,
				})
			}
		}
	case "meta":
		if !val {
			return
		}
		if mk, mv, ok := parseLuckPermsMetaKey(key); ok {
			for _, ctx := range ctxSets {
				if len(ctx) == 0 && n.Expiry <= 0 {
					if u.Meta == nil {
						u.Meta = make(map[string]string)
					}
					u.Meta[mk] = mv
				} else {
					u.MetaEntries = append(u.MetaEntries, model.MetaEntry{
						Key:      mk,
						Value:    mv,
						Expiry:   n.Expiry,
						Contexts: ctx,
					})
				}
			}
		}
	case "regex_permission":
		rk := normalizeLuckPermsRegexKey(key)
		for _, ctx := range ctxSets {
			u.Nodes = append(u.Nodes, model.Node{
				Key:      rk,
				Value:    val,
				Expiry:   n.Expiry,
				Contexts: ctx,
			})
		}
	default:
		lowerKey := strings.ToLower(strings.TrimSpace(key))
		for _, ctx := range ctxSets {
			u.Nodes = append(u.Nodes, model.Node{
				Key:      lowerKey,
				Value:    val,
				Expiry:   n.Expiry,
				Contexts: ctx,
			})
		}
	}
}

func classifyLuckPermsNode(rawType, key string) string {
	t := strings.ToLower(strings.TrimSpace(rawType))
	switch t {
	case "weight", "display_name", "displayname", "inheritance", "prefix", "suffix", "meta", "regex_permission", "permission":
		if t == "displayname" {
			return "display_name"
		}
		return t
	}
	lower := strings.ToLower(key)
	switch {
	case strings.HasPrefix(lower, "weight."):
		return "weight"
	case strings.HasPrefix(lower, "displayname."):
		return "display_name"
	case strings.HasPrefix(lower, "group."):
		return "inheritance"
	case strings.HasPrefix(lower, "prefix."):
		return "prefix"
	case strings.HasPrefix(lower, "suffix."):
		return "suffix"
	case strings.HasPrefix(lower, "meta."):
		return "meta"
	case strings.HasPrefix(lower, "r="):
		return "regex_permission"
	default:
		return "permission"
	}
}

func parseLuckPermsAffixKey(key string) (int, string, bool) {
	parts := splitLuckPermsKey(key, 3)
	if len(parts) < 3 {
		return 0, "", false
	}
	prio, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, "", false
	}
	return prio, parts[2], true
}

func parseLuckPermsMetaKey(key string) (string, string, bool) {
	parts := splitLuckPermsKey(key, 3)
	if len(parts) < 3 {
		return "", "", false
	}
	mk := strings.TrimSpace(parts[1])
	if mk == "" {
		return "", "", false
	}
	return mk, parts[2], true
}

// splitLuckPermsKey splits a LuckPerms node key on unescaped '.' into at most maxParts
// segments, unescaping '\.' and '\\' in each segment.
func splitLuckPermsKey(s string, maxParts int) []string {
	if maxParts <= 1 {
		return []string{unescapeLuckPermsSegment(s)}
	}
	out := make([]string, 0, maxParts)
	var buf strings.Builder
	escaped := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			buf.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '.' && len(out) < maxParts-1 {
			out = append(out, buf.String())
			buf.Reset()
			continue
		}
		buf.WriteByte(ch)
	}
	if escaped {
		buf.WriteByte('\\')
	}
	out = append(out, buf.String())
	return out
}

func unescapeLuckPermsSegment(s string) string {
	var buf strings.Builder
	escaped := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			buf.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		buf.WriteByte(ch)
	}
	if escaped {
		buf.WriteByte('\\')
	}
	return buf.String()
}

// expandLuckPermsContexts converts LuckPerms context maps (whose values can be a single
// string or an array of strings) into one or more canonical StonyPerms context maps.
func expandLuckPermsContexts(raw map[string]json.RawMessage) []map[string]string {
	if len(raw) == 0 {
		return []map[string]string{nil}
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	combos := []map[string]string{{}}
	for _, rawKey := range keys {
		ck := strings.ToLower(strings.TrimSpace(rawKey))
		if ck == "" {
			continue
		}
		vals := parseLuckPermsContextValues(raw[rawKey])
		if len(vals) == 0 {
			continue
		}
		next := make([]map[string]string, 0, len(combos)*len(vals))
		for _, base := range combos {
			for _, v := range vals {
				if len(next) >= maxExpandedLuckPermsContexts {
					break
				}
				cp := make(map[string]string, len(base)+1)
				for bk, bv := range base {
					cp[bk] = bv
				}
				cp[ck] = v
				next = append(next, cp)
			}
			if len(next) >= maxExpandedLuckPermsContexts {
				break
			}
		}
		if len(next) > 0 {
			combos = next
		}
	}
	if len(combos) == 1 && len(combos[0]) == 0 {
		return []map[string]string{nil}
	}
	return combos
}

func parseLuckPermsContextValues(raw json.RawMessage) []string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var single string
	if json.Unmarshal(raw, &single) == nil {
		if s := strings.TrimSpace(single); s != "" {
			return []string{s}
		}
		return nil
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		out := make([]string, 0, len(many))
		for _, item := range many {
			if s := strings.TrimSpace(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
