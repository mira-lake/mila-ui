package keybindingscore_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

func sampleItems() []keybindingscore.Item {
	return []keybindingscore.Item{
		{
			ID: "nav.palette", Group: "nav", Title: "Command Palette",
			DefaultScope: "Always", Scope: "Always",
			Default:     shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyK),
			Chord:       shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyK),
			SearchTerms: []string{"命令面板"},
		},
		{
			ID: "editor.find", Group: "editor", Title: "Editor: Find",
			DefaultScope: "editorFocus", Scope: "editorFocus",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyF),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyF),
		},
		{
			ID: "terminal.find", Group: "terminal", Title: "Terminal: Find",
			DefaultScope: "terminalFocus", Scope: "terminalFocus",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyF),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyF),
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
	ctrlF := shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyF)
	if got := keybindingscore.FindConflicts(items, "", "Always", shortcutcore.Chord{}, nil); got != nil {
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
	itemAt := func(i int) (string, string, shortcutcore.Chord) {
		return items[i].ID, items[i].Scope, items[i].Chord
	}
	if idx := keybindingscore.FindNewScopeConflict(len(items), "editor.find", "editorFocus", "terminalFocus", ctrlF, nil, itemAt); idx != 2 {
		t.Fatalf("FindNewScopeConflict to terminalFocus = %d, want 2", idx)
	}
	if idx := keybindingscore.FindNewScopeConflict(len(items), "editor.find", "editorFocus", "diffFocus", ctrlF, nil, itemAt); idx != -1 {
		t.Fatalf("FindNewScopeConflict to diffFocus = %d, want -1", idx)
	}
	if idx := keybindingscore.FindNewScopeConflict(len(items), "editor.find", "editorFocus", "terminalFocus", shortcutcore.Chord{}, nil, itemAt); idx != -1 {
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
	if keybindingscore.EffectiveDefault("", "fb") != "fb" || keybindingscore.EffectiveDefault("x", "fb") != "x" {
		t.Fatal("EffectiveDefault mismatch")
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
	unassigned.Chord = shortcutcore.Chord{}
	if keybindingscore.MatchesQuery(unassigned, "Navigation", nil, nil, "zzzz") {
		t.Fatal("unrelated query matched")
	}

	groupAt := func(i int) (string, string, []string) {
		return groups[i].ID, groups[i].Title, groups[i].SearchTerms
	}
	runFilter := func(idx *keybindingscore.GroupIndex, query string) ([]string, map[string]int, int) {
		q, compactQ := keybindingscore.NormalizeQuery(query)
		return idx.GroupFiltered(
			len(groups),
			groupAt,
			len(items),
			func(i int) string { return items[i].Group },
			func(i int, groupTitle string, groupTerms []string) bool {
				it := items[i]
				var labels [1]string
				chordLabels := labels[:0]
				if s := it.Chord.String(shortcutcore.HostEnv{}); s != "" {
					chordLabels = append(chordLabels, s)
				}
				return keybindingscore.MatchesQueryNormalized(it.ID, it.Scope, it.Title, groupTitle, it.SearchTerms, groupTerms, chordLabels, q, compactQ)
			},
		)
	}

	var idx keybindingscore.GroupIndex
	order, groupIndex, total := runFilter(&idx, "")
	if total != 3 || !slices.Equal(order, []string{"nav", "editor", "terminal"}) || groups[groupIndex["nav"]].Title != "Navigation" {
		t.Fatalf("GroupFiltered all: order=%v total=%d index=%+v", order, total, groupIndex)
	}
	if !slices.Equal(idx.Indices("terminal"), []int{2}) {
		t.Fatalf("undeclared group terminal indices = %v", idx.Indices("terminal"))
	}
	// Second pass prunes stale undeclared groups and reuses buckets.
	order, _, total = runFilter(&idx, "编辑器")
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

func TestOverridesExportJSON(t *testing.T) {
	if got := keybindingscore.FormatOverridesJSON(nil); got != "[]" {
		t.Fatalf("FormatOverridesJSON(nil) = %q, want []", got)
	}

	items := []keybindingscore.Item{
		{
			ID: "unchanged", DefaultScope: "Always", Scope: "Always",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyA),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyA),
		},
		{
			ID: "editor.find", DefaultScope: "editorFocus", Scope: "terminalFocus",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyF),
			Chord:   shortcutcore.Chord{},
		},
		{
			ID: "custom.unassigned", Custom: true, DefaultScope: "Always", Scope: "Always",
		},
		{
			ID: "custom.\"bound\"\\\n\t<&>", Custom: true, DefaultScope: "editor\u2028Focus", Scope: "editor\u2028Focus",
			Chord: shortcutcore.NewChord(shortcutcore.ModCtrl|shortcutcore.ModShift, shortcutcore.KeyM),
		},
		{
			ID: "nav.palette", DefaultScope: "Always", Scope: "Always",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyK),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyU),
		},
	}

	if got := keybindingscore.ModifiedCount(items); got != 4 {
		t.Fatalf("ModifiedCount = %d, want 4", got)
	}

	raw := keybindingscore.FormatOverridesJSON(items)
	var entries []keybindingscore.JSONEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("unmarshal JSON failed: %v\nraw:\n%s", err, raw)
	}
	want := []keybindingscore.JSONEntry{
		{Command: "editor.find", Key: "-ctrl+f", When: "editorFocus"},
		{Command: "custom.\"bound\"\\\n\t<&>", Key: "ctrl+shift+m", When: "editor\u2028Focus"},
		{Command: "nav.palette", Key: "-ctrl+k", When: ""},
		{Command: "nav.palette", Key: "ctrl+u", When: ""},
	}
	if !slices.Equal(entries, want) {
		t.Fatalf("OverrideEntries = %+v\nwant            = %+v", entries, want)
	}
	stdlibJSON, err := json.MarshalIndent(want, "", "  ")
	if err != nil {
		t.Fatalf("json.MarshalIndent: %v", err)
	}
	if raw != string(stdlibJSON) {
		t.Fatalf("FormatOverridesJSON output differs from encoding/json:\ngot:\n%s\nwant:\n%s", raw, string(stdlibJSON))
	}

	// Verify control characters (\b, \f, \t, \n, \r), HTML chars, and U+2028/U+2029 match encoding/json byte-for-byte.
	tricky := []keybindingscore.Item{{
		ID:      "cmd.\b\f\t\n\r\"\\<>&\u2028\u2029",
		Custom:  true,
		Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyK),
		Scope:   "scope\b\f",
		Default: shortcutcore.Chord{},
	}}
	gotTricky := keybindingscore.FormatOverridesJSON(tricky)
	wantTricky, err := json.MarshalIndent(keybindingscore.OverrideEntriesFunc(len(tricky), func(i int) (string, bool, shortcutcore.Chord, shortcutcore.Chord, string, string) {
		it := tricky[i]
		return it.ID, it.Custom, it.Default, it.Chord, it.DefaultScope, it.Scope
	}), "", "  ")
	if err != nil {
		t.Fatalf("json.MarshalIndent tricky: %v", err)
	}
	if gotTricky != string(wantTricky) {
		t.Fatalf("FormatOverridesJSON tricky differs from encoding/json:\ngot:\n%s\nwant:\n%s", gotTricky, string(wantTricky))
	}
}
