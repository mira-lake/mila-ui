package list_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
)

// BenchmarkCollapsedWindowFrame includes warm rebuild, layout and software
// paint of five rows and the expansion control. Input data creation is untimed.
func BenchmarkCollapsedWindowFrame(b *testing.B) {
	for _, n := range []int{100, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			items := make([]list.Item, n)
			for i := range items {
				items[i] = list.Item{ID: fmt.Sprint(i), Title: "Record", Context: "Documents"}
			}
			var state list.State
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				list.List(c, &state, items, list.Options{
					Limit: 5, SelectedID: "0", OnExpandedChange: func(bool) {},
				}).Width(300)
			}, 320, 180)
			before := builds
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
			b.StopTimer()
			if builds-before < b.N || tt.Image().Bounds().Dy() != 180 {
				b.Fatal("benchmark did not rebuild and paint")
			}
		})
	}
}
