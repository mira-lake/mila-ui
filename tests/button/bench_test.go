package button_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkPrimaryButtonsFrame(b *testing.B) {
	b.Run("32", func(b *testing.B) {
		const n = 32
		labels := make([]string, n)
		keys := make([]string, n)
		for i := range n {
			labels[i] = fmt.Sprintf("Action %02d", i+1)
			keys[i] = fmt.Sprintf("btn-%02d", i)
		}
		app := theme.NewAppearance(theme.AppearanceOptions{})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Row(c).FillWidth().Wrap().Padding(12).Gap(8).Children(func() {
				for i := range n {
					c.Key(keys[i])
					button.Button(c, labels[i], button.Options{
						Style: button.Style{
							Variant:      button.Primary,
							ReduceMotion: true,
						},
					})
				}
			})
		}, 800, 320)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
