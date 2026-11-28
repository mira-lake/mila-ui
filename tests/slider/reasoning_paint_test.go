package slider_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
)

const reasoningFrameInterval = time.Second / 60

func ultrafastReasoningView(wholePaints *int) func(*ui.Context) {
	selected, levels := "xhigh", sampleReasoningLevels()
	return func(c *ui.Context) {
		ui.Column(c).FillWidth().DrawOver(func(*ui.Painter, ui.Rect) {
			// This static parent only paints again when the whole scene does.
			(*wholePaints)++
		}).Children(func() {
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label: "Effort", Speed: slider.ReasoningSpeedUltrafast,
			})
		})
	}
}

func TestReasoningSliderGradientBudget(t *testing.T) {
	wholePaints := 0
	view := ultrafastReasoningView(&wholePaints)
	record := ui.NewRecorder(view, ui.RecorderOptions{Width: 240, Height: 80})
	defer record.Close()
	peak, peakTails := 0, 0
	for i := range 60 {
		scene := record.Frame(time.Duration(i) * reasoningFrameInterval)
		peak = max(peak, len(scene.Stops))
		tails := 0
		for _, op := range scene.Ops {
			if op.Rect.H <= 3 && op.Gradient[2] > op.Gradient[0] && op.Color.A > 0 && op.Color2.A == 0 && !op.Paint.HasStops() {
				tails++
			}
		}
		peakTails = max(peakTails, tails)
	}
	if peakTails != 14 {
		t.Errorf("Ultrafast painted up to %d two-color comet tails, want 14", peakTails)
	}
	// Two three-color track gradients and three two-color radial glows.
	if peak > 12 {
		t.Errorf("Ultrafast at Ultra used up to %d gradient stops per paint, want at most 12", peak)
	}

	tt := ui.NewTester(view, 240, 80)
	before := wholePaints
	tt.Advance(240 * reasoningFrameInterval)
	if count := wholePaints - before; !tt.FramePending() || count != 0 {
		t.Errorf("240 animation frames: whole-window repaints=%d, pending=%t", count, tt.FramePending())
	}
}

func TestReasoningSliderGlowPhaseBeyondUnixNanos(t *testing.T) {
	var wholePaints int
	record := ui.NewRecorder(ultrafastReasoningView(&wholePaints), ui.RecorderOptions{Width: 240, Height: 80})
	defer record.Close()
	glowCenter := func(at time.Duration) float32 {
		t.Helper()
		for _, op := range record.Frame(at).Ops {
			if op.Gradient[2] == 42 && op.Rect.W == 84 {
				return op.Gradient[0]
			}
		}
		t.Fatal("missing radial glow")
		return 0
	}
	// The recorder starts in 2000. Advancing by whole six-second periods
	// must return to the same glow position even beyond UnixNano's range.
	start := glowCenter(0)
	const later = 270 * 365 * 24 * time.Hour
	if got := glowCenter(later); got != start || glowCenter(later+1500*time.Millisecond) <= start {
		t.Fatalf("glow did not repeat its cycle: start=%g, later=%g", start, got)
	}
}

func BenchmarkReasoningSliderUltrafastRepaint(b *testing.B) {
	wholePaints := 0
	tt := ui.NewTester(ultrafastReasoningView(&wholePaints), 240, 80)
	tt.Advance(30 * reasoningFrameInterval)
	before := wholePaints
	b.ReportAllocs()
	for b.Loop() {
		tt.Advance(reasoningFrameInterval)
	}
	b.ReportMetric(float64(wholePaints-before)*1000/float64(b.N), "full-paints/kframes")
}
