package menu_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkDropdownMenuClosedVsOpen(b *testing.B) {
	b.Run("20", func(b *testing.B) {
		const n = 20
		items := make([]menu.Entry, n)
		for i := range n {
			items[i] = menu.Entry{
				ID:          fmt.Sprintf("action-%02d", i),
				Label:       fmt.Sprintf("Command %02d", i+1),
				Description: fmt.Sprintf("Execute command %02d", i+1),
			}
		}
		groups := []menu.MenuGroup{
			{ID: "primary", Label: "Primary", Items: items[:10]},
			{ID: "secondary", Label: "Secondary", Items: items[10:]},
		}
		for _, tc := range []struct {
			name string
			open bool
		}{
			{name: "closed", open: false},
			{name: "open", open: true},
		} {
			b.Run(tc.name, func(b *testing.B) {
				open := tc.open
				app := theme.NewAppearance(theme.AppearanceOptions{})
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Column(c).Fill().Padding(20).Children(func() {
						menu.DropdownMenu(c.Key("bench-menu"), &open, groups, menu.Options{
							Label:        "Actions",
							ReduceMotion: true,
							OnAction:     func(string) {},
						})
					})
				}, 560, 520)
				tt.Frame()
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					tt.Frame()
				}
			})
		}
	})
}
