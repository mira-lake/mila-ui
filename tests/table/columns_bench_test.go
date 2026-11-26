package table_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

var projectedColumns []ui.TableColumn

func BenchmarkColumnLayoutProject(b *testing.B) {
	for _, count := range []int{6, 32, 128} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			catalog := make([]ui.TableColumn, count)
			for i := range catalog {
				catalog[i] = ui.TableColumn{ID: fmt.Sprint(i), Title: fmt.Sprint("Field ", i), Width: 100}
			}
			var state table.ColumnLayout
			var layout ui.TableLayout
			hidden := map[string]bool{"2": true}
			state.Project(&layout, catalog, hidden)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				projectedColumns = state.Project(&layout, catalog, hidden)
			}
		})
	}
}

func BenchmarkColumnLayoutOrder(b *testing.B) {
	for _, count := range []int{6, 128, 512, 2048} {
		catalog := make([]ui.TableColumn, count)
		for i := range catalog {
			catalog[i] = ui.TableColumn{ID: fmt.Sprintf("field-%04d", i)}
		}
		for _, mode := range []string{"Stable", "Swap"} {
			b.Run(fmt.Sprintf("%d/%s", count, mode), func(b *testing.B) {
				var state table.ColumnLayout
				var layout ui.TableLayout
				state.Project(&layout, catalog, nil)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if mode == "Swap" {
						layout.Order[0], layout.Order[1] = layout.Order[1], layout.Order[0]
					}
					projectedColumns = state.Project(&layout, catalog, nil)
				}
			})
		}
	}
}
