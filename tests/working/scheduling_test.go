package working_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingMotionStopsAndResumes(t *testing.T) {
	for variant := working.WorkingCodex; variant <= working.WorkingParticleRing; variant++ {
		t.Run(fmt.Sprintf("activity-%d", variant), func(t *testing.T) {
			checkWorkingMotion(t, func(c *ui.Context) ui.Element {
				return working.WorkingActivity(c, working.WorkingActivityOptions{Variant: variant, Active: true})
			})
		})
	}
	t.Run("sphere", func(t *testing.T) {
		checkWorkingMotion(t, func(c *ui.Context) ui.Element {
			return working.ParticleOrb(c, working.ParticleOrbOptions{Active: true, Size: 48})
		})
	})
	t.Run("ring", func(t *testing.T) {
		checkWorkingMotion(t, func(c *ui.Context) ui.Element {
			return working.ParticleRing(c, working.ParticleRingOptions{Active: true, Size: 48})
		})
	})
	t.Run("bar", func(t *testing.T) {
		checkWorkingMotion(t, func(c *ui.Context) ui.Element {
			return working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Status: "Working", AnimateActivity: true})
		})
	})
}

// A far-future paint deadline makes the observer participate in partial repaints
// without waking the window during a sample. FramePending alone misses Painter.After.
func observeWorkingPaints(c *ui.Context, paints *int) {
	ui.Box(c).Size(1, 1).Absolute().Draw(func(p *ui.Painter, _ ui.Rect) {
		*paints++
		p.After(time.Hour)
	})
}

func checkWorkingMotion(t *testing.T, draw func(*ui.Context) ui.Element) {
	t.Helper()
	const width = 140
	var disabledParent, disabledRoot, hidden bool
	var offset float32
	paints := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(width, 52).Clip().Children(func() {
			ui.Box(c).Size(width, 52).Absolute().Left(offset).Disabled(disabledParent).Hidden(hidden).Children(func() {
				draw(c).Disabled(disabledRoot)
			})
		})
		observeWorkingPaints(c, &paints)
	}, width+32, 56)
	moving := func(t *testing.T) {
		t.Helper()
		before := bytes.Clone(tt.Image().Pix)
		for range 8 {
			tt.Advance(125 * time.Millisecond)
			if !bytes.Equal(before, tt.Image().Pix) {
				return
			}
		}
		t.Fatal("visible enabled component did not animate")
	}
	moving(t)
	for _, state := range []string{"ancestor", "returned element", "clipped", "hidden", "inactive window", "hidden window"} {
		t.Run(state, func(t *testing.T) {
			switch state {
			case "ancestor":
				disabledParent = true
			case "returned element":
				disabledRoot = true
			case "clipped":
				offset = width + 2
			case "hidden":
				hidden = true
			case "inactive window":
				tt.SetWindowActive(false)
			case "hidden window":
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			count := paints
			tt.Advance(time.Second)
			if tt.FramePending() || paints != count {
				t.Errorf("component requested more frames: pending=%v, extra paints=%d", tt.FramePending(), paints-count)
			}
			disabledParent, disabledRoot, hidden, offset = false, false, false, 0
			tt.SetWindowActive(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			moving(t)
		})
	}
}

func TestWorkingBarFaceStopsDuringCrossfade(t *testing.T) {
	for _, reason := range []string{"ancestor", "returned element", "clipped", "transparent"} {
		t.Run(reason, func(t *testing.T) {
			o := working.WorkingBarOptions{Visible: true, Execution: working.ExecutionWorking, HideActivity: true}
			var stop bool
			paints := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Size(180, 40).Clip().Disabled(stop && reason == "ancestor").Children(func() {
					bar := working.WorkingBar(c, o).Disabled(stop && reason == "returned element")
					if stop && reason == "clipped" {
						bar.Absolute().Left(182)
					}
					if stop && reason == "transparent" {
						bar.Opacity(0)
					}
				})
				observeWorkingPaints(c, &paints)
			}, 240, 52)
			o.Execution = working.ExecutionFailed
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("visible face did not start its crossfade")
			}
			tt.Advance(50 * time.Millisecond)
			stop = true
			tt.Frame()
			count := paints
			tt.Advance(time.Second)
			if tt.FramePending() || count != paints {
				t.Fatalf("interrupted crossfade kept painting: pending=%v, extra paints=%d", tt.FramePending(), paints-count)
			}
			stop = false
			tt.Frame()
			o.Execution = working.ExecutionWorking
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("visible face did not resume transitions")
			}
		})
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {

		paints := 0
		tt := ui.NewTester(func(c *ui.Context) {
			motion.Adopt(c, motion.Policy{MaxFPS: fps})
			ui.Box(c).Fill().Children(func() {
				working.WorkingActivity(c, working.WorkingActivityOptions{Variant: working.WorkingClaude, Active: true})
			}).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				paints++
				p.After(time.Hour)
			})
		}, 400, 250)
		tt.Advance(time.Second)
		before := paints
		tt.Advance(time.Second)
		want := 5
		if fps == 2 {
			want = 2
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in one second, want %d", fps, got, want)
		}
	}
}
