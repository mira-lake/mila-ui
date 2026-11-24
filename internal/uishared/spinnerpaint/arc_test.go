package spinnerpaint

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPaintArcRejectsInvalidGeometry(t *testing.T) {
	base := ui.Rect{X: 4, Y: 5, W: 20, H: 20}
	testPaint := func(t *testing.T, rect ui.Rect, head float64) {
		t.Helper()
		paint := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#333333")).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				if paint {
					PaintArc(p, rect, ui.Hex("#ffffff"), ui.Hex("#ff0000"), head)
				}
			})
		}, 32, 32)
		before := tt.Image()
		paint = true
		tt.Frame()
		if changed := !bytes.Equal(before.Pix, tt.Image().Pix); changed != (rect == base && head == 0) {
			t.Errorf("paint changed pixels = %t for rect %+v, head %v", changed, rect, head)
		}
	}
	t.Run("valid", func(t *testing.T) { testPaint(t, base, 0) })
	for _, tc := range []struct {
		name string
		rect ui.Rect
	}{
		{"zero width", ui.Rect{H: 20}},
		{"negative height", ui.Rect{W: 20, H: -1}},
		{"tiny", ui.Rect{W: 1, H: 1}},
		{"track fits but arc does not", ui.Rect{W: 3, H: 3}},
		{"overflowing bounds", ui.Rect{X: math.MaxFloat32, W: math.MaxFloat32, H: 20}},
	} {
		t.Run(tc.name, func(t *testing.T) { testPaint(t, tc.rect, 0) })
	}
	for _, tc := range []struct {
		name  string
		value float64
	}{
		{"NaN", math.NaN()},
		{"positive infinity", math.Inf(1)},
		{"negative infinity", math.Inf(-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testPaint(t, base, tc.value)
			bad := float32(tc.value)
			testPaint(t, ui.Rect{X: bad, Y: base.Y, W: base.W, H: base.H}, 0)
			testPaint(t, ui.Rect{X: base.X, Y: bad, W: base.W, H: base.H}, 0)
			testPaint(t, ui.Rect{X: base.X, Y: base.Y, W: bad, H: base.H}, 0)
			testPaint(t, ui.Rect{X: base.X, Y: base.Y, W: base.W, H: bad}, 0)
		})
	}
}
