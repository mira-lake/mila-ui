package treetable_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
	"testing"
)

func benchmarkTreeRows(n int) []treetable.TreeTableRow {
	children := make([]treetable.TreeTableRow, n)
	for i := range children {
		children[i] = treetable.TreeTableRow{ID: fmt.Sprintf("row-%04d", i), Label: fmt.Sprintf("Resource %04d", i)}
	}
	return []treetable.TreeTableRow{{ID: "root", Label: "Resources", Children: children}}
}
func BenchmarkTreeTableRebuild(b *testing.B) {
	for _, n := range []int{300, 3000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			model, err := treetable.NewTreeTableState(benchmarkTreeRows(n))
			if err != nil {
				b.Fatal(err)
			}
			model.SetExpanded("root", true)
			theme := themeui.Theme(false)
			columns := []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "value", Title: "Value", Width: 100}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme)
				treetable.TreeTable(c, model, columns, nil, treetable.TreeTableOptions{Label: "Resources", ReduceMotion: true}).Fill()
			}, 800, 480)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
