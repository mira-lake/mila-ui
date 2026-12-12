package motion_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestOverlayPanelPhysicalEdgesStayLive(t *testing.T) {
	edge := ui.NewSignal(motion.PanelEdgeLeft)
	size := ui.NewSignal(float32(80))
	var body ui.Element
	mounts := 0
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			motion.PanelReveal(true, motion.PanelRevealOptions{
				Mode: motion.PanelRevealOverlay, EdgeFunc: edge.Get, SizeFunc: size.Get, ReduceMotion: true,
			}, func() {
				mounts++
				body = ui.Box().Style(s.Size(s.Fill))
			})
		})
	}, testkit.WithSize(360, 240))
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		for _, tc := range []struct {
			edge motion.PanelRevealEdge
			size float32
			want ui.Rect
		}{
			{motion.PanelEdgeLeft, 80, ui.Rect{W: 80, H: 240}},
			{motion.PanelEdgeRight, 90, ui.Rect{X: 270, W: 90, H: 240}},
			{motion.PanelEdgeTop, 70, ui.Rect{W: 360, H: 70}},
			{motion.PanelEdgeBottom, 60, ui.Rect{Y: 180, W: 360, H: 60}},
		} {
			edge.Set(tc.edge)
			size.Set(tc.size)
			h.Frame()
			if got := body.LayoutBounds(); got != tc.want || mounts != 1 || h.Timers() != 0 {
				t.Fatalf("%v edge %d: got %v, want %v, mounts=%d timers=%d", dir, tc.edge, got, tc.want, mounts, h.Timers())
			}
		}
	}
}

func TestPushPanelKeepsPhysicalEdgeDuringReveal(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			open := ui.NewSignal(false)
			edge := ui.NewSignal(motion.PanelEdgeRight)
			disabled := ui.NewSignal(false)
			var slot, body ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(s.Fill)).Direction(dir).Disabled(disabled).Children(func() {
					slot = motion.PanelReveal(open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealPush, EdgeFunc: edge.Get, Size: 160,
					}, func() {
						body = ui.Box().Style(s.Size(s.Fill))
					})
				})
			}, testkit.WithSize(360, 240))
			for _, side := range []motion.PanelRevealEdge{motion.PanelEdgeRight, motion.PanelEdgeLeft} {
				edge.Set(side)
				open.Set(true)
				h.Frame()
				h.Advance(60 * time.Millisecond)
				b, r := body.LayoutBounds(), slot.LayoutBounds()
				if r.W <= 0 || r.W >= 160 || b.W != 160 {
					t.Fatalf("%v: expected a clipped opening panel, slot %v, body %v", side, r, b)
				}
				if side == motion.PanelEdgeRight && b.X != r.X || side == motion.PanelEdgeLeft && math.Abs(float64(b.X+b.W-r.X-r.W)) > .01 {
					t.Fatalf("%v: physical edge moved, slot %v, body %v", side, r, b)
				}
				disabled.Set(true)
				h.SettleFrames(2)
				if slot.LayoutBounds().W != 160 || h.Timers() != 0 || h.Animating() {
					t.Fatalf("%v: disabled panel did not settle at full width", side)
				}
				open.Set(false)
				h.SettleFrames(2)
				disabled.Set(false)
				h.SettleFrames(2)
			}
		})
	}
}
