package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
)

func TestAnimationFrameRateUnknownRefresh(t *testing.T) {
	for _, hz := range []int{60, 90, 120} {
		t.Run(fmt.Sprint(hz), func(t *testing.T) {
			draws := 0
			tt := newRepaintTester(func(c *context) {
				coreBox(c).Size(100, 20).Draw(func(p *Painter, _ Rect) {
					draws++
					p.AnimationFrameRate(30)
				})
			})
			tt.h.hz = 0
			tt.rt.changed()
			tt.frame(0)
			start, builds := draws, tt.builds
			for range hz * 2 {
				if built, more := tt.frame(time.Second / time.Duration(hz)); built || !more {
					t.Fatalf("pure repaint built=%v, requested=%v", built, more)
				}
			}
			if got := draws - start; got != 60 || tt.builds != builds {
				t.Fatalf("unknown refresh with %d callbacks/s: %d paints, %d extra builds; want 60 paints over 2s and no builds", hz, got, tt.builds-builds)
			}
		})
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
	tt.frame(time.Second / 60)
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
	tt.frame(due.Sub(tt.clock))
	if draws != before+1 {
		t.Fatal("timer deadline did not repaint")
	}
	// A late timer must not retain a deadline far behind the current clock.
	tt.frame(time.Millisecond)
	tt.frame(time.Second)
	if tt.clock.Sub(tt.rt.pacedAt) > time.Second/30 {
		t.Fatal("late timer left pacing in the past")
	}
}
