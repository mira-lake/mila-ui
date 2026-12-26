package diffviewercore_test

import (
	"math"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
)

func TestGutterGeometryAndPaneLayout(t *testing.T) {
	if got := diffviewercore.GutterDigits(-10); got != 3 {
		t.Fatalf("GutterDigits(-10) = %d, want 3", got)
	}
	if got := diffviewercore.GutterDigits(999); got != 3 {
		t.Fatalf("GutterDigits(999) = %d, want 3", got)
	}
	if got := diffviewercore.GutterDigits(1000); got != 4 {
		t.Fatalf("GutterDigits(1000) = %d, want 4", got)
	}
	if got := diffviewercore.GutterDigits(1_000_000); got != 7 {
		t.Fatalf("GutterDigits(1_000_000) = %d, want 7", got)
	}

	if got := diffviewercore.GutterWidth(8, 10, 20, true); got != 6 {
		t.Fatalf("noLineNumbers GutterWidth = %v, want 6", got)
	}
	if got := diffviewercore.GutterWidth(0, 10, 20, false); got != 0 {
		t.Fatalf("zero charW GutterWidth = %v, want 0", got)
	}
	if got := diffviewercore.GutterWidth(float32(math.NaN()), 10, 20, false); got != 0 {
		t.Fatalf("NaN charW GutterWidth = %v, want 0", got)
	}
	// 3 digits * 8 + 12 + 4 + 6 = 46
	if got := diffviewercore.GutterWidth(8, 10, 500, false); got != 46 {
		t.Fatalf("GutterWidth(8, 10, 500) = %v, want 46", got)
	}
	// 4 digits * 8 + 12 + 4 + 6 = 54
	if got := diffviewercore.GutterWidth(8, 1000, 20, false); got != 54 {
		t.Fatalf("GutterWidth(8, 1000, 20) = %v, want 54", got)
	}

	top, bot, ok := diffviewercore.VisibleLocalRange(10, 100, 30, 50)
	if !ok || top != 20 || bot != 70 {
		t.Fatalf("VisibleLocalRange = (%v, %v, %v)", top, bot, ok)
	}
	if _, _, ok := diffviewercore.VisibleLocalRange(10, 100, 200, 50); ok {
		t.Fatal("disjoint visible range should return false")
	}
	if _, _, ok := diffviewercore.VisibleLocalRange(10, 0, 10, 50); ok {
		t.Fatal("zero height should return false")
	}

	if diffviewercore.TrackWidth(true, false, 12) != 0 || diffviewercore.TrackWidth(false, true, 12) != 0 {
		t.Fatal("noScrollbars or fitContent must yield track width 0")
	}
	if diffviewercore.TrackWidth(false, false, 14) != 14 || diffviewercore.TrackWidth(false, false, 0) != 10 {
		t.Fatal("unexpected TrackWidth fallback")
	}

	// Split layout
	pane := diffviewercore.ComputePaneLayout(10, 601, 46, 8, 50, 80, 10, false, true)
	if pane.OldX != 10 || pane.OldW != 300 || pane.NewX != 311 || pane.NewW != 300 {
		t.Fatalf("50%% split pane = %+v", pane)
	}
	// Clamped extreme split percent respects minSide
	narrowSplit := diffviewercore.ComputePaneLayout(0, 601, 46, 8, 99, 80, 10, false, true)
	if narrowSplit.NewW < 100 {
		t.Fatalf("extreme splitPercent did not enforce minSide: %+v", narrowSplit)
	}
	// Very narrow totalW falls back to half
	tinySplit := diffviewercore.SplitLeftWidth(100, 46, 8, 80, 80, 10, true)
	if tinySplit != 49.5 {
		t.Fatalf("tiny split = %v, want 49.5", tinySplit)
	}
	// Unified layout
	uPane := diffviewercore.ComputePaneLayout(10, 500, 46, 8, 70, 80, 10, true, false)
	if uPane != (diffviewercore.PaneLayout{OldX: 10, OldW: 500, NewX: 10, NewW: 500}) {
		t.Fatalf("unified pane = %+v", uPane)
	}
	// SideWrapWidth floors at 8*charW
	if ww := diffviewercore.SideWrapWidth(40, 46, 8, 10, true); ww != 64 {
		t.Fatalf("SideWrapWidth floor = %v, want 64", ww)
	}
	// WrappedRowCount
	if diffviewercore.WrappedRowCount(59, 20) != 3 || diffviewercore.WrappedRowCount(0, 20) != 1 || diffviewercore.WrappedRowCount(20, 0) != 1 || diffviewercore.WrappedRowCount(1e30, 1) != math.MaxInt32 {
		t.Fatal("unexpected WrappedRowCount")
	}
	if got := diffviewercore.GutterWidth(math.MaxFloat32, 1000, 1000, false); got != 0 {
		t.Fatalf("overflow GutterWidth = %v, want 0", got)
	}
	if got := diffviewercore.SplitLeftWidth(0, 40, 8, 50, 80, 10, false); got != 0 {
		t.Fatalf("zero totalW SplitLeftWidth = %v, want 0", got)
	}
	if got := diffviewercore.ComputePaneLayout(float32(math.NaN()), -10, 40, 8, 50, 80, 10, false, false); got != (diffviewercore.PaneLayout{}) {
		t.Fatalf("invalid ComputePaneLayout = %+v", got)
	}

	// Binary search helpers with scrolled visTop and empty/nil guards
	if diffviewercore.FirstVisibleHunk(nil, diffviewercore.LayoutSplit, 50, nil) != 0 {
		t.Fatal("empty FirstVisibleHunk must be 0")
	}
	if diffviewercore.FirstVisibleLine(5, 5, 50, nil) != 5 {
		t.Fatal("empty FirstVisibleLine must return start")
	}
	scrollTop := func(_ diffviewercore.Side, line int) float64 { return float64(line) * 20 }
	scrollHunks := []diffviewercore.Hunk{
		{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 2},
		{OldStart: 5, OldEnd: 8, NewStart: 5, NewEnd: 8},
		{OldStart: 20, OldEnd: 25, NewStart: 20, NewEnd: 25},
	}
	if first := diffviewercore.FirstVisibleHunk(scrollHunks, diffviewercore.LayoutSplit, 420, scrollTop); first != 1 {
		t.Fatalf("FirstVisibleHunk scrolled = %d, want 1 (predecessor of hunk 2)", first)
	}
	if firstLine := diffviewercore.FirstVisibleLine(0, 10, 100, func(l int) float64 { return float64(l) * 20 }); firstLine != 4 {
		t.Fatalf("FirstVisibleLine scrolled = %d, want 4", firstLine)
	}
}

func TestProjectGutterBands(t *testing.T) {
	lineTop := func(side diffviewercore.Side, line int) float64 {
		return float64(line) * 20
	}
	hunks := []diffviewercore.Hunk{
		{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 2},
		{OldStart: 10, OldEnd: 13, NewStart: 10, NewEnd: 12},
	}
	params := diffviewercore.GutterProjectParams{
		StageRect:         diffviewercore.Rect{X: 0, Y: 10, W: 400, H: 100},
		LocalTop:          0,
		LocalBottom:       100,
		ScrollY:           0,
		LineHeight:        20,
		GutterW:           40,
		CharW:             8,
		TrackW:            10,
		Layout:            diffviewercore.LayoutSplit,
		ClassicIndicators: true,
		Wrap:              false,
		Pane:              diffviewercore.PaneLayout{OldX: 0, OldW: 200, NewX: 201, NewW: 199},
		WantOld:           true,
		WantNew:           true,
		HasSelection:      true,
		Selection:         diffviewercore.LineRange{Side: diffviewercore.SideOld, Start: 1, End: 1},
	}
	bands := diffviewercore.ProjectGutterBands(nil, params, hunks, nil, lineTop, nil)
	// Hunk 0: old line 0 (line 1 selected -> skipped), new lines 0 and 1. Hunk 1 starts at y=200 > visBottom=100.
	if len(bands) != 3 {
		t.Fatalf("expected 3 gutter bands, got %d: %+v", len(bands), bands)
	}
	if bands[0].Side != diffviewercore.SideOld || bands[0].Rect != (diffviewercore.Rect{X: 0, Y: 10, W: 40, H: 20}) {
		t.Fatalf("band[0] = %+v", bands[0])
	}
	if bands[1].Side != diffviewercore.SideNew || bands[1].Rect.X != 201 {
		t.Fatalf("band[1] = %+v", bands[1])
	}

	// Unified wrap mode with annotation height subtraction
	uLineTop := func(side diffviewercore.Side, line int) float64 {
		if side == diffviewercore.SideOld {
			return float64(line) * 60
		}
		return 120 + float64(line)*20
	}
	uParams := params
	uParams.Layout = diffviewercore.LayoutUnified
	uParams.Wrap = true
	uParams.HasSelection = false
	uParams.LocalBottom = 160
	uParams.StageRect.H = 160
	uParams.Pane = diffviewercore.PaneLayout{OldX: 0, OldW: 400, NewX: 0, NewW: 400}
	ann := map[diffviewercore.AnnotationKey]float64{{Side: diffviewercore.SideOld, Line: 0}: 20}
	wrapped := func(side diffviewercore.Side, line int, wrapW float32) int {
		if side == diffviewercore.SideOld && line == 0 {
			return 3
		}
		return 1
	}
	uBands := diffviewercore.ProjectGutterBands(bands, uParams, hunks[:1], ann, uLineTop, wrapped)
	// Old line 0: nextTop=60, ann=20 -> avail=40, rows=3*20=60 -> min(40, 60) = 40
	if len(uBands) < 1 || uBands[0].Rect.H != 40 {
		t.Fatalf("wrapped unified band with annotation should clamp to 40, got %+v", uBands)
	}
}

func TestEmptyOldFillerAndStripes(t *testing.T) {
	lineTop := func(side diffviewercore.Side, line int) float64 {
		if side == diffviewercore.SideNew {
			return float64(line) * 20
		}
		if line == 0 {
			return 0
		}
		// Shifted filler (20 + 60) plus an annotation of 40 below it.
		return 120
	}
	hunks := []diffviewercore.Hunk{{OldStart: 0, OldEnd: 0, NewStart: 0, NewEnd: 3}}
	r := diffviewercore.Rect{X: 10, Y: 20, W: 400, H: 200}
	plan := diffviewercore.PlanEmptyOldSideFiller(r, 0, 200, hunks, 40, 200, 20, 0, lineTop)
	if !plan.HasClear || !plan.HasFill {
		t.Fatalf("expected clear and fill plan: %+v", plan)
	}
	// clearEnd = min(120, 0 + 20 + 60) = 80, preserving annotation at [80..120)
	if plan.ClearRect != (diffviewercore.Rect{X: 50, Y: 20, W: 160, H: 80}) {
		t.Fatalf("unexpected ClearRect: %+v", plan.ClearRect)
	}
	if plan.FillRect != (diffviewercore.Rect{X: 50, Y: 20, W: 160, H: 60}) {
		t.Fatalf("unexpected FillRect: %+v", plan.FillRect)
	}

	stripes := diffviewercore.FillerStripes(nil, plan.FillRect, plan.Corner)
	if len(stripes) == 0 {
		t.Fatal("expected diagonal stripes inside FillRect")
	}
	// Empty/invalid clips return 0 stripes without hanging
	if s := diffviewercore.FillerStripes(stripes, diffviewercore.Rect{W: 0, H: 10}, plan.Corner); len(s) != 0 {
		t.Fatalf("empty clip must yield 0 stripes, got %d", len(s))
	}
	if s := diffviewercore.FillerStripes(stripes, diffviewercore.Rect{X: float32(math.NaN()), W: 10, H: 10}, plan.Corner); len(s) != 0 {
		t.Fatalf("NaN clip must yield 0 stripes, got %d", len(s))
	}
}

func TestTabsAndSplitWordCacheAndProjection(t *testing.T) {
	if diffviewercore.SideTabSize(2, 8) != 2 || diffviewercore.SideTabSize(0, 8) != 8 || diffviewercore.SideTabSize(0, 0) != 4 {
		t.Fatal("unexpected SideTabSize resolution")
	}

	// Identity fast path when no tabs
	disp, pos := diffviewercore.ExpandTabs("plain text", 4)
	if disp != "plain text" || pos != nil {
		t.Fatalf("no-tab fast path returned (%q, %v)", disp, pos)
	}
	if diffviewercore.DisplayOffset(nil, 5) != 5 || diffviewercore.DisplayOffset(nil, -2) != 0 {
		t.Fatal("unexpected nil DisplayOffset")
	}

	// CJK + emoji rune-column tab stops
	disp, pos = diffviewercore.ExpandTabs("中\talpha", 4)
	if disp != "中   alpha" {
		t.Fatalf("CJK tab expansion = %q, want %q", disp, "中   alpha")
	}
	// "中" is 3 UTF-8 bytes, '\t' is at byte 3 -> disp offset 3; 'a' is at byte 4 -> disp offset 6
	if diffviewercore.DisplayOffset(pos, 3) != 3 || diffviewercore.DisplayOffset(pos, 4) != 6 || diffviewercore.DisplayOffset(pos, 999) != len(disp) {
		t.Fatalf("unexpected DisplayOffset mapping: pos=%v", pos)
	}

	// Past MaxTabColumn expands by 1 space; large tabSize at col 0 preserves exact 0.10 parity.
	longLine := strings.Repeat("a", diffviewercore.MaxTabColumn) + "\tb"
	dispLong, _ := diffviewercore.ExpandTabs(longLine, 8)
	if len(dispLong) != diffviewercore.MaxTabColumn+2 {
		t.Fatalf("tab past MaxTabColumn len = %d, want %d", len(dispLong), diffviewercore.MaxTabColumn+2)
	}
	dispBigTab, _ := diffviewercore.ExpandTabs("\tx", 1000)
	if dispBigTab != strings.Repeat(" ", 1000)+"x" {
		t.Fatalf("large tabSize=1000 expanded len = %d, want 1001 spaces+x", len(dispBigTab))
	}

	// ComputeSplitWordLineCache & ProjectSplitWordHighlights
	measure := func(s string) float32 { return float32(len([]rune(s))) * 8 }
	entry := diffviewercore.ComputeSplitWordLineCache("var a = oldVal", "var a = newVal", true, 4, 4, measure)
	if len(entry.OldSpans) != 1 || len(entry.NewSpans) != 1 || entry.OldSpans[0].X0 != 64 || entry.OldSpans[0].X1 != 112 {
		t.Fatalf("unexpected word spans: %+v", entry)
	}
	// Identical text and invalid UTF-8 produce empty cache entries
	if eq := diffviewercore.ComputeSplitWordLineCache("same", "same", true, 4, 4, measure); len(eq.OldSpans) != 0 || len(eq.NewSpans) != 0 {
		t.Fatalf("identical lines should yield empty spans: %+v", eq)
	}
	if bad := diffviewercore.ComputeSplitWordLineCache("\xff", "ok", true, 4, 4, measure); len(bad.OldSpans) != 0 || len(bad.NewSpans) != 0 {
		t.Fatalf("invalid UTF-8 should yield empty spans: %+v", bad)
	}

	var cache diffviewercore.SplitWordCache
	hunks := []diffviewercore.Hunk{{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 1}}
	lineTop := func(_ diffviewercore.Side, line int) float64 { return float64(line) * 20 }
	lineText := func(side diffviewercore.Side, _ int) string {
		if side == diffviewercore.SideOld {
			return "var a = oldVal"
		}
		return "var a = newVal"
	}
	params := diffviewercore.SplitWordProjectParams{
		StageY:            10,
		LocalTop:          0,
		LocalBottom:       100,
		ScrollY:           0,
		LineHeight:        20,
		GutterW:           40,
		CharW:             8,
		TrackW:            10,
		ClassicIndicators: true,
		Pane:              diffviewercore.PaneLayout{OldX: 0, OldW: 300, NewX: 301, NewW: 300},
		CacheKey:          diffviewercore.SplitWordCacheKey{OldVer: 1, NewVer: 1, Inline: diffviewercore.InlineWord, OldTabSize: 4, NewTabSize: 4, Scale: 1},
		WantOld:           true,
		WantNew:           true,
	}
	hls := diffviewercore.ProjectSplitWordHighlights(nil, &cache, params, hunks, lineTop, lineText, measure)
	if len(hls) != 2 || hls[0].Side != diffviewercore.SideOld || hls[1].Side != diffviewercore.SideNew {
		t.Fatalf("unexpected projected highlights: %+v", hls)
	}
	// Overflowing line width skips highlight on narrow pane
	narrowParams := params
	narrowParams.Pane.OldW = 80
	narrowParams.Pane.NewW = 80
	hlsNarrow := diffviewercore.ProjectSplitWordHighlights(hls, &cache, narrowParams, hunks, lineTop, lineText, measure)
	if len(hlsNarrow) != 0 {
		t.Fatalf("overflowing lines must skip word overlay, got %+v", hlsNarrow)
	}
	// Cache invalidates on key change, evicts at MaxSplitWordCachePairs, and resets
	params.CacheKey.OldVer = 2
	params.NoLineNumbers = true
	hls2 := diffviewercore.ProjectSplitWordHighlights(hls, &cache, params, hunks, lineTop, lineText, measure)
	if len(hls2) != 2 {
		t.Fatalf("expected 2 highlights after key change, got %+v", hls2)
	}
	if empty := diffviewercore.ProjectSplitWordHighlights(hls2, nil, params, hunks, lineTop, lineText, measure); len(empty) != 0 {
		t.Fatalf("nil cache must return 0 highlights, got %d", len(empty))
	}
	// Eviction path when exceeding MaxSplitWordCachePairs
	var bigCache diffviewercore.SplitWordCache
	bigCache.SyncKey(params.CacheKey)
	for i := range diffviewercore.MaxSplitWordCachePairs + 2 {
		_ = bigCache.GetOrCompute(i, i, func() string { return "a" }, func() string { return "b" }, true, 4, 4, measure)
	}
	bigCache.Reset()
	cache.Reset()

	// Horizontal scroll shifts and clips per-pane word highlights.
	scrolled := params
	scrolled.NoLineNumbers = false
	scrolled.OldScrollX = 0
	scrolled.NewScrollX = 200
	hlsScrolled := diffviewercore.ProjectSplitWordHighlights(nil, &cache, scrolled, hunks, lineTop, lineText, measure)
	if len(hlsScrolled) != 1 || hlsScrolled[0].Side != diffviewercore.SideOld {
		t.Fatalf("horizontally scrolled new pane should clip off-screen word highlight, got %+v", hlsScrolled)
	}
	scrolled.NewScrollX = 80
	hlsPartial := diffviewercore.ProjectSplitWordHighlights(nil, &cache, scrolled, hunks, lineTop, lineText, measure)
	if len(hlsPartial) != 2 || hlsPartial[1].Side != diffviewercore.SideNew || hlsPartial[1].Rect.X < scrolled.Pane.NewX+scrolled.GutterW {
		t.Fatalf("partially scrolled highlight not shifted/clipped into new pane text area: %+v", hlsPartial)
	}
}
