package dragmotion_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
}

func TestSprings(t *testing.T) {
	for _, tc := range []struct {
		name     string
		got      ui.Animation
		duration time.Duration
		bounce   float64
	}{
		{"neighbor", dragmotion.NeighborSpring(), 220 * time.Millisecond, .03},
		{"settle", dragmotion.SettleSpring(), 195 * time.Millisecond, .02},
		{"decline", dragmotion.DeclineSpring(), 250 * time.Millisecond, .14},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.Spring.Duration != tc.duration || tc.got.Spring.Bounce != tc.bounce {
				t.Fatalf("spring = %+v, want duration %v and bounce %v", tc.got.Spring, tc.duration, tc.bounce)
			}
			if tc.got.NonMotion {
				t.Fatal("drag spring should respect ReduceMotion (NonMotion must be false)")
			}
			if settle := tc.got.Spring.SettleTime(); settle <= 0 || settle > 5*time.Second {
				t.Fatalf("unexpected settle time: %v", settle)
			}
		})
	}
}

func TestTiming(t *testing.T) {
	if dragmotion.DropGlowHold != 150*time.Millisecond {
		t.Errorf("drop glow hold = %v", dragmotion.DropGlowHold)
	}
	if dragmotion.AutoScrollMaxDelta != 40*time.Millisecond {
		t.Errorf("auto-scroll max delta = %v", dragmotion.AutoScrollMaxDelta)
	}
	if dragmotion.TimerTickPad != time.Millisecond {
		t.Errorf("timer tick pad = %v", dragmotion.TimerTickPad)
	}
}

func TestAnimatedSpringsSettleAndRespectReduceMotion(t *testing.T) {
	for _, tc := range []struct {
		name string
		anim ui.Animation
	}{
		{"neighbor", dragmotion.NeighborSpring()},
		{"settle", dragmotion.SettleSpring()},
		{"decline", dragmotion.DeclineSpring()},
	} {
		t.Run(tc.name+"/motion", func(t *testing.T) {
			ui.TakeTurn(t)
			var offset *ui.Animated
			tt := ui.NewTester(func() {
				offset = ui.NewAnimated(0, tc.anim)
				ui.Box().Style(s.Width(40), s.Height(40), ui.LivePose(ui.AnimatedPose{Y: offset}))
			}, 100, 100)
			t.Cleanup(func() {
				assertClean(t, tt)
				tt.Close()
			})

			if !offset.Settled() || tt.Animating() {
				t.Fatal("initial animated spring should rest at 0 with zero idle frames")
			}
			offset.Set(48)
			tt.Frame()
			frames := 0
			for tt.Animating() && frames < 200 {
				tt.Frame()
				frames++
			}
			if frames == 0 || frames >= 200 {
				t.Fatalf("spring animated for %d frames, expected bounded motion", frames)
			}
			if !offset.Settled() || math.Abs(float64(offset.Peek()-48)) > 0.05 {
				t.Fatalf("settled offset = %v (settled=%t), want 48", offset.Peek(), offset.Settled())
			}
		})

		t.Run(tc.name+"/reduce-motion", func(t *testing.T) {
			ui.TakeTurn(t)
			var offset *ui.Animated
			tt := ui.NewTesterWith(func() {
				offset = ui.NewAnimated(0, tc.anim)
				ui.Box().Style(s.Width(40), s.Height(40), ui.LivePose(ui.AnimatedPose{Y: offset}))
			}, 100, 100, ui.TesterOptions{
				Preferences:  ui.Preferences{ReduceMotion: true},
				ReduceMotion: true,
			})
			t.Cleanup(func() {
				assertClean(t, tt)
				tt.Close()
			})

			offset.Set(48)
			tt.Frame()
			if tt.Animating() || !offset.Settled() || offset.Peek() != 48 {
				t.Fatalf("ReduceMotion spring did not jump immediately: animating=%t settled=%t val=%v",
					tt.Animating(), offset.Settled(), offset.Peek())
			}
		})
	}
}
