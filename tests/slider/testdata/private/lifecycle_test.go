package slider

import (
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBubbleStillHasNoResidualVelocity(t *testing.T) {
	ui.TakeTurn(t)
	var bubble *sliderBubbleController
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		el := ui.Box().Style(s.Width(200), s.Height(24))
		bubble = newSliderBubbleController(c, el, nil)
	}, 240, 140)
	defer tt.Close()
	in := bubbleUpdateInput{now: c.Now(), visible: true, windowActive: true, pressed: true, reduced: true, label: "45", localX: 90, cy: 10}
	bubble.update(in)
	tt.Frame()
	if bubble.openAnim.Peek() != 1 {
		t.Fatal("bubble did not open")
	}
	in.now = c.Now()
	in.pressed = false
	bubble.update(in)
	if got := bubble.openAnim.Velocity(); got != 0 {
		t.Errorf("still close velocity = %g", got)
	}
}

func TestRangeRemountRetiresClosedWindows(t *testing.T) {
	ui.TakeTurn(t)
	low := ui.NewSignal(20.)
	high := ui.NewSignal(80.)
	var windows []*ui.Tester
	for range 40 {
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.OnCleanup(func() { markRangePointerRemount(c, low, high) })
		}, 120, 60)
		tt.Close()
		windows = append(windows, tt)
	}
	runtime.KeepAlive(windows)
	runtime.GC()
	tt := ui.NewTester(func() { markRangePointerRemount(ui.Current(), low, high) }, 120, 60)
	defer tt.Close()
	rangePointerRemountMu.Lock()
	defer rangePointerRemountMu.Unlock()
	for k := range rangePointerRemountCtx {
		if k.low.Value() == low && k.ctx.Value() == nil {
			t.Fatal("closed window left stale pointer focus")
		}
	}
}
