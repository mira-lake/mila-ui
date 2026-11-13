package gauge_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"math"
	"strings"
	"testing"
)

func TestGaugeThresholdBoundariesUseOriginalUnits(t *testing.T) {
	o := gauge.GaugeOptions{Thresholds: []gauge.GaugeThreshold{{From: 90, Tone: gauge.GaugeDanger, Label: "Critical"}, {From: 0, Tone: gauge.GaugeSuccess, Label: "Normal"}, {From: 70, Tone: gauge.GaugeWarning, Label: "High"}, {From: math.NaN(), Label: "Invalid"}}}
	for _, tc := range []struct {
		value float64
		want  string
	}{{69.999, "Normal"}, {70, "High"}, {89.99, "High"}, {90, "Critical"}} {
		o.Value, o.Label, o.ReduceMotion = tc.value, "Reading", true
		tt := ui.NewTester(func(c *ui.Context) { gauge.Gauge(c, o) }, 240, 240)
		fact, ok := tt.AccessByRole(ui.RoleMeter, "Reading")
		if !ok {
			t.Fatal("missing meter")
		}
		label := fact.Value[strings.LastIndex(fact.Value, " · ")+len(" · "):]
		if label != tc.want {
			t.Fatalf("threshold at %g: %s", tc.value, label)
		}
	}
}
