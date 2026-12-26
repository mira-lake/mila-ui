package meter_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMeterSystemReduceMotionAcrossConsumers(t *testing.T) {
	t.Run("UsageMeter hover and headline", func(t *testing.T) {
		o := usageMotionOptions()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				meter.UsageMeter(6.0, 10.0, o)
			})
		}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()
		legend, ok := h.Find("Documents, 4.0 GB")
		if !ok {
			t.Fatal("missing legend item")
		}
		h.MoveTo(ui.Point{X: legend.X + legend.W/2, Y: legend.Y + legend.H/2})
		if testkit.HasPendingWork(h.Tester) {
			t.Fatal("UsageMeter scheduled highlight/headline animation frames under system ReduceMotion")
		}
		if !h.HasText("Documents · 占额度 40.0%") {
			t.Fatalf("hover headline did not update immediately: %v", h.Texts())
		}
	})

}
func TestReadingRowNonFiniteWidthsFallback(t *testing.T) {
	badWidths := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -20}
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarRegular, meter.CapacityBarCompact} {
		for _, bad := range badWidths {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420)).Children(func() {
					meter.ReadingRow(42.0, 100.0, meter.ReadingRowOptions{
						Label:      prop.Str("Tokens"),
						ValueText:  prop.Str("42 / 100"),
						LabelWidth: bad,
						ValueWidth: bad,
						Bar:        meter.CapacityBarOptions{Size: size},
					})
				})
			}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			_ = h.Image()
			lbl, okL := h.Find("Tokens")
			val, okV := h.Find("42 / 100")
			if !okL || !okV {
				t.Fatalf("size=%v width=%v missing texts: %v", size, bad, h.Texts())
			}
			if math.IsNaN(float64(lbl.W)) || math.IsInf(float64(lbl.W), 0) || lbl.W <= 0 ||
				math.IsNaN(float64(val.W)) || math.IsInf(float64(val.W), 0) || val.W <= 0 ||
				val.X+val.W > 421 {
				t.Fatalf("size=%v width=%v corrupted ReadingRow layout: lbl=%+v val=%+v", size, bad, lbl, val)
			}
		}
	}
}
