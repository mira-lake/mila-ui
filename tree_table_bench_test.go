package mila_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func benchmarkTreeRows(n int) []mila.TreeTableRow {
	children := make([]mila.TreeTableRow, n)
	for i := range children {
		children[i] = mila.TreeTableRow{ID: fmt.Sprintf("row-%04d", i), Label: fmt.Sprintf("Resource %04d", i)}
	}
	return []mila.TreeTableRow{{ID: "root", Label: "Resources", Children: children}}
}
func BenchmarkTreeTableRebuild(b *testing.B) {
	for _, n := range []int{300, 3000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			model, err := mila.NewTreeTableState(benchmarkTreeRows(n))
			if err != nil {
				b.Fatal(err)
			}
			model.SetExpanded("root", true)
			theme := mila.Theme(false)
			columns := []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "value", Title: "Value", Width: 100}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme)
				mila.TreeTable(c, model, columns, nil, mila.TreeTableOptions{Label: "Resources", ReduceMotion: true}).Fill()
			}, 800, 480)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
