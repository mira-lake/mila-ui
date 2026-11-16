//go:build mila_enhanced

package toolbar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarDefaultParentWidth(t *testing.T) {
	for _, width := range []float32{0, -1} {
		testToolbarParentWidth(t, false, width)
	}
}

func TestToolbarLayoutObserverUnmount(t *testing.T) {
	mounted := true
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if mounted {
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "a", Label: "Action"}}}}, toolbar.Options{})
		}
	}, 800, 400)
	mounted = false
	tt.Frame()
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("unmounted toolbar requested frames")
	}
	mounted = true
	tt.Frame()
	for i := 0; tt.FramePending() && i < 8; i++ {
		tt.Advance(time.Second / 60)
	}
	if tt.FramePending() {
		t.Fatal("remounted toolbar did not settle")
	}
}

// The final pass removes a toolbar built before the click was handled. Its
// layout observation must not survive into commit or schedule a ghost frame.
func TestToolbarSupersededLayoutObserver(t *testing.T) {
	mounted := true
	staleCalls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "a", Label: "Action"}}}}, toolbar.Options{})
			ui.AfterLayout(c, func() {
				if !mounted {
					staleCalls++
				}
			})
		}
		ui.Button(c, "Remove toolbar").OnClick(func() { mounted = false })
	}, 800, 400)
	mustClick(t, tt, "Remove toolbar")
	if staleCalls != 0 {
		t.Fatal("superseded-pass callback survived")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("removed observer scheduled a ghost frame")
	}
}

func TestToolbarCollapsedParentIdle(t *testing.T) {
	width := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(width).Children(func() {
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "a", Label: "Action"}}}}, toolbar.Options{})
		})
	}, 800, 400)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("collapsed parent keeps scheduling")
	}
	width = 700
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("restored parent did not settle")
	}
	mustAccess(t, tt, ui.RoleButton, "Action")
}
