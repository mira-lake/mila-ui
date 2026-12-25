package gauge_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeTextShapeCacheHitAndInvalidation(t *testing.T) {
	t.Run("readout-slot-without-native-label", func(t *testing.T) {
		valSig := ui.NewSignal(72.0)
		toneSig := ui.NewSignal(gauge.Accent)
		mounted := ui.NewSignal(true)
		var ctx *ui.Context

		tt := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Show(mounted, func() {
				gauge.Gauge(valSig, gauge.Options{
					Unit: prop.Str("直"),
					Tone: toneSig.Get,
				})
			})
		}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
		t.Cleanup(func() { tt.SetLocale("") })
		tt.SetLocale("zh-Hans")
		tt.Frame()

		textSys := ctx.TextSystem()
		if textSys == nil {
			t.Fatal("missing window TextSystem")
		}

		// Steady dial.Draw triggered via Tone change must actually repaint the arc
		// while reusing the cached readout layout (0 reshapes).
		zhCached := tt.SnapshotRGBA()
		madeBefore := textSys.LayoutsMade()
		tt.AssertBudget("steady readout-only gauge dial repaint without rebuild or reshape", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			toneSig.Set(gauge.Success)
			tt.Frame()
		})
		if testkit.ImagesEqual(zhCached, tt.SnapshotRGBA()) {
			t.Fatal("tone toggle did not trigger dial.Draw repaint")
		}
		if got := textSys.LayoutsMade(); got != madeBefore {
			t.Fatalf("steady readout-only gauge repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
		}

		// Advance only TextSystem.Generation() (c.Locale() stays "zh-Hans"), then trigger dial.Draw
		// back to Accent with Measured == 0: exactly 1 layout (readout slot) must reshape.
		genBefore := textSys.Generation()
		madeBefore = textSys.LayoutsMade()
		textSys.SetLanguage("ja")
		if textSys.Generation() == genBefore {
			t.Fatalf("SetLanguage(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
		}
		tt.AssertBudget("readout-slot generation invalidation without measure", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			toneSig.Set(gauge.Accent)
			tt.Frame()
		})
		if reshaped := textSys.LayoutsMade() - madeBefore; reshaped != 1 {
			t.Fatalf("readout-only gauge generation invalidation reshaped %d layouts, want exactly 1", reshaped)
		}
		jaCached := tt.SnapshotRGBA()

		renderRef := func(textLang string) *testkit.Harness {
			refTone := ui.NewSignal(gauge.Accent)
			var refCtx *ui.Context
			ref := testkit.New(t, func() {
				refCtx = ui.Current()
				gauge.Gauge(72.0, gauge.Options{
					Unit: prop.Str("直"),
					Tone: refTone.Get,
				})
			}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
			ref.SetLocale("zh-Hans")
			ref.Frame()
			refCtx.TextSystem().SetLanguage(textLang)
			refTone.Set(gauge.Success)
			ref.Frame()
			refTone.Set(gauge.Accent)
			ref.Frame()
			return ref
		}
		zhRef := renderRef("zh-Hans").SnapshotRGBA()
		jaRef := renderRef("ja").SnapshotRGBA()
		if !testkit.ImagesEqual(jaCached, jaRef) {
			t.Fatal("generation-invalidated readout gauge pixels do not match fresh ja reference")
		}
		if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhCached, jaCached) {
			t.Fatal("generation-invalidated readout gauge kept zh-Hans glyph pixels after switching to ja")
		}

		valSig.Set(88.0)
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.SetScale(2)
		tt.Frame()
		tt.SetMode(theme.AppearanceDark)
		tt.Frame()
		testkit.AssertCleanUnmount(t, tt, mounted)
	})

	t.Run("threshold-caption-slot-without-native-label", func(t *testing.T) {
		toneSig := ui.NewSignal(gauge.Accent)
		mounted := ui.NewSignal(true)
		thresholds := []gauge.GaugeThreshold{
			{From: 50, Tone: gauge.Warning, Label: "直警"},
		}
		var ctx *ui.Context

		tt := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Show(mounted, func() {
				// Pure ASCII readout ("72%") + CJK threshold caption ("直警") with Label: nil
				// so only the threshold caption carries CJK glyphs and zero native ui.Text exists.
				gauge.Gauge(72.0, gauge.Options{
					Tone:       toneSig.Get,
					Thresholds: func() []gauge.GaugeThreshold { return thresholds },
				})
			})
		}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
		t.Cleanup(func() { tt.SetLocale("") })
		tt.SetLocale("zh-Hans")
		tt.Frame()

		textSys := ctx.TextSystem()
		if textSys == nil {
			t.Fatal("missing window TextSystem")
		}

		// Steady dial.Draw triggered via base Tone signal reuses both readout and caption layouts.
		zhCached := tt.SnapshotRGBA()
		madeBefore := textSys.LayoutsMade()
		tt.AssertBudget("steady caption gauge dial repaint without rebuild or reshape", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			toneSig.Set(gauge.Success)
			tt.Frame()
		})
		if got := textSys.LayoutsMade(); got != madeBefore {
			t.Fatalf("steady caption gauge repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
		}

		// Advance only TextSystem.Generation() and trigger dial.Draw with Measured == 0:
		// BOTH readout and threshold caption slots must reshape (exact delta == 2).
		genBefore := textSys.Generation()
		madeBefore = textSys.LayoutsMade()
		textSys.SetLanguage("ja")
		if textSys.Generation() == genBefore {
			t.Fatalf("SetLanguage(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
		}
		tt.AssertBudget("caption-slot generation invalidation without measure", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			toneSig.Set(gauge.Accent)
			tt.Frame()
		})
		if reshaped := textSys.LayoutsMade() - madeBefore; reshaped != 2 {
			t.Fatalf("caption gauge generation invalidation reshaped %d layouts, want exactly 2 (readout + threshold caption)", reshaped)
		}
		jaCached := tt.SnapshotRGBA()

		renderRef := func(textLang string) *testkit.Harness {
			refTone := ui.NewSignal(gauge.Accent)
			var refCtx *ui.Context
			ref := testkit.New(t, func() {
				refCtx = ui.Current()
				gauge.Gauge(72.0, gauge.Options{
					Tone:       refTone.Get,
					Thresholds: func() []gauge.GaugeThreshold { return thresholds },
				})
			}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
			ref.SetLocale("zh-Hans")
			ref.Frame()
			refCtx.TextSystem().SetLanguage(textLang)
			refTone.Set(gauge.Success)
			ref.Frame()
			refTone.Set(gauge.Accent)
			ref.Frame()
			return ref
		}
		zhRef := renderRef("zh-Hans").SnapshotRGBA()
		jaRef := renderRef("ja").SnapshotRGBA()
		if !testkit.ImagesEqual(jaCached, jaRef) {
			t.Fatal("generation-invalidated caption gauge pixels do not match fresh ja reference")
		}
		if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhCached, jaCached) {
			t.Fatal("generation-invalidated caption gauge kept zh-Hans threshold caption glyphs after switching to ja")
		}

		tt.SetLocale("ja")
		tt.Frame()
		testkit.AssertCleanUnmount(t, tt, mounted)
	})
}

func TestGaugeThreeThemeContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				var root ui.Element
				h := testkit.NewCanvas(t, func() {
					ui.Box().Style(s.Padding(16)).Children(func() {
						root = gauge.Gauge(75.0, gauge.Options{
							Label: prop.Str("CPU"),
							Tone:  constTone(gauge.Accent),
						})
					})
				}, testkit.WithSize(260, 260), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         mode,
					HighContrast: hc,
				}), testkit.WithReduceMotion(true))
				h.Frame()

				tok := h.Tokens().Peek()
				canvasRGBA := testkit.ColorFromStyle(tok.Surface.Canvas)
				// Accent arc (tok.Selection.Mark) must satisfy >= 3.0:1 non-text contrast on Canvas.
				if cr := theme.ContrastRatio(tok.Selection.Mark, tok.Surface.Canvas); cr < theme.ContrastNonText {
					t.Errorf("gauge default accent arc contrast = %.2f:1, want >= %.1f:1", cr, theme.ContrastNonText)
				}
				// Rendered readout inside dial must satisfy >= 4.5:1 text contrast on Canvas.
				dialRect := root.Bounds()
				centerBand := ui.Rect{
					X: dialRect.X + dialRect.W*0.25,
					Y: dialRect.Y + dialRect.H*0.25,
					W: dialRect.W * 0.5,
					H: dialRect.H * 0.35,
				}
				if peak := testkit.PeakContrast(h.Image(), h.PixelRect(centerBand), canvasRGBA); peak < theme.ContrastNormalText {
					t.Errorf("gauge readout peak contrast = %.2f:1, want >= %.1f:1", peak, theme.ContrastNormalText)
				}
			})
		}
	}
}

func TestGaugeTextAttrsFollowLiveThemeFontAndMode(t *testing.T) {
	subTheme := ui.NewSignal(theme.Theme(false))
	thresholds := []gauge.GaugeThreshold{
		{From: 50, Tone: gauge.Warning, Label: "High"},
	}
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Themed(subTheme).Children(func() {
			gauge.Gauge(72.0, gauge.Options{
				Thresholds: func() []gauge.GaugeThreshold { return thresholds },
			})
		})
	}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
	tt.Frame()

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	lightSnap := tt.SnapshotRGBA()
	madeBefore := textSys.LayoutsMade()

	// Switching mode with identical font/sizes repaints colors without reshaping text layouts.
	dark := theme.Theme(true)
	dark.Font = subTheme.Peek().Font
	subTheme.Set(dark)
	tt.Frame()
	if testkit.ImagesEqual(lightSnap, tt.SnapshotRGBA()) {
		t.Fatal("dark theme override did not repaint gauge pixels")
	}
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("mode-only theme switch reshaped text: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Switching font family updates the value-typed attr cache and reshapes both readout and caption.
	madeBefore = textSys.LayoutsMade()
	mono := *dark
	mono.Font = "monospace"
	if dark.Font == "monospace" {
		mono.Font = "sans-serif"
	}
	subTheme.Set(&mono)
	tt.Frame()
	if reshaped := textSys.LayoutsMade() - madeBefore; reshaped != 2 {
		t.Fatalf("font switch reshaped %d layouts, want 2 (readout + caption)", reshaped)
	}
}
