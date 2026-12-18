package table_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestDetailTableFollowsKeysAndSpansColumns(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"first", "second", "third"}, nil)
	open := ui.NewSet[string]()
	h := testkit.New(t, func() {
		table.DetailTable(rows, func(k string) string { return k }, []ui.TableColumn{{Title: "Name", Width: 140}, {Title: "Value"}}, func(id string, col int) {
			if col == 0 {
				button.Button(id, button.Options{}).Expanded(func() bool { return open.Has(id) }).OnClick(func() { open.Toggle(id) })
			} else {
				ui.Text("Value " + id)
			}
		}, table.DetailOptions[string]{Expanded: open, Detail: func(id string) {
			ui.Text("Detail " + id).Style(s.Width(s.Fill))
			ui.Text("Notes " + id)
		}}).Style(s.Size(s.Fill))
	}, testkit.WithSize(520, 400))
	find := func(label string) ui.Rect {
		r, ok := h.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return r
	}
	h.ClickRect(find("first"))
	h.Advance(time.Second)
	if find("Detail first").W < 400 || find("Notes first").Y >= find("second").Y {
		t.Fatal("not a full-width panel after first row")
	}
	h.ClickRect(find("second"))
	h.Advance(time.Second)
	rows.Set([]string{"second", "first", "third"})
	h.Frame()
	h.Advance(time.Second)
	if !open.PeekHas("first") || !open.PeekHas("second") || open.PeekLen() != 2 {
		t.Fatal("reordering changed the expanded keys")
	}
	var lastY float32
	for _, label := range []string{"second", "Detail second", "Notes second", "first", "Detail first", "Notes first", "third"} {
		y := find(label).Y
		if y <= lastY {
			t.Fatalf("misplaced %q after reorder: y=%g, previous y=%g", label, y, lastY)
		}
		lastY = y
	}
	rows.Set([]string{"first", "third"})
	h.Frame()
	h.Advance(time.Second)
	if _, ok := h.Find("Detail second"); ok || !open.PeekHas("second") {
		t.Fatal("stale detail or lost host state")
	}
	h.ClickRect(find("first"))
	h.Advance(time.Second)
	if _, ok := h.Find("Detail first"); ok {
		t.Fatal("collapse left panel mounted")
	}
}

func TestDetailTablePanelsScrollAwayAndResize(t *testing.T) {
	rows := benchmarkTableRows(250)
	open := ui.NewSet(rows[0].id)
	h := testkit.New(t, func() {
		table.DetailTable(rows, func(r tableBenchRow) string { return r.id }, benchmarkTableColumns(), renderTableBenchCell,
			table.DetailOptions[tableBenchRow]{Expanded: open, Detail: func(r tableBenchRow) {
				ui.Text("Inline " + r.name).Style(s.Width(s.Fill))
			}}).Style(s.Size(s.Fill))
	}, testkit.WithSize(640, 240))
	h.Resize(800, 240)
	h.Advance(time.Second)
	r, ok := h.Find("Inline Service 0000")
	if !ok || r.W < 750 || r.X+r.W > 800 {
		t.Fatalf("resized panel %v", r)
	}
	h.Scroll(pt(180, 130), 0, 750)
	h.Advance(time.Second)
	if r, ok := h.Find("Inline Service 0000"); ok && r.Y+r.H > 0 && r.Y < 240 {
		t.Fatalf("detail stuck to the viewport at %v", r)
	}
	if _, ok := h.Find("Service 0000"); ok {
		t.Fatal("scroll never moved the first record away")
	}
}

func TestDetailTableReplacesOpenSetAndUpdatesSameKey(t *testing.T) {
	type record struct{ id, name string }
	rows := ui.NewSignalFunc([]record{{"a", "Sun"}, {"ra", "Moon"}}, nil)
	open := ui.NewSet("a")
	h := testkit.New(t, func() {
		table.DetailTable(rows, func(r record) string { return r.id }, []ui.TableColumn{{Title: "Name"}},
			func(r record, _ int) { ui.Text(r.name) }, table.DetailOptions[record]{
				Expanded: open, Detail: func(r record) { ui.Text("Details " + r.name) },
			}).Style(s.Size(s.Fill))
	}, testkit.WithSize(420, 320))
	open.Replace("ra")
	h.Advance(time.Second)
	if !h.HasText("Details Moon") || h.HasText("Details Sun") {
		t.Fatalf("replacing open keys: %v", h.Texts())
	}
	rows.Set([]record{{"a", "Sun"}, {"ra", "Stars"}})
	h.Advance(time.Second)
	if !h.HasText("Details Stars") || h.HasText("Details Moon") {
		t.Fatalf("updating a record: %v", h.Texts())
	}
}

func BenchmarkDetailTableToggle(b *testing.B) {
	rows := benchmarkTableRows(10000)
	open := ui.NewSet[string]()
	tt := ui.NewTester(func() {
		table.DetailTable(rows, func(r tableBenchRow) string { return r.id }, benchmarkTableColumns(), renderTableBenchCell,
			table.DetailOptions[tableBenchRow]{Expanded: open, Detail: func(r tableBenchRow) { ui.Text(r.metric) }}).Style(s.Size(s.Fill))
	}, 660, 300)
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		open.Toggle(rows[0].id)
		tt.Frame()
	}
}

func TestDetailTableKeepsMountedCellsAndPanelsDuringReorder(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"a", "b", "c"}, nil)
	open := ui.NewSet("a")
	sort := ui.NewSignal(ui.SortOrder{})
	var cells, panels int
	h := testkit.New(t, func() {
		columns := []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}, {ID: "other", Title: "Other", Sortable: true}}
		table.DetailTable(rows, func(r string) string { return r }, columns, func(r string, col int) {
			if r == "a" && col == 0 {
				cells++
			}
			ui.Text(r)
		}, table.DetailOptions[string]{
			Table: table.Options{Sort: sort}, Expanded: open,
			Detail: func(r string) {
				if r == "a" {
					panels++
				}
				ui.Text("Panel " + r).Style(s.Width(s.Fill))
			},
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(520, 410))
	h.MoveTo(ui.Point{X: 0, Y: 400})
	h.Advance(time.Second)
	background := func() [4]uint32 {
		t.Helper()
		panel, ok := h.Find("Panel a")
		if !ok {
			t.Fatal("detail is missing")
		}
		r, g, b, a := h.Image().At(int(panel.X+panel.W-20), int(panel.Y+panel.H/2)).RGBA()
		return [4]uint32{r, g, b, a}
	}
	initial := background()
	sort.Set(ui.SortOrder{Column: "name"})
	h.Advance(time.Second)
	if got := background(); got != initial {
		t.Errorf("sort column color leaked into detail: %v -> %v", initial, got)
	}
	open.Add("b")
	h.Advance(time.Second)
	if cells != 1 || panels != 1 {
		t.Errorf("opening another row remounted cells or panel: %d/%d", cells, panels)
	}
	rows.Set([]string{"b", "a", "c"})
	h.Advance(time.Second)
	if cells != 1 || panels != 1 {
		t.Fatalf("sorting remounted cells or panel: %d/%d", cells, panels)
	}
}

func TestFitContentFollowsRowsAndLeavesScrollingToPage(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"A", "B", "C", "D", "E", "F"}, nil)
	open := ui.NewSet[string]()
	height := ui.NewSignal(float32(64))
	page := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(page).Style(s.Size(s.Fill)).Children(func() {
			table.DetailTable(rows, func(id string) string { return id }, []ui.TableColumn{{Title: "Name"}},
				func(id string, _ int) { ui.Text("Row " + id) },
				table.DetailOptions[string]{
					Table: table.Options{FitContent: true}, Expanded: open,
					Detail: func(id string) { ui.Text("Panel " + id).Style(s.Height(height.Get)) },
				})
			ui.Text("Next section")
		})
	}, testkit.WithSize(450, 188), testkit.WithReduceMotion(true))
	box := func(text string) ui.Rect {
		t.Helper()
		r, ok := h.Find(text)
		if !ok {
			t.Fatalf("missing %q in %v", text, h.Texts())
		}
		return r
	}
	after := func() float32 {
		t.Helper()
		h.SettleFrames(5)
		end, next := box("Row F"), box("Next section")
		if gap := next.Y - end.Y - end.H; gap < 0 || gap > 20 {
			t.Fatalf("last row and following section out of flow: %v %v", end, next)
		}
		return next.Y
	}
	base := after()
	open.Add("B")
	open.Add("D")
	expanded := after()
	if expanded < base+2*height.Peek() {
		t.Fatalf("panels did not grow the page: %v -> %v", base, expanded)
	}
	height.Set(128)
	if delta := after() - expanded; delta != 128 {
		t.Fatalf("resized panels changed height by %v, want 128", delta)
	}
	rows.Set([]string{"C", "A", "E", "D", "B", "F"})
	after()
	if box("Panel B").Y < box("Row B").Y || box("Panel B").Y > box("Row F").Y {
		t.Fatal("sorting detached a panel")
	}
	h.Scroll(pt(76, 55), 0, 96)
	h.Advance(time.Second)
	if page.Y() <= 0 || box("Name").Y >= 0 {
		t.Fatal("the table captured vertical scrolling")
	}
	page.ScrollTo(0, 0)
	h.SettleFrames(3)
	open.Clear()
	if got := after(); got != base {
		t.Fatalf("height after closing: %v, want %v", got, base)
	}
	rows.Set([]string{"F"})
	if after() >= base {
		t.Fatal("removed rows left a gap")
	}
	h.AssertZeroIdleRepaints(100)
}

func TestFitContentEmptyStateIsInFlow(t *testing.T) {
	rows := ui.NewSignalFunc([]string(nil), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			table.Table(rows, func(id string) string { return id }, []ui.TableColumn{{Title: "Name"}},
				func(id string, _ int) { ui.Text(id) },
				table.Options{FitContent: true, EmptyMessage: func() string { return "No entries" }})
			ui.Text("Next section")
		})
	}, testkit.WithSize(450, 320))
	for range 2 {
		h.SettleFrames(3)
		empty, ok := h.Find("No entries")
		next, found := h.Find("Next section")
		if !ok || !found || empty.H <= 0 || empty.Y+empty.H > next.Y {
			t.Fatalf("empty state overlaps following section: %v %v", empty, next)
		}
		rows.Set([]string{"Value"})
		h.SettleFrames(3)
		if !h.HasText("Value") || h.HasText("No entries") {
			t.Fatal("stale empty state")
		}
		rows.Set(nil)
	}
}
