package calendar_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func evictSDKTextLayouts(ctx *ui.Context) {
	sys := ctx.TextSystem()
	for range 250 {
		sys.EndFrame()
	}
}

func reelDrumRects(t *testing.T, h *testkit.Harness) []ui.Rect {
	t.Helper()
	var rects []ui.Rect
	for _, node := range h.AccessAll() {
		if node.Role != ui.RoleStepper || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
			continue
		}
		rects = append(rects, node.Bounds)
	}
	if len(rects) == 0 {
		t.Fatal("missing DateReel drum stepper nodes")
	}
	return rects
}

func cropDrumRects(img *image.RGBA, rects []ui.Rect) []*image.RGBA {
	out := make([]*image.RGBA, len(rects))
	for i, r := range rects {
		out[i] = testkit.CropRGBA(img, r)
	}
	return out
}

func drumSetsEqual(a, b []*image.RGBA) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !testkit.ImagesEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func TestDateReelShapeCacheHitAndInvalidation(t *testing.T) {
	today := calDay(2026, 11, 12)
	val := ui.NewSignal(today)
	accent := ui.NewSignal(s.Hex("#2867A8"))
	mounted := ui.NewSignal(true)
	var state calendar.DateReelState
	var ctx *ui.Context

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(mounted, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				calendar.DateReel(&state, val, calendar.DateReelOptions{
					Layout: calendar.DateReelCalendar,
					Today:  constTime(today),
					Accent: accent.Get,
				})
			})
		})
	}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
	t.Cleanup(func() { tt.SetLocale("") })
	tt.SetLocale("zh-Hans")
	tt.Frame()

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	zhDrums := cropDrumRects(tt.SnapshotRGBA(), reelDrumRects(t, tt))

	// Evict MyGo's internal TextSystem layout cache without advancing Generation()
	// so a steady drum repaint can only keep LayoutsMade flat if reelShapeCache
	// and reelMetricsCache both hit.
	evictSDKTextLayouts(ctx)
	madeBefore := textSys.LayoutsMade()
	tt.AssertBudget("steady DateReel repaint without rebuild or reshape", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		accent.Set(s.Hex("#A64E35"))
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("steady DateReel repaint reshaped text after SDK cache eviction: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Advance only TextSystem.Generation() while keeping c.Locale() fixed at "zh-Hans".
	// Both drum.Draw's reelShapeCache and reelMetricsCache must invalidate without
	// rebuilding elements so every drum's pixels match a fresh pre-configured ja reference.
	genBefore := textSys.Generation()
	madeBefore = textSys.LayoutsMade()
	textSys.SetLanguage("ja")
	if textSys.Generation() == genBefore {
		t.Fatalf("SetLanguage(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
	}
	tt.AssertBudget("DateReel language generation invalidation without rebuild", testkit.Budget{
		Made: testkit.Zero,
	}, func() {
		accent.Set(s.Hex("#2867A8"))
		tt.Frame()
	})
	if reshaped := textSys.LayoutsMade() - madeBefore; reshaped == 0 {
		t.Fatal("DateReel generation invalidation did not reshape drum entries")
	}
	jaDrums := cropDrumRects(tt.SnapshotRGBA(), reelDrumRects(t, tt))

	// Mount fresh static reference views only AFTER configuring Locale/Language/UIFamily
	// so the reference never traverses the invalidation path.
	renderRefDrums := func(textLang, uiFamily string) []*image.RGBA {
		refVal := ui.NewSignal(today)
		refAccent := ui.NewSignal(s.Hex("#2867A8"))
		refMounted := ui.NewSignal(false)
		var refState calendar.DateReelState
		var refCtx *ui.Context
		ref := testkit.New(t, func() {
			refCtx = ui.Current()
			ui.Show(refMounted, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					calendar.DateReel(&refState, refVal, calendar.DateReelOptions{
						Layout: calendar.DateReelCalendar,
						Today:  constTime(today),
						Accent: refAccent.Get,
					})
				})
			})
		}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
		ref.SetLocale("zh-Hans")
		refCtx.TextSystem().SetLanguage(textLang)
		if uiFamily != "" {
			refCtx.TextSystem().SetUIFamily(uiFamily)
		}
		refMounted.Set(true)
		ref.Frame()
		return cropDrumRects(ref.SnapshotRGBA(), reelDrumRects(t, ref))
	}
	zhRefDrums := renderRefDrums("zh-Hans", "")
	jaRefDrums := renderRefDrums("ja", "")
	if !drumSetsEqual(jaDrums, jaRefDrums) {
		t.Fatal("generation-invalidated DateReel drum pixels do not match fresh ja reference")
	}
	if !drumSetsEqual(zhRefDrums, jaRefDrums) && drumSetsEqual(zhDrums, jaDrums) {
		t.Fatal("generation-invalidated DateReel kept zh-Hans drum glyphs after switching to ja")
	}

	// Subsequent steady repaint at the new generation hits the refreshed caches again
	// even after evicting MyGo's internal TextSystem cache.
	evictSDKTextLayouts(ctx)
	madeBefore = textSys.LayoutsMade()
	tt.AssertBudget("post-invalidation steady DateReel repaint", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		accent.Set(s.Hex("#A64E35"))
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("post-invalidation steady DateReel repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Advancing Generation() via SetUIFamily also invalidates both drum paint cache and
	// column metrics cache on backends that support UI family overrides.
	genBefore = textSys.Generation()
	madeBefore = textSys.LayoutsMade()
	textSys.SetUIFamily("monospace")
	if textSys.Generation() != genBefore {
		tt.AssertBudget("DateReel UI family generation invalidation without rebuild", testkit.Budget{
			Made: testkit.Zero,
		}, func() {
			accent.Set(s.Hex("#2867A8"))
			tt.Frame()
		})
		if reshaped := textSys.LayoutsMade() - madeBefore; reshaped == 0 {
			t.Fatal("DateReel SetUIFamily invalidation did not reshape drum entries")
		}
		monoDrums := cropDrumRects(tt.SnapshotRGBA(), reelDrumRects(t, tt))
		monoRefDrums := renderRefDrums("ja", "monospace")
		if !drumSetsEqual(monoDrums, monoRefDrums) {
			t.Fatal("UI-family-invalidated DateReel drum pixels do not match fresh monospace reference")
		}
		if !drumSetsEqual(jaRefDrums, monoRefDrums) && drumSetsEqual(jaDrums, monoDrums) {
			t.Fatal("UI-family-invalidated DateReel kept previous font pixels after SetUIFamily")
		}
	}

	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.SetScale(2)
	tt.Frame()
	tt.SetMode(theme.AppearanceDark)
	tt.Frame()
	tt.SetLocale("ja")
	tt.Frame()
	testkit.AssertCleanUnmount(t, tt, mounted)
}
