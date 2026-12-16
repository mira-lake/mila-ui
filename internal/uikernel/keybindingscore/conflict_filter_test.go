package keybindingscore

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

const (
	testKeyF = shortcutcore.KeyA + ('F' - 'A')
	testKeyK = shortcutcore.KeyA + ('K' - 'A')
	testKeyM = shortcutcore.KeyA + ('M' - 'A')
	testKeyU = shortcutcore.KeyA + ('U' - 'A')
)

func sampleitems() []item {
	return []item{
		{
			ID: "nav.palette", Group: "nav", Title: "Command Palette",
			DefaultScope: "Always", Scope: "Always",
			Default:     shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyK),
			Chord:       shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyK),
			SearchTerms: []string{"命令面板"},
		},
		{
			ID: "editor.find", Group: "editor", Title: "Editor: Find",
			DefaultScope: "editorFocus", Scope: "editorFocus",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyF),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyF),
		},
		{
			ID: "terminal.find", Group: "terminal", Title: "Terminal: Find",
			DefaultScope: "terminalFocus", Scope: "terminalFocus",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyF),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyF),
		},
	}
}

func TestScopesCollideConflictsAndAddConfirmation(t *testing.T) {
	if !isGlobalScope("") || !isGlobalScope(" * ") ||
		!isGlobalScope("Always") || !isGlobalScope("GLOBAL") ||
		isGlobalScope("editorFocus") {
		t.Fatal("isGlobalScope mismatch")
	}
	if !scopesCollide("Always", "editorFocus") ||
		!scopesCollide("editorFocus", "global") ||
		!scopesCollide("editorFocus", "EDITORFOCUS") ||
		scopesCollide("editorFocus", "terminalFocus") {
		t.Fatal("scopesCollide mismatch")
	}
	if NormalizeWhenJSON("Always") != "" || NormalizeWhenJSON("  editorFocus ") != "editorFocus" {
		t.Fatal("NormalizeWhenJSON mismatch")
	}

	items := sampleitems()
	ctrlF := shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyF)
	if got := findConflicts(items, "", "Always", shortcutcore.Chord{}, nil); got != nil {
		t.Fatalf("zero chord should return nil conflicts: %+v", got)
	}
	hits := findConflicts(items, "", "Always", ctrlF, nil)
	if len(hits) != 2 || hits[0].ID != "editor.find" || hits[1].ID != "terminal.find" {
		t.Fatalf("global Ctrl+F conflicts = %+v", hits)
	}
	hits = findConflicts(items, "editor.find", "editorFocus", ctrlF, nil)
	if len(hits) != 0 {
		t.Fatalf("self-excluded non-overlapping conflicts = %+v", hits)
	}

	// FindNewScopeConflict detects newly introduced overlap only.
	itemAt := func(i int) (string, string, shortcutcore.Chord) {
		return items[i].ID, items[i].Scope, items[i].Chord
	}
	if idx := FindNewScopeConflict(len(items), "editor.find", "editorFocus", "terminalFocus", ctrlF, nil, itemAt); idx != 2 {
		t.Fatalf("FindNewScopeConflict to terminalFocus = %d, want 2", idx)
	}
	if idx := FindNewScopeConflict(len(items), "editor.find", "editorFocus", "diffFocus", ctrlF, nil, itemAt); idx != -1 {
		t.Fatalf("FindNewScopeConflict to diffFocus = %d, want -1", idx)
	}
	if idx := FindNewScopeConflict(len(items), "editor.find", "editorFocus", "terminalFocus", shortcutcore.Chord{}, nil, itemAt); idx != -1 {
		t.Fatalf("FindNewScopeConflict zero chord = %d, want -1", idx)
	}

	// AddConfirmation coverage tracks exact scope, chord, and every conflict identity.
	var conf AddConfirmation
	if ok, idx := conf.Covers("Always", ctrlF, nil); !ok || idx != -1 {
		t.Fatalf("empty conflicts Covers = (%v, %d)", ok, idx)
	}
	cfA := ConflictIdentity{ID: "editor.find", Scope: "editorFocus"}
	cfB := ConflictIdentity{ID: "terminal.find", Scope: "terminalFocus"}
	if ok, idx := conf.Covers("Always", ctrlF, []ConflictIdentity{cfA}); ok || idx != 0 {
		t.Fatalf("unconfirmed Covers = (%v, %d)", ok, idx)
	}
	conf.Record("Always", ctrlF, []ConflictIdentity{cfA})
	if ok, idx := conf.Covers("Always", ctrlF, []ConflictIdentity{cfA}); !ok || idx != -1 {
		t.Fatalf("exact confirmed Covers = (%v, %d)", ok, idx)
	}
	if ok, idx := conf.Covers("Always", ctrlF, []ConflictIdentity{cfA, cfB}); ok || idx != 1 {
		t.Fatalf("uncovered new conflict B = (%v, %d), want (false, 1)", ok, idx)
	}
	if ok, _ := conf.Covers("editorFocus", ctrlF, []ConflictIdentity{cfA}); ok {
		t.Fatal("different scope should not be covered")
	}
	conf.Clear()
	if ok, _ := conf.Covers("Always", ctrlF, []ConflictIdentity{cfA}); ok {
		t.Fatal("Clear did not reset confirmation")
	}
	var nilConf *AddConfirmation
	nilConf.Record("Always", ctrlF, []ConflictIdentity{cfA})
	nilConf.Clear()
	if ok, idx := nilConf.Covers("Always", ctrlF, []ConflictIdentity{cfA}); ok || idx != 0 {
		t.Fatalf("nil confirmation Covers = (%v, %d)", ok, idx)
	}
}

func TestFiltergroupingSlotsAndDefaults(t *testing.T) {
	groups := []group{
		{ID: "nav", Title: "Navigation", SearchTerms: []string{"导航"}},
		{ID: "nav", Title: "Duplicate Ignored"},
		{ID: "editor", Title: "Editor", SearchTerms: []string{"编辑器"}},
	}
	if EffectiveDefault("", "fb") != "fb" || EffectiveDefault("x", "fb") != "x" {
		t.Fatal("EffectiveDefault mismatch")
	}

	// Row slot resolution isolates empty and duplicate IDs without colliding with real IDs.
	ids := []string{"", "__row_0", "dup", "dup"}
	slots, invalid := ResolveRowSlots(len(ids), func(i int) string { return ids[i] })
	if !invalid[0] || slots[0] != (RowSlotKey{FallbackIdx: 0}) ||
		invalid[1] || slots[1] != (RowSlotKey{ID: "__row_0", FallbackIdx: -1}) ||
		invalid[2] || slots[2] != (RowSlotKey{ID: "dup", FallbackIdx: -1}) ||
		!invalid[3] || slots[3] != (RowSlotKey{FallbackIdx: 3}) {
		t.Fatalf("ResolveRowSlots = %+v invalid=%v", slots, invalid)
	}

	items := sampleitems()
	if !matchesQuery(items[0], "Navigation", []string{"导航"}, nil, "") {
		t.Fatal("empty query should match")
	}
	if !matchesQuery(items[0], "Navigation", []string{"导航"}, nil, "ctrl k") {
		t.Fatal("compact chord query should match")
	}
	if !matchesQuery(items[0], "Navigation", []string{"导航"}, nil, "命令面板") {
		t.Fatal("item search term should match")
	}
	if !matchesQuery(items[0], "Navigation", []string{"导航"}, nil, "导航") {
		t.Fatal("group search term should match")
	}
	if !matchesQuery(items[0], "Navigation", nil, []string{"⌘K"}, "⌘k") {
		t.Fatal("extra chord label should match")
	}
	unassigned := items[0]
	unassigned.Chord = shortcutcore.Chord{}
	if matchesQuery(unassigned, "Navigation", nil, nil, "zzzz") {
		t.Fatal("unrelated query matched")
	}

	groupAt := func(i int) (string, string, []string) {
		return groups[i].ID, groups[i].Title, groups[i].SearchTerms
	}
	runFilter := func(idx *GroupIndex, query string) ([]string, map[string]int, int) {
		q, compactQ := NormalizeQuery(query)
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
				return MatchesQueryNormalized(it.ID, it.Scope, it.Title, groupTitle, it.SearchTerms, groupTerms, chordLabels, q, compactQ)
			},
		)
	}

	var idx GroupIndex
	order, groupMap, total := runFilter(&idx, "")
	if total != 3 || !slices.Equal(order, []string{"nav", "editor", "terminal"}) || groups[groupMap["nav"]].Title != "Navigation" {
		t.Fatalf("groupFiltered all: order=%v total=%d index=%+v", order, total, groupMap)
	}
	if !slices.Equal(idx.Indices("terminal"), []int{2}) {
		t.Fatalf("undeclared group terminal indices = %v", idx.Indices("terminal"))
	}
	// Second pass prunes stale undeclared groups and reuses buckets.
	order, _, total = runFilter(&idx, "编辑器")
	if total != 1 || !slices.Equal(idx.Indices("editor"), []int{1}) || len(idx.Indices("terminal")) != 0 {
		t.Fatalf("groupFiltered query: order=%v total=%d editor=%v terminal=%v", order, total, idx.Indices("editor"), idx.Indices("terminal"))
	}
	idx.Clear()
	if idx.Indices("editor") != nil {
		t.Fatal("Clear did not clear GroupIndex")
	}
	var nilIdx *GroupIndex
	nilIdx.Clear()
	if nilIdx.Indices("editor") != nil {
		t.Fatal("nil GroupIndex returned non-nil")
	}
}

func TestOverridesExportJSON(t *testing.T) {
	if got := formatOverridesJSON(nil); got != "[]" {
		t.Fatalf("formatOverridesJSON(nil) = %q, want []", got)
	}

	items := []item{
		{
			ID: "unchanged", DefaultScope: "Always", Scope: "Always",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyA),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, shortcutcore.KeyA),
		},
		{
			ID: "editor.find", DefaultScope: "editorFocus", Scope: "terminalFocus",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyF),
			Chord:   shortcutcore.Chord{},
		},
		{
			ID: "custom.unassigned", Custom: true, DefaultScope: "Always", Scope: "Always",
		},
		{
			ID: "custom.\"bound\"\\\n\t<&>", Custom: true, DefaultScope: "editor\u2028Focus", Scope: "editor\u2028Focus",
			Chord: shortcutcore.NewChord(shortcutcore.ModCtrl|shortcutcore.ModShift, testKeyM),
		},
		{
			ID: "nav.palette", DefaultScope: "Always", Scope: "Always",
			Default: shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyK),
			Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyU),
		},
	}

	if got := modifiedCount(items); got != 4 {
		t.Fatalf("modifiedCount = %d, want 4", got)
	}

	raw := formatOverridesJSON(items)
	var entries []JSONEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("unmarshal JSON failed: %v\nraw:\n%s", err, raw)
	}
	want := []JSONEntry{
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
		t.Fatalf("formatOverridesJSON output differs from encoding/json:\ngot:\n%s\nwant:\n%s", raw, string(stdlibJSON))
	}

	// Verify control characters (\b, \f, \t, \n, \r), HTML chars, and U+2028/U+2029 match encoding/json byte-for-byte.
	tricky := []item{{
		ID:      "cmd.\b\f\t\n\r\"\\<>&\u2028\u2029",
		Custom:  true,
		Chord:   shortcutcore.NewChord(shortcutcore.ModCtrl, testKeyK),
		Scope:   "scope\b\f",
		Default: shortcutcore.Chord{},
	}}
	gotTricky := formatOverridesJSON(tricky)
	wantTricky, err := json.MarshalIndent(OverrideEntriesFunc(len(tricky), func(i int) (string, bool, shortcutcore.Chord, shortcutcore.Chord, string, string) {
		it := tricky[i]
		return it.ID, it.Custom, it.Default, it.Chord, it.DefaultScope, it.Scope
	}), "", "  ")
	if err != nil {
		t.Fatalf("json.MarshalIndent tricky: %v", err)
	}
	if gotTricky != string(wantTricky) {
		t.Fatalf("formatOverridesJSON tricky differs from encoding/json:\ngot:\n%s\nwant:\n%s", gotTricky, string(wantTricky))
	}
}
