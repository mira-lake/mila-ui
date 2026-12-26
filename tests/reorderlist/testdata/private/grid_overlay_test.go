package reorderlist

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGridOverlaySameItemRefreshAllocFree(t *testing.T) {
	ui.TakeTurn(t)
	var d *gridDragState
	var mounts int
	item := GridItem{ID: "one", Label: "First"}
	tt := ui.NewTester(func() {
		d = newGridDragState(ui.Current(), GridOptions{Content: func(it GridItem) {
			mounts++
			ui.Text(it.Label)
		}}, nil, nil)
		d.grid = ui.GridView([]GridItem{item}, func(it GridItem) string { return it.ID }, func(GridItem, ui.ListRow) {})
		d.tokens = theme.TokensOf()
		d.mountOverlay()
	}, 200, 100)
	defer tt.Close()
	d.floatItemSig.Set(item)
	d.draggingSig.Set(true)
	tt.Frame()
	tt.Frame()
	if n := testing.AllocsPerRun(32, func() {
		d.floatItemSig.Set(item)
		tt.Frame()
	}); n != 0 {
		t.Fatalf("overlay refresh allocated %v times", n)
	}
	if mounts != 1 {
		t.Fatalf("same tile mounted %d times", mounts)
	}
	item.Label = "Updated"
	d.floatItemSig.Set(item)
	tt.Frame()
	if mounts != 2 {
		t.Fatalf("changed tile mounted %d times", mounts)
	}
}
