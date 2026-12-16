package hold

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestPaintFillClipsProgress(t *testing.T) {
	ui.TakeTurn(t)
	bg := s.RGB(0, 0, 0)
	fill := s.RGB(255, 0, 0)
	edge := s.RGB(0, 255, 0)
	border := s.RGB(0, 0, 255)
	bounds := ui.Rect{X: 10, Y: 10, W: 100, H: 30}
	var box ui.Element
	var fraction float32
	var showEdge, feathered, withBorder bool

	tt := ui.NewTester(func() {
		box = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
			if withBorder {
				PaintProgress(p, bounds, 6, fraction, paintOptions{
					Fill:      fill,
					Edge:      edge,
					Border:    border,
					ShowEdge:  showEdge,
					Feathered: feathered,
				})
				return
			}
			PaintFill(p, bounds, 6, fraction, fill, edge, s.Transparent, showEdge, feathered)
		})
	}, 120, 50)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	pixel := func(x, y int, want s.Color) {
		t.Helper()
		if got := tt.Image().RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
			t.Errorf("fraction %v, edge=%t, feathered=%t, border=%t: pixel (%d,%d) = %v, want %v",
				fraction, showEdge, feathered, withBorder, x, y, got, want)
		}
	}
	redraw := func() {
		box.Repaint()
		tt.Frame()
	}

	fraction = -1
	redraw()
	pixel(15, 25, bg)

	fraction = 0.5
	for _, feathered = range []bool{false, true} {
		for _, showEdge = range []bool{false, true} {
			redraw()
			pixel(15, 25, fill)
			pixel(75, 25, bg)
			pixel(10, 10, bg)
			if showEdge {
				pixel(59, 25, edge)
			}
		}
	}

	// PaintProgress draws perimeter border with p.Border(bounds, border, width, radius).
	withBorder, showEdge, feathered = true, true, true
	redraw()
	pixel(50, 10, border)
	pixel(50, 39, border)
	pixel(59, 25, edge)

	withBorder, fraction, showEdge = false, 2, false
	redraw()
	pixel(105, 25, fill)

	bounds.W = 0
	redraw()
	pixel(15, 25, bg)
}

func TestPaintFillReduceMotionDisablesFeather(t *testing.T) {
	ui.TakeTurn(t)
	bg := s.RGB(0, 0, 0)
	fill := s.RGB(255, 0, 0)
	bounds := ui.Rect{X: 10, Y: 10, W: 100, H: 30}

	tt := ui.NewTesterWith(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
			PaintFill(p, bounds, 0, 0.5, fill, s.Transparent, s.Transparent, false, true)
		})
	}, 120, 50, ui.TesterOptions{
		Preferences:  ui.Preferences{ReduceMotion: true},
		ReduceMotion: true,
	})
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	img := tt.Image()
	// Crisp hard step at x = 60 (10 + 0.5*100) with no feathered tail into x = 62.
	if got := img.RGBAAt(58, 25); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("inside fill pixel = %v, want solid red", got)
	}
	if got := img.RGBAAt(62, 25); got != (color.RGBA{A: 255}) {
		t.Fatalf("past hard step under ReduceMotion = %v, want solid black", got)
	}
}
