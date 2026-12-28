package scrollprogress_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constProg(v float32) func() float32 {
	return func() float32 { return v }
}

func motionScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func drainPacer(h *testkit.Harness) {
	if h.Timers() > 0 {
		h.Advance(40 * time.Millisecond)
	}
}

func rgbaOf(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func TestBarZeroAndNonScrollableSilentInvisible(t *testing.T) {
	baseline := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		)
	}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))
	emptyPix := bytes.Clone(baseline.Image().Pix)
	baseline.Close()

	cases := []struct {
		name        string
		mountScroll bool
		contentH    float32
		makeOptions func(sc *ui.ScrollState) scrollprogress.BarOptions
	}{
		{name: "zero-value", makeOptions: func(*ui.ScrollState) scrollprogress.BarOptions { return scrollprogress.BarOptions{} }},
		{name: "explicit-zero", makeOptions: func(*ui.ScrollState) scrollprogress.BarOptions {
			return scrollprogress.BarOptions{Progress: constProg(0)}
		}},
		{name: "explicit-negative", makeOptions: func(*ui.ScrollState) scrollprogress.BarOptions {
			return scrollprogress.BarOptions{Progress: constProg(-0.5)}
		}},
		{name: "explicit-nan", makeOptions: func(*ui.ScrollState) scrollprogress.BarOptions {
			return scrollprogress.BarOptions{Progress: constProg(float32(math.NaN()))}
		}},
		{name: "explicit-inf", makeOptions: func(*ui.ScrollState) scrollprogress.BarOptions {
			return scrollprogress.BarOptions{Progress: constProg(float32(math.Inf(1)))}
		}},
		{name: "explicit-neginf", makeOptions: func(*ui.ScrollState) scrollprogress.BarOptions {
			return scrollprogress.BarOptions{Progress: constProg(float32(math.Inf(-1)))}
		}},
		{name: "scroll-unbound", makeOptions: func(sc *ui.ScrollState) scrollprogress.BarOptions { return scrollprogress.BarOptions{Scroll: sc} }},
		{name: "scroll-non-scrollable", mountScroll: true, contentH: 40, makeOptions: func(sc *ui.ScrollState) scrollprogress.BarOptions { return scrollprogress.BarOptions{Scroll: sc} }},
		{name: "scroll-at-top", mountScroll: true, contentH: 400, makeOptions: func(sc *ui.ScrollState) scrollprogress.BarOptions { return scrollprogress.BarOptions{Scroll: sc} }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scroll := ui.NewScrollState()
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					if tc.mountScroll {
						ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(tc.contentH), s.NoShrink(true))
						})
					}
					scrollprogress.Bar(tc.makeOptions(scroll))
				})
			}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))
			h.Frame()
			if !bytes.Equal(emptyPix, h.Image().Pix) {
				t.Fatalf("%s: Bar painted visible pixels at 0%% / non-scrollable", tc.name)
			}
			if motionScheduled(h) {
				t.Fatalf("%s: Bar scheduled idle frame at 0%% / non-scrollable", tc.name)
			}
		})
	}
}

func TestBarPositionsThicknessClampingAndRTL(t *testing.T) {
	for _, tc := range []struct {
		name      string
		pos       scrollprogress.Position
		thickness float32
		wantH     float32
		wantY     float32
	}{
		{"top-default", scrollprogress.Top, 0, scrollprogress.DefaultBarThickness, 0},
		{"top-nan", scrollprogress.Top, float32(math.NaN()), scrollprogress.DefaultBarThickness, 0},
		{"top-inf", scrollprogress.Top, float32(math.Inf(1)), scrollprogress.DefaultBarThickness, 0},
		{"top-min-clamp", scrollprogress.Top, 0.2, 1, 0},
		{"top-max-clamp", scrollprogress.Top, 20, 8, 0},
		{"bottom-default", scrollprogress.Bottom, 0, scrollprogress.DefaultBarThickness, 80 - scrollprogress.DefaultBarThickness},
		{"bottom-custom", scrollprogress.Bottom, 4, 4, 76},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{
						Progress:  constProg(0.5),
						Position:  tc.pos,
						Thickness: tc.thickness,
						Label:     prop.Str("Reading bar"),
						NoSpring:  true,
					})
				})
			}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

			node := h.MustAccessByRole(ui.RoleProgress, "Reading bar")
			if node.Bounds.H != tc.wantH || node.Bounds.Y != tc.wantY || node.Bounds.W != 200 {
				t.Fatalf("bounds=%+v want Y=%v W=200 H=%v", node.Bounds, tc.wantY, tc.wantH)
			}
			if node.Min != 0 || node.Max != 1 || math.Abs(node.Now-0.5) > 0.01 || node.Value != "50%" {
				t.Fatalf("unexpected progress access: min=%v max=%v now=%v value=%q", node.Min, node.Max, node.Now, node.Value)
			}

			tok := h.Tokens().Peek()
			wantInk := rgbaOf(tok.Text.Primary)
			wantBg := rgbaOf(tok.Surface.Canvas)
			py := int(tc.wantY)
			if got := h.Image().RGBAAt(40, py); got != wantInk {
				t.Errorf("left half pixel at (40,%d) = %v, want %v", py, got, wantInk)
			}
			if got := h.Image().RGBAAt(160, py); got != wantBg {
				t.Errorf("right half pixel at (160,%d) = %v, want bg %v", py, got, wantBg)
			}
		})
	}

	// Window RTL fills from the right edge leftward.
	t.Run("window-rtl", func(t *testing.T) {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress: constProg(0.5),
					NoSpring: true,
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))
		h.SetDirection(ui.RightToLeft)

		tok := h.Tokens().Peek()
		wantInk := rgbaOf(tok.Text.Primary)
		wantBg := rgbaOf(tok.Surface.Canvas)
		if got := h.Image().RGBAAt(160, 0); got != wantInk {
			t.Errorf("RTL right half pixel = %v, want ink %v", got, wantInk)
		}
		if got := h.Image().RGBAAt(40, 0); got != wantBg {
			t.Errorf("RTL left half pixel = %v, want bg %v", got, wantBg)
		}
	})

	// Explicit fixed subtree Direction overrides stay honored across live window SetDirection toggles.
	t.Run("subtree-direction-override", func(t *testing.T) {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				ui.Box().Direction(ui.RightToLeft).Style(s.Width(200), s.Height(40)).Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{Progress: constProg(0.5), NoSpring: true})
				})
				ui.Box().Direction(ui.LeftToRight).Style(s.Width(200), s.Height(40)).Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{Progress: constProg(0.5), NoSpring: true})
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

		tok := h.Tokens().Peek()
		wantInk := rgbaOf(tok.Text.Primary)
		wantBg := rgbaOf(tok.Surface.Canvas)

		for _, winDir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
			h.SetDirection(winDir)
			// Top box is pinned RTL -> right half lit (y=0, x=160), left half bg (y=0, x=40).
			if got := h.Image().RGBAAt(160, 0); got != wantInk {
				t.Errorf("winDir=%v: fixed RTL subtree right half = %v, want ink %v", winDir, got, wantInk)
			}
			if got := h.Image().RGBAAt(40, 0); got != wantBg {
				t.Errorf("winDir=%v: fixed RTL subtree left half = %v, want bg %v", winDir, got, wantBg)
			}
			// Bottom box is pinned LTR -> left half lit (y=40, x=40), right half bg (y=40, x=160).
			if got := h.Image().RGBAAt(40, 40); got != wantInk {
				t.Errorf("winDir=%v: fixed LTR subtree left half = %v, want ink %v", winDir, got, wantInk)
			}
			if got := h.Image().RGBAAt(160, 40); got != wantBg {
				t.Errorf("winDir=%v: fixed LTR subtree right half = %v, want bg %v", winDir, got, wantBg)
			}
		}
	})
}

func TestBarAndRingBoundToLiveScrollContainer(t *testing.T) {
	for _, placement := range []string{"after-scroll", "before-scroll"} {
		t.Run(placement, func(t *testing.T) {
			scroll := ui.NewScrollState()
			contentHeight := ui.NewSignal(float32(600))

			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(240), s.Height(200),
					s.Overflow(s.Clip),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					if placement == "before-scroll" {
						scrollprogress.Bar(scrollprogress.BarOptions{Scroll: scroll, Label: prop.Str("Doc bar"), NoSpring: true})
					}
					ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(contentHeight), s.NoShrink(true))
					})
					if placement == "after-scroll" {
						scrollprogress.Bar(scrollprogress.BarOptions{Scroll: scroll, Label: prop.Str("Doc bar"), NoSpring: true})
					}
					scrollprogress.Ring(scrollprogress.RingOptions{
						Scroll:   scroll,
						Label:    prop.Str("Doc ring"),
						NoSpring: true,
					}).Style(s.Position(s.Absolute), s.Top(12), s.Right(12))
				})
			}, testkit.WithSize(240, 200), testkit.WithMode(theme.AppearanceDark))
			h.Frame()

			if got := ui.Untrack(scroll.MaxY); got != 400 {
				t.Fatalf("expected scroll.MaxY()=400, got %v", got)
			}
			tok := h.Tokens().Peek()
			ink := rgbaOf(tok.Text.Primary)
			bg := rgbaOf(tok.Surface.Canvas)

			// At Y=0, Bar is completely invisible.
			if got := h.Image().RGBAAt(20, 0); got != bg {
				t.Fatalf("Bar visible at Y=0: pixel=%v want bg=%v", got, bg)
			}

			// Scroll to 50% (Y = 200 / 400).
			scroll.ScrollTo(0, 200)
			h.SettleFrames(2)
			if got := h.Image().RGBAAt(60, 0); got != ink {
				t.Fatalf("Bar left half unpainted at 50%%: pixel=%v want ink=%v", got, ink)
			}
			if got := h.Image().RGBAAt(180, 0); got != bg {
				t.Fatalf("Bar right half painted at 50%%: pixel=%v want bg=%v", got, bg)
			}
			if barNode := h.MustAccessByRole(ui.RoleProgress, "Doc bar"); barNode.Value != "50%" {
				t.Fatalf("Doc bar access mismatch at 50%%: node=%+v", barNode)
			}
			if ringNode := h.MustAccessByRole(ui.RoleProgress, "Doc ring"); ringNode.Value != "50%" {
				t.Fatalf("Doc ring access mismatch at 50%%: node=%+v", ringNode)
			}

			// Scroll to 100% (Y = 400 / 400).
			scroll.ScrollTo(0, 400)
			h.SettleFrames(2)
			if got := h.Image().RGBAAt(220, 0); got != ink {
				t.Fatalf("Bar right end unpainted at 100%%: pixel=%v want ink=%v", got, ink)
			}

			// Content shrinks below viewport (MaxY == 0): Bar disappears immediately with zero frames.
			contentHeight.Set(120)
			h.SettleFrames(2)
			if got := ui.Untrack(scroll.MaxY); got != 0 {
				t.Fatalf("expected non-scrollable MaxY=0, got %v", got)
			}
			if got := h.Image().RGBAAt(20, 0); got != bg {
				t.Fatalf("Bar remained visible after becoming non-scrollable: pixel=%v want bg=%v", got, bg)
			}
			if motionScheduled(h) {
				t.Fatal("non-scrollable transition left pending animation frame")
			}
		})
	}
}

func TestHasProgressOverridesNonNilScroll(t *testing.T) {
	scroll := ui.NewScrollState()
	override := ui.NewSignal(float32(0))
	hasProgress := ui.NewSignal(true)

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(460), s.NoShrink(true))
			})
			ui.DynamicOn(hasProgress.Get, func(useExplicit bool) {
				opts := scrollprogress.BarOptions{
					Scroll:   scroll,
					Label:    prop.Str("Virtual bar"),
					NoSpring: true,
				}
				if useExplicit {
					opts.Progress = override.Get
				}
				scrollprogress.Bar(opts)
			})
		})
	}, testkit.WithSize(200, 60), testkit.WithMode(theme.AppearanceDark))
	scroll.ScrollTo(0, 300) // 300/400 = 75%
	h.SettleFrames(2)

	// HasProgress: true with Progress: 0 overrides 75% scroll to exact 0%.
	n := h.MustAccessByRole(ui.RoleProgress, "Virtual bar")
	if n.Now != 0 || n.Value != "0%" {
		t.Fatalf("HasProgress=true Progress=0 did not override scroll: node=%+v", n)
	}
	wantBg := rgbaOf(h.Tokens().Peek().Surface.Canvas)
	if got := h.Image().RGBAAt(10, 0); got != wantBg {
		t.Fatalf("Bar painted despite HasProgress=true Progress=0: got=%v want=%v", got, wantBg)
	}

	// Updating Progress to 0.4 renders 40%.
	override.Set(0.4)
	h.Frame()
	if n := h.MustAccessByRole(ui.RoleProgress, "Virtual bar"); n.Value != "40%" {
		t.Fatalf("HasProgress=true Progress=0.4 mismatch: node=%+v", n)
	}

	// Clearing HasProgress reverts to reading Scroll (75%).
	hasProgress.Set(false)
	h.Frame()
	if n := h.MustAccessByRole(ui.RoleProgress, "Virtual bar"); n.Value != "75%" {
		t.Fatalf("HasProgress=false did not revert to Scroll: node=%+v", n)
	}
}

func TestRingPassivePassThroughAndInteractiveButton(t *testing.T) {
	// 1. Passive Ring (OnClick == nil): non-focusable, passes clicks through to button underneath.
	t.Run("passive", func(t *testing.T) {
		underClicks := 0
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(80), s.Height(80)).Children(func() {
				ui.Button("Underneath").Style(s.Width(s.Fill), s.Height(s.Fill)).OnClick(func() { underClicks++ })
				scrollprogress.Ring(scrollprogress.RingOptions{
					Progress: constProg(0.65),
					Label:    prop.Str("Passive ring"),
					NoSpring: true,
				}).Style(s.Position(s.Absolute), s.Top(25), s.Left(25))
			})
		}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

		node := h.MustAccessByRole(ui.RoleProgress, "Passive ring")
		if node.Bounds.W != scrollprogress.DefaultRingSize || node.Bounds.H != scrollprogress.DefaultRingSize {
			t.Fatalf("passive ring bounds mismatch: node=%+v", node)
		}
		if node.Value != "65%" {
			t.Fatalf("passive ring value = %q, want 65%%", node.Value)
		}
		// Clicking dead center of passive ring hits the button underneath.
		h.ClickAt(node.Bounds.Center())
		if underClicks != 1 {
			t.Fatalf("passive ring intercepted pointer click: underClicks=%d, want 1", underClicks)
		}
		h.Key(0, ui.KeyTab)
		if h.Focused("Passive ring") {
			t.Fatal("passive ring took keyboard focus")
		}
	})

	// 2. Interactive Ring (OnClickFunc): native button, focusable, click & keyboard Enter/Space,
	//    disabled blocks clicks, and switching OnClickFunc back to nil reverts to passive RoleProgress without focus.
	t.Run("interactive-and-toggle-passive", func(t *testing.T) {
		clicks := 0
		disabled := ui.NewSignal(false)
		interactive := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(100), s.Height(100),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.DynamicOn(interactive.Get, func(on bool) {
					opts := scrollprogress.RingOptions{
						Progress: constProg(0.72),
						Label:    prop.Str("Back to top"),
						NoSpring: true,
					}
					if on {
						opts.OnClick = func() { clicks++ }
					}
					el := scrollprogress.Ring(opts).Disabled(disabled)
					if on {
						el.Tooltip("Scroll back to top")
					}
				})
			})
		}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceDark))

		btnNode := h.MustAccessByRole(ui.RoleButton, "Back to top")
		if btnNode.Value != "72%" {
			t.Fatalf("interactive ring value mismatch: node=%+v", btnNode)
		}
		h.MustClick("Back to top")
		if clicks != 1 {
			t.Fatalf("pointer click did not fire OnClick: clicks=%d", clicks)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("Back to top") {
			t.Fatal("interactive ring did not receive Tab focus")
		}
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeySpace)
		if clicks != 3 {
			t.Fatalf("keyboard activation did not fire OnClick: clicks=%d, want 3", clicks)
		}

		// Disabled interactive ring ignores clicks.
		disabled.Set(true)
		h.Frame()
		h.ClickAt(btnNode.Bounds.Center())
		if clicks != 3 {
			t.Fatalf("disabled interactive ring fired OnClick: clicks=%d", clicks)
		}

		// Switching OnClickFunc back to nil returns to passive RoleProgress without focus.
		disabled.Set(false)
		interactive.Set(false)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Back to top"); ok {
			t.Fatal("ring kept RoleButton after OnClick became nil")
		}
		if _, ok := h.AccessByRole(ui.RoleProgress, "Back to top"); !ok {
			t.Fatal("ring did not revert to RoleProgress after OnClick became nil")
		}
		if h.Focused("Back to top") {
			t.Fatal("ring kept focus after OnClick became nil")
		}
	})
}

func TestRingSizeClampingAndClockwiseGeometry(t *testing.T) {
	if scrollprogress.DefaultRingSize != 22 || scrollprogress.DefaultRingStroke != 1.75 {
		t.Fatalf("unexpected ring defaults: size=%v stroke=%v", scrollprogress.DefaultRingSize, scrollprogress.DefaultRingStroke)
	}
	for _, tc := range []struct {
		size   float32
		stroke float32
		want   float32
	}{
		{0, 0, scrollprogress.DefaultRingSize},
		{-5, -1, scrollprogress.DefaultRingSize},
		{float32(math.NaN()), float32(math.Inf(1)), scrollprogress.DefaultRingSize},
		{10, 0, 14},
		{18, 1.5, 18},
		{22, 1.75, 22},
		{28, 2, 28},
		{96, 30, 64},
	} {
		h := testkit.New(t, func() {
			scrollprogress.Ring(scrollprogress.RingOptions{
				Progress:    constProg(0.5),
				Size:        tc.size,
				StrokeWidth: tc.stroke,
				Label:       prop.Str("Ring"),
				NoSpring:    true,
			})
		}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceDark))
		n := h.MustAccessByRole(ui.RoleProgress, "Ring")
		if n.Bounds.W != tc.want || n.Bounds.H != tc.want {
			t.Fatalf("size=%v stroke=%v: bounds=%+v want %v", tc.size, tc.stroke, n.Bounds, tc.want)
		}
		h.Close()
	}

	// Clockwise arc sweep from 12 o'clock.
	progress := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			scrollprogress.Ring(scrollprogress.RingOptions{
				Progress:    progress.Get,
				Size:        40,
				StrokeWidth: 4,
				Label:       prop.Str("Sweep"),
				NoSpring:    true,
			})
		})
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

	n := h.MustAccessByRole(ui.RoleProgress, "Sweep")
	cx, cy := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
	r := n.Bounds.W/2 - 2
	px3 := [2]int{int(math.Round(float64(cx + r))), int(math.Round(float64(cy)))}
	px6 := [2]int{int(math.Round(float64(cx))), int(math.Round(float64(cy + r)))}
	px9 := [2]int{int(math.Round(float64(cx - r))), int(math.Round(float64(cy)))}

	wantInk := rgbaOf(h.Tokens().Peek().Text.Primary)
	emptyTrackPix := bytes.Clone(h.Image().Pix)
	if h.Image().RGBAAt(px3[0], px3[1]) == wantInk {
		t.Fatal("0% ring lit primary ink at 3 o'clock")
	}

	progress.Set(0.30)
	h.Frame()
	if got := h.Image().RGBAAt(px3[0], px3[1]); got != wantInk {
		t.Errorf("30%% ring missing arc at 3 o'clock: got %v want %v", got, wantInk)
	}
	if got := h.Image().RGBAAt(px9[0], px9[1]); got == wantInk {
		t.Errorf("30%% ring unexpectedly lit 9 o'clock: got %v", got)
	}

	progress.Set(0.60)
	h.Frame()
	if got := h.Image().RGBAAt(px6[0], px6[1]); got != wantInk {
		t.Errorf("60%% ring missing arc at 6 o'clock: got %v want %v", got, wantInk)
	}
	if got := h.Image().RGBAAt(px9[0], px9[1]); got == wantInk {
		t.Errorf("60%% ring unexpectedly lit 9 o'clock: got %v", got)
	}

	progress.Set(1.0)
	h.Frame()
	if got := h.Image().RGBAAt(px9[0], px9[1]); got != wantInk {
		t.Errorf("100%% ring missing full stroke at 9 o'clock: got %v want %v", got, wantInk)
	}

	progress.Set(0)
	h.Frame()
	if !bytes.Equal(emptyTrackPix, h.Image().Pix) {
		t.Fatal("returning to 0% left stray arc pixels on Ring")
	}
}

func TestSpringSmoothingPaintOnlyAndZeroIdleFrames(t *testing.T) {
	progress := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			scrollprogress.Bar(scrollprogress.BarOptions{Progress: progress.Get})
			scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get}).Style(
				s.Position(s.Absolute), s.Top(16), s.Right(16),
			)
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark))

	if h.Animating() || h.Timers() > 0 {
		t.Fatal("initial mount scheduled unnecessary animation frames")
	}
	h.Frame()
	if motionScheduled(h) {
		t.Fatal("initial mount did not settle to zero idle frames")
	}

	// Jump target to 0.8: spring starts gliding with Made == 0, Measured == 0.
	progress.Set(0.8)
	h.Frame()
	if !motionScheduled(h) {
		t.Fatal("spring smoothing did not schedule animation frames on progress change")
	}
	startPix := bytes.Clone(h.Image().Pix)

	h.AssertBudget("spring-glide-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(70 * time.Millisecond)
	})
	midPix := bytes.Clone(h.Image().Pix)
	if bytes.Equal(startPix, midPix) {
		t.Fatal("spring did not advance pixels during glide")
	}
	if !motionScheduled(h) {
		t.Fatal("spring stopped prematurely at 70ms")
	}

	// Settle completely within ~600ms and verify 0 idle frames/timers afterwards.
	h.AssertBudget("spring-settle-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(600 * time.Millisecond)
	})
	drainPacer(h)
	if motionScheduled(h) {
		t.Fatal("spring did not settle to zero pending frames/timers")
	}
	settledPix := bytes.Clone(h.Image().Pix)
	settledPainted := h.Stats().Painted

	// Compare with instant settled reference.
	ref := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			scrollprogress.Bar(scrollprogress.BarOptions{Progress: constProg(0.8), NoSpring: true})
			scrollprogress.Ring(scrollprogress.RingOptions{Progress: constProg(0.8), NoSpring: true}).Style(
				s.Position(s.Absolute), s.Top(16), s.Right(16),
			)
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark))
	if !bytes.Equal(settledPix, ref.Image().Pix) {
		t.Fatal("settled spring pixels differ from exact target pixels")
	}
	ref.Close()

	h.Advance(2 * time.Second)
	if motionScheduled(h) || h.Stats().Painted != settledPainted || !bytes.Equal(settledPix, h.Image().Pix) {
		t.Fatalf("settled indicator stayed active while idle: scheduled=%v painted=%d->%d",
			motionScheduled(h), settledPainted, h.Stats().Painted)
	}
}

func TestMotionSuppressionConditions(t *testing.T) {
	// 1. NoSpring, ReduceMotion option, system ReduceMotion, and c.Instant() snap immediately.
	for _, mode := range []string{"no-spring", "option-reduce", "system-reduce", "instant-frame"} {
		t.Run(mode, func(t *testing.T) {
			progress := ui.NewSignal(float32(0.1))
			var ctx *ui.Context
			opts := []testkit.Option{testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark)}
			if mode == "system-reduce" {
				opts = append(opts, testkit.WithReduceMotion(true))
			}
			h := testkit.New(t, func() {
				ctx = ui.Current()
				mount := func() {
					scrollprogress.Bar(scrollprogress.BarOptions{
						Progress: progress.Get,
						NoSpring: mode == "no-spring",
					})
					scrollprogress.Ring(scrollprogress.RingOptions{
						Progress: progress.Get,
						NoSpring: mode == "no-spring",
					}).Style(s.Position(s.Absolute), s.Top(16), s.Right(16))
				}
				if mode == "option-reduce" {
					theme.WithReducedMotion(ui.NewSignal(true), mount).Style(s.Size(s.Fill))
				} else {
					mount()
				}
			}, opts...)

			if mode == "instant-frame" {
				ctx.DisableAnimations()
			}
			progress.Set(0.9)
			h.Frame()
			drainPacer(h)
			if motionScheduled(h) {
				t.Fatalf("%s scheduled frames instead of snapping immediately", mode)
			}
		})
	}

	// 2. Window inactive snaps in-flight spring to target with zero frames.
	t.Run("window-inactive", func(t *testing.T) {
		progress := ui.NewSignal(float32(0.1))
		h := testkit.New(t, func() {
			scrollprogress.Bar(scrollprogress.BarOptions{Progress: progress.Get})
			scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get}).Style(
				s.Position(s.Absolute), s.Top(16), s.Right(16),
			)
		}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
		progress.Set(0.9)
		h.Frame()
		h.Advance(40 * time.Millisecond)
		if !motionScheduled(h) {
			t.Fatal("expected active spring mid-flight")
		}
		h.SetWindowActive(false)
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("inactive window kept scheduling spring frames")
		}
		snap := bytes.Clone(h.Image().Pix)
		h.Advance(time.Second)
		if motionScheduled(h) || !bytes.Equal(snap, h.Image().Pix) {
			t.Fatal("inactive window mutated pixels or scheduled frames")
		}
		h.SetWindowActive(true)
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("restoring active window replayed already-snapped spring")
		}
	})

	// 3. Disabled ancestor (early and late) snaps immediately with zero frames.
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprintf("disabled-ancestor-late=%t", late), func(t *testing.T) {
			progress := ui.NewSignal(float32(0.2))
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				col := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				if !late {
					col.Disabled(disabled)
				}
				col.Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{Progress: progress.Get})
					scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get}).Style(
						s.Position(s.Absolute), s.Top(16), s.Right(16),
					)
				})
				if late {
					col.Disabled(disabled)
				}
			}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))

			progress.Set(0.85)
			h.Frame()
			h.Advance(35 * time.Millisecond)
			if !motionScheduled(h) {
				t.Fatal("expected active spring before disabling")
			}
			disabled.Set(true)
			h.Frame()
			drainPacer(h)
			if motionScheduled(h) {
				t.Fatalf("late=%t: disabled ancestor kept scheduling frames", late)
			}
			progress.Set(0.4)
			h.Frame()
			drainPacer(h)
			if motionScheduled(h) {
				t.Fatalf("late=%t: progress update while disabled scheduled frames", late)
			}
		})
	}

	// 4. Hidden route (Hidden(true) ancestor) schedules zero frames and snaps on reveal.
	t.Run("hidden-route", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		progress := ui.NewSignal(float32(0.1))
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{Progress: progress.Get})
				scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get}).Style(
					s.Position(s.Absolute), s.Top(16), s.Right(16),
				)
			})
		}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))

		hidden.Set(true)
		progress.Set(0.8)
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("hidden route scheduled spring frames")
		}
		h.Advance(200 * time.Millisecond)
		hidden.Set(false)
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("revealing route replayed stale motion from hidden state")
		}
	})

	// 5. Offscreen indicator inside scrolled container schedules zero frames.
	t.Run("offscreen", func(t *testing.T) {
		progress := ui.NewSignal(float32(0.1))
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(120), s.Height(60)).Children(func() {
				ui.Box().Style(s.Height(300), s.NoShrink(true))
				scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get})
			})
		}, testkit.WithSize(120, 60), testkit.WithMode(theme.AppearanceDark))
		progress.Set(0.9)
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("offscreen Ring scheduled animation frames")
		}
	})

	// 6. Swapping *ui.ScrollState snaps cleanly instead of springing across documents.
	t.Run("scroll-source-swap", func(t *testing.T) {
		docA := ui.NewScrollState()
		docB := ui.NewScrollState()
		active := ui.NewSignal(docA)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(200), s.Height(100)).Children(func() {
				ui.ScrollView().Style(s.Width(100), s.Height(100)).TrackScroll(docA).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(500), s.NoShrink(true))
				})
				ui.ScrollView().Style(s.Width(100), s.Height(100)).TrackScroll(docB).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(500), s.NoShrink(true))
				})
			})
			ui.DynamicOn(active.Get, func(sc *ui.ScrollState) {
				scrollprogress.Bar(scrollprogress.BarOptions{Scroll: sc})
				scrollprogress.Ring(scrollprogress.RingOptions{Scroll: sc}).Style(
					s.Position(s.Absolute), s.Top(16), s.Right(16),
				)
			})
		}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
		docA.ScrollTo(0, 360) // 90%
		docB.ScrollTo(0, 40)  // 10%
		h.SettleFrames(2)
		h.Advance(600 * time.Millisecond)
		drainPacer(h)

		active.Set(docB)
		h.Frame()
		if h.Animating() {
			t.Fatal("swapping ScrollState source animated across unrelated documents")
		}
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("swapping ScrollState source animated across unrelated documents")
		}
	})

	// 7. Unmounting mid-flight stops frame scheduling immediately.
	t.Run("unmount-stops-frames", func(t *testing.T) {
		show := ui.NewSignal(true)
		progress := ui.NewSignal(float32(0.1))
		h := testkit.New(t, func() {
			ui.Show(show, func() {
				scrollprogress.Bar(scrollprogress.BarOptions{Progress: progress.Get})
				scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get}).Style(
					s.Position(s.Absolute), s.Top(16), s.Right(16),
				)
			})
		}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
		progress.Set(0.9)
		h.Frame()
		h.Advance(30 * time.Millisecond)
		if !motionScheduled(h) {
			t.Fatal("expected in-flight spring before unmount")
		}
		show.Set(false)
		h.Frame()
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("unmounted indicators kept requesting frames")
		}
	})
}

func TestMonochromeContrastAcrossAppearancesAndLiveSwitch(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					).Children(func() {
						scrollprogress.Bar(scrollprogress.BarOptions{
							Progress:  constProg(1),
							Thickness: 3,
							NoSpring:  true,
						})
						scrollprogress.Ring(scrollprogress.RingOptions{
							Progress:    constProg(0.5),
							Size:        40,
							StrokeWidth: 4,
							Label:       prop.Str("Contrast ring"),
							NoSpring:    true,
						}).Style(s.Position(s.Absolute), s.Top(20), s.Left(20))
					})
				}, testkit.WithSize(120, 80), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}), testkit.WithHighContrast(hc))

				tok := h.Tokens().Peek()
				wantInk := rgbaOf(tok.Text.Primary)
				barPx := h.Image().RGBAAt(60, 1)
				if barPx != wantInk {
					t.Errorf("Bar ink = %v, want tok.Text.Primary %v", barPx, wantInk)
				}
				if cr := theme.ContrastRatio(s.RGB(barPx.R, barPx.G, barPx.B), tok.Surface.Canvas); cr < theme.ContrastNormalText {
					t.Errorf("Bar contrast on Canvas = %.2f:1, want >= %.1f:1", cr, theme.ContrastNormalText)
				}

				n := h.MustAccessByRole(ui.RoleProgress, "Contrast ring")
				cx, cy := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
				r := n.Bounds.W/2 - 2
				arcPx := h.Image().RGBAAt(int(math.Round(float64(cx+r))), int(math.Round(float64(cy))))
				if arcPx != wantInk {
					t.Errorf("Ring arc ink = %v, want tok.Text.Primary %v", arcPx, wantInk)
				}
				trackPx := h.Image().RGBAAt(int(math.Round(float64(cx-r))), int(math.Round(float64(cy))))
				bgPx := rgbaOf(tok.Surface.Canvas)
				if trackPx == bgPx || trackPx == wantInk {
					t.Errorf("Ring track pixel %v blended into bg %v or ink %v", trackPx, bgPx, wantInk)
				}
			})
		}
	}

	// Live Light -> Dark -> Pure-Black OLED theme switches repaint Bar and Ring cleanly.
	t.Run("live-theme-switch", func(t *testing.T) {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{Progress: constProg(1), Thickness: 3, NoSpring: true})
				scrollprogress.Ring(scrollprogress.RingOptions{
					Progress: constProg(0.5), Size: 40, StrokeWidth: 4, NoSpring: true,
				}).Style(s.Position(s.Absolute), s.Top(20), s.Left(20))
			})
		}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceLight))

		checkInk := func(mode theme.AppearanceMode) {
			t.Helper()
			h.SetMode(mode)
			want := rgbaOf(h.Tokens().Peek().Text.Primary)
			if got := h.Image().RGBAAt(60, 1); got != want {
				t.Fatalf("mode %v: Bar ink = %v, want %v", mode, got, want)
			}
		}
		checkInk(theme.AppearanceDark)
		checkInk(theme.AppearanceBlack)
		checkInk(theme.AppearanceLight)
	})

	t.Run("dynamic-themed-ring-preserves-system-high-contrast", func(t *testing.T) {
		cases := []struct {
			name  string
			light *ui.Theme
			dark  *ui.Theme
		}{
			{"native", ui.LightTheme(), ui.DarkTheme()},
			{"preset", theme.Resolve(theme.AppearanceLight, false).Native, theme.Resolve(theme.AppearanceDark, false).Native},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				build := func(sub *ui.Signal[*ui.Theme], highContrast bool) *testkit.Harness {
					t.Helper()
					return testkit.New(t, func() {
						ui.Themed(sub).Style(
							s.Size(s.Fill),
							s.Background(s.Palette.Background),
							s.Padding(20),
						).Children(func() {
							scrollprogress.Ring(scrollprogress.RingOptions{
								Progress:    constProg(0.5),
								Size:        40,
								StrokeWidth: 4,
								Label:       prop.Str("Themed HC ring"),
								NoSpring:    true,
							})
						})
					}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
				}
				ringCrop := func(h *testkit.Harness) ui.Rect {
					t.Helper()
					return h.PixelRect(h.MustAccessByRole(ui.RoleProgress, "Themed HC ring").Bounds)
				}

				sub := ui.NewSignal(tc.light)
				h := build(sub, true)
				h.SettleFrames(2)
				sub.Set(tc.dark)
				h.SettleFrames(3)
				got := testkit.CropRGBA(h.SnapshotRGBA(), ringCrop(h))

				hcRefH := build(ui.NewSignal(tc.dark), true)
				hcRefH.SettleFrames(3)
				hcRef := testkit.CropRGBA(hcRefH.SnapshotRGBA(), ringCrop(hcRefH))

				nonHCRefH := build(ui.NewSignal(tc.dark), false)
				nonHCRefH.SettleFrames(3)
				nonHCRef := testkit.CropRGBA(nonHCRefH.SnapshotRGBA(), ringCrop(nonHCRefH))

				if testkit.ImagesEqual(hcRef, nonHCRef) {
					t.Fatal("HC and non-HC dark ring references are unexpectedly identical")
				}
				if !testkit.ImagesEqual(got, hcRef) {
					t.Fatalf("dynamic ui.Themed ring lost system HighContrast (diff from HC ref = %d px)", testkit.DiffPixels(got, hcRef))
				}
				if testkit.ImagesEqual(got, nonHCRef) {
					t.Fatal("dynamic ui.Themed ring fell back to non-HC dark rendering")
				}
			})
		}
	})
}

func TestCustomAndSymbolicColorOverrides(t *testing.T) {
	customInk := s.RGB(210, 84, 52)
	customTrack := s.RGB(64, 72, 96)

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			scrollprogress.Bar(scrollprogress.BarOptions{
				Progress:  constProg(1),
				Thickness: 4,
				Color:     customInk,
				NoSpring:  true,
			})
			scrollprogress.Ring(scrollprogress.RingOptions{
				Progress:    constProg(0.5),
				Size:        40,
				StrokeWidth: 4,
				Color:       customInk,
				TrackColor:  customTrack,
				Label:       prop.Str("Custom"),
				NoSpring:    true,
			}).Style(s.Position(s.Absolute), s.Top(20), s.Left(20))
		})
	}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceDark))

	wantInk := rgbaOf(customInk)
	wantTrack := rgbaOf(customTrack)
	if got := h.Image().RGBAAt(60, 2); got != wantInk {
		t.Errorf("Bar custom color = %v, want %v", got, wantInk)
	}
	n := h.MustAccessByRole(ui.RoleProgress, "Custom")
	cx, cy := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
	r := n.Bounds.W/2 - 2
	if got := h.Image().RGBAAt(int(math.Round(float64(cx+r))), int(math.Round(float64(cy)))); got != wantInk {
		t.Errorf("Ring custom arc color = %v, want %v", got, wantInk)
	}
	if got := h.Image().RGBAAt(int(math.Round(float64(cx-r))), int(math.Round(float64(cy)))); got != wantTrack {
		t.Errorf("Ring custom track color = %v, want %v", got, wantTrack)
	}

	// Symbolic s.Palette.Accent resolves properly across Light/Dark theme switches.
	hSym := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			scrollprogress.Bar(scrollprogress.BarOptions{
				Progress:  constProg(1),
				Thickness: 4,
				Color:     s.Palette.Accent,
				NoSpring:  true,
			})
		})
	}, testkit.WithSize(120, 40), testkit.WithMode(theme.AppearanceLight))

	lightAccent := hSym.Image().RGBAAt(60, 2)
	wantLight := rgbaOf(hSym.Tokens().Peek().Native.Accent)
	if lightAccent != wantLight {
		t.Errorf("symbolic Light Accent = %v, want %v", lightAccent, wantLight)
	}
	hSym.SetMode(theme.AppearanceDark)
	darkAccent := hSym.Image().RGBAAt(60, 2)
	wantDark := rgbaOf(hSym.Tokens().Peek().Native.Accent)
	if darkAccent != wantDark {
		t.Errorf("symbolic Dark Accent = %v, want %v", darkAccent, wantDark)
	}
}

func TestWheelScrollAndInteractiveBackToTop(t *testing.T) {
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(280), s.Height(220),
			s.Overflow(s.Clip),
			s.Radius(func() float32 { return tok.Get().Radius.Card }),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.ScrollView().Scrollbars(false).Key("article").Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(820), s.NoShrink(true))
			})
			scrollprogress.Bar(scrollprogress.BarOptions{
				Scroll: scroll,
				Label:  prop.Str("Article bar"),
			}).Key("bar")
			scrollprogress.Ring(scrollprogress.RingOptions{
				Scroll:  scroll,
				Label:   prop.Str("Back to top"),
				OnClick: func() { scroll.ScrollTo(0, 0, ui.Smooth) },
			}).Key("ring").Style(s.Position(s.Absolute), s.Top(12), s.Right(12))
		})
	}, testkit.WithSize(280, 220), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	// Scroll down via real pointer wheel over the reading viewport.
	h.Scroll(ui.Point{X: 120, Y: 110}, 0, 240)
	h.Advance(600 * time.Millisecond)
	drainPacer(h)
	if ui.Untrack(scroll.Y) <= 0 {
		t.Fatalf("wheel scroll did not move ScrollState: Y=%v MaxY=%v", ui.Untrack(scroll.Y), ui.Untrack(scroll.MaxY))
	}
	if motionScheduled(h) {
		t.Fatal("wheel scroll did not settle to zero pending frames")
	}
	barNode := h.MustAccessByRole(ui.RoleProgress, "Article bar")
	if barNode.Now <= 0 {
		t.Fatalf("Article bar did not track wheel scroll: node=%+v", barNode)
	}

	// Click interactive Ring to smoothly scroll back to top.
	h.MustClick("Back to top")
	h.Advance(2000 * time.Millisecond)
	drainPacer(h)
	if y := ui.Untrack(scroll.Y); y != 0 {
		t.Fatalf("clicking Ring did not scroll back to top: Y=%v", y)
	}
	if motionScheduled(h) {
		t.Fatal("back-to-top glide did not settle to zero pending frames")
	}
	wantBg := rgbaOf(h.Tokens().Peek().Surface.Canvas)
	if got := h.Image().RGBAAt(40, 0); got != wantBg {
		t.Fatalf("Bar remained visible after returning to top: got=%v want bg=%v", got, wantBg)
	}
}

func TestBarVerticalEdgesRightAndLeft(t *testing.T) {
	for _, tc := range []struct {
		name      string
		pos       scrollprogress.Position
		thickness float32
		wantX     float32
		wantW     float32
		sampleX   int
	}{
		{"right-default", scrollprogress.Right, 0, 200 - scrollprogress.DefaultBarThickness, scrollprogress.DefaultBarThickness, 199},
		{"right-custom", scrollprogress.Right, 4, 196, 4, 197},
		{"left-default", scrollprogress.Left, 0, 0, scrollprogress.DefaultBarThickness, 0},
		{"left-custom", scrollprogress.Left, 4, 0, 4, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			progress := ui.NewSignal(float32(0))
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{
						Progress:  progress.Get,
						Position:  tc.pos,
						Thickness: tc.thickness,
						Label:     prop.Str("Vertical bar"),
						NoSpring:  true,
					})
				})
			}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceDark))

			tok := h.Tokens().Peek()
			wantInk := rgbaOf(tok.Text.Primary)
			wantBg := rgbaOf(tok.Surface.Canvas)

			node := h.MustAccessByRole(ui.RoleProgress, "Vertical bar")
			if node.Bounds.X != tc.wantX || node.Bounds.Y != 0 || node.Bounds.W != tc.wantW || node.Bounds.H != 120 {
				t.Fatalf("bounds=%+v want X=%v Y=0 W=%v H=120", node.Bounds, tc.wantX, tc.wantW)
			}
			if got := h.Image().RGBAAt(tc.sampleX, 10); got != wantBg {
				t.Fatalf("vertical Bar visible at 0%%: got=%v want bg=%v", got, wantBg)
			}

			progress.Set(0.5)
			h.Frame()
			if got := h.Image().RGBAAt(tc.sampleX, 30); got != wantInk {
				t.Errorf("vertical Bar top half at (%d,30) = %v, want ink %v", tc.sampleX, got, wantInk)
			}
			if got := h.Image().RGBAAt(tc.sampleX, 90); got != wantBg {
				t.Errorf("vertical Bar bottom half at (%d,90) = %v, want bg %v", tc.sampleX, got, wantBg)
			}

			progress.Set(1)
			h.Frame()
			if got := h.Image().RGBAAt(tc.sampleX, 118); got != wantInk {
				t.Errorf("vertical Bar bottom end at (%d,118) = %v, want ink %v", tc.sampleX, got, wantInk)
			}
		})
	}
}

func TestBarScrubClickDragHoverAndCancellation(t *testing.T) {
	t.Run("vertical-right-click-drag-hover-and-focus", func(t *testing.T) {
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Button("Keep focus").Style(s.Height(28))
				ui.Box().Style(
					s.Width(s.Fill), s.Height(200),
					s.Overflow(s.Clip),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					ui.ScrollView().Scrollbars(false).Key("doc").Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(600), s.NoShrink(true))
					})
					scrollprogress.Bar(scrollprogress.BarOptions{
						Scroll:   scroll,
						Position: scrollprogress.Right,
						Scrub:    true,
						Label:    prop.Str("Edge scrub"),
					}).Key("scrub-bar")
				})
			})
		}, testkit.WithSize(240, 240), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)

		if got := ui.Untrack(scroll.MaxY); got != 400 {
			t.Fatalf("expected MaxY=400, got %v", got)
		}
		node := h.MustAccessByRole(ui.RoleProgress, "Edge scrub")
		if node.Bounds.W != 10 || node.Bounds.X != 230 || node.Bounds.Y != 28 || node.Bounds.H != 200 {
			t.Fatalf("unexpected scrub hit bounds: bounds=%+v", node.Bounds)
		}

		// Focus the button above and settle its focus state before measuring hover budget.
		h.Key(0, ui.KeyTab)
		if !h.Focused("Keep focus") {
			t.Fatal("failed to focus Keep focus button")
		}
		h.Advance(400 * time.Millisecond)

		tok := h.Tokens().Peek()
		bg := rgbaOf(tok.Surface.Canvas)
		ink := rgbaOf(tok.Text.Primary)

		// Hover over the right scrub strip: expands smoothly with Made == 0, Measured == 0.
		h.MoveTo(ui.Point{X: 235, Y: 128})
		h.AssertBudget("scrub-hover-expand-paint-only", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Advance(300 * time.Millisecond)
		})
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("hover expansion did not settle to zero pending frames")
		}
		if got := h.Image().RGBAAt(237, 128); got == bg {
			t.Fatalf("hovered scrub track missing at expanded edge (237,128): got bg %v", got)
		}

		// Primary press at midpoint (y = 28 + 100 = 128) jumps straight to ~50% (Y = 200).
		h.PressButton(ui.Point{X: 235, Y: 128}, 0, 1)
		h.Frame()
		if y := ui.Untrack(scroll.Y); math.Abs(float64(y-200)) > 2 {
			t.Fatalf("click at 50%% gave scroll.Y=%v, want ~200", y)
		}
		if !h.Focused("Keep focus") {
			t.Fatal("scrub press stole keyboard focus")
		}
		if got := h.Image().RGBAAt(237, 60); got != ink {
			t.Errorf("expanded scrub ink missing at (237,60): got=%v want ink=%v", got, ink)
		}

		// Drag sideways outside the 10 DIP strip down to 75% (y = 28 + 150 = 178).
		h.MoveTo(ui.Point{X: 150, Y: 178})
		h.Frame()
		if y := ui.Untrack(scroll.Y); math.Abs(float64(y-300)) > 2 {
			t.Fatalf("drag outside strip to 75%% gave scroll.Y=%v, want ~300", y)
		}
		// Drag above top clamps to 0, drag below bottom clamps to MaxY (400).
		h.MoveTo(ui.Point{X: 150, Y: 0})
		h.Frame()
		if y := ui.Untrack(scroll.Y); y != 0 {
			t.Fatalf("drag above top gave scroll.Y=%v, want 0", y)
		}
		h.MoveTo(ui.Point{X: 150, Y: 260})
		h.Frame()
		if y := ui.Untrack(scroll.Y); y != 400 {
			t.Fatalf("drag below bottom gave scroll.Y=%v, want 400", y)
		}
		h.ReleaseButton(ui.Point{X: 150, Y: 260}, 0)
		h.Advance(350 * time.Millisecond)
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("hover collapse after drag release left pending frames")
		}
		if got := h.Image().RGBAAt(236, 128); got != bg {
			t.Errorf("resting hairline remained thickened at x=236: got=%v want bg=%v", got, bg)
		}

		// Grabbing scrub cancels an in-flight smooth ScrollTo glide.
		scroll.ScrollTo(0, 0, ui.Smooth)
		h.Frame()
		h.Advance(40 * time.Millisecond)
		h.PressButton(ui.Point{X: 235, Y: 128}, 0, 1) // 50%
		h.Frame()
		h.ReleaseButton(ui.Point{X: 235, Y: 128}, 0)
		h.Advance(400 * time.Millisecond)
		if y := ui.Untrack(scroll.Y); math.Abs(float64(y-200)) > 4 {
			t.Fatalf("scrub did not override in-flight ScrollTo glide: scroll.Y=%v, want ~200", y)
		}
	})

	t.Run("horizontal-ltr-rtl-onseek-and-non-primary-buttons", func(t *testing.T) {
		var sought []float32
		progress := ui.NewSignal(float32(0.2))
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress: progress.Get,
					Position: scrollprogress.Top,
					Scrub:    true,
					OnSeek: func(f float32) {
						sought = append(sought, f)
						progress.Set(f)
					},
					Label: prop.Str("Virtual scrub"),
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

		// Secondary (right) and middle mouse buttons must NOT trigger OnSeek.
		h.PressButton(ui.Point{X: 50, Y: 4}, 1, 1)
		h.ReleaseButton(ui.Point{X: 50, Y: 4}, 1)
		h.PressButton(ui.Point{X: 100, Y: 4}, 2, 1)
		h.ReleaseButton(ui.Point{X: 100, Y: 4}, 2)
		if len(sought) != 0 {
			t.Fatalf("non-primary mouse buttons fired OnSeek: %v", sought)
		}

		// Primary click at x=50/200 => 0.25 in LTR.
		h.PressButton(ui.Point{X: 50, Y: 4}, 0, 1)
		h.ReleaseButton(ui.Point{X: 50, Y: 4}, 0)
		if len(sought) != 1 || math.Abs(float64(sought[0]-0.25)) > 0.02 {
			t.Fatalf("LTR OnSeek = %v, want ~0.25", sought)
		}

		// RTL click at x=50/200 => 0.75.
		h.SetDirection(ui.RightToLeft)
		h.PressButton(ui.Point{X: 50, Y: 4}, 0, 1)
		h.ReleaseButton(ui.Point{X: 50, Y: 4}, 0)
		if len(sought) != 2 || math.Abs(float64(sought[1]-0.75)) > 0.02 {
			t.Fatalf("RTL OnSeek = %v, want ~0.75", sought)
		}
	})

	t.Run("passive-non-scrollable-and-cancel-conditions", func(t *testing.T) {
		for _, scrub := range []bool{false, true} {
			clicks := 0
			scroll := ui.NewScrollState()
			contentH := float32(40) // non-scrollable when scrub==true
			if !scrub {
				contentH = 480
			}
			var under ui.Element
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(120), s.Height(80)).Children(func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(contentH), s.NoShrink(true))
					})
					under = ui.Button("Under edge").Style(s.Position(s.Absolute), s.Insets(0)).OnClick(func() { clicks++ })
					scrollprogress.Bar(scrollprogress.BarOptions{
						Scroll:   scroll,
						Position: scrollprogress.Right,
						Scrub:    scrub,
					})
				})
			}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceDark))
			h.Frame()
			underBounds := under.LayoutBounds()
			h.ClickAt(ui.Point{X: underBounds.X + underBounds.W - 2, Y: underBounds.Y + underBounds.H/2})
			if clicks != 1 {
				t.Fatalf("scrub=%t intercepted click: clicks=%d", scrub, clicks)
			}
			h.Close()
		}

		// Mid-drag source swap and explicit disable cancel scrub without resurrection before release.
		docA := ui.NewScrollState()
		docB := ui.NewScrollState()
		active := ui.NewSignal(docA)
		disabled := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(120), s.Height(200)).Children(func() {
				ui.ScrollView().Style(s.Position(s.Absolute), s.Insets(0)).TrackScroll(docA).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(600), s.NoShrink(true))
				})
				ui.ScrollView().Style(s.Position(s.Absolute), s.Insets(0)).TrackScroll(docB).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(600), s.NoShrink(true))
				})
				ui.DynamicOn(active.Get, func(sc *ui.ScrollState) {
					scrollprogress.Bar(scrollprogress.BarOptions{
						Scroll:   sc,
						Position: scrollprogress.Right,
						Scrub:    true,
					}).Disabled(disabled)
				})
			})
		}, testkit.WithSize(120, 200), testkit.WithMode(theme.AppearanceDark))
		docB.ScrollTo(0, 100)
		h.SettleFrames(2)

		h.PressButton(ui.Point{X: 116, Y: 100}, 0, 1)
		h.Frame()
		if y := ui.Untrack(docA.Y); math.Abs(float64(y-200)) > 2 {
			t.Fatalf("initial drag on docA gave Y=%v, want ~200", y)
		}
		// Swap to docB while mouse button is still held: must NOT overwrite docB.
		active.Set(docB)
		h.MoveTo(ui.Point{X: 116, Y: 160})
		h.Frame()
		if y := ui.Untrack(docB.Y); math.Abs(float64(y-100)) > 1 {
			t.Fatalf("source swap mid-drag mutated docB.Y to %v, want 100", y)
		}
		h.ReleaseButton(ui.Point{X: 116, Y: 160}, 0)

		// Fresh drag on docB, then disable mid-drag; re-enabling before release must not resurrect drag.
		h.PressButton(ui.Point{X: 116, Y: 100}, 0, 1)
		h.Frame()
		frozenY := ui.Untrack(docB.Y)
		if math.Abs(float64(frozenY-200)) > 2 {
			t.Fatalf("fresh drag on docB gave Y=%v, want ~200", frozenY)
		}
		disabled.Set(true)
		h.MoveTo(ui.Point{X: 116, Y: 180})
		h.Frame()
		if y := ui.Untrack(docB.Y); y != frozenY {
			t.Fatalf("disabled mid-drag mutated docB.Y: got=%v want %v", y, frozenY)
		}
		disabled.Set(false)
		h.MoveTo(ui.Point{X: 116, Y: 20})
		h.Frame()
		if y := ui.Untrack(docB.Y); y != frozenY {
			t.Fatalf("cut drag resurrected before pointer release: Y=%v want %v", y, frozenY)
		}
		h.ReleaseButton(ui.Point{X: 116, Y: 20}, 0)
	})

	t.Run("late-ancestor-disabled-and-hidden-cut-drag", func(t *testing.T) {
		for _, mode := range []string{"late-disabled", "late-hidden"} {
			t.Run(mode, func(t *testing.T) {
				scroll := ui.NewScrollState()
				lateDisabled := ui.NewSignal(false)
				lateHidden := ui.NewSignal(false)
				seeks := 0

				h := testkit.New(t, func() {
					ui.Box().Style(s.Width(120), s.Height(200)).Children(func() {
						ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(600), s.NoShrink(true))
						})
						parent := ui.Box().Style(s.Position(s.Absolute), s.Insets(0))
						parent.Children(func() {
							scrollprogress.Bar(scrollprogress.BarOptions{
								Scroll:   scroll,
								Position: scrollprogress.Right,
								Scrub:    true,
								OnSeek:   func(float32) { seeks++ },
							}).Key("bar")
						})
						parent.Disabled(lateDisabled).Hidden(lateHidden)
					})
				}, testkit.WithSize(120, 200), testkit.WithMode(theme.AppearanceDark))
				h.SettleFrames(2)

				// Start drag at 25% (y=50 -> Y=100).
				h.PressButton(ui.Point{X: 116, Y: 50}, 0, 1)
				h.Frame()
				if y := ui.Untrack(scroll.Y); math.Abs(float64(y-100)) > 2 || seeks != 1 {
					t.Fatalf("initial press gave Y=%v seeks=%d, want ~100 and 1", y, seeks)
				}
				baselineY := ui.Untrack(scroll.Y)
				baselineSeeks := seeks

				if mode == "late-disabled" {
					lateDisabled.Set(true)
				} else {
					lateHidden.Set(true)
				}
				h.Frame()
				h.MoveTo(ui.Point{X: 116, Y: 150})
				h.Frame()
				if y := ui.Untrack(scroll.Y); y != baselineY || seeks != baselineSeeks {
					t.Fatalf("%s mutated state while dragging: Y=%v (want %v) seeks=%d (want %d)",
						mode, y, baselineY, seeks, baselineSeeks)
				}

				// Restore while press is still held: must not resurrect stale press.
				lateDisabled.Set(false)
				lateHidden.Set(false)
				h.Frame()
				h.MoveTo(ui.Point{X: 116, Y: 30})
				h.Frame()
				if y := ui.Untrack(scroll.Y); y != baselineY || seeks != baselineSeeks {
					t.Fatalf("%s resurrected stale press after restore: Y=%v (want %v) seeks=%d (want %d)",
						mode, y, baselineY, seeks, baselineSeeks)
				}

				// Release and confirm fresh press works normally.
				h.ReleaseButton(ui.Point{X: 116, Y: 30}, 0)
				h.Frame()
				h.PressButton(ui.Point{X: 116, Y: 150}, 0, 1)
				h.Frame()
				h.ReleaseButton(ui.Point{X: 116, Y: 150}, 0)
				h.Frame()
				if y := ui.Untrack(scroll.Y); math.Abs(float64(y-300)) > 2 {
					t.Fatalf("%s broke fresh press after release: Y=%v want ~300", mode, y)
				}
			})
		}
	})

	t.Run("rejected-virtual-onseek-keeps-access-synced-with-progress", func(t *testing.T) {
		var requested []float32
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress: constProg(0.2),
					Position: scrollprogress.Top,
					Scrub:    true,
					OnSeek: func(f float32) {
						requested = append(requested, f)
					},
					Label: prop.Str("Locked virtual bar"),
				})
			})
		}, testkit.WithSize(200, 80), testkit.WithMode(theme.AppearanceDark))

		h.PressButton(ui.Point{X: 150, Y: 4}, 0, 1) // 75%
		h.Frame()
		if len(requested) != 1 || math.Abs(float64(requested[0]-0.75)) > 0.02 {
			t.Fatalf("OnSeek requests = %v, want single ~0.75", requested)
		}
		n := h.MustAccessByRole(ui.RoleProgress, "Locked virtual bar")
		if math.Abs(n.Now-0.2) > 0.01 || n.Value != "20%" {
			t.Fatalf("access value drifted from accepted Progress=0.2: node=%+v", n)
		}
		h.ReleaseButton(ui.Point{X: 150, Y: 4}, 0)
		h.Advance(400 * time.Millisecond)
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("rejected virtual seek left pending frames")
		}
	})

	t.Run("late-ancestor-disabled-shrinks-hit-strip-and-recovers", func(t *testing.T) {
		scroll := ui.NewScrollState()
		lateDisabled := ui.NewSignal(false)
		seeks := 0
		underClicks := 0

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(100)).Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(500), s.NoShrink(true))
				})
				ui.ButtonBase().Key("under").Style(
					s.Position(s.Absolute), s.Left(0), s.Top(3),
					s.Width(200), s.Height(12),
				).Label("Underneath").OnClick(func() { underClicks++ })

				wrap := ui.Box().Key("wrap").Style(s.Position(s.Absolute), s.Insets(0)).PassThrough(true)
				wrap.Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{
						Scroll:   scroll,
						Position: scrollprogress.Top,
						Scrub:    true,
						OnSeek:   func(float32) { seeks++ },
						Label:    prop.Str("Late disabled scrub bar"),
					}).Key("bar")
				})
				wrap.Disabled(lateDisabled)
			})
		}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)

		accessBar := func() ui.AccessInfo {
			t.Helper()
			return h.MustAccessByRole(ui.RoleProgress, "Late disabled scrub bar")
		}
		if got := accessBar().Bounds.H; math.Abs(float64(got-10)) > 0.5 {
			t.Fatalf("enabled scrub bar height=%v, want 10", got)
		}

		// Transition to late-disabled: shrinks back to DefaultBarThickness with pass-through.
		lateDisabled.Set(true)
		h.SettleFrames(2)
		if got := accessBar().Bounds.H; math.Abs(float64(got-scrollprogress.DefaultBarThickness)) > 0.5 {
			t.Fatalf("late-disabled bar kept expanded height=%v, want %v", got, scrollprogress.DefaultBarThickness)
		}
		beforeUnder := underClicks
		barBounds := accessBar().Bounds
		h.ClickAt(ui.Point{X: barBounds.X + barBounds.W/2, Y: barBounds.Y + scrollprogress.DefaultBarThickness + 3})
		if underClicks != beforeUnder+1 || seeks != 0 {
			t.Fatalf("late-disabled bar blocked pass-through: underClicks=%d seeks=%d", underClicks, seeks)
		}

		// Move pointer away and re-enable: automatically restores 10 DIP hit strip and settles idle.
		h.MoveTo(ui.Point{X: 100, Y: 50})
		lateDisabled.Set(false)
		h.SettleFrames(2)
		drainPacer(h)
		if motionScheduled(h) {
			t.Fatal("re-enabled bar left pending frames")
		}
		if got := accessBar().Bounds.H; math.Abs(float64(got-10)) > 0.5 {
			t.Fatalf("re-enabled bar did not restore 10 DIP hit strip: height=%v", got)
		}
		h.PressButton(ui.Point{X: 100, Y: 6}, 0, 1)
		h.Frame()
		h.ReleaseButton(ui.Point{X: 100, Y: 6}, 0)
		h.Frame()
		if y := ui.Untrack(scroll.Y); math.Abs(float64(y-200)) > 2 || seeks == 0 {
			t.Fatalf("re-enabled bar failed to scrub: Y=%v seeks=%d", y, seeks)
		}
	})
}

func TestBarSeeksToCapturedReleaseAndDiscardsInterrupted(t *testing.T) {
	for _, tc := range []struct {
		name       string
		x, y, frac float32
		moveBefore bool
	}{
		{"inside", 180, 4, 0.9, false},
		{"outside", 240, 40, 1, false},
		{"same-outside", 240, 40, 1, true},
		{"unchanged", 80, 4, 0.4, false},
	} {
		t.Run("release/"+tc.name, func(t *testing.T) {
			scroll := ui.NewScrollState()
			var sought []float32
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(200), s.Height(72),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(1072), s.NoShrink(true))
					})
					scrollprogress.Bar(scrollprogress.BarOptions{
						Scroll: scroll,
						Scrub:  true,
						OnSeek: func(v float32) { sought = append(sought, v) },
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			rest := h.Image().RGBAAt(5, 3)
			h.PressButton(ui.Point{X: 20, Y: 4}, 0, 1)
			h.MoveTo(ui.Point{X: 80, Y: 4})
			if tc.moveBefore {
				h.MoveTo(ui.Point{X: tc.x, Y: tc.y})
			}
			h.ReleaseButton(ui.Point{X: tc.x, Y: tc.y}, 0)
			h.Advance(350 * time.Millisecond)

			want := []float32{0.1, 0.4}
			if tc.frac != 0.4 {
				want = append(want, tc.frac)
			}
			wantY := tc.frac * 1000
			if !slices.Equal(sought, want) || math.Abs(float64(ui.Untrack(scroll.Y)-wantY)) > 1 {
				t.Fatalf("seeks=%v Y=%g, want %v Y=%g", sought, ui.Untrack(scroll.Y), want, wantY)
			}
			if tc.y > 10 && h.Image().RGBAAt(5, 3) != rest {
				t.Fatal("bar remained expanded after release outside hit strip")
			}
		})
	}

	// CancelPress discards release cleanly.
	t.Run("cancel-press", func(t *testing.T) {
		scroll := ui.NewScrollState()
		var sought []float32
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(72)).Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1072), s.NoShrink(true))
				})
				scrollprogress.Bar(scrollprogress.BarOptions{
					Scroll: scroll,
					Scrub:  true,
					OnSeek: func(v float32) { sought = append(sought, v) },
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		h.PressButton(ui.Point{X: 20, Y: 4}, 0, 1)
		h.MoveTo(ui.Point{X: 80, Y: 4})
		h.CancelPress()
		h.MoveTo(ui.Point{X: 180, Y: 4})
		h.ReleaseButton(ui.Point{X: 180, Y: 4}, 0)
		h.Frame()
		want := []float32{0.1, 0.4}
		if !slices.Equal(sought, want) || math.Abs(float64(ui.Untrack(scroll.Y)-400)) > 1 {
			t.Fatalf("canceled scrub mutated state: seeks=%v Y=%g", sought, ui.Untrack(scroll.Y))
		}
	})
}

func TestScrollContainerWrapperAndHideScrollbar(t *testing.T) {
	render := func(t *testing.T, hideScrollbar, showRing, noBar bool) (*testkit.Harness, *ui.ScrollState, *int) {
		t.Helper()
		scroll := ui.NewScrollState()
		clicks := 0
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
				HideScrollbar: hideScrollbar,
				NoBar:         noBar,
				Bar: scrollprogress.BarOptions{
					Position: scrollprogress.Right,
					Scrub:    true,
					Label:    prop.Str("Wrapped bar"),
				},
				ShowRing: showRing,
				Ring: scrollprogress.RingOptions{
					Label:   prop.Str("Wrapped ring"),
					OnClick: func() { clicks++ },
				},
				NoSpring: true,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(800), s.NoShrink(true))
			}).Style(
				s.Width(260), s.Height(200),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			)
		}, testkit.WithSize(260, 200), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)
		return h, scroll, &clicks
	}

	// 1. HideScrollbar: true keeps wheel scrolling, Bar scrub, and corner Ring active while omitting native scrollbar visuals.
	hHidden, scrollHidden, clicks := render(t, true, true, false)
	hHidden.MoveTo(ui.Point{X: 130, Y: 100})
	hHidden.Scroll(ui.Point{X: 130, Y: 100}, 0, 200)
	hHidden.Advance(400 * time.Millisecond)
	hiddenPix := bytes.Clone(hHidden.Image().Pix)
	hiddenY := ui.Untrack(scrollHidden.Y)

	// Scrubbing the wrapped right Bar seeks the wrapped scroll viewport.
	hHidden.PressButton(ui.Point{X: 256, Y: 150}, 0, 1) // 75% of 200
	hHidden.Frame()
	hHidden.ReleaseButton(ui.Point{X: 256, Y: 150}, 0)
	hHidden.Frame()
	if y, maxY := ui.Untrack(scrollHidden.Y), ui.Untrack(scrollHidden.MaxY); math.Abs(float64(y-maxY*0.75)) > 4 {
		t.Fatalf("wrapped right scrub gave Y=%v, want ~%v", y, maxY*0.75)
	}

	// Corner Ring stays clickable and clear of the 10 DIP right scrub strip; flips to left corner in RTL.
	ringNode := hHidden.MustAccessByRole(ui.RoleButton, "Wrapped ring")
	if ringNode.Bounds.X+ringNode.Bounds.W > 250 {
		t.Fatalf("corner Ring overlapped 10 DIP right scrub strip: bounds=%+v", ringNode.Bounds)
	}
	hHidden.MustClick("Wrapped ring")
	if *clicks != 1 {
		t.Fatalf("clicking wrapped Ring did not invoke OnClick: clicks=%d", *clicks)
	}
	hHidden.SetDirection(ui.RightToLeft)
	rtlRing := hHidden.MustAccessByRole(ui.RoleButton, "Wrapped ring")
	if rtlRing.Bounds.X > 30 {
		t.Fatalf("RTL corner Ring did not move to top-left trailing edge: bounds=%+v", rtlRing.Bounds)
	}
	hHidden.Close()

	hShown, scrollShown, _ := render(t, false, true, false)
	hShown.MoveTo(ui.Point{X: 130, Y: 100})
	hShown.Scroll(ui.Point{X: 130, Y: 100}, 0, 200)
	hShown.Advance(400 * time.Millisecond)
	if hiddenY <= 0 || ui.Untrack(scrollShown.Y) <= 0 {
		t.Fatalf("wheel scroll failed: hidden.Y=%v shown.Y=%v", hiddenY, ui.Untrack(scrollShown.Y))
	}
	if bytes.Equal(hiddenPix, hShown.Image().Pix) {
		t.Fatal("HideScrollbar=true produced identical pixels to HideScrollbar=false while hovered and scrolled")
	}
	hShown.Close()

	// 2. NoBar=true and ShowRing=false omit both indicators cleanly; nil scroll & nil content are safe.
	hBare, _, _ := render(t, true, false, true)
	if _, ok := hBare.AccessByRole(ui.RoleProgress, "Wrapped bar"); ok {
		t.Fatal("NoBar=true still rendered Bar")
	}
	if _, ok := hBare.AccessByRole(ui.RoleButton, "Wrapped ring"); ok {
		t.Fatal("ShowRing=false still rendered Ring")
	}
	hBare.Close()

	hNil := testkit.New(t, func() {
		scrollprogress.Scroll(nil, scrollprogress.ScrollOptions{
			HideScrollbar: true,
			ShowRing:      true,
		}, nil).Style(s.Width(160), s.Height(100))
	}, testkit.WithSize(160, 100), testkit.WithMode(theme.AppearanceDark))
	hNil.Frame()
}

func TestRingHoverArrowAppearsOnlyWhenClickableAndHovered(t *testing.T) {
	for _, interactive := range []bool{false, true} {
		name := "passive"
		if interactive {
			name = "interactive"
		}
		t.Run(name, func(t *testing.T) {
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				o := scrollprogress.RingOptions{
					Progress: constProg(0.6),
					Size:     28,
					Label:    prop.Str("Ring"),
					NoSpring: true,
				}
				if interactive {
					o.OnClick = func() {}
				}
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					scrollprogress.Ring(o)
				})
			}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			canvas := rgbaOf(h.Tokens().Peek().Surface.Canvas)
			role := ui.RoleProgress
			if interactive {
				role = ui.RoleButton
			}
			node := h.MustAccessByRole(role, "Ring")
			cx, cy := int(node.Bounds.X+node.Bounds.W/2), int(node.Bounds.Y+node.Bounds.H/2)
			centerLit := func() bool {
				img := h.Image()
				for dy := -3; dy <= 3; dy++ {
					for dx := -3; dx <= 3; dx++ {
						px := img.RGBAAt(cx+dx, cy+dy)
						diff := int(max(px.R, canvas.R)-min(px.R, canvas.R)) +
							int(max(px.G, canvas.G)-min(px.G, canvas.G)) +
							int(max(px.B, canvas.B)-min(px.B, canvas.B))
						if diff > 40 {
							return true
						}
					}
				}
				return false
			}
			if centerLit() {
				t.Fatal("resting ring must stay a clean empty ring with zero center icon clutter")
			}
			h.MoveTo(node.Bounds.Center())
			if centerLit() != interactive {
				t.Fatalf("hovered ring center arrow lit=%v, want %v", centerLit(), interactive)
			}
		})
	}
}

func TestBarAndRingNonClobberingCallbacks(t *testing.T) {
	barDraw, barOver := 0, 0
	ringDraw, ringOver := 0, 0
	ringObserve := 0
	clicks := 0

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			bar := scrollprogress.Bar(scrollprogress.BarOptions{
				Progress: constProg(0.5),
				NoSpring: true,
			})
			bar.Draw(func(*ui.Painter, ui.Rect) { barDraw++ })
			bar.DrawOver(func(*ui.Painter, ui.Rect) { barOver++ })

			ring := scrollprogress.Ring(scrollprogress.RingOptions{
				Progress: constProg(0.5),
				Label:    prop.Str("Action ring"),
				OnClick:  func() { clicks++ },
				NoSpring: true,
			}).Style(s.Position(s.Absolute), s.Top(20), s.Left(20))
			ring.Draw(func(*ui.Painter, ui.Rect) { ringDraw++ })
			ring.DrawOver(func(*ui.Painter, ui.Rect) { ringOver++ })
			ring.ObserveInput(func(ui.InputEvent) { ringObserve++ })
		})
	}, testkit.WithSize(160, 80), testkit.WithMode(theme.AppearanceDark))

	if barDraw == 0 || barOver == 0 || ringDraw == 0 || ringOver == 0 {
		t.Fatalf("caller Draw/DrawOver callbacks clobbered: bar=%d/%d ring=%d/%d", barDraw, barOver, ringDraw, ringOver)
	}
	h.MustClick("Action ring")
	if clicks != 1 || ringObserve == 0 {
		t.Fatalf("caller ObserveInput or click failed: clicks=%d observe=%d", clicks, ringObserve)
	}
}

func TestDynamicNativeThemedSiblingSubtrees(t *testing.T) {
	themeA := ui.NewSignal(ui.LightTheme())
	themeB := ui.NewSignal(ui.LightTheme())
	var paneA, paneB ui.Element

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Padding(8)).Children(func() {
			paneA = ui.Themed(themeA).Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress:  constProg(0.65),
					Thickness: 4,
					NoSpring:  true,
				})
				scrollprogress.Ring(scrollprogress.RingOptions{
					Progress:    constProg(0.65),
					Size:        28,
					StrokeWidth: 3,
					Label:       prop.Str("Ring A"),
					OnClick:     func() {},
					NoSpring:    true,
				}).Style(s.Position(s.Absolute), s.Top(20), s.Left(20))
			})
			paneB = ui.Themed(themeB).Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress:  constProg(0.65),
					Thickness: 4,
					NoSpring:  true,
				})
				scrollprogress.Ring(scrollprogress.RingOptions{
					Progress:    constProg(0.65),
					Size:        28,
					StrokeWidth: 3,
					Label:       prop.Str("Ring B"),
					OnClick:     func() {},
					NoSpring:    true,
				}).Style(s.Position(s.Absolute), s.Top(20), s.Left(20))
			})
		})
	}, testkit.WithSize(360, 100), testkit.WithMode(theme.AppearanceLight))

	maxContrastRect := func(r ui.Rect, bg color.RGBA) float64 {
		img := h.Image()
		bgCol := s.RGB(bg.R, bg.G, bg.B)
		best := 1.0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				px := img.RGBAAt(x, y)
				if ratio := theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bgCol); ratio > best {
					best = ratio
				}
			}
		}
		return best
	}

	barStrip := func(pane ui.Element) ui.Rect {
		r := pane.Bounds()
		return ui.Rect{X: r.X + 4, Y: r.Y, W: r.W * 0.5, H: 4}
	}
	paneBG := func(pane ui.Element) color.RGBA {
		r := pane.Bounds()
		return h.Image().RGBAAt(int(r.X+r.W)-6, int(r.Y+r.H)-6)
	}

	ringA := h.MustAccessByRole(ui.RoleButton, "Ring A").Bounds
	ringB := h.MustAccessByRole(ui.RoleButton, "Ring B").Bounds
	lightBG := paneBG(paneA)

	if c := maxContrastRect(barStrip(paneA), lightBG); c < 4.5 {
		t.Fatalf("initial Light Bar A contrast = %.2f, want >= 4.5", c)
	}
	if c := maxContrastRect(ringA, lightBG); c < 4.5 {
		t.Fatalf("initial Light Ring A contrast = %.2f, want >= 4.5", c)
	}

	// Focus Ring A so focus-ring sync is also exercised across live switches.
	h.Key(0, ui.KeyTab)
	h.SettleFrames(2)

	// Toggle ONLY subtree A to Dark while subtree B stays Light.
	themeA.Set(ui.DarkTheme())
	h.SettleFrames(3)

	darkBG := paneBG(paneA)
	stillLightBG := paneBG(paneB)
	if darkBG == lightBG {
		t.Fatalf("subtree A did not switch to Dark background: %v", darkBG)
	}
	if stillLightBG != lightBG {
		t.Fatalf("subtree B background changed unexpectedly: got %v, want %v", stillLightBG, lightBG)
	}
	if c := maxContrastRect(barStrip(paneA), darkBG); c < 4.5 {
		t.Fatalf("Dark Bar A contrast = %.2f, want >= 4.5 (stale Light ink?)", c)
	}
	if c := maxContrastRect(ringA, darkBG); c < 4.5 {
		t.Fatalf("Dark Ring A contrast = %.2f, want >= 4.5 (stale Light ink?)", c)
	}
	if c := maxContrastRect(barStrip(paneB), stillLightBG); c < 4.5 {
		t.Fatalf("unchanged Light Bar B contrast = %.2f, want >= 4.5", c)
	}
	if c := maxContrastRect(ringB, stillLightBG); c < 4.5 {
		t.Fatalf("unchanged Light Ring B contrast = %.2f, want >= 4.5", c)
	}

	// Independently revert subtree A to Light and toggle subtree B to Dark.
	themeA.Set(ui.LightTheme())
	themeB.Set(ui.DarkTheme())
	h.SettleFrames(3)

	bgA2 := paneBG(paneA)
	bgB2 := paneBG(paneB)
	if c := maxContrastRect(barStrip(paneA), bgA2); c < 4.5 {
		t.Fatalf("reverted Light Bar A contrast = %.2f, want >= 4.5", c)
	}
	if c := maxContrastRect(ringA, bgA2); c < 4.5 {
		t.Fatalf("reverted Light Ring A contrast = %.2f, want >= 4.5", c)
	}
	if c := maxContrastRect(barStrip(paneB), bgB2); c < 4.5 {
		t.Fatalf("Dark Bar B contrast = %.2f, want >= 4.5", c)
	}
	if c := maxContrastRect(ringB, bgB2); c < 4.5 {
		t.Fatalf("Dark Ring B contrast = %.2f, want >= 4.5", c)
	}
	if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
		t.Fatalf("dynamic ui.Themed settle left frames scheduled (anim=%v frameReq=%v timers=%d)",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestScrollProgressDisabledContract(t *testing.T) {
	t.Run("InteractiveRing", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return scrollprogress.Ring(scrollprogress.RingOptions{
					Progress: constProg(0.5),
					Label:    prop.Str("Top"),
					OnClick:  func() { fires++ },
					NoSpring: true,
				})
			},
			Trigger: func(h *testkit.Harness) { h.MustClick("Top") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("ScrubBar", func(t *testing.T) {
		fires := 0
		prog := ui.NewSignal(float32(0.2))
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return scrollprogress.Bar(scrollprogress.BarOptions{
					Progress: prog.Get,
					Scrub:    true,
					Label:    prop.Str("Seek bar"),
					OnSeek: func(v float32) {
						fires++
						prog.Set(v)
					},
					NoSpring: true,
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustAccessByRole(ui.RoleProgress, "Seek bar")
				pt := ui.Point{X: info.Bounds.X + info.Bounds.W*0.75, Y: info.Bounds.Y + info.Bounds.H/2}
				h.PressButton(pt, 0, 1)
				h.ReleaseButton(pt, 0)
			},
			Fires: func() int { return fires },
		})
	})
}

func BenchmarkScrollProgressUpdate(b *testing.B) {
	ui.TakeTurn(b)
	progress := ui.NewSignal(float32(0.25))
	tt := ui.NewTester(func() {
		scrollprogress.Bar(scrollprogress.BarOptions{Progress: progress.Get, NoSpring: true})
		scrollprogress.Ring(scrollprogress.RingOptions{Progress: progress.Get, NoSpring: true}).Style(
			s.Position(s.Absolute), s.Top(12), s.Right(12),
		)
	}, 240, 120)
	b.Cleanup(tt.Close)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			progress.Set(0.35)
		} else {
			progress.Set(0.65)
		}
		tt.Frame()
	}
}

func TestAsyncRing(t *testing.T) {
	var src *ui.AsyncSource[float32]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[float32]()
		src = supply
		scrollprogress.Ring(scrollprogress.RingOptions{Progress: input.Get})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	src.Resolve(0.75)
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("first resolved input did not repaint")
	}
}
