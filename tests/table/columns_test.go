package table_test

import (
	"maps"
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	initLay := ui.TableLayout{}
	projection.Project(&initLay, catalog, nil)
	layoutSig := ui.NewSignalFunc(initLay, ui.TableLayout.Equal)
	selected := ui.NewSet[string]()
	sort := ui.NewSignal(ui.SortOrder{Column: "score"})
	hidden := map[string]bool{}
	visVer := ui.NewSignal(0)
	rows := make([]string, 40)
	for i := range rows {
		rows[i] = "row-a" + strconv.Itoa(i)
	}

	var tbl *ui.TableElement[string, string]
	savedFirst := -1
	savedFocused := false
	h := testkit.New(t, func() {
		ui.DynamicOn(visVer.Get, func(_ int) {
			if tbl != nil && tbl.Valid() {
				savedFirst, _ = tbl.Rows.Visible()
				savedFocused = ui.Untrack(tbl.Rows.FocusWithin)
			}
			lay := layoutSig.Peek()
			cols := projection.Project(&lay, catalog, hidden)
			tbl = table.Table(rows, func(r string) string { return r }, cols, func(_ string, col int) {
				ui.Text("value:" + cols[col].ID)
			}, table.Options{
				Label:  prop.Str("Records"),
				Layout: layoutSig,
				Sort:   sort,
				HeaderCell: func(e ui.Element, col int) {
					e.Label("header:" + cols[col].ID)
				},
			}).SelectMany(selected).KeepOffset(true).Style(s.Size(s.Fill))
			if savedFirst > 0 {
				tbl.Rows.ScrollTo(savedFirst, s.Start)
			}
			if savedFocused {
				tbl.Rows.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}, testkit.WithSize(650, 240), testkit.WithMode(theme.AppearanceLight))

	header := func(id string) ui.Rect {
		t.Helper()
		a := h.MustAccessByRole(ui.RoleColumnHeader, "header:"+id)
		return a.Bounds
	}

	hb := header("owner")
	x, y := hb.X+hb.W-2, hb.Y+hb.H/2
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(x+38, y))
	h.Release(pt(x+38, y))
	if w := layoutSig.Peek().Widths["owner"]; w != 158 {
		t.Fatalf("native resize: %v", w)
	}

	selected.Add("row-a0")
	h.MustClick("value:name")
	h.Scroll(pt(200, 150), 0, 200)
	h.Frame()
	firstBefore, _ := tbl.Rows.Visible()
	if firstBefore <= 0 {
		t.Fatalf("expected table scrolled past row 0 before hiding column, got first=%d", firstBefore)
	}
	if !ui.Untrack(tbl.Rows.FocusWithin) {
		t.Fatal("expected table rows focused before hiding column")
	}

	hidden["owner"] = true
	lay := layoutSig.Peek()
	projection.Project(&lay, catalog, hidden)
	layoutSig.Set(lay)
	visVer.Set(1)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleColumnHeader, "header:owner"); ok {
		t.Fatal("hidden header remains")
	}
	firstAfter, _ := tbl.Rows.Visible()
	if firstAfter != firstBefore {
		t.Fatalf("hiding non-focused column lost scroll position: %d -> %d", firstBefore, firstAfter)
	}
	if !ui.Untrack(tbl.Rows.FocusWithin) {
		t.Fatal("hiding non-focused column lost keyboard focus on table")
	}
	h.Key(0, ui.KeyDown)
	if !ui.Untrack(tbl.Rows.FocusWithin) {
		t.Fatal("table keyboard target lost focus after Down key")
	}

	hb = header("due")
	x, y = hb.X+20, hb.Y+hb.H/2
	h.Press(pt(x, y), 0)
	for _, dx := range []float32{5, 20, 45, 60} {
		h.MoveTo(pt(x+dx, y))
	}
	h.Release(pt(x+60, y))

	hidden["owner"] = false
	lay = layoutSig.Peek()
	projection.Project(&lay, catalog, hidden)
	layoutSig.Set(lay)
	visVer.Set(2)
	h.Frame()
	if got, want := layoutSig.Peek().Order, []string{"selection", "name", "owner", "score", "due"}; !slices.Equal(got, want) {
		t.Fatalf("restored hidden slot: %v want %v", got, want)
	}
	if header("owner").W != 158 {
		t.Fatal("lost hidden width")
	}
	if !selected.PeekHas("row-a0") || sort.Peek().Column != "score" {
		t.Fatal("projection changed selection or sort")
	}
	for _, id := range []string{"name", "owner", "due", "score"} {
		hd := header(id)
		r := h.MustFind("value:" + id)
		if r.X < hd.X || r.X >= hd.X+hd.W {
			t.Fatalf("cell/header ID mismatch %s: %v %v", id, hd, r)
		}
	}

	// Disappearance during a native drag must not corrupt business state.
	hb = header("owner")
	x, y = hb.X+20, hb.Y+hb.H/2
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(x+5, y))
	hidden["owner"] = true
	visVer.Set(3)
	h.Frame()
	h.MoveTo(pt(x+25, y))
	h.Release(pt(x+25, y))
	for i := range 10 {
		hidden["score"] = !hidden["score"]
		visVer.Set(4 + i)
		h.Frame()
	}
	hidden["owner"] = false
	visVer.Set(100)
	h.Frame()
	if sort.Peek().Column != "score" || !selected.PeekHas("row-a0") {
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
	_ = maps.Clone(hidden)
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
	sort := ui.NewSignal(ui.SortOrder{Column: "score"})
	layoutSig := ui.NewSignalFunc(ui.TableLayout{Order: slices.Clone(hostOrder)}, ui.TableLayout.Equal)
	var projection table.ColumnLayout
	visVer := ui.NewSignal(0)

	h := testkit.New(t, func() {
		ui.DynamicOn(visVer.Get, func(_ int) {
			lay := layoutSig.Peek()
			columns := projection.Project(&lay, catalog, hidden)
			table.Table([]int{0}, func(r int) string { return strconv.Itoa(r) }, columns, func(_ int, col int) {
				ui.Text("value:" + columns[col].ID)
			}, table.Options{Label: prop.Str("Records"), Layout: layoutSig, Sort: sort}).Style(s.Size(s.Fill))
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight))

	header := func(title string) ui.Rect {
		t.Helper()
		return h.MustAccessByRole(ui.RoleColumnHeader, title).Bounds
	}
	if !slices.Equal(layoutSig.Peek().Order, hostOrder) || header("Fixed").X >= header("Name").X {
		t.Fatalf("complete host order or native fixed placement lost: %v", layoutSig.Peek().Order)
	}
	hb := header("Due")
	x, y := hb.X+20, hb.Y+hb.H/2
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(x+60, y))
	h.Release(pt(x+60, y))

	delete(hidden, "owner")
	lay := layoutSig.Peek()
	projection.Project(&lay, catalog, hidden)
	layoutSig.Set(lay)
	visVer.Set(1)
	h.Frame()

	want := []string{"name", "owner", "fixed", "score", "due"}
	if !slices.Equal(layoutSig.Peek().Order, want) {
		t.Fatalf("drag retained %v, want %v", layoutSig.Peek().Order, want)
	}
	previous := float32(-1)
	for _, title := range []string{"Fixed", "Name", "Owner", "Score", "Due"} {
		hx := header(title).X
		if hx <= previous {
			t.Fatalf("restored column %q is out of order at x=%v (previous x=%v)", title, hx, previous)
		}
		previous = hx
	}
	if sort.Peek() != (ui.SortOrder{Column: "score"}) {
		t.Fatalf("header drag also sorted: %+v", sort.Peek())
	}
}

func TestTableHeaderFastDragAndCancellation(t *testing.T) {
	columns := []ui.TableColumn{
		{Title: "Fixed", Fixed: true, Width: 50}, {Title: "Name", MinWidth: 100},
		{Title: "Owner", Width: 120}, {Title: "Due", Width: 90}, {Title: "Score", Width: 80, Sortable: true},
	}
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	order := ui.NewSignal(ui.SortOrder{})
	var changes, publications [][]string
	h := testkit.New(t, func() {
		tbl := table.Table([]int{0}, strconv.Itoa, columns, func(int, int) {}, table.Options{Layout: layout, Sort: order})
		tbl.Style(s.Size(s.Fill)).OnChange(func() { changes = append(changes, layout.Peek().Order) })
		ui.Effect(func() { publications = append(publications, layout.Get().Order) })
	}, testkit.WithSize(620, 180))
	publications = nil
	header := func(name string) ui.Point { return h.MustAccessByRole(ui.RoleColumnHeader, name).Bounds.Center() }
	right, left := header("Score"), header("Fixed")
	h.Drag(right, left)
	want := []string{"Fixed", "Score", "Name", "Owner", "Due"}
	if got := layout.Peek().Order; !slices.Equal(got, want) || header("Score").X > header("Name").X {
		t.Errorf("single-move drag across headers: got %v, want %v", got, want)
	}
	if len(changes) != 1 || !slices.Equal(changes[0], want) || len(publications) != 1 || !slices.Equal(publications[0], want) {
		t.Errorf("fast drop: OnChange %v, observed %v, want only %v", changes, publications, want)
	}
	changes, publications = nil, nil
	h.Press(header("Score"), 0)
	h.MoveTo(right)
	h.CancelPress()
	if got := layout.Peek().Order; !slices.Equal(got, want) || header("Score").X > header("Name").X {
		t.Errorf("canceled drag changed order to %v", got)
	}
	if len(changes)+len(publications) != 0 {
		t.Errorf("cancel: OnChange %v, observed %v", changes, publications)
	}
	changes, publications = nil, nil
	start := header("Score")
	h.Press(start, 0)
	for _, name := range []string{"Name", "Owner", "Due"} {
		h.MoveTo(header(name))
	}
	h.Release(start)
	if len(changes)+len(publications) != 0 || !slices.Equal(layout.Peek().Order, want) {
		t.Errorf("return to start: OnChange %v, observed %v, order %v", changes, publications, layout.Peek().Order)
	}
	h.Drag(header("Score"), right)
	if header("Score").X != right.X || order.Peek().Column != "" {
		t.Errorf("return drag: order %v, sort %v", layout.Peek().Order, order.Peek())
	}
}

func TestTableHeaderDragRespectsHostLayout(t *testing.T) {
	cols := []ui.TableColumn{{Title: "A", Width: 100}, {Title: "B", Width: 100}, {Title: "C", Width: 100, Sortable: true}}
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	sort := ui.NewSignal(ui.SortOrder{})
	var release func()
	var changes, publications int
	h := testkit.New(t, func() {
		tbl := table.Table([]int{0}, strconv.Itoa, cols, func(int, int) {}, table.Options{
			Layout: layout, Sort: sort,
			HeaderCell: func(el ui.Element, _ int) {
				el.OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerRelease && release != nil {
						release()
					}
				})
			},
		})
		tbl.Style(s.Size(s.Fill)).OnChange(func() { changes++ })
		ui.Effect(func() {
			layout.Get()
			publications++
		})
	}, testkit.WithSize(380, 160))
	center := func(name string) ui.Point { return h.MustAccessByRole(ui.RoleColumnHeader, name).Bounds.Center() }
	host := ui.TableLayout{Order: []string{"B", "A", "C"}, Widths: map[string]float32{"A": 110}}
	update := func() { layout.Set(host) }
	release = update
	start := center("C")
	h.Press(start, 0)
	h.Release(pt(start.X-4, start.Y))
	if !layout.Peek().Equal(host) || sort.Peek().Column != "C" || changes != 1 {
		t.Errorf("click at threshold: layout %+v, sort %+v, changes %d", layout.Peek(), sort.Peek(), changes)
	}
	for _, onRelease := range []bool{false, true} {
		release = nil
		layout.Set(ui.TableLayout{})
		h.Frame()
		changes = 0
		end := center("A")
		h.Press(center("C"), 0)
		h.MoveTo(end)
		if onRelease {
			release = update
		} else {
			layout.Set(host)
			h.Frame()
		}
		h.Release(end)
		if !layout.Peek().Equal(host) || center("B").X > center("A").X || changes != 0 {
			t.Errorf("host update on release=%v: layout %+v, changes %d", onRelease, layout.Peek(), changes)
		}
	}
	h.SetDirection(ui.RightToLeft)
	release = func() {
		next := layout.Peek()
		next.Widths = map[string]float32{"A": 132}
		layout.Set(next)
	}
	changes, publications = 0, 0
	h.Press(center("C"), 0)
	h.Release(center("B"))
	want := ui.TableLayout{Order: []string{"C", "B", "A"}, Widths: map[string]float32{"A": 132}}
	if !layout.Peek().Equal(want) || changes != 1 || publications != 1 || center("C").X < center("B").X {
		t.Errorf("RTL drop: layout %+v, changes %d, publications %d", layout.Peek(), changes, publications)
	}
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

func TestTableLayoutInPlaceWidthsAndOrderNotify(t *testing.T) {
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 120},
		{ID: "owner", Title: "Owner", Width: 120},
		{ID: "score", Title: "Score", Width: 100},
	}
	layoutSig := ui.NewSignalFunc(ui.TableLayout{
		Order:  []string{"name", "owner", "score"},
		Widths: map[string]float32{"name": 120, "owner": 120, "score": 100},
	}, ui.TableLayout.Equal)

	h := testkit.New(t, func() {
		table.Table([]string{"r0"}, func(r string) string { return r }, cols, func(_ string, col int) {
			ui.Text(cols[col].ID)
		}, table.Options{
			Label:  prop.Str("InPlace"),
			Layout: layoutSig,
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(600, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	header := func(title string) ui.Rect {
		t.Helper()
		return h.MustAccessByRole(ui.RoleColumnHeader, title).Bounds
	}
	if w := header("Owner").W; w != 120 {
		t.Fatalf("initial Owner width = %v, want 120", w)
	}

	// Mutate Widths map in place and call Notify() without allocating a new map.
	layoutSig.Peek().Widths["owner"] = 190
	layoutSig.Notify()
	h.Frame()
	if w := header("Owner").W; w != 190 {
		t.Fatalf("in-place Widths edit + Notify ignored: got %v, want 190", w)
	}

	// Mutate Order slice in place and call Notify() without allocating a new slice.
	ord := layoutSig.Peek().Order
	ord[0], ord[1] = ord[1], ord[0]
	layoutSig.Notify()
	h.Frame()
	if !(header("Owner").X < header("Name").X) {
		t.Fatalf("in-place Order edit + Notify ignored: owner=%+v name=%+v", header("Owner"), header("Name"))
	}

	// Native resize drag must still write back cleanly after in-place host edits.
	hb := header("Owner")
	gx, gy := hb.X+hb.W-2, hb.Y+hb.H/2
	h.Press(pt(gx, gy), 0)
	h.MoveTo(pt(gx+30, gy))
	h.Release(pt(gx+30, gy))
	if w := layoutSig.Peek().Widths["owner"]; w != 220 {
		t.Fatalf("native resize writeback after in-place edits = %v, want 220", w)
	}
}

func TestTableHostLayoutReplacementDuringResizeDragPreserved(t *testing.T) {
	cols := []ui.TableColumn{
		{ID: "A", Title: "A", Width: 100},
		{ID: "B", Title: "B", Width: 100, Sortable: true},
		{ID: "C", Title: "C", Width: 100},
	}
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	sortSig := ui.NewSignal(ui.SortOrder{})
	h := testkit.New(t, func() {
		table.Table([]int{0}, strconv.Itoa, cols, func(_, col int) {
			ui.Text(cols[col].ID)
		}, table.Options{
			Label:  prop.Str("ResizeHostReplace"),
			Layout: layout,
			Sort:   sortSig,
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	header := func(title string) ui.Rect {
		t.Helper()
		return h.MustAccessByRole(ui.RoleColumnHeader, title).Bounds
	}

	// Start resizing column A from 100 to ~166.
	a0 := header("A")
	gx, gy := a0.X+a0.W-1, a0.Y+a0.H/2
	h.Press(pt(gx, gy), 0)
	h.MoveTo(pt(gx+66, gy))
	if w := header("A").W; w < 150 {
		t.Fatalf("resize preview did not widen A: w=%v", w)
	}

	// While still holding the pointer, host replaces layout completely.
	hostLay := ui.TableLayout{
		Order:  []string{"B", "C", "A"},
		Widths: map[string]float32{"B": 130},
	}
	layout.Set(hostLay)
	h.Frame()

	// Release in place and let frames settle.
	h.Release(pt(gx+66, gy))
	for range 4 {
		h.Frame()
	}

	hb, hc, ha := header("B"), header("C"), header("A")
	if !(hb.X < hc.X && hc.X < ha.X) {
		t.Fatalf("host order reverted after resize release: B=%+v C=%+v A=%+v", hb, hc, ha)
	}
	if hb.W != 130 {
		t.Fatalf("host width for B reverted after resize release: got %v, want 130", hb.W)
	}
	if !layout.Peek().Equal(hostLay) {
		t.Fatalf("host layout signal mutated on stale resize release: got %+v, want %+v", layout.Peek(), hostLay)
	}

	// Clicking B still sorts properly and does not corrupt layout.
	h.ClickAt(hb.Center())
	if sortSig.Peek().Column != "B" {
		t.Fatalf("clicking B did not sort B: %+v", sortSig.Peek())
	}

	// Subsequent resize of B by +18 must preserve host's Order [B C A] and update B to 148.
	hb = header("B")
	bgx, bgy := hb.X+hb.W-1, hb.Y+hb.H/2
	h.Press(pt(bgx, bgy), 0)
	h.MoveTo(pt(bgx+18, bgy))
	h.Release(pt(bgx+18, bgy))

	gotLay := layout.Peek()
	if !slices.Equal(gotLay.Order, []string{"B", "C", "A"}) {
		t.Fatalf("next resize clobbered host Order: got %+v", gotLay)
	}
	if gotLay.Widths["B"] != 148 {
		t.Fatalf("next resize B width = %v, want 148 (layout=%+v)", gotLay.Widths["B"], gotLay)
	}
}

func TestTableHeaderDragCancelNoLayoutCustomOnPressAndDisabled(t *testing.T) {
	t.Run("nil-layout-cancel", func(t *testing.T) {
		cols := []ui.TableColumn{{Title: "A", Width: 100}, {Title: "B", Width: 100}, {Title: "C", Width: 100}}
		changes := 0
		h := testkit.New(t, func() {
			table.Table([]int{0}, strconv.Itoa, cols, func(int, int) {}, table.Options{}).
				Style(s.Size(s.Fill)).
				OnChange(func() { changes++ })
		}, testkit.WithSize(380, 160), testkit.WithReduceMotion(true))

		center := func(name string) ui.Point { return h.MustAccessByRole(ui.RoleColumnHeader, name).Bounds.Center() }
		a0, b0, c0 := center("A").X, center("B").X, center("C").X
		h.Press(center("A"), 0)
		h.MoveTo(center("C"))
		h.CancelPress()
		if center("A").X != a0 || center("B").X != b0 || center("C").X != c0 {
			t.Fatalf("nil-Layout canceled drag changed header positions: A=%v B=%v C=%v (want %v %v %v)",
				center("A").X, center("B").X, center("C").X, a0, b0, c0)
		}
		if changes != 0 {
			t.Fatalf("nil-Layout canceled drag emitted %d OnChange events, want 0", changes)
		}
	})

	t.Run("custom-header-onpress-cancel-and-return", func(t *testing.T) {
		cols := []ui.TableColumn{{Title: "A", Width: 100}, {Title: "B", Width: 100}, {Title: "C", Width: 100}}
		layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
		customPresses := 0
		h := testkit.New(t, func() {
			table.Table([]int{0}, strconv.Itoa, cols, func(int, int) {}, table.Options{
				Layout: layout,
				HeaderCell: func(el ui.Element, _ int) {
					el.OnPress(func(bool) { customPresses++ })
				},
			}).Style(s.Size(s.Fill))
		}, testkit.WithSize(380, 160), testkit.WithReduceMotion(true))

		center := func(name string) ui.Point { return h.MustAccessByRole(ui.RoleColumnHeader, name).Bounds.Center() }
		a0, b0, c0 := center("A").X, center("B").X, center("C").X
		start := center("A")
		h.Press(start, 0)
		h.MoveTo(center("C"))
		h.CancelPress()
		if len(layout.Peek().Order) != 0 || center("A").X != a0 || center("B").X != b0 || center("C").X != c0 {
			t.Fatalf("custom OnPress cancel mutated order: layout=%v pos=(%v,%v,%v)",
				layout.Peek().Order, center("A").X, center("B").X, center("C").X)
		}
		if customPresses == 0 {
			t.Fatal("custom HeaderCell OnPress handler was not preserved")
		}

		h.Press(start, 0)
		h.MoveTo(center("C"))
		h.Release(start)
		if len(layout.Peek().Order) != 0 || center("A").X != a0 || center("B").X != b0 || center("C").X != c0 {
			t.Fatalf("custom OnPress return-to-origin mutated order: layout=%v pos=(%v,%v,%v)",
				layout.Peek().Order, center("A").X, center("B").X, center("C").X)
		}
	})

	t.Run("disabled-mid-drag-release", func(t *testing.T) {
		cols := []ui.TableColumn{{Title: "A", Width: 100}, {Title: "B", Width: 100}, {Title: "C", Width: 100}}
		layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
		disabled := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			table.Table([]int{0}, strconv.Itoa, cols, func(int, int) {}, table.Options{
				Layout: layout,
			}).Disabled(disabled).Style(s.Size(s.Fill)).OnChange(func() { changes++ })
		}, testkit.WithSize(380, 160), testkit.WithReduceMotion(true))

		center := func(name string) ui.Point { return h.MustAccessByRole(ui.RoleColumnHeader, name).Bounds.Center() }
		a0, b0, c0 := center("A").X, center("B").X, center("C").X
		end := center("C")
		h.Press(center("A"), 0)
		h.MoveTo(end)
		disabled.Set(true)
		h.Frame()
		h.Release(end)
		if len(layout.Peek().Order) != 0 {
			t.Fatalf("disabled mid-drag release mutated host order: %v", layout.Peek().Order)
		}
		if center("A").X != a0 || center("B").X != b0 || center("C").X != c0 {
			t.Fatalf("disabled mid-drag release left reordered headers: A=%v B=%v C=%v (want %v %v %v)",
				center("A").X, center("B").X, center("C").X, a0, b0, c0)
		}
		_ = changes
	})
}
