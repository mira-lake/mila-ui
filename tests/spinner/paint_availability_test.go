package spinner_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOrbitPaintAvailability(t *testing.T) {
	for _, kind := range []string{"regular", "reduced"} {
		t.Run(kind, func(t *testing.T) {
			paused := ui.NewSignal("")
			left := ui.NewSignal(float32(0))
			top := ui.NewSignal(float32(0))
			const clipW, clipH = 160, 64

			h := testkit.New(t, func() {
				motion.Adopt(motion.Policy{MaxFPS: 5})
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					scroll := ui.ScrollView().Style(s.Width(clipW), s.Height(clipH)).Scrollbars(false).Children(func() {
						mount := func() {
							el := spinner.Spinner(spinner.Options{}).Style(
								s.Position(s.Absolute),
								s.Left(left),
								s.Top(top),
							)
							el.Disabled(func() bool { return paused.Get() == "chained" })
						}
						if kind == "reduced" {
							theme.WithReducedMotion(ui.NewSignal(true), mount)
						} else {
							mount()
						}
					})
					scroll.Disabled(func() bool {
						r := paused.Get()
						return r == "ancestor" || r == "late ancestor"
					})
				})
			}, testkit.WithSize(clipW+20, clipH+24))

			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "ancestor", "chained", "late ancestor"} {
				paused.Set(reason)
				switch reason {
				case "inactive":
					h.SetWindowActive(false)
				case "hidden":
					h.SetWindowHidden(true)
				default:
					if reason == "past right" {
						left.Set(clipW + 2)
					} else if reason == "past bottom" {
						top.Set(clipH + 2)
					}
					h.Frame()
				}
				assertSpinnerStopped(t, h)
				before := h.Stats().Painted
				h.Advance(250 * time.Millisecond)
				if h.Stats().Painted != before || h.FrameRequested() || h.Animating() {
					t.Fatalf("%s: %d further paints, animating=%t requested=%t", reason, h.Stats().Painted-before, h.Animating(), h.FrameRequested())
				}
				paused.Set("")
				left.Set(0)
				top.Set(0)
				switch reason {
				case "inactive":
					h.SetWindowActive(true)
				case "hidden":
					h.SetWindowHidden(false)
				default:
					h.Frame()
				}
				if h.Timers() != 1 {
					t.Fatalf("%s: got %d timers after resume, want one", reason, h.Timers())
				}
				before = h.Stats().Painted
				h.Advance(250 * time.Millisecond)
				if h.Stats().Painted == before {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		paints := 0
		h := testkit.New(t, func() {
			motion.Adopt(motion.Policy{MaxFPS: fps})
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					spinner.Spinner(spinner.Options{})
				})
			}).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				paints++
				p.RepaintAfter(time.Hour)
			})
		}, testkit.WithSize(400, 250))

		h.Advance(time.Second)
		before := paints
		h.Advance(time.Second)
		want := 10
		if fps == 2 {
			want = 2
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in one second, want %d", fps, got, want)
		}
	}
}

func TestSpinnerInstantDisableCancelsTimersWithoutDrain(t *testing.T) {
	// Initially disabled spinner schedules zero timers immediately on mount.
	for _, reduced := range []bool{false, true} {
		h := testkit.New(t, func() {
			ui.Column().Disabled(true).Children(func() {
				if reduced {
					theme.WithReducedMotion(ui.NewSignal(true), func() {
						spinner.Spinner(spinner.Options{})
					})
				} else {
					spinner.Spinner(spinner.Options{})
				}
			})
		}, testkit.WithSize(80, 80))
		assertSpinnerStopped(t, h)
	}

	// Active reduced-motion spinner cancels its discrete-step timer immediately
	// when disabled (chained or ancestor) without relying on draining stale timers.
	for _, ancestor := range []bool{false, true} {
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			col := ui.Column().Children(func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					sp := spinner.Spinner(spinner.Options{})
					if !ancestor {
						sp.Disabled(disabled)
					}
				})
			})
			if ancestor {
				col.Disabled(disabled)
			}
		}, testkit.WithSize(80, 80))
		if h.Timers() == 0 {
			t.Fatalf("ancestor=%t: active reduced spinner did not schedule step timer", ancestor)
		}
		disabled.Set(true)
		h.Frame()
		assertSpinnerStopped(t, h)
	}
}

func TestSpinnerPaceChangesReplacePendingWakeup(t *testing.T) {
	policy := ui.NewSignal(motion.Policy{MaxFPS: 2})
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		motion.Adopt(policy)
		ui.Show(mounted, func() {
			spinner.Spinner(spinner.Options{})
		})
	}, testkit.WithSize(80, 80))
	checkTimer := func(want time.Duration) {
		t.Helper()
		if h.FrameRequested() {
			start := h.Now()
			h.Frame()
			want -= h.Now().Sub(start)
		}
		if got, ok := h.NextTimer(); !ok || got != want || h.Timers() != 1 || h.FrameRequested() || h.Animating() {
			t.Fatalf("got %d timers, next in %v, requested=%t, animating=%t, want one in %v",
				h.Timers(), got, h.FrameRequested(), h.Animating(), want)
		}
	}
	checkTimer(time.Second / 2)
	policy.Set(motion.Policy{MaxFPS: 60})
	h.Frame()
	checkTimer(time.Second / 60)
	policy.Set(motion.Policy{MaxFPS: 60, ReduceMotion: true})
	h.Frame()
	const step = 100 * time.Millisecond
	checkTimer(h.Now().Truncate(step).Add(step).Sub(h.Now()))
	policy.Set(motion.Policy{MaxFPS: 2, ReduceMotion: true})
	h.Frame()
	checkTimer(time.Second / 2)
	mounted.Set(false)
	h.Frame()
	assertSpinnerStopped(t, h)
	mounted.Set(true)
	h.Frame()
	checkTimer(time.Second / 2)
}

func TestTransparentArcStopsAndResumes(t *testing.T) {
	for _, hide := range []bool{false, true} {
		ink := ui.NewSignal(s.RGB(100, 100, 100))
		h := testkit.New(t, func() {
			motion.Adopt(motion.Policy{MaxFPS: 5})
			spinner.Spinner(spinner.Options{Color: ink.Get, HideTrack: hide})
		})
		ink.Set(s.Transparent)
		h.Frame()
		assertSpinnerStopped(t, h)
		ink.Set(s.RGB(100, 100, 100))
		h.Frame()
		if h.Timers() != 1 {
			t.Fatal("opaque arc did not restart")
		}
	}
}

func TestSlowOrbitAdvancesAtTimerDeadlines(t *testing.T) {
	for _, policy := range []motion.Policy{{MaxFPS: 5.0 / 6}, {MaxFPS: 1.0 / 6, ReduceMotion: true}} {
		h := testkit.New(t, func() {
			motion.Adopt(policy)
			spinner.Spinner(spinner.Options{})
		}, testkit.WithSize(48, 48))
		last := h.Now()
		seen := map[string]bool{}
		for range 6 {
			d, ok := h.NextTimer()
			if !ok || h.Now().Add(d).Sub(last) < motion.BoundedFrameDelay(policy.MaxFPS, 0) {
				t.Fatalf("policy %+v: next timer %v, present %t", policy, d, ok)
			}
			last = h.Now().Add(d)
			h.Advance(d)
			seen[string(h.Image().Pix)] = true
		}
		if len(seen) < 6 {
			t.Errorf("policy %+v: only %d distinct positions", policy, len(seen))
		}
	}
}
