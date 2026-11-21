package gallery

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func TestSortableTableSelectionOrderAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-01")
	tt := ui.NewTester(s.View, 1440, 1000)
	d := s.Tables.demo(false)
	saveTableEvidence(t, tt, "table-gallery.png")
	if !tt.HasText("项目进展") || !tt.HasText("Aurora redesign") {
		t.Fatal("table is not in its registered detail")
	}
	d.Reduced = true
	tt.Frame()
	mustClick(t, tt, "Aurora redesign")
	if !d.Selected.Has("aurora") {
		t.Fatal("row click lost original selection ID")
	}
	mustClick(t, tt, "评分")
	tt.Advance(80 * time.Millisecond)
	saveTableEvidence(t, tt, "table-sorted.png")
	if d.Rows[0].ID != "cinder" || !d.Selected.Has("aurora") {
		t.Fatal("ascending score sort lost data or selection")
	}
	mustClick(t, tt, "评分")
	if d.Rows[0].ID != "docs" || !d.Selected.Has("aurora") {
		t.Fatal("descending score sort lost data or selection")
	}
	mustClick(t, tt, "Aurora redesign")
	tt.Key(0, ui.KeyDown)
	if d.Selected.Len() != 1 || !d.Selected.Has("billing") {
		t.Fatal("native keyboard selection failed")
	}
	mustClick(t, tt, "清除选择")
	if d.Selected.Len() != 0 {
		t.Fatal("clear selection failed")
	}
	// A module preview and catalogue card have independent retained models.
	if s.Tables.demo(true).Sort.Column != "" || s.Tables.demo(true).Selected.Len() != 0 {
		t.Fatal("detail modified preview state")
	}
	s.RestoreBrowserLocation("#components/module/table")
	tt.Frame()
	if !tt.HasText("Sortable Data Table") || !tt.HasText("项目进展") {
		t.Fatal("module showcase missing the live table")
	}
	s.RestoreBrowserLocation("#components/Table-01")
	tt.Frame()
	tt.Advance(time.Second)
	if d.Sort.Column != "score" || !d.Sort.Descending {
		t.Fatal("navigation reset ordering")
	}
	if tt.FramePending() {
		t.Fatal("idle table keeps rebuilding")
	}
}

func TestSortableTableNarrowAndEvidence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d := newTableDemo()
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(uitheme.Theme(dark))
			ui.Column(c).Fill().Padding(24).Children(func() { renderTable(c, d, false) })
		}, 1040, 440)
		saveTableEvidence(t, tt, map[bool]string{false: "table-light", true: "table-dark"}[dark]+".png")
		// Each window owns its own native ListState.
		d = newTableDemo()
		// The field beyond the narrow viewport remains reachable through native scrolling.
		narrow := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(uitheme.Theme(dark))
			ui.Column(c).Fill().Padding(12).Children(func() { renderTable(c, d, false) })
		}, 390, 440)
		narrow.Scroll(150, 150, 700, 0)
		if r, ok := narrow.Find("评分"); !ok || r.X < 0 || r.X+r.W > 390 {
			t.Fatalf("last header unreachable in narrow table: %+v", r)
		}
		saveTableEvidence(t, narrow, map[bool]string{false: "table-narrow-light", true: "table-narrow-dark"}[dark]+".png")
	}
}

func TestTableSourceCacheDoesNotRebuildDuringMovement(t *testing.T) {
	d := newTableDemo()
	before := tableCode(d)
	d.Sort = ui.SortOrder{Column: "score"}
	d.prepare()
	d.Selected.Add("aurora")
	if allocations := testing.AllocsPerRun(20, func() { tableCode(d) }); allocations != 0 {
		t.Fatalf("unchanged usage allocates %v times", allocations)
	}
	if got := tableCode(d); got != before {
		t.Fatal("value changes regenerated unchanged usage")
	}
	d.Reduced = true
	if tableCode(d) == before {
		t.Fatal("motion option failed to update matching usage")
	}
}

func TestTableHostOnlyReordersWhenSortChanges(t *testing.T) {
	d := newTableDemo()
	tt := ui.NewTester(func(c *ui.Context) { renderTable(c, d, false) }, 1040, 440)
	first := &d.Rows[0]
	for range 3 {
		tt.Frame()
	}
	if &d.Rows[0] != first || d.List.HeaderCell != nil {
		t.Fatal("unchanged caller rebuilt its row snapshot or retained its build callback")
	}
	d.Sort = ui.SortOrder{Column: "score"}
	tt.Frame()
	if d.Rows[0].ID != "cinder" || &d.Rows[0] == first {
		t.Fatal("sort change did not derive a new ordered snapshot")
	}
	first = &d.Rows[0]
	for range 3 {
		tt.Frame()
	}
	if &d.Rows[0] != first || d.List.HeaderCell != nil {
		t.Fatal("sort/motion rebuild repeated host sorting or retained its build callback")
	}
	// A data edit unrelated to order must not sort or replace the supplied
	// snapshot on its own; real source replacement remains host-owned.
	d.Selected.Add("aurora")
	tt.Frame()
	if &d.Rows[0] != first || !d.Selected.Has("aurora") {
		t.Fatal("selection rebuild replaced host data")
	}
	d.Sort = ui.SortOrder{}
	tt.Frame()
	if !slices.EqualFunc(d.Rows, d.source, func(a, b tableProject) bool { return a.ID == b.ID }) {
		t.Fatal("clearing the requested sort did not restore supplied order")
	}
}

func saveTableEvidence(t *testing.T, tt *ui.Tester, name string) {
	saveNativeEvidence(t, tt, os.Getenv("MILA_TABLE_EVIDENCE"), name)
}

func saveNativeEvidence(t *testing.T, tt *ui.Tester, dir, name string) {
	t.Helper()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, tt.Image()); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSortableTableMotionAndStop(t *testing.T) {
	d := newTableDemo()
	if !motion.SetRowMotion(&d.List, false) {
		t.Skip("row movement requires the explicit enhanced SDK")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(uitheme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() { renderTable(c, d, false) })
	}, 1040, 440)
	before, _ := tt.Find("Aurora redesign")
	mustClick(t, tt, "评分")
	tt.Advance(80 * time.Millisecond)
	during, _ := tt.Find("Aurora redesign")
	saveTableEvidence(t, tt, "table-motion-80ms.png")
	tt.Advance(time.Second)
	after, _ := tt.Find("Aurora redesign")
	if during.Y <= before.Y || during.Y >= after.Y {
		t.Fatalf("gallery row did not travel between endpoints: before=%+v during=%+v after=%+v", before, during, after)
	}
	mustClick(t, tt, "评分")
	tt.Advance(48 * time.Millisecond)
	d.Reduced = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reducing motion did not stop the row spring")
	}
	saveTableEvidence(t, tt, "table-motion-stopped.png")
}

func TestSortableTableActiveColumnSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d := newTableDemo()
		d.Reduced = true
		if !motion.SetRowMotion(&d.List, true) {
			t.Skip("full-column appearance requires the enhanced SDK")
		}
		theme := uitheme.Theme(dark)
		tok := uitheme.TokensFor(theme)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme)
			ui.Column(c).Fill().Padding(24).Children(func() { renderTable(c, d, false) })
		}, 1040, 440)
		rgba := func(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
		check := func(active string, selected bool) {
			t.Helper()
			tt.Move(1030, 430)
			row, ok := tt.Find(d.Rows[0].Name)
			if !ok {
				t.Fatal("missing row")
			}
			for _, name := range []string{"项目", "评分"} {
				header, ok := tt.Find(name)
				if !ok {
					t.Fatal("missing header")
				}
				want := theme.Background
				if name == active {
					want = theme.Surface
				}
				image := tt.Image()
				if got := image.RGBAAt(int(header.X+4), int(header.Y+header.H/2)); got != rgba(want) {
					t.Fatalf("header %s background=%v want=%v", name, got, want)
				}
				if selected {
					want = uitheme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
				}
				got, expected := image.RGBAAt(int(header.X+4), int(row.Y+row.H/2)), rgba(want)
				if selected {
					// Source-over compositing can round one channel down or up in the renderer.
					for _, pair := range [][2]uint8{{got.R, expected.R}, {got.G, expected.G}, {got.B, expected.B}} {
						if int(max(pair[0], pair[1]))-int(min(pair[0], pair[1])) > 1 {
							t.Fatalf("chosen body %s background=%v want=%v", name, got, expected)
						}
					}
				} else if got != expected {
					t.Fatalf("body %s background=%v want=%v", name, got, expected)
				}
			}
		}
		check("", false)
		mustClick(t, tt, "评分")
		check("评分", false)
		saveTableEvidence(t, tt, map[bool]string{false: "table-sorted-column-light", true: "table-sorted-column-dark"}[dark]+".png")
		mustClick(t, tt, "项目")
		check("项目", false)
		saveTableEvidence(t, tt, map[bool]string{false: "table-sorted-project-light", true: "table-sorted-project-dark"}[dark]+".png")
		mustClick(t, tt, d.Rows[0].Name)
		check("项目", true)
	}
}

func TestSortableTableExplicitChecksOriginalOrderAndEmpty(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-01")
	d := s.Tables.demo(false)
	d.Reduced = true
	tt := ui.NewTester(s.View, 1440, 1100)
	mustClick(t, tt, "选择 Aurora redesign")
	mustClick(t, tt, "选择 Billing migration")
	if d.Selected.Len() != 2 {
		t.Fatal("second checkbox replaced the first choice")
	}
	mustClick(t, tt, "全选项目")
	if d.Selected.Len() != len(d.Rows) {
		t.Fatal("mixed header did not select all supplied rows")
	}
	mustClick(t, tt, "全选项目")
	if d.Selected.Len() != 0 {
		t.Fatal("checked header did not clear all rows")
	}
	tt.Key(0, ui.KeySpace)
	if d.Selected.Len() != len(d.Rows) {
		t.Fatal("header Space did not select all once")
	}
	mustClick(t, tt, "选择 Aurora redesign")
	tt.Key(0, ui.KeySpace)
	if d.Selected.Len() != len(d.Rows) {
		t.Fatal("row checkbox Space toggled twice")
	}
	mustClick(t, tt, "评分")
	if d.Rows[0].ID != "cinder" || d.Selected.Len() != len(d.Rows) {
		t.Fatal("sort lost checked IDs")
	}
	saveTableEvidence(t, tt, "table-explicit-checks.png")
	mustClick(t, tt, "恢复原序")
	if d.Sort.Column != "" || d.Rows[0].ID != "aurora" || d.Rows[2].ID != "mobile" || d.Rows[3].ID != "cinder" || d.Selected.Len() != len(d.Rows) {
		t.Fatal("reset failed to restore supplied order and checks")
	}
	mustClick(t, tt, "演示空数据")
	if !d.Empty || d.Selected.Len() != 0 || !tt.HasText("暂无数据") || !strings.Contains(tableCode(d), "rows = nil") {
		t.Fatal("empty snapshot, selection or usage diverged")
	}
	saveTableEvidence(t, tt, "table-empty-state.png")
	mustClick(t, tt, "演示空数据")
	if d.Empty || !tt.HasText("Aurora redesign") || !strings.Contains(tableCode(d), "HideLabel: true") {
		t.Fatal("restoring data lost checkbox configuration")
	}
}
