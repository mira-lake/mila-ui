package table_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableHostRowsColumnsAndCellState(t *testing.T) {
	rows := []string{"a", "b", "c"}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 160, Sortable: true},
		{ID: "note", Title: "Note", Width: 140, Sortable: true},
	}
	var selected ui.Selection[string]
	var sort ui.SortOrder
	cursor := -1
	state := ui.ListState{
		Key: func(i int) any { return rows[i] }, Label: func(i int) string { return "Row " + rows[i] },
		Selected: &cursor, Selection: &selected, Sort: &sort, KeepOffset: true,
		Columns: ui.TableLayout{Order: []string{"note", "name"}, Widths: map[string]float32{"name": 190}},
	}
	var handle ui.Handle
	headerAction := ""
	headerCalls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		headerCalls = map[string]int{}
		state.HeaderCell = func(header ui.Element, col int) {
			if !header.Valid() {
				t.Fatal("header callback received an expired element")
			}
			id := columns[col].ID
			headerCalls[id] = col
			ui.Button(c, "Header action "+id).OnClick(func() { headerAction = id })
		}
		table.Table(c, &state, columns, len(rows), func(row, col int) {
			id := rows[row] + "/" + columns[col].ID
			box := ui.Column(c)
			checked := ui.Local(box, "checked", func() bool { return false })
			box.Children(func() {
				ui.Text(c, id)
				ui.Checkbox(c, checked, "Check "+id)
			})
		}, table.Options{Label: "Records", ReduceMotion: true}).Height(260).Bind(&handle)
		state.HeaderCell = nil
	}, 640, 360)
	if a, ok := tt.AccessByRole(ui.RoleTable, "Records"); !ok || a.Bounds.H != 260 || !a.Multiselectable {
		t.Fatalf("returned element lost native table configuration: %+v, present=%v", a, ok)
	}
	if err := tt.Click("b/name"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Check b/note"); err != nil {
		t.Fatal(err)
	}
	if cursor != 1 || selected.Len() != 1 || !selected.Has("b") {
		t.Fatalf("cell action changed native selection: cursor=%d selection=%v", cursor, selected)
	}
	// Replace and reorder both caller slices. Retained state follows row and
	// column IDs, while callbacks still receive indexes into the supplied slices.
	rows = []string{"c", "a", "b", "d"}
	columns = []ui.TableColumn{columns[1], columns[0]}
	columns[1].Title = "Renamed"
	columns[1].Width = 90
	tt.Frame()
	if cursor != 2 || selected.Len() != 1 || !selected.Has("b") {
		t.Fatalf("replacement lost selected identity: cursor=%d selection=%v", cursor, selected)
	}
	if a, ok := tt.AccessByRole(ui.RoleCheckBox, "Check b/note"); !ok || !a.Checked {
		t.Fatalf("cell-local state did not follow both stable IDs: %+v, present=%v", a, ok)
	}
	for id, want := range map[string]int{"note": 0, "name": 1} {
		if got, ok := headerCalls[id]; !ok || got != want {
			t.Fatalf("header %q received supplied index %d, want %d (present=%v)", id, got, want, ok)
		}
	}
	name, nameOK := tt.AccessByRole(ui.RoleColumnHeader, "Renamed")
	note, noteOK := tt.AccessByRole(ui.RoleColumnHeader, "Note")
	if !nameOK || !noteOK || name.Bounds.W != 190 || note.Bounds.X >= name.Bounds.X {
		t.Fatalf("native persisted layout no longer follows IDs: name=%+v note=%+v", name, note)
	}
	if err := tt.Click("Header action note"); err != nil {
		t.Fatal(err)
	}
	if headerAction != "note" || sort != (ui.SortOrder{}) {
		t.Fatalf("independent header action also sorted: action=%q sort=%+v", headerAction, sort)
	}
	// The header's center belongs to its independent button; press its
	// title-side padding to request the native header sort.
	tt.ClickAt(name.Bounds.X+4, name.Bounds.Y+name.Bounds.H/2)
	if sort != (ui.SortOrder{Column: "name"}) || !slices.Equal(rows, []string{"c", "a", "b", "d"}) {
		t.Fatalf("header must request sort without reordering host data: sort=%+v rows=%v", sort, rows)
	}
	if a, ok := tt.AccessByRole(ui.RoleColumnHeader, "Renamed"); !ok || a.Sort != ui.SortAscending {
		t.Fatalf("native sort accessibility lost: %+v, present=%v", a, ok)
	}
	// Mutating the same column backing array must take effect without a
	// pointer/length-based cache, including replacing a column's identity.
	columns[0] = ui.TableColumn{ID: "extra", Title: "Extra", Width: 120}
	tt.Frame()
	if !tt.HasText("b/extra") || tt.HasText("b/note") {
		t.Fatal("in-place column replacement was not reflected")
	}
	if a, ok := tt.AccessByRole(ui.RoleCheckBox, "Check b/extra"); !ok || a.Checked {
		t.Fatalf("new column inherited removed column state: %+v, present=%v", a, ok)
	}
	rows = []string{"b", "e"}
	tt.Frame()
	if cursor != 0 || !selected.Has("b") || !tt.HasText("e/extra") || state.HeaderCell != nil {
		t.Fatal("row replacement or caller-owned callback cleanup was lost")
	}
}

func TestTableParentDisabledAndIndependentActions(t *testing.T) {
	rows := []string{"Alpha", "Beta"}
	var selection ui.Selection[string]
	var sort ui.SortOrder
	state := ui.ListState{
		Key: func(i int) any { return rows[i] }, Selection: &selection, Sort: &sort,
	}
	disabled, checked, actions := true, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Disabled(disabled).Children(func() {
			table.Table(c, &state, []ui.TableColumn{{ID: "name", Title: "Name", Width: 300, Sortable: true}}, len(rows), func(row, col int) {
				ui.Text(c, rows[row])
				if row == 0 {
					ui.Button(c, "Open").OnClick(func() { actions++ })
					ui.Checkbox(c, &checked, "Check Alpha")
				}
			}, table.Options{Label: "Records", ReduceMotion: true}).Height(200)
		})
	}, 480, 300)
	for _, label := range []string{"Name", "Alpha", "Open", "Check Alpha"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if actions != 0 || checked || selection.Len() != 0 || sort != (ui.SortOrder{}) {
		t.Fatalf("disabled parent accepted input: actions=%d checked=%v selection=%v sort=%+v", actions, checked, selection, sort)
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Open"); !ok || !a.Disabled {
		t.Fatalf("disabled action accessibility lost: %+v, present=%v", a, ok)
	}
	disabled = false
	tt.Frame()
	for _, label := range []string{"Open", "Check Alpha"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if actions != 1 || !checked || selection.Len() != 0 {
		t.Fatalf("cell actions also chose their row: actions=%d checked=%v selection=%v", actions, checked, selection)
	}
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	if selection.Len() != 1 || !selection.Has("Alpha") || actions != 1 {
		t.Fatalf("native row keyboard ownership lost: actions=%d selection=%v", actions, selection)
	}
	if err := tt.ClickWith(ui.Cmd, "Beta"); err != nil {
		t.Fatal(err)
	}
	if selection.Len() != 2 || !selection.Has("Alpha") || !selection.Has("Beta") {
		t.Fatal("native modifier selection replaced the first row")
	}
}

func TestTableMenusUseCurrentSuppliedIndexes(t *testing.T) {
	rows := []string{"a", "b"}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 160},
		{ID: "note", Title: "Note", Width: 160},
	}
	header, cell := "", ""
	state := ui.ListState{
		Key:     func(i int) any { return rows[i] },
		Columns: ui.TableLayout{Order: []string{"note", "name"}},
	}
	state.HeaderMenu = func(m *ui.Menu, col int) {
		if col == -1 {
			if m.Item("Inspect header area").Chosen() {
				header = "blank"
			}
			return
		}
		if m.Item("Inspect column").Chosen() {
			header = columns[col].ID
		}
	}
	state.CellMenu = func(m *ui.Menu, row, col int) {
		if m.Item("Inspect record").Chosen() {
			cell = rows[row] + "/" + columns[col].ID
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		table.Table(c, &state, columns, len(rows), func(row, col int) {
			ui.Text(c, rows[row]+"/"+columns[col].ID)
		}, table.Options{Label: "Records", ReduceMotion: true}).Height(200)
	}, 400, 280)
	rows = []string{"b", "a"}
	columns = []ui.TableColumn{columns[1], columns[0]}
	tt.Frame()
	if err := tt.RightClick("Name"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Inspect column"); err != nil {
		t.Fatal(err)
	}
	if header != "name" {
		t.Fatalf("header menu used visual or obsolete supplied index: %q", header)
	}
	name, ok := tt.Find("Name")
	if !ok {
		t.Fatal("missing Name header")
	}
	tt.RightClickAt(370, name.Y+name.H/2)
	if err := tt.ChooseMenuItem("Inspect header area"); err != nil {
		t.Fatal(err)
	}
	if header != "blank" {
		t.Fatalf("blank header menu did not receive its own action: %q", header)
	}
	if err := tt.RightClick("b/note"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Inspect record"); err != nil {
		t.Fatal(err)
	}
	if cell != "b/note" {
		t.Fatalf("cell menu used visual or obsolete supplied indexes: %q", cell)
	}
}

func TestTableEmptyHeaderAndRemount(t *testing.T) {
	for _, retained := range []bool{false, true} {
		t.Run(fmt.Sprintf("retained=%v", retained), func(t *testing.T) {
			var list ui.ListState
			var state *ui.ListState
			if retained {
				state = &list
			}
			count, shown, cells := 0, true, 0
			message := "No records"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				if !shown {
					return
				}
				table.Table(c, state, []ui.TableColumn{{ID: "name", Title: "Name"}}, count, func(row, col int) {
					cells++
					ui.Text(c, "Alpha")
				}, table.Options{Label: "Records", EmptyMessage: message}).Height(180)
			}, 400, 260)
			head, headOK := tt.AccessByRole(ui.RoleColumnHeader, "Name")
			empty, emptyOK := tt.AccessByRole(ui.RoleStatus, message)
			if !headOK || !emptyOK || cells != 0 || empty.Bounds.Y <= head.Bounds.Y+head.Bounds.H || empty.Bounds.Y+empty.Bounds.H > 180 {
				t.Fatalf("empty table obscured its native header/viewport: head=%+v empty=%+v cells=%d", head, empty, cells)
			}
			count = 1
			tt.Frame()
			if !tt.HasText("Alpha") || tt.HasText(message) || cells == 0 {
				t.Fatal("empty overlay survived host data replacement")
			}
			shown = false
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("unmounted table requests idle frames")
			}
			count, shown, message = 0, true, ""
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleStatus, "暂无数据"); !ok || !tt.HasText("Name") {
				t.Fatal("remounted table lost its default empty state or header")
			}
		})
	}
}

func TestTableViewportWorkAndIdle(t *testing.T) {
	const count = 10000
	columns := make([]ui.TableColumn, 12)
	for col := range columns {
		columns[col] = ui.TableColumn{ID: fmt.Sprint(col), Title: fmt.Sprintf("Field %d", col), Width: 120}
	}
	state := ui.ListState{Key: func(i int) any { return i }, KeepOffset: true}
	built := map[int]int{}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		built = map[int]int{}
		table.Table(c, &state, columns, count, func(row, col int) {
			built[row]++
			ui.Text(c, fmt.Sprintf("%d/%d", row, col)).Height(30)
		}, table.Options{Label: "Records"}).Height(240)
	}, 390, 320)
	for _, target := range []int{0, 5000, 9990} {
		state.ScrollTo(target, ui.Start)
		tt.Frame()
		if len(built) == 0 || len(built) > 24 {
			t.Fatalf("target %d materialized %d/%d rows", target, len(built), count)
		}
		if built[target] != len(columns) {
			t.Fatalf("target %d built %d cells, want all %d supplied fields", target, built[target], len(columns))
		}
		t.Logf("target=%d materialized rows=%d columns/row=%d", target, len(built), len(columns))
	}
	tt.Scroll(180, 120, 1500, 0)
	last, ok := tt.AccessByRole(ui.RoleColumnHeader, "Field 11")
	if !ok || last.Bounds.W == 0 || last.Bounds.X < 0 || last.Bounds.X+last.Bounds.W > 390 {
		t.Fatalf("last supplied column is not reachable: %+v, present=%v", last, ok)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("stationary table keeps requesting frames")
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatalf("idle table rebuilt %d times", builds-before)
	}
}

func TestTableNegativeCountShowsEmptyState(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		table.Table(c, nil, []ui.TableColumn{{ID: "name", Title: "Name"}}, -1, func(int, int) {
			t.Fatal("negative row count called cell builder")
		}, table.Options{Label: "Records", EmptyMessage: "Nothing here"}).Height(160)
	}, 300, 200)
	if !tt.HasText("Nothing here") || !tt.HasText("Name") {
		t.Fatal("negative count did not render the empty table and its header")
	}
}

func TestTableNonfiniteColumnWidthsKeepLayoutUsable(t *testing.T) {
	for _, test := range []struct {
		name   string
		column ui.TableColumn
		widths map[string]float32
	}{
		{name: "width", column: ui.TableColumn{Width: float32(math.Inf(1))}},
		{name: "minimum", column: ui.TableColumn{Width: 100, MinWidth: float32(math.NaN())}},
		{name: "saved width", column: ui.TableColumn{Width: 100}, widths: map[string]float32{"name": float32(math.NaN()), "note": 110}},
	} {
		t.Run(test.name, func(t *testing.T) {
			col := test.column
			col.ID, col.Title = "name", "Name"
			columns := []ui.TableColumn{col, {ID: "note", Title: "Note", Width: 110}}
			state := ui.ListState{Columns: ui.TableLayout{Widths: test.widths}}
			tt := ui.NewTester(func(c *ui.Context) {
				table.Table(c, &state, columns, 1, func(_ int, col int) {
					ui.Text(c, []string{"Alpha", "Ready"}[col])
				}, table.Options{Label: "Records"}).Height(160)
			}, 310, 200)
			header, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
			if !ok || !(header.Bounds.W >= 16 && header.Bounds.W <= 200) || !tt.HasText("Alpha") || !tt.HasText("Ready") {
				t.Fatalf("nonfinite width stranded content: header=%+v, text=%v", header.Bounds, tt.Texts())
			}
			if test.widths != nil && (!math.IsNaN(float64(test.widths["name"])) || state.Columns.Widths["note"] != 110) {
				t.Fatal("repair changed the original width map or lost an unrelated saved width")
			}
		})
	}
}

func TestHeaderCellNestedOverrides(t *testing.T) {
	cols := []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "note", Title: "Note"}}
	var state ui.ListState
	var calls []string
	state.HeaderCell = func(ui.Element, int) { calls = append(calls, "original") }
	tt := ui.NewTester(func(c *ui.Context) {
		calls = nil
		outer := func(_ ui.Element, col int) {
			calls = append(calls, "outer "+cols[col].ID)
			if col == 0 {
				// A ListState may appear only once per native window build.
				innerCalled := false
				ui.NewTester(func(inner *ui.Context) {
					table.Table(inner, &state, cols[:1], 0, nil, table.Options{
						HeaderCell: func(ui.Element, int) { innerCalled = true },
					})
				}, 300, 200)
				if innerCalled {
					calls = append(calls, "inner")
				}
			} else {
				ui.Text(c, "Custom note")
			}
		}
		table.Table(c.Key("outer"), &state, cols, 0, nil, table.Options{HeaderCell: outer})
		state.HeaderCell(ui.Element{}, 0)
		table.Table(c.Key("local"), nil, cols, 0, nil, table.Options{HeaderCell: func(ui.Element, int) { t.Fatal("nil state used override") }})
	}, 700, 500)
	if !slices.Equal(calls, []string{"outer name", "inner", "outer note", "original"}) || !tt.HasText("Custom note") || !tt.HasText("Name") {
		t.Fatalf("nested table headers = %v", calls)
	}
}

func TestHeaderCellRestoredAfterPanic(t *testing.T) {
	restored := false
	state := ui.ListState{HeaderCell: func(ui.Element, int) { restored = true }}
	func() {
		defer func() {
			if got := recover(); got != "header" {
				t.Fatalf("unexpected panic: %v", got)
			}
		}()
		ui.NewTester(func(c *ui.Context) {
			cols := []ui.TableColumn{{ID: "name", Title: "Name"}}
			table.Table(c, &state, cols, 0, nil, table.Options{HeaderCell: func(ui.Element, int) { panic("header") }})
		}, 300, 200)
	}()
	state.HeaderCell(ui.Element{}, 0)
	if !restored {
		t.Fatal("lost previous header after panic")
	}
}
