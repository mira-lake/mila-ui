package hold

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPaintFillClipsProgress(t *testing.T) {
	bg := ui.Color{A: 255}
	fill := ui.Color{R: 255, A: 255}
	edge := ui.Color{G: 255, A: 255}
	bounds := ui.Rect{X: 10, Y: 10, W: 100, H: 30}
	var fraction float32
	var showEdge, feathered bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(bg).Draw(func(p *ui.Painter, _ ui.Rect) {
			PaintFill(p, bounds, 6, fraction, fill, edge, ui.Transparent, showEdge, feathered)
		})
	}, 120, 50)
	pixel := func(x, y int, want ui.Color) {
		t.Helper()
		if got := tt.Image().RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
			t.Errorf("fraction %v, edge=%t, feathered=%t: pixel (%d,%d) = %v, want %v", fraction, showEdge, feathered, x, y, got, want)
		}
	}
	fraction = -1
	tt.Frame()
	pixel(15, 25, bg)
	fraction = 0.5
	for _, feathered = range []bool{false, true} {
		for _, showEdge = range []bool{false, true} {
			tt.Frame()
			pixel(15, 25, fill)
			pixel(75, 25, bg)
			pixel(10, 10, bg)
			if showEdge {
				pixel(59, 25, edge)
			}
		}
	}
	fraction, showEdge = 2, false
	tt.Frame()
	pixel(105, 25, fill)
	bounds.W = 0
	tt.Frame()
	pixel(15, 25, bg)
}
