package testkit_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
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
