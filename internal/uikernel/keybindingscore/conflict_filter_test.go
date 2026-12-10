package keybindingscore_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
)

func sampleItems() []keybindingscore.Item {
	return []keybindingscore.Item{
		{
			ID: "nav.palette", Group: "nav", Title: "Command Palette",
			DefaultScope: "Always", Scope: "Always",
			Default:     keybindingscore.NewChord(keybindingscore.ModCtrl, "K"),
			Chord:       keybindingscore.NewChord(keybindingscore.ModCtrl, "K"),
			SearchTerms: []string{"命令面板"},
		},
		{
			ID: "editor.find", Group: "editor", Title: "Editor: Find",
			DefaultScope: "editorFocus", Scope: "editorFocus",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "F"),
			Chord:   keybindingscore.NewChord(keybindingscore.ModCtrl, "F"),
		},
		{
			ID: "terminal.find", Group: "terminal", Title: "Terminal: Find",
			DefaultScope: "terminalFocus", Scope: "terminalFocus",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "F"),
			Chord:   keybindingscore.NewChord(keybindingscore.ModCtrl, "F"),
		},
	}
}

func TestScopesCollideConflictsAndAddConfirmation(t *testing.T) {
	if !keybindingscore.IsGlobalScope("") || !keybindingscore.IsGlobalScope(" * ") ||
		!keybindingscore.IsGlobalScope("Always") || !keybindingscore.IsGlobalScope("GLOBAL") ||
		keybindingscore.IsGlobalScope("editorFocus") {
		t.Fatal("IsGlobalScope mismatch")
	}
	if !keybindingscore.ScopesCollide("Always", "editorFocus") ||
		!keybindingscore.ScopesCollide("editorFocus", "global") ||
		!keybindingscore.ScopesCollide("editorFocus", "EDITORFOCUS") ||
		keybindingscore.ScopesCollide("editorFocus", "terminalFocus") {
		t.Fatal("ScopesCollide mismatch")
	}
	if keybindingscore.NormalizeWhenJSON("Always") != "" || keybindingscore.NormalizeWhenJSON("  editorFocus ") != "editorFocus" {
		t.Fatal("NormalizeWhenJSON mismatch")
	}

	items := sampleItems()
	ctrlF := keybindingscore.NewChord(keybindingscore.ModCtrl, "F")
	if got := keybindingscore.FindConflicts(items, "", "Always", keybindingscore.Chord{}, nil); got != nil {
		t.Fatalf("zero chord should return nil conflicts: %+v", got)
	}
	hits := keybindingscore.FindConflicts(items, "", "Always", ctrlF, nil)
	if len(hits) != 2 || hits[0].ID != "editor.find" || hits[1].ID != "terminal.find" {
		t.Fatalf("global Ctrl+F conflicts = %+v", hits)
	}
	hits = keybindingscore.FindConflicts(items, "editor.find", "editorFocus", ctrlF, nil)
	if len(hits) != 0 {
		t.Fatalf("self-excluded non-overlapping conflicts = %+v", hits)
	}

	// FindNewScopeConflict detects newly introduced overlap only.
	itemAt := func(i int) (string, string, keybindingscore.Chord) {
		return items[i].ID, items[i].Scope, items[i].Chord
	}
	if idx := keybindingscore.FindNewScopeConflict(len(items), "editor.find", "editorFocus", "terminalFocus", ctrlF, nil, itemAt); idx != 2 {
		t.Fatalf("FindNewScopeConflict to terminalFocus = %d, want 2", idx)
	}
	if idx := keybindingscore.FindNewScopeConflict(len(items), "editor.find", "editorFocus", "diffFocus", ctrlF, nil, itemAt); idx != -1 {
		t.Fatalf("FindNewScopeConflict to diffFocus = %d, want -1", idx)
	}
	if idx := keybindingscore.FindNewScopeConflict(len(items), "editor.find", "editorFocus", "terminalFocus", keybindingscore.Chord{}, nil, itemAt); idx != -1 {
		t.Fatalf("FindNewScopeConflict zero chord = %d, want -1", idx)
	}

	// AddConfirmation coverage tracks exact scope, chord, and every conflict identity.
	var conf keybindingscore.AddConfirmation
	if ok, idx := conf.Covers("Always", ctrlF, nil); !ok || idx != -1 {
		t.Fatalf("empty conflicts Covers = (%v, %d)", ok, idx)
	}
	cfA := keybindingscore.ConflictIdentity{ID: "editor.find", Scope: "editorFocus"}
	cfB := keybindingscore.ConflictIdentity{ID: "terminal.find", Scope: "terminalFocus"}
	if ok, idx := conf.Covers("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA}); ok || idx != 0 {
		t.Fatalf("unconfirmed Covers = (%v, %d)", ok, idx)
	}
	conf.Record("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA})
	if ok, idx := conf.Covers("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA}); !ok || idx != -1 {
		t.Fatalf("exact confirmed Covers = (%v, %d)", ok, idx)
	}
	if ok, idx := conf.Covers("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA, cfB}); ok || idx != 1 {
		t.Fatalf("uncovered new conflict B = (%v, %d), want (false, 1)", ok, idx)
	}
	if ok, _ := conf.Covers("editorFocus", ctrlF, []keybindingscore.ConflictIdentity{cfA}); ok {
		t.Fatal("different scope should not be covered")
	}
	conf.Clear()
	if ok, _ := conf.Covers("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA}); ok {
		t.Fatal("Clear did not reset confirmation")
	}
	var nilConf *keybindingscore.AddConfirmation
	nilConf.Record("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA})
	nilConf.Clear()
	if ok, idx := nilConf.Covers("Always", ctrlF, []keybindingscore.ConflictIdentity{cfA}); ok || idx != 0 {
		t.Fatalf("nil confirmation Covers = (%v, %d)", ok, idx)
	}
}

func TestFilterGroupingSlotsAndDefaults(t *testing.T) {
	groups := []keybindingscore.Group{
		{ID: "nav", Title: "Navigation", SearchTerms: []string{"导航"}},
		{ID: "nav", Title: "Duplicate Ignored"},
		{ID: "editor", Title: "Editor", SearchTerms: []string{"编辑器"}},
	}
	scopes := []keybindingscore.ScopeOption{
		{ID: "Always", Label: "Always"},
		{ID: "editorFocus", Label: "Editor"},
	}
	if keybindingscore.EffectiveDefault("", "fb") != "fb" || keybindingscore.EffectiveDefault("x", "fb") != "x" {
		t.Fatal("EffectiveDefault mismatch")
	}
	if keybindingscore.EffectiveGroup("", groups) != "nav" || keybindingscore.EffectiveGroup("editor", groups) != "editor" || keybindingscore.EffectiveGroup("", nil) != "" {
		t.Fatal("EffectiveGroup mismatch")
	}
	if keybindingscore.EffectiveScope("", scopes) != "Always" || keybindingscore.EffectiveScope("editorFocus", scopes) != "editorFocus" || keybindingscore.EffectiveScope("", nil) != "" {
		t.Fatal("EffectiveScope mismatch")
	}

	// Row slot resolution isolates empty and duplicate IDs without colliding with real IDs.
	ids := []string{"", "__row_0", "dup", "dup"}
	slots, invalid := keybindingscore.ResolveRowSlots(len(ids), func(i int) string { return ids[i] })
	if !invalid[0] || slots[0] != (keybindingscore.RowSlotKey{FallbackIdx: 0}) ||
		invalid[1] || slots[1] != (keybindingscore.RowSlotKey{ID: "__row_0", FallbackIdx: -1}) ||
		invalid[2] || slots[2] != (keybindingscore.RowSlotKey{ID: "dup", FallbackIdx: -1}) ||
		!invalid[3] || slots[3] != (keybindingscore.RowSlotKey{FallbackIdx: 3}) {
		t.Fatalf("ResolveRowSlots = %+v invalid=%v", slots, invalid)
	}

	items := sampleItems()
	if !keybindingscore.MatchesQuery(items[0], "Navigation", []string{"导航"}, nil, "") {
		t.Fatal("empty query should match")
	}
	if !keybindingscore.MatchesQuery(items[0], "Navigation", []string{"导航"}, nil, "ctrl k") {
		t.Fatal("compact chord query should match")
	}
	if !keybindingscore.MatchesQuery(items[0], "Navigation", []string{"导航"}, nil, "命令面板") {
		t.Fatal("item search term should match")
	}
	if !keybindingscore.MatchesQuery(items[0], "Navigation", []string{"导航"}, nil, "导航") {
		t.Fatal("group search term should match")
	}
	if !keybindingscore.MatchesQuery(items[0], "Navigation", nil, []string{"⌘K"}, "⌘k") {
		t.Fatal("extra chord label should match")
	}
	unassigned := items[0]
	unassigned.Chord = keybindingscore.Chord{}
	if keybindingscore.MatchesQuery(unassigned, "Navigation", nil, nil, "zzzz") {
		t.Fatal("unrelated query matched")
	}

	var idx keybindingscore.GroupIndex
	order, groupMap, total := idx.GroupFiltered(groups, items, "")
	if total != 3 || !slices.Equal(order, []string{"nav", "editor", "terminal"}) || groupMap["nav"].Title != "Navigation" {
		t.Fatalf("GroupFiltered all: order=%v total=%d map=%+v", order, total, groupMap)
	}
	if !slices.Equal(idx.Indices("terminal"), []int{2}) {
		t.Fatalf("undeclared group terminal indices = %v", idx.Indices("terminal"))
	}
	// Second pass prunes stale undeclared groups and reuses buckets.
	order, _, total = idx.GroupFiltered(groups, items, "编辑器")
	if total != 1 || !slices.Equal(idx.Indices("editor"), []int{1}) || len(idx.Indices("terminal")) != 0 {
		t.Fatalf("GroupFiltered query: order=%v total=%d editor=%v terminal=%v", order, total, idx.Indices("editor"), idx.Indices("terminal"))
	}
	idx.Clear()
	if idx.Indices("editor") != nil {
		t.Fatal("Clear did not clear GroupIndex")
	}
	var nilIdx *keybindingscore.GroupIndex
	nilIdx.Clear()
	if nilIdx.Indices("editor") != nil {
		t.Fatal("nil GroupIndex returned non-nil")
	}
}

func TestOverridesExportAndResetLogic(t *testing.T) {
	items := []keybindingscore.Item{
		{
			ID: "unchanged", DefaultScope: "Always", Scope: "Always",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "A"),
			Chord:   keybindingscore.NewChord(keybindingscore.ModCtrl, "A"),
		},
		{
			ID: "editor.find", DefaultScope: "editorFocus", Scope: "terminalFocus",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "F"),
			Chord:   keybindingscore.Chord{},
		},
		{
			ID: "custom.unassigned", Custom: true, DefaultScope: "Always", Scope: "Always",
		},
		{
			ID: "custom.bound", Custom: true, DefaultScope: "editorFocus", Scope: "editorFocus",
			Chord: keybindingscore.NewChord(keybindingscore.ModCtrl, "M"),
		},
		{
			ID: "nav.palette", DefaultScope: "Always", Scope: "Always",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "K"),
			Chord:   keybindingscore.NewChord(keybindingscore.ModCtrl, "U"),
		},
	}

	if got := keybindingscore.ModifiedCount(items); got != 4 {
		t.Fatalf("ModifiedCount = %d, want 4", got)
	}

	raw := keybindingscore.FormatOverridesJSON(items)
	var entries []keybindingscore.JSONEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("unmarshal JSON failed: %v", err)
	}
	want := []keybindingscore.JSONEntry{
		{Command: "editor.find", Key: "-ctrl+f", When: "editorFocus"},
		{Command: "custom.bound", Key: "ctrl+m", When: "editorFocus"},
		{Command: "nav.palette", Key: "-ctrl+k", When: ""},
		{Command: "nav.palette", Key: "ctrl+u", When: ""},
	}
	if !slices.Equal(entries, want) {
		t.Fatalf("OverrideEntries = %+v\nwant            = %+v", entries, want)
	}

	// ResetItem rejects invalid index or custom items.
	if _, _, ok := keybindingscore.ResetItem(items, -1, true, nil); ok {
		t.Fatal("negative index reset succeeded")
	}
	if _, _, ok := keybindingscore.ResetItem(items, 3, true, nil); ok {
		t.Fatal("custom item reset succeeded")
	}

	// ResetItem respects replaceOnConflict when another item holds the default chord.
	conflictItems := []keybindingscore.Item{
		{
			ID: "a", DefaultScope: "Always", Scope: "Always",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "K"),
			Chord:   keybindingscore.Chord{},
		},
		{
			ID: "b", DefaultScope: "editorFocus", Scope: "editorFocus",
			Default: keybindingscore.NewChord(keybindingscore.ModCtrl, "F"),
			Chord:   keybindingscore.NewChord(keybindingscore.ModCtrl, "K"),
		},
	}
	if updated, cf, ok := keybindingscore.ResetItem(conflictItems, 0, false, nil); ok || updated != nil || cf == nil || cf.ID != "b" {
		t.Fatalf("non-replacing reset = (%+v, %+v, %v), want conflict with b", updated, cf, ok)
	}
	updated, cf, ok := keybindingscore.ResetItem(conflictItems, 0, true, nil)
	if !ok || cf != nil || !updated[0].Chord.Equal(conflictItems[0].Default) || !updated[1].Chord.IsZero() {
		t.Fatalf("replacing reset = (%+v, %+v, %v)", updated, cf, ok)
	}
	// Original slice was not mutated.
	if conflictItems[1].Chord.IsZero() {
		t.Fatal("ResetItem mutated caller slice")
	}

	// ResetAll removes custom items and restores built-in chord & scope.
	if keybindingscore.ResetAll(nil) != nil {
		t.Fatal("ResetAll(nil) should return nil")
	}
	reset := keybindingscore.ResetAll(items)
	if len(reset) != 3 || keybindingscore.ModifiedCount(reset) != 0 {
		t.Fatalf("ResetAll = %+v (modified=%d)", reset, keybindingscore.ModifiedCount(reset))
	}
	if reset[1].Scope != "editorFocus" || !reset[1].Chord.Equal(reset[1].Default) {
		t.Fatalf("ResetAll did not restore editor.find: %+v", reset[1])
	}
}
