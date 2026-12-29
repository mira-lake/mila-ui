package diffviewer

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestPendingObservationRetiresHunkBar(t *testing.T) {
	ui.TakeTurn(t)
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), HunkActions: true}
	tt := ui.NewTester(func() { DiffViewer(&d, Options{Height: 180}) }, 760, 340)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	pane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing editor")
	}
	tt.ClickAt(ui.Point{X: pane.Bounds.X + 80, Y: pane.Bounds.Y + 12})
	tt.Frame()
	v := mountedViewer(&d)
	if v.hunk.observed == nil || v.hunk.target.Peek() == nil {
		t.Fatal("missing current action")
	}
	// The native slot can still describe the old comparison until the next paint.
	v.observed.Peek().comparing = true
	v.syncBar()
	if v.hunk.target.Peek() != nil {
		t.Fatal("pending comparison kept stale actions")
	}
}

func TestCurrentHunkDoesNotSubscribe(t *testing.T) {
	ui.TakeTurn(t)
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), HunkActions: true}
	checks := 0
	tt := ui.NewTester(func() {
		DiffViewer(&d, Options{Height: 180})
		v := mountedViewer(&d)
		action := &editor.DiffHunkActions{Hunk: d.Hunks()[0]}
		ui.Effect(func() {
			checks++
			if !v.currentHunk(action) && checks == 1 {
				t.Error("initial hunk rejected")
			}
		})
	}, 760, 340)
	defer tt.Close()
	tt.Frame()
	d.Old.Set("after")
	tt.Frame()
	if checks != 1 {
		t.Fatalf("checking the hunk subscribed to updates: %d calls", checks)
	}
}
