package tabs_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkTabsWarmFrame(b *testing.B) {
	b.Run("24", func(b *testing.B) {
		const n = 24
		selected := ui.NewSignal("tab-00")
		items := make([]tabs.Item, n)
		for i := range n {
			id := fmt.Sprintf("tab-%02d", i)
			label := fmt.Sprintf("Document %02d", i+1)
			body := label
			items[i] = tabs.Item{
				ID:       id,
				Label:    label,
				Closable: true,
				Content:  func() { ui.Text(body) },
			}
		}
		mode := ui.NewSignal(theme.AppearanceLight)
		tt := ui.NewTester(func() {
			theme.Adopt(mode)
			motion.Adopt(motion.Policy{ReduceMotion: true})
			tabs.Tabs(selected, items, tabs.Options{})
		}, 900, 260)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
