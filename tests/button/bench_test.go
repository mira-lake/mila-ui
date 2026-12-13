package button_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func BenchmarkPrimaryButtonsFrame(b *testing.B) {
	b.Run("32", func(b *testing.B) {
		const n = 32
		labels := make([]string, n)
		for i := range n {
			labels[i] = fmt.Sprintf("Action %02d", i+1)
		}
		tt := testkit.New(b, func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Padding(12), s.Gap(8)).Children(func() {
				for i := range n {
					button.Button(labels[i], button.Options{
						Style: button.Style{
							Variant: button.Primary,
						},
					})
				}
			})
		}, testkit.WithSize(800, 320), testkit.WithReduceMotion(true))
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
