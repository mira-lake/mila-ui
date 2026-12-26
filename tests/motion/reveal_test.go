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
	for _, mode := range []string{"retain", "remount", "same-frame", "shared"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(true)
			w := ui.NewSignal(float32(80))
			var slot ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					slot = motion.PanelReveal(func() bool {
						if mode == "shared" {
							return w.Get() > 0
						}
						return open.Get()
					}, motion.PanelRevealOptions{UnmountOnClose: mode == "remount"}, func() {
						ui.Box().Style(s.Width(func() float32 { return max(80, w.Get()) }), s.Height(40))
					})
				})
			}, testkit.WithSize(360, 160))
			open.Set(false)
			if mode == "shared" {
				w.Set(0)
			}
			h.Frame()
			h.SettleMotion(time.Second)
			if mode == "same-frame" {
				open.Set(true)
			}
			w.Set(240)
			if mode == "retain" || mode == "remount" {
				h.Frame()
				open.Set(true)
			}
			h.Frame()
			if !h.Animating() {
				t.Error("reopen skipped animation")
			}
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

func TestPanelReopenBlur(t *testing.T) {
	open := ui.NewSignal(true)
	var ctrl *motion.PanelRevealController
	h := testkit.New(t, func() {
		ctrl = motion.NewPanelReveal(ui.Box().Style(s.Size(100)), open, motion.PanelRevealStepOptions{Blur: 24, CloseDuration: time.Second, OpenDuration: time.Second})
	})
	open.Set(false)
	for range 100 {
		h.Frame()
		before := ctrl.Frame().Peek()
		if before.Progress > .78 {
			continue
		}
		if before.Progress < .72 || before.Blur <= 0 {
			t.Fatalf("missed reversal: %+v", before)
		}
		open.Set(true)
		if after := ctrl.Frame().Peek(); after.Blur != before.Blur {
			t.Errorf("blur jumped from %g to %g", before.Blur, after.Blur)
		}
		for range 50 {
			h.Frame()
			f := ctrl.Frame().Peek()
			if f.Blur > before.Blur {
				t.Fatal("blur increased while reopening")
			}
			if f.Blur == 0 {
				return
			}
			before = f
		}
		t.Fatal("blur did not clear")
	}
	t.Fatal("panel did not close")
}

func TestPanelReopenAfterResize(t *testing.T) {
	width := ui.NewSignal(float32(340))
	open := ui.NewSignal(true)
	var slot ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(width), s.Height(s.Fill)).Children(func() {
			slot = motion.PanelReveal(open, motion.PanelRevealOptions{Edge: motion.PanelEdgeTop}, func() { ui.Text("One two three four five six seven eight nine ten eleven twelve thirteen fourteen") })
		})
	}, testkit.WithSize(360, 320))
	open.Set(false)
	h.Frame()
	h.SettleMotion(time.Second)
	width.Set(90)
	h.Frame()
	open.Set(true)
	h.Frame()
	h.Advance(160 * time.Millisecond)
	mid := slot.LayoutBounds().H
	h.SettleMotion(time.Second)
	if got := slot.LayoutBounds().H; mid < got*.75 {
		t.Errorf("opening height %v before settling at %v", mid, got)
	}
}
