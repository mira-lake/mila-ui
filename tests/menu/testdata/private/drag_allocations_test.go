package menu

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

func TestMenuDragMovementAllocations(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		ui.Button("Plain")
		el := ui.Button("Guard")
		overlay.BindMenuDrag(el, true).Panel(el)
	}, 400, 200)
	defer tt.Close()
	tt.Frame()
	moves := func(label string) float64 {
		b, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatal(label)
		}
		pt := b.Bounds.Center()
		tt.MoveTo(pt)
		step := float32(1)
		return testing.AllocsPerRun(100, func() { pt.X += step; step = -step; tt.MoveTo(pt) })
	}
	baseline, guard := moves("Plain"), moves("Guard")
	if guard > baseline {
		t.Fatalf("plain %v, guard %v", baseline, guard)
	}
}
