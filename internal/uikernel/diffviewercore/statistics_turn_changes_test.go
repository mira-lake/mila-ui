package diffviewercore_test

import (
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
)

func TestStatisticsFormattingAndCells(t *testing.T) {
	if diffviewercore.NormalizeStatsStatus(diffviewercore.StatsStatus(99)) != diffviewercore.StatsUnknown {
		t.Fatal("out-of-range status must normalize to StatsUnknown")
	}
	if diffviewercore.StatsStatusKey(diffviewercore.StatsComplete) != "inlineStatsComplete" ||
		diffviewercore.StatsStatusKey(diffviewercore.StatsStatus(99)) != "inlineStatsUnknown" {
		t.Fatal("unexpected StatsStatusKey")
	}
	if !diffviewercore.IsCountedStatus(diffviewercore.StatsComplete) || !diffviewercore.IsCountedStatus(diffviewercore.StatsPartial) ||
		diffviewercore.IsCountedStatus(diffviewercore.StatsBinary) {
		t.Fatal("unexpected IsCountedStatus")
	}

	if k, l := diffviewercore.CompactStatusShort(diffviewercore.StatsBinary, "Binary"); k != "inlineStatsBinaryShort" || l != "" {
		t.Fatalf("binary short = (%q, %q)", k, l)
	}
	if k, l := diffviewercore.CompactStatusShort(diffviewercore.StatsUncountable, "N/A"); k != "inlineStatsUncountableShort" || l != "" {
		t.Fatalf("uncountable short = (%q, %q)", k, l)
	}
	if k, l := diffviewercore.CompactStatusShort(diffviewercore.StatsUnknown, "Unknown"); k != "" || l != "—" {
		t.Fatalf("unknown short = (%q, %q)", k, l)
	}
	if k, l := diffviewercore.CompactStatusShort(diffviewercore.StatsPending, "Pending"); k != "" || l != "Pending" {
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
		if got := diffviewercore.CompactCount(tc.n); got != tc.want {
			t.Fatalf("CompactCount(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}

	if diffviewercore.GroupedCount("") != "" || diffviewercore.GroupedCount("123") != "123" || diffviewercore.GroupedCount("1234567") != "1,234,567" {
		t.Fatal("unexpected GroupedCount")
	}

	// StatsCells including overflow and minority sign preservation
	g, r := diffviewercore.StatsCells(0, 0)
	if g != 0 || r != 0 {
		t.Fatalf("0/0 cells = (%d,%d)", g, r)
	}
	g, r = diffviewercore.StatsCells(1, 1_000_000)
	if g != 1 || r != 4 {
		t.Fatalf("minority preservation failed: (%d,%d)", g, r)
	}
	g, r = diffviewercore.StatsCells(math.MaxUint64, math.MaxUint64)
	if g+r != 5 || g < 1 || r < 1 {
		t.Fatalf("MaxUint64 cells = (%d,%d)", g, r)
	}

	pendingCells := diffviewercore.ClassifyBarCells(10, 5, diffviewercore.StatsPending)
	wantPending := [5]diffviewercore.BarCellKind{
		diffviewercore.BarCellPendingBright, diffviewercore.BarCellEmpty,
		diffviewercore.BarCellPendingBright, diffviewercore.BarCellEmpty,
		diffviewercore.BarCellPendingBright,
	}
	if pendingCells != wantPending {
		t.Fatalf("pending cells = %+v", pendingCells)
	}
	compCells := diffviewercore.ClassifyBarCells(100, 100, diffviewercore.StatsComplete)
	if compCells[0] != diffviewercore.BarCellAdded || compCells[4] != diffviewercore.BarCellDeleted {
		t.Fatalf("complete cells = %+v", compCells)
	}

	// Visibility & count width & labels
	sa, sd := diffviewercore.StatsCountVisibility(0, 0, true)
	if !sa || !sd {
		t.Fatal("0/0 with OmitZero must still show both")
	}
	sa, sd = diffviewercore.StatsCountVisibility(0, 5, true)
	if sa || !sd {
		t.Fatal("0/+5 with OmitZero must hide added")
	}
	sa, sd = diffviewercore.StatsCountVisibility(5, 0, true)
	if !sa || sd {
		t.Fatal("5/0 with OmitZero must hide deleted")
	}
	if diffviewercore.ValidCountWidth(0) || diffviewercore.ValidCountWidth(-1) || diffviewercore.ValidCountWidth(float32(math.NaN())) || diffviewercore.ValidCountWidth(float32(math.Inf(1))) || !diffviewercore.ValidCountWidth(32) {
		t.Fatal("unexpected ValidCountWidth")
	}
	aLbl, dLbl := diffviewercore.FormatCountLabels(1500, 20, "1500", "20", diffviewercore.StatsCompact)
	if aLbl != "1k" || dLbl != "20" {
		t.Fatalf("compact labels = (%q, %q)", aLbl, dLbl)
	}
	aLbl, dLbl = diffviewercore.FormatCountLabels(1500, 20, "1500", "20", diffviewercore.StatsNumbers)
	if aLbl != "1500" || dLbl != "20" {
		t.Fatalf("number labels = (%q, %q)", aLbl, dLbl)
	}

	// FormatStatsValue
	sv := diffviewercore.FormatStatsValue(12, 3, diffviewercore.StatsPartial, "Partial")
	if !sv.Counted || sv.Value != "+12 −3" || sv.PrefixedValue != "≥ +12 −3" {
		t.Fatalf("partial StatsValue = %+v", sv)
	}
	svBin := diffviewercore.FormatStatsValue(12, 3, diffviewercore.StatsBinary, "Binary")
	if svBin.Counted || svBin.Value != "Binary" || svBin.PrefixedValue != "Binary" {
		t.Fatalf("binary StatsValue = %+v", svBin)
	}
}

func TestStatsAggregatorAndSaturatingAdd(t *testing.T) {
	sum, ov := diffviewercore.SaturatingAddUint64(math.MaxUint64-2, 5)
	if sum != math.MaxUint64 || !ov {
		t.Fatalf("overflow add = (%d, %v)", sum, ov)
	}

	var empty diffviewercore.StatsAggregator
	if _, _, _, ok := empty.Result(); ok {
		t.Fatal("empty aggregator should return ok=false")
	}

	// Complete + Binary stays Complete (binary files have no line counts)
	var cb diffviewercore.StatsAggregator
	cb.Add(10, 4, diffviewercore.StatsComplete)
	cb.Add(0, 0, diffviewercore.StatsBinary)
	add, del, st, ok := cb.Result()
	if !ok || add != 10 || del != 4 || st != diffviewercore.StatsComplete {
		t.Fatalf("complete+binary = (%d,%d,%v,%v)", add, del, st, ok)
	}

	// Complete + overflow degrades to Partial
	var ovAgg diffviewercore.StatsAggregator
	ovAgg.Add(math.MaxUint64, 1, diffviewercore.StatsComplete)
	ovAgg.Add(1, 2, diffviewercore.StatsComplete)
	add, del, st, ok = ovAgg.Result()
	if !ok || add != math.MaxUint64 || del != 3 || st != diffviewercore.StatsPartial {
		t.Fatalf("overflow aggregate = (%d,%d,%v,%v)", add, del, st, ok)
	}

	// Complete + Pending -> Partial; Partial alone sums with saturation
	var cp diffviewercore.StatsAggregator
	cp.Add(3, 1, diffviewercore.StatsComplete)
	cp.Add(0, 0, diffviewercore.StatsPending)
	if _, _, st, _ := cp.Result(); st != diffviewercore.StatsPartial {
		t.Fatalf("complete+pending status = %v, want Partial", st)
	}
	var partAgg diffviewercore.StatsAggregator
	partAgg.Add(5, 2, diffviewercore.StatsPartial)
	partAgg.Add(3, 4, diffviewercore.StatsPartial)
	if pa, pd, st, ok := partAgg.Result(); !ok || pa != 8 || pd != 6 || st != diffviewercore.StatsPartial {
		t.Fatalf("partial aggregate = (%d,%d,%v,%v)", pa, pd, st, ok)
	}

	// Non-counted precedence: Pending > Binary-only > Uncountable-only > Unknown
	var pOnly diffviewercore.StatsAggregator
	pOnly.Add(0, 0, diffviewercore.StatsBinary)
	pOnly.Add(0, 0, diffviewercore.StatsPending)
	if _, _, st, _ := pOnly.Result(); st != diffviewercore.StatsPending {
		t.Fatalf("pending precedence = %v", st)
	}
	var bOnly diffviewercore.StatsAggregator
	bOnly.Add(0, 0, diffviewercore.StatsBinary)
	if _, _, st, _ := bOnly.Result(); st != diffviewercore.StatsBinary {
		t.Fatalf("binary-only = %v", st)
	}
	var bu diffviewercore.StatsAggregator
	bu.Add(0, 0, diffviewercore.StatsBinary)
	bu.Add(0, 0, diffviewercore.StatsUncountable)
	if _, _, st, _ := bu.Result(); st != diffviewercore.StatsUncountable {
		t.Fatalf("binary+uncountable = %v", st)
	}
	var unk diffviewercore.StatsAggregator
	unk.Add(0, 0, diffviewercore.StatsUncountable)
	unk.Add(0, 0, diffviewercore.StatsUnknown)
	if _, _, st, _ := unk.Result(); st != diffviewercore.StatsUnknown {
		t.Fatalf("unknown fallback = %v", st)
	}
}

func TestTurnChangesIdentitiesDisclosureAndRows(t *testing.T) {
	// Kind classification
	if s := diffviewercore.ClassifyChangeKind(diffviewercore.FileModified, ""); s.Show {
		t.Fatal("modified kind must not show badge")
	}
	if s := diffviewercore.ClassifyChangeKind(diffviewercore.FileAdded, ""); !s.Show || s.Glyph != "A" || s.Tone != diffviewercore.KindToneSuccess {
		t.Fatalf("added spec = %+v", s)
	}
	if s := diffviewercore.ClassifyChangeKind(diffviewercore.FileDeleted, ""); !s.Show || s.Glyph != "D" || s.Tone != diffviewercore.KindToneDanger {
		t.Fatalf("deleted spec = %+v", s)
	}
	if s := diffviewercore.ClassifyChangeKind(diffviewercore.FileRenamed, "old.go"); !s.Show || s.Glyph != "R" || !s.HasPreviousPath {
		t.Fatalf("renamed spec = %+v", s)
	}

	// Disclosure map helpers
	var exp map[string]bool
	if diffviewercore.FileExpanded(exp, "a") {
		t.Fatal("nil map should be closed")
	}
	diffviewercore.SetFileExpanded(nil, "a", true)
	diffviewercore.SetFileExpanded(&exp, "", true)
	diffviewercore.ToggleFile(nil, "a")
	diffviewercore.ToggleFile(&exp, "")
	diffviewercore.ToggleFile(&exp, "a")
	if !diffviewercore.FileExpanded(exp, "a") {
		t.Fatal("expected a expanded")
	}
	diffviewercore.ToggleFile(&exp, "a")
	if diffviewercore.FileExpanded(exp, "a") || len(exp) != 0 {
		t.Fatal("expected a deleted on close")
	}
	diffviewercore.SetFileExpanded(&exp, "x", true)
	diffviewercore.CollapseFiles(exp)
	if len(exp) != 0 {
		t.Fatal("CollapseFiles should clear map")
	}

	// IdentityCache collision-freedom and warm-frame stability
	inputs := []diffviewercore.IdentityInput{
		{ID: "dup", Path: "a.go", Kind: diffviewercore.FileModified},
		{ID: "dup", Path: "b.go", Kind: diffviewercore.FileAdded},
		{ID: "a.go", Path: "c.go", Kind: diffviewercore.FileModified}, // collides with path-only below
		{ID: "", Path: "a.go", Kind: diffviewercore.FileModified},
		{ID: "", Path: "unique.go", Kind: diffviewercore.FileModified},
		{ID: "", Path: "", Kind: diffviewercore.FileModified},
		{ID: "", Path: "", Kind: diffviewercore.FileModified},
		{ID: "same", Path: "x.go", Kind: diffviewercore.FileModified},
		{ID: "same", Path: "x.go", Kind: diffviewercore.FileModified},
	}
	var idCache diffviewercore.IdentityCache
	keys := idCache.Sync(len(inputs), func(i int) diffviewercore.IdentityInput { return inputs[i] })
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
	keys2 := idCache.Sync(len(inputs), func(i int) diffviewercore.IdentityInput { return inputs[i] })
	if !slices.Equal(keys2, want) {
		t.Fatalf("warm identity mismatch: got %v, want %v", keys2, want)
	}
	shrunk := idCache.Sync(2, func(i int) diffviewercore.IdentityInput { return inputs[i] })
	if len(shrunk) != 2 || shrunk[0] == shrunk[1] {
		t.Fatalf("shrunk keys = %v", shrunk)
	}
	// Explicit caller ID matching K+"\x00occ#0" must not collide with disambiguated duplicates
	const dupBase = "\x00id:dup\x00path:a.go\x00prev:\x00kind:0"
	const craftedID = dupBase + "\x00occ#0"
	collisionRows := []diffviewercore.IdentityInput{
		{ID: "dup", Path: "a.go", Kind: diffviewercore.FileModified},
		{ID: "dup", Path: "a.go", Kind: diffviewercore.FileModified},
		{ID: craftedID, Path: "b.go", Kind: diffviewercore.FileModified},
	}
	var colCache diffviewercore.IdentityCache
	colKeys := colCache.Sync(len(collisionRows), func(i int) diffviewercore.IdentityInput { return collisionRows[i] })
	if len(colKeys) != 3 || colKeys[0] == colKeys[1] || colKeys[0] == colKeys[2] || colKeys[1] == colKeys[2] {
		t.Fatalf("occ#0 explicit ID collision: %q", colKeys)
	}
	if colKeys[2] != craftedID {
		t.Fatalf("explicit unique caller ID should be preserved: got %q, want %q", colKeys[2], craftedID)
	}
	var rowOpen map[string]bool
	for i, k := range colKeys {
		diffviewercore.ToggleFile(&rowOpen, k)
		for j, other := range colKeys {
			if diffviewercore.FileExpanded(rowOpen, other) != (i == j) {
				t.Fatalf("toggling row %d (%q) affected row %d (%q)", i, k, j, other)
			}
		}
		diffviewercore.ToggleFile(&rowOpen, k)
	}
	// Empty sync clears
	if empty := idCache.Sync(0, nil); empty != nil {
		t.Fatalf("empty sync = %v, want nil", empty)
	}

	// Titles, show-more, visibility, focus recovery
	if diffviewercore.ResolveTurnTitle(0, "Custom").Literal != "Custom" {
		t.Fatal("override title not preserved")
	}
	if diffviewercore.ResolveTurnTitle(0, "").Key != "turnChangesEmpty" ||
		diffviewercore.ResolveTurnTitle(1, "").Key != "turnChangesTitleSingle" ||
		diffviewercore.ResolveTurnTitle(3, "").Key != "turnChangesTitle" {
		t.Fatal("unexpected turn title keys")
	}
	if diffviewercore.ResolveShowMoreKey(true, 2) != "turnChangesShowLess" ||
		diffviewercore.ResolveShowMoreKey(false, 1) != "turnChangesShowMoreSingle" ||
		diffviewercore.ResolveShowMoreKey(false, 4) != "turnChangesShowMore" {
		t.Fatal("unexpected show-more keys")
	}

	vis := diffviewercore.ResolveTurnVisibility(5, 2, true, true, false, 0.6)
	if !vis.Disclosable || !vis.Expanded || !vis.BodyVisible || !vis.HasOverflow || vis.ShowingAll || vis.VisibleCount != 2 || vis.HiddenCount != 3 || math.Abs(float64(vis.BodyOpacity-0.5)) > 1e-5 {
		t.Fatalf("unexpected TurnVisibility: %+v", vis)
	}
	if rec := diffviewercore.ResolveTurnFocusRecovery([]string{"a", "b", "c"}, 2, "c", true, false, true, false, true, true, true); rec != diffviewercore.FocusRecoverToggleMore {
		t.Fatalf("folded row focus recovery = %v, want ToggleMore", rec)
	}
	if rec := diffviewercore.ResolveTurnFocusRecovery([]string{"a", "b", "c"}, 2, "gone", true, false, true, false, true, true, true); rec != diffviewercore.FocusRecoverHeader {
		t.Fatalf("deleted row focus recovery = %v, want Header", rec)
	}
	if rec := diffviewercore.ResolveTurnFocusRecovery([]string{"a", "b", "c"}, 2, "a", true, false, true, false, true, true, true); rec != diffviewercore.FocusRecoverNone {
		t.Fatalf("visible row focus recovery = %v, want None", rec)
	}

	// CountBounds + CountWidthCache
	var bounds diffviewercore.CountBounds
	bounds.Observe(0, 0, diffviewercore.StatsBinary)
	bounds.Observe(42, 1000, diffviewercore.StatsComplete)
	var cwCache diffviewercore.CountWidthCache
	measureCalls := 0
	measure := func(s string) float32 {
		measureCalls++
		return float32(len([]rune(s))) * 7
	}
	fk := diffviewercore.FontKey{Font: "sans", FontSize: 13, Zoom: 1}
	w1 := cwCache.Resolve(fk, bounds, measure)
	w2 := cwCache.Resolve(fk, bounds, measure)
	if w1 != 35 || w2 != 35 || measureCalls != 2 {
		t.Fatalf("CountWidthCache got (%v,%v) calls=%d", w1, w2, measureCalls)
	}

	// Path, tooltip, row measurements, preview height/opacity
	if diffviewercore.ResolvePreviewHeight(-1) != diffviewercore.DefaultPreviewHeight || diffviewercore.ResolvePreviewHeight(300) != 300 {
		t.Fatal("unexpected ResolvePreviewHeight")
	}
	if diffviewercore.PreviewDisclosureOpacity(0.1) != 0 || diffviewercore.PreviewDisclosureOpacity(1) != 1 || diffviewercore.PreviewDisclosureOpacity(float32(math.NaN())) != 0 {
		t.Fatal("unexpected PreviewDisclosureOpacity")
	}
	if diffviewercore.ListWidthChanged(400, 400.3) || !diffviewercore.ListWidthChanged(400, 401) || diffviewercore.ListWidthChanged(400, 0) || !diffviewercore.ListWidthChanged(float32(math.NaN()), 400) {
		t.Fatal("unexpected ListWidthChanged")
	}
	name, dir := diffviewercore.SplitChangePath(`ui\diffviewer\viewer.go`)
	if name != "viewer.go" || dir != "ui/diffviewer" {
		t.Fatalf("SplitChangePath = (%q, %q)", name, dir)
	}
	if diffviewercore.ResolveRowDisplayName("", "id-1", 0) != "id-1" || diffviewercore.ResolveRowDisplayName("", "", 2) != "#3" {
		t.Fatal("unexpected ResolveRowDisplayName")
	}
	if lit, needs := diffviewercore.ResolveFileTooltip(diffviewercore.FileModified, "a.go", ""); lit != "a.go" || needs {
		t.Fatalf("modified tooltip = (%q, %v)", lit, needs)
	}
	if lit, needs := diffviewercore.ResolveFileTooltip(diffviewercore.FileRenamed, "new.go", "old.go"); lit != "old.go → new.go" || needs {
		t.Fatalf("renamed tooltip = (%q, %v)", lit, needs)
	}
	if lit, needs := diffviewercore.ResolveFileTooltip(diffviewercore.FileRenamed, "", "old.go"); lit != "" || !needs {
		t.Fatalf("renamed without new path = (%q, %v)", lit, needs)
	}

	// RowMeasureCache: narrow, warm, wide, empty dir, unknown listWidth, font change, nil measure
	var rowCache diffviewercore.RowMeasureCache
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
	fk2 := diffviewercore.FontKey{Font: "mono", FontSize: 14, Zoom: 1.25}
	_, dwEmpty, dispEmpty, cutEmpty := rowCache.Resolve(fk2, "root.go", "", 400, 35, 6, 0, true, false, m, m)
	if dwEmpty != 0 || dispEmpty != "" || cutEmpty {
		t.Fatalf("empty dir RowMeasureCache = (%v, %q, %v)", dwEmpty, dispEmpty, cutEmpty)
	}
	// CompactDirectoryPath edge cases
	if d, cut := diffviewercore.CompactDirectoryPath("a/b", 40, 0, m); d != "a/b" || !cut {
		t.Fatalf("zero budget compact = (%q, %v)", d, cut)
	}
	if d, cut := diffviewercore.CompactDirectoryPath("a/b", 40, 10, nil); d != "a/b" || !cut {
		t.Fatalf("nil measure compact = (%q, %v)", d, cut)
	}
	if d, cut := diffviewercore.CompactDirectoryPath("", 0, 10, m); d != "" || cut {
		t.Fatalf("empty dir compact = (%q, %v)", d, cut)
	}
	if !diffviewercore.ShouldShowRowTooltip("a/b/viewer.go", "a/b", true, 72, 72, 24, 24, diffviewercore.FileModified, "") {
		t.Fatal("compacted dir must show tooltip")
	}
	if diffviewercore.ShouldShowRowTooltip("", "a/b", true, 72, 20, 24, 10, diffviewercore.FileRenamed, "old.go") {
		t.Fatal("empty tooltip must return false")
	}
	if diffviewercore.ShouldShowRowTooltip("viewer.go", "", false, 72, 100, 0, 0, diffviewercore.FileModified, "") {
		t.Fatal("complete non-renamed row should not show tooltip")
	}
}
