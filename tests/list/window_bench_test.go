package list_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestLargeInputBuildsOnlyViewportRows(t *testing.T) {
	items := make([]list.Item, 100_000)
	rowBuilds := 0
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i), Trailing: func(*ui.Context) { rowBuilds++ }}
	}
	var state list.State
	expanded := false
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Limit: 5, Expanded: expanded}).Width(300).Height(112)
	}, 320, 120)
	if rowBuilds < 1 || rowBuilds > 5 {
		t.Fatalf("collapsed window built %d rows", rowBuilds)
	}
	expanded = true
	rowBuilds = 0
	state.Reveal(items[len(items)-1].ID)
	tt.Frame()
	target, ok := tt.AccessByRole(ui.RoleListItem, items[len(items)-1].Title)
	if !ok || target.Offscreen || rowBuilds > 32 {
		t.Fatalf("bounded reveal: target found=%t offscreen=%t row builds=%d", ok, target.Offscreen, rowBuilds)
	}
	t.Logf("expanded reveal built %d rows across all passes", rowBuilds)
}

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
