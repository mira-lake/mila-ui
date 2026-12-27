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
	bounds := ui.Rect{X: 10, Y: 10, W: 100, H: 30}
	var box ui.Element
	var fraction float32
	var showEdge, feathered bool

	tt := ui.NewTester(func() {
		box = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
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
			t.Errorf("fraction %v, edge=%t, feathered=%t: pixel (%d,%d) = %v, want %v",
				fraction, showEdge, feathered, x, y, got, want)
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

	fraction, showEdge = 2, false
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

func BenchmarkHoldFill(b *testing.B) {
	ui.TakeTurn(b)
	var box ui.Element
	var cache FillCache
	var fraction float32
	tt := ui.NewTester(func() {
		box = ui.Box().Style(s.Size(120, 40)).Draw(func(p *ui.Painter, r ui.Rect) {
			PaintFill(p, r, 6, fraction, s.RGB(255, 0, 0), s.Transparent, s.Transparent, true, true, &cache)
		})
	}, 120, 40)
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		fraction += 0.01
		if fraction >= 1 {
			fraction = 0.01
		}
		box.Repaint()
		tt.Frame()
	}
}

func TestFeatherStopsReuse(t *testing.T) {
	var cache FillCache
	fill := s.RGB(255, 0, 0)
	cache.featherStops(0.1, fill)
	if got := testing.AllocsPerRun(50, func() { cache.featherStops(0.1, fill) }); got != 0 {
		t.Errorf("stable stops allocated %v times", got)
	}
	fill = s.RGB(0, 255, 0)
	if got := cache.featherStops(0.2, fill)[0]; got.Color != fill || got.At != 0.8 {
		t.Fatalf("stale first stop: %v", got)
	}
}

func TestTwoToneEdgeKeepsOrderAtStart(t *testing.T) {
	ui.TakeTurn(t)
	var width float32
	var box ui.Element
	tt := ui.NewTester(func() {
		box = ui.Box().Style(s.Size(100, 20), s.Background(s.RGB(0, 0, 0))).Draw(func(p *ui.Painter, r ui.Rect) {
			PaintFill(p, r, 0, width/100, s.Transparent, s.RGB(255, 0, 0), s.RGB(0, 255, 0), true, false)
		})
	}, 100, 20)
	defer tt.Close()
	for _, width = range []float32{1.9, 2, 2.1, 4} {
		box.Repaint()
		tt.Frame()
		img := tt.Image()
		if got := img.RGBAAt(2, 10); width <= 2.1 && got.G > 0 {
			t.Errorf("width=%g secondary edge ahead of progress: %v", width, got)
		}
		if width == 4 && (img.RGBAAt(0, 10).G != 255 || img.RGBAAt(3, 10).R != 255) {
			t.Error("expected secondary edge behind primary")
		}
	}
	internaltest.AssertClean(t, tt)
}
