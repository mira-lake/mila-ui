package colorpicker

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFrozenSwatchRows(t *testing.T) {
	panel := ui.Rect{Y: 66, H: 482}
	grid := ui.Rect{Y: 352, H: 4346}
	for _, scroll := range []float32{0, 301, 313, 314, 315, 319, 320, 4161} {
		first, end := frozenSwatchRows(grid, panel, scroll)
		for row := range 128 {
			y := grid.Y + float32(row)*(swatchSize+swatchGap) - scroll
			visible := y < panel.Y+panel.H && y+swatchSize > panel.Y
			if visible != (row >= first && row < end) {
				t.Errorf("scroll %v: row %d visible=%v, painted range [%d, %d)", scroll, row, visible, first, end)
				break
			}
		}
	}
}
