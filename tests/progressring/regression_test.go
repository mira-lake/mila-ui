package progressring_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProgressRingInactiveWindowDisplaysLatestProgress(t *testing.T) {
	for _, total := range []int{1, 4, 12} {
		t.Run(fmt.Sprintf("total=%d", total), func(t *testing.T) {
			completed := ui.NewSignal(0)
			h := testkit.New(t, func() {
				progressring.Ring(total, completed.Get, progressring.Options{
					Size:  progressring.Large,
					Label: prop.Str("Task"),
				})
			}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

			// Freshly mounted completed ring in an unfocused window as reference.
			ref := testkit.New(t, func() {
				progressring.Ring(total, total, progressring.Options{
					Size:  progressring.Large,
					Label: prop.Str("Task"),
				})
			}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))
			ref.SetWindowActive(false)
			ref.Frame()

			h.SetWindowActive(false)
			h.Frame()
			completed.Set(total)
			h.Frame()
			h.Advance(time.Second)

			if ringScheduled(h) {
				t.Fatalf("inactive window left scheduled frames: timers=%d anim=%t req=%t",
					h.Timers(), h.Animating(), h.FrameRequested())
			}
			if !bytes.Equal(h.Image().Pix, ref.Image().Pix) {
				t.Fatal("inactive window kept rendering stale 0%% progress after updating to 100%%")
			}
		})
	}

	t.Run("LoseFocusMidTransitionSnapsToTarget", func(t *testing.T) {
		completed := ui.NewSignal(0)
		h := testkit.New(t, func() {
			progressring.Ring(4, completed.Get, progressring.Options{
				Size:  progressring.Large,
				Label: prop.Str("Task"),
			})
		}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

		ref := testkit.New(t, func() {
			progressring.Ring(4, 4, progressring.Options{
				Size:  progressring.Large,
				Label: prop.Str("Task"),
			})
		}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))
		ref.SetWindowActive(false)
		ref.Frame()

		completed.Set(4)
		h.Frame()
		h.Advance(40 * time.Millisecond)
		h.SetWindowActive(false)
		h.Frame()
		if ringScheduled(h) {
			t.Fatal("losing focus mid-transition did not stop animation frames")
		}
		if !bytes.Equal(h.Image().Pix, ref.Image().Pix) {
			t.Fatal("losing focus mid-transition froze halfway instead of snapping to target")
		}
	})

	t.Run("HiddenUpdateDoesNotReplayStaleAnimationOnShow", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		completed := ui.NewSignal(0)
		h := testkit.New(t, func() {
			ui.Box().Hidden(hidden).Children(func() {
				progressring.Ring(4, completed.Get, progressring.Options{
					Size:  progressring.Large,
					Label: prop.Str("Task"),
				})
			})
		}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

		ref := testkit.New(t, func() {
			progressring.Ring(4, 4, progressring.Options{
				Size:  progressring.Large,
				Label: prop.Str("Task"),
			})
		}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

		hidden.Set(true)
		h.Frame()
		completed.Set(4)
		h.Frame()
		hidden.Set(false)
		h.Frame()
		if ringScheduled(h) {
			t.Fatal("revealing ring updated while hidden replayed a stale transition")
		}
		if !bytes.Equal(h.Image().Pix, ref.Image().Pix) {
			t.Fatal("revealed ring did not immediately paint the updated value")
		}
	})
}

func TestProgressRingActualSizeOverrideUpdatesCenterAndSegments(t *testing.T) {
	t.Run("ShrunkBelowCenterThresholdHidesCenter", func(t *testing.T) {
		h := testkit.New(t, func() {
			progressring.Ring(5, 3, progressring.Options{
				Size:   64,
				Center: prop.Str("3"),
				Label:  prop.Str("Shrunk"),
			}).Style(s.Width(16), s.Height(16))
		}, testkit.WithSize(80, 80), testkit.WithReduceMotion(true))
		h.Frame()
		if h.HasText("3") {
			t.Fatal("center text remained visible after style shrunk ring to 16 DIP")
		}
	})

	t.Run("ShrunkBelowSegmentThresholdSwitchesToContinuous", func(t *testing.T) {
		h := testkit.New(t, func() {
			progressring.Ring(7, 4, progressring.Options{
				Size:  64,
				Label: prop.Str("ShrunkSeg"),
			}).Style(s.Width(16), s.Height(16))
		}, testkit.WithSize(40, 40), testkit.WithReduceMotion(true))
		h.Frame()

		ref := testkit.New(t, func() {
			progressring.Ring(7, 4, progressring.Options{
				Size:  16,
				Label: prop.Str("RefSeg"),
			})
		}, testkit.WithSize(40, 40), testkit.WithReduceMotion(true))
		ref.Frame()

		if !bytes.Equal(h.Image().Pix, ref.Image().Pix) {
			t.Fatal("shrinking a 64-DIP 7-step ring to 16 DIP did not switch to the 16-DIP continuous rule")
		}
	})

	t.Run("CenterTextFitsWithinInnerDiameter", func(t *testing.T) {
		for _, text := range []string{"100%", "123456789"} {
			t.Run(text, func(t *testing.T) {
				h := testkit.New(t, func() {
					progressring.Ring(100, 100, progressring.Options{
						Size:   progressring.Large,
						Center: prop.Str(text),
						Label:  prop.Str("Pct"),
					})
				}, testkit.WithSize(80, 80), testkit.WithReduceMotion(true))
				ringRect := h.MustAccessByRole(ui.RoleMeter, "Pct").Bounds
				textRect := h.MustFind(text)
				dia := min(ringRect.W, ringRect.H)
				stroke := min(max(float32(2), min(float32(4), dia*.105)), dia*.25)
				inner := dia - 2*stroke
				if textRect.W > inner {
					t.Fatalf("center text %q width %.2f overflowed inner ring diameter %.2f (stroke=%.2f)", text, textRect.W, inner, stroke)
				}
				if textRect.H > inner {
					t.Fatalf("center text %q height %.2f overflowed inner ring diameter %.2f (wrapped?)", text, textRect.H, inner)
				}
				if textRect.X < ringRect.X+stroke-0.5 || textRect.X+textRect.W > ringRect.X+ringRect.W-stroke+0.5 {
					t.Fatalf("center text %q horizontal bounds [%.2f, %.2f] escaped inner hole [%.2f, %.2f]",
						text, textRect.X, textRect.X+textRect.W, ringRect.X+stroke, ringRect.X+ringRect.W-stroke)
				}
				if textRect.Y < ringRect.Y+stroke-0.5 || textRect.Y+textRect.H > ringRect.Y+ringRect.H-stroke+0.5 {
					t.Fatalf("center text %q vertical bounds [%.2f, %.2f] escaped inner hole [%.2f, %.2f]",
						text, textRect.Y, textRect.Y+textRect.H, ringRect.Y+stroke, ringRect.Y+ringRect.H-stroke)
				}
			})
		}
	})
}

func TestProgressRingLargeCountNearCompletionStopsIdleBreathing(t *testing.T) {
	h := testkit.New(t, func() {
		progressring.Ring(100_000_000, 99_999_999, progressring.Options{
			InProgress: func() int { return 1 },
			Size:       progressring.Large,
			Label:      prop.Str("Massive"),
		})
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceDark))

	if ringScheduled(h) {
		t.Fatalf("sub-pixel active arc at 99999999/100000000 kept scheduling breathing frames: timers=%d anim=%t req=%t",
			h.Timers(), h.Animating(), h.FrameRequested())
	}
	assertRingSettled(t, h)
}
