package model

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTempModifiersAndMetaEntries(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	u := NewUser(uuid.New(), "ModTester")

	// Accumulate temporary nodes
	n1 := Node{Key: "gate.fly", Value: true, Expiry: now.Add(1 * time.Hour).Unix()}
	if _, err := u.AddNodeWithModifier(n1, TempModifierAccumulate, now); err != nil {
		t.Fatalf("first AddNodeWithModifier: %v", err)
	}
	n2 := Node{Key: "gate.fly", Value: true, Expiry: now.Add(2 * time.Hour).Unix()}
	got, err := u.AddNodeWithModifier(n2, TempModifierAccumulate, now)
	if err != nil {
		t.Fatalf("accumulate AddNodeWithModifier: %v", err)
	}
	wantExp := now.Add(3 * time.Hour).Unix()
	if got.Expiry != wantExp {
		t.Fatalf("accumulated expiry = %d, want %d", got.Expiry, wantExp)
	}

	// Deny rejects active duplicate
	n3 := Node{Key: "gate.fly", Value: true, Expiry: now.Add(30 * time.Minute).Unix()}
	if _, err := u.AddNodeWithModifier(n3, TempModifierDeny, now); err != ErrTempEntryExists {
		t.Fatalf("expected ErrTempEntryExists for deny, got %v", err)
	}

	// Replace keeps longest remaining expiry
	n4 := Node{Key: "gate.fly", Value: true, Expiry: now.Add(30 * time.Minute).Unix()}
	rep, err := u.AddNodeWithModifier(n4, TempModifierReplace, now)
	if err != nil {
		t.Fatalf("replace failed: %v", err)
	}
	if rep.Expiry != wantExp {
		t.Fatalf("replace should keep longest expiry %d, got %d", wantExp, rep.Expiry)
	}

	// Contextual + temporary meta entries do not leak into global static Meta map
	if _, err := u.SetMetaEntry(MetaEntry{
		Key:      "homes",
		Value:    "7",
		Contexts: map[string]string{"server": "survival"},
		Expiry:   now.Add(1 * time.Hour).Unix(),
	}, TempModifierReplace, now); err != nil {
		t.Fatalf("SetMetaEntry failed: %v", err)
	}
	if _, exists := u.Meta["homes"]; exists {
		t.Fatalf("contextual/temp meta entry leaked into global Meta map")
	}
	if len(u.MetaEntries) != 1 {
		t.Fatalf("expected 1 MetaEntry, got %d", len(u.MetaEntries))
	}

	// CleanExpired removes expired entries
	if cleaned := u.CleanExpired(now.Add(4 * time.Hour)); cleaned != 2 {
		t.Fatalf("expected 2 expired items cleaned (node + metaEntry), got %d", cleaned)
	}
}

func TestShorthandAndRegexMatching(t *testing.T) {
	if exp := ExpandShorthand("essentials.(home|sethome)"); len(exp) != 2 || exp[0] != "essentials.home" || exp[1] != "essentials.sethome" {
		t.Fatalf("unexpected pipe expansion: %v", exp)
	}
	if exp := ExpandShorthand("essentials.sethome.multiple.{1-4}"); len(exp) != 4 || exp[3] != "essentials.sethome.multiple.4" {
		t.Fatalf("unexpected range expansion: %v", exp)
	}
	if exp := ExpandShorthand("homes.{9223372036854775805-9223372036854775807}"); len(exp) != 3 || exp[2] != "homes.9223372036854775807" {
		t.Fatalf("unexpected max-int64 range expansion: %v", exp)
	}
	if exp := ExpandShorthand("homes.{0-2147483647}"); len(exp) != maxShorthandExpansions || exp[0] != "homes.0" || exp[127] != "homes.127" {
		t.Fatalf("unexpected capped huge range expansion len=%d", len(exp))
	}
	if !NewNode("essentials.{warp,tpa}.*", true).MatchesPermission("essentials.warp.spawn") {
		t.Fatal("expected shorthand wildcard match for essentials.warp.spawn")
	}
	if NewNode("essentials.{warp,tpa}", true).MatchesPermission("essentials.home") {
		t.Fatal("unexpected match for essentials.home")
	}
	reNode := Node{Key: "r=essentials\\.sethome\\.\\d+", Value: true}
	if !reNode.MatchesPermission("essentials.sethome.12") {
		t.Fatal("expected regex match for essentials.sethome.12")
	}
	if reNode.MatchesPermission("essentials.sethome.abc") {
		t.Fatal("unexpected regex match for non-digits")
	}
}

func TestRegexPermissionKeyCasePreserved(t *testing.T) {
	if got := NormalizePermissionKey("  Some.Perm  "); got != "some.perm" {
		t.Fatalf("normal key = %q, want lowercased", got)
	}
	if got := NormalizePermissionKey(`r=^foo\D+$`); got != `r=^foo\D+$` {
		t.Fatalf("regex key = %q, want exact pattern case preserved", got)
	}
	n := NewNode(`r=^foo\D+$`, true)
	if n.Key != `r=^foo\D+$` {
		t.Fatalf("NewNode key = %q", n.Key)
	}
	if !n.MatchesPermission("fooABC") {
		t.Fatal("expected preserved \\D regex class to match fooABC")
	}
	if n.MatchesPermission("foo123") {
		t.Fatal("regex key was lowercased; \\D became \\d and matched foo123")
	}

	u := NewUser(uuid.New(), "RegexUser")
	if _, err := u.AddNodeWithModifier(Node{Key: `r=^foo\S+$`, Value: true}, TempModifierReplace, time.Now()); err != nil {
		t.Fatalf("AddNodeWithModifier: %v", err)
	}
	if len(u.Nodes) != 1 || u.Nodes[0].Key != `r=^foo\S+$` {
		t.Fatalf("stored regex node key = %+v", u.Nodes)
	}
	if !u.RemoveNode(`r=^foo\S+$`, nil) {
		t.Fatal("RemoveNode did not match preserved r= regex key")
	}
}

func TestOfflinePlayerUUIDVanillaDerivation(t *testing.T) {
	cases := map[string]string{
		"Steve": "5627dd98-e6be-3c21-b8a8-e92344183641",
		"Notch": "b50ad385-829d-3141-a216-7e7d7539ba7f",
		"Alex":  "36532b5e-c442-3dbb-a24c-c7e55d0f979a",
	}
	for name, want := range cases {
		if got := OfflinePlayerUUID(name).String(); got != want {
			t.Fatalf("OfflinePlayerUUID(%q) = %s, want %s", name, got, want)
		}
	}
}

func TestRegexCacheEvictsOldEntriesAtCapacity(t *testing.T) {
	// Fill the bounded cache past capacity with unique patterns.
	for i := 0; i < maxCompiledRegexCache+64; i++ {
		pat := fmt.Sprintf(`^cache\.evict\.%d$`, i)
		if ok, _, _ := EvaluateNodeMatch("r="+pat, fmt.Sprintf("cache.evict.%d", i)); !ok {
			t.Fatalf("pattern %q did not match its target", pat)
		}
	}
	fresh := `^cache\.evict\.after\.capacity$`
	if ok, _, _ := EvaluateNodeMatch("r="+fresh, "cache.evict.after.capacity"); !ok {
		t.Fatalf("fresh pattern %q did not match after cache saturation", fresh)
	}
	if _, cached := compiledRegexCache.Load(fresh); !cached {
		t.Fatal("regex cache stopped caching new patterns after reaching capacity")
	}
	compiledRegexCache.mu.Lock()
	size := len(compiledRegexCache.entries)
	compiledRegexCache.mu.Unlock()
	if size > maxCompiledRegexCache {
		t.Fatalf("regex cache size = %d, exceeds cap %d", size, maxCompiledRegexCache)
	}
}

func TestRegexCacheAndDeepCloneContextIsolation(t *testing.T) {
	pat := `^essentials\.(fly|back)$`
	ok, exact, score := EvaluateNodeMatch("r="+pat, "essentials.fly")
	if !ok || exact || score != len(pat) {
		t.Fatalf("expected regex match (ok=%v exact=%v score=%d)", ok, exact, score)
	}
	if _, cached := compiledRegexCache.Load(pat); !cached {
		t.Fatal("expected compiled regex to be cached after first evaluation")
	}
	if ok2, _, _ := EvaluateNodeMatch("r="+pat, "essentials.home"); ok2 {
		t.Fatal("did not expect essentials.home to match fly|back regex")
	}

	g := NewGroup("vip", 20)
	g.AddParent(Inheritance{Group: "default", Contexts: map[string]string{"server": "lobby"}})
	g.AddNode(Node{Key: "gate.command.ping", Value: true, Contexts: map[string]string{"server": "lobby"}})
	g.AddPrefix(PriorityMeta{Priority: 10, Value: "[VIP] ", Contexts: map[string]string{"server": "lobby"}})
	g.AddSuffix(PriorityMeta{Priority: 10, Value: " [L]", Contexts: map[string]string{"server": "lobby"}})

	gc := g.Clone("vip2")
	gc.Parents[0].Contexts["server"] = "survival"
	gc.Nodes[0].Contexts["server"] = "survival"
	gc.Prefixes[0].Contexts["server"] = "survival"
	gc.Suffixes[0].Contexts["server"] = "survival"

	if g.Parents[0].Contexts["server"] != "lobby" ||
		g.Nodes[0].Contexts["server"] != "lobby" ||
		g.Prefixes[0].Contexts["server"] != "lobby" ||
		g.Suffixes[0].Contexts["server"] != "lobby" {
		t.Fatal("Group.Clone mutated context maps on original group")
	}

	u := NewUser(uuid.New(), "Src")
	u.AddParent(Inheritance{Group: "vip", Contexts: map[string]string{"server": "hub"}})
	u.AddNode(Node{Key: "test.perm", Value: true, Contexts: map[string]string{"server": "hub"}})
	u.AddPrefix(PriorityMeta{Priority: 5, Value: "[A] ", Contexts: map[string]string{"server": "hub"}})
	u.AddSuffix(PriorityMeta{Priority: 5, Value: " [B]", Contexts: map[string]string{"server": "hub"}})

	uc := u.Clone(uuid.New(), "Dst")
	uc.Parents[0].Contexts["server"] = "creative"
	uc.Nodes[0].Contexts["server"] = "creative"
	uc.Prefixes[0].Contexts["server"] = "creative"
	uc.Suffixes[0].Contexts["server"] = "creative"

	if u.Parents[0].Contexts["server"] != "hub" ||
		u.Nodes[0].Contexts["server"] != "hub" ||
		u.Prefixes[0].Contexts["server"] != "hub" ||
		u.Suffixes[0].Contexts["server"] != "hub" {
		t.Fatal("User.Clone mutated context maps on original user")
	}
}

func TestMetaDualityCaseVariantsAndTempPermanentProtection(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	u := NewUser(uuid.New(), "MetaCase")

	// 1. Writing permanent global meta with different casing removes old case-variant key in Meta.
	if _, err := u.SetMetaEntry(MetaEntry{Key: "Theme", Value: "dark"}, TempModifierReplace, now); err != nil {
		t.Fatalf("first SetMetaEntry: %v", err)
	}
	if _, err := u.SetMetaEntry(MetaEntry{Key: "theme", Value: "light"}, TempModifierReplace, now); err != nil {
		t.Fatalf("second SetMetaEntry: %v", err)
	}
	if _, dup := u.Meta["Theme"]; dup {
		t.Fatalf("stale case-variant key 'Theme' remained in Meta: %+v", u.Meta)
	}
	if u.Meta["theme"] != "light" {
		t.Fatalf("Meta[theme] = %q, want light", u.Meta["theme"])
	}

	// 2. Temp global write hitting active permanent global entry keeps expiry == 0 and syncs Meta.
	res, err := u.SetMetaEntry(MetaEntry{Key: "THEME", Value: "solarized", Expiry: now.Add(time.Hour).Unix()}, TempModifierReplace, now)
	if err != nil {
		t.Fatalf("temp overwrite permanent SetMetaEntry: %v", err)
	}
	if res.Expiry != 0 {
		t.Fatalf("expected permanent expiry 0 preserved, got %d", res.Expiry)
	}
	if len(u.Meta) != 1 || u.Meta["THEME"] != "solarized" {
		t.Fatalf("expected Meta synced with stored value and old casing removed, got %+v", u.Meta)
	}

	// 3. Unsetting a meta key removes ALL case-variant keys from Meta.
	u.Meta["Theme"] = "dup1"
	u.Meta["theme"] = "dup2"
	if !u.UnsetMetaEntry("tHeMe", nil, false) {
		t.Fatal("expected UnsetMetaEntry to return true")
	}
	if len(u.Meta) != 0 {
		t.Fatalf("expected all case-variant keys removed from Meta, got %+v", u.Meta)
	}
	if len(u.MetaEntries) != 0 {
		t.Fatalf("expected MetaEntries cleared, got %+v", u.MetaEntries)
	}
}
