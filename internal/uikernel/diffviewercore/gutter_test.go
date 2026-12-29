package diffviewercore

import (
	"math"
	"strings"
	"testing"
)

func TestGutterGeometryAndPaneLayout(t *testing.T) {
	if got := GutterDigits(-10); got != 3 {
		t.Fatalf("GutterDigits(-10) = %d, want 3", got)
	}
	if got := GutterDigits(999); got != 3 {
		t.Fatalf("GutterDigits(999) = %d, want 3", got)
	}
	if got := GutterDigits(1000); got != 4 {
		t.Fatalf("GutterDigits(1000) = %d, want 4", got)
	}
	if got := GutterDigits(1_000_000); got != 7 {
		t.Fatalf("GutterDigits(1_000_000) = %d, want 7", got)
	}

	if got := (GutterMarks{}).Width(8, 0, 10, 20, true); got != 6 {
		t.Fatalf("noLineNumbers GutterWidth = %v, want 6", got)
	}
	if got := (GutterMarks{}).Width(0, 0, 10, 20, false); got != 0 {
		t.Fatalf("zero charW GutterWidth = %v, want 0", got)
	}
	if got := (GutterMarks{}).Width(float32(math.NaN()), 0, 10, 20, false); got != 0 {
		t.Fatalf("NaN charW GutterWidth = %v, want 0", got)
	}
	// 3 digits * 8 + 12 + 4 + 6 = 46
	if got := (GutterMarks{}).Width(8, 0, 10, 500, false); got != 46 {
		t.Fatalf("unmarked gutter width(8, 10, 500) = %v, want 46", got)
	}
	// 4 digits * 8 + 12 + 4 + 6 = 54
	if got := (GutterMarks{}).Width(8, 0, 1000, 20, false); got != 54 {
		t.Fatalf("unmarked gutter width(8, 1000, 20) = %v, want 54", got)
	}

	top, bot, ok := VisibleLocalRange(10, 100, 30, 50)
	if !ok || top != 20 || bot != 70 {
		t.Fatalf("VisibleLocalRange = (%v, %v, %v)", top, bot, ok)
	}
	if _, _, ok := VisibleLocalRange(10, 100, 200, 50); ok {
		t.Fatal("disjoint visible range should return false")
	}
	if _, _, ok := VisibleLocalRange(10, 0, 10, 50); ok {
		t.Fatal("zero height should return false")
	}

	if TrackWidth(true, false, 12) != 0 || TrackWidth(false, true, 12) != 0 {
		t.Fatal("noScrollbars or fitContent must yield track width 0")
	}
	if TrackWidth(false, false, 14) != 14 || TrackWidth(false, false, 0) != 10 {
		t.Fatal("unexpected TrackWidth fallback")
	}

	// Split layout
	pane := ComputePaneLayout(10, 601, 46, 8, 50, 80, 10, 1, false, true)
	if pane.OldX != 10 || pane.OldW != 300 || pane.NewX != 311 || pane.NewW != 300 {
		t.Fatalf("50%% split pane = %+v", pane)
	}
	// Clamped extreme split percent respects minSide
	narrowSplit := ComputePaneLayout(0, 601, 46, 8, 99, 80, 10, 1, false, true)
	if narrowSplit.NewW < 100 {
		t.Fatalf("extreme splitPercent did not enforce minSide: %+v", narrowSplit)
	}
	// Very narrow totalW falls back to half
	tinySplit := SplitLeftWidth(100, 46, 8, 80, 80, 10, 1, true)
	if tinySplit != 49.5 {
		t.Fatalf("tiny split = %v, want 49.5", tinySplit)
	}
	// Unified layout
	uPane := ComputePaneLayout(10, 500, 46, 8, 70, 80, 10, 1, true, false)
	if uPane != (PaneLayout{OldX: 10, OldW: 500, NewX: 10, NewW: 500}) {
		t.Fatalf("unified pane = %+v", uPane)
	}
	// SideWrapWidth floors at 8*charW
	if ww := SideWrapWidth(40, 46, 8, 10, true); ww != 64 {
		t.Fatalf("SideWrapWidth floor = %v, want 64", ww)
	}
	// WrappedRowCount
	if WrappedRowCount(59, 20) != 3 || WrappedRowCount(0, 20) != 1 || WrappedRowCount(20, 0) != 1 || WrappedRowCount(1e30, 1) != math.MaxInt32 {
		t.Fatal("unexpected WrappedRowCount")
	}
	if got := (GutterMarks{}).Width(math.MaxFloat32, 0, 1000, 1000, false); got != 0 {
		t.Fatalf("overflow GutterWidth = %v, want 0", got)
	}
	if got := SplitLeftWidth(0, 40, 8, 50, 80, 10, 1, false); got != 0 {
		t.Fatalf("zero totalW SplitLeftWidth = %v, want 0", got)
	}
	if got := ComputePaneLayout(float32(math.NaN()), -10, 40, 8, 50, 80, 10, 1, false, false); got != (PaneLayout{}) {
		t.Fatalf("invalid ComputePaneLayout = %+v", got)
	}

	// Binary search helpers with scrolled visTop and empty/nil guards
	if FirstVisibleHunk(nil, SideOld, 50, nil) != 0 {
		t.Fatal("empty FirstVisibleHunk must be 0")
	}
	if FirstVisibleLine(5, 5, 50, nil) != 5 {
		t.Fatal("empty FirstVisibleLine must return start")
	}
	scrollTop := func(_ Side, line int) float64 { return float64(line) * 20 }
	scrollHunks := []Hunk{
		{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 2},
		{OldStart: 5, OldEnd: 8, NewStart: 5, NewEnd: 8},
		{OldStart: 20, OldEnd: 25, NewStart: 20, NewEnd: 25},
	}
	if first := FirstVisibleHunk(scrollHunks, SideOld, 420, scrollTop); first != 1 {
		t.Fatalf("FirstVisibleHunk scrolled = %d, want 1 (predecessor of hunk 2)", first)
	}
	if firstLine := FirstVisibleLine(0, 10, 100, func(l int) float64 { return float64(l) * 20 }); firstLine != 4 {
		t.Fatalf("FirstVisibleLine scrolled = %d, want 4", firstLine)
	}
}

func TestProjectGutterBands(t *testing.T) {
	lineTop := func(side Side, line int) float64 {
		return float64(line) * 20
	}
	hunks := []Hunk{
		{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 2},
		{OldStart: 10, OldEnd: 13, NewStart: 10, NewEnd: 12},
	}
	params := GutterProjectParams{
		StageRect:         Rect{X: 0, Y: 10, W: 400, H: 100},
		LocalTop:          0,
		LocalBottom:       100,
		ScrollY:           0,
		LineHeight:        20,
		GutterW:           40,
		CharW:             8,
		TrackW:            10,
		Layout:            LayoutSplit,
		ClassicIndicators: true,
		Wrap:              false,
		Pane:              PaneLayout{OldX: 0, OldW: 200, NewX: 201, NewW: 199},
		WantOld:           true,
		WantNew:           true,
		HasSelection:      true,
		Selection:         LineRange{Side: SideOld, Start: 1, End: 1},
	}
	bands := ProjectGutterBands(nil, params, hunks, nil, lineTop, nil)
	// Hunk 0: old line 0 (line 1 selected -> skipped), new lines 0 and 1. Hunk 1 starts at y=200 > visBottom=100.
	if len(bands) != 3 {
		t.Fatalf("expected 3 gutter bands, got %d: %+v", len(bands), bands)
	}
	if bands[0].Side != SideOld || bands[0].Rect != (Rect{X: 0, Y: 10, W: 40, H: 20}) {
		t.Fatalf("band[0] = %+v", bands[0])
	}
	if bands[1].Side != SideNew || bands[1].Rect.X != 201 {
		t.Fatalf("band[1] = %+v", bands[1])
	}

	// Unified wrap mode with annotation height subtraction
	uLineTop := func(side Side, line int) float64 {
		if side == SideOld {
			return float64(line) * 60
		}
		return 120 + float64(line)*20
	}
	uParams := params
	uParams.Layout = LayoutUnified
	uParams.Wrap = true
	uParams.HasSelection = false
	uParams.LocalBottom = 160
	uParams.StageRect.H = 160
	uParams.Pane = PaneLayout{OldX: 0, OldW: 400, NewX: 0, NewW: 400}
	ann := map[AnnotationKey]float64{{Side: SideOld, Line: 0}: 20}
	wrapped := func(side Side, line int, wrapW float32) int {
		if side == SideOld && line == 0 {
			return 3
		}
		return 1
	}
	uBands := ProjectGutterBands(bands, uParams, hunks[:1], ann, uLineTop, wrapped)
	// Old line 0: nextTop=60, ann=20 -> avail=40, rows=3*20=60 -> min(40, 60) = 40
	if len(uBands) < 1 || uBands[0].Rect.H != 40 {
		t.Fatalf("wrapped unified band with annotation should clamp to 40, got %+v", uBands)
	}
	native := func(Side, int, float32) int { return 0 }
	uBands = ProjectGutterBands(uBands, uParams, hunks[:1], ann, uLineTop, native)
	if len(uBands) < 2 || uBands[0].Rect.H != 40 || uBands[1].Rect.H != 60 {
		t.Fatalf("native heights with and without annotations: %+v", uBands)
	}
}

func TestEmptyOldFillerAndStripes(t *testing.T) {
	lineTop := func(side Side, line int) float64 {
		if side == SideNew {
			return float64(line) * 20
		}
		if line == 0 {
			return 0
		}
		// Shifted filler (20 + 60) plus an annotation of 40 below it.
		return 120
	}
	hunks := []Hunk{{OldStart: 0, OldEnd: 0, NewStart: 0, NewEnd: 3}}
	r := Rect{X: 10, Y: 20, W: 400, H: 200}
	plan := PlanEmptyOldSideFiller(r, 0, 200, hunks, 40, 200, 20, 0, lineTop)
	if !plan.HasClear || !plan.HasFill {
		t.Fatalf("expected clear and fill plan: %+v", plan)
	}
	// clearEnd = min(120, 0 + 20 + 60) = 80, preserving annotation at [80..120)
	if plan.ClearRect != (Rect{X: 50, Y: 20, W: 160, H: 80}) {
		t.Fatalf("unexpected ClearRect: %+v", plan.ClearRect)
	}
	if plan.FillRect != (Rect{X: 50, Y: 20, W: 160, H: 60}) {
		t.Fatalf("unexpected FillRect: %+v", plan.FillRect)
	}

	stripes := FillerStripes(nil, plan.FillRect, plan.Corner)
	if len(stripes) == 0 {
		t.Fatal("expected diagonal stripes inside FillRect")
	}
	// Empty/invalid clips return 0 stripes without hanging
	if s := FillerStripes(stripes, Rect{W: 0, H: 10}, plan.Corner); len(s) != 0 {
		t.Fatalf("empty clip must yield 0 stripes, got %d", len(s))
	}
	if s := FillerStripes(stripes, Rect{X: float32(math.NaN()), W: 10, H: 10}, plan.Corner); len(s) != 0 {
		t.Fatalf("NaN clip must yield 0 stripes, got %d", len(s))
	}
}

func TestTabsAndSplitWordCacheAndProjection(t *testing.T) {
	if SideTabSize(2, 8) != 2 || SideTabSize(0, 8) != 8 || SideTabSize(0, 0) != 4 {
		t.Fatal("unexpected SideTabSize resolution")
	}

	// Identity fast path when no tabs
	disp, pos := ExpandTabs("plain text", 4)
	if disp != "plain text" || pos != nil {
		t.Fatalf("no-tab fast path returned (%q, %v)", disp, pos)
	}
	if DisplayOffset(nil, 5) != 5 || DisplayOffset(nil, -2) != 0 {
		t.Fatal("unexpected nil DisplayOffset")
	}

	// CJK + emoji rune-column tab stops
	disp, pos = ExpandTabs("中\talpha", 4)
	if disp != "中   alpha" {
		t.Fatalf("CJK tab expansion = %q, want %q", disp, "中   alpha")
	}
	// "中" is 3 UTF-8 bytes, '\t' is at byte 3 -> disp offset 3; 'a' is at byte 4 -> disp offset 6
	if DisplayOffset(pos, 3) != 3 || DisplayOffset(pos, 4) != 6 || DisplayOffset(pos, 999) != len(disp) {
		t.Fatalf("unexpected DisplayOffset mapping: pos=%v", pos)
	}

	// Past MaxTabColumn expands by 1 space.
	longLine := strings.Repeat("a", MaxTabColumn) + "\tb"
	dispLong, _ := ExpandTabs(longLine, 8)
	if len(dispLong) != MaxTabColumn+2 {
		t.Fatalf("tab past MaxTabColumn len = %d, want %d", len(dispLong), MaxTabColumn+2)
	}
	dispBigTab, _ := ExpandTabs("\tx", 1000)
	if dispBigTab != strings.Repeat(" ", 16)+"x" || SideTabSize(20, 4) != 16 || SideTabSize(0, 20) != 16 {
		t.Fatalf("large tabSize=1000 expanded len = %d, want 16 spaces+x", len(dispBigTab))
	}

	// computePair & ProjectSplitWordHighlights
	measure := fixedShape
	entry := computePair("var a = oldVal", "var a = newVal", SplitWordCacheKey{Inline: InlineWord, OldTabSize: 4, NewTabSize: 4}, false, 300, 300, measure)
	if len(entry.OldSpans) != 1 || len(entry.NewSpans) != 1 || entry.OldSpans[0].X0 != 64 || entry.OldSpans[0].X1 != 112 {
		t.Fatalf("unexpected word spans: %+v", entry)
	}
	// Identical text and invalid UTF-8 produce empty cache entries
	if eq := computePair("same", "same", SplitWordCacheKey{Inline: InlineWord, OldTabSize: 4, NewTabSize: 4}, false, 300, 300, measure); len(eq.OldSpans) != 0 || len(eq.NewSpans) != 0 {
		t.Fatalf("identical lines should yield empty spans: %+v", eq)
	}
	if bad := computePair("\xff", "ok", SplitWordCacheKey{Inline: InlineWord, OldTabSize: 4, NewTabSize: 4}, false, 300, 300, measure); len(bad.OldSpans) != 0 || len(bad.NewSpans) != 0 {
		t.Fatalf("invalid UTF-8 should yield empty spans: %+v", bad)
	}

	var cache SplitWordCache
	hunks := []Hunk{{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 1}}
	lineTop := func(_ Side, line int) float64 { return float64(line) * 20 }
	lineText := func(side Side, _ int) string {
		if side == SideOld {
			return "var a = oldVal"
		}
		return "var a = newVal"
	}
	params := SplitWordProjectParams{
		StageY:            10,
		LocalTop:          0,
		LocalBottom:       100,
		ScrollY:           0,
		LineHeight:        20,
		GutterW:           40,
		CharW:             8,
		TrackW:            10,
		ClassicIndicators: true,
		Pane:              PaneLayout{OldX: 0, OldW: 300, NewX: 301, NewW: 300},
		CacheKey:          SplitWordCacheKey{OldVer: 1, NewVer: 1, Inline: InlineWord, OldTabSize: 4, NewTabSize: 4, Scale: 1},
		WantOld:           true,
		WantNew:           true,
	}
	hls := ProjectSplitWordHighlights(nil, &cache, params, hunks, lineTop, lineText, measure, false)
	if len(hls) != 2 || hls[0].Side != SideOld || hls[1].Side != SideNew {
		t.Fatalf("unexpected projected highlights: %+v", hls)
	}
	// Overflowing line width skips highlight on narrow pane
	narrowParams := params
	narrowParams.Pane.OldW = 80
	narrowParams.Pane.NewW = 80
	hlsNarrow := ProjectSplitWordHighlights(hls, &cache, narrowParams, hunks, lineTop, lineText, measure, false)
	if len(hlsNarrow) != 0 {
		t.Fatalf("overflowing lines must skip word overlay, got %+v", hlsNarrow)
	}
	// Cache invalidates on key change, evicts at MaxSplitWordCachePairs, and resets
	params.CacheKey.OldVer = 2
	params.GutterW = 6
	hls2 := ProjectSplitWordHighlights(hls, &cache, params, hunks, lineTop, lineText, measure, false)
	if len(hls2) != 2 {
		t.Fatalf("expected 2 highlights after key change, got %+v", hls2)
	}
	if empty := ProjectSplitWordHighlights(hls2, nil, params, hunks, lineTop, lineText, measure, false); len(empty) != 0 {
		t.Fatalf("nil cache must return 0 highlights, got %d", len(empty))
	}
	// Eviction path when exceeding MaxSplitWordCachePairs
	var bigCache SplitWordCache
	bigCache.SyncKey(params.CacheKey)
	for i := range MaxSplitWordCachePairs + 2 {
		_ = bigCache.getOrCompute(SplitWordPairKey{i, i}, lineText, 300, 300, measure)

	}
	bigCache.Reset()
	cache.Reset()

	// Horizontal scroll shifts and clips per-pane word highlights.
	scrolled := params
	scrolled.GutterW = 46
	scrolled.OldScrollX = 0
	scrolled.NewScrollX = 200
	hlsScrolled := ProjectSplitWordHighlights(nil, &cache, scrolled, hunks, lineTop, lineText, measure, false)
	if len(hlsScrolled) != 1 || hlsScrolled[0].Side != SideOld {
		t.Fatalf("horizontally scrolled new pane should clip off-screen word highlight, got %+v", hlsScrolled)
	}
	scrolled.NewScrollX = 80
	hlsPartial := ProjectSplitWordHighlights(nil, &cache, scrolled, hunks, lineTop, lineText, measure, false)
	if len(hlsPartial) != 2 || hlsPartial[1].Side != SideNew || hlsPartial[1].Rect.X < scrolled.Pane.NewX+scrolled.GutterW {
		t.Fatalf("partially scrolled highlight not shifted/clipped into new pane text area: %+v", hlsPartial)
	}
}

func TestPatchLastLine(t *testing.T) {
	for header, want := range map[string]int{
		"99999,1 +1,1 @@":                   0,
		"@@ -9998,3 +41,5 @@ section":       10000,
		"@@ -41,1 +999,2 @@":                1000,
		"@@ -9000,0 +50,1 @@":               50,
		"@@ -50,1 +9000,0 @@":               50,
		"@@ -0,0 +0,0 @@":                   0,
		"@@ -9223372036854775807,3 +4,1 @@": 4,
		"":                                  0,
	} {
		if got := PatchLastLine(header); got != want {
			t.Errorf("PatchLastLine(%q)=%d, want %d", header, got, want)
		}
	}
}
