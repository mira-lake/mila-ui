package motion_test

import (
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextShimmerShapeCacheHitAndInvalidation(t *testing.T) {
	t.Run("generation-only-invalidation-with-fixed-locale", func(t *testing.T) {
		start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		mounted := ui.NewSignal(true)
		var ctx *ui.Context

		tt := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Box().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.RGB(0, 0, 0))).Children(func() {
				ui.Show(mounted, func() {
					motion.TextShimmer("直 Shimmer", motion.TextShimmerOptions{
						Active:         prop.True,
						Period:         time.Second,
						Started:        start,
						BaseColor:      constColor(s.RGB(80, 80, 80)),
						HighlightColor: constColor(s.RGB(240, 240, 240)),
						FontSize:       18,
						SingleLine:     true,
					}).Style(s.Width(280))
				})
			})
		}, testkit.WithSize(360, 100), testkit.WithNow(start))
		t.Cleanup(func() { tt.SetLocale("") })
		tt.SetLocale("zh-Hans")
		tt.Frame()

		textSys := ctx.TextSystem()
		if textSys == nil {
			t.Fatal("missing window TextSystem")
		}

		// Steady shimmer animation frames actually run leaf.Draw (moving the beam)
		// while reusing the cached shaped layout with zero reshapes.
		beforeAnim := tt.SnapshotRGBA()
		madeBefore := textSys.LayoutsMade()
		tt.AssertBudget("steady shimmer frames without rebuild or reshape", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			tt.Advance(64 * time.Millisecond)
		})
		if testkit.ImagesEqual(beforeAnim, tt.SnapshotRGBA()) {
			t.Fatal("steady shimmer Advance did not repaint leaf.Draw")
		}
		if got := textSys.LayoutsMade(); got != madeBefore {
			t.Fatalf("steady shimmer repaint reshaped text: LayoutsMade %d -> %d", madeBefore, got)
		}

		// Keep c.Locale() fixed ("zh-Hans", so key.lang does not change) and advance ONLY
		// TextSystem.Generation() via SetLanguage("ja"). Advancing past the ambient frame timer
		// runs leaf.Draw with Measured == 0; deleting textGen from shimmerLayoutKey must fail.
		genBefore := textSys.Generation()
		madeBefore = textSys.LayoutsMade()
		textSys.SetLanguage("ja")
		if textSys.Generation() == genBefore {
			t.Fatalf("SetLanguage(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
		}
		tt.AssertBudget("generation-only shimmer invalidation without rebuild or measure", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
		}, func() {
			tt.Advance(40 * time.Millisecond)
		})
		if textSys.LayoutsMade() <= madeBefore {
			t.Fatalf("generation-only bump kept stale shimmer layout cache: LayoutsMade %d -> %d", madeBefore, textSys.LayoutsMade())
		}
		jaAt := tt.Now()
		jaCached := tt.SnapshotRGBA()

		renderRef := func(textLang string) *testkit.Harness {
			var refCtx *ui.Context
			ref := testkit.New(t, func() {
				refCtx = ui.Current()
				ui.Box().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.RGB(0, 0, 0))).Children(func() {
					motion.TextShimmer("直 Shimmer", motion.TextShimmerOptions{
						Active:         prop.True,
						Period:         time.Second,
						Started:        start,
						BaseColor:      constColor(s.RGB(80, 80, 80)),
						HighlightColor: constColor(s.RGB(240, 240, 240)),
						FontSize:       18,
						SingleLine:     true,
					}).Style(s.Width(280))
				})
			}, testkit.WithSize(360, 100), testkit.WithNow(start))
			ref.SetLocale("zh-Hans")
			refCtx.TextSystem().SetLanguage(textLang)
			ref.Frame()
			ref.Advance(64 * time.Millisecond)
			ref.Advance(40 * time.Millisecond)
			if !ref.Now().Equal(jaAt) {
				t.Fatalf("reference clock misaligned: got %v, want %v", ref.Now().Sub(start), jaAt.Sub(start))
			}
			return ref
		}
		zhRef := renderRef("zh-Hans").SnapshotRGBA()
		jaRef := renderRef("ja").SnapshotRGBA()
		if !testkit.ImagesEqual(jaCached, jaRef) {
			t.Fatalf("generation-invalidated shimmer pixels do not match fresh ja reference (diff=%d)", testkit.DiffPixels(jaCached, jaRef))
		}
		if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhRef, jaCached) {
			t.Fatal("generation-invalidated shimmer kept zh-Hans glyph pixels after switching to ja")
		}

		// Also verify full SetLocale, RTL, scale, mode, and unmount cleanup.
		tt.SetLocale("ja")
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.SetScale(2)
		tt.Frame()
		tt.SetMode(theme.AppearanceDark)
		tt.Frame()
		testkit.AssertCleanUnmount(t, tt, mounted)
	})

	t.Run("rtl-narrow-fallback-transition-and-settled", func(t *testing.T) {
		const rtlLong = "مرحبا بالعالم نص عربي طويل جدا للاختصار"
		start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		widthSig := ui.NewSignal(float32(340))
		mounted := ui.NewSignal(true)
		var (
			host ui.Element
			ctx  *ui.Context
		)

		tt := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Box().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.RGB(0, 0, 0))).Children(func() {
				ui.Show(mounted, func() {
					host = motion.TextShimmer(rtlLong, motion.TextShimmerOptions{
						Active:         prop.True,
						Period:         time.Second,
						Started:        start,
						BaseColor:      constColor(s.RGB(180, 180, 180)),
						HighlightColor: constColor(s.RGB(255, 255, 255)),
						FontSize:       16,
						SingleLine:     true,
					}).Style(s.Width(widthSig.Get))
				})
			})
		}, testkit.WithSize(400, 96), testkit.WithNow(start))
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		if !shimmerScheduled(tt) {
			t.Fatal("wide RTL shimmer did not enter animated sweep before narrowing")
		}

		textSys := ctx.TextSystem()
		if textSys == nil {
			t.Fatal("missing window TextSystem")
		}

		// Narrow width below RTL text extent to force needNativeFallback = true.
		// Frame 1 is the transition frame painted via cached fallbackLayout; it must not flash blank.
		widthSig.Set(72)
		tt.Frame()
		transitionImg := tt.SnapshotRGBA()
		if _, painted := testkit.PaintedBoundsIn(transitionImg, tt.PixelRect(host.Bounds()), s.RGB(0, 0, 0), 2); !painted {
			t.Fatal("RTL narrow fallback transition frame flashed blank instead of painting cached fallbackLayout")
		}

		// Settled native RTL ellipsized fallback must stop scheduling frames and match a fresh narrow RTL reference.
		tt.SettleFrames(2)
		if shimmerScheduled(tt) {
			t.Fatal("settled narrow RTL fallback kept scheduling shimmer frames")
		}
		settledImg := tt.SnapshotRGBA()
		ref := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.RGB(0, 0, 0))).Children(func() {
				motion.TextShimmer(rtlLong, motion.TextShimmerOptions{
					Active:         prop.False,
					Period:         time.Second,
					Started:        start,
					BaseColor:      constColor(s.RGB(180, 180, 180)),
					HighlightColor: constColor(s.RGB(255, 255, 255)),
					FontSize:       16,
					SingleLine:     true,
				}).Style(s.Width(72))
			})
		}, testkit.WithSize(400, 96), testkit.WithNow(start))
		ref.SetDirection(ui.RightToLeft)
		ref.SettleFrames(2)
		if !testkit.ImagesEqual(settledImg, ref.SnapshotRGBA()) {
			t.Fatalf("settled narrow RTL fallback does not match fresh native RTL reference (diff=%d)",
				testkit.DiffPixels(settledImg, ref.SnapshotRGBA()))
		}

		// Steady frames while in RTL fallback must not reshape fallbackLayout.
		madeBefore := textSys.LayoutsMade()
		tt.Advance(64 * time.Millisecond)
		if got := textSys.LayoutsMade(); got != madeBefore {
			t.Fatalf("steady narrow RTL fallback reshaped text: LayoutsMade %d -> %d", madeBefore, got)
		}

		testkit.AssertCleanUnmount(t, tt, mounted)
	})
}

func TestShimmerDropsInactiveLayout(t *testing.T) {
	txt := ui.NewSignal("processing")
	active := ui.NewSignal(true)
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		motion.TextShimmer(txt, motion.TextShimmerOptions{Active: active.Get}).Style(s.Width(180))
	})
	layout := weak.Make(c.ShapeText(txt.Peek(), s.Of(s.Font(c.Theme().Font), s.FontSize(c.Theme().FontSize), s.FontWeight(s.Regular)), 180))
	c.TextSystem().SetLanguage("ja")
	runtime.GC()
	if layout.Value() == nil {
		t.Fatal("test did not capture active layout")
	}
	active.Set(false)
	txt.Set("done")
	h.Frame()
	runtime.GC()
	if layout.Value() != nil {
		t.Error("inactive component retained old layout")
	}
	runtime.KeepAlive(h)
}
