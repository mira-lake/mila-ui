package gallery

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// These probes measure warm forced software frames, not browser input latency.
func BenchmarkTableFrame(b *testing.B) {
	for _, managed := range []bool{false, true} {
		name := "plain"
		if managed {
			name = "columns"
		}
		b.Run(name, func(b *testing.B) {
			d := newTableDemo()
			d.Managed = managed
			tt := newGalleryTester(b, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderTable(d, false) })
			}, 1000, 500)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkTableColumnsDetail(b *testing.B) {
	for _, scenario := range []string{"plain", "columns", "columns-menu", "columns-collapsed"} {
		b.Run(scenario, func(b *testing.B) {
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			route := "table-columns"
			page := 460
			if scenario == "plain" {
				route = "table-sortable"
				page = 388
			}
			s.RestoreBrowserLocation("#components/" + route)
			if scenario == "columns-collapsed" {
				*s.documentStateFor(page).collapsed("usage") = true
			}
			tt := newGalleryTester(b, s.View, 1280, 900)
			if scenario == "columns-menu" {
				s.Tables.columnsDemo(false, false).ColumnsOpen.Set(true)
				tt.Frame()
			}
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestTableLargeWindowKeepsScrollAndSelection(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	d.Reduced.Set(true)
	d.source = make([]tableProject, 10000)
	for i := range d.source {
		id := fmt.Sprintf("project-%05d", i)
		d.source[i] = tableProject{ID: id, Name: id, Owner: "Engineering", Status: "Active", Score: len(d.source) - i}
	}
	d.Rows = slices.Clone(d.source)
	tt := newGalleryTester(t, func() { renderTable(d, false) }, 1000, 500)
	mustClick(t, tt, "project-00000")
	tt.Key(0, ui.KeyEnd)
	tt.Advance(time.Second)
	if !d.Selected.Has("project-09999") || !tt.HasText("project-09999") || d.Scroll.Y() == 0 {
		t.Fatalf("last project not revealed or selected: %v at %v", d.Selected.Keys(), d.Scroll.Y())
	}
	checkEnd := func(name string) {
		t.Helper()
		requireGalleryRowInView(t, tt, ui.RoleTable, name)
		if y, maxY := d.Scroll.Y(), d.Scroll.MaxY(); maxY <= 0 || y < maxY-1 || y > maxY+1 {
			t.Fatalf("expected last row at bottom, scroll=%v max=%v", y, maxY)
		}
	}
	checkEnd("project-09999")
	first := &d.Rows[0]
	before := tt.Stats()
	d.Selected.Add("project-00000")
	tt.Frame()
	if &d.Rows[0] != first || tt.Stats().Made != before.Made || !tt.HasText("project-09999") {
		t.Fatal("selection replaced the mounted window or the ordered snapshot")
	}
	checkEnd("project-09999")
	d.Hidden.Add("owner")
	tt.Frame()
	if !tt.HasText("project-09999") || d.Selected.Len() != 2 {
		t.Fatal("column projection reset the scrolled selection")
	}
	checkEnd("project-09999")
	mustClick(t, tt, "评分")
	tt.Advance(time.Second)
	if !tt.HasText("project-00000") || d.Rows[0].ID != "project-09999" || !d.Selected.Has("project-00000") || !d.Selected.Has("project-09999") {
		t.Fatal("sorting the large table lost the viewport or selected IDs")
	}
	checkEnd("project-00000")
	if made := tt.Stats().Made - before.Made; made >= len(d.Rows) {
		t.Fatalf("window update made %d nodes for %d rows", made, len(d.Rows))
	}
}

// A virtual row can remain mounted outside the clipping viewport. Check both
// its screen position and the part of the row visible through its ancestors.
func requireGalleryRowInView(t *testing.T, tt *ui.Tester, viewRole ui.AccessRole, name string) {
	t.Helper()
	view, ok := tt.AccessByRole(viewRole, "")
	if !ok || view.Offscreen || view.Bounds.Empty() {
		t.Fatalf("missing collection viewport for %q", name)
	}
	top := view.Bounds.Y
	rowRole := ui.RoleRow
	if viewRole == ui.RoleTree {
		rowRole = ui.RoleTreeItem
	} else {
		header, ok := tt.AccessByRole(ui.RoleColumnHeader, "")
		if !ok || header.Bounds.Empty() {
			t.Fatalf("missing table header above %q", name)
		}
		top = header.Bounds.Y + header.Bounds.H
	}
	row, ok := tt.AccessByRole(rowRole, name)
	box, found := tt.Find(name)
	if !ok || row.Offscreen || row.Bounds.Empty() || row.Bounds.Intersect(view.Bounds) != row.Bounds ||
		!found || box.Empty() || box.Y < top-1 || box.Y+box.H > view.Bounds.Y+view.Bounds.H+1 || row.Bounds.H+1 < box.H {
		t.Fatalf("row %q not in view: box=%+v clipped=%+v viewport=%+v top=%v", name, box, row.Bounds, view.Bounds, top)
	}
}
