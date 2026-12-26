package motion_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestPanelReleaseDuringClose(t *testing.T) {
	for _, mode := range []motion.PanelRevealMode{motion.PanelRevealPush, motion.PanelRevealOverlay} {
		for _, reopen := range []bool{false, true} {
			name := map[motion.PanelRevealMode]string{motion.PanelRevealPush: "push", motion.PanelRevealOverlay: "overlay"}[mode]
			if reopen {
				name += "/reopen"
			}
			t.Run(name, func(t *testing.T) {
				open := ui.NewSignal(true)
				clicks := 0
				h := testkit.New(t, func() {
					ui.Row().Style(s.Size(s.Fill)).Children(func() {
						motion.PanelReveal(open, motion.PanelRevealOptions{Mode: mode, Size: 160}, func() { ui.Button("Action").OnClick(func() { clicks++ }) })
					})
				}, testkit.WithSize(320, 160))
				b := h.MustFind("Action")
				p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				h.Press(p, 0)
				open.Set(false)
				h.Frame()
				if !h.Animating() {
					t.Fatal("exit did not start")
				}
				if reopen {
					open.Set(true)
					h.Frame()
				}
				h.Release(p)
				h.SettleMotion(time.Second)
				if clicks != 0 {
					t.Fatalf("release after close (reopen=%t) triggered action", reopen)
				}
			})
		}
	}
}

func TestPanelNewIntrinsicSizeOnReopen(t *testing.T) {
	for _, unmount := range []bool{false, true} {
		t.Run(map[bool]string{false: "retain", true: "remount"}[unmount], func(t *testing.T) {
			open := ui.NewSignal(true)
			w := ui.NewSignal(float32(80))
			var slot ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					slot = motion.PanelReveal(open, motion.PanelRevealOptions{UnmountOnClose: unmount}, func() {
						ui.Box().Style(s.Width(w), s.Height(40))
					})
				})
			}, testkit.WithSize(360, 160))
			open.Set(false)
			h.Frame()
			h.SettleMotion(time.Second)
			w.Set(240)
			h.Frame()
			open.Set(true)
			h.Frame()
			h.Advance(160 * time.Millisecond)
			if got := slot.LayoutBounds().W; got < 180 {
				t.Errorf("still revealing old extent at 160ms: %v", got)
			}
			h.SettleMotion(time.Second)
			if got := slot.LayoutBounds().W; got != 240 {
				t.Errorf("settled at %v", got)
			}
		})
	}
}

func TestPanelClosedContentInert(t *testing.T) {
	h := testkit.New(t, func() {
		host := ui.Box().Style(s.Size(s.Fill))
		ctrl := motion.NewPanelReveal(host, false, motion.PanelRevealStepOptions{})
		host.Children(func() {
			ctrl.ApplyContent(ui.Box()).Hidden(func() bool { return !ctrl.Frame().Get().Visible }).Children(func() { ui.Button("Action") })
		})
	})
	if _, ok := h.AccessNamed("Action"); ok {
		t.Fatal("closed action exposed")
	}
}
