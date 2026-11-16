package gauge_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/gauge"
)

// BenchmarkGaugeSettledBuildPaint measures forced builds and software painting,
// not idle scheduling, capture, paint-only animation, or native/GPU frame latency.
func BenchmarkGaugeSettledBuildPaint(b *testing.B) {
	for _, compact := range []bool{false, true} {
		b.Run(fmt.Sprintf("compact=%t", compact), func(b *testing.B) {
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				gauge.Gauge(c, gauge.GaugeOptions{
					Value: 67, Compact: compact, Decimals: 1, ReduceMotion: true,
					Thresholds: []gauge.GaugeThreshold{
						{From: 0, Label: "Available", Tone: gauge.GaugeSuccess},
						{From: 70, Label: "Nearly full", Tone: gauge.GaugeWarning},
						{From: 90, Label: "Critical", Tone: gauge.GaugeDanger},
					},
				})
			}, 240, 240)
			tt.Frame()
			before := builds
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Frame()
			}
			b.StopTimer()
			if builds != before+b.N {
				b.Fatalf("forced build/paint benchmark rebuilt %d times, want %d", builds-before, b.N)
			}
		})
	}
}
