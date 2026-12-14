package working_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/working"
)

// A Tester ends each input and Advance with a 16 ms frame.
const refresh = 16 * time.Millisecond

func newWindow(t testing.TB, view func(), width, height int, opts ...testkit.Option) *testkit.Harness {
	t.Helper()
	options := []testkit.Option{testkit.WithSize(float32(width), float32(height)), testkit.WithoutTheme()}
	tt := testkit.New(t, view, append(options, opts...)...)
	// Size bindings receive their first value after layout. Run at most
	// one requested frame to apply it, without waiting for motion to settle.
	if tt.FrameRequested() {
		tt.Frame()
	}
	return tt
}

func pending(tt *testkit.Harness) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

// sampleAt forces a full repaint on the exact target frame, even when
// the regular cadence would leave the display at its preceding deadline.
func sampleAt(t testing.TB, tt *testkit.Harness, target time.Time) {
	t.Helper()
	d := target.Sub(tt.Now())
	if d >= 2*refresh {
		tt.Advance(d - 2*refresh)
	}
	tt.SetScale(1)
	if at := tt.Now(); !at.Equal(target) {
		t.Fatalf("sample at %v, want %v", at, target)
	}
}

func barData(d working.BarData) func() working.BarData {
	return func() working.BarData { return d }
}

func snapOf(s working.MetricsSnapshot) func() working.MetricsSnapshot {
	return func() working.MetricsSnapshot { return s }
}

func refOf(r working.MetricsRef) func() working.MetricsRef {
	return func() working.MetricsRef { return r }
}

func phaseOf(p working.WorkingOrbPhase) func() working.WorkingOrbPhase {
	return func() working.WorkingOrbPhase { return p }
}

func TestWorkingMotionStopsAndResumes(t *testing.T) {
	for variant := working.ActivityCodex; variant <= working.ActivityParticleRing; variant++ {
		t.Run(fmt.Sprintf("activity-%d", variant), func(t *testing.T) {
			checkWorkingMotion(t, func() ui.Element {
				return working.WorkingActivity(true, working.ActivityOptions{Variant: variant})
			})
		})
	}
	t.Run("sphere", func(t *testing.T) {
		checkWorkingMotion(t, func() ui.Element {
			return working.ParticleOrb(true, working.ParticleOrbOptions{Size: 48})
		})
	})
	t.Run("ring", func(t *testing.T) {
		checkWorkingMotion(t, func() ui.Element {
			return working.ParticleRing(true, working.ParticleRingOptions{Size: 48})
		})
	})
	t.Run("bar", func(t *testing.T) {
		checkWorkingMotion(t, func() ui.Element {
			return working.WorkingBar(barData(working.BarData{Visible: true, Status: "Working", AnimateActivity: true}), working.BarOptions{})
		})
	})
}

func checkWorkingMotion(t *testing.T, draw func() ui.Element) {
	t.Helper()
	const width = 140
	disabledParent, disabledRoot, hidden := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	offset := ui.NewSignal(float32(0))

	tt := newWindow(t, func() {
		ui.Box().Style(st.Size(width, 52), st.Overflow(st.Clip)).Children(func() {
			ui.Box().Style(st.Size(width, 52), st.Position(st.Absolute)).Style(st.Left(offset)).Disabled(disabledParent).Hidden(hidden).Children(func() {
				draw().Disabled(disabledRoot)
			})
		})
	}, width+32, 56)
	moving := func(t *testing.T) {
		t.Helper()
		before := bytes.Clone(tt.Image().Pix)
		for range 8 {
			tt.Advance(125*time.Millisecond - refresh)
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
				disabledParent.Set(true)
			case "returned element":
				disabledRoot.Set(true)
			case "clipped":
				offset.Set(width + 2)
			case "hidden":
				hidden.Set(true)
			case "inactive window":
				tt.SetWindowActive(false)
			case "hidden window":
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("interruption retained %d deadlines", tt.Timers())
			}
			count := tt.Stats().Painted
			tt.Advance(time.Second - refresh)
			if pending(tt) || tt.Stats().Painted != count {
				t.Errorf("component requested more frames: pending=%v, extra paints=%d", pending(tt), tt.Stats().Painted-count)
			}
			disabledParent.Set(false)
			disabledRoot.Set(false)
			hidden.Set(false)
			offset.Set(0)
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
			d := working.BarData{Visible: true, Execution: working.ExecutionWorking}
			stop := ui.NewSignal(false)

			data := ui.NewSignalFunc(d, nil)
			tt := newWindow(t, func() {
				ui.Box().Style(st.Size(180, 40), st.Overflow(st.Clip)).Disabled(func() bool { return stop.Get() && reason == "ancestor" }).Children(func() {
					bar := working.WorkingBar(data.Get, working.BarOptions{HideActivity: true}).Disabled(func() bool { return stop.Get() && reason == "returned element" })
					bar.Style(st.Dynamic(func() st.Attr {
						if stop.Get() {
							switch reason {
							case "clipped":
								return st.Of(st.Position(st.Absolute), st.Left(182))
							case "transparent":
								return st.Opacity(0)
							}
						}
						return st.Attr{}
					}))
				})
			}, 240, 52)
			d.Execution = working.ExecutionFailed
			data.Set(d)
			tt.Frame()
			if !pending(tt) {
				t.Fatal("visible face did not start its crossfade")
			}
			tt.Advance(50*time.Millisecond - refresh)
			stop.Set(true)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("interruption retained %d deadlines", tt.Timers())
			}
			count := tt.Stats().Painted
			tt.Advance(time.Second - refresh)
			if pending(tt) || count != tt.Stats().Painted {
				t.Fatalf("interrupted crossfade kept painting: pending=%v, extra paints=%d", pending(tt), tt.Stats().Painted-count)
			}
			stop.Set(false)
			tt.Frame()
			d.Execution = working.ExecutionWorking
			data.Set(d)
			tt.Frame()
			if !pending(tt) {
				t.Fatal("visible face did not resume transitions")
			}
		})
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		paints := 0
		tt := newWindow(t, func() {
			motion.Adopt(motion.Policy{MaxFPS: fps})
			working.WorkingActivity(true, working.ActivityOptions{Variant: working.ActivityClaude}).DrawOver(func(p *ui.Painter, _ ui.Rect) { paints++ })
		}, 400, 250)
		tt.Advance(time.Second - refresh)
		before := paints
		tt.Advance(time.Second - refresh)
		want := 5
		if fps == 2 {
			want = 2
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in one second, want %d", fps, got, want)
		}
	}
}

func TestWorkingDisableAnimations(t *testing.T) {
	for _, part := range []string{"face", "text"} {
		for _, when := range []string{"before change", "during transition", "during capped transition"} {
			t.Run(part+"/"+when, func(t *testing.T) {
				opts := working.BarOptions{HideActivity: true, Minimal: part == "text"}
				from := working.BarData{
					Visible: true, Execution: working.ExecutionReady,
					Status: "Pending", AnimateActivity: part == "text",
				}
				to := from
				if part == "text" {
					to.Status = "Complete"
				} else {
					to.Execution = working.ExecutionFailed
				}
				fresh := newWindow(t, func() { working.WorkingBar(barData(to), opts) }, 340, 48)
				var ctx *ui.Context
				data := ui.NewSignalFunc(from, nil)
				tt := newWindow(t, func() {
					ctx = ui.Current()
					if when == "during capped transition" {
						motion.Adopt(motion.Policy{MaxFPS: 2})
					}
					working.WorkingBar(data.Get, opts)
				}, 340, 48)
				initial := tt.Image().Pix
				target := fresh.Image().Pix
				if bytes.Equal(initial, target) {
					t.Fatal("test needs visibly different states")
				}
				if when == "before change" {
					ctx.DisableAnimations()
					data.Set(to)
				} else {
					data.Set(to)
					tt.Frame()
					tt.Advance(32*time.Millisecond - refresh)
					if !pending(tt) || bytes.Equal(tt.Image().Pix, target) {
						t.Fatal("no transition in progress")
					}
					if when == "during transition" && bytes.Equal(tt.Image().Pix, initial) {
						t.Fatal("transition did not leave its initial state")
					}
					// Instant is not reactive. Do not touch any input here.
					ctx.DisableAnimations()
				}
				tt.Frame()
				if !bytes.Equal(tt.Image().Pix, target) {
					t.Error("immediate frame differs from a fresh target")
				}
				assertStopped(t, tt)
				data.Set(from)
				tt.Frame()
				if !pending(tt) || bytes.Equal(tt.Image().Pix, initial) {
					t.Fatal("subsequent ordinary change did not animate")
				}
				tt.Advance(time.Second - refresh)
				if !bytes.Equal(tt.Image().Pix, initial) {
					t.Fatal("subsequent transition did not reach its target")
				}
				assertStopped(t, tt)
			})
		}
	}
}

func TestWorkingDisableAnimationsDuringExit(t *testing.T) {
	var ctx *ui.Context
	opts := working.BarOptions{HideActivity: true, Minimal: true}
	d := working.BarData{Visible: true, Status: "Processing", Execution: working.ExecutionWorking, AnimateActivity: true}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() {
		ctx = ui.Current()
		working.WorkingBar(data.Get, opts)
	}, 340, 48)
	tt.Advance(400*time.Millisecond - refresh)
	// An unchanged word still has a finite fade when activity ends.
	d.Execution = working.ExecutionReady
	data.Set(d)
	tt.Frame()
	fresh := newWindow(t, func() { working.WorkingBar(barData(d), opts) }, 340, 48)
	if !pending(tt) || bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("no outgoing dots to interrupt")
	}
	ctx.DisableAnimations()
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Error("activity exit kept moving after animations were disabled")
	}
	assertStopped(t, tt)
}
