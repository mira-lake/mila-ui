package table_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColumnLayoutNativeResizeHideMoveRestore(t *testing.T) {
	catalog := []ui.TableColumn{
		{ID: "selection", Title: "Select", Width: 50, Fixed: true},
		{ID: "name", Title: "Name", Width: 140, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 120},
		{ID: "due", Title: "Due", Width: 100},
		{ID: "score", Title: "Score", Width: 80, Sortable: true},
	}
	var projection table.ColumnLayout
	var list ui.ListState
	var selected ui.Selection[string]
	sort := ui.SortOrder{Column: "score"}
	list.Selection, list.Sort = &selected, &sort
	list.Key = func(i int) any { return "row-a" + strconv.Itoa(i) }
	list.KeepOffset = true
	hidden := map[string]bool{}
	var tableHandle ui.Handle
	firstBuilt := 0
	focused := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		focused = tableHandle.Focused(c)
		firstBuilt = 1000
		cols := projection.Project(&list.Columns, catalog, hidden)
		list.HeaderCell = func(e ui.Element, col int) { e.Label("header:" + cols[col].ID) }
		defer func() { list.HeaderCell = nil }()
		table.Table(c, &list, cols, 40, func(row, col int) {
			firstBuilt = min(firstBuilt, row)
			ui.Text(c, "value:"+cols[col].ID)
		}, table.Options{Label: "Records"}).Bind(&tableHandle).Fill()
	}, 650, 240)
	header := func(id string) ui.Rect {
		t.Helper()
		label := "header:" + id
		for _, col := range catalog {
			if col.ID == id && col.Sortable {
				label = col.Title
			}
		}
		a, ok := tt.AccessByRole(ui.RoleColumnHeader, label)
		if !ok {
			t.Fatalf("missing header %s", id)
		}
		return a.Bounds
	}
	h := header("owner")
	x, y := h.X+h.W-2, h.Y+h.H/2
	tt.Press(x, y)
	tt.Move(x+38, y)
	tt.Release(x+38, y)
	if w := list.Columns.Widths["owner"]; w != 158 {
		t.Fatalf("native resize: %v", w)
	}
	selected.Add("row-a0")
	if err := tt.Click("value:name"); err != nil {
		t.Fatal(err)
	}
	tt.Scroll(200, 150, 0, 200)
	beforeScroll := firstBuilt
	hidden["owner"] = true
	tt.Frame()
	if firstBuilt != beforeScroll || !focused {
		t.Fatalf("projection lost scroll/focus: %d->%d focused=%v", beforeScroll, firstBuilt, focused)
	}
	if _, ok := tt.AccessByRole(ui.RoleColumnHeader, "header:owner"); ok {
		t.Fatal("hidden header remains")
	}
	h = header("due")
	x, y = h.X+20, h.Y+h.H/2
	tt.Press(x, y)
	for _, dx := range []float32{5, 20, 45, 60} {
		tt.Move(x+dx, y)
	}
	tt.Release(x+60, y)
	hidden["owner"] = false
	tt.Frame()
	if got, want := list.Columns.Order, []string{"selection", "name", "owner", "score", "due"}; !slices.Equal(got, want) {
		t.Fatalf("restored hidden slot: %v want %v", got, want)
	}
	if header("owner").W != 158 {
		t.Fatal("lost hidden width")
	}
	if !selected.Has("row-a0") || sort.Column != "score" {
		t.Fatal("projection changed selection or sort")
	}
	for _, id := range []string{"name", "owner", "due", "score"} {
		h := header(id)
		r, ok := tt.Find("value:" + id)
		if !ok || r.X < h.X || r.X >= h.X+h.W {
			t.Fatalf("cell/header ID mismatch %s: %v %v", id, h, r)
		}
	}
	// Rebuild disappearance during a native drag: the old pressed header must
	// never be used as the newly indexed column, and no stale element is retained.
	h = header("owner")
	x, y = h.X+20, h.Y+h.H/2
	tt.Press(x, y)
	tt.Move(x+5, y)
	hidden["owner"] = true
	tt.Frame()
	tt.Move(x+25, y)
	tt.Release(x+25, y)
	for range 20 {
		hidden["score"] = !hidden["score"]
		tt.Frame()
	}
	hidden["owner"] = false
	tt.Frame()
	if sort.Column != "score" || !selected.Has("row-a0") {
		t.Fatal("rapid changes changed business state")
	}
}

func TestColumnLayoutCatalogAndHostUpdates(t *testing.T) {
	var state, other table.ColumnLayout
	catalog := []ui.TableColumn{{ID: "name", Title: "Same"}, {ID: "owner", Title: "Same"}, {ID: "score", Title: "Score"}}
	layout := ui.TableLayout{Order: []string{"score", "owner", "name"}, Widths: map[string]float32{"owner": 203}}
	hidden := map[string]bool{"owner": true}
	cols := state.Project(&layout, catalog, hidden)
	if len(cols) != 2 || cols[1].ID != "score" {
		t.Fatal("projection used title or visual order as identity")
	}
	// A host-supplied visible-only preference preserves the hidden slot.
	layout.Order = []string{"name", "score"}
	state.Project(&layout, catalog, hidden)
	if !slices.Equal(layout.Order, []string{"name", "owner", "score"}) {
		t.Fatal(layout.Order)
	}
	catalog[0].Title = "Translated"
	state.Project(&layout, catalog, hidden)
	if layout.Widths["owner"] != 203 || !hidden["owner"] {
		t.Fatal("render replaced host state")
	}
	catalog = append(catalog[:1], ui.TableColumn{ID: "new", Title: "New"})
	state.Project(&layout, catalog, hidden)
	if !slices.Equal(layout.Order, []string{"name", "new"}) {
		t.Fatal("catalog reconciliation", layout.Order)
	}
	if layout.Widths["owner"] != 203 || !hidden["owner"] {
		t.Fatal("removed host preferences were pruned implicitly")
	}
	second := ui.TableLayout{}
	other.Project(&second, catalog, nil)
	second.Order[0] = "new"
	if layout.Order[0] != "name" {
		t.Fatal("instances share order storage")
	}
	layout.Order = []string{"new", "new", "unknown", "name"}
	state.Project(&layout, catalog, hidden)
	if !slices.Equal(layout.Order, []string{"new", "name"}) {
		t.Fatal(layout.Order)
	}
}

func TestColumnLayoutNativeDragKeepsHiddenSlotAcrossFixedColumn(t *testing.T) {
	catalog := []ui.TableColumn{
		{ID: "fixed", Title: "Fixed", Width: 70, Fixed: true},
		{ID: "name", Title: "Name", Width: 90},
		{ID: "owner", Title: "Owner", Width: 90},
		{ID: "due", Title: "Due", Width: 90, Sortable: true},
		{ID: "score", Title: "Score", Width: 90, Sortable: true},
	}
	hidden := map[string]bool{"owner": true}
	hostOrder := []string{"name", "owner", "fixed", "due", "score"}
	sort := ui.SortOrder{Column: "score"}
	list := ui.ListState{Columns: ui.TableLayout{Order: slices.Clone(hostOrder)}, Sort: &sort}
	var projection table.ColumnLayout
	tt := ui.NewTester(func(c *ui.Context) {
		columns := projection.Project(&list.Columns, catalog, hidden)
		table.Table(c, &list, columns, 1, func(_, col int) {
			ui.Text(c, "value:"+columns[col].ID)
		}, table.Options{Label: "Records"}).Fill()
	}, 520, 200)
	header := func(title string) ui.Rect {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleColumnHeader, title)
		if !ok {
			t.Fatalf("missing header %q", title)
		}
		return a.Bounds
	}
	if !slices.Equal(list.Columns.Order, hostOrder) || header("Fixed").X >= header("Name").X {
		t.Fatalf("complete host order or native fixed placement lost: %v", list.Columns.Order)
	}
	h := header("Due")
	x, y := h.X+20, h.Y+h.H/2
	tt.Press(x, y)
	tt.Move(x+60, y)
	want := []string{"name", "owner", "fixed", "score", "due"}
	if !slices.Equal(list.Columns.Order, want) {
		t.Errorf("drag frame retained %v, want %v", list.Columns.Order, want)
	}
	tt.Release(x+60, y)
	delete(hidden, "owner")
	tt.Frame()
	previous := float32(-1)
	for _, title := range []string{"Fixed", "Name", "Owner", "Score", "Due"} {
		x := header(title).X
		if x <= previous {
			t.Fatalf("restored column %q is out of order at x=%v (previous x=%v)", title, x, previous)
		}
		previous = x
	}
	if sort != (ui.SortOrder{Column: "score"}) {
		t.Fatalf("header drag also sorted: %+v", sort)
	}
}

// ExampleColumnLayout shows the native callback boundary: its integer indexes
// always address the projected catalog slice, even after native header drags.
func ExampleColumnLayout() {
	var retained table.ColumnLayout
	var list ui.ListState
	catalog := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 180},
		{ID: "owner", Title: "Owner", Width: 120},
		{ID: "score", Title: "Score", Width: 80},
	}
	hidden := map[string]bool{"owner": true}
	tt := ui.NewTester(func(c *ui.Context) {
		columns := retained.Project(&list.Columns, catalog, hidden)
		list.HeaderCell = func(header ui.Element, col int) {
			header.Label(columns[col].Title)
		}
		defer func() { list.HeaderCell = nil }()
		table.Table(c, &list, columns, 1, func(row, col int) {
			switch columns[col].ID {
			case "name":
				ui.Text(c, "Aurora")
			case "owner":
				ui.Text(c, "Emma Collins")
			case "score":
				ui.Text(c, "92")
			}
		}, table.Options{Label: "Projects"}).Height(200)
	}, 500, 240)
	_ = tt
	// Output:
}

func TestColumnLayoutInPlaceEditsAndIndependentSnapshots(t *testing.T) {
	var state table.ColumnLayout
	var layout ui.TableLayout
	catalog := []ui.TableColumn{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}, {ID: "c", Title: "Third"}}
	hidden := map[string]bool{}
	first := state.Project(&layout, catalog, hidden)
	layout.Order[0], layout.Order[1] = layout.Order[1], layout.Order[0]
	hidden["b"] = true
	second := state.Project(&layout, catalog, hidden)
	if !slices.Equal(layout.Order, []string{"b", "a", "c"}) || len(second) != 2 {
		t.Fatal("in-place host order/visibility ignored")
	}
	first[0].Title = "Changed snapshot"
	if second[0].Title != "First" || catalog[0].Title != "First" {
		t.Fatal("projection snapshots alias caller or earlier output")
	}
	catalog[1].ID = "new"
	catalog[0].Title = "Translated"
	third := state.Project(&layout, catalog, hidden)
	if !slices.Equal(layout.Order, []string{"a", "c", "new"}) || len(third) != 3 || third[0].Title != "Translated" {
		t.Fatal("same-length catalog edit ignored", layout.Order, third)
	}
}

func TestColumnLayoutPartialOrderWithCatalogReplacement(t *testing.T) {
	catalog := []ui.TableColumn{{ID: "name"}, {ID: "owner"}, {ID: "key"}, {ID: "due"}, {ID: "score"}, {ID: "stage"}}
	layout := ui.TableLayout{Order: []string{"score", "owner", "due", "key", "name", "stage"}}
	hidden := map[string]bool{"owner": true}
	var state table.ColumnLayout
	state.Project(&layout, catalog, hidden)

	catalog[2].Fixed = true
	catalog[5].ID = "team"
	copy(layout.Order, []string{"key", "team", "team", "stage", "score", "missing"})
	state.Project(&layout, catalog, hidden)
	if want := []string{"team", "owner", "due", "key", "name", "score"}; !slices.Equal(layout.Order, want) {
		t.Fatalf("partial order after replacing stage: got %v, want %v", layout.Order, want)
	}

	catalog = append(catalog, ui.TableColumn{ID: "stage"})
	state.Project(&layout, catalog, hidden)
	if want := []string{"team", "owner", "due", "key", "name", "score", "stage"}; !slices.Equal(layout.Order, want) {
		t.Fatalf("order after reintroducing stage: got %v, want %v", layout.Order, want)
	}
}
