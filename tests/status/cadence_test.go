package status_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func completionMarker(kind string, state func() status.State) ui.Element {
	if kind == "task" {
		return status.TaskMarker(state, status.TaskMarkerOptions{})
	}
	marker := ui.Box().Style(s.Size(status.IndicatorSize), s.Align(s.Center), s.Justify(s.Center))
	status.Symbol(marker, state, status.SymbolOptions{
		Size:  status.TaskMarkerSize,
		Color: func() s.Color { return s.Palette.Text },
	})
	return marker
}

func checkCompletionTimer(t *testing.T, h *testkit.Harness, want time.Duration) {
	t.Helper()
	delay, pending := h.NextTimer()
	if h.FrameRequested() || h.Animating() || pending != (want > 0) || delay != want || h.Timers() > 1 {
		t.Fatalf("completion timer = %v (%d pending), frame requested = %t, animating = %t, want delay %v",
			delay, h.Timers(), h.FrameRequested(), h.Animating(), want)
	}
}

func TestCompletionCadence(t *testing.T) {
	for _, kind := range []string{"symbol", "task"} {
		t.Run(kind, func(t *testing.T) {
			state := ui.NewSignal(status.StatusPending)
			policy := ui.NewSignal(motion.Policy{MaxFPS: 10})
			h := testkit.New(t, func() {
				motion.Adopt(policy)
				completionMarker(kind, state.Get)
			}, testkit.WithSize(48, 48))
			checkCompletionTimer(t, h, 0)

			run := func(delay time.Duration) int {
				t.Helper()
				state.Set(status.StatusDone)
				h.Frame()
				checkCompletionTimer(t, h, delay)
				first := bytes.Clone(h.Image().Pix)
				work := h.AssertBudget("completion", testkit.Budget{
					Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
				}, func() {
					start := h.Now()
					h.Advance(delay)
					checkCompletionTimer(t, h, 2*delay-h.Now().Sub(start))
					middle := bytes.Clone(h.Image().Pix)
					h.Advance(250 * time.Millisecond)
					if bytes.Equal(first, middle) || bytes.Equal(middle, h.Image().Pix) {
						t.Fatal("missing intermediate completion paint")
					}
				})
				checkCompletionTimer(t, h, 0)
				return work.Frames
			}

			slow := run(time.Second / 10)
			state.Set(status.StatusPending)
			h.Frame()
			policy.Set(motion.Policy{})
			fast := run(time.Second / 60)
			t.Logf("completion repaints at 10 FPS = %d, automatic = %d", slow, fast)
			if slow != 2 || fast <= slow {
				t.Fatalf("completion painted %d frames at 10 FPS and %d at automatic pace", slow, fast)
			}
		})
	}
}

func TestCompletionCancellation(t *testing.T) {
	for _, kind := range []string{"symbol", "task"} {
		for _, reason := range []string{"unmount", "hidden", "parent hidden", "inactive", "clipped", "disabled", "ancestor", "reduced", "policy", "system", "pending"} {
			t.Run(kind+"/"+reason, func(t *testing.T) {
				state := ui.NewSignal(status.StatusPending)
				policy := ui.NewSignal(motion.Policy{MaxFPS: 5})
				stop := ui.NewSignal("")
				reducedScope := ui.NewMemo(func() bool { return stop.Get() == "reduced" })
				h := testkit.New(t, func() {
					motion.Adopt(policy)
					parent := ui.Box().Style(s.Size(32), s.Overflow(s.Clip)).
						Hidden(func() bool { return stop.Get() == "parent hidden" })
					parent.Children(func() {
						theme.WithReducedMotion(reducedScope, func() {
							ui.Show(func() bool { return stop.Get() != "unmount" }, func() {
								marker := completionMarker(kind, state.Get)
								marker.Disabled(func() bool { return stop.Get() == "disabled" })
								marker.Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
									if stop.Get() == "clipped" {
										return s.Left(40)
									}
									return s.Left(0)
								}))
							})
						})
					})
					parent.Disabled(func() bool { return stop.Get() == "ancestor" })
				}, testkit.WithSize(48, 48))

				state.Set(status.StatusDone)
				h.Frame()
				checkCompletionTimer(t, h, time.Second/5)
				policy.Set(motion.Policy{MaxFPS: 10})
				h.Frame()
				checkCompletionTimer(t, h, time.Second/10)
				switch reason {
				case "hidden":
					h.SetWindowHidden(true)
				case "inactive":
					h.SetWindowActive(false)
				case "policy":
					policy.Set(motion.Policy{ReduceMotion: true})
					h.Frame()
				case "system":
					h.SetReduceMotion(true)
					h.Frame()
				case "pending":
					state.Set(status.StatusPending)
					h.Frame()
				default:
					stop.Set(reason)
					h.Frame()
				}
				checkCompletionTimer(t, h, 0)
				stop.Set("")
				policy.Set(motion.Policy{})
				h.SetReduceMotion(false)
				h.SetWindowHidden(false)
				h.SetWindowActive(true)
				h.Frame()
				checkCompletionTimer(t, h, 0)
				h.AssertBudget("settled completion", testkit.Budget{Painted: testkit.Zero}, func() {
					h.Advance(250 * time.Millisecond)
				})
			})
		}
	}
}

func TestCompletionFromRunningOffscreen(t *testing.T) {
	for _, kind := range []string{"symbol", "task"} {
		t.Run(kind, func(t *testing.T) {
			state := ui.NewSignal(status.StatusRunning)
			scroll := ui.NewScrollState()
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(100, 60)).TrackScroll(scroll).Children(func() {
					ui.Box().Style(s.Height(200), s.NoShrink(true))
					completionMarker(kind, state.Get)
				})
			}, testkit.WithSize(120, 80))
			h.SettleFrames(2)
			checkCompletionTimer(t, h, 0)
			state.Set(status.StatusDone)
			h.Frame()
			checkCompletionTimer(t, h, 0)
		})
	}
}
