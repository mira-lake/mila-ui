package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
)

func TestAnimationFrameRateUnknownRefresh(t *testing.T) {
	for _, hz := range []int{60, 90, 120, 144} {
		for _, fps := range []int{30, 60, 120} {
			t.Run(fmt.Sprintf("%dHz/%dfps", hz, fps), func(t *testing.T) {
				draws := 0
				tt := newRepaintTester(func(c *context) {
					coreBox(c).Size(100, 20).Draw(func(p *Painter, _ Rect) { draws++; p.AnimationFrameRate(float32(fps)) })
				})
				tt.h.hz = 0
				tt.rt.changed()
				tt.frame(0)
				start, builds, epoch := draws, tt.builds, tt.clock
				for tick := 1; tick <= hz*2; tick++ {
					jitter := []time.Duration{0, -1500 * time.Microsecond, 1500 * time.Microsecond, 0}[tick%4]
					next := epoch.Add(time.Duration(tick)*time.Second/time.Duration(hz) + jitter)
					if built, more := tt.frame(next.Sub(tt.clock)); built || !more {
						t.Fatal("interrupted pure repaint")
					}
				}
				want := 2 * min(hz, fps)
				got := draws - start
				if got < want || got > want+1 || tt.builds != builds {
					t.Fatalf("painted %d times, want %d over two seconds", got, want)
				}
			})
		}
	}
}

func TestAnimationFrameRateUnknownRefreshChanges(t *testing.T) {
	rate, full, moving := float32(30), false, true
	draws := 0
	tt := newRepaintTester(func(c *context) {
		coreBox(c).Size(100, 20).Draw(func(p *Painter, _ Rect) {
			draws++
			if moving {
				p.AnimationFrameRate(30)
			}
		})
		coreBox(c).Size(10, 10).Draw(func(p *Painter, _ Rect) {
			if moving {
				p.AnimationFrameRate(rate)
			}
			if full {
				p.AnimationFrame()
			}
		})
		tracked := coreBox(c).Size(100, 20)
		if tracked.Hovered() {
			tracked.Background(RGB(0, 0, 0))
		}
		coreButton(c, "Paint-only hover").Size(100, 20)
	})
	tt.h.hz = 0
	reset := func() { tt.rt.changed(); tt.frame(0) }
	reset()
	before := draws
	tt.frame(time.Millisecond)
	if draws != before {
		t.Fatal("painted before the 30fps deadline")
	}
	tt.rt.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: 50, Y: 40})
	if built, _ := tt.frame(time.Millisecond); !built || draws == before {
		t.Fatal("pacing delayed input")
	}
	before = draws
	tt.rt.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: 50, Y: 60})
	// Leave the tracked hover first. The next move enters only a stock
	// button, whose native hover changes paint without building.
	tt.frame(time.Millisecond)
	tt.rt.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: 150, Y: 65})
	if built, _ := tt.frame(time.Millisecond); built || draws <= before+1 {
		t.Fatal("pacing delayed paint-only native hover")
	}
	tt.rt.changed()
	if built, _ := tt.frame(time.Millisecond); !built {
		t.Fatal("pacing delayed an application update")
	}
	// A second painter's higher rate wins; unrestricted paint requests win too.
	for _, unrestricted := range []bool{false, true} {
		full = unrestricted
		rate = 60
		if full {
			rate = 30
		}
		reset()
		start := draws
		for range 60 {
			tt.frame(time.Second / 60)
		}
		if draws-start != 60 {
			t.Fatal("pacing ignored a faster painter")
		}
	}
	full = false
	rate = 30
	reset()
	// Finite view animation must not inherit pure-paint pacing.
	tt.rt.animating = true
	tt.rt.next()
	if tt.rt.paceSkips() {
		t.Fatal("paced a view animation")
	}
	tt.rt.animating = false
	reset()
	tt.h.hidden = true
	before = draws
	tt.frame(time.Second / 60)
	if !tt.rt.held || draws != before {
		t.Fatal("hidden animation kept painting")
	}
	tt.h.hidden = false
	reset()
	moving = false
	reset()
	if tt.FramePending() {
		t.Fatal("static/reduced-motion drawing kept requesting frames")
	}
}

func TestAnimationFrameRateUnknownRefreshImmediateSurface(t *testing.T) {
	draws := 0
	tt := newRepaintTester(func(c *context) {
		coreBox(c).Size(100, 20).Draw(func(p *Painter, _ Rect) { draws++; p.AnimationFrameRate(30) })
	})
	tt.h.hz = 0
	tt.h.atOnce = true
	tt.rt.changed()
	tt.frame(0)
	before := draws
	if _, more := tt.frame(time.Millisecond); more || tt.rt.repaintDue.IsZero() || draws != before {
		t.Fatal("immediate surface did not wait on its repaint timer")
	}
	due := tt.rt.repaintDue
	tt.frame(due.Sub(tt.clock) + 3*time.Millisecond)
	if draws != before+1 {
		t.Fatal("timer deadline did not repaint")
	}
	tt.frame(time.Millisecond)
	if tt.rt.repaintDue != due.Add(time.Second/30) {
		t.Fatal("timer latency shifted the next deadline")
	}
	// A late timer must not retain a deadline far behind the current clock.
	tt.frame(time.Second)
	if tt.rt.paceDue != tt.clock.Add(time.Second/30) {
		t.Fatal("late timer left pacing in the past")
	}
}

func TestAnimationFrameRateUnknownRefreshDeadlines(t *testing.T) {
	rate := float32(30)
	tt := newRepaintTester(func(c *context) {
		coreBox(c).Size(40, 20).Draw(func(p *Painter, _ Rect) { p.AnimationFrameRate(rate) })
	})
	tt.h.hz = 0
	tt.rt.changed()
	tt.frame(0)
	due := tt.rt.paceDue
	tt.rt.lookDue = true
	tt.frame(time.Millisecond)
	if tt.rt.paceDue != due {
		t.Fatal("paint-only input moved deadline")
	}
	rate = 120
	tt.rt.lookDue = true
	tt.frame(time.Millisecond)
	interval := time.Second / 120
	if tt.rt.paceDue != tt.clock.Add(interval) {
		t.Fatal("faster rate kept old deadline")
	}
	tt.frame(-time.Second)
	if tt.rt.paceDue != tt.clock.Add(interval) {
		t.Fatal("backward jump did not reset deadline")
	}
	tt.frame(time.Second)
	if tt.rt.paceDue != tt.clock.Add(interval) {
		t.Fatal("late frame did not reset deadline")
	}
}
