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
	if find("Detail second").Y >= find("first").Y || find("Detail first").Y <= find("first").Y {
		t.Fatal("details did not follow sorted keys")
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
