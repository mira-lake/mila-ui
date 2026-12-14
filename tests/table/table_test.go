package table_test

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableHostRowsColumnsAndCellState(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"a", "b", "c"}, nil)
	colsSig := ui.NewSignalFunc([]ui.TableColumn{
		{ID: "name", Title: "Name", Width: 160, Sortable: true},
		{ID: "note", Title: "Note", Width: 140, Sortable: true},
	}, nil)
	selected := ui.NewSet[string]()
	sort := ui.NewSignal(ui.SortOrder{})
	layout := ui.NewSignalFunc(ui.TableLayout{
		Order:  []string{"note", "name"},
		Widths: map[string]float32{"name": 190},
	}, ui.TableLayout.Equal)
	colVer := ui.NewSignal(0)
	checkedMap := map[string]*ui.Signal[bool]{}
	checkSig := func(id string) *ui.Signal[bool] {
		if sig, ok := checkedMap[id]; ok {
			return sig
		}
		sig := ui.NewSignal(false)
		checkedMap[id] = sig
		return sig
	}

	headerAction := ""
	headerCalls := map[string]int{}
	h := testkit.New(t, func() {
		ui.DynamicOn(colVer.Get, func(_ int) {
			cols := colsSig.Peek()
			headerCalls = map[string]int{}
			table.Table(rows, func(r string) string { return r }, cols, func(row string, col int) {
				id := row + "/" + cols[col].ID
				ui.Column().Children(func() {
					ui.Text(id)
					ui.Checkbox(checkSig(id), "Check "+id)
				})
			}, table.Options{
				Label:  prop.Str("Records"),
				Layout: layout,
				Sort:   sort,
				HeaderCell: func(header ui.Element, col int) {
					if !header.Valid() {
						t.Fatal("header callback received an expired element")
					}
					id := cols[col].ID
					headerCalls[id] = col
					ui.Button("Header action " + id).OnClick(func() { headerAction = id })
				},
			}).SelectMany(selected).KeepOffset(true).Style(s.Height(260))
		})
	}, testkit.WithSize(640, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	a := h.MustAccessByRole(ui.RoleTable, "Records")
	if a.Bounds.H != 260 || !a.Multiselectable {
		t.Fatalf("returned element lost native table configuration: %+v", a)
	}
	h.MustClick("b/name")
	h.MustClick("Check b/note")
	if selected.PeekLen() != 1 || !selected.PeekHas("b") {
		t.Fatalf("cell action changed native selection: len=%d hasB=%v", selected.PeekLen(), selected.PeekHas("b"))
	}

	// Replace and reorder rows and columns. Retained state follows row and column IDs.
	rows.Set([]string{"c", "a", "b", "d"})
	oldCols := colsSig.Peek()
	nextCols := []ui.TableColumn{oldCols[1], oldCols[0]}
	nextCols[1].Title = "Renamed"
	nextCols[1].Width = 90
	colsSig.Set(nextCols)
	colVer.Set(1)
	h.Frame()

	if selected.PeekLen() != 1 || !selected.PeekHas("b") {
		t.Fatalf("replacement lost selected identity: len=%d", selected.PeekLen())
	}
	if cb, ok := h.AccessByRole(ui.RoleCheckBox, "Check b/note"); !ok || !cb.Checked {
		t.Fatalf("cell-local state did not follow both stable IDs: %+v, present=%v", cb, ok)
	}
	for id, want := range map[string]int{"note": 0, "name": 1} {
		if got, ok := headerCalls[id]; !ok || got != want {
			t.Fatalf("header %q received supplied index %d, want %d (present=%v)", id, got, want, ok)
		}
	}
	name := h.MustAccessByRole(ui.RoleColumnHeader, "Renamed")
	note := h.MustAccessByRole(ui.RoleColumnHeader, "Note")
	if name.Bounds.W != 190 || note.Bounds.X >= name.Bounds.X {
		t.Fatalf("native persisted layout no longer follows IDs: name=%+v note=%+v", name, note)
	}

	h.MustClick("Header action note")
	if headerAction != "note" || sort.Peek() != (ui.SortOrder{}) {
		t.Fatalf("independent header action also sorted: action=%q sort=%+v", headerAction, sort.Peek())
	}
	h.ClickAt(pt(name.Bounds.X+4, name.Bounds.Y+name.Bounds.H/2))
	if sort.Peek() != (ui.SortOrder{Column: "name"}) || !slices.Equal(rows.Peek(), []string{"c", "a", "b", "d"}) {
		t.Fatalf("header must request sort without reordering host data: sort=%+v rows=%v", sort.Peek(), rows.Peek())
	}
	if renamed := h.MustAccessByRole(ui.RoleColumnHeader, "Renamed"); renamed.Sort != ui.SortAscending {
		t.Fatalf("native sort accessibility lost: %+v", renamed)
	}

	// Replacing a column's identity renders the new column cleanly.
	cols2 := slices.Clone(colsSig.Peek())
	cols2[0] = ui.TableColumn{ID: "extra", Title: "Extra", Width: 120}
	colsSig.Set(cols2)
	colVer.Set(2)
	h.Frame()
	if !h.HasText("b/extra") || h.HasText("b/note") {
		t.Fatal("column replacement was not reflected")
	}
	if cb, ok := h.AccessByRole(ui.RoleCheckBox, "Check b/extra"); !ok || cb.Checked {
		t.Fatalf("new column inherited removed column state: %+v, present=%v", cb, ok)
	}
	rows.Set([]string{"b", "e"})
	h.Frame()
	if !selected.PeekHas("b") || !h.HasText("e/extra") {
		t.Fatal("row replacement lost selection or new row")
	}
}

func TestTableParentDisabledAndIndependentActions(t *testing.T) {
	rows := []string{"Alpha", "Beta"}
	selection := ui.NewSet[string]()
	sort := ui.NewSignal(ui.SortOrder{})
	disabled := ui.NewSignal(true)
	checked := ui.NewSignal(false)
	actions := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			table.Table(rows, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 300, Sortable: true},
			}, func(row string, _ int) {
				ui.Text(row)
				if row == "Alpha" {
					ui.Button("Open").OnClick(func() { actions++ })
					ui.Checkbox(checked, "Check Alpha")
				}
			}, table.Options{Label: prop.Str("Records"), Sort: sort}).
				SelectMany(selection).
				Style(s.Height(200))
		})
	}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	for _, label := range []string{"Name", "Alpha", "Open", "Check Alpha"} {
		h.Click(label)
	}
	if actions != 0 || checked.Peek() || selection.PeekLen() != 0 || sort.Peek() != (ui.SortOrder{}) {
		t.Fatalf("disabled parent accepted input: actions=%d checked=%v selection=%d sort=%+v", actions, checked.Peek(), selection.PeekLen(), sort.Peek())
	}
	if a := h.MustAccessByRole(ui.RoleButton, "Open"); !a.Disabled {
		t.Fatalf("disabled action accessibility lost: %+v", a)
	}

	disabled.Set(false)
	h.Frame()
	h.MustClick("Open")
	h.MustClick("Check Alpha")
	if actions != 1 || !checked.Peek() || selection.PeekLen() != 0 {
		t.Fatalf("cell actions also chose their row: actions=%d checked=%v selection=%d", actions, checked.Peek(), selection.PeekLen())
	}
	h.MustClick("Beta")
	h.Key(0, ui.KeyHome)
	if selection.PeekLen() != 1 || !selection.PeekHas("Alpha") || actions != 1 {
		t.Fatalf("native row keyboard ownership lost: actions=%d hasAlpha=%v", actions, selection.PeekHas("Alpha"))
	}
	h.HoldModifiers(ui.Cmd)
	h.MustClick("Beta")
	h.HoldModifiers(0)
	if selection.PeekLen() != 2 || !selection.PeekHas("Alpha") || !selection.PeekHas("Beta") {
		t.Fatalf("native modifier selection replaced the first row: len=%d", selection.PeekLen())
	}
}

func TestTableMenusUseCurrentSuppliedIndexes(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"a", "b"}, nil)
	colsSig := ui.NewSignalFunc([]ui.TableColumn{
		{ID: "name", Title: "Name", Width: 160},
		{ID: "note", Title: "Note", Width: 160},
	}, nil)
	colVer := ui.NewSignal(0)
	layout := ui.NewSignalFunc(ui.TableLayout{Order: []string{"note", "name"}}, ui.TableLayout.Equal)
	header, cell := "", ""

	h := testkit.New(t, func() {
		ui.DynamicOn(colVer.Get, func(_ int) {
			cols := colsSig.Peek()
			table.Table(rows, func(r string) string { return r }, cols, func(row string, col int) {
				ui.Text(row + "/" + cols[col].ID)
			}, table.Options{Label: prop.Str("Records"), Layout: layout}).
				HeaderMenu(func(m *ui.Menu, col int) {
					if col == -1 {
						m.Item("Inspect header area").OnClick(func() { header = "blank" })
						return
					}
					id := cols[col].ID
					m.Item("Inspect column").OnClick(func() { header = id })
				}).
				CellMenu(func(m *ui.Menu, row string, col int) {
					id := row + "/" + cols[col].ID
					m.Item("Inspect record").OnClick(func() { cell = id })
				}).
				Style(s.Height(200))
		})
	}, testkit.WithSize(400, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	rows.Set([]string{"b", "a"})
	oldCols := colsSig.Peek()
	colsSig.Set([]ui.TableColumn{oldCols[1], oldCols[0]})
	colVer.Set(1)
	h.Frame()

	h.RightClick("Name")
	h.ChooseMenuItem("Inspect column")
	if header != "name" {
		t.Fatalf("header menu used visual or obsolete supplied index: %q", header)
	}
	name := h.MustFind("Name")
	h.RightClickAt(pt(370, name.Y+name.H/2))
	h.ChooseMenuItem("Inspect header area")
	if header != "blank" {
		t.Fatalf("blank header menu did not receive its own action: %q", header)
	}
	h.RightClick("b/note")
	h.ChooseMenuItem("Inspect record")
	if cell != "b/note" {
		t.Fatalf("cell menu used visual or obsolete supplied indexes: %q", cell)
	}
}

func TestTableEmptyHeaderAndRemount(t *testing.T) {
	items := ui.NewSignalFunc([]string{}, nil)
	shown := ui.NewSignal(true)
	message := ui.NewSignal("No records")
	cells := 0

	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			table.Table(items, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Name"},
			}, func(row string, _ int) {
				cells++
				ui.Text(row)
			}, table.Options{
				Label:        prop.Str("Records"),
				EmptyMessage: message.Get,
			}).Style(s.Height(180))
		})
	}, testkit.WithSize(400, 260), testkit.WithMode(theme.AppearanceLight))

	head := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
	empty := h.MustAccessByRole(ui.RoleStatus, "No records")
	if cells != 0 || empty.Bounds.Y <= head.Bounds.Y+head.Bounds.H || empty.Bounds.Y+empty.Bounds.H > 180 {
		t.Fatalf("empty table obscured its native header/viewport: head=%+v empty=%+v cells=%d", head, empty, cells)
	}

	items.Set([]string{"Alpha"})
	h.Frame()
	if !h.HasText("Alpha") || h.HasText("No records") || cells == 0 {
		t.Fatal("empty overlay survived host data replacement")
	}

	shown.Set(false)
	h.Frame()
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("unmounted table requests idle frames/timers: req=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
	}

	items.Set(nil)
	message.Set("")
	shown.Set(true)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "暂无数据"); !ok || !h.HasText("Name") {
		t.Fatalf("remounted table lost its default empty state or header: texts=%v", h.Texts())
	}
}

func TestTableViewportWorkAndIdle(t *testing.T) {
	const count = 10000
	items := make([]int, count)
	for i := range items {
		items[i] = i
	}
	columns := make([]ui.TableColumn, 12)
	for col := range columns {
		columns[col] = ui.TableColumn{ID: fmt.Sprint(col), Title: fmt.Sprintf("Field %d", col), Width: 120}
	}
	built := map[int]int{}
	var tbl *ui.TableElement[int, string]

	h := testkit.New(t, func() {
		tbl = table.Table(items, func(r int) string { return strconv.Itoa(r) }, columns, func(row, col int) {
			built[row]++
			ui.Text(fmt.Sprintf("%d/%d", row, col)).Style(s.Height(30))
		}, table.Options{Label: prop.Str("Records")}).KeepOffset(true).Style(s.Height(240))
	}, testkit.WithSize(390, 320), testkit.WithMode(theme.AppearanceLight))

	for _, target := range []int{0, 5000, 9990} {
		built = map[int]int{}
		tbl.Rows.ScrollTo(target, s.Start)
		h.Frame()
		first, last := tbl.Rows.Visible()
		if last <= first || last-first > 24 {
			t.Fatalf("target %d materialized %d..%d rows", target, first, last)
		}
		if target > 0 && built[target] != len(columns) {
			t.Fatalf("target %d built %d cells, want all %d supplied fields", target, built[target], len(columns))
		}
	}
	h.Scroll(pt(180, 120), 1500, 0)
	h.Frame()
	last := h.MustAccessByRole(ui.RoleColumnHeader, "Field 11")
	if last.Bounds.W == 0 || last.Bounds.X < 0 || last.Bounds.X+last.Bounds.W > 390 {
		t.Fatalf("last supplied column is not reachable: %+v", last)
	}
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("stationary table keeps requesting frames/timers: req=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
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
			layout := ui.NewSignalFunc(ui.TableLayout{Widths: test.widths}, ui.TableLayout.Equal)
			h := testkit.New(t, func() {
				table.Table([]int{0}, func(r int) string { return strconv.Itoa(r) }, columns, func(_ int, col int) {
					ui.Text([]string{"Alpha", "Ready"}[col])
				}, table.Options{Label: prop.Str("Records"), Layout: layout}).Style(s.Height(160))
			}, testkit.WithSize(310, 200), testkit.WithMode(theme.AppearanceLight))

			header := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
			if !(header.Bounds.W >= 16 && header.Bounds.W <= 200) || !h.HasText("Alpha") || !h.HasText("Ready") {
				t.Fatalf("nonfinite width stranded content: header=%+v, text=%v", header.Bounds, h.Texts())
			}
			if test.widths != nil {
				if !math.IsNaN(float64(test.widths["name"])) || layout.Peek().Widths["note"] != 110 {
					t.Fatal("repair changed the original width map or lost an unrelated saved width")
				}
			}
		})
	}
}

func TestTableNilAndConstantClosureInputs(t *testing.T) {
	var nilItemsSig *ui.Signal[[]string]
	reduced := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				table.Table[string](nilItemsSig, func(r string) string { return r }, []ui.TableColumn{
					{ID: "name", Title: "Name", Width: 120},
				}, nil, table.Options{
					Label:                 prop.Str("NilSignal"),
					EmptyMessage:          prop.Str("Empty"),
					SubtleSelection:       prop.True,
					HideSortColumnSurface: prop.True,
				}).Style(s.Height(100))
			})

			table.Table[string](func() []string { return []string{"One"} }, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 120},
			}, func(row string, _ int) { ui.Text(row) }, table.Options{
				Label: prop.Str("ConstClosure"),
			}).Style(s.Height(100))
		})
	}, testkit.WithSize(320, 240), testkit.WithMode(theme.AppearanceDark))

	if !h.HasText("Empty") || !h.HasText("One") {
		t.Fatalf("missing expected texts: %v", h.Texts())
	}
}
