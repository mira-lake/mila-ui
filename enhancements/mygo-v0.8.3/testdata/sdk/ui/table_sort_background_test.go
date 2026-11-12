package ui

import "testing"

func TestTableSortColumnBackground(t *testing.T) {
	sort := SortOrder{Column: "name"}
	selected := Selection[int]{}
	selected.Add(1)
	base, active := RGB(20, 20, 20), RGB(32, 32, 32)
	state := ListState{Sort: &sort, Selection: &selected, RowBackground: base, SortColumnBackground: active}
	headers := map[int]*node{}
	cells := map[[2]int]*node{}
	state.HeaderCell = func(e Element, col int) { headers[col] = e.node() }
	tt := coreNewTester(func(c *context) {
		coreTable(c, &state, []TableColumn{{ID: "name", Title: "Name", Width: 150, Sortable: true}, {ID: "score", Title: "Score", Width: 150, Sortable: true}}, 2, func(row, col int) {
			cells[[2]int{row, col}] = c.parent
			coreText(c, "value")
		}).Fill()
	}, 300, 200)
	check := func(primary int) {
		t.Helper()
		for col := range 2 {
			want := Transparent
			if col == primary {
				want = active
			}
			if headers[col].bg != want || cells[[2]int{0, col}].bg != want {
				t.Fatalf("column %d: header=%v body=%v want=%v", col, headers[col].bg, cells[[2]int{0, col}].bg, want)
			}
			if cells[[2]int{1, col}].bg != Transparent {
				t.Fatal("sort fill overrides selected row")
			}
		}
	}
	check(0)
	sort.Column = "score"
	tt.Frame()
	check(1)
	sort.Descending = true
	tt.Frame()
	check(1)
	// The same column ID remains highlighted when native columns move.
	state.Columns.Order = []string{"score", "name"}
	tt.Frame()
	check(1)
	if cells[[2]int{0, 1}].Bounds().X >= cells[[2]int{0, 0}].Bounds().X {
		t.Fatal("native column movement did not occur")
	}
	sort = SortOrder{}
	tt.Frame()
	check(-1)
}
