package diffviewercore

import (
	"math"
	"slices"
	"testing"
)

func TestStatisticsFormattingAndCells(t *testing.T) {
	if NormalizeStatsStatus(StatsStatus(99)) != StatsUnknown {
		t.Fatal("out-of-range status must normalize to StatsUnknown")
	}
	if StatsStatusKey(StatsComplete) != "inlineStatsComplete" ||
		StatsStatusKey(StatsStatus(99)) != "inlineStatsUnknown" {
		t.Fatal("unexpected StatsStatusKey")
	}
	if !IsCountedStatus(StatsComplete) || !IsCountedStatus(StatsPartial) ||
		IsCountedStatus(StatsBinary) {
		t.Fatal("unexpected IsCountedStatus")
	}

	if k, l := CompactStatusShort(StatsBinary, "Binary"); k != "inlineStatsBinaryShort" || l != "" {
		t.Fatalf("binary short = (%q, %q)", k, l)
	}
	if k, l := CompactStatusShort(StatsUncountable, "N/A"); k != "inlineStatsUncountableShort" || l != "" {
		t.Fatalf("uncountable short = (%q, %q)", k, l)
	}
	if k, l := CompactStatusShort(StatsUnknown, "Unknown"); k != "" || l != "—" {
		t.Fatalf("unknown short = (%q, %q)", k, l)
	}
	if k, l := CompactStatusShort(StatsPending, "Pending"); k != "" || l != "Pending" {
		t.Fatalf("pending short = (%q, %q)", k, l)
	}

	compactCases := []struct {
		n    uint64
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1k"},
		{1_500_000, "1M"},
		{2_000_000_000, "2G"},
		{3_000_000_000_000, "3T"},
		{4_000_000_000_000_000, "4P"},
		{5_000_000_000_000_000_000, "5E"},
		{math.MaxUint64, "18E"},
	}
	for _, tc := range compactCases {
		if got := CompactCount(tc.n); got != tc.want {
			t.Fatalf("CompactCount(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}

	if GroupedCount("") != "" || GroupedCount("123") != "123" || GroupedCount("1234567") != "1,234,567" {
		t.Fatal("unexpected GroupedCount")
	}

	// StatsCells including overflow and minority sign preservation
	g, r := StatsCells(0, 0)
	if g != 0 || r != 0 {
		t.Fatalf("0/0 cells = (%d,%d)", g, r)
	}
	g, r = StatsCells(1, 1_000_000)
	if g != 1 || r != 4 {
		t.Fatalf("minority preservation failed: (%d,%d)", g, r)
	}
	g, r = StatsCells(math.MaxUint64, math.MaxUint64)
	if g+r != 5 || g < 1 || r < 1 {
		t.Fatalf("MaxUint64 cells = (%d,%d)", g, r)
	}

	pendingCells := ClassifyBarCells(10, 5, StatsPending)
	wantPending := [5]BarCellKind{
		BarCellPendingBright, barCellEmpty,
		BarCellPendingBright, barCellEmpty,
		BarCellPendingBright,
	}
	if pendingCells != wantPending {
		t.Fatalf("pending cells = %+v", pendingCells)
	}
	compCells := ClassifyBarCells(100, 100, StatsComplete)
	if compCells[0] != BarCellAdded || compCells[4] != BarCellDeleted {
		t.Fatalf("complete cells = %+v", compCells)
	}

	// Visibility & count width & labels
	sa, sd := StatsCountVisibility(0, 0, true)
	if !sa || !sd {
		t.Fatal("0/0 with OmitZero must still show both")
	}
	sa, sd = StatsCountVisibility(0, 5, true)
	if sa || !sd {
		t.Fatal("0/+5 with OmitZero must hide added")
	}
	sa, sd = StatsCountVisibility(5, 0, true)
	if !sa || sd {
		t.Fatal("5/0 with OmitZero must hide deleted")
	}
	if ValidCountWidth(0) || ValidCountWidth(-1) || ValidCountWidth(float32(math.NaN())) || ValidCountWidth(float32(math.Inf(1))) || !ValidCountWidth(32) {
		t.Fatal("unexpected ValidCountWidth")
	}
	aLbl, dLbl := CountLabel(1500, "1500", true), CountLabel(20, "20", true)
	if aLbl != "1k" || dLbl != "20" {
		t.Fatalf("compact labels = (%q, %q)", aLbl, dLbl)
	}
	aLbl, dLbl = CountLabel(1500, "1500", false), CountLabel(20, "20", false)
	if aLbl != "1500" || dLbl != "20" {
		t.Fatalf("number labels = (%q, %q)", aLbl, dLbl)
	}

	// FormatStatsValue
	sv := FormatStatsValue(12, 3, StatsPartial, "Partial")
	if !sv.Counted || sv.Value != "+12 −3" || sv.PrefixedValue != "≥ +12 −3" {
		t.Fatalf("partial StatsValue = %+v", sv)
	}
	svBin := FormatStatsValue(12, 3, StatsBinary, "Binary")
	if svBin.Counted || svBin.Value != "Binary" || svBin.PrefixedValue != "Binary" {
		t.Fatalf("binary StatsValue = %+v", svBin)
	}
}

func TestStatsAggregatorAndSaturatingAdd(t *testing.T) {
	sum, ov := SaturatingAddUint64(math.MaxUint64-2, 5)
	if sum != math.MaxUint64 || !ov {
		t.Fatalf("overflow add = (%d, %v)", sum, ov)
	}

	var empty StatsAggregator
	if _, _, _, ok := empty.Result(); ok {
		t.Fatal("empty aggregator should return ok=false")
	}

	// Complete + Binary stays Complete (binary files have no line counts)
	var cb StatsAggregator
	cb.Add(10, 4, StatsComplete)
	cb.Add(0, 0, StatsBinary)
	add, del, st, ok := cb.Result()
	if !ok || add != 10 || del != 4 || st != StatsComplete {
		t.Fatalf("complete+binary = (%d,%d,%v,%v)", add, del, st, ok)
	}

	// Complete + overflow degrades to Partial
	var ovAgg StatsAggregator
	ovAgg.Add(math.MaxUint64, 1, StatsComplete)
	ovAgg.Add(1, 2, StatsComplete)
	add, del, st, ok = ovAgg.Result()
	if !ok || add != math.MaxUint64 || del != 3 || st != StatsPartial {
		t.Fatalf("overflow aggregate = (%d,%d,%v,%v)", add, del, st, ok)
	}

	// Complete + Pending -> Partial; Partial alone sums with saturation
	var cp StatsAggregator
	cp.Add(3, 1, StatsComplete)
	cp.Add(0, 0, StatsPending)
	if _, _, st, _ := cp.Result(); st != StatsPartial {
		t.Fatalf("complete+pending status = %v, want Partial", st)
	}
	var partAgg StatsAggregator
	partAgg.Add(5, 2, StatsPartial)
	partAgg.Add(3, 4, StatsPartial)
	if pa, pd, st, ok := partAgg.Result(); !ok || pa != 8 || pd != 6 || st != StatsPartial {
		t.Fatalf("partial aggregate = (%d,%d,%v,%v)", pa, pd, st, ok)
	}

	// Non-counted precedence: Pending > Binary-only > Uncountable-only > Unknown
	var pOnly StatsAggregator
	pOnly.Add(0, 0, StatsBinary)
	pOnly.Add(0, 0, StatsPending)
	if _, _, st, _ := pOnly.Result(); st != StatsPending {
		t.Fatalf("pending precedence = %v", st)
	}
	var bOnly StatsAggregator
	bOnly.Add(0, 0, StatsBinary)
	if _, _, st, _ := bOnly.Result(); st != StatsBinary {
		t.Fatalf("binary-only = %v", st)
	}
	var bu StatsAggregator
	bu.Add(0, 0, StatsBinary)
	bu.Add(0, 0, StatsUncountable)
	if _, _, st, _ := bu.Result(); st != StatsUncountable {
		t.Fatalf("binary+uncountable = %v", st)
	}
	var unk StatsAggregator
	unk.Add(0, 0, StatsUncountable)
	unk.Add(0, 0, StatsUnknown)
	if _, _, st, _ := unk.Result(); st != StatsUnknown {
		t.Fatalf("unknown fallback = %v", st)
	}
}

func TestTurnChangesIdentitiesDisclosureAndRows(t *testing.T) {
	// Kind classification
	if s := ClassifyChangeKind(fileModified, ""); s.Show {
		t.Fatal("modified kind must not show badge")
	}
	if s := ClassifyChangeKind(FileAdded, ""); !s.Show || s.Glyph != "A" || s.Tone != KindToneSuccess {
		t.Fatalf("added spec = %+v", s)
	}
	if s := ClassifyChangeKind(FileDeleted, ""); !s.Show || s.Glyph != "D" || s.Tone != KindToneDanger {
		t.Fatalf("deleted spec = %+v", s)
	}
	if s := ClassifyChangeKind(FileRenamed, "old.go"); !s.Show || s.Glyph != "R" || !s.HasPreviousPath {
		t.Fatalf("renamed spec = %+v", s)
	}

	// Disclosure map helpers
	var exp map[string]bool
	if FileExpanded(exp, "a") {
		t.Fatal("nil map should be closed")
	}
	SetFileExpanded(nil, "a", true)
	SetFileExpanded(&exp, "", true)
	ToggleFile(nil, "a")
	ToggleFile(&exp, "")
	ToggleFile(&exp, "a")
	if !FileExpanded(exp, "a") {
		t.Fatal("expected a expanded")
	}
	ToggleFile(&exp, "a")
	if FileExpanded(exp, "a") || len(exp) != 0 {
		t.Fatal("expected a deleted on close")
	}
	SetFileExpanded(&exp, "x", true)
	CollapseFiles(exp)
	if len(exp) != 0 {
		t.Fatal("CollapseFiles should clear map")
	}

	// IdentityCache collision-freedom and warm-frame stability
	inputs := []IdentityInput{
		{ID: "dup", Path: "a.go", Kind: fileModified},
		{ID: "dup", Path: "b.go", Kind: FileAdded},
		{ID: "a.go", Path: "c.go", Kind: fileModified}, // collides with path-only below
		{ID: "", Path: "a.go", Kind: fileModified},
		{ID: "", Path: "unique.go", Kind: fileModified},
		{ID: "", Path: "", Kind: fileModified},
		{ID: "", Path: "", Kind: fileModified},
		{ID: "same", Path: "x.go", Kind: fileModified},
		{ID: "same", Path: "x.go", Kind: fileModified},
	}
	var idCache IdentityCache
	keys := idCache.Sync(len(inputs), func(i int) IdentityInput { return inputs[i] })
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		if k == "" || seen[k] {
			t.Fatalf("invalid or duplicate key %q in %v", k, keys)
		}
		seen[k] = true
	}
	if keys[2] != "a.go" || keys[4] != "unique.go" {
		t.Fatalf("unique ID/path should keep exact caller string: %v", keys)
	}
	// Warm hit returns identical keys; shrinking reuses buffers and clears tail
	want := append([]string(nil), keys...)
	keys2 := idCache.Sync(len(inputs), func(i int) IdentityInput { return inputs[i] })
	if !slices.Equal(keys2, want) {
		t.Fatalf("warm identity mismatch: got %v, want %v", keys2, want)
	}
	shrunk := idCache.Sync(2, func(i int) IdentityInput { return inputs[i] })
	if len(shrunk) != 2 || shrunk[0] == shrunk[1] {
		t.Fatalf("shrunk keys = %v", shrunk)
	}
	// Explicit caller ID matching K+"\x00occ#0" must not collide with disambiguated duplicates
	const dupBase = "\x00id:dup\x00path:a.go\x00prev:\x00kind:0"
	const craftedID = dupBase + "\x00occ#0"
	collisionRows := []IdentityInput{
		{ID: "dup", Path: "a.go", Kind: fileModified},
		{ID: "dup", Path: "a.go", Kind: fileModified},
		{ID: craftedID, Path: "b.go", Kind: fileModified},
	}
	var colCache IdentityCache
	colKeys := colCache.Sync(len(collisionRows), func(i int) IdentityInput { return collisionRows[i] })
	if len(colKeys) != 3 || colKeys[0] == colKeys[1] || colKeys[0] == colKeys[2] || colKeys[1] == colKeys[2] {
		t.Fatalf("occ#0 explicit ID collision: %q", colKeys)
	}
	if colKeys[2] != craftedID {
		t.Fatalf("explicit unique caller ID should be preserved: got %q, want %q", colKeys[2], craftedID)
	}
	var rowOpen map[string]bool
	for i, k := range colKeys {
		ToggleFile(&rowOpen, k)
		for j, other := range colKeys {
			if FileExpanded(rowOpen, other) != (i == j) {
				t.Fatalf("toggling row %d (%q) affected row %d (%q)", i, k, j, other)
			}
		}
		ToggleFile(&rowOpen, k)
	}
	// Empty sync clears
	if empty := idCache.Sync(0, nil); empty != nil {
		t.Fatalf("empty sync = %v, want nil", empty)
	}

	// Titles, show-more, visibility, focus recovery
	if ResolveTurnTitle(0, "Custom").Literal != "Custom" {
		t.Fatal("override title not preserved")
	}
	if ResolveTurnTitle(0, "").Key != "turnChangesEmpty" ||
		ResolveTurnTitle(1, "").Key != "turnChangesTitleSingle" ||
		ResolveTurnTitle(3, "").Key != "turnChangesTitle" {
		t.Fatal("unexpected turn title keys")
	}
	if ResolveShowMoreKey(true, 2) != "turnChangesShowLess" ||
		ResolveShowMoreKey(false, 1) != "turnChangesShowMoreSingle" ||
		ResolveShowMoreKey(false, 4) != "turnChangesShowMore" {
		t.Fatal("unexpected show-more keys")
	}

	vis := ResolveTurnVisibility(5, 2, true, true, false, 0.6)
	if !vis.Disclosable || !vis.Expanded || !vis.BodyVisible || !vis.HasOverflow || vis.ShowingAll || vis.VisibleCount != 2 || vis.HiddenCount != 3 || math.Abs(float64(vis.BodyOpacity-0.5)) > 1e-5 {
		t.Fatalf("unexpected TurnVisibility: %+v", vis)
	}
	if rec := ResolveTurnFocusRecovery([]string{"a", "b", "c"}, 2, "c", true, false, true, false, true, true, true); rec != FocusRecoverToggleMore {
		t.Fatalf("folded row focus recovery = %v, want ToggleMore", rec)
	}
	if rec := ResolveTurnFocusRecovery([]string{"a", "b", "c"}, 2, "gone", true, false, true, false, true, true, true); rec != FocusRecoverHeader {
		t.Fatalf("deleted row focus recovery = %v, want Header", rec)
	}
	if rec := ResolveTurnFocusRecovery([]string{"a", "b", "c"}, 2, "a", true, false, true, false, true, true, true); rec != FocusRecoverNone {
		t.Fatalf("visible row focus recovery = %v, want None", rec)
	}

	// CountBounds + CountWidthCache
	var bounds CountBounds
	bounds.Observe(0, 0, StatsBinary)
	bounds.Observe(42, 1000, StatsComplete)
	var cwCache CountWidthCache
	measureCalls := 0
	measure := func(s string) float32 {
		measureCalls++
		return float32(len([]rune(s))) * 7
	}
	fk := FontKey{Font: "sans", FontSize: 13, Zoom: 1}
	w1 := cwCache.Resolve(fk, bounds, measure)
	w2 := cwCache.Resolve(fk, bounds, measure)
	if w1 != 35 || w2 != 35 || measureCalls != 2 {
		t.Fatalf("CountWidthCache got (%v,%v) calls=%d", w1, w2, measureCalls)
	}

	// Path, tooltip, row measurements, preview height
	if ResolvePreviewHeight(-1) != DefaultPreviewHeight || ResolvePreviewHeight(300) != 300 {
		t.Fatal("unexpected ResolvePreviewHeight")
	}
	name, dir := SplitChangePath(`ui\diffviewer\viewer.go`)
	if name != "viewer.go" || dir != "ui/diffviewer" {
		t.Fatalf("SplitChangePath = (%q, %q)", name, dir)
	}
	if ResolveRowDisplayName("", "id-1", 0) != "id-1" || ResolveRowDisplayName("", "", 2) != "#3" {
		t.Fatal("unexpected ResolveRowDisplayName")
	}
	if lit, needs := ResolveFileTooltip(fileModified, "a.go", ""); lit != "a.go" || needs {
		t.Fatalf("modified tooltip = (%q, %v)", lit, needs)
	}
	if lit, needs := ResolveFileTooltip(FileRenamed, "new.go", "old.go"); lit != "old.go → new.go" || needs {
		t.Fatalf("renamed tooltip = (%q, %v)", lit, needs)
	}
	if lit, needs := ResolveFileTooltip(FileRenamed, "", "old.go"); lit != "" || !needs {
		t.Fatalf("renamed without new path = (%q, %v)", lit, needs)
	}

	// RowMeasureCache: narrow, warm, wide, empty dir, unknown listWidth, font change, nil measure
	var rowCache RowMeasureCache
	mCalls := 0
	m := func(s string) float32 {
		mCalls++
		return float32(len([]rune(s))) * 8
	}
	nw, dw, dispDir, cut := rowCache.Resolve(fk, "viewer.go", "a/b/c/d/e/f", 300, 35, 6, 1, false, true, m, m)
	if nw != 72 || dw != 88 || !cut || dispDir == "a/b/c/d/e/f" {
		t.Fatalf("RowMeasureCache narrow = (%v, %v, %q, %v)", nw, dw, dispDir, cut)
	}
	prevCalls := mCalls
	_, _, dispDir2, cut2 := rowCache.Resolve(fk, "viewer.go", "a/b/c/d/e/f", 300.2, 35, 6, 1, false, true, m, m)
	if mCalls != prevCalls || dispDir2 != dispDir || cut2 != cut {
		t.Fatalf("warm RowMeasureCache should not re-measure: calls %d->%d", prevCalls, mCalls)
	}
	// Wide listWidth fits full directory
	_, _, dispWide, cutWide := rowCache.Resolve(fk, "viewer.go", "a/b/c/d/e/f", 800, 35, 6, 1, false, true, m, m)
	if cutWide || dispWide != "a/b/c/d/e/f" {
		t.Fatalf("wide RowMeasureCache = (%q, %v)", dispWide, cutWide)
	}
	// Unknown listWidth (-1 budget) keeps full directory
	_, _, dispUnknown, cutUnknown := rowCache.Resolve(fk, "viewer.go", "a/b/c/d/e/f", 0, 35, 6, 1, false, true, m, m)
	if cutUnknown || dispUnknown != "a/b/c/d/e/f" {
		t.Fatalf("unknown width RowMeasureCache = (%q, %v)", dispUnknown, cutUnknown)
	}
	// Font change and empty dir
	fk2 := FontKey{Font: "mono", FontSize: 14, Zoom: 1.25}
	_, dwEmpty, dispEmpty, cutEmpty := rowCache.Resolve(fk2, "root.go", "", 400, 35, 6, 0, true, false, m, m)
	if dwEmpty != 0 || dispEmpty != "" || cutEmpty {
		t.Fatalf("empty dir RowMeasureCache = (%v, %q, %v)", dwEmpty, dispEmpty, cutEmpty)
	}
	// CompactDirectoryPath edge cases
	if d, cut := CompactDirectoryPath("a/b", 40, 0, m); d != "a/b" || !cut {
		t.Fatalf("zero budget compact = (%q, %v)", d, cut)
	}
	if d, cut := CompactDirectoryPath("a/b", 40, 10, nil); d != "a/b" || !cut {
		t.Fatalf("nil measure compact = (%q, %v)", d, cut)
	}
	if d, cut := CompactDirectoryPath("", 0, 10, m); d != "" || cut {
		t.Fatalf("empty dir compact = (%q, %v)", d, cut)
	}
	if !ShouldShowRowTooltip("a/b/viewer.go", "a/b", true, 72, 72, 24, 24, fileModified, "") {
		t.Fatal("compacted dir must show tooltip")
	}
	if ShouldShowRowTooltip("", "a/b", true, 72, 20, 24, 10, FileRenamed, "old.go") {
		t.Fatal("empty tooltip must return false")
	}
	if ShouldShowRowTooltip("viewer.go", "", false, 72, 100, 0, 0, fileModified, "") {
		t.Fatal("complete non-renamed row should not show tooltip")
	}
}
