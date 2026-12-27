package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type gutterCacheCase struct {
	name         string
	layout       editor.DiffLayout
	indicators   editor.DiffIndicators
	inline       editor.DiffInline
	wrap         bool
	noBackground bool
	oldSrc       string
	newSrc       string
	features     string
	uiFamily     string
	lang         string
}

func mountGutterCacheViewer(t *testing.T, cfg gutterCacheCase) (*testkit.Harness, *ui.Context, *ui.Signal[bool], *editor.DiffState, *int) {
	t.Helper()
	var ctx *ui.Context
	mounts := 0
	mounted := ui.NewSignal(true)
	d := &editor.DiffState{
		Old:          editor.NewBuffer(cfg.oldSrc),
		New:          editor.NewBuffer(cfg.newSrc),
		Layout:       cfg.layout,
		Indicators:   cfg.indicators,
		Inline:       cfg.inline,
		Wrap:         cfg.wrap,
		NoBackground: cfg.noBackground,
		Font:         editor.Font{Features: cfg.features},
	}
	viewH := float32(140)
	winH := float32(180)
	if cfg.wrap {
		// Give wrapped multi-line cases enough vertical room so both logical
		// lines remain visible under wider fonts (such as Pango or CoreText).
		viewH = 340
		winH = 380
	}
	h := testkit.New(t, func() {
		ctx = ui.Current()
		if sys := ctx.TextSystem(); sys != nil {
			if cfg.uiFamily != "" {
				sys.SetUIFamily(cfg.uiFamily)
			}
			if cfg.lang != "" {
				sys.SetLanguage(cfg.lang)
			}
		}
		ui.Show(mounted, func() {
			mounts++
			diffviewer.DiffViewer(d, diffviewer.Options{
				HideHeader: true,
				HideStatus: true,
				Height:     viewH,
			})
		})
	}, testkit.WithSize(520, winH), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	return h, ctx, mounted, d, &mounts
}

func waitDiffSettled(t *testing.T, h *testkit.Harness, d *editor.DiffState) {
	t.Helper()
	h.Frame()
	if !d.Comparing() {
		return
	}
	testkit.WaitUntil(t, nil, 2*time.Second, func() bool {
		if h.FrameRequested() {
			h.Frame()
		}
		return !d.Comparing()
	})
	h.Frame()
}

func evictSDKTextLayouts(ctx *ui.Context) {
	sys := ctx.TextSystem()
	for range 250 {
		sys.EndFrame()
	}
}

func TestDiffViewerGutterTextCacheInvalidatesOnTextSystemGeneration(t *testing.T) {
	cases := []struct {
		name     string
		target   gutterCacheCase
		control  gutterCacheCase
		minExtra uint64
	}{
		{
			name: "split-classic-word-highlights",
			target: gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffClassic,
				inline:     editor.DiffInlineWordAlt,
				wrap:       false,
				oldSrc:     "const word = \"直alpha\"\n",
				newSrc:     "const word = \"直beta\"\n",
			},
			control: gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffClassic,
				inline:     editor.DiffInlineNone,
				wrap:       false,
				oldSrc:     "const word = \"直alpha\"\n",
				newSrc:     "const word = \"直beta\"\n",
			},
			minExtra: 2,
		},
		{
			name: "wrapped-gutter-rows",
			target: gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffBars,
				inline:     editor.DiffInlineNone,
				wrap:       true,
				oldSrc:     strings.Repeat("直alpha ", 18) + "\n" + strings.Repeat("直gamma ", 18) + "\n",
				newSrc:     strings.Repeat("直beta ", 18) + "\n" + strings.Repeat("直delta ", 18) + "\n",
			},
			control: gutterCacheCase{
				layout:       editor.DiffSplit,
				indicators:   editor.DiffBars,
				inline:       editor.DiffInlineNone,
				wrap:         true,
				noBackground: true,
				oldSrc:       strings.Repeat("直alpha ", 18) + "\n" + strings.Repeat("直gamma ", 18) + "\n",
				newSrc:       strings.Repeat("直beta ", 18) + "\n" + strings.Repeat("直delta ", 18) + "\n",
			},
			minExtra: 4,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderStaticRef := func(cfg gutterCacheCase, lang, uiFamily string) *testkit.Harness {
				refCfg := cfg
				refCfg.lang = lang
				refCfg.uiFamily = uiFamily
				ref, _, _, _, _ := mountGutterCacheViewer(t, refCfg)
				ref.Frame()
				return ref
			}

			// Do not call h.SetLocale here: editor.DiffView tracks window locale
			// inside the inner ui.Dynamic, so only direct TextSystem mutations
			// keep the inner DiffView mounted and exercise textGen invalidation.
			h, ctx, mounted, d, mounts := mountGutterCacheViewer(t, tc.target)
			sys := ctx.TextSystem()
			if sys == nil {
				t.Fatal("expected non-nil TextSystem on software test harness")
			}
			sys.SetUIFamily("sans-serif")
			sys.SetLanguage("zh-Hans")
			d.Refresh()
			h.Frame()

			beforeImg := h.SnapshotRGBA()
			genBefore := sys.Generation()

			// Steady refresh under unchanged generation must neither rebuild
			// elements nor reshape cached gutter measurements.
			madeSteady := sys.LayoutsMade()
			h.AssertBudget("steady-refresh", testkit.Budget{Made: testkit.Zero}, func() {
				d.Refresh()
				h.Frame()
			})
			if *mounts != 1 {
				t.Fatalf("DiffViewer remounted on steady refresh: mounts=%d", *mounts)
			}
			if got := sys.LayoutsMade(); got != madeSteady {
				t.Fatalf("steady refresh reshaped cached gutter text: LayoutsMade %d -> %d", madeSteady, got)
			}

			// Advance TextSystem.Generation() directly without touching locale.
			sys.SetUIFamily("monospace")
			sys.SetLanguage("ja")
			if sys.Generation() <= genBefore {
				t.Fatalf("TextSystem generation did not advance: before=%d after=%d", genBefore, sys.Generation())
			}
			madeBefore := sys.LayoutsMade()
			h.AssertBudget("text-system-generation", testkit.Budget{Made: testkit.Zero}, func() {
				d.Refresh()
				h.Frame()
			})
			targetDelta := sys.LayoutsMade() - madeBefore
			if *mounts != 1 {
				t.Fatalf("DiffViewer unexpectedly remounted across generation change: mounts=%d", *mounts)
			}

			if tc.minExtra > 0 {
				ch, cctx, cmounted, cd, _ := mountGutterCacheViewer(t, tc.control)
				csys := cctx.TextSystem()
				csys.SetUIFamily("sans-serif")
				csys.SetLanguage("zh-Hans")
				cd.Refresh()
				ch.Frame()

				csys.SetUIFamily("monospace")
				csys.SetLanguage("ja")
				cMadeBefore := csys.LayoutsMade()
				ch.AssertBudget("control-text-system-generation", testkit.Budget{Made: testkit.Zero}, func() {
					cd.Refresh()
					ch.Frame()
				})
				controlDelta := csys.LayoutsMade() - cMadeBefore
				if targetDelta < controlDelta+tc.minExtra {
					t.Fatalf("generation bump did not invalidate gutter cache: target LayoutsMade delta=%d, control delta=%d, want >= %d", targetDelta, controlDelta, controlDelta+tc.minExtra)
				}
				testkit.AssertCleanUnmount(t, ch, cmounted)
			}

			// Refresh measures the new generation before the native editor has
			// repainted every retained glyph. Invalidate the window surface
			// without changing the wrapping width or remounting the viewer.
			height := float32(h.Image().Bounds().Dy())
			h.Resize(520, height+1)
			h.Resize(520, height)
			if *mounts != 1 {
				t.Fatal("repainting the window remounted the viewer")
			}
			afterImg := h.SnapshotRGBA()
			beforeRef := renderStaticRef(tc.target, "zh-Hans", "sans-serif").SnapshotRGBA()
			afterRef := renderStaticRef(tc.target, "ja", "monospace").SnapshotRGBA()

			if !testkit.ImagesEqual(afterImg, afterRef) {
				t.Fatal("invalidated DiffViewer did not match fresh reference pixels for updated generation")
			}
			if !testkit.ImagesEqual(beforeRef, afterRef) && testkit.ImagesEqual(beforeImg, afterImg) {
				t.Fatal("DiffViewer reused stale cached text measurements after TextSystem generation change")
			}

			testkit.AssertCleanUnmount(t, h, mounted)
		})
	}
}

func TestDiffViewerGutterTextCacheInvalidatesOnFontFeatures(t *testing.T) {
	cases := []struct {
		name     string
		target   gutterCacheCase
		control  gutterCacheCase
		minExtra uint64
	}{
		{
			name: "split-classic-word-highlights",
			target: gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffClassic,
				inline:     editor.DiffInlineWordAlt,
				wrap:       false,
				oldSrc:     "const op = a != b // alpha\n",
				newSrc:     "const op = a -> b // beta\n",
			},
			control: gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffClassic,
				inline:     editor.DiffInlineNone,
				wrap:       false,
				oldSrc:     "const op = a != b // alpha\n",
				newSrc:     "const op = a -> b // beta\n",
			},
			minExtra: 2,
		},
		{
			name: "wrapped-gutter-rows",
			target: gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffBars,
				inline:     editor.DiffInlineNone,
				wrap:       true,
				oldSrc:     strings.Repeat("a != b -> ", 18) + "\n" + strings.Repeat("c != d -> ", 18) + "\n",
				newSrc:     strings.Repeat("a == b => ", 18) + "\n" + strings.Repeat("c == d => ", 18) + "\n",
			},
			control: gutterCacheCase{
				layout:       editor.DiffSplit,
				indicators:   editor.DiffBars,
				inline:       editor.DiffInlineNone,
				wrap:         true,
				noBackground: true,
				oldSrc:       strings.Repeat("a != b -> ", 18) + "\n" + strings.Repeat("c != d -> ", 18) + "\n",
				newSrc:       strings.Repeat("a == b => ", 18) + "\n" + strings.Repeat("c == d => ", 18) + "\n",
			},
			minExtra: 4,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, ctx, mounted, d, mounts := mountGutterCacheViewer(t, tc.target)
			sys := ctx.TextSystem()
			h.Frame()
			beforeImg := h.SnapshotRGBA()

			madeBefore := sys.LayoutsMade()
			h.AssertBudget("font-features-refresh", testkit.Budget{Made: testkit.Zero}, func() {
				d.Font.Features = "-liga"
				d.Refresh()
				h.Frame()
			})
			targetDelta := sys.LayoutsMade() - madeBefore
			if *mounts != 1 {
				t.Fatalf("DiffViewer remounted on Font.Features update: mounts=%d", *mounts)
			}

			if tc.minExtra > 0 {
				ch, cctx, cmounted, cd, _ := mountGutterCacheViewer(t, tc.control)
				csys := cctx.TextSystem()
				ch.Frame()
				cMadeBefore := csys.LayoutsMade()
				ch.AssertBudget("control-font-features-refresh", testkit.Budget{Made: testkit.Zero}, func() {
					cd.Font.Features = "-liga"
					cd.Refresh()
					ch.Frame()
				})
				controlDelta := csys.LayoutsMade() - cMadeBefore
				if targetDelta < controlDelta+tc.minExtra {
					t.Fatalf("Font.Features change did not invalidate gutter cache: target LayoutsMade delta=%d, control delta=%d, want >= %d", targetDelta, controlDelta, controlDelta+tc.minExtra)
				}
				testkit.AssertCleanUnmount(t, ch, cmounted)
			}

			afterImg := h.SnapshotRGBA()
			beforeRefH, _, beforeMounted, _, _ := mountGutterCacheViewer(t, tc.target)
			beforeRefH.Frame()
			beforeRef := beforeRefH.SnapshotRGBA()
			testkit.AssertCleanUnmount(t, beforeRefH, beforeMounted)

			afterCfg := tc.target
			afterCfg.features = "-liga"
			afterRefH, _, afterMounted, _, _ := mountGutterCacheViewer(t, afterCfg)
			afterRefH.Frame()
			afterRef := afterRefH.SnapshotRGBA()
			testkit.AssertCleanUnmount(t, afterRefH, afterMounted)

			if !testkit.ImagesEqual(afterImg, afterRef) {
				t.Fatal("DiffViewer did not match fresh reference pixels after Font.Features update")
			}
			if !testkit.ImagesEqual(beforeRef, afterRef) && testkit.ImagesEqual(beforeImg, afterImg) {
				t.Fatal("DiffViewer reused stale cached text measurements after Font.Features update")
			}

			testkit.AssertCleanUnmount(t, h, mounted)
		})
	}
}

func TestDiffViewerGutterTextCacheLocaleSwitch(t *testing.T) {
	cfg := gutterCacheCase{
		layout:     editor.DiffSplit,
		indicators: editor.DiffClassic,
		inline:     editor.DiffInlineWordAlt,
		wrap:       false,
		oldSrc:     "const word = \"直alpha\"\n",
		newSrc:     "const word = \"直beta\"\n",
	}
	renderRef := func(locale string) *testkit.Harness {
		ref, _, _, _, _ := mountGutterCacheViewer(t, cfg)
		ref.SetLocale(locale)
		ref.Frame()
		return ref
	}

	h, _, mounted, _, mounts := mountGutterCacheViewer(t, cfg)
	h.SetLocale("zh-Hans")
	h.Frame()
	beforeImg := h.SnapshotRGBA()

	h.SetLocale("ja")
	h.Frame()
	if *mounts != 1 {
		t.Fatalf("outer DiffViewer remounted on SetLocale: mounts=%d", *mounts)
	}
	afterImg := h.SnapshotRGBA()

	beforeRef := renderRef("zh-Hans").SnapshotRGBA()
	afterRef := renderRef("ja").SnapshotRGBA()
	if !testkit.ImagesEqual(afterImg, afterRef) {
		t.Fatal("DiffViewer pixels after SetLocale did not match fresh locale reference")
	}
	if !testkit.ImagesEqual(beforeRef, afterRef) && testkit.ImagesEqual(beforeImg, afterImg) {
		t.Fatal("DiffViewer reused stale pixels after SetLocale")
	}
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestDiffViewerGutterWordCacheBoundsAndShortWordHit(t *testing.T) {
	measureDelta := func(t *testing.T, inline editor.DiffInline, oldSrc, newSrc, nextNewSrc string) uint64 {
		t.Helper()
		h, ctx, mounted, d, _ := mountGutterCacheViewer(t, gutterCacheCase{
			layout:     editor.DiffSplit,
			indicators: editor.DiffClassic,
			inline:     inline,
			wrap:       false,
			oldSrc:     oldSrc,
			newSrc:     newSrc,
		})
		sys := ctx.TextSystem()
		waitDiffSettled(t, h, d)

		// Age out MyGo's SDK layout cache without advancing TextSystem.Generation()
		// so only DiffViewer's own gutterTextCache shields repeated word shaping.
		genBefore := sys.Generation()
		evictSDKTextLayouts(ctx)
		if sys.Generation() != genBefore {
			t.Fatalf("evicting SDK text layouts unexpectedly changed generation: %d -> %d", genBefore, sys.Generation())
		}

		madeBefore := sys.LayoutsMade()
		h.AssertBudget("recompute-words-after-sdk-evict", testkit.Budget{Made: testkit.Zero}, func() {
			d.New.Reset(nextNewSrc)
			d.Refresh()
			waitDiffSettled(t, h, d)
		})
		delta := sys.LayoutsMade() - madeBefore
		testkit.AssertCleanUnmount(t, h, mounted)
		return delta
	}

	t.Run("short-words-hit-cache", func(t *testing.T) {
		oldSrc := "shortPrefix alpha\n"
		newSrc := "shortPrefix beta\n"

		targetDelta := measureDelta(t, editor.DiffInlineWordAlt, oldSrc, newSrc, newSrc)
		controlDelta := measureDelta(t, editor.DiffInlineNone, oldSrc, newSrc, newSrc)
		if targetDelta != controlDelta {
			t.Fatalf("short words missed gutterTextCache: target LayoutsMade delta=%d, control delta=%d", targetDelta, controlDelta)
		}
	})

	t.Run("oversized-words-bypass-cache", func(t *testing.T) {
		longPrefix := strings.Repeat("p", 300) + " "
		longOld := strings.Repeat("a", 300)
		longNew := strings.Repeat("b", 300)
		oldSrc := longPrefix + longOld + "\n"
		newSrc := longPrefix + longNew + "\n"

		targetDelta := measureDelta(t, editor.DiffInlineWordAlt, oldSrc, newSrc, newSrc)
		controlDelta := measureDelta(t, editor.DiffInlineNone, oldSrc, newSrc, newSrc)
		if targetDelta <= controlDelta {
			t.Fatalf("oversized words (>256B) were unexpectedly cached: target LayoutsMade delta=%d <= control delta=%d", targetDelta, controlDelta)
		}
	})

	t.Run("byte-budget-evicts-old-entries", func(t *testing.T) {
		runEvictionProbe := func(inline editor.DiffInline) uint64 {
			canaryOld := "canaryPrefix oldTok\n"
			canaryNew := "canaryPrefix newTok\n"
			h, ctx, mounted, d, _ := mountGutterCacheViewer(t, gutterCacheCase{
				layout:     editor.DiffSplit,
				indicators: editor.DiffClassic,
				inline:     inline,
				wrap:       false,
				oldSrc:     canaryOld,
				newSrc:     canaryNew,
			})
			sys := ctx.TextSystem()
			waitDiffSettled(t, h, d)

			// Populate >64 KiB of unique <=256B segments across edits to trigger byte-cap reset.
			pad := strings.Repeat("x", 180)
			for i := range 200 {
				a := fmt.Sprintf("k%04dA%s", i, pad)
				b := fmt.Sprintf("k%04dB%s", i, pad)
				d.Old.Reset(a + "\n")
				d.New.Reset(b + "\n")
				d.Refresh()
				waitDiffSettled(t, h, d)
			}

			genBefore := sys.Generation()
			evictSDKTextLayouts(ctx)
			if sys.Generation() != genBefore {
				t.Fatalf("evicting SDK text layouts unexpectedly changed generation: %d -> %d", genBefore, sys.Generation())
			}

			madeBefore := sys.LayoutsMade()
			d.Old.Reset(canaryOld)
			d.New.Reset(canaryNew)
			d.Refresh()
			waitDiffSettled(t, h, d)
			delta := sys.LayoutsMade() - madeBefore
			testkit.AssertCleanUnmount(t, h, mounted)
			return delta
		}

		targetDelta := runEvictionProbe(editor.DiffInlineWordAlt)
		controlDelta := runEvictionProbe(editor.DiffInlineNone)
		if targetDelta <= controlDelta {
			t.Fatalf("cache byte budget (>64 KiB) did not evict earlier canary entries: target LayoutsMade delta=%d <= control delta=%d", targetDelta, controlDelta)
		}
	})
}
