package gallery

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func TestSortableTableSelectionOrderAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-01")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	d := s.Tables.demo(false)
	saveTableEvidence(t, tt, "table-gallery.png")
	if !tt.HasText("项目进展") || !tt.HasText("Aurora redesign") {
		t.Fatal("table is not in its registered detail")
	}
	d.Reduced.Set(true)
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
	if s.Tables.demo(true).Sort.Peek().Column != "" || s.Tables.demo(true).Selected.Len() != 0 {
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
	if d.Sort.Peek().Column != "score" || !d.Sort.Peek().Descending {
		t.Fatal("navigation reset ordering")
	}
	if tt.FrameRequested() {
		t.Fatal("idle table keeps rebuilding")
	}
}

func TestSortableTableNarrowAndEvidence(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d := newTableDemo()
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(uitheme.Theme(dark))
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24)).Children(func() { renderTable(d, false) })
		}, 1040, 440)
		saveTableEvidence(t, tt, map[bool]string{false: "table-light", true: "table-dark"}[dark]+".png")
		// Each window owns its own table state.
		d = newTableDemo()
		// The field beyond the narrow viewport remains reachable through native scrolling.
		narrow := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(uitheme.Theme(dark))
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderTable(d, false) })
		}, 390, 440)
		narrow.Scroll(ui.Point{X: 150, Y: 150}, 700, 0)
		if r, ok := narrow.Find("评分"); !ok || r.X < 0 || r.X+r.W > 390 {
			t.Fatalf("last header unreachable in narrow table: %+v", r)
		}
		saveTableEvidence(t, narrow, map[bool]string{false: "table-narrow-light", true: "table-narrow-dark"}[dark]+".png")
	}
}

func TestTableUsesCompiledExampleAcrossStateChanges(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.Tables.demo(false)
	want := compiledExample("Table-01")
	d.Sort.Set(ui.SortOrder{Column: "score"})
	d.prepare()
	d.Selected.Add("aurora")
	d.Reduced.Set(true)
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.tableSections()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("Table-01 (%s) expected static compiled example", lang)
		}
	}
}

func TestTableHostOnlyReordersWhenSortChanges(t *testing.T) {
	d := newTableDemo()
	tt := newGalleryTester(t, func() { renderTable(d, false) }, 1040, 440)
	first := &d.Rows[0]
	for range 3 {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleColumnHeader, "评分"); !ok || &d.Rows[0] != first || !tt.HasText("项目进展") {
		t.Fatal("unchanged caller rebuilt its row snapshot or lost its header")
	}
	d.Sort.Set(ui.SortOrder{Column: "score"})
	tt.Frame()
	if d.Rows[0].ID != "cinder" || &d.Rows[0] == first {
		t.Fatal("sort change did not derive a new ordered snapshot")
	}
	first = &d.Rows[0]
	for range 3 {
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleColumnHeader, "评分"); !ok || &d.Rows[0] != first || !tt.HasText("项目进展") {
		t.Fatal("sort/motion rebuild repeated host sorting or lost its header")
	}
	// A data edit unrelated to order must not sort or replace the supplied
	// snapshot on its own; real source replacement remains host-owned.
	d.Selected.Add("aurora")
	tt.Frame()
	if &d.Rows[0] != first || !d.Selected.Has("aurora") {
		t.Fatal("selection rebuild replaced host data")
	}
	d.Sort.Set(ui.SortOrder{})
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
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(uitheme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24)).Children(func() { renderTable(d, false) })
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
	d.Reduced.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("reducing motion did not stop the row spring")
	}
	saveTableEvidence(t, tt, "table-motion-stopped.png")
}

func TestSortableTableActiveColumnSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d := newTableDemo()
		d.Reduced.Set(true)
		theme := uitheme.Theme(dark)
		tok := uitheme.TokensFor(theme)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24)).Children(func() { renderTable(d, false) })
		}, 1040, 440)
		rgba := func(c style.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
		check := func(active string, selected bool) {
			t.Helper()
			tt.MoveTo(ui.Point{X: 1030, Y: 430})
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
	d.Reduced.Set(true)
	tt := newGalleryTester(t, s.View, 1440, 1100)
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
	if d.Sort.Peek().Column != "" || d.Rows[0].ID != "aurora" || d.Rows[2].ID != "mobile" || d.Rows[3].ID != "cinder" || d.Selected.Len() != len(d.Rows) {
		t.Fatal("reset failed to restore supplied order and checks")
	}
	mustClick(t, tt, "演示空数据")
	if !d.Empty.Peek() || d.Selected.Len() != 0 || !tt.HasText("暂无数据") {
		t.Fatal("empty snapshot or selection diverged")
	}
	saveTableEvidence(t, tt, "table-empty-state.png")
	mustClick(t, tt, "演示空数据")
	if d.Empty.Peek() || !tt.HasText("Aurora redesign") {
		t.Fatal("restoring data failed")
	}
	if detail := s.tableSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Table-01") {
		t.Fatal("Table-01 code drifted from compiled example")
	}
}

func TestSortableTableCheckboxCentersAlignAcrossStates(t *testing.T) {
	for _, mode := range []uitheme.AppearanceMode{uitheme.AppearanceLight, uitheme.AppearanceDark, uitheme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := uitheme.NewAppearance(uitheme.AppearanceOptions{Mode: mode})
			d := newTableDemo()
			d.Reduced.Set(true)
			tt := newGalleryTester(t, func() {
				uitheme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24)).Children(func() { renderTable(d, false) })
			}, 1040, 440)
			tt.SetLocale("en")
			tt.Frame()

			paintedSquareCenterX := func(img *image.RGBA, bounds ui.Rect) float64 {
				t.Helper()
				y := int(bounds.Y + bounds.H/2)
				// Keep the scan and background sample inside the checkbox cell,
				// clear of the 3-DIP leading selection mark on the row edge.
				x0 := max(0, int(bounds.X)-2)
				x1 := min(img.Bounds().Max.X-1, int(bounds.X+bounds.W)+2)
				bg := img.RGBAAt(x1, y)
				diff := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				minX, maxX := -1, -1
				for x := x0; x <= x1; x++ {
					px := img.RGBAAt(x, y)
					if diff(px.R, bg.R)+diff(px.G, bg.G)+diff(px.B, bg.B) > 25 {
						if minX < 0 {
							minX = x
						}
						maxX = x
					}
				}
				if minX < 0 {
					t.Fatalf("no painted checkbox square found at y=%d in [%d..%d] (bounds=%+v)", y, x0, x1, bounds)
				}
				return float64(minX+maxX) / 2.0
			}

			assertAligned := func(label string) {
				t.Helper()
				tt.MoveTo(ui.Point{X: 1030, Y: 430})
				tt.Frame()
				head, ok := tt.AccessByRole(ui.RoleCheckBox, tableCopy("en", "SelectAll"))
				if !ok || head.Bounds.Empty() {
					t.Fatalf("%s: missing header select-all checkbox", label)
				}
				headHitCenter := head.Bounds.X + head.Bounds.W/2
				img := tt.Image()
				headBoxCenter := paintedSquareCenterX(img, head.Bounds)
				for _, row := range d.Rows {
					name := tableCopy("en", "SelectRow", map[string]any{"name": row.Name})
					cb, ok := tt.AccessByRole(ui.RoleCheckBox, name)
					if !ok || cb.Bounds.Empty() {
						t.Fatalf("%s: missing row checkbox %q", label, name)
					}
					rowHitCenter := cb.Bounds.X + cb.Bounds.W/2
					rowBoxCenter := paintedSquareCenterX(img, cb.Bounds)
					if headHitCenter != rowHitCenter {
						t.Fatalf("%s (%s): header hitbox center %.1f != row hitbox center %.1f", label, row.ID, headHitCenter, rowHitCenter)
					}
					if headBoxCenter != rowBoxCenter {
						t.Fatalf("%s (%s): header square center %.1f != row square center %.1f", label, row.ID, headBoxCenter, rowBoxCenter)
					}
				}
			}

			assertAligned("unchecked")

			// Mixed selection + sorted by Score.
			mustClick(t, tt, tableCopy("en", "SelectRow", map[string]any{"name": "Aurora redesign"}))
			mustClick(t, tt, tableCopy("en", "Score"))
			tt.Advance(200 * time.Millisecond)
			assertAligned("mixed-sorted")

			// All selected while sorted.
			mustClick(t, tt, tableCopy("en", "SelectAll"))
			tt.Advance(200 * time.Millisecond)
			if d.Selected.Len() != len(d.Rows) {
				t.Fatalf("expected all rows selected, got %d", d.Selected.Len())
			}
			assertAligned("all-checked-sorted")
		})
	}
}

func TestGalleryColumnLayoutSurvivesDetailReturn(t *testing.T) {
	for _, tc := range []struct {
		page, resized, adjacent string
		count                   int
	}{
		{"Table-03", tableCopy("en", "ValueBarHours"), tableCopy("en", "ValueBarTokens"), 1},
		{"SelectionToolbar-01", selectionToolbarCopy("en", "Owner"), selectionToolbarCopy("en", "Status"), 2},
	} {
		t.Run(tc.page, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			route := "#components/" + tc.page
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, 1440, 1820)
			tt.SetLocale("en")
			header := func(name string, stage int) ui.Rect {
				t.Helper()
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleColumnHeader && a.Name == name && !a.Offscreen && !a.Bounds.Empty() {
						if stage == 0 {
							return a.Bounds
						}
						stage--
					}
				}
				t.Fatalf("missing visible %q header in %s", name, tc.page)
				return ui.Rect{}
			}
			drag := func(from, to ui.Point) {
				tt.Press(from, 0)
				tt.MoveTo(ui.Point{X: from.X + 7, Y: from.Y})
				tt.MoveTo(to)
				tt.Release(to)
			}
			want := make([]float32, tc.count)
			for i := range tc.count {
				col := header(tc.resized, i)
				start := ui.Point{X: col.X + col.W - 2, Y: col.Y + col.H/2}
				wantWidth := col.W - float32(12+12*i)
				drag(start, ui.Point{X: start.X + wantWidth - col.W, Y: start.Y})
				w := header(tc.resized, i).W
				if w != wantWidth {
					t.Fatalf("stage %d resize did not take: %v -> %v", i, col.W, w)
				}
				col = header(tc.resized, i)
				neighbor := header(tc.adjacent, i)
				if col.X >= neighbor.X {
					t.Fatalf("stage %d inherited another table's order", i)
				}
				start = ui.Point{X: col.X + 20, Y: col.Y + col.H/2}
				drag(start, ui.Point{X: neighbor.X + neighbor.W - 10, Y: start.Y})
				after := header(tc.resized, i)
				if after.X <= header(tc.adjacent, i).X || after.W != w {
					t.Fatalf("stage %d native reorder did not preserve width and exchange columns: %+v -> %+v", i, col, after)
				}
				want[i] = w
			}
			s.RestoreBrowserLocation("#components/Pagination-01")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleNavigation, "Pagination"); !ok {
				t.Fatal("expected a different mounted detail")
			}
			s.RestoreBrowserLocation(route)
			tt.Frame()
			for i, w := range want {
				got := header(tc.resized, i)
				if got.W != w || got.X <= header(tc.adjacent, i).X {
					t.Errorf("stage %d returned with %q width %.1f at %.1f, want %.1f after %q", i, tc.resized, got.W, got.X, w, tc.adjacent)
				}
			}
		})
	}
}
