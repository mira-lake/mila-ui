package toolbar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarDefaultParentWidth(t *testing.T) {
	for _, width := range []float32{0, -1} {
		testToolbarParentWidth(t, false, width)
	}
}

func TestToolbarLayoutObserverUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "a", Label: "Action"}}}}, toolbar.Options{})
		})
	}, testkit.WithSize(800, 400))
	tt := h.Tester
	mounted.Set(false)
	tt.Frame()
	h.AssertBudget("unmounted-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("unmounted toolbar requested frames: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}
	mounted.Set(true)
	tt.Frame()
	for i := 0; tt.FrameRequested() && i < 8; i++ {
		tt.Advance(time.Second / 60)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("remounted toolbar did not settle: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestToolbarSupersededLayoutObserver(t *testing.T) {
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Show(mounted, func() {
				toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "a", Label: "Action"}}}}, toolbar.Options{})
			})
			ui.Button("Remove toolbar").OnClick(func() { mounted.Set(false) })
		})
	}, testkit.WithSize(800, 400))
	tt := h.Tester
	mustClick(t, tt, "Remove toolbar")
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("removed observer scheduled a ghost frame: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestToolbarCollapsedParentIdle(t *testing.T) {
	width := ui.NewSignal[float32](0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "a", Label: "Action"}}}}, toolbar.Options{})
		})
	}, testkit.WithSize(800, 400))
	tt := h.Tester
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("collapsed parent keeps scheduling: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}
	width.Set(700)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("restored parent did not settle: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}
	mustAccess(t, tt, ui.RoleButton, "Action")
}
