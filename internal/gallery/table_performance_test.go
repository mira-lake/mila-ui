package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// These probes measure warm forced software frames, not browser input latency.
func BenchmarkTableFrame(b *testing.B) {
	for _, managed := range []bool{false, true} {
		name := "plain"
		if managed {
			name = "columns"
		}
		b.Run(name, func(b *testing.B) {
			d := newTableDemo()
			d.Managed = managed
			d.Hidden = map[string]bool{}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Children(func() { renderTable(c, d, false) })
			}, 1000, 500)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkTableColumnsDetail(b *testing.B) {
	for _, scenario := range []string{"plain", "columns", "columns-menu", "columns-collapsed"} {
		b.Run(scenario, func(b *testing.B) {
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			route := "table-columns"
			page := 460
			if scenario == "plain" {
				route = "table-sortable"
				page = 388
			}
			s.RestoreBrowserLocation("#components/" + route)
			if scenario == "columns-collapsed" {
				*s.documentStateFor(page).collapsed("usage") = true
			}
			tt := ui.NewTester(s.View, 1280, 900)
			if scenario == "columns-menu" {
				s.Tables.columnsDemo(false, false).ColumnsOpen = true
				tt.Frame()
			}
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
