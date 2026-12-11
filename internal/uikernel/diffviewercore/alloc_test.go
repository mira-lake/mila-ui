package diffviewercore_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("ProjectGutterBandsAndFillerStripes", func(t *testing.T) {
		hunks := []diffviewercore.Hunk{
			{OldStart: 0, OldEnd: 4, NewStart: 0, NewEnd: 4},
			{OldStart: 10, OldEnd: 12, NewStart: 10, NewEnd: 12},
		}
		params := diffviewercore.GutterProjectParams{
			StageRect:         diffviewercore.Rect{X: 0, Y: 0, W: 600, H: 200},
			LocalTop:          0,
			LocalBottom:       200,
			ScrollY:           0,
			LineHeight:        20,
			GutterW:           46,
			CharW:             8,
			TrackW:            10,
			Layout:            diffviewercore.LayoutSplit,
			ClassicIndicators: true,
			Pane:              diffviewercore.PaneLayout{OldX: 0, OldW: 300, NewX: 301, NewW: 299},
			WantOld:           true,
			WantNew:           true,
		}
		lineTop := func(_ diffviewercore.Side, line int) float64 { return float64(line) * 20 }
		bands := make([]diffviewercore.GutterBand, 0, 16)
		stripes := make([][2][2]float32, 0, 64)
		clip := diffviewercore.Rect{X: 46, Y: 0, W: 200, H: 80}
		corner := [2]float64{46, 80}

		bands = diffviewercore.ProjectGutterBands(bands, params, hunks, nil, lineTop, nil)
		stripes = diffviewercore.FillerStripes(stripes, clip, corner)

		allocs := testing.AllocsPerRun(50, func() {
			bands = diffviewercore.ProjectGutterBands(bands, params, hunks, nil, lineTop, nil)
			stripes = diffviewercore.FillerStripes(stripes, clip, corner)
		})
		if allocs != 0 {
			t.Fatalf("gutter/stripes steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ProjectSplitWordHighlightsCached", func(t *testing.T) {
		var cache diffviewercore.SplitWordCache
		hunks := []diffviewercore.Hunk{{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 2}}
		lineTop := func(_ diffviewercore.Side, line int) float64 { return float64(line) * 20 }
		lineText := func(side diffviewercore.Side, _ int) string {
			if side == diffviewercore.SideOld {
				return "const oldValue = 1"
			}
			return "const newValue = 2"
		}
		measure := func(s string) float32 { return float32(len(s)) * 8 }
		params := diffviewercore.SplitWordProjectParams{
			StageY:            0,
			LocalTop:          0,
			LocalBottom:       120,
			ScrollY:           0,
			LineHeight:        20,
			GutterW:           46,
			CharW:             8,
			TrackW:            10,
			ClassicIndicators: true,
			Pane:              diffviewercore.PaneLayout{OldX: 0, OldW: 320, NewX: 321, NewW: 320},
			CacheKey:          diffviewercore.SplitWordCacheKey{OldVer: 1, NewVer: 1, Inline: diffviewercore.InlineWord, OldTabSize: 4, NewTabSize: 4, Scale: 1},
			WantOld:           true,
			WantNew:           true,
		}
		buf := make([]diffviewercore.SplitWordHighlight, 0, 16)
		buf = diffviewercore.ProjectSplitWordHighlights(buf, &cache, params, hunks, lineTop, lineText, measure)

		allocs := testing.AllocsPerRun(50, func() {
			buf = diffviewercore.ProjectSplitWordHighlights(buf, &cache, params, hunks, lineTop, lineText, measure)
		})
		if allocs != 0 {
			t.Fatalf("cached ProjectSplitWordHighlights allocs = %v, want 0", allocs)
		}
	})

	t.Run("TurnChangesWarmCachesAndAggregation", func(t *testing.T) {
		inputs := []diffviewercore.IdentityInput{
			{ID: "f1", Path: "ui/diffviewer/viewer.go", Kind: diffviewercore.FileModified},
			{ID: "f2", Path: "ui/diffviewer/gutter.go", Kind: diffviewercore.FileAdded},
			{ID: "f3", Path: "ui/diffviewer/statistics.go", Kind: diffviewercore.FileDeleted},
		}
		var idCache diffviewercore.IdentityCache
		var cwCache diffviewercore.CountWidthCache
		var rowCache diffviewercore.RowMeasureCache
		fk := diffviewercore.FontKey{Font: "ui", FontSize: 13, Zoom: 1}
		measure := func(s string) float32 { return float32(len(s)) * 7 }

		var bounds diffviewercore.CountBounds
		bounds.Observe(42, 18, diffviewercore.StatsComplete)
		_ = idCache.Sync(len(inputs), func(i int) diffviewercore.IdentityInput { return inputs[i] })
		_ = cwCache.Resolve(fk, bounds, measure)
		_, _, _, _ = rowCache.Resolve(fk, "viewer.go", "ui/diffviewer", 500, 30, 6, 1, false, true, measure, measure)

		allocs := testing.AllocsPerRun(50, func() {
			var agg diffviewercore.StatsAggregator
			agg.Add(10, 2, diffviewercore.StatsComplete)
			agg.Add(20, 4, diffviewercore.StatsComplete)
			_, _, _, _ = agg.Result()
			_ = idCache.Sync(len(inputs), func(i int) diffviewercore.IdentityInput { return inputs[i] })
			_ = cwCache.Resolve(fk, bounds, measure)
			_, _, _, _ = rowCache.Resolve(fk, "viewer.go", "ui/diffviewer", 500, 30, 6, 1, false, true, measure, measure)
		})
		if allocs != 0 {
			t.Fatalf("turn-changes warm caches steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ScopeHintLookupWarm", func(t *testing.T) {
		lines := make([]string, 30)
		lines[5] = "func Build() {"
		for i := range lines {
			if lines[i] == "" {
				lines[i] = "    work()"
			}
		}
		hunks := []diffviewercore.Hunk{
			{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 1},
			{OldStart: 20, OldEnd: 21, NewStart: 20, NewEnd: 21},
		}
		var cache diffviewercore.ScopeHintCache
		cache.Rebuild(1, 1, 3, hunks, len(lines), func(i int) string { return lines[i] })
		cache.BeginFrame()
		lineTop := func(int) float64 { return 100 }
		_ = cache.HintForGap(13, len(lines), lineTop)

		allocs := testing.AllocsPerRun(50, func() {
			_ = cache.HintForGap(13, len(lines), lineTop)
		})
		if allocs != 0 {
			t.Fatalf("ScopeHintCache.HintForGap warm allocs = %v, want 0", allocs)
		}
	})
}
