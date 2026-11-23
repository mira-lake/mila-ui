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

func TestTableSelectedRowColorsKeepNativeSelection(t *testing.T) {
	cursor := 0
	fill, ink := RGB(220, 230, 240), RGB(20, 30, 40)
	s := OutlineState[string]{List: ListState{Selected: &cursor, SelectedBackground: fill, SelectedText: ink}}
	var row *node
	var theme *Theme
	tt := coreNewTester(func(c *context) {
		theme = c.theme
		coreOutlineTable(c, &s, []TableColumn{{ID: "name", Title: "Name"}}, []string{"parent"}, func(id string) []string {
			if id == "parent" {
				return []string{"child"}
			}
			return nil
		}, func(id string, col int) {
			for n := c.parent; n != nil; n = n.parent {
				if n.listRow {
					row = n
					break
				}
			}
			coreText(c, id)
		}).Fill()
	}, 300, 200)
	if row.bg != fill || row.ts.color != ink || row.checked != 2 || arrowColor(theme, row) != ink {
		t.Fatal("row color override changed selection or lost arrow contrast")
	}
	s.List.SelectedBackground, s.List.SelectedText = Transparent, Transparent
	tt.Frame()
	if row.bg != theme.Accent || row.ts.color != theme.AccentText {
		t.Fatal("clearing colors did not restore native selection")
	}
}

func TestTableRowClickKeepsNativeControlsAndEnter(t *testing.T) {
	cursor, actions, submits := -1, 0, 0
	var clicks []int
	s := ListState{Selected: &cursor, OnRowClick: func(row int) { clicks = append(clicks, row) }}
	tt := NewTester(func(c *Context) {
		Table(c, &s, []TableColumn{{Title: "Name"}}, 2, func(row, col int) {
			Textf(c, "row %d", row)
			if row == 0 {
				Button(c, "Object action").OnClick(func() { actions++ })
			}
		}).Fill().OnSubmit(func() { submits++ })
	}, 400, 200)
	if err := tt.Click("row 0"); err != nil {
		t.Fatal(err)
	}
	if cursor != 0 || len(clicks) != 1 || clicks[0] != 0 {
		t.Fatal("row click lost native cursor or action")
	}
	tt.Key(0, KeyEnter)
	if submits != 1 || len(clicks) != 1 {
		t.Fatal("Enter became a pointer action")
	}
	if err := tt.Click("Object action"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || len(clicks) != 1 {
		t.Fatal("descendant button also invoked row action")
	}
	r, _ := tt.Find("row 0")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if len(clicks) != 3 || submits != 1 {
		t.Fatal("double click added a third submit action")
	}
	tt.ClickAtWith(Cmd, r.X+r.W/2, r.Y+r.H/2)
	if len(clicks) != 3 {
		t.Fatal("modified selection click activated the row")
	}
}
