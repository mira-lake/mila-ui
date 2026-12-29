package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSelectionDragLifetime(t *testing.T) {
	host, row := ui.NewSignal(true), ui.NewSignal(true)
	var outer, inner *ui.Signal[ui.Element]
	tt := newTester(t, func() {
		ui.Show(host, func() { outer = SelectionDrag() })
		ui.Show(row, func() { inner = SelectionDrag() })
	})
	tt.Frame()
	if outer == nil || outer != inner {
		t.Fatal("row and track did not share a selection owner")
	}
	row.Set(false)
	tt.Frame()
	if windowRegistryCount() != 1 {
		t.Fatal("removing the row retired a live track")
	}
	row.Set(true)
	tt.Frame()
	if inner != outer {
		t.Fatal("remounted row lost the active track")
	}
	host.Set(false)
	row.Set(false)
	tt.Frame()
	if windowRegistryCount() != 0 {
		t.Fatal("selection owner survived its last mount")
	}
}

func TestSelectionDragWindows(t *testing.T) {
	ui.TakeTurn(t)
	var first, second *ui.Signal[ui.Element]
	var root ui.Element
	a := ui.NewTester(func() { first = SelectionDrag(); root = ui.Text("First") }, 100, 80)
	defer a.Close()
	b := ui.NewTester(func() { second = SelectionDrag() }, 100, 80)
	defer b.Close()
	a.Frame()
	b.Frame()
	first.Set(root)
	if !first.Peek().Valid() || second.Peek().Valid() {
		t.Fatal("selection crossed windows")
	}
}
