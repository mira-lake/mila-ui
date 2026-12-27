package modelpicker_test

import (
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

const reasoningFrameInterval = time.Second / 60

func ultrafastReasoningView(wholePaints *int) func() {
	selected := ui.NewSignal("xhigh")
	levels := sampleReasoningLevels()
	return func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// This static sibling only paints again when the whole scene does.
			ui.Box().Style(s.Width(1), s.Height(1)).Draw(func(*ui.Painter, ui.Rect) {
				(*wholePaints)++
			})
			modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("Effort"),
				Speed: func() modelpicker.Speed { return modelpicker.SpeedUltrafast },
			})
		})
	}
}

func TestReasoningSliderGradientBudget(t *testing.T) {
	ui.TakeTurn(t)
	wholePaints := 0
	view := ultrafastReasoningView(&wholePaints)
	record := ui.NewRecorder(view, ui.RecorderOptions{Width: 240, Height: 80})
	defer record.Close()
	peak, peakTails := 0, 0
	for i := range 60 {
		scene := record.Frame(time.Duration(i)*reasoningFrameInterval, nil)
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

	wholePaints = 0
	h := testkit.New(t, ultrafastReasoningView(&wholePaints), testkit.WithSize(240, 80))
	before := wholePaints
	h.Advance(240 * reasoningFrameInterval)
	if count := wholePaints - before; !h.MotionPending() || count != 0 {
		t.Errorf("240 animation frames: whole-window repaints=%d, pending=%t", count, h.MotionPending())
	}
}

func TestReasoningSliderGlowPhaseBeyondUnixNanos(t *testing.T) {
	ui.TakeTurn(t)
	var wholePaints int
	record := ui.NewRecorder(ultrafastReasoningView(&wholePaints), ui.RecorderOptions{Width: 240, Height: 80})
	defer record.Close()
	glowCenter := func(at time.Duration) float32 {
		t.Helper()
		for _, op := range record.Frame(at, nil).Ops {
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
	h := testkit.New(b, ultrafastReasoningView(&wholePaints), testkit.WithSize(240, 80))
	h.Advance(30 * reasoningFrameInterval)
	before := wholePaints
	b.ReportAllocs()
	for b.Loop() {
		h.Advance(reasoningFrameInterval)
	}
	b.ReportMetric(float64(wholePaints-before)*1000/float64(b.N), "full-paints/kframes")
}

func makeManyReasoningLevels(count int) []modelpicker.Level {
	levels := make([]modelpicker.Level, count)
	for i := range count {
		id := "s" + strconv.Itoa(i)
		levels[i] = modelpicker.Level{
			ID:         id,
			Label:      "Stop " + strconv.Itoa(i),
			ShortLabel: id,
		}
	}
	return levels
}

func TestReasoningSlidersLargeStopCountRepaintAndLabels(t *testing.T) {
	measureRepaintAllocs := func(t *testing.T, kind string, count int) float64 {
		t.Helper()
		levels := makeManyReasoningLevels(count)
		selected := ui.NewSignal(levels[count-1].ID)
		wholePaints := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Width(1), s.Height(1)).Draw(func(*ui.Painter, ui.Rect) {
					wholePaints++
				})
				if kind == "basic" {
					modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
						Label: prop.Str("Effort"),
					})
				} else {
					modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
						Label: prop.Str("Effort"),
						Speed: func() modelpicker.Speed { return modelpicker.SpeedFast },
					})
				}
			})
		}, testkit.WithSize(320, 100))
		// Warm initial layout, label scratch, and tick scratch buffers.
		h.Frame()
		h.Frame()
		h.Advance(30 * reasoningFrameInterval)
		if count <= 9 {
			for _, lvl := range levels {
				if _, ok := h.AccessByRole(ui.RoleButton, lvl.Label); !ok {
					t.Fatalf("%s/%d: missing stop button %q", kind, count, lvl.Label)
				}
			}
		} else if !h.HasText(strconv.Itoa(count) + " / " + strconv.Itoa(count)) {
			t.Fatalf("%s/%d: expected compact readout %d / %d, texts=%q", kind, count, count, count, h.Texts())
		}
		before := wholePaints
		// Advance also pumps a final tester frame. Ambient redraws are timer
		// paced, so some advances do not paint. Warm and sample the same step
		// across many timer cycles before AllocsPerRun truncates the mean.
		step := func() { h.Advance(reasoningFrameInterval) }
		for range 64 {
			step()
		}
		allocs := testing.AllocsPerRun(512, step)
		if wholePaints != before {
			t.Fatalf("%s/%d: steady-state animation caused %d whole-window repaints", kind, count, wholePaints-before)
		}
		return allocs
	}

	for _, kind := range []string{"capsule", "basic"} {
		base4 := measureRepaintAllocs(t, kind, 4)
		for _, count := range []int{9, 17, 100} {
			t.Run(kind+"/"+strconv.Itoa(count), func(t *testing.T) {
				got := measureRepaintAllocs(t, kind, count)
				if got > base4 {
					t.Fatalf("%s/%d steady-state repaint allocs = %.2f > 4-stop baseline %.2f", kind, count, got, base4)
				}
			})
		}
	}
}
