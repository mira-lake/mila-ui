package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableColumnsMenuMappingSortSelectionAndDefaults(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	d.Reduced = true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(12).Children(func() { renderTable(c, d, false) })
	}, 1100, 560)
	mustClick(t, tt, "选择 Aurora redesign")
	mustClick(t, tt, "评分")
	mustClick(t, tt, "列")
	if a, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "行选择"); !ok || !a.Disabled || !a.Checked {
		t.Fatalf("required check item: %+v", a)
	}
	// Native menu owns one edit. Pointer activation must keep the menu open.
	tableColumnCheckClick(t, tt, "负责人")
	if !d.Hidden["owner"] || !d.ColumnsOpen {
		t.Fatal("one click did not hide once and stay open")
	}
	tt.Key(0, ui.KeySpace)
	if d.Hidden["owner"] {
		t.Fatal("Space did not restore once")
	}
	tt.Key(0, ui.KeyEnter)
	if !d.Hidden["owner"] {
		t.Fatal("Enter did not hide once")
	}
	tableColumnCheckClick(t, tt, "评分")
	if !d.Hidden["score"] || d.Sort.Column != "score" || d.Rows[0].ID != "cinder" || !d.Selected.Has("aurora") {
		t.Fatal("hidden sort or selected IDs changed")
	}
	tt.Key(0, ui.KeyEscape)
	if d.ColumnsOpen {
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
	d.List.Columns.Widths = map[string]float32{"owner": 208}
	d.List.Columns.Order = []string{"selection", "score", "name", "due", "owner", "status"}
	tt.Frame()
	order := slices.Clone(d.List.Columns.Order)
	mustClick(t, tt, "列")
	mustClick(t, tt, "恢复默认显示列")
	if len(d.Hidden) != 0 || d.List.Columns.Widths["owner"] != 208 || !slices.Equal(order, d.List.Columns.Order) || d.Selected.Len() != 6 || d.Sort.Column != "score" {
		t.Fatal("default visibility reset unrelated state")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "恢复原序")
	if d.Sort.Column != "" || d.Rows[0].ID != "aurora" || d.Selected.Len() != 6 {
		t.Fatal("cancel sort lost selection/source order")
	}
}

func TestTableColumnsIsolationLocaleAndNarrowMenu(t *testing.T) {
	var family tableFamily
	d := family.columnsDemo(false, false)
	d.Hidden["owner"] = true
	for _, other := range []*tableDemo{family.columnsDemo(true, false), family.columnsDemo(false, true), newTableDemo()} {
		if other.Hidden["owner"] || other.Selected.Len() != 0 || other.ColumnsOpen {
			t.Fatal("instance state leaked")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Table-02")
	tt := ui.NewTester(s.View, 1100, 850)
	if s.Tables.ColumnsForm == nil || !tt.HasText("项目进展") {
		t.Fatal("form route missing")
	}
	if got := tableCode(d); !strings.Contains(got, "columnLayout.Project") || !strings.Contains(got, "columns[col].ID") {
		t.Fatal("usage omits reusable projection/mapping")
	}
	if allocs := testing.AllocsPerRun(10, func() { tableCode(d) }); allocs != 0 {
		t.Fatalf("usage rebuild allocates %v", allocs)
	}
	// The constrained gallery menu retains native keyboard reachability.
	narrow := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() { renderTable(c, d, false) })
	}, 390, 540)
	mustClick(t, narrow, "列")
	if a, ok := narrow.AccessByRole(ui.RoleMenuItemCheckBox, "负责人"); !ok || a.Checked {
		t.Fatal("menu did not reflect supplied hidden preference")
	}
	narrow.Key(0, ui.KeyEnd)
	narrow.Key(0, ui.KeyEnter)
	if len(d.Hidden) != 0 {
		t.Fatal("End/Enter cannot reach restore in narrow menu")
	}
	narrow.Key(0, ui.KeyEscape)
	d.Hidden["owner"] = true
	narrow.Frame()
	narrow.SetLocale("en")
	mustClick(t, narrow, "Columns")
	if a, ok := narrow.AccessByRole(ui.RoleMenuItemCheckBox, "Owner"); !ok || a.Checked {
		t.Fatal("locale lost visibility or ID")
	}
	narrow.Key(0, ui.KeyEscape)
	narrow.Scroll(150, 180, 700, 0)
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
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
}

func TestTableColumnsLongCatalogMenu(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	catalog := []ui.TableColumn{{ID: "selection"}, {ID: "name", Title: "Project"}}
	for i := 0; i < 28; i++ {
		catalog = append(catalog, ui.TableColumn{ID: fmt.Sprint(i), Title: fmt.Sprintf("Long operational field %02d with additional detail", i)})
	}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(false)); renderColumnMenu(c, d, catalog) }, 390, 540)
	mustClick(t, tt, "列")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeySpace)
	if !d.Hidden["27"] || !d.ColumnsOpen {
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
	d.Sort = ui.SortOrder{Column: "score"}
	d.Hidden["score"] = true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() { renderTable(c, d, true) })
	}, 390, 400)
	mustClick(t, tt, "恢复原序")
	if d.Sort.Column != "" {
		t.Fatal("compact hidden sort cannot be cleared")
	}
}

func TestTableUsageCompositionTracksPresentation(t *testing.T) {
	d := newTableDemo()
	for _, managed := range []bool{false, true, false} {
		d.Managed = managed
		code := tableCode(d)
		if !strings.Contains(code, `if columns[col].ID != "selection"`) || !strings.Contains(code, "renderProjectCellByID(row, columns[col].ID)") {
			t.Fatal("usage no longer matches native ID mapping")
		}
		if strings.Contains(code, "columnLayout.Project") != managed || strings.Contains(code, "menu.DropdownMenu") != managed {
			t.Fatal("usage cache/composition does not match presentation")
		}
	}
}
