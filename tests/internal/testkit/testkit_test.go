package testkit_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type captureTB struct {
	testing.TB
	errors []string
	fatals []string
}

type captureAbort struct{}

func (c *captureTB) Helper() {}

func (c *captureTB) Errorf(format string, args ...any) {
	c.errors = append(c.errors, fmt.Sprintf(format, args...))
}

func (c *captureTB) Error(args ...any) {
	c.errors = append(c.errors, fmt.Sprint(args...))
}

func (c *captureTB) Fatalf(format string, args ...any) {
	c.fatals = append(c.fatals, fmt.Sprintf(format, args...))
	panic(captureAbort{})
}

func (c *captureTB) Fatal(args ...any) {
	c.fatals = append(c.fatals, fmt.Sprint(args...))
	panic(captureAbort{})
}

func runExpectingFatal(fn func()) (aborted bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(captureAbort); ok {
				aborted = true
				return
			}
			panic(r)
		}
	}()
	fn()
	return false
}

func TestWithReduceMotionOverridesPreferences(t *testing.T) {
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Text("hello")
	}, testkit.WithPreferences(ui.Preferences{ReduceMotion: true}), testkit.WithReduceMotion(false))
	if ui.Untrack(ctx.Preferences).ReduceMotion {
		t.Fatal("WithReduceMotion(false) did not override Preferences.ReduceMotion=true")
	}
	_ = h

	var ctx2 *ui.Context
	h2 := testkit.New(t, func() {
		ctx2 = ui.Current()
		ui.Text("hello")
	}, testkit.WithReduceMotion(true))
	if !ui.Untrack(ctx2.Preferences).ReduceMotion {
		t.Fatal("WithReduceMotion(true) did not enable Preferences.ReduceMotion")
	}
	_ = h2
}

func TestMotionHelpersPendingSettleAndIdle(t *testing.T) {
	active := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(40),
			s.Background(s.Hex("#336699")),
			s.Opacity(func() float32 {
				if active.Get() {
					return 1
				}
				return 0.25
			}),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true}),
		)
	}, testkit.WithSize(80, 80))

	testkit.AssertIdle(t, h)
	h.AssertIdle("initial")
	if testkit.MotionPending(h) {
		t.Fatal("expected idle harness initially")
	}

	active.Set(true)
	h.Frame()
	if !testkit.MotionPending(h) {
		t.Fatal("expected MotionPending=true while opacity transition runs")
	}

	// Negative: AssertIdle fails while animating.
	capTB := &captureTB{TB: t}
	if !runExpectingFatal(func() { testkit.AssertIdle(capTB, h) }) {
		t.Fatal("AssertIdle passed while animation was pending")
	}

	// Negative: Settle fails when maxFrames is too small.
	capTB2 := &captureTB{TB: t}
	if !runExpectingFatal(func() { testkit.Settle(capTB2, h, 2) }) {
		t.Fatal("Settle(2) passed for remaining multi-frame animation")
	}

	// Positive: Settle drains remaining frames cleanly.
	frames := testkit.Settle(t, h, 20)
	if frames <= 0 {
		t.Fatalf("Settle returned %d frames, want > 0", frames)
	}
	testkit.AssertIdle(t, h)
	if d := h.Settle(time.Second); d != 0 {
		t.Fatalf("already-idle h.Settle returned %v, want 0", d)
	}
}

func TestPixelHelpers(t *testing.T) {
	bg := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	fg := color.RGBA{R: 200, G: 100, B: 50, A: 255}

	src := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for y := range 10 {
		for x := range 10 {
			src.SetNRGBA(x, y, color.NRGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A})
		}
	}
	src.SetNRGBA(4, 5, color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A})
	src.SetNRGBA(6, 7, color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A})

	rgba := testkit.ToRGBA(src)
	if rgba.RGBAAt(4, 5) != fg {
		t.Fatalf("ToRGBA pixel (4,5) = %v, want %v", rgba.RGBAAt(4, 5), fg)
	}

	cloned := testkit.CloneRGBA(rgba)
	if !testkit.ImagesEqual(rgba, cloned) {
		t.Fatal("CloneRGBA differed from source")
	}
	cloned.SetRGBA(4, 5, bg)
	if testkit.ImagesEqual(rgba, cloned) {
		t.Fatal("CloneRGBA shared backing buffer with source")
	}
	if got := testkit.DiffPixels(rgba, cloned); got != 1 {
		t.Fatalf("DiffPixels = %d, want 1", got)
	}
	diffRect, diffCount := testkit.DiffBounds(rgba, cloned)
	if diffCount != 1 || diffRect != image.Rect(4, 5, 5, 6) {
		t.Fatalf("DiffBounds = (%v, %d), want ((4,5)-(5,6), 1)", diffRect, diffCount)
	}

	painted, ok := testkit.PaintedBounds(rgba, bg, 10)
	if !ok || painted != image.Rect(4, 5, 7, 8) {
		t.Fatalf("PaintedBounds = (%v, %t), want ((4,5)-(7,8), true)", painted, ok)
	}

	crop := testkit.CropRGBA(rgba, ui.Rect{X: 4, Y: 5, W: 3, H: 3})
	if crop.Bounds() != image.Rect(0, 0, 3, 3) || crop.RGBAAt(0, 0) != fg || crop.RGBAAt(2, 2) != fg {
		t.Fatalf("CropRGBA bounds=%v pixels=(%v,%v)", crop.Bounds(), crop.RGBAAt(0, 0), crop.RGBAAt(2, 2))
	}

	if d := testkit.ColorDist(color.RGBA{R: 10, G: 20, B: 30, A: 255}, color.RGBA{R: 15, G: 10, B: 40, A: 255}); d != 25 {
		t.Fatalf("ColorDist = %d, want 25", d)
	}
	if !testkit.RGBANear(color.RGBA{R: 10, G: 20, B: 30, A: 255}, color.RGBA{R: 12, G: 18, B: 31, A: 254}, 2) {
		t.Fatal("RGBANear returned false within tolerance")
	}
	if testkit.RGBANear(color.RGBA{R: 10, G: 20, B: 30, A: 255}, color.RGBA{R: 13, G: 20, B: 30, A: 255}, 2) {
		t.Fatal("RGBANear returned true outside tolerance")
	}

	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(s.Fill),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
		)
	}, testkit.WithSize(32, 32), testkit.WithMode(theme.AppearanceLight))
	snap1 := testkit.SnapshotRGBA(h)
	h.SetMode(theme.AppearanceBlack)
	snap2 := h.SnapshotRGBA()
	if testkit.ImagesEqual(snap1, snap2) {
		t.Fatal("SnapshotRGBA did not isolate frames across mode change")
	}
}

func TestContrastAndLiveThemeSwitchHelpers(t *testing.T) {
	if got := testkit.StandardAppearances(); len(got) != 3 {
		t.Fatalf("StandardAppearances len = %d, want 3", len(got))
	}
	if got := testkit.ContrastAppearances(); len(got) != 4 {
		t.Fatalf("ContrastAppearances len = %d, want 4", len(got))
	}

	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(s.Fill),
			s.Padding(12),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
		).Children(func() {
			ui.Text("Readable Heading").Style(
				s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Text.Primary })),
			)
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

	h.SetScale(2)
	bg := h.Tokens().Peek().Surface.Canvas
	bgRGBA := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
	testkit.AssertTextContrast(t, h, "Readable Heading", bgRGBA, theme.ContrastNormalText)
	h.AssertTextContrast("Readable Heading", bgRGBA, 0)

	// Negative: impossible minimum ratio reports contrast error.
	capTB := &captureTB{TB: t}
	testkit.AssertTextContrast(capTB, h, "Readable Heading", bgRGBA, 22.0)
	if len(capTB.errors) == 0 {
		t.Fatal("AssertTextContrast passed with impossible minRatio=22.0")
	}

	// Live theme switch across Light, Dark, Black.
	testkit.AssertLiveThemeSwitch(t, h, nil)
	h.AssertLiveThemeSwitch(func() ui.Rect {
		return ui.Rect{X: 0, Y: 0, W: 60, H: 60}
	})
}

func TestInteractHelpersAndDisabledContract(t *testing.T) {
	clicks := 0
	var pointerMoves int
	var pressed, released bool
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Run Action").
				Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary })).
				OnClick(func() { clicks++ })
			ui.Box().Label("Drag Track").Style(s.Size(160, 40), s.Background(s.Hex("#224466"))).
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						pressed = true
					case ui.PointerMove:
						if pressed && !released {
							pointerMoves++
						}
					case ui.PointerRelease:
						released = true
					}
				})
		})
	}, testkit.WithSize(280, 160))

	node := testkit.MustFindAccess(t, h, "Run Action")
	center := testkit.AccessCenter(node)
	if center.X <= 0 || center.Y <= 0 {
		t.Fatalf("AccessCenter = %+v, want positive coordinates", center)
	}

	testkit.MustClickAccess(t, h, "Run Action")
	testkit.MustClickRole(t, h, ui.RoleButton, "Run Action")
	testkit.ClickRect(h, node.Bounds)
	if clicks != 3 {
		t.Fatalf("clicks = %d, want 3", clicks)
	}

	track := h.MustFind("Drag Track")
	midY := track.Y + track.H/2
	testkit.DragBetween(h, track.X+8, midY, track.X+track.W-8, midY, 5)
	if !pressed || !released || pointerMoves < 5 {
		t.Fatalf("DragBetween state: pressed=%t released=%t moves=%d (track=%+v)", pressed, released, pointerMoves, track)
	}

	// Positive native Element.Disabled contract test on ui.Button.
	testkit.AssertDisabledContract(t, func() ui.Element {
		return ui.Button("Contract Button").
			Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary }))
	})

	// Positive richer DisabledContractWith with fire count + churn.
	fired := 0
	busy := ui.NewSignal(true)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return ui.Button("Churn Button").
				Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary })).
				OnClick(func() { fired++ })
		},
		ChurnInternal: func(h *testkit.Harness) {
			busy.Set(false)
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			h.MustClickAccess("Churn Button")
		},
		Fires: func() int { return fired },
	})

	// Negative: broken widget that writes root.Disabled(internalSig) loses
	// caller .Disabled(true) when internalSig flips false.
	capTB := &captureTB{TB: t}
	brokenBusy := ui.NewSignal(true)
	aborted := runExpectingFatal(func() {
		testkit.AssertDisabledContractWith(capTB, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				el := ui.Button("Broken Button").
					Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary }))
				el.Disabled(brokenBusy)
				return el
			},
			ChurnInternal: func(h *testkit.Harness) {
				brokenBusy.Set(false)
				h.Frame()
			},
		})
	})
	if !aborted || len(capTB.fatals) == 0 || !strings.Contains(capTB.fatals[0], "lost Disabled=true") {
		t.Fatalf("expected AssertDisabledContractWith to catch root .Disabled overwrite, aborted=%t fatals=%v", aborted, capTB.fatals)
	}
}

func TestPerfGuardrailsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				ui.Button("Ephemeral").
					Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonNeutral }))
			})
		})
	}, testkit.WithSize(200, 120))

	testkit.AssertZeroIdleRepaints(t, h, 100)
	h.AssertZeroIdleRepaints(10)
	testkit.AssertCleanUnmount(t, h, mounted)

	// Negative: a repeating timer repainting while idle must fail AssertZeroIdleRepaints.
	tick := ui.NewSignal(0)
	var stop func()
	leaky := testkit.New(t, func() {
		c := ui.Current()
		var schedule func()
		schedule = func() {
			stop = c.After(32*time.Millisecond, func() {
				tick.Set(tick.Peek() + 1)
				schedule()
			})
		}
		schedule()
		ui.Text(func() string { return fmt.Sprintf("tick %d", tick.Get()) })
	}, testkit.WithSize(160, 80))
	defer func() {
		if stop != nil {
			stop()
		}
	}()

	capTB := &captureTB{TB: t}
	aborted := runExpectingFatal(func() {
		testkit.AssertZeroIdleRepaints(capTB, leaky, 10)
	})
	if !aborted && len(capTB.errors) == 0 {
		t.Fatal("AssertZeroIdleRepaints failed to detect periodic idle repaint")
	}
}

func TestGeometryDragRectAndClickOutside(t *testing.T) {
	if got := testkit.RectCenter(ui.Rect{X: 10, Y: 20, W: 40, H: 60}); got != (ui.Point{X: 30, Y: 50}) {
		t.Fatalf("RectCenter = %+v, want (30,50)", got)
	}

	var (
		moves        int
		lastReleaseX float32
		outsideHits  int
	)
	h := testkit.NewCanvas(t, func() {
		ui.Box().Style(s.Size(s.Fill)).OnClick(func() { outsideHits++ }).Children(func() {
			ui.Box().Label("Drag Handle").
				Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(40, 40), s.Background(s.Hex("#335577"))).
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerMove:
						moves++
					case ui.PointerRelease:
						lastReleaseX = ev.Window.X
					}
				})
		})
	}, testkit.WithSize(240, 160))

	r := h.MustFind("Drag Handle")
	testkit.DragRectTo(h, r, ui.Point{X: 160, Y: 40}, 0)
	if moves < 6 || lastReleaseX != 160 {
		t.Fatalf("DragRectTo(default steps): moves=%d releaseX=%g, want >=6 and 160", moves, lastReleaseX)
	}

	moves = 0
	h.DragRectBy(r, 80, 0, 4)
	if moves < 4 || lastReleaseX != testkit.RectCenter(r).X+80 {
		t.Fatalf("DragRectBy: moves=%d releaseX=%g", moves, lastReleaseX)
	}

	pt := testkit.ClickOutside(h, r)
	if pt.X >= r.X && pt.X < r.X+r.W && pt.Y >= r.Y && pt.Y < r.Y+r.H {
		t.Fatalf("ClickOutside picked point inside rect: pt=%+v r=%+v", pt, r)
	}
	if outsideHits != 1 {
		t.Fatalf("outsideHits = %d, want 1", outsideHits)
	}

	// Negative: ClickOutside fails when rect covers entire viewport.
	capTB := &captureTB{TB: t}
	hFull := testkit.New(capTB, func() {
		ui.Box().Style(s.Size(s.Fill))
	}, testkit.WithSize(100, 100))
	if !runExpectingFatal(func() { hFull.ClickOutside(ui.Rect{X: 0, Y: 0, W: 100, H: 100}) }) {
		t.Fatal("ClickOutside passed for full-viewport rect")
	}

	// ClickOutside stays in window DIP coordinates across both zoom-in and zoom-out.
	for _, zoom := range []float32{2.0, 0.5} {
		t.Run(fmt.Sprintf("zoom=%g", zoom), func(t *testing.T) {
			hits := 0
			hz := testkit.NewCanvas(t, func() {
				ui.Box().Style(s.Size(s.Fill)).OnClick(func() { hits++ }).Children(func() {
					ui.Box().Label("Panel").Style(
						s.Position(s.Absolute), s.Left(10), s.Top(10), s.Size(80, 50),
						s.Background(s.Hex("#335577")),
					).OnClick(func() {})
				})
			}, testkit.WithSize(240, 160))
			hz.SetZoom(zoom)
			panel := hz.MustFind("Panel")
			pt := hz.ClickOutside(panel)
			if pt.X < 0 || pt.Y < 0 || pt.X >= 240 || pt.Y >= 160 {
				t.Fatalf("zoom=%g ClickOutside point %+v outside 240x160 window", zoom, pt)
			}
			if pt.X >= panel.X && pt.X < panel.X+panel.W && pt.Y >= panel.Y && pt.Y < panel.Y+panel.H {
				t.Fatalf("zoom=%g ClickOutside point %+v landed inside panel %+v", zoom, pt, panel)
			}
			if hits != 1 {
				t.Fatalf("zoom=%g outside hits = %d, want 1 (pt=%+v panel=%+v)", zoom, hits, pt, panel)
			}
		})
	}
}

func TestPixelQueryPrimitivesAndDPRScaling(t *testing.T) {
	c := s.RGBA(12, 34, 56, 1)
	if got := testkit.ColorFromStyle(c); got != (color.RGBA{R: 12, G: 34, B: 56, A: 255}) {
		t.Fatalf("ColorFromStyle(opaque) = %+v", got)
	}
	semi := s.RGBA(200, 100, 50, 0.5)
	if semi.A == 0 || semi.A == 255 {
		t.Fatalf("expected semi-transparent alpha, got %d", semi.A)
	}
	wantSemi := color.RGBAModel.Convert(color.NRGBA{R: semi.R, G: semi.G, B: semi.B, A: semi.A}).(color.RGBA)
	if got := testkit.ColorFromStyle(semi); got != wantSemi {
		t.Fatalf("ColorFromStyle(semi) = %+v, want premultiplied %+v", got, wantSemi)
	}
	if got := testkit.ColorFromStyle(s.RGBA(200, 100, 50, 0)); got != (color.RGBA{}) {
		t.Fatalf("ColorFromStyle(transparent) = %+v, want zero RGBA", got)
	}
	// AreaHasColor matches premultiplied semi-transparent pixels on a transparent canvas.
	semiImg := image.NewRGBA(image.Rect(0, 0, 10, 10))
	semiImg.SetRGBA(3, 4, wantSemi)
	if !testkit.AreaHasColor(semiImg, ui.Rect{X: 0, Y: 0, W: 10, H: 10}, semi, 0) {
		t.Fatal("AreaHasColor did not match premultiplied semi-transparent style.Color")
	}

	// PixelRect uses exact window Scale() rather than img.Dx()/width rounding on odd sizes.
	hOdd := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill))
	}, testkit.WithSize(101, 61))
	hOdd.SetScale(1.5)
	if got := hOdd.PixelRect(ui.Rect{X: 10, Y: 20, W: 40, H: 12}); got != (ui.Rect{X: 15, Y: 30, W: 60, H: 18}) {
		t.Fatalf("PixelRect(odd 101x61 @1.5x) = %+v, want exact {15 30 60 18}", got)
	}

	bg := s.RGB(10, 20, 30)
	accent := s.RGB(200, 80, 40)
	near := s.RGB(202, 79, 41)

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Children(func() {
			ui.Box().Label("Swatch").Style(
				s.Position(s.Absolute), s.Left(10), s.Top(12), s.Size(16, 12),
				s.Background(accent),
			)
		})
	}, testkit.WithSize(80, 60))
	h.SetScale(2)

	swatchDIP := h.MustFind("Swatch")
	if !h.AreaHasColor(swatchDIP, accent, 0) {
		t.Fatal("h.AreaHasColor missed exact swatch color at DPR=2")
	}
	if h.AreaHasColor(swatchDIP, near, 0) {
		t.Fatal("h.AreaHasColor(tol=0) matched shifted color")
	}
	if !h.AreaHasColor(swatchDIP, near, 2) {
		t.Fatal("h.AreaHasColor(tol=2) missed color within tolerance")
	}

	// At DPR=2, 16x12 DIP = 32x24 = 768 physical pixels.
	if got := h.CountColorIn(swatchDIP, accent, 0); got != 768 {
		t.Fatalf("h.CountColorIn at DPR=2 = %d, want 768", got)
	}
	pxRect := h.PixelRect(swatchDIP)
	if got := testkit.CountColorIn(h.Image(), pxRect, accent, 0); got != 768 {
		t.Fatalf("CountColorIn(img) = %d, want 768", got)
	}

	bounds, ok := h.PaintedBoundsIn(ui.Rect{X: 0, Y: 0, W: 80, H: 60}, bg, 5)
	wantBounds := image.Rect(20, 24, 52, 48)
	if !ok || bounds != wantBounds {
		t.Fatalf("h.PaintedBoundsIn = (%v, %t), want (%v, true)", bounds, ok, wantBounds)
	}
	if _, ok := h.PaintedBoundsIn(ui.Rect{X: 50, Y: 40, W: 20, H: 15}, bg, 5); ok {
		t.Fatal("h.PaintedBoundsIn reported painted pixels in empty background region")
	}
}

func TestAssertTextContrastWithInsetExcludesBorder(t *testing.T) {
	bg := s.RGB(240, 240, 240)
	bgRGBA := testkit.ColorFromStyle(bg)
	borderInk := s.RGB(10, 10, 10)
	darkInk := s.RGB(15, 15, 15)
	faintInk := s.RGB(220, 220, 220) // low contrast against bg (~1.19:1)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12), s.Background(bg)).Children(func() {
			// High-contrast interior inside a 1px border (simulates keycap/badge ink).
			ui.Box().Label("HighContrastBox").Style(
				s.Size(40, 20),
				s.Background(bg),
				s.BorderWidth(1),
				s.BorderColor(borderInk),
			).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 6, W: r.W - 16, H: r.H - 12}, darkInk, 0)
			})
			// Low-contrast interior wrapped in a high-contrast 1px border.
			ui.Box().Label("LowContrastBordered").Style(
				s.Size(40, 20),
				s.Background(bg),
				s.BorderWidth(1),
				s.BorderColor(borderInk),
			).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 6, W: r.W - 16, H: r.H - 12}, faintInk, 0)
			})
		})
	}, testkit.WithSize(200, 100))
	h.SetScale(3)

	// High-contrast interior passes with 1px and 4px insets.
	testkit.AssertTextContrastWith(t, h, "HighContrastBox", bgRGBA, testkit.TextContrastOptions{
		MinRatio: theme.ContrastNormalText,
		InsetPx:  1,
	})
	h.AssertTextContrastWith("HighContrastBox", bgRGBA, testkit.TextContrastOptions{InsetPx: 4})

	// Without inset, the high-contrast border on the outer edge passes;
	// with 4px inset (excluding the 3px DPR-scaled 1-DIP border), the faint interior fails.
	h.AssertTextContrastWith("LowContrastBordered", bgRGBA, testkit.TextContrastOptions{
		MinRatio: theme.ContrastNormalText,
		InsetPx:  0,
	})
	capTB := &captureTB{TB: t}
	testkit.AssertTextContrastWith(capTB, h, "LowContrastBordered", bgRGBA, testkit.TextContrastOptions{
		MinRatio: theme.ContrastNormalText,
		InsetPx:  4,
	})
	if len(capTB.errors) == 0 {
		t.Fatal("AssertTextContrastWith(InsetPx: 4) failed to exclude outer border around low-contrast interior")
	}

	// Inset exceeding half the box width produces an empty clipped rect and fails cleanly.
	capEmpty := &captureTB{TB: t}
	testkit.AssertTextContrastWith(capEmpty, h, "HighContrastBox", bgRGBA, testkit.TextContrastOptions{
		MinRatio: theme.ContrastNormalText,
		InsetPx:  1000,
	})
	if len(capEmpty.errors) == 0 {
		t.Fatal("AssertTextContrastWith passed when InsetPx collapsed bounds to empty")
	}

	// Fractional right edge (W=20.3333 @ 3x => 61.0, or W=10.17 @ 3x => 30.5):
	// truncating int(r.X+r.W)-1 must exclude column 29 where the border sits.
	hFrac := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Children(func() {
			ui.Box().Label("FracEdge").Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(30.5), s.Height(20.5),
				s.Background(bg),
			).Draw(func(p *ui.Painter, r ui.Rect) {
				// Paint a 1px dark vertical border along column 29 (just inside W=30.5).
				p.Fill(ui.Rect{X: 29, Y: 0, W: 1, H: r.H}, borderInk, 0)
			})
		})
	}, testkit.WithSize(60, 40))
	// Without inset, column 29 is sampled and yields high contrast.
	hFrac.AssertTextContrastWith("FracEdge", bgRGBA, testkit.TextContrastOptions{
		MinRatio: theme.ContrastNormalText,
		InsetPx:  0,
	})
	// With InsetPx: 1, truncated right bound int(30.5)-1 = 29 excludes column 29.
	capFrac := &captureTB{TB: t}
	testkit.AssertTextContrastWith(capFrac, hFrac, "FracEdge", bgRGBA, testkit.TextContrastOptions{
		MinRatio: theme.ContrastNormalText,
		InsetPx:  1,
	})
	if len(capFrac.errors) == 0 {
		t.Fatal("AssertTextContrastWith(InsetPx: 1) included column 29 on fractional W=30.5 right edge")
	}
}

func TestForEachModeAndNewCanvas(t *testing.T) {
	// Verify StandardAppearances defines the canonical Light/Dark/Black order.
	std := testkit.StandardAppearances()
	if len(std) != 3 || std[0].Opts.Mode != theme.AppearanceLight || std[1].Opts.Mode != theme.AppearanceDark || std[2].Opts.Mode != theme.AppearanceBlack {
		t.Fatalf("StandardAppearances = %+v", std)
	}
	// Each ForEachMode subtest is independent so filtering (e.g. -run .../dark) passes.
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		wantBg := theme.Resolve(mode, false).Surface.Canvas
		optCalls := 0
		countOpt := func(*testkit.Config) { optCalls++ }
		h := testkit.NewCanvas(t, func() {
			ui.Text("Mode check")
		}, testkit.WithSize(64, 64), testkit.WithMode(mode), countOpt)
		if optCalls != 1 {
			t.Fatalf("NewCanvas invoked option %d times, want 1", optCalls)
		}
		px := h.Image().RGBAAt(48, 48)
		if px != testkit.ColorFromStyle(wantBg) {
			t.Fatalf("mode=%s canvas pixel = %v, want %v", mode, px, testkit.ColorFromStyle(wantBg))
		}
	})

	// NewCanvas with WithoutTheme does not adopt a theme.
	hNoTheme := testkit.NewCanvas(t, func() {
		ui.Text("Plain")
	}, testkit.WithSize(64, 64), testkit.WithoutTheme())
	if hNoTheme.Tokens() != nil {
		t.Fatal("NewCanvas(WithoutTheme) unexpectedly adopted tokens")
	}
}

func TestAssertOuterFocusRing(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			var box ui.Element
			h := testkit.NewCanvas(t, func() {
				ui.Box().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
					tok := theme.TokensOf().Peek()
					box = ui.ButtonBase().Label("Target").Style(
						s.Size(120, 32),
						s.Background(tok.Surface.Base),
						s.BorderWidth(1),
						s.BorderColor(tok.Border.Control),
					)
					tok.ConfigureFocusRing(box, false)
				})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(200, 100))
			h.SetScale(scale)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Target") {
				t.Fatal("Target did not receive keyboard focus")
			}
			testkit.AssertOuterFocusRing(t, h, box.Bounds(), scale)
			h.AssertOuterFocusRing(box.Bounds(), 0)
		})
	}

	// Negative: unfocused control lacks focus ring pixels.
	var unfocused ui.Element
	capTB := &captureTB{TB: t}
	h := testkit.NewCanvas(capTB, func() {
		ui.Box().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			tok := theme.TokensOf().Peek()
			unfocused = ui.ButtonBase().Label("Idle").Style(
				s.Size(120, 32),
				s.Background(tok.Surface.Base),
				s.BorderWidth(1),
				s.BorderColor(tok.Border.Control),
			)
			tok.ConfigureFocusRing(unfocused, false)
		})
	}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(200, 100))
	testkit.AssertOuterFocusRing(capTB, h, unfocused.Bounds(), 1)
	if len(capTB.errors) == 0 {
		t.Fatal("AssertOuterFocusRing passed on unfocused control")
	}
}

func TestAssertStandardIdleAndUnmountAndWaitUntil(t *testing.T) {
	clicks := 0
	beforeUnmountRan := false
	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
		Width:  320,
		Height: 160,
		Locale: "en",
		Build: func() {
			ui.Button("Action").
				Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary })).
				OnClick(func() { clicks++ })
		},
		Outside: func() {
			ui.Button("Outside")
		},
		Interact: func(h *testkit.Harness) {
			h.MustClick("Action")
		},
		BeforeUnmount: func(h *testkit.Harness) {
			beforeUnmountRan = true
			h.MustFocus("Outside")
		},
	})
	if clicks != 1 || !beforeUnmountRan {
		t.Fatalf("AssertStandardIdleAndUnmount hooks: clicks=%d beforeUnmountRan=%t", clicks, beforeUnmountRan)
	}

	// Negative: missing Build fails immediately.
	capTB := &captureTB{TB: t}
	if !runExpectingFatal(func() { testkit.AssertStandardIdleAndUnmount(capTB, testkit.IdleUnmountConfig{}) }) {
		t.Fatal("AssertStandardIdleAndUnmount(nil Build) did not fail")
	}

	// WaitUntil succeeds when background goroutine posts to the UI context.
	done := ui.NewSignal(false)
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Text(func() string {
			if done.Get() {
				return "ready"
			}
			return "waiting"
		})
	}, testkit.WithSize(120, 60))

	go func() {
		time.Sleep(10 * time.Millisecond)
		ctx.Post(func() { done.Set(true) })
	}()
	h.WaitUntil(time.Second, func() bool { return h.HasText("ready") })

	// Headless WaitUntil (nil harness) works with atomic state.
	var flag atomic.Bool
	go func() {
		time.Sleep(5 * time.Millisecond)
		flag.Store(true)
	}()
	testkit.WaitUntil(t, nil, time.Second, flag.Load)

	// Negative: WaitUntil fails when condition stays false past timeout.
	timeoutTB := &captureTB{TB: t}
	if !runExpectingFatal(func() { testkit.WaitUntil(timeoutTB, h, 15*time.Millisecond, func() bool { return false }) }) {
		t.Fatal("WaitUntil did not fail after timeout")
	}
}

func TestAssertDisabledContractPhase2Parity(t *testing.T) {
	churnCalls := 0
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return ui.Button("Safe").OnClick(func() { fires++ })
		},
		ChurnInternal: func(h *testkit.Harness) {
			churnCalls++
			h.SettleFrames(1)
		},
		Fires: func() int { return fires },
	})
	if churnCalls != 2 {
		t.Fatalf("ChurnInternal ran %d times, want 2 (once in direct phase and once in ancestor phase)", churnCalls)
	}
	if fires != 2 {
		t.Fatalf("fallback re-enable clicks fired %d times, want 2 (once per phase)", fires)
	}

	// Negative: when Trigger is nil, a widget whose overlay/portal fires on the
	// fallback click even while ancestor-disabled must be rejected in Phase 2.
	leakedFires := 0
	phase := 0
	capTB := &captureTB{TB: t}
	if !runExpectingFatal(func() {
		testkit.AssertDisabledContractWith(capTB, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				phase++
				inAncestorPhase := phase == 2
				el := ui.Button("Leaky")
				if inAncestorPhase {
					ui.Overlay(func() {
						ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).OnClick(func() {
							leakedFires++
						})
					})
				}
				return el
			},
			Fires: func() int { return leakedFires },
		})
	}) {
		t.Fatal("AssertDisabledContractWith did not fail when fallback click fired under ancestor .Disabled(true)")
	}
}
