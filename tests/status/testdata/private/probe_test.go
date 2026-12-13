package status

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestBarHostCoalescesInheritedStateAndCancelsOnUnmount(t *testing.T) {
	ui.TakeTurn(t)
	parent, own := ui.NewSignal(false), ui.NewSignal(false)
	visible := ui.NewSignal(true)
	var host *paintutil.HostProbe
	var changes []bool
	tt := ui.NewTester(func() {
		ui.Column().Disabled(parent).Children(func() {
			ui.Show(visible, func() {
				bar := ui.Row().Style(s.Size(32))
				var disabled ui.Reader[bool]
				host, disabled, _, _ = observeBar(ui.Current(), bar, own.Get, true, false, ui.NewSignal(false))
				ui.Watch(disabled.Get, func(d, _ bool) { changes = append(changes, d) })
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	changes = nil

	parent.Set(true)
	tt.Frame()
	parent.Set(false)
	tt.Frame()
	tt.Frame()
	if len(changes) != 0 || host.DisabledEdges() != 1 {
		t.Fatalf("reversed inherited edge: changes=%v edges=%d", changes, host.DisabledEdges())
	}
	own.Set(true)
	tt.Frame()
	tt.Frame()
	if host.Peek() || host.DisabledEdges() != 1 {
		t.Fatal("bar's own state was counted as an inherited transition")
	}
	own.Set(false)
	parent.Set(true)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(changes, []bool{true, false, true}) || !ui.Untrack(host.Get) {
		t.Fatalf("unexpected local and inherited changes: %v", changes)
	}

	parent.Set(false)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if !ui.Untrack(host.Get) || len(changes) != 3 {
		t.Fatal("a pending bar update committed after unmount")
	}
}
