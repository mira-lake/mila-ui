package disclosure

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMeasurePreviewAndFadeOverlay(t *testing.T) {
	ui.TakeTurn(t)
	var metrics PreviewMetrics
	var painted bool

	tt := ui.NewTester(func() {
		c := ui.Current()
		metrics = MeasurePreview(c, "Line one\n\n\nLine four\nLine five", s.FontSize(14), 240, 3)
		box := ui.Box().Style(s.Width(200), s.Height(80))
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			PaintFadeOverlay(p, r, s.RGB(20, 20, 20), 0.85, 24)
			painted = true
		})
	}, 320, 200)
	defer tt.Close()
	tt.Frame()

	if !metrics.Primed || !metrics.Overflow || !metrics.Trimmed {
		t.Fatalf("unexpected preview metrics: %+v", metrics)
	}
	if metrics.PreviewHeight <= 0 || metrics.PreviewHeight >= metrics.FullHeight || metrics.FadeHeight <= 0 {
		t.Fatalf("invalid heights in metrics: %+v", metrics)
	}
	if !painted {
		t.Fatal("PaintFadeOverlay draw callback did not run")
	}
}
