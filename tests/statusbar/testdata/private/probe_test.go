package statusbar

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBarHostCoalescesInheritedStateAndCancelsOnUnmount(t *testing.T) {
	ui.TakeTurn(t)
	parent, own := ui.NewSignal(false), ui.NewSignal(false)
	visible := ui.NewSignal(true)
	var disabled ui.Reader[bool]
	var changes []bool
	tt := ui.NewTester(func() {
		ui.Column().Disabled(parent).Children(func() {
			ui.Show(visible, func() {
				bar := ui.Row().Style(s.Size(32)).Disabled(own)
				_, disabled, _, _ = observeBar(ui.Current(), bar, ui.NewSignal(false))
				ui.Watch(disabled.Get, func(d, _ bool) { changes = append(changes, d) })
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	changes = nil

	// Same-frame toggle before paint produces zero redundant notifications.
	parent.Set(true)
	parent.Set(false)
	tt.Frame()
	tt.Frame()
	if len(changes) != 0 || disabled.Peek() {
		t.Fatalf("same-frame bounce: changes=%v disabled=%v", changes, disabled.Peek())
	}

	// Own disabled on the bar root and inherited disabled on ancestor both propagate.
	own.Set(true)
	tt.Frame()
	tt.Frame()
	if !disabled.Peek() {
		t.Fatal("bar's own disabled state was not observed")
	}
	own.Set(false)
	tt.Frame()
	tt.Frame()
	parent.Set(true)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(changes, []bool{true, false, true}) || !ui.Untrack(disabled.Get) {
		t.Fatalf("unexpected local and inherited changes: %v", changes)
	}

	// Unmounting while a pending re-enable is queued leaves effective disabled true and stops further watcher writes.
	parent.Set(false)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if !ui.Untrack(disabled.Get) || len(changes) != 3 {
		t.Fatalf("pending bar update committed after unmount: disabled=%v changes=%v", ui.Untrack(disabled.Get), changes)
	}
}
