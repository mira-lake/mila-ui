package pickercore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestOptionIndexingUniqueGroupStreamingAndIndexedCatalog(t *testing.T) {
	if FirstOptionIndex(nil, "a") != -1 {
		t.Fatal("nil catalog should return -1")
	}
	if UniqueIndices(nil, nil) != nil {
		t.Fatal("nil catalog unique should return nil")
	}
	if UniqueIndices(OptionSlice(nil), nil) != nil {
		t.Fatal("empty catalog unique should return nil")
	}
	if ((*IndexedCatalog)(nil)).OptionCount() != 0 || (&IndexedCatalog{}).OptionCount() != 0 {
		t.Fatal("empty IndexedCatalog should report 0 options")
	}

	opts := OptionSlice{
		{ID: "", Label: "Empty"},
		{ID: "a", Label: "First A", Group: "G1"},
		{ID: "a", Label: "Duplicate A", Group: "G1", Disabled: true},
		{ID: "b", Label: "Beta", Group: "G1", Disabled: true},
		{ID: "c", Label: "Gamma", Group: ""},
		{ID: "d", Label: "Delta", Group: "G1"},
	}

	var scratch IndexScratch
	unique := UniqueIndices(opts, &scratch)
	if !slices.Equal(unique, []int{1, 3, 4, 5}) {
		t.Fatalf("UniqueIndices(small) = %v, want [1 3 4 5]", unique)
	}
	if got := UniqueIndices(opts, nil); !slices.Equal(got, []int{1, 3, 4, 5}) {
		t.Fatalf("UniqueIndices(no scratch) = %v, want [1 3 4 5]", got)
	}

	// IndexedCatalog exposes only the projected unique options without copying.
	ic := IndexedCatalog{Catalog: opts, Indices: unique}
	if ic.OptionCount() != 4 || ic.OptionAt(0).ID != "a" || ic.OptionAt(3).ID != "d" {
		t.Fatalf("IndexedCatalog mismatch: count=%d first=%q last=%q", ic.OptionCount(), ic.OptionAt(0).ID, ic.OptionAt(3).ID)
	}
	if FirstOptionIndex(&ic, "") != -1 {
		t.Fatal("IndexedCatalog over unique indices should not expose empty ID")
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
		u := UniqueIndices(large, &scratch)
		if len(u) != size {
			t.Fatalf("size=%d: len(UniqueIndices) = %d, want %d", size, len(u), size)
		}
		if u[0] != 1 || u[size-1] != size {
			t.Fatalf("size=%d: unexpected unique bounds %d..%d", size, u[0], u[size-1])
		}
	}

	// ReleasePopup drops popup-only storage while Reset clears everything cleanly.
	scratch.ReleasePopup()
	if scratch.unique != nil || scratch.filtered != nil || scratch.seen != nil || scratch.selectedSet != nil || scratch.unavailable != nil {
		t.Fatal("ReleasePopup did not drop popup-only buffers")
	}
	(*IndexScratch)(nil).ReleasePopup()
	scratch.Reset()
	(*IndexScratch)(nil).Reset()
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
	// Empty selection.
	if text, idx, items := ResolveSummary(opts, nil, missing, true, &scratch); text != "" || idx != -1 || items != nil {
		t.Fatalf("empty summary = %q %d %v", text, idx, items)
	}
	if got := UnavailableSelected(opts, nil, missing, &scratch); got != nil {
		t.Fatalf("empty unavailable = %v", got)
	}

	// Single selection fast path (non-collect) and collect path.
	if text, idx, items := ResolveSummary(opts, []string{"a"}, missing, false, &scratch); text != "First A" || idx != 0 || items != nil {
		t.Fatalf("single non-collect = %q %d %v", text, idx, items)
	}
	if text, idx, items := ResolveSummary(opts, []string{"m1"}, missing, false, &scratch); text != "Archived 1" || idx != -1 || items != nil {
		t.Fatalf("single missing = %q %d %v", text, idx, items)
	}
	if text, idx, items := ResolveSummary(opts, []string{"a"}, missing, true, &scratch); text != "First A" || idx != 0 || len(items) != 1 || items[0].Index != 0 {
		t.Fatalf("single collect = %q %d %+v", text, idx, items)
	}

	// Test across linear (<=8), reusable map (9..256), and overflow (>256), plus shrink-back.
	for _, count := range []int{6, 12, 256, 265, 10, 5} {
		ids := make([]string, 0, count)
		ids = append(ids, "m1", "a", "locked", "m1", "blank", "ghost")
		for len(ids) < count {
			ids = append(ids, "opt-"+strconv.Itoa(len(ids)))
		}
		ids = ids[:count]
		text, _, items := ResolveSummary(opts, ids, missing, true, &scratch)
		wantParts := make([]string, len(ids))
		for i, id := range ids {
			idx := FirstOptionIndex(opts, id)
			lbl := ""
			if idx >= 0 {
				lbl = opts[idx].Label
			}
			wantParts[i] = ResolveLabel(id, idx >= 0, lbl, missing)
		}
		if text != strings.Join(wantParts, ", ") || len(items) != len(ids) {
			t.Fatalf("count=%d: summary mismatch got=%q", count, text)
		}

		unavail := UnavailableSelected(opts, ids, missing, &scratch)
		var wantUnavail []UnavailableItem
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
			wantUnavail = append(wantUnavail, UnavailableItem{ID: id, Label: ResolveLabel(id, idx >= 0, lbl, missing)})
		}
		if !slices.Equal(unavail, wantUnavail) {
			t.Fatalf("count=%d: unavailable=%+v, want=%+v", count, unavail, wantUnavail)
		}

		lookup := NewSelectedLookup(ids, &scratch)
		for _, id := range ids {
			if !lookup.Contains(id) {
				t.Fatalf("count=%d: lookup missing %q", count, id)
			}
		}
		if lookup.Contains("never-selected") {
			t.Fatalf("count=%d: lookup reported absent ID", count)
		}
		lookup.Release()
	}

	// Small catalog (<=8) with large selection (>8 and >256) exercises the seen-map branch of UnavailableSelected.
	smallOpts := OptionSlice{{ID: "x", Label: "X"}, {ID: "y", Label: "Y", Disabled: true}}
	for _, n := range []int{12, 260} {
		ids := make([]string, 0, n)
		ids = append(ids, "x", "y", "ghost", "y", "ghost")
		for len(ids) < n {
			ids = append(ids, "m-"+strconv.Itoa(len(ids)))
		}
		got := UnavailableSelected(smallOpts, ids, missing, &scratch)
		if len(got) != n-3 || got[0].ID != "y" || got[1].ID != "ghost" {
			t.Fatalf("small-catalog n=%d: unexpected unavailable len=%d first=%+v", n, len(got), got[:min(2, len(got))])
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
	if q1.Empty() || !slices.Equal(q1.runes, q2.runes) || !cache.valid {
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
	unique := UniqueIndices(catalog, &scratch)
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
	if got := emptyQ.HighlightSpans("Hello", spans); len(got) != 1 || got[0] != (HighlightSpan{0, 5, false}) {
		t.Fatalf("empty query spans = %+v", got)
	}
	if got := CompileQuery("a").HighlightSpans("AbBa", spans); len(got) != 3 || !got[0].Matched || got[1].Matched || !got[2].Matched {
		t.Fatalf("single rune spans = %+v", got)
	}
	// Overlapping "aa" in "aaaa" coalesces into one matched span [0, 4).
	if got := CompileQuery("aa").HighlightSpans("aaaa", spans); len(got) != 1 || got[0] != (HighlightSpan{0, 4, true}) {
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
	missing := map[string]string{"missing": "Archived"}
	emptyQ := CompileQuery("")
	var qCache QueryCache
	nonEmptyQ := qCache.Compile("entry")

	var cat OptionCatalog = &opts
	var scratch IndexScratch
	// Warm up scratch buffers once.
	u := UniqueIndices(cat, &scratch)
	_ = FilterOptions(cat, u, nonEmptyQ, &scratch)
	_ = UnavailableSelected(cat, ids, missing, &scratch)
	lk := NewSelectedLookup(ids, &scratch)
	_ = lk.Contains("opt-1")
	lk.Release()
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
		_ = UniqueIndices(cat, &scratch)
	})
	checkZero("filter-options-empty", func() {
		_ = FilterOptions(cat, u, emptyQ, &scratch)
	})
	checkZero("filter-options-steady-state", func() {
		_ = FilterOptions(cat, u, nonEmptyQ, &scratch)
	})
	checkZero("selected-lookup-steady-state", func() {
		l := NewSelectedLookup(ids, &scratch)
		_ = l.Contains("opt-10")
		l.Release()
	})
	checkZero("unavailable-selected-steady-state", func() {
		_ = UnavailableSelected(cat, ids, missing, &scratch)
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
	unique := UniqueIndices(cat, &scratch)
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
