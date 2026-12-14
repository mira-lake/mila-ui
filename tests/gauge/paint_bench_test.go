package gauge_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/gauge"
)

// BenchmarkGaugePaint measures pure-paint animation frames in software mode.
func BenchmarkGaugePaint(b *testing.B) {
	for _, compact := range []bool{false, true} {
		b.Run(fmt.Sprintf("compact=%t", compact), func(b *testing.B) {
			val := ui.NewSignal(67.0)
			thresholds := []gauge.GaugeThreshold{
				{From: 0, Label: "Available", Tone: gauge.GaugeSuccess},
				{From: 70, Label: "Nearly full", Tone: gauge.GaugeWarning},
				{From: 90, Label: "Critical", Tone: gauge.GaugeDanger},
			}
			tt := ui.NewTester(func() {
				gauge.Gauge(val, gauge.Options{
					Compact:    compact,
					Decimals:   1,
					Thresholds: func() []gauge.GaugeThreshold { return thresholds },
				})
			}, 240, 240)
			defer tt.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				if i%2 == 0 {
					val.Set(92)
				} else {
					val.Set(34)
				}
				tt.Advance(16 * time.Millisecond)
			}
		})
	}
}
