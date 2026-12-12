package paintutil_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestRepaintTimerDeadlineAndDisplayRefresh(t *testing.T) {
	ui.TakeTurn(t)
	var box ui.Element
	var now time.Time
	fps := float32(5)
	paints := 0
	tt := ui.NewTester(func() {
		box = ui.Box().Style(s.Size(24))
		timer := paintutil.NewRepaintTimer(box)
		box.Draw(func(p *ui.Painter, _ ui.Rect) {
			paints++
			now = p.Now()
			timer.Request(p, motion.BoundedFrameDelay(fps, 0))
		})
	}, 32, 32)
	t.Cleanup(func() {
		tt.Close()
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StoreWrites())+len(tt.StaticEffects()) != 0 {
			t.Fatalf("binding issues: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StoreWrites(), tt.StaticEffects())
		}
	})
	check := func(want time.Duration) {
		t.Helper()
		if got, ok := tt.NextTimer(); !ok || got != want || tt.Timers() != 1 || tt.FrameRequested() {
			t.Fatalf("timers=%d requested=%t delay=%v, want one timer in %v", tt.Timers(), tt.FrameRequested(), got, want)
		}
	}
	check(time.Second / 5)
	start := now
	box.Repaint()
	tt.Frame()
	check(time.Second/5 - now.Sub(start))
	before := paints
	tt.Advance(time.Second / 5)
	if paints != before+1 {
		t.Fatalf("deadline produced %d paints, want one", paints-before)
	}

	fps = 10
	box.Repaint()
	tt.Frame()
	check(time.Second / 10)
	fps = math.SmallestNonzeroFloat32
	box.Repaint()
	tt.Frame()
	if delay, ok := tt.NextTimer(); !ok || delay < time.Hour {
		t.Fatalf("small rate overflowed: delay=%v pending=%t", delay, ok)
	}

	fps = 0
	box.Repaint()
	tt.Frame()
	if !tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("display refresh: timers=%d requested=%t", tt.Timers(), tt.FrameRequested())
	}
	fps = 5
	tt.Frame()
	check(time.Second / 5)
}
