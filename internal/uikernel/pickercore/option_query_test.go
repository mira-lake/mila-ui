package pickercore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

type OptionSlice []Option

func (s OptionSlice) OptionCount() int      { return len(s) }
func (s OptionSlice) OptionAt(i int) Option { return s[i] }

func TestOptionIndexingUniqueGroupStreaming(t *testing.T) {
	if FirstOptionIndex(nil, "a") != -1 {
		t.Fatal("nil catalog should return -1")
	}
	if IndexOptions(nil).UniqueIndices(nil) != nil {
		t.Fatal("nil catalog unique should return nil")
	}
	if IndexOptions(OptionSlice(nil)).UniqueIndices(nil) != nil {
		t.Fatal("empty catalog unique should return nil")
	}
	opts := OptionSlice{
		{ID: "", Label: "Empty", HasIcon: true},
		{ID: "a", Label: "First A", Group: "G1"},
		{ID: "a", Label: "Duplicate A", Group: "G1", Disabled: true, HasIcon: true},
		{ID: "b", Label: "Beta", Group: "G1", Disabled: true},
		{ID: "c", Label: "Gamma", Group: ""},
		{ID: "d", Label: "Delta", Group: "G1"},
	}

	var scratch IndexScratch
	indexed := IndexOptions(opts)
	if indexed.ReserveIcon {
		t.Fatal("unaddressable icons reserved a column")
	}
	unique := indexed.UniqueIndices(&scratch)
	if !slices.Equal(unique, []int{1, 3, 4, 5}) {
		t.Fatalf("UniqueIndices(small) = %v, want [1 3 4 5]", unique)
	}
	if got := IndexOptions(opts).UniqueIndices(nil); !slices.Equal(got, []int{1, 3, 4, 5}) {
		t.Fatalf("UniqueIndices(no scratch) = %v, want [1 3 4 5]", got)
	}

	// GroupTracker re-emits a group heading after an ungrouped option break.
	var groups GroupTracker
	var headings []string
	for _, idx := range unique {
		if h, ok := groups.Heading(opts[idx].Group); ok {
			headings = append(headings, h)
		}
	}
	if !slices.Equal(headings, []string{"G1", "G1"}) {
		t.Fatalf("streamed headings = %v, want [G1 G1]", headings)
	}

	// Test map-backed paths above linearLookupThreshold (8) and above maxReusableEntries (256).
	for _, size := range []int{12, 256, 270} {
		large := make(OptionSlice, 0, size+3)
		large = append(large, Option{ID: "", Label: "Skip"})
		for i := range size {
			id := "id-" + strconv.Itoa(i)
			large = append(large, Option{ID: id, Label: "Item " + id, Group: "Group"})
		}
		large = append(large, Option{ID: "id-0", Label: "Dup 0"})
		u := IndexOptions(large).UniqueIndices(&scratch)
		if len(u) != size {
			t.Fatalf("size=%d: len(UniqueIndices) = %d, want %d", size, len(u), size)
		}
		if u[0] != 1 || u[size-1] != size {
			t.Fatalf("size=%d: unexpected unique bounds %d..%d", size, u[0], u[size-1])
		}
	}

	_ = indexed.UnavailableSelected([]string{"absent"}, &scratch)
	scratch.ReleasePopup()
	if scratch.unique != nil || scratch.filtered != nil || scratch.seen != nil || scratch.unavailable != nil {
		t.Fatal("ReleasePopup did not drop popup-only buffers")
	}
	(*IndexScratch)(nil).ReleasePopup()
}

func TestResolveLabelAndFormatDescription(t *testing.T) {
	missing := map[string]string{"blank": "Fallback", "gone": "Archived"}
	if got := ResolveLabel("blank", true, "", missing); got != "" {
		t.Fatalf("found empty label fell back to %q", got)
	}
	if got := ResolveLabel("gone", false, "", missing); got != "Archived" {
		t.Fatalf("missing fallback = %q, want Archived", got)
	}
	if got := ResolveLabel("raw", false, "", missing); got != "raw" {
		t.Fatalf("raw id fallback = %q, want raw", got)
	}
	if got := FormatDescription("", ""); got != "" {
		t.Fatalf("empty desc/meta = %q", got)
	}
	if got := FormatDescription("Details", ""); got != "Details" {
		t.Fatalf("desc only = %q", got)
	}
	if got := FormatDescription("", "Large"); got != "Large" {
		t.Fatalf("meta only = %q", got)
	}
	if got := FormatDescription("Details", "Large"); got != "Details · Large" {
		t.Fatalf("desc+meta = %q", got)
	}
}

func TestResolveSummaryAndUnavailableAcrossThresholds(t *testing.T) {
	opts := make(OptionSlice, 0, 300)
	opts = append(opts,
		Option{ID: "a", Label: "First A"},
		Option{ID: "a", Label: "Later A"},
		Option{ID: "blank", Label: ""},
		Option{ID: "locked", Label: "Locked", Disabled: true},
	)
	for i := range 270 {
		id := "opt-" + strconv.Itoa(i)
		opts = append(opts, Option{ID: id, Label: "Opt " + strconv.Itoa(i), Disabled: i%25 == 0})
	}
	missing := map[string]string{"m1": "Archived 1", "blank": "Must Not Use"}

	var scratch IndexScratch
	index := IndexOptions(opts)
	if text, chips := index.Summary(nil, missing, false, true); text != "" || chips != nil {
		t.Fatalf("empty summary %q %v", text, chips)
	}
	if got := index.UnavailableSelected(nil, &scratch); got != nil {
		t.Fatalf("empty unavailable = %v", got)
	}
	for _, tc := range []struct {
		id, label string
		first     int
	}{{"a", "First A", 0}, {"m1", "Archived 1", -1}, {"blank", "", 2}} {
		if label, i := index.Label(tc.id, missing, false); label != tc.label || i != tc.first {
			t.Fatalf("%q resolves to %q at %d", tc.id, label, i)
		}
		for _, chips := range []bool{false, true} {
			text, visible := index.Summary([]string{tc.id}, missing, false, chips)
			var want []string
			if chips && tc.label != "" {
				want = []string{tc.id}
			}
			if text != tc.label || !slices.Equal(visible, want) {
				t.Fatalf("single summary = %q %q", text, visible)
			}
		}
	}

	var lookup SelectedLookup
	for _, count := range []int{6, 12, 256, 265, 10, 5} {
		ids := make([]string, 0, count)
		ids = append(ids, "m1", "a", "locked", "m1", "blank", "ghost")
		for len(ids) < count {
			ids = append(ids, "opt-"+strconv.Itoa(len(ids)))
		}
		ids = ids[:count]
		text, visible := index.Summary(ids, missing, false, true)
		var wantVisible []string
		wantParts := make([]string, len(ids))
		for i, id := range ids {
			idx := FirstOptionIndex(opts, id)
			lbl := ""
			if idx >= 0 {
				lbl = opts[idx].Label
			}
			wantParts[i] = ResolveLabel(id, idx >= 0, lbl, missing)
			if wantParts[i] != "" {
				wantVisible = append(wantVisible, id)
			}
		}
		if text != strings.Join(wantParts, ", ") || !slices.Equal(visible, wantVisible) {
			t.Fatalf("count=%d: summary mismatch got=%q", count, text)
		}

		unavail := index.UnavailableSelected(ids, &scratch)
		var wantUnavail []string
		var seen []string
		for _, id := range ids {
			if slices.Contains(seen, id) {
				continue
			}
			seen = append(seen, id)
			idx := FirstOptionIndex(opts, id)
			if idx >= 0 && !opts[idx].Disabled {
				continue
			}
			lbl := ""
			if idx >= 0 {
				lbl = opts[idx].Label
			}
			if got, _ := index.Label(id, missing, true); got != ResolveLabel(id, idx >= 0, lbl, missing) {
				t.Fatalf("unavailable %q resolves to %q", id, got)
			}
			wantUnavail = append(wantUnavail, id)
		}
		if !slices.Equal(unavail, wantUnavail) {
			t.Fatalf("count=%d: unavailable=%+v, want=%+v", count, unavail, wantUnavail)
		}

		lookup.Reset(ids)
		for _, id := range ids {
			if !lookup.Contains(id) {
				t.Fatalf("count=%d: lookup missing %q", count, id)
			}
		}
		if lookup.Contains("never-selected") {
			t.Fatalf("count=%d: lookup reported absent ID", count)
		}
	}

	// Small catalog (<=8) with large selection (>8 and >256) exercises the seen-map branch of UnavailableSelected.
	smallOpts := OptionSlice{{ID: "x", Label: "X"}, {ID: "y", Label: "Y", Disabled: true}}
	for _, n := range []int{12, 260} {
		ids := make([]string, 0, n)
		ids = append(ids, "x", "y", "ghost", "y", "ghost")
		for len(ids) < n {
			ids = append(ids, "m-"+strconv.Itoa(len(ids)))
		}
		got := IndexOptions(smallOpts).UnavailableSelected(ids, &scratch)
		if len(got) != n-3 || got[0] != "y" || got[1] != "ghost" {
			t.Fatalf("small-catalog n=%d: unexpected unavailable len=%d first=%+v", n, len(got), got[:min(2, len(got))])
		}
	}
}

func TestUnavailableScratchRetiresIDs(t *testing.T) {
	idx := IndexOptions(OptionSlice{{ID: "ok"}})
	available := slices.Repeat([]string{"ok"}, 512)
	if n := testing.AllocsPerRun(100, func() { idx.UnavailableSelected(available, nil) }); n != 0 {
		t.Errorf("available IDs allocated %v times", n)
	}
	var scratch IndexScratch
	eight := []string{"1", "2", "3", "4", "5", "6", "7", "8", "1", "ok"}
	idx.UnavailableSelected(eight, &scratch)
	if scratch.seen != nil {
		t.Fatal("eight distinct unavailable IDs needed a map")
	}
	for _, next := range [][]string{nil, available} {
		previous := idx.UnavailableSelected(append(eight, "9"), &scratch)
		if len(previous) != 9 || len(scratch.seen) != 0 {
			t.Fatalf("unexpected unavailable IDs or retained lookup: %v", previous)
		}
		idx.UnavailableSelected(next, &scratch)
		for _, id := range previous {
			if id != "" {
				t.Errorf("retained %q after %d IDs", id, len(next))
			}
		}
	}
}

func TestSelectionMutationsAndValidation(t *testing.T) {
	opts := OptionSlice{
		{ID: "", Label: "Empty"},
		{ID: "a", Label: "Alpha"},
		{ID: "locked", Label: "Locked", Disabled: true},
		{ID: "locked", Label: "Duplicate Enabled", Disabled: false},
		{ID: "b", Label: "Beta"},
	}

	ids := ToggleID(nil, "a")
	ids = ToggleID(ids, "b")
	ids = ToggleID(ids, "a")
	if !slices.Equal(ids, []string{"b"}) {
		t.Fatalf("ToggleID sequence = %v, want [b]", ids)
	}

	updated, removed := RemoveID(ids, "missing")
	if removed || !slices.Equal(updated, []string{"b"}) {
		t.Fatalf("RemoveID missing = %v %v", updated, removed)
	}
	updated, removed = RemoveID(ids, "b")
	if !removed || len(updated) != 0 {
		t.Fatalf("RemoveID present = %v %v", updated, removed)
	}

	if cleared, changed := ClearIDs(nil); cleared != nil || changed {
		t.Fatalf("ClearIDs(nil) = %v %v", cleared, changed)
	}
	if cleared, changed := ClearIDs([]string{"a"}); cleared != nil || !changed {
		t.Fatalf("ClearIDs(non-empty) = %v %v", cleared, changed)
	}

	// Single choice validation rejects empty, same, absent, or first-occurrence disabled.
	if next, ok := ValidateSingleChoice(opts, "a", ""); ok || next != "a" {
		t.Fatalf("empty candidate accepted: %q %v", next, ok)
	}
	if next, ok := ValidateSingleChoice(opts, "a", "a"); ok || next != "a" {
		t.Fatalf("same candidate accepted: %q %v", next, ok)
	}
	if next, ok := ValidateSingleChoice(opts, "a", "locked"); ok || next != "a" {
		t.Fatalf("disabled candidate accepted: %q %v", next, ok)
	}
	if next, ok := ValidateSingleChoice(opts, "a", "absent"); ok || next != "a" {
		t.Fatalf("absent candidate accepted: %q %v", next, ok)
	}
	if next, ok := ValidateSingleChoice(opts, "a", "b"); !ok || next != "b" {
		t.Fatalf("valid candidate rejected: %q %v", next, ok)
	}
	if _, ok := ValidateEnabledChoice(nil, "a"); ok {
		t.Fatal("nil catalog should reject choice")
	}
}

func TestQueryMatchingCacheAndHighlightSpans(t *testing.T) {
	opt := Option{
		ID:          "Catalog-X",
		Label:       "中文搜索 İndex",
		Group:       "Regions",
		Description: "Extended summary",
		Meta:        "Large",
	}

	// Empty / whitespace query matches everything.
	emptyQ := CompileQuery("   \t\n ")
	if !emptyQ.Empty() || !emptyQ.matchText("anything") || !emptyQ.MatchOption(opt) {
		t.Fatal("empty query failed to match")
	}

	// Single-rune, multi-rune, Turkish dotted I (U+0130), CJK, whitespace trimming, cross-field, and Meta matching.
	for _, needle := range []string{"x", "CATALOG-X", "  搜索 ", "中文", "index", "İNDEX", "regions", "SUMMARY", "large", "x 中文", "summary large"} {
		q := CompileQuery(needle)
		if !q.MatchOption(opt) {
			t.Fatalf("query %q did not match option", needle)
		}
	}
	for _, miss := range []string{"absent", "small", "zzz"} {
		if CompileQuery(miss).MatchOption(opt) {
			t.Fatalf("query %q unexpectedly matched option", miss)
		}
	}
	if CompileQuery("a").matchText("") {
		t.Fatal("non-empty query matched empty text")
	}

	// QueryCache reuses compiled matcher on repeated identical text and clears on empty/blank.
	var cache QueryCache
	if !cache.Compile("").Empty() || !cache.Compile("   ").Empty() {
		t.Fatal("blank QueryCache.Compile should return empty Query")
	}
	q1 := cache.Compile("  Regions  ")
	q2 := cache.Compile("  Regions  ")
	if q1.Empty() || !q1.Equal(q2) || !cache.valid {
		t.Fatal("QueryCache did not cache non-empty query")
	}
	if !cache.Compile("").Empty() || cache.valid {
		t.Fatal("QueryCache did not clear on empty input")
	}
	_ = cache.Compile("中文")
	if !cache.Compile("   ").Empty() || cache.valid {
		t.Fatal("QueryCache did not clear on whitespace-only input")
	}
	cache.Clear()
	(*QueryCache)(nil).Clear()
	if (*QueryCache)(nil).Compile("alpha").Empty() {
		t.Fatal("nil QueryCache should still compile query")
	}

	// FilterOptions edge cases.
	catalog := OptionSlice{
		{ID: "a", Label: "Alpha", Group: "Primary"},
		{ID: "b", Label: "Beta", Group: "Secondary"},
	}
	var scratch IndexScratch
	unique := IndexOptions(catalog).UniqueIndices(&scratch)
	if FilterOptions(nil, unique, q1, &scratch) != nil {
		t.Fatal("FilterOptions(nil) should return nil")
	}
	if got := FilterOptions(catalog, unique, emptyQ, &scratch); !slices.Equal(got, unique) {
		t.Fatal("empty query FilterOptions should return unique directly")
	}
	if got := FilterOptions(catalog, unique, CompileQuery("beta"), &scratch); !slices.Equal(got, []int{1}) {
		t.Fatalf("FilterOptions(beta) = %v, want [1]", got)
	}

	// HighlightSpans: empty text, empty query, single-rune, multi-rune, overlapping, non-ASCII, long text (>64 bytes).
	var spans []HighlightSpan
	qBeta := CompileQuery("beta")
	if got := qBeta.HighlightSpans("", spans); got != nil {
		t.Fatalf("empty text spans = %+v", got)
	}
	if got := emptyQ.HighlightSpans("Hello", spans); len(got) != 1 || got[0] != (HighlightSpan{Start: 0, End: 5, Matched: false}) {
		t.Fatalf("empty query spans = %+v", got)
	}
	if got := CompileQuery("a").HighlightSpans("AbBa", spans); len(got) != 3 || !got[0].Matched || got[1].Matched || !got[2].Matched {
		t.Fatalf("single rune spans = %+v", got)
	}
	// Overlapping "aa" in "aaaa" coalesces into one matched span [0, 4).
	if got := CompileQuery("aa").HighlightSpans("aaaa", spans); len(got) != 1 || got[0] != (HighlightSpan{Start: 0, End: 4, Matched: true}) {
		t.Fatalf("overlapping coalesced spans = %+v", got)
	}
	// Longer query than text.
	if got := CompileQuery("longer-than-text").HighlightSpans("short", spans); len(got) != 1 || got[0].Matched {
		t.Fatalf("too-long query spans = %+v", got)
	}
	// Unicode + >64 byte heap-fallback path.
	longText := strings.Repeat("中文αβ ", 20) + "İndex"
	gotSpans := CompileQuery("index").HighlightSpans(longText, spans)
	if len(gotSpans) != 2 || gotSpans[0].Matched || !gotSpans[1].Matched || longText[gotSpans[1].Start:gotSpans[1].End] != "İndex" {
		t.Fatalf("unicode long spans = %+v", gotSpans)
	}
	for _, sp := range gotSpans {
		if !utf8.ValidString(longText[sp.Start:sp.End]) {
			t.Fatalf("span %+v splits UTF-8 rune", sp)
		}
	}
	if got := CompileQuery("zzzz").HighlightSpans(longText, spans); len(got) != 1 || got[0].Matched {
		t.Fatalf("non-matching long spans = %+v", got)
	}
	// Unicode SimpleFold (Kelvin sign).
	if !CompileQuery("k").matchText("\u212Aelvin") {
		t.Fatal("Kelvin sign did not fold to k")
	}
}

func TestSteadyStateZeroAllocations(t *testing.T) {
	opts := make(OptionSlice, 32)
	for i := range opts {
		id := "opt-" + strconv.Itoa(i)
		opts[i] = Option{
			ID:          id,
			Label:       "Entry " + id,
			Group:       "Section " + strconv.Itoa(i/8),
			Description: "Standard catalog option",
			Meta:        "v2",
			Disabled:    i%7 == 0,
		}
	}
	ids := []string{"opt-1", "opt-2", "opt-7", "missing", "opt-10", "opt-12", "opt-14", "opt-15", "opt-16", "opt-17"}
	emptyQ := CompileQuery("")
	var qCache QueryCache
	nonEmptyQ := qCache.Compile("entry")

	var cat OptionCatalog = &opts
	var scratch IndexScratch
	// Warm up scratch buffers once.
	idx := IndexOptions(cat)
	u := idx.UniqueIndices(&scratch)
	_ = FilterOptions(cat, u, nonEmptyQ, &scratch)
	_ = idx.UnavailableSelected(ids, &scratch)
	var lk SelectedLookup
	lk.Reset(ids)
	_ = lk.Contains("opt-1")
	spanBuf := make([]HighlightSpan, 0, 8)
	spanBuf = nonEmptyQ.HighlightSpans("Entry opt-1", spanBuf)

	checkZero := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(100, fn); allocs != 0 {
			t.Errorf("%s allocated %.2f times per run, want 0", name, allocs)
		}
	}

	checkZero("empty-query-compile-and-match", func() {
		_ = CompileQuery("").MatchOption(opts[1])
	})
	checkZero("query-cache-hit", func() {
		_ = qCache.Compile("entry")
	})
	checkZero("non-empty-query-match-option", func() {
		_ = nonEmptyQ.MatchOption(opts[1])
	})
	checkZero("non-empty-query-match-text", func() {
		_ = nonEmptyQ.matchText(opts[1].Label)
	})
	checkZero("highlight-spans-short-reused-dst", func() {
		spanBuf = nonEmptyQ.HighlightSpans("Entry opt-1", spanBuf)
	})
	checkZero("unique-indices-steady-state", func() {
		_ = idx.UniqueIndices(&scratch)
	})
	checkZero("filter-options-empty", func() {
		_ = FilterOptions(cat, u, emptyQ, &scratch)
	})
	checkZero("filter-options-steady-state", func() {
		_ = FilterOptions(cat, u, nonEmptyQ, &scratch)
	})
	checkZero("selected-lookup-steady-state", func() {
		lk.Reset(ids)
		_ = lk.Contains("opt-10")
	})
	checkZero("unavailable-selected-steady-state", func() {
		_ = idx.UnavailableSelected(ids, &scratch)
	})
}

func TestLargeAlternatingGroupStreamingZeroAlloc(t *testing.T) {
	const count = 1000
	opts := make(OptionSlice, count)
	for i := range opts {
		group := "Group A"
		if i%2 == 1 {
			group = "Group B"
		}
		opts[i] = Option{
			ID:          "item-" + strconv.Itoa(i),
			Label:       "Catalog Entry " + strconv.Itoa(i),
			Group:       group,
			Description: "Details",
		}
	}
	var cat OptionCatalog = &opts
	var scratch IndexScratch
	var qCache QueryCache
	unique := IndexOptions(cat).UniqueIndices(&scratch)
	// Warm up cached query and filtered slice once before measuring 100 redraws.
	q := qCache.Compile("entry")
	_ = FilterOptions(cat, unique, q, &scratch)

	headingCount := 0
	allocs := testing.AllocsPerRun(100, func() {
		cached := qCache.Compile("entry")
		filtered := FilterOptions(cat, unique, cached, &scratch)
		var groups GroupTracker
		headings := 0
		for _, optIdx := range filtered {
			if _, ok := groups.Heading(opts[optIdx].Group); ok {
				headings++
			}
		}
		headingCount = headings
	})
	if headingCount != count {
		t.Fatalf("headingCount = %d, want %d", headingCount, count)
	}
	if allocs != 0 {
		t.Fatalf("1000-item alternating-group redraw allocated %.2f times per run, want 0", allocs)
	}
}
