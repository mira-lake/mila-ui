package gauge_test

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestGaugeThresholdBoundariesUseOriginalUnits(t *testing.T) {
	thresholds := []gauge.GaugeThreshold{
		{From: 90, Tone: gauge.GaugeDanger, Label: "Critical"},
		{From: 0, Tone: gauge.GaugeSuccess, Label: "Normal"},
		{From: 70, Tone: gauge.GaugeWarning, Label: "High"},
		{From: math.NaN(), Label: "Invalid"},
	}
	for _, tc := range []struct {
		value float64
		want  string
	}{{69.999, "Normal"}, {70, "High"}, {89.99, "High"}, {90, "Critical"}} {
		h := testkit.New(t, func() {
			gauge.Gauge(tc.value, gauge.Options{
				Label:      prop.Str("Reading"),
				Thresholds: constThresholds(thresholds),
			})
		}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
		fact := h.MustAccessByRole(ui.RoleMeter, "Reading")
		label := fact.Value[strings.LastIndex(fact.Value, " · ")+len(" · "):]
		if label != tc.want {
			t.Fatalf("threshold at %g: got %q, want %q", tc.value, label, tc.want)
		}
	}
}
