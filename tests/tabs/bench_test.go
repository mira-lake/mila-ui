package tabs_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkTabsWarmFrame(b *testing.B) {
	b.Run("24", func(b *testing.B) {
		const n = 24
		selected := "tab-00"
		items := make([]tabs.Item, n)
		for i := range n {
			id := fmt.Sprintf("tab-%02d", i)
			label := fmt.Sprintf("Document %02d", i+1)
			items[i] = tabs.Item{
				ID:       id,
				Label:    label,
				Closable: true,
			}
		}
		app := theme.NewAppearance(theme.AppearanceOptions{})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			for i := range items {
				body := items[i].Label
				items[i].Content = func() { ui.Text(c, body) }
			}
			tabs.Tabs(c.Key("bench-tabs"), &selected, items, tabs.Options{
				ReduceMotion: true,
			})
		}, 900, 260)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
