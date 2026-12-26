package tabs_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func evictSDKTextLayouts(ctx *ui.Context) {
	sys := ctx.TextSystem()
	for range 250 {
		sys.EndFrame()
	}
}

func TestTabsNativeTruncationAndRepaint(t *testing.T) {
	selected := ui.NewSignal("short")
	mounted := ui.NewSignal(true)
	const clippedLabel = "直签概览超长标签用于验证裁剪提示与缓存命中"
	items := []tabs.Item{
		{ID: "short", Label: "直签概览"},
		{ID: "clipped", Label: clippedLabel},
	}
	var ctx *ui.Context

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(mounted, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant:     tabs.Line,
					MaxTabWidth: 110,
				})
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
	t.Cleanup(func() { tt.SetLocale("") })
	tt.SetLocale("zh-Hans")
	tt.Frame()

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	// Verify clipped label detection drives the
	// tab tooltip while the short unclipped tab omits a tooltip.
	shortTab := tt.MustAccessByRole(ui.RoleTab, "直签概览")
	clippedTab := tt.MustAccessByRole(ui.RoleTab, clippedLabel)
	tt.MoveTo(ui.Point{X: clippedTab.Bounds.X + clippedTab.Bounds.W/2, Y: clippedTab.Bounds.Y + clippedTab.Bounds.H/2})
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, clippedLabel); !ok {
		t.Fatal("clipped tab missing tooltip")
	}
	tt.MoveTo(ui.Point{X: shortTab.Bounds.X + shortTab.Bounds.W/2, Y: shortTab.Bounds.Y + shortTab.Bounds.H/2})
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "直签概览"); ok {
		t.Fatal("unclipped short tab unexpectedly showed a title tooltip")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(time.Second)

	// A steady repaint should reuse native text layout even after cache eviction.
	zhCached := tt.SnapshotRGBA()
	evictSDKTextLayouts(ctx)
	madeBefore := textSys.LayoutsMade()
	tt.AssertBudget("steady tabs repaint without rebuild or reshape", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		tt.SetWindowActive(false)
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("steady tabs repaint reshaped text after SDK cache eviction: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Advance only TextSystem.Generation() while keeping c.Locale() fixed at "zh-Hans".
	// A generation change refreshes the native label and its width reservation,
	// without rebuilding the tab or its panel.
	refreshLabels := func() {
		t.Helper()
		madeBefore := textSys.LayoutsMade()
		tt.AssertBudget("refresh native labels", testkit.Budget{Made: testkit.AtMost(3 * len(items))}, func() {
			tt.SetWindowActive(true)
			tt.SettleFrames(3)
		})
		if reshaped := textSys.LayoutsMade() - madeBefore; reshaped == 0 || reshaped > uint64(4*len(items)) {
			t.Fatalf("generation change reshaped %d layouts for %d tabs", reshaped, len(items))
		}
	}
	genBefore := textSys.Generation()
	textSys.SetLanguage("ja")
	if textSys.Generation() == genBefore {
		t.Fatal("language did not advance text generation")
	}
	refreshLabels()

	// Re-verify clipped tooltip still works after generation invalidation.
	clippedTab = tt.MustAccessByRole(ui.RoleTab, clippedLabel)
	tt.MoveTo(ui.Point{X: clippedTab.Bounds.X + clippedTab.Bounds.W/2, Y: clippedTab.Bounds.Y + clippedTab.Bounds.H/2})
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, clippedLabel); !ok {
		t.Fatal("clipped tab lost tooltip after TextSystem generation invalidation")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(time.Second)

	tt.SettleFrames(3)
	// A follow-up steady repaint at the new generation reuses the same native layout
	// even after evicting MyGo's internal TextSystem cache.
	evictSDKTextLayouts(ctx)
	madeBefore = textSys.LayoutsMade()
	tt.AssertBudget("post-invalidation steady tabs repaint", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		tt.SetWindowActive(false)
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("post-invalidation steady tabs repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Changing UI family advances Generation() on backends that support UI family overrides
	// without requiring a separate measurement in the paint callback.
	genBefore = textSys.Generation()
	textSys.SetUIFamily("monospace")
	t.Cleanup(func() { textSys.SetUIFamily("") })
	if textSys.Generation() != genBefore {
		refreshLabels()
		evictSDKTextLayouts(ctx)
		madeBefore = textSys.LayoutsMade()
		tt.AssertBudget("post-uifamily steady tabs repaint", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			tt.SetWindowActive(false)
			tt.Frame()
		})
		if got := textSys.LayoutsMade(); got != madeBefore {
			t.Fatalf("post-uifamily steady tabs repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()

	// Verify full locale switch updates native ui.Text glyphs and matches a fresh static
	// reference view mounted only AFTER configuring the target locale and UI family.
	renderRef := func(loc, uiFamily string) *testkit.Harness {
		sel := ui.NewSignal("short")
		refMounted := ui.NewSignal(false)
		var refCtx *ui.Context
		ref := testkit.New(t, func() {
			refCtx = ui.Current()
			ui.Show(refMounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
					tabs.Tabs(sel, items, tabs.Options{
						Variant:     tabs.Line,
						MaxTabWidth: 110,
					})
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		ref.SetLocale(loc)
		if uiFamily != "" {
			refSys := refCtx.TextSystem()
			refSys.SetUIFamily(uiFamily)
			t.Cleanup(func() { refSys.SetUIFamily("") })
		}
		refMounted.Set(true)
		ref.Frame()
		return ref
	}
	tt.SetLocale("ja")
	tt.Frame()
	jaLocaleImg := tt.SnapshotRGBA()
	zhRef := renderRef("zh-Hans", "").SnapshotRGBA()
	jaRef := renderRef("ja", "monospace").SnapshotRGBA()
	if !testkit.ImagesEqual(jaLocaleImg, jaRef) {
		t.Fatalf("locale-switched tabs pixels do not match fresh ja/monospace reference (diff=%d)",
			testkit.DiffPixels(jaLocaleImg, jaRef))
	}
	if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhCached, jaLocaleImg) {
		t.Fatal("locale-switched tabs kept zh-Hans pixels after switching to ja/monospace")
	}

	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.SetScale(2)
	tt.Frame()
	tt.SetMode(theme.AppearanceDark)
	tt.Frame()
	testkit.AssertCleanUnmount(t, tt, mounted)
}

func TestTabLabelRefreshBudget(t *testing.T) {
	for _, mode := range []tabs.TabOverflowMode{tabs.TabOverflowScroll, tabs.TabOverflowCompress} {
		items := gestureItems()
		for i := range items {
			items[i].Attention = "notice"
		}
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			tabs.Tabs(nil, items, tabs.Options{Overflow: mode})
		}, testkit.WithReduceMotion(true))
		t.Cleanup(func() { h.SetLocale("") })
		h.SettleFrames(4)
		h.AssertBudget("native locale refresh", testkit.Budget{Made: testkit.Zero}, func() {
			h.SetLocale("ja")
			h.SettleFrames(3)
		})
		maxNodes := 3
		if mode == tabs.TabOverflowCompress {
			maxNodes = 1
		}
		delta := h.AssertBudget("refresh labels without attention markers", testkit.Budget{Made: testkit.AtMost(maxNodes * len(items))}, func() {
			ctx.TextSystem().SetLanguage("zh-Hans")
			h.SetWindowActive(false)
			h.SettleFrames(3)
		})
		if delta.Made == 0 {
			t.Fatal("label did not refresh")
		}
	}
}

func TestTabTooltipAcrossFontChange(t *testing.T) {
	const label = "An intentionally long and truncated tab label"
	var ctx *ui.Context
	items := ui.NewSignalFunc([]tabs.Item{{ID: "doc", Label: label}}, nil)
	h := testkit.New(t, func() {
		ctx = ui.Current()
		tabs.Tabs(nil, items, tabs.Options{MaxTabWidth: 100})
	}, testkit.WithReduceMotion(true))
	h.MoveTo(h.MustAccessByRole(ui.RoleTab, label).Bounds.Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, label)
	sys := ctx.TextSystem()
	gen := sys.Generation()
	sys.Forget()
	if sys.Generation() == gen {
		sys.SetLanguage("ja")
	}
	before := h.Stats().Made
	h.SetWindowActive(false)
	r := h.MustAccessByRole(ui.RoleTooltip, label).Bounds
	ref := testkit.CropRGBA(h.Image(), r)
	for i := range 4 {
		h.Frame()
		h.MustAccessByRole(ui.RoleTooltip, label)
		if !testkit.ImagesEqual(ref, testkit.CropRGBA(h.Image(), r)) {
			t.Errorf("tooltip changed on frame %d", i)
		}
	}
	if h.Stats().Made == before {
		t.Fatal("label did not refresh")
	}
	items.Set([]tabs.Item{{ID: "doc", Label: "Short"}})
	h.SettleFrames(3)
	h.MoveTo(h.MustAccessByRole(ui.RoleTab, "Short").Bounds.Center())
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Short"); ok {
		t.Fatal("unclipped label kept its tooltip")
	}
}

func BenchmarkTabsLabelRefresh(b *testing.B) {
	for _, mode := range []string{"locale", "font"} {
		b.Run(mode, func(b *testing.B) {
			items := gestureItems()
			for i := range items {
				items[i].Attention = "notice"
			}
			var ctx *ui.Context
			h := testkit.New(b, func() {
				ctx = ui.Current()
				tabs.Tabs(nil, items, tabs.Options{})
			}, testkit.WithReduceMotion(true))
			b.Cleanup(func() { h.SetLocale("") })
			h.SettleFrames(4)
			next, prev := "ja", "en"
			before := h.Stats()
			b.ReportAllocs()
			for b.Loop() {
				if mode == "locale" {
					h.SetLocale(next)
				} else {
					ctx.TextSystem().SetLanguage(next)
					h.SetWindowActive(next == "en")
					h.Frame()
				}
				h.SettleFrames(3)
				next, prev = prev, next
			}
			b.ReportMetric(float64(h.Stats().Made-before.Made)/float64(b.N), "nodes/op")
		})
	}
}
