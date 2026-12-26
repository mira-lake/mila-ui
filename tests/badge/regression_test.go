package badge_test

import (
	"image"
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func forceGCUntil[T any](t *testing.T, wp weak.Pointer[T], desc string) {
	t.Helper()
	for range 20 {
		runtime.GC()
		if wp.Value() == nil {
			return
		}
		runtime.Gosched()
	}
	if wp.Value() != nil {
		t.Fatalf("%s remained strongly referenced after GC", desc)
	}
}

func makeFreshBitmap() (*ui.Bitmap, weak.Pointer[ui.Bitmap]) {
	bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	return bmp, weak.Make(bmp)
}

func makeFreshSVG() (*ui.SVG, weak.Pointer[ui.SVG]) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M2 2h12v12H2z"/></svg>`))
	return svg, weak.Make(svg)
}

func TestBadgeTypographyIsolatesParentAndNormalizesNewlines(t *testing.T) {
	t.Run("ignores inherited letter spacing and italic", func(t *testing.T) {
		var plainCount, spacedCount, plainText, spacedText ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					plainCount = badge.Count(12345678, badge.Options{Max: badge.NoMax})
					plainText = badge.Text("BETA1234", badge.Options{})
				})
				ui.Row().Style(s.Gap(12), s.LetterSpacing(4), s.Italic(true), s.TabSize(8), s.BreakAll(true), s.FontFeatures("kern=0")).Children(func() {
					spacedCount = badge.Count(12345678, badge.Options{Max: badge.NoMax})
					spacedText = badge.Text("BETA1234", badge.Options{})
				})
			})
		}, testkit.WithSize(480, 140), testkit.WithReduceMotion(true))

		plainCountW := plainCount.Bounds().W
		spacedCountW := spacedCount.Bounds().W
		plainTextW := plainText.Bounds().W
		spacedTextW := spacedText.Bounds().W

		// Find both rendered text nodes and verify neither overflows nor gets clipped.
		if math.Abs(float64(spacedCountW-plainCountW)) > 0.5 {
			t.Fatalf("count pill width changed under parent LetterSpacing/Italic: plain=%v spaced=%v", plainCountW, spacedCountW)
		}
		if math.Abs(float64(spacedTextW-plainTextW)) > 0.5 {
			t.Fatalf("text pill width changed under parent LetterSpacing/Italic: plain=%v spaced=%v", plainTextW, spacedTextW)
		}

		// Verify rendered glyphs match pixel-for-pixel between plain and styled-parent rows.
		img := h.Image()
		compareRects := func(name string, a, b ui.Rect) {
			t.Helper()
			w, ht := int(math.Floor(float64(min(a.W, b.W)))), int(math.Floor(float64(min(a.H, b.H))))
			diffs := 0
			for dy := range ht {
				for dx := range w {
					if img.RGBAAt(int(a.X)+dx, int(a.Y)+dy) != img.RGBAAt(int(b.X)+dx, int(b.Y)+dy) {
						diffs++
					}
				}
			}
			if diffs > 0 {
				t.Fatalf("%s pixels differed under inherited LetterSpacing/Italic (%d mismatched pixels): plain=%v spaced=%v", name, diffs, a, b)
			}
		}
		compareRects("count pill", plainCount.Bounds(), spacedCount.Bounds())
		compareRects("text pill", plainText.Bounds(), spacedText.Bounds())
	})

	t.Run("default theme isolates ancestor font without clipping", func(t *testing.T) {
		const sample = "iiiiiiii"
		const digits = 12345678
		var plainCount, serifCount, monoCount, plainText, serifText, monoText ui.Element
		var defaultCountW, defaultTextW float32
		h := testkit.New(t, func() {
			c := ui.Current()
			tok := theme.TokensOf().Peek()
			if tok.Typography.UIFont != "" {
				t.Fatalf("expected default theme UIFont to be empty, got %q", tok.Typography.UIFont)
			}
			defaultCountW = c.ShapeText("12345678", s.Of(s.FontSize(tok.Typography.Micro), s.FontWeight(s.Semibold), s.FontFeatures("tnum")), 0).Width
			defaultTextW = c.ShapeText(sample, s.Of(s.FontSize(tok.Typography.Micro), s.FontWeight(s.Semibold)), 0).Width
			ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					plainCount = badge.Count(digits, badge.Options{Max: badge.NoMax})
					plainText = badge.Text(sample, badge.Options{})
				})
				ui.Row().Style(s.Gap(12), s.Font("serif")).Children(func() {
					serifCount = badge.Count(digits, badge.Options{Max: badge.NoMax})
					serifText = badge.Text(sample, badge.Options{})
				})
				ui.Row().Style(s.Gap(12), s.Font("monospace")).Children(func() {
					monoCount = badge.Count(digits, badge.Options{Max: badge.NoMax})
					monoText = badge.Text(sample, badge.Options{})
				})
			})
		}, testkit.WithSize(480, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		if plainCount.Bounds().W+0.1 < defaultCountW+10 {
			t.Fatalf("default count pill too narrow: pill=%v shaped=%v", plainCount.Bounds(), defaultCountW)
		}
		if plainText.Bounds().W+0.1 < defaultTextW+10 {
			t.Fatalf("default text pill too narrow: pill=%v shaped=%v", plainText.Bounds(), defaultTextW)
		}

		img := h.Image()
		compare := func(name string, a, b ui.Rect) {
			t.Helper()
			if math.Abs(float64(a.W-b.W)) > 0.5 || math.Abs(float64(a.H-b.H)) > 0.5 {
				t.Fatalf("%s size mismatch: plain=%v inherited=%v", name, a, b)
			}
			w, ht := int(math.Floor(float64(min(a.W, b.W)))), int(math.Floor(float64(min(a.H, b.H))))
			diffs := 0
			for dy := range ht {
				for dx := range w {
					if img.RGBAAt(int(a.X)+dx, int(a.Y)+dy) != img.RGBAAt(int(b.X)+dx, int(b.Y)+dy) {
						diffs++
					}
				}
			}
			if diffs > 0 {
				t.Fatalf("%s pixels differed under ancestor font (%d mismatched pixels): plain=%v inherited=%v", name, diffs, a, b)
			}
		}
		compare("count under serif", plainCount.Bounds(), serifCount.Bounds())
		compare("text under serif", plainText.Bounds(), serifText.Bounds())
		compare("count under monospace", plainCount.Bounds(), monoCount.Bounds())
		compare("text under monospace", plainText.Bounds(), monoText.Bounds())
	})

	t.Run("custom theme UIFont applies to both measurement and rendering without clipping", func(t *testing.T) {
		const sample = "iiiiiiii"
		const digits = 11111111

		var defaultTextEl ui.Element
		hDefault := testkit.New(t, func() {
			ui.Row().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
				defaultTextEl = badge.Text(sample, badge.Options{})
			})
		}, testkit.WithSize(360, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		defaultWidth := defaultTextEl.Bounds().W

		var monoTextEl, monoCountEl, spacedMonoTextEl, spacedMonoCountEl ui.Element
		var shapedTextW, shapedCountW float32
		monoOpts := theme.AppearanceOptions{
			Mode:       theme.AppearanceLight,
			Typography: theme.TypographyOptions{UIFont: "monospace"},
		}
		hMono := testkit.New(t, func() {
			c := ui.Current()
			tok := theme.TokensOf().Peek()
			shapedTextW = c.ShapeText(sample, s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Micro), s.FontWeight(s.Semibold)), 0).Width
			shapedCountW = c.ShapeText("11111111", s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Micro), s.FontWeight(s.Semibold), s.FontFeatures("tnum")), 0).Width
			ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					monoTextEl = badge.Text(sample, badge.Options{})
					monoCountEl = badge.Count(digits, badge.Options{Max: badge.NoMax})
				})
				ui.Row().Style(s.Gap(12), s.Font("serif"), s.LetterSpacing(4), s.Italic(true)).Children(func() {
					spacedMonoTextEl = badge.Text(sample, badge.Options{})
					spacedMonoCountEl = badge.Count(digits, badge.Options{Max: badge.NoMax})
				})
			})
		}, testkit.WithSize(420, 140), testkit.WithAppearanceOptions(monoOpts), testkit.WithReduceMotion(true))
		_ = hDefault

		monoTextRect := monoTextEl.Bounds()
		monoCountRect := monoCountEl.Bounds()
		if monoTextRect.W <= defaultWidth+4 {
			t.Fatalf("custom monospace UIFont pill width %v did not reflect wider monospace font over default %v", monoTextRect.W, defaultWidth)
		}
		if monoTextRect.W+0.1 < shapedTextW+10 {
			t.Fatalf("custom theme UIFont text pill clipped: pill=%v shaped=%v", monoTextRect, shapedTextW)
		}
		if monoCountRect.W+0.1 < shapedCountW+10 {
			t.Fatalf("custom theme UIFont count pill clipped: pill=%v shaped=%v", monoCountRect, shapedCountW)
		}
		if math.Abs(float64(spacedMonoTextEl.Bounds().W-monoTextRect.W)) > 0.5 {
			t.Fatalf("custom UIFont text pill width changed under styled parent: plain=%v spaced=%v", monoTextRect.W, spacedMonoTextEl.Bounds().W)
		}
		if math.Abs(float64(spacedMonoCountEl.Bounds().W-monoCountRect.W)) > 0.5 {
			t.Fatalf("custom UIFont count pill width changed under styled parent: plain=%v spaced=%v", monoCountRect.W, spacedMonoCountEl.Bounds().W)
		}
		img := hMono.Image()
		compare := func(name string, a, b ui.Rect) {
			t.Helper()
			w, ht := int(math.Floor(float64(min(a.W, b.W)))), int(math.Floor(float64(min(a.H, b.H))))
			diffs := 0
			for dy := range ht {
				for dx := range w {
					if img.RGBAAt(int(a.X)+dx, int(a.Y)+dy) != img.RGBAAt(int(b.X)+dx, int(b.Y)+dy) {
						diffs++
					}
				}
			}
			if diffs > 0 {
				t.Fatalf("%s differed under styled parent with custom UIFont (%d pixels): plain=%v spaced=%v", name, diffs, a, b)
			}
		}
		compare("custom UIFont text pill", monoTextRect, spacedMonoTextEl.Bounds())
		compare("custom UIFont count pill", monoCountRect, spacedMonoCountEl.Bounds())
	})

	t.Run("normalizes multiline text before measuring and rendering", func(t *testing.T) {
		const raw = "WWWWWWWW\nWWWWWWWW"
		const want = "WWWWWWWW WWWWWWWW"
		if got := badge.DisplayText(badge.Item{Text: raw}); got != want {
			t.Fatalf("DisplayText(%q) = %q, want %q", raw, got, want)
		}
		var pillEl ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
				pillEl = badge.Text(raw, badge.Options{})
			})
		}, testkit.WithSize(420, 80), testkit.WithReduceMotion(true))

		textRect := h.MustFind(want)
		pillRect := pillEl.Bounds()
		if pillRect.W+0.1 < textRect.W+10 {
			t.Fatalf("multiline normalized pill too narrow for text: pill=%v text=%v", pillRect, textRect)
		}
		if textRect.X < pillRect.X || textRect.X+textRect.W > pillRect.X+pillRect.W+0.1 {
			t.Fatalf("normalized text escapes pill bounds: pill=%v text=%v", pillRect, textRect)
		}
	})
}

func TestPresenceAvatarReleasesInitialBitmapAndSVG(t *testing.T) {
	t.Run("initial bitmap collected after clearing", func(t *testing.T) {
		var imgSig *ui.Signal[*ui.Bitmap]
		var wp weak.Pointer[ui.Bitmap]
		func() {
			bmp, weakBmp := makeFreshBitmap()
			wp = weakBmp
			imgSig = ui.NewSignal(bmp)
		}()
		h := testkit.New(t, func() {
			badge.PresenceAvatar("Node", badge.PresenceAvatarOptions{
				Image: imgSig.Get,
			})
		}, testkit.WithSize(120, 80))

		imgSig.Set(nil)
		h.Frame()
		h.Frame()
		forceGCUntil(t, wp, "initial PresenceAvatar Bitmap")
	})

	t.Run("initial SVG collected after clearing", func(t *testing.T) {
		var iconSig *ui.Signal[*ui.SVG]
		var wp weak.Pointer[ui.SVG]
		func() {
			svg, weakSVG := makeFreshSVG()
			wp = weakSVG
			iconSig = ui.NewSignal(svg)
		}()
		h := testkit.New(t, func() {
			badge.PresenceAvatar("Node", badge.PresenceAvatarOptions{
				Icon: iconSig.Get,
			})
		}, testkit.WithSize(120, 80))

		iconSig.Set(nil)
		h.Frame()
		h.Frame()
		forceGCUntil(t, wp, "initial PresenceAvatar SVG")
	})
}

func TestBadgeBoxDisableAnimationsReleasesExitSnapshot(t *testing.T) {
	var iconSig *ui.Signal[*ui.SVG]
	var wp weak.Pointer[ui.SVG]
	func() {
		svg, weakSVG := makeFreshSVG()
		wp = weakSVG
		iconSig = ui.NewSignal(svg)
	}()
	invisible := ui.NewSignal(false)
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Row().Style(s.Padding(24)).Children(func() {
			badge.Box(-1, badge.Options{
				Icon:      iconSig.Get,
				Invisible: invisible.Get,
				Label:     prop.Str("Status icon"),
			}, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
		})
	}, testkit.WithSize(180, 100))

	h.MustAccessNamed("Status icon")
	ctx.DisableAnimations()
	iconSig.Set(nil)
	invisible.Set(true)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessNamed("Status icon"); ok {
		t.Fatal("icon badge still accessible after instant hide")
	}
	forceGCUntil(t, wp, "Box exit snapshot SVG after DisableAnimations")
}

func TestBadgeBoxFlexAndPercentageSizing(t *testing.T) {
	t.Run("grow and percent on wrapper stretch target", func(t *testing.T) {
		var directGrow, wrappedGrow, wrappedPct ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(12), s.Width(264)).Children(func() {
				ui.Row().Style(s.Width(200)).Children(func() {
					directGrow = ui.Button("Direct").Style(s.Grow(1))
				})
				ui.Row().Style(s.Width(200)).Children(func() {
					badge.Box(3, badge.Options{}, func() {
						wrappedGrow = ui.Button("WrappedGrow")
					}).Style(s.Grow(1))
				})
				ui.Row().Style(s.Width(240)).Children(func() {
					badge.Box(3, badge.Options{}, func() {
						wrappedPct = ui.Button("WrappedPct")
					}).Style(s.Width(s.Percent(50)))
				})
			})
		}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
		h.Frame()

		if math.Abs(float64(wrappedGrow.Bounds().W-directGrow.Bounds().W)) > 0.5 {
			t.Fatalf("wrapped Grow(1) button width = %v, want %v", wrappedGrow.Bounds().W, directGrow.Bounds().W)
		}
		if math.Abs(float64(wrappedPct.Bounds().W-120)) > 0.5 {
			t.Fatalf("wrapped Percent(50) button width = %v, want 120", wrappedPct.Bounds().W)
		}
	})

	t.Run("caller Shrink overrides default non-shrinking wrapper", func(t *testing.T) {
		var boxEl ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(80)).Children(func() {
				boxEl = badge.Box(3, badge.Options{}, func() {
					ui.Box().Style(s.MinWidth(0), s.Width(140), s.Height(24))
				}).Style(s.Shrink(1), s.MinWidth(0))
			})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))
		h.Frame()

		if boxEl.Bounds().W > 80.5 {
			t.Fatalf("Box with caller Shrink(1) did not shrink: width = %v, want <= 80", boxEl.Bounds().W)
		}
	})

	t.Run("PresenceAvatar keeps fixed size inside stretched Column", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(200), s.Padding(8)).Children(func() {
				badge.PresenceAvatar("Runner", badge.PresenceAvatarOptions{
					Presence: presenceConst(badge.PresenceOnline),
				})
			})
		}, testkit.WithSize(240, 100), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		av := h.MustAccessByRole(ui.RoleImage, "Runner, Online")
		if math.Abs(float64(av.Bounds.W-36)) > 0.5 || math.Abs(float64(av.Bounds.H-36)) > 0.5 {
			t.Fatalf("PresenceAvatar stretched in Column: bounds=%+v, want 36x36", av.Bounds)
		}
	})
}

func TestBadgeBoxAutoAnchorUsesResolvedDisplayForm(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			pres := ui.NewSignal(badge.PresenceNone)
			h := testkit.New(t, func() {
				ui.Row().Direction(dir).Style(s.Padding(32), s.Gap(40)).Children(func() {
					badge.Box(77, badge.Options{
						Presence: pres.Get,
						Label:    prop.Str("MixedCount"),
					}, func() {
						ui.Box().Style(s.Width(36), s.Height(36)).Label("CountHost")
					})
					badge.Box(-1, badge.Options{
						Icon:     iconConst(icons.Check()),
						Presence: pres.Get,
						Label:    prop.Str("MixedIcon"),
					}, func() {
						ui.Box().Style(s.Width(36), s.Height(36)).Label("IconHost")
					})
					badge.Box(-1, badge.Options{
						Presence: pres.Get,
						Label:    prop.Str("PurePresence"),
					}, func() {
						ui.Box().Style(s.Width(36), s.Height(36)).Label("PresenceHost")
					})
				})
			}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))

			countHost := h.MustFind("CountHost")
			countNone := h.MustFind("MixedCount")
			iconHost := h.MustFind("IconHost")
			iconNone := h.MustFind("MixedIcon")

			pres.Set(badge.PresenceOnline)
			h.Frame()
			countOnline := h.MustFind("MixedCount")
			iconOnline := h.MustFind("MixedIcon")
			presHost := h.MustFind("PresenceHost")
			presOnline := h.MustFind("PurePresence")

			if countOnline != countNone {
				t.Fatalf("dir=%v count pill moved when Presence toggled: none=%v online=%v", dir, countNone, countOnline)
			}
			if countOnline.Y+countOnline.H/2 > countHost.Y+countHost.H/2 {
				t.Fatalf("dir=%v count pill anchored at bottom instead of top: host=%v badge=%v", dir, countHost, countOnline)
			}
			if iconOnline != iconNone || iconOnline.Y+iconOnline.H/2 > iconHost.Y+iconHost.H/2 {
				t.Fatalf("dir=%v icon pill moved or anchored at bottom: host=%v none=%v online=%v", dir, iconHost, iconNone, iconOnline)
			}
			if presOnline.Y+presOnline.H/2 < presHost.Y+presHost.H/2 {
				t.Fatalf("dir=%v pure presence dot anchored at top instead of bottom: host=%v badge=%v", dir, presHost, presOnline)
			}
		})
	}
}

func TestBadgeCountCancelsWidthTransitionWhenScrolledOutOrHidden(t *testing.T) {
	t.Run("scrolled out mid transition", func(t *testing.T) {
		count := ui.NewSignal(9)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(220), s.Height(100), s.Overflow(s.Scroll), s.Padding(12), s.Gap(16)).Children(func() {
				ui.Row().Style(s.Gap(24), s.NoShrink(true)).Children(func() {
					badge.Count(count.Get, badge.Options{Max: badge.NoMax})
					badge.Box(count.Get, badge.Options{Max: badge.NoMax}, func() {
						ui.Box().Style(s.Width(28), s.Height(28))
					})
				})
				ui.Box().Style(s.Width(200), s.Height(400), s.NoShrink(true))
			})
		}, testkit.WithSize(240, 120))
		h.Frame()

		// Start width transition while visible in viewport.
		count.Set(1234567)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("width transition did not start while in view")
		}

		// Immediately scroll out of view.
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, 500)
		h.Frame()
		h.Frame()

		before := h.Stats()
		h.Advance(64 * time.Millisecond)
		after := h.Stats()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("scrolled-out width transition kept animating: animating=%v frameReq=%v", h.Animating(), h.FrameRequested())
		}
		if after.Measured-before.Measured != 0 || after.Arranged-before.Arranged != 0 {
			t.Fatalf("scrolled-out width transition caused extra layout: measured=%d arranged=%d",
				after.Measured-before.Measured, after.Arranged-before.Arranged)
		}
	})

	t.Run("hidden ancestor mid transition", func(t *testing.T) {
		count := ui.NewSignal(9)
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Hidden(hidden.Get).Style(s.Padding(16), s.Gap(12)).Children(func() {
				badge.Count(count.Get, badge.Options{Max: badge.NoMax})
				badge.Box(count.Get, badge.Options{Max: badge.NoMax}, func() {
					ui.Box().Style(s.Width(28), s.Height(28))
				})
			})
		}, testkit.WithSize(240, 120))
		h.Frame()

		count.Set(1234567)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("width transition did not start while visible")
		}

		hidden.Set(true)
		h.Frame()
		h.Frame()

		before := h.Stats()
		h.Advance(64 * time.Millisecond)
		after := h.Stats()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("hidden-ancestor width transition kept animating: animating=%v frameReq=%v", h.Animating(), h.FrameRequested())
		}
		if after.Measured-before.Measured != 0 || after.Arranged-before.Arranged != 0 {
			t.Fatalf("hidden-ancestor width transition caused extra layout: measured=%d arranged=%d",
				after.Measured-before.Measured, after.Arranged-before.Arranged)
		}
	})
}

func TestBadgeCappedCountAndAvatarPresenceAvoidRedundantReadsAndRepaints(t *testing.T) {
	t.Run("inline Count capped update", func(t *testing.T) {
		count := ui.NewSignal(100)
		reads := 0
		h := testkit.New(t, func() {
			badge.Count(func() int {
				reads++
				return count.Get()
			}, badge.Options{Max: 99})
		}, testkit.WithSize(120, 60))
		h.SettleFrames(2)

		reads = 0
		before := h.Stats()
		count.Set(101)
		h.Frame()
		after := h.Stats()
		if reads > 1 {
			t.Fatalf("capped Count read getter %d times, want <= 1", reads)
		}
		if painted := after.Painted - before.Painted; painted != 0 {
			t.Fatalf("capped Count repainted %d times on unchanged display text, want 0", painted)
		}
	})

	t.Run("Box capped update", func(t *testing.T) {
		count := ui.NewSignal(100)
		reads := 0
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(20)).Children(func() {
				badge.Box(func() int {
					reads++
					return count.Get()
				}, badge.Options{Max: 99}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			})
		}, testkit.WithSize(120, 80))
		h.SettleFrames(2)

		reads = 0
		before := h.Stats()
		count.Set(101)
		h.Frame()
		after := h.Stats()
		if reads > 1 {
			t.Fatalf("capped Box read getter %d times, want <= 1", reads)
		}
		if painted := after.Painted - before.Painted; painted != 0 {
			t.Fatalf("capped Box repainted %d times on unchanged display text, want 0", painted)
		}
	})

	t.Run("Box Dot ignores count updates", func(t *testing.T) {
		count := ui.NewSignal(100)
		reads := 0
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(20)).Children(func() {
				badge.Box(func() int {
					reads++
					return count.Get()
				}, badge.Options{Dot: true}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			})
		}, testkit.WithSize(120, 80))
		h.SettleFrames(2)

		reads = 0
		before := h.Stats()
		count.Set(101)
		h.Frame()
		after := h.Stats()
		if reads != 0 {
			t.Fatalf("Dot Box read ignored count getter %d times, want 0", reads)
		}
		if painted := after.Painted - before.Painted; painted != 0 {
			t.Fatalf("Dot Box repainted %d times on ignored count change, want 0", painted)
		}
	})

	t.Run("PresenceAvatar presence toggle does not re-read Image", func(t *testing.T) {
		bmp, _ := makeFreshBitmap()
		img := ui.NewSignal(bmp)
		pres := ui.NewSignal(badge.PresenceOnline)
		imgReads := 0
		h := testkit.New(t, func() {
			badge.PresenceAvatar("Node", badge.PresenceAvatarOptions{
				Image: func() *ui.Bitmap {
					imgReads++
					return img.Get()
				},
				Presence: pres.Get,
			})
		}, testkit.WithSize(120, 80))
		h.SettleFrames(2)

		imgReads = 0
		pres.Set(badge.PresenceBusy)
		h.Frame()
		if imgReads != 0 {
			t.Fatalf("PresenceAvatar toggling Presence re-read Image getter %d times, want 0", imgReads)
		}
	})
}

func TestBadgeLabelToggleDoesNotRemountPillOrCancelRoll(t *testing.T) {
	count := ui.NewSignal(9)
	lbl := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16)).Children(func() {
			badge.Count(count.Get, badge.Options{Label: lbl.Get})
		})
	}, testkit.WithSize(180, 80))
	h.SettleFrames(2)

	h.MustAccessNamed("9")
	before := h.Stats()
	lbl.Set("Unread alerts")
	h.Frame()
	after := h.Stats()

	if made := after.Made - before.Made; made != 0 {
		t.Fatalf("toggling Label remounted pill (%d nodes made, want 0)", made)
	}
	if measured := after.Measured - before.Measured; measured != 0 {
		t.Fatalf("toggling Label triggered layout (%d measured, want 0)", measured)
	}
	if shaped := after.Shaped - before.Shaped; shaped != 0 {
		t.Fatalf("toggling Label re-shaped text (%d shaped, want 0)", shaped)
	}
	h.MustAccessNamed("Unread alerts")
	if _, ok := h.AccessNamed("9"); ok {
		t.Fatal("inner count text still exposed separately after explicit Label set")
	}

	// Changing count and Label together must preserve the numeric roll animation.
	count.Set(10)
	lbl.Set("")
	h.Frame()
	if !h.FrameRequested() && !h.Animating() {
		t.Fatal("simultaneous Count and Label change lost numeric roll animation")
	}
	h.Advance(600 * time.Millisecond)
	h.MustAccessNamed("10")
}

func TestHiddenInlineBadgeTakesZeroParentGap(t *testing.T) {
	count := ui.NewSignal(0)
	var dynA, dynB, staticA, staticB ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				dynA = ui.Box().Style(s.Width(20), s.Height(20))
				badge.Count(count.Get, badge.Options{})
				dynB = ui.Box().Style(s.Width(20), s.Height(20))
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				staticA = ui.Box().Style(s.Width(20), s.Height(20))
				badge.Count(0, badge.Options{})
				staticB = ui.Box().Style(s.Width(20), s.Height(20))
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithReduceMotion(true))
	h.Frame()

	dynGap := dynB.Bounds().X - (dynA.Bounds().X + dynA.Bounds().W)
	staticGap := staticB.Bounds().X - (staticA.Bounds().X + staticA.Bounds().W)
	if math.Abs(float64(dynGap-10)) > 0.5 {
		t.Fatalf("hidden dynamic Count inflated parent Gap: got %v, want 10", dynGap)
	}
	if math.Abs(float64(staticGap-10)) > 0.5 {
		t.Fatalf("hidden static Count inflated parent Gap: got %v, want 10", staticGap)
	}

	count.Set(5)
	h.Frame()
	shownGap := dynB.Bounds().X - (dynA.Bounds().X + dynA.Bounds().W)
	if shownGap <= 20 {
		t.Fatalf("visible Count did not expand row gap: got %v", shownGap)
	}

	count.Set(0)
	h.Frame()
	rehiddenGap := dynB.Bounds().X - (dynA.Bounds().X + dynA.Bounds().W)
	if math.Abs(float64(rehiddenGap-10)) > 0.5 {
		t.Fatalf("re-hidden dynamic Count kept extra Gap: got %v, want 10", rehiddenGap)
	}
}

func TestIconWithPresenceAccessibilityMatchesSummary(t *testing.T) {
	item := badge.Item{
		Icon:     icons.Check(),
		Presence: badge.PresenceOnline,
	}
	var summaryEN, summaryZH string
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		badge.Badge(badge.Options{
			Icon:     iconConst(icons.Check()),
			Presence: presenceConst(badge.PresenceOnline),
		})
		ui.Effect(func() {
			switch rev.Get() {
			case 1:
				summaryEN = badge.AccessibleSummary(item)
			case 2:
				summaryZH = badge.AccessibleSummary(item)
			}
		})
	}, testkit.WithSize(120, 60))

	h.SetLocale("en")
	rev.Set(1)
	h.Frame()
	if summaryEN != "Online" {
		t.Fatalf("AccessibleSummary (en) = %q, want Online", summaryEN)
	}
	h.MustAccessNamed(summaryEN)

	h.SetLocale("zh-Hans")
	rev.Set(2)
	h.Frame()
	if summaryZH != "在线" {
		t.Fatalf("AccessibleSummary (zh-Hans) = %q, want 在线", summaryZH)
	}
	h.MustAccessNamed(summaryZH)
}

func TestStatusBadgeDoesNotSwallowPresenceWhenLabelContainsWord(t *testing.T) {
	pres := ui.NewSignal(badge.PresenceOnline)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			badge.StatusBadge("Online Store", badge.Options{Presence: pres.Get})
			badge.StatusBadge("Online", badge.Options{Presence: presenceConst(badge.PresenceOnline)})
			badge.StatusBadge("Regional gateway · Online", badge.Options{Presence: presenceConst(badge.PresenceOnline)})
		})
	}, testkit.WithSize(280, 140))

	h.SetLocale("en")
	h.Frame()
	h.MustAccessNamed("Online Store, Online")
	h.MustAccessNamed("Online")
	if _, ok := h.AccessNamed("Online, Online"); ok {
		t.Fatal("exact-match StatusBadge duplicated presence status")
	}
	h.MustAccessNamed("Regional gateway · Online")
	if _, ok := h.AccessNamed("Regional gateway · Online, Online"); ok {
		t.Fatal("delimited-suffix StatusBadge duplicated presence status")
	}

	pres.Set(badge.PresenceNone)
	h.Frame()
	if _, ok := h.AccessNamed("Online Store, Online"); ok {
		t.Fatal("StatusBadge kept Online status after PresenceNone")
	}
	h.MustAccessNamed("Online Store")
}

func TestInlineCutoutUsesResolvedAlphaForGeometry(t *testing.T) {
	adaptive := s.LightDark(s.Transparent, s.RGB(20, 20, 20))
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16), s.Align(s.Center)).Children(func() {
			badge.Badge(badge.Options{
				Dot:         true,
				Label:       prop.Str("AdaptiveDot"),
				CutoutColor: colorConst(adaptive),
			})
			badge.Text("NEW", badge.Options{
				Label:       prop.Str("AdaptivePill"),
				CutoutColor: colorConst(adaptive),
			})
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	dotLight := h.MustAccessByRole(ui.RoleStatus, "AdaptiveDot").Bounds
	pillLight := h.MustFind("AdaptivePill")
	if math.Abs(float64(dotLight.W-8)) > 0.5 || math.Abs(float64(dotLight.H-8)) > 0.5 {
		t.Fatalf("Light adaptive transparent cutout inflated dot: bounds=%v, want 8x8", dotLight)
	}
	if math.Abs(float64(pillLight.H-18)) > 0.5 {
		t.Fatalf("Light adaptive transparent cutout inflated pill: bounds=%v, want H=18", pillLight)
	}

	h.SetMode(theme.AppearanceDark)
	h.Frame()
	dotDark := h.MustAccessByRole(ui.RoleStatus, "AdaptiveDot").Bounds
	pillDark := h.MustFind("AdaptivePill")
	if math.Abs(float64(dotDark.W-11)) > 0.5 || math.Abs(float64(dotDark.H-11)) > 0.5 {
		t.Fatalf("Dark adaptive opaque cutout did not add ring to dot: bounds=%v, want 11x11", dotDark)
	}
	if math.Abs(float64(pillDark.H-21)) > 0.5 {
		t.Fatalf("Dark adaptive opaque cutout did not add ring to pill: bounds=%v, want H=21", pillDark)
	}
}

func TestBadgeTextIgnoresOverriddenOptionsTextGetter(t *testing.T) {
	other := ui.NewSignal("ignored")
	reads := 0
	h := testkit.New(t, func() {
		badge.Text("Fixed", badge.Options{
			Text: func() string {
				reads++
				return other.Get()
			},
		})
	}, testkit.WithSize(160, 60))
	h.Frame()

	other.Set("changed")
	h.Frame()
	if reads != 0 {
		t.Fatalf("Text read overridden Options.Text getter %d times, want 0", reads)
	}
	if !h.HasText("Fixed") {
		t.Fatal("missing positional Fixed badge text")
	}
}

func TestIconBadgeTooltipWithDecorativeAndCornerBox(t *testing.T) {
	var decorEl ui.Element
	clicks := 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(40), s.Gap(24)).Children(func() {
			decorEl = badge.Badge(badge.Options{
				Icon:       iconConst(icons.Check()),
				Tone:       toneConst(badge.Success),
				Label:      prop.Str("Verified tip"),
				Decorative: true,
			})
			badge.Box(-1, badge.Options{
				Icon:  iconConst(icons.Check()),
				Tone:  toneConst(badge.Success),
				Label: prop.Str("Corner tip"),
			}, func() {
				ui.Button("TargetBtn").OnClick(func() { clicks++ })
			})
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.Frame()

	if _, ok := h.AccessNamed("Verified tip"); ok {
		t.Fatal("Decorative icon badge exposed accessible name")
	}
	r := decorEl.Bounds()
	h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	h.Advance(700 * time.Millisecond)
	if !h.HasText("Verified tip") {
		t.Fatalf("Decorative standalone icon badge did not show hover tooltip: texts=%q", h.Texts())
	}

	// Box overlay remains input-transparent so the target receives clicks.
	h.MustClick("TargetBtn")
	if clicks != 1 {
		t.Fatalf("Box target click count = %d, want 1", clicks)
	}
}

func TestPresenceAvatarStatusLabelWithPresenceNone(t *testing.T) {
	pres := ui.NewSignal(badge.PresenceOnline)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			badge.PresenceAvatar("host", badge.PresenceAvatarOptions{
				Presence:    pres.Get,
				StatusLabel: prop.Str("Ready"),
			})
			badge.PresenceAvatar("plain", badge.PresenceAvatarOptions{
				StatusLabel: prop.Str("Ready"),
			})
		})
	}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustAccessByRole(ui.RoleImage, "host, Ready")
	h.MustAccessByRole(ui.RoleImage, "plain")
	if _, ok := h.AccessNamed("plain, Ready"); ok {
		t.Fatal("PresenceAvatar without Presence announced StatusLabel")
	}

	pres.Set(badge.PresenceNone)
	h.Frame()
	if _, ok := h.AccessNamed("host, Ready"); ok {
		t.Fatal("PresenceAvatar with PresenceNone still announced StatusLabel")
	}
	h.MustAccessByRole(ui.RoleImage, "host")
}

func BenchmarkBadgeCappedCountUpdate(b *testing.B) {
	count := ui.NewSignal(100)
	h := testkit.New(b, func() {
		badge.Count(count.Get, badge.Options{Max: 99})
	}, testkit.WithSize(120, 60))
	h.SettleFrames(2)
	b.ReportAllocs()
	n := 100
	for b.Loop() {
		n++
		count.Set(n)
		h.Frame()
	}
}

func BenchmarkBadgeBoxCappedCountUpdate(b *testing.B) {
	count := ui.NewSignal(100)
	h := testkit.New(b, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			badge.Box(count.Get, badge.Options{Max: 99}, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
		})
	}, testkit.WithSize(120, 80))
	h.SettleFrames(2)
	b.ReportAllocs()
	n := 100
	for b.Loop() {
		n++
		count.Set(n)
		h.Frame()
	}
}

func BenchmarkPresenceAvatarPresenceToggle(b *testing.B) {
	bmp, _ := makeFreshBitmap()
	img := ui.NewSignal(bmp)
	pres := ui.NewSignal(badge.PresenceOnline)
	h := testkit.New(b, func() {
		badge.PresenceAvatar("Node", badge.PresenceAvatarOptions{
			Image:    img.Get,
			Presence: pres.Get,
		})
	}, testkit.WithSize(120, 80), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	b.ReportAllocs()
	step := 0
	for b.Loop() {
		step++
		if step%2 == 0 {
			pres.Set(badge.PresenceOnline)
		} else {
			pres.Set(badge.PresenceBusy)
		}
		h.Frame()
	}
}
