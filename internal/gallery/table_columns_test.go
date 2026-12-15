package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableColumnsMenuMappingSortSelectionAndDefaults(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderTable(d, false) })
	}, 1100, 560)
	mustClick(t, tt, "选择 Aurora redesign")
	mustClick(t, tt, "评分")
	mustClick(t, tt, "列")
	if a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "行选择"); !ok || !a.Disabled || !a.Checked {
		t.Fatalf("required check item: %+v", a)
	}
	// Native menu owns one edit. Pointer activation must keep the menu open.
	tableColumnCheckClick(t, tt, "负责人")
	if !d.Hidden.Has("owner") || !d.ColumnsOpen.Peek() {
		t.Fatal("one click did not hide once and stay open")
	}
	tt.Key(0, ui.KeySpace)
	if d.Hidden.Has("owner") {
		t.Fatal("Space did not restore once")
	}
	tt.Key(0, ui.KeyEnter)
	if !d.Hidden.Has("owner") {
		t.Fatal("Enter did not hide once")
	}
	tableColumnCheckClick(t, tt, "评分")
	if !d.Hidden.Has("score") || d.Sort.Peek().Column != "score" || d.Rows[0].ID != "cinder" || !d.Selected.Has("aurora") {
		t.Fatal("hidden sort or selected IDs changed")
	}
	tt.Key(0, ui.KeyEscape)
	if d.ColumnsOpen.Peek() {
		t.Fatal("Escape did not close")
	}
	if a, ok := tt.AccessByRole(ui.RoleMenuButton, "列"); !ok || !a.Focused {
		t.Fatalf("trigger focus not restored: %+v", a)
	}
	if !tt.HasText("排序：评分（已隐藏） · 升序") {
		t.Fatal("hidden sort undiscoverable")
	}
	if _, ok := tt.AccessByRole(ui.RoleColumnHeader, "评分"); ok {
		t.Fatal("hidden score header present")
	}
	date, _ := tt.Find("11 / 18")
	due, _ := tt.AccessByRole(ui.RoleColumnHeader, "截止日期")
	if date.X < due.Bounds.X || date.X >= due.Bounds.X+due.Bounds.W {
		t.Fatal("date drawn under another ID")
	}
	mustClick(t, tt, "全选项目")
	if d.Selected.Len() != 6 {
		t.Fatal("header selection mapped to a data column")
	}
	d.Layout.Set(ui.TableLayout{Widths: map[string]float32{"owner": 208}, Order: []string{"selection", "score", "name", "due", "owner", "status"}})
	tt.Frame()
	order := slices.Clone(d.Layout.Peek().Order)
	mustClick(t, tt, "列")
	mustClick(t, tt, "恢复默认显示列")
	if d.Hidden.Len() != 0 || d.Layout.Peek().Widths["owner"] != 208 || !slices.Equal(order, d.Layout.Peek().Order) || d.Selected.Len() != 6 || d.Sort.Peek().Column != "score" {
		t.Fatal("default visibility reset unrelated state")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "恢复原序")
	if d.Sort.Peek().Column != "" || d.Rows[0].ID != "aurora" || d.Selected.Len() != 6 {
		t.Fatal("cancel sort lost selection/source order")
	}
}

func TestTableColumnsIsolationLocaleAndNarrowMenu(t *testing.T) {
	var family tableFamily
	d := family.columnsDemo(false, false)
	d.Hidden.Add("owner")
	for _, other := range []*tableDemo{family.columnsDemo(true, false), family.columnsDemo(false, true), newTableDemo()} {
		if other.Hidden.Has("owner") || other.Selected.Len() != 0 || other.ColumnsOpen.Peek() {
			t.Fatal("instance state leaked")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-02")
	tt := newGalleryTester(t, s.View, 1100, 850)
	if s.Tables.ColumnsForm == nil || !tt.HasText("项目进展") {
		t.Fatal("form route missing")
	}
	detail := s.tableColumnsSections()
	if detail.BuildCode != nil || detail.resolveCode() != compiledExample("Table-02") {
		t.Fatal("Table-02 expected static compiled example")
	}
	if got := detail.resolveCode(); !strings.Contains(got, "ColumnLayout.Project") || !strings.Contains(got, "visible[col].ID") {
		t.Fatal("usage omits reusable projection/mapping")
	}
	// The constrained gallery menu retains native keyboard reachability.
	narrow := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderTable(d, false) })
	}, 390, 540)
	mustClick(t, narrow, "列")
	if a, ok := narrow.AccessByRole(ui.RoleMenuItemCheckBox, "负责人"); !ok || a.Checked {
		t.Fatal("menu did not reflect supplied hidden preference")
	}
	narrow.Key(0, ui.KeyEnd)
	narrow.Key(0, ui.KeyEnter)
	if d.Hidden.Len() != 0 {
		t.Fatal("End/Enter cannot reach restore in narrow menu")
	}
	narrow.Key(0, ui.KeyEscape)
	d.Hidden.Add("owner")
	narrow.Frame()
	narrow.SetLocale("en")
	mustClick(t, narrow, "Columns")
	if a, ok := narrow.AccessByRole(ui.RoleMenuItemCheckBox, "Owner"); !ok || a.Checked {
		t.Fatal("locale lost visibility or ID")
	}
	narrow.Key(0, ui.KeyEscape)
	narrow.Scroll(ui.Point{X: 150, Y: 180}, 700, 0)
	if r, ok := narrow.Find("Score"); !ok || r.X < 0 || r.X+r.W > 390 {
		t.Fatalf("last field unreachable %+v", r)
	}
}

func tableColumnCheckClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, label)
	if !ok {
		t.Fatal("missing check item", label)
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
}

func TestTableColumnsLongCatalogMenu(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	catalog := []ui.TableColumn{{ID: "selection"}, {ID: "name", Title: "Project"}}
	for i := 0; i < 28; i++ {
		catalog = append(catalog, ui.TableColumn{ID: fmt.Sprint(i), Title: fmt.Sprintf("Long operational field %02d with additional detail", i)})
	}
	tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(false)); renderColumnMenu(d, catalog) }, 390, 540)
	mustClick(t, tt, "列")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeySpace)
	if !d.Hidden.Has("27") || !d.ColumnsOpen.Peek() {
		t.Fatal("last long field unreachable or duplicate toggle")
	}
	label := catalog[len(catalog)-1].Title
	if a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, label); !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 390 || a.Bounds.Y+a.Bounds.H > 540 || a.Checked {
		t.Fatalf("long menu item not exposed in viewport: %+v", a)
	}
	tt.Key(0, ui.KeyEscape)
}

func TestTableColumnsCompactSortCanBeCleared(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(true, false)
	d.Sort.Set(ui.SortOrder{Column: "score"})
	d.Hidden.Add("score")
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderTable(d, true) })
	}, 390, 400)
	mustClick(t, tt, "恢复原序")
	if d.Sort.Peek().Column != "" {
		t.Fatal("compact hidden sort cannot be cleared")
	}
}

func TestTableUsageCompositionTracksPresentation(t *testing.T) {
	s := New()
	defer s.Close()
	for _, tc := range []struct {
		managed bool
		code    string
	}{
		{false, "Table-01"},
		{true, "Table-02"},
	} {
		var detail documentDetail
		if tc.managed {
			detail = s.tableColumnsSections()
		} else {
			detail = s.tableSections()
		}
		got := detail.resolveCode()
		if detail.BuildCode != nil || got != compiledExample(tc.code) {
			t.Fatalf("%s expected static compiled example", tc.code)
		}
		if !strings.Contains(got, "renderProjectCellByID(row,") {
			t.Fatal("usage no longer matches native ID mapping")
		}
		if strings.Contains(got, "ColumnLayout.Project") != tc.managed || strings.Contains(got, "menu.DropdownMenu") != tc.managed {
			t.Fatal("usage composition does not match presentation")
		}
	}
}
