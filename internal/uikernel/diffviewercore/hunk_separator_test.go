package diffviewercore_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
)

func TestModelNormalizationAndFlags(t *testing.T) {
	lr := diffviewercore.LineRange{Side: diffviewercore.SideOld, Start: 3, End: 5}
	if !lr.Contains(diffviewercore.SideOld, 3) || !lr.Contains(diffviewercore.SideOld, 5) {
		t.Fatal("expected endpoints to be contained")
	}
	if lr.Contains(diffviewercore.SideOld, 2) || lr.Contains(diffviewercore.SideOld, 6) || lr.Contains(diffviewercore.SideNew, 4) {
		t.Fatal("unexpected containment outside range or wrong side")
	}

	for _, bad := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if got := diffviewercore.ResolveViewerHeight(bad); got != diffviewercore.DefaultViewerHeight {
			t.Fatalf("ResolveViewerHeight(%v) = %v, want %v", bad, got, diffviewercore.DefaultViewerHeight)
		}
	}
	if got := diffviewercore.ResolveViewerHeight(480); got != 480 {
		t.Fatalf("ResolveViewerHeight(480) = %v, want 480", got)
	}

	if got := diffviewercore.ContextLines(-5); got != 0 {
		t.Fatalf("ContextLines(-5) = %d, want 0", got)
	}
	if got := diffviewercore.ContextLines(0); got != 3 {
		t.Fatalf("ContextLines(0) = %d, want 3", got)
	}
	if got := diffviewercore.ContextLines(7); got != 7 {
		t.Fatalf("ContextLines(7) = %d, want 7", got)
	}

	if !diffviewercore.NeedUnifiedWordTint(diffviewercore.LayoutUnified, diffviewercore.IndicatorsClassic) {
		t.Fatal("expected unified classic to need word tint")
	}
	if diffviewercore.NeedUnifiedWordTint(diffviewercore.LayoutUnified, diffviewercore.IndicatorsBars) ||
		diffviewercore.NeedUnifiedWordTint(diffviewercore.LayoutSplit, diffviewercore.IndicatorsClassic) {
		t.Fatal("unexpected word tint requirement")
	}

	if capStr, ok := diffviewercore.FormatVersionCaption("", ""); ok || capStr != "" {
		t.Fatalf("empty titles should return false, got %q %v", capStr, ok)
	}
	if capStr, ok := diffviewercore.FormatVersionCaption("a.go", "b.go"); !ok || capStr != "a.go → b.go" {
		t.Fatalf("FormatVersionCaption = (%q, %v)", capStr, ok)
	}

	flags := diffviewercore.EvaluateRenderFlags(
		diffviewercore.LayoutSplit, diffviewercore.IndicatorsClassic, diffviewercore.InlineWord,
		false, false, false, false, true, false, 0, 12,
	)
	if !flags.NeedGutter || !flags.NeedEmptyOldFiller || !flags.NeedClassicSplitWords || !flags.NeedStats || flags.EmptyDiff {
		t.Fatalf("unexpected flags for added file split classic: %+v", flags)
	}
	emptyFlags := diffviewercore.EvaluateRenderFlags(
		diffviewercore.LayoutUnified, diffviewercore.IndicatorsBars, diffviewercore.InlineNone,
		true, true, true, false, true, false, 0, 0,
	)
	if emptyFlags.NeedGutter || emptyFlags.NeedEmptyOldFiller || emptyFlags.NeedClassicSplitWords || emptyFlags.NeedStats || !emptyFlags.EmptyDiff {
		t.Fatalf("unexpected flags for empty no-bg diff: %+v", emptyFlags)
	}
}

func TestStatsCacheLifecycle(t *testing.T) {
	var c diffviewercore.StatsCache
	if !c.NeedsUpdate(1, 1, false) {
		t.Fatal("uncached StatsCache must need update")
	}
	c.MarkComparing()
	if !c.Comparing || c.Cached || c.Count != 0 {
		t.Fatalf("unexpected state after MarkComparing: %+v", c)
	}
	if !c.ShouldInvalidateToolbar(false, 0, false) {
		t.Fatal("expected toolbar invalidation on comparing start")
	}
	hunks := []diffviewercore.Hunk{{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 2}}
	c.Commit(2, 3, true, hunks, 2, -1)
	if c.NeedsUpdate(2, 3, true) {
		t.Fatal("warm StatsCache should not need update")
	}
	if !c.NeedsUpdate(2, 3, false) || !c.NeedsUpdate(2, 4, true) || !c.NeedsUpdate(3, 3, true) {
		t.Fatal("version or editability change must invalidate StatsCache")
	}
	if c.Count != 1 || c.Added != 2 || c.Deleted != 0 {
		t.Fatalf("unexpected committed counts: %+v", c)
	}
	if !c.ShouldInvalidateToolbar(false, 0, false) {
		t.Fatal("expected toolbar invalidation when attaching with hunks")
	}
	c.Attached = true
	if c.ShouldInvalidateToolbar(true, 1, false) {
		t.Fatal("steady toolbar should not invalidate")
	}
	c.Reset()
	if c.Cached || c.Attached || c.Comparing || len(c.Hunks) != 0 || c.Count != 0 {
		t.Fatalf("Reset did not clear cache: %+v", c)
	}
}

func TestComputeHunkNavAndCounter(t *testing.T) {
	cases := []struct {
		name      string
		attached  bool
		comparing bool
		count     int
		current   int
		inside    bool
		wantPrev  int
		wantNext  int
		wantDisp  int
		disPrev   bool
		disNext   bool
	}{
		{"detached", false, false, 3, 1, true, -1, 0, 0, true, false},
		{"comparing", true, true, 3, 1, true, -1, 0, 0, true, true},
		{"empty", true, false, 0, 0, false, -1, 0, 0, true, true},
		{"before-first", true, false, 3, -1, false, -1, 0, 0, true, false},
		{"inside-first", true, false, 3, 0, true, -1, 1, 1, true, false},
		{"between-0-and-1", true, false, 3, 0, false, 0, 1, 1, false, false},
		{"inside-middle", true, false, 3, 1, true, 0, 2, 2, false, false},
		{"inside-last", true, false, 3, 2, true, 1, 3, 3, false, true},
		{"after-last", true, false, 3, 2, false, 2, 3, 3, false, true},
		{"extreme-overflow-current", true, false, 2, math.MaxInt, false, 1, 2, 2, false, true},
		{"negative-current", true, false, 2, -99, true, -1, 0, 0, true, false},
		{"negative-count", true, false, -4, 0, false, -1, 0, 0, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nav := diffviewercore.ComputeHunkNav(tc.attached, tc.comparing, tc.count, tc.current, tc.inside)
			if nav.Previous != tc.wantPrev || nav.Next != tc.wantNext || nav.DisplayCurrent != tc.wantDisp ||
				nav.DisablePrevious != tc.disPrev || nav.DisableNext != tc.disNext {
				t.Fatalf("got %+v, want prev=%d next=%d disp=%d disPrev=%v disNext=%v",
					nav, tc.wantPrev, tc.wantNext, tc.wantDisp, tc.disPrev, tc.disNext)
			}
		})
	}
	if got := diffviewercore.FormatHunkCounter(2, 10); got != "2 / 10" {
		t.Fatalf("FormatHunkCounter(2, 10) = %q", got)
	}
}

func TestHunkVerticalBandAndHighlight(t *testing.T) {
	lineTop := func(side diffviewercore.Side, line int) float64 {
		if side == diffviewercore.SideOld {
			return float64(line) * 20
		}
		return float64(line)*20 + 5
	}
	// Unified modification
	top, bot, ok := diffviewercore.HunkVerticalBand(diffviewercore.LayoutUnified, diffviewercore.Hunk{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 3}, lineTop)
	if !ok || top != 20 || bot != 65 {
		t.Fatalf("unified mod band = (%v, %v, %v), want (20, 65, true)", top, bot, ok)
	}
	// Unified deletion only
	top, bot, ok = diffviewercore.HunkVerticalBand(diffviewercore.LayoutUnified, diffviewercore.Hunk{OldStart: 2, OldEnd: 4, NewStart: 2, NewEnd: 2}, lineTop)
	if !ok || top != 40 || bot != 45 {
		t.Fatalf("unified del band = (%v, %v, %v), want (40, 45, true)", top, bot, ok)
	}
	// Unified insertion only
	top, bot, ok = diffviewercore.HunkVerticalBand(diffviewercore.LayoutUnified, diffviewercore.Hunk{OldStart: 2, OldEnd: 2, NewStart: 2, NewEnd: 4}, lineTop)
	if !ok || top != 45 || bot != 85 {
		t.Fatalf("unified ins band = (%v, %v, %v), want (45, 85, true)", top, bot, ok)
	}
	// Split modification
	top, bot, ok = diffviewercore.HunkVerticalBand(diffviewercore.LayoutSplit, diffviewercore.Hunk{OldStart: 1, OldEnd: 3, NewStart: 1, NewEnd: 2}, lineTop)
	if !ok || top != 20 || bot != 60 {
		t.Fatalf("split mod band = (%v, %v, %v), want (20, 60, true)", top, bot, ok)
	}
	// Empty / malformed / nil lineTop / non-finite lineTop
	if _, _, ok := diffviewercore.HunkVerticalBand(diffviewercore.LayoutSplit, diffviewercore.Hunk{}, lineTop); ok {
		t.Fatal("empty hunk should not have band")
	}
	if _, _, ok := diffviewercore.HunkVerticalBand(diffviewercore.LayoutUnified, diffviewercore.Hunk{OldStart: 0, OldEnd: 1}, nil); ok {
		t.Fatal("nil lineTop should return false")
	}
	nanTop := func(diffviewercore.Side, int) float64 { return math.NaN() }
	if _, _, ok := diffviewercore.HunkVerticalBand(diffviewercore.LayoutUnified, diffviewercore.Hunk{OldStart: 0, OldEnd: 1}, nanTop); ok {
		t.Fatal("NaN lineTop should return false in unified")
	}
	if _, _, ok := diffviewercore.HunkVerticalBand(diffviewercore.LayoutSplit, diffviewercore.Hunk{OldStart: 0, OldEnd: 1}, nanTop); ok {
		t.Fatal("NaN lineTop should return false in split")
	}
	invertedTop := func(side diffviewercore.Side, line int) float64 { return float64(100 - line*10) }
	top, bot, ok = diffviewercore.HunkVerticalBand(diffviewercore.LayoutUnified, diffviewercore.Hunk{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 2}, invertedTop)
	if !ok || bot != top {
		t.Fatalf("inverted band should clamp bottom to top, got (%v, %v, %v)", top, bot, ok)
	}
	top, bot, ok = diffviewercore.HunkVerticalBand(diffviewercore.LayoutSplit, diffviewercore.Hunk{OldStart: 0, OldEnd: 2}, invertedTop)
	if !ok || top != 100 || bot != 100 {
		t.Fatalf("split inverted band = (%v, %v, %v), want (100, 100, true)", top, bot, ok)
	}

	// Highlight LTR & RTL, zero height, clipping, offscreen
	stage := diffviewercore.Rect{X: 10, Y: 20, W: 300, H: 100}
	hl, ok := diffviewercore.ComputeActiveHunkHighlight(50, 90, 20, stage, false)
	if !ok || !hl.ShowTopEdge || hl.TopEdgeY != 50 || !hl.ShowBottomEdge || hl.BottomEdgeY != 89 || hl.Rail != (diffviewercore.Rect{X: 10, Y: 50, W: 3, H: 40}) {
		t.Fatalf("unexpected LTR highlight: %+v ok=%v", hl, ok)
	}
	hlRTL, ok := diffviewercore.ComputeActiveHunkHighlight(50, 50, 20, stage, true)
	if !ok || hlRTL.Rail.X != 307 || hlRTL.Rail.H != 2 {
		t.Fatalf("unexpected RTL zero-height highlight: %+v ok=%v", hlRTL, ok)
	}
	if _, ok := diffviewercore.ComputeActiveHunkHighlight(200, 240, 0, stage, false); ok {
		t.Fatal("offscreen highlight should return false")
	}
	if _, ok := diffviewercore.ComputeActiveHunkHighlight(math.NaN(), 50, 0, stage, false); ok {
		t.Fatal("NaN highlight should return false")
	}
}

func TestHunkBarStateAndGeometry(t *testing.T) {
	var bar diffviewercore.HunkBarState
	bar.Clear()
	h0 := diffviewercore.Hunk{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 3}

	// Disabled clears
	res := bar.Sync(false, false, true, 1, 1, diffviewercore.LayoutSplit, false, true, 0, h0)
	if res.Keep || !res.Cleared {
		t.Fatalf("disabled sync = %+v", res)
	}
	// Observed activates
	res = bar.Sync(true, false, true, 1, 1, diffviewercore.LayoutSplit, false, true, 0, h0)
	if !res.Keep || !res.ResetGrace || res.Cleared || !bar.Active || bar.Index != 0 {
		t.Fatalf("activate sync = %+v bar=%+v", res, bar)
	}
	// Unobserved without pointer down keeps bar
	res = bar.Sync(true, false, true, 1, 1, diffviewercore.LayoutSplit, false, false, 0, diffviewercore.Hunk{})
	if !res.Keep || res.ResetGrace || res.Cleared {
		t.Fatalf("sticky keep sync = %+v", res)
	}
	// Version mismatch with no new observed clears
	res = bar.Sync(true, false, true, 2, 1, diffviewercore.LayoutSplit, false, false, 0, diffviewercore.Hunk{})
	if res.Keep || !res.Cleared || bar.Active {
		t.Fatalf("version mismatch sync = %+v bar=%+v", res, bar)
	}
	// Re-activate, mark pointer down, unobserved dismisses
	bar.Sync(true, false, true, 2, 1, diffviewercore.LayoutSplit, false, true, 1, h0)
	bar.MarkPointerDown()
	res = bar.Sync(true, false, true, 2, 1, diffviewercore.LayoutSplit, false, false, 0, diffviewercore.Hunk{})
	if res.Keep || !res.Cleared || bar.Active {
		t.Fatalf("pointer-down dismiss sync = %+v", res)
	}

	// Geometry
	g := diffviewercore.ComputeHunkBarGeometry(40, 80, 10, 0, 200, false, false)
	if !g.Visible || g.Y != 32 || g.RightInset != 20 {
		t.Fatalf("tall geometry = %+v", g)
	}
	gShort := diffviewercore.ComputeHunkBarGeometry(40, 50, 10, 200, 340, true, true)
	if !gShort.Visible || gShort.Y != 30 || gShort.RightInset != 6 {
		t.Fatalf("short fitContent geometry = %+v", gShort)
	}
	if off := diffviewercore.ComputeHunkBarGeometry(0, 10, 50, 200, 200, false, false); off.Visible {
		t.Fatalf("offscreen above should hide: %+v", off)
	}
	if off := diffviewercore.ComputeHunkBarGeometry(300, 320, 0, 200, 200, false, false); off.Visible {
		t.Fatalf("offscreen below should hide: %+v", off)
	}
	if bad := diffviewercore.ComputeHunkBarGeometry(math.NaN(), 20, 0, 200, 200, false, false); bad.Visible {
		t.Fatalf("NaN geometry should hide: %+v", bad)
	}
}

func TestSeparatorStateAndScopeHints(t *testing.T) {
	var sep diffviewercore.SeparatorState
	if sep.BeginFrame(diffviewercore.LayoutSplit, false, 3) {
		t.Fatal("initial frame should not trigger transition")
	}
	if hide, req := sep.ShouldHide(false, 10); hide || req {
		t.Fatalf("steady collapsed should not hide: (%v, %v)", hide, req)
	}
	// Changing layout triggers transition
	if !sep.BeginFrame(diffviewercore.LayoutUnified, false, 3) {
		t.Fatal("layout change must request layout frame")
	}
	if hide, req := sep.ShouldHide(false, 10); !hide || !req {
		t.Fatalf("transition frame must hide and request frame: (%v, %v)", hide, req)
	}
	// Next frame settles
	if sep.BeginFrame(diffviewercore.LayoutUnified, false, 3) {
		t.Fatal("steady frame after transition should not request frame")
	}
	// ExpandAll steady sync requests layout frame only once
	sep.BeginFrame(diffviewercore.LayoutUnified, true, 3)
	sep.BeginFrame(diffviewercore.LayoutUnified, true, 3)
	if hide, req := sep.ShouldHide(true, 5); !hide || !req {
		t.Fatalf("first expandAll sync should hide and request frame: (%v, %v)", hide, req)
	}
	if hide, req := sep.ShouldHide(true, 5); !hide || req {
		t.Fatalf("second expandAll sync should hide without re-requesting: (%v, %v)", hide, req)
	}
	// Manual MarkTransition & MarkExpandedThisBuild & Reset
	sep.Reset()
	sep.MarkExpandedThisBuild()
	if hide, req := sep.ShouldHide(false, 5); !hide || !req {
		t.Fatalf("ExpandedThisBuild must hide and request frame: (%v, %v)", hide, req)
	}
	sep.Reset()
	sep.MarkTransition()
	if hide, req := sep.ShouldHide(false, 0); !hide || !req {
		t.Fatalf("MarkTransition must hide: (%v, %v)", hide, req)
	}

	// Chevrons, actions, and reserve
	if got := diffviewercore.ClassifySeparatorChevrons(true, false, 20, 10); got != diffviewercore.SeparatorChevronUp {
		t.Fatalf("first chevron = %v", got)
	}
	if got := diffviewercore.ClassifySeparatorChevrons(false, true, 20, 10); got != diffviewercore.SeparatorChevronDown {
		t.Fatalf("last chevron = %v", got)
	}
	if got := diffviewercore.ClassifySeparatorChevrons(false, false, 8, 10); got != diffviewercore.SeparatorChevronAll {
		t.Fatalf("small gap chevron = %v", got)
	}
	if got := diffviewercore.ClassifySeparatorChevrons(false, false, 20, 10); got != diffviewercore.SeparatorChevronBoth {
		t.Fatalf("interior gap chevron = %v", got)
	}
	if diffviewercore.ResolveSeparatorAction(diffviewercore.SeparatorExpandUp, false) != diffviewercore.SeparatorExpandUp {
		t.Fatal("non-shift should preserve action")
	}
	if diffviewercore.ResolveSeparatorAction(diffviewercore.SeparatorExpandUp, true) != diffviewercore.SeparatorExpandAll {
		t.Fatal("shift should upgrade to expand all")
	}
	l1, r1 := diffviewercore.ScopeHintReserve(4, 2, 4, 6, 80, true, false, 20, 10)
	l2, r2 := diffviewercore.ScopeHintReserve(4, 2, 4, 6, 80, false, false, 20, 10)
	if r1 != 10 || r2 != 10 || l2 <= l1 {
		t.Fatalf("unexpected scope hint reserve: single=(%v,%v) dual=(%v,%v)", l1, r1, l2, r2)
	}

	// ScopeGapTracker
	var tracker diffviewercore.ScopeGapTracker
	if tracker.Observe(1, 1, 3, 15) {
		t.Fatal("initial observe should not report expanded")
	}
	if tracker.Observe(1, 1, 3, 15) {
		t.Fatal("same line count should not report expanded")
	}
	if !tracker.Observe(1, 1, 3, 10) {
		t.Fatal("changed line count must report expanded")
	}
	if tracker.Observe(1, 2, 3, 10) {
		t.Fatal("new version must reset baseline")
	}

	// ScopeHintCache: unique gap, duplicate gap ambiguity, partial expansion
	lines := make([]string, 60)
	lines[0] = "package demo"
	lines[10] = "func HandleRequest(id int) {"
	lines[35] = "func ProcessBatch(n int) {"
	for i := range lines {
		if lines[i] == "" {
			lines[i] = "    x++"
		}
	}
	hunks := []diffviewercore.Hunk{
		{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2},
		{OldStart: 20, OldEnd: 21, NewStart: 20, NewEnd: 21}, // gap n=18, ctx=3 -> hidden=12 (inside HandleRequest)
		{OldStart: 45, OldEnd: 46, NewStart: 45, NewEnd: 46}, // gap n=24, ctx=3 -> hidden=18 (inside ProcessBatch)
	}
	var cache diffviewercore.ScopeHintCache
	if !cache.NeedsRebuild(1, 1, 3) {
		t.Fatal("cold cache must need rebuild")
	}
	cache.Rebuild(1, 1, 3, hunks, len(lines), func(i int) string { return lines[i] })
	if cache.NeedsRebuild(1, 1, 3) {
		t.Fatal("warm cache should not need rebuild")
	}
	collapsedLineTop := func(line int) float64 {
		// Inside gap 1 [5..16]: all same Y=100; inside gap 2 [24..41]: all same Y=300
		if line >= 5 && line <= 16 {
			return 100
		}
		if line >= 24 && line <= 41 {
			return 300
		}
		return float64(line) * 20
	}
	if got := cache.HintForGap(12, len(lines), collapsedLineTop); got != "func HandleRequest(id int) {" {
		t.Fatalf("gap 12 hint = %q", got)
	}
	if got := cache.HintForGap(18, len(lines), collapsedLineTop); got != "func ProcessBatch(n int) {" {
		t.Fatalf("gap 18 hint = %q", got)
	}
	// If sibling gap 2 expands, HintForGap for gap 1 returns "" and latches anyGapExpanded.
	expandedGap2 := func(line int) float64 {
		if line >= 5 && line <= 16 {
			return 100
		}
		return float64(line) * 20
	}
	if got := cache.HintForGap(12, len(lines), expandedGap2); got != "" {
		t.Fatalf("expected empty hint after sibling gap expanded, got %q", got)
	}
	if got := cache.HintForGap(12, len(lines), collapsedLineTop); got != "" {
		t.Fatalf("anyGapExpanded latch should remain set until rebuild, got %q", got)
	}

	// Duplicate gap sizes are omitted as ambiguous; shrinking lineScratch clears tail
	dupHunks := []diffviewercore.Hunk{
		{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2},
		{OldStart: 15, OldEnd: 16, NewStart: 15, NewEnd: 16}, // n=13, hidden=7
		{OldStart: 29, OldEnd: 30, NewStart: 29, NewEnd: 30}, // n=13, hidden=7
	}
	cache.Rebuild(2, 2, 3, dupHunks, len(lines), func(i int) string { return lines[i] })
	if got := cache.HintForGap(7, len(lines), func(int) float64 { return 100 }); got != "" {
		t.Fatalf("ambiguous duplicate gap size must omit hint, got %q", got)
	}
	// Rebuild with smaller maxLine exercises lineScratch shrink and direct gap expansion check
	smallHunks := []diffviewercore.Hunk{
		{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2},
		{OldStart: 20, OldEnd: 21, NewStart: 20, NewEnd: 21},
	}
	cache.Rebuild(3, 3, -1, smallHunks, len(lines), func(i int) string { return lines[i] })
	if got := cache.HintForGap(18, len(lines), func(line int) float64 { return -1 }); got != "" {
		t.Fatalf("negative lineTop must not return hint, got %q", got)
	}
	cache.Rebuild(4, 4, 3, smallHunks, len(lines), func(i int) string { return lines[i] })
	if got := cache.HintForGap(12, len(lines), func(line int) float64 { return float64(line) * 20 }); got != "" {
		t.Fatalf("directly expanded gap must return empty hint, got %q", got)
	}

	cache.MarkAnyGapExpanded()
	cache.Reset()
	if !cache.NeedsRebuild(4, 4, 3) {
		t.Fatal("Reset must invalidate ScopeHintCache")
	}
}

func TestScopeHintCachePerBuildScanIsLinear(t *testing.T) {
	const numGaps = 1000
	const ctx = 3

	// Construct 1,001 hunks producing 1,000 distinct interior hidden gap sizes
	// (hidden = 2..1001) so every separator matches a unique scope hint.
	hunks := make([]diffviewercore.Hunk, numGaps+1)
	gapHidden := make([]int, numGaps)
	gapFirst := make([]int, numGaps)
	gapLast := make([]int, numGaps)
	scopeLineAt := make(map[int]string, numGaps)
	wantHint := make([]string, numGaps)

	pos := 0
	hunks[0] = diffviewercore.Hunk{OldStart: pos, OldEnd: pos + 1, NewStart: pos, NewEnd: pos + 1}
	pos++
	for g := range numGaps {
		hidden := g + 2
		n := hidden + 2*ctx
		gapHidden[g] = hidden
		gapFirst[g] = pos + ctx
		beforeLine := pos + n - ctx
		gapLast[g] = beforeLine - 1
		hdr := fmt.Sprintf("func Scope%04d() {", g)
		scopeLineAt[gapFirst[g]] = hdr
		wantHint[g] = hdr
		pos += n
		hunks[g+1] = diffviewercore.Hunk{OldStart: pos, OldEnd: pos + 1, NewStart: pos, NewEnd: pos + 1}
		pos++
	}
	totalLines := pos + 1

	var cache diffviewercore.ScopeHintCache
	cache.Rebuild(1, 1, ctx, hunks, totalLines, func(i int) string {
		if s, ok := scopeLineAt[i]; ok {
			return s
		}
		return "    step()"
	})

	// Frame 1: all 1,000 gaps unexpanded; total LineTop calls must be O(G) (<= 2*G).
	cache.BeginFrame()
	lineTopCalls := 0
	collapsedTop := func(_ int) float64 {
		lineTopCalls++
		return 100
	}
	for g := range numGaps {
		got := cache.HintForGap(gapHidden[g], totalLines, collapsedTop)
		if got != wantHint[g] {
			t.Fatalf("gap %d (hidden=%d) hint = %q, want %q", g, gapHidden[g], got, wantHint[g])
		}
	}
	if lineTopCalls > 2*numGaps {
		t.Fatalf("frame 1 made %d LineTop calls for %d gaps (want <= %d, O(G))", lineTopCalls, numGaps, 2*numGaps)
	}

	// Frame 2: one gap expands; first query detects it and caches false for the rest.
	cache.BeginFrame()
	lineTopCalls = 0
	expandedMid := gapLast[numGaps/2]
	partialTop := func(line int) float64 {
		lineTopCalls++
		if line == expandedMid {
			return 200
		}
		return 100
	}
	for g := range numGaps {
		if got := cache.HintForGap(gapHidden[g], totalLines, partialTop); got != "" {
			t.Fatalf("frame 2 gap %d returned %q after sibling gap expanded", g, got)
		}
	}
	if lineTopCalls > 2*numGaps {
		t.Fatalf("frame 2 made %d LineTop calls for %d gaps (want <= %d, O(G))", lineTopCalls, numGaps, 2*numGaps)
	}
}
