package motion_test

import (
	"bytes"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBlurOutUpExtremeDurationNoOverflow(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{
		motion.BlurOutUpStaggered,
		motion.BlurOutUpGrapheme,
		motion.BlurOutUpWhole,
	} {
		t.Run(modeName(mode), func(t *testing.T) {
			label := ui.NewSignal("Alpha beta")
			h := testkit.New(t, func() {
				motion.BlurOutUp(label, motion.BlurOutUpOptions{
					Mode:     mode,
					Duration: math.MaxInt64,
					Stagger:  math.MaxInt64,
				}).Style(s.FontSize(18))
			}, testkit.WithSize(320, 80), testkit.WithMode(theme.AppearanceDark))

			label.Set("Gamma delta epsilon")
			h.Frame()
			h.Advance(64 * time.Millisecond)
			if !h.HasText("Gamma delta epsilon") {
				t.Fatal("updated text missing after extreme duration reveal")
			}
			h.AssertClean()
		})
	}
}

func TestApplyNumericHiddenAndOffscreenSuppressesFrames(t *testing.T) {
	t.Run("hidden", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		value := ui.NewSignal(10.0)
		label := ui.NewSignal("10")
		anim := ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.Linear}

		h := testkit.New(t, func() {
			ui.Column().Hidden(hidden).Style(s.Padding(12)).Children(func() {
				motion.ApplyNumeric(ui.Text(label), value, motion.NumericOptions{
					Animation: &anim,
				})
			})
		}, testkit.WithSize(180, 60), testkit.WithMode(theme.AppearanceDark))

		hidden.Set(true)
		h.Frame()

		value.Set(25)
		label.Set("25")
		h.Frame()
		h.Advance(16 * time.Millisecond)
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("hidden ApplyNumeric kept animating: animating=%v frameRequested=%v", h.Animating(), h.FrameRequested())
		}

		// Revealing must show the latest label settled without replaying from 10.
		hidden.Set(false)
		h.Frame()
		settled := slices.Clone(h.Image().Pix)
		h.Advance(64 * time.Millisecond)
		if !bytes.Equal(settled, h.Image().Pix) {
			t.Fatal("revealing hidden ApplyNumeric replayed a stale roll")
		}

		// Subsequent visible update resumes rolling normally.
		value.Set(40)
		label.Set("40")
		h.Frame()
		if !h.Animating() {
			t.Fatal("ApplyNumeric did not resume rolling after becoming visible")
		}
		h.SettleMotion(time.Second)
		h.AssertClean()
	})

	t.Run("initially-hidden", func(t *testing.T) {
		hidden := ui.NewSignal(true)
		value := ui.NewSignal(10.0)
		label := ui.NewSignal("10")
		anim := ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.Linear}

		h := testkit.New(t, func() {
			ui.Column().Hidden(hidden).Style(s.Padding(12)).Children(func() {
				motion.ApplyNumeric(ui.Text(label), value, motion.NumericOptions{
					Animation: &anim,
				})
			})
		}, testkit.WithSize(180, 60), testkit.WithMode(theme.AppearanceDark))

		value.Set(20)
		label.Set("20")
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("initially hidden ApplyNumeric scheduled frames: animating=%v frameRequested=%v", h.Animating(), h.FrameRequested())
		}
		h.AssertClean()
	})

	t.Run("offscreen-scrollview", func(t *testing.T) {
		scroll := ui.NewScrollState()
		value := ui.NewSignal(10.0)
		label := ui.NewSignal("10")
		anim := ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.Linear}

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(180), s.Height(80)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					motion.ApplyNumeric(ui.Text(label), value, motion.NumericOptions{
						Animation: &anim,
					}).Style(s.Height(30), s.NoShrink(true))
					ui.Box().Style(s.Width(s.Fill), s.Height(600), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(180, 80), testkit.WithMode(theme.AppearanceDark))

		scroll.ScrollTo(0, 400)
		h.Frame()
		h.Frame()

		value.Set(99)
		label.Set("99")
		h.Frame()
		h.Advance(16 * time.Millisecond)
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("offscreen ApplyNumeric kept animating: animating=%v frameRequested=%v", h.Animating(), h.FrameRequested())
		}

		// Scrolling back into view must not replay stale motion, then next change rolls.
		scroll.ScrollTo(0, 0)
		h.Frame()
		h.Frame()
		value.Set(105)
		label.Set("105")
		h.Frame()
		if !h.Animating() {
			t.Fatal("ApplyNumeric did not resume rolling after scrolling back into view")
		}
		h.SettleMotion(time.Second)
		h.AssertClean()
	})

	t.Run("large-delay-duration-saturates", func(t *testing.T) {
		value := ui.NewSignal(1.0)
		anim := ui.Animation{Delay: math.MaxInt64 - time.Millisecond, Duration: 500 * time.Millisecond}
		h := testkit.New(t, func() {
			motion.ApplyNumeric(
				ui.Text(func() string { return strconv.Itoa(int(value.Get())) }),
				value,
				motion.NumericOptions{Animation: &anim},
			)
		}, testkit.WithSize(160, 48), testkit.WithMode(theme.AppearanceDark))

		before := slices.Clone(h.Image().Pix)
		value.Set(2)
		h.Frame()
		h.Advance(16 * time.Millisecond)
		if !bytes.Equal(before, h.Image().Pix) {
			t.Fatal("saturated delay window prematurely reset to new reading before delay elapsed")
		}
		h.AssertClean()
	})
}

func TestTrackedAnimatedManualMidFlightExtremeRange(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target float32
		useSet bool
	}{
		{name: "set-pos-max", target: math.MaxFloat32, useSet: true},
		{name: "set-neg-max", target: -math.MaxFloat32, useSet: true},
		{name: "animate-pos-max", target: math.MaxFloat32, useSet: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var x *ui.Animated
			h := testkit.New(t, func() {
				x = motion.TrackedAnimated(0, ui.Bouncy, nil)
			}, testkit.WithSize(60, 60))

			// Start normal motion so x.Settled() is already false.
			x.Set(10)
			h.Frame()
			h.Advance(16 * time.Millisecond)
			if x.Settled() {
				t.Fatal("expected initial manual animation to remain in flight")
			}

			// Retarget mid-flight to an extreme float32 endpoint.
			if tc.useSet {
				x.Set(tc.target)
			} else {
				x.Animate(tc.target, ui.Bouncy)
			}

			for range 125 {
				h.Frame()
				v := float64(x.Peek())
				if math.IsInf(v, 0) || math.IsNaN(v) {
					t.Fatalf("mid-flight retarget to %v produced non-finite value %v (settled=%v)",
						tc.target, v, x.Settled())
				}
			}
			if x.Peek() != tc.target || !x.Settled() {
				t.Fatalf("got value=%v settled=%v, want settled at %v", x.Peek(), x.Settled(), tc.target)
			}
			h.AssertClean()
		})
	}
}

func TestPanelRevealPushSubPixelSizeHiddenAndVisible(t *testing.T) {
	t.Run("hidden-snaps", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Hidden(true).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Height(s.Fill))
				motion.PanelReveal(open, motion.PanelRevealOptions{
					Mode:         motion.PanelRevealPush,
					Edge:         motion.PanelEdgeRight,
					Size:         0.5,
					OpenDuration: 300 * time.Millisecond,
				}, func() {
					ui.Text("Panel")
				})
			})
		}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark))

		open.Set(true)
		h.Frame()
		h.Advance(48 * time.Millisecond)
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("hidden sub-pixel push panel kept animating: animating=%v frameRequested=%v",
				h.Animating(), h.FrameRequested())
		}
		h.AssertClean()
	})

	t.Run("visible-animates", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Height(s.Fill))
				motion.PanelReveal(open, motion.PanelRevealOptions{
					Mode:         motion.PanelRevealPush,
					Edge:         motion.PanelEdgeRight,
					Size:         0.5,
					OpenDuration: 300 * time.Millisecond,
				}, func() {
					ui.Text("Panel")
				})
			})
		}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark))

		open.Set(true)
		h.Frame()
		h.Advance(48 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("visible sub-pixel push panel snapped instead of animating")
		}
		h.SettleMotion(time.Second)
		if h.Animating() || h.FrameRequested() {
			t.Fatal("visible sub-pixel push panel did not settle")
		}
		h.AssertClean()
	})
}

func TestTextShimmerTransparentBaseColorConsistent(t *testing.T) {
	active := ui.NewSignal(false)
	bg := s.RGB(18, 20, 24)

	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(bg),
			s.Padding(12),
		).Children(func() {
			motion.TextShimmer("Transparent base", motion.TextShimmerOptions{
				Active:         active.Get,
				BaseColor:      constColor(s.Transparent),
				HighlightColor: constColor(s.Transparent),
				FontSize:       16,
			})
		})
	}, testkit.WithSize(220, 56), testkit.WithMode(theme.AppearanceDark))

	inactivePixels := slices.Clone(h.Image().Pix)

	active.Set(true)
	h.Frame()
	activePixels := slices.Clone(h.Image().Pix)
	if !bytes.Equal(inactivePixels, activePixels) {
		t.Fatal("Active TextShimmer with explicit s.Transparent BaseColor fell back to opaque theme ink")
	}

	// Explicit s.Transparent BaseColor with opaque highlight must stay transparent
	// (matching Active==false) when paused by window inactivity.
	active2 := ui.NewSignal(false)
	h2 := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(bg),
			s.Padding(12),
		).Children(func() {
			motion.TextShimmer("Transparent paused", motion.TextShimmerOptions{
				Active:         active2.Get,
				BaseColor:      constColor(s.Transparent),
				HighlightColor: constColor(s.RGB(255, 255, 255)),
				FontSize:       16,
			})
		})
	}, testkit.WithSize(220, 56), testkit.WithMode(theme.AppearanceDark))

	pausedInactive := slices.Clone(h2.Image().Pix)
	h2.SetWindowActive(false)
	active2.Set(true)
	h2.Frame()
	if !bytes.Equal(pausedInactive, h2.Image().Pix) {
		t.Fatal("paused Active TextShimmer with s.Transparent BaseColor painted fallback theme ink")
	}
	h.AssertClean()
	h2.AssertClean()
}
