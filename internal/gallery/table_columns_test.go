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
	before, _ := tt.AccessByRole(ui.RoleColumnHeader, "评分")
	mustClick(t, tt, "评分")
	if after, ok := tt.AccessByRole(ui.RoleColumnHeader, "评分"); !ok || before.Bounds.Y != after.Bounds.Y {
		t.Fatalf("first sort moved the header from %v to %v", before.Bounds, after.Bounds)
	}
	if status, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok || status.Bounds.H < 20 {
		t.Fatalf("sort status slot height %v should reserve CJK caption height >= 20", status.Bounds)
	}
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
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		renderColumnMenu(d, func(string) []ui.TableColumn { return catalog })
	}, 390, 540)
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

func TestTableSharedWidthAndColumnsMenuAvoidsAffectedColumns(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run("Table-01/"+lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Table-01")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(lang)
			tt.Frame()
			tbl, ok := tt.AccessByRole(ui.RoleTable, "")
			if !ok {
				t.Fatal("missing table")
			}
			caption, ok := tt.Find(tableCopy(lang, "Caption"))
			if !ok {
				t.Fatal("missing caption")
			}
			resetBtn, ok := tt.AccessByRole(ui.RoleButton, tableCopy(lang, "ResetSort"))
			if !ok {
				t.Fatal("missing reset sort button")
			}
			clearBtn, ok := tt.AccessByRole(ui.RoleButton, tableCopy(lang, "Clear"))
			if !ok {
				t.Fatal("missing clear selection button")
			}
			ownerHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, tableCopy(lang, "Owner"))
			if !ok {
				t.Fatal("missing owner header")
			}
			if tbl.Bounds.W > tableComfortableMaxWidth+1 {
				t.Errorf("Table-01 width %.1f exceeds comfortable cap %.1f", tbl.Bounds.W, tableComfortableMaxWidth)
			}
			if ownerHdr.Bounds.X <= tbl.Bounds.X || ownerHdr.Bounds.X+ownerHdr.Bounds.W > tbl.Bounds.X+tbl.Bounds.W {
				t.Errorf("owner header %+v outside table %+v", ownerHdr.Bounds, tbl.Bounds)
			}
			if diff := caption.X - tbl.Bounds.X; diff < -2 || diff > 2 {
				t.Errorf("caption X %.1f misaligned with table X %.1f", caption.X, tbl.Bounds.X)
			}
			if diff := (resetBtn.Bounds.X + resetBtn.Bounds.W) - (tbl.Bounds.X + tbl.Bounds.W); diff < -2 || diff > 2 {
				t.Errorf("reset right %.1f misaligned with table right %.1f", resetBtn.Bounds.X+resetBtn.Bounds.W, tbl.Bounds.X+tbl.Bounds.W)
			}
			if diff := (clearBtn.Bounds.X + clearBtn.Bounds.W) - (tbl.Bounds.X + tbl.Bounds.W); diff < -2 || diff > 2 {
				t.Errorf("clear right %.1f misaligned with table right %.1f", clearBtn.Bounds.X+clearBtn.Bounds.W, tbl.Bounds.X+tbl.Bounds.W)
			}
		})

		t.Run("Table-02/"+lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Table-02")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(lang)
			tt.Frame()
			d := s.Tables.columnsDemo(false, false)
			d.Reduced.Set(true)
			tbl, ok := tt.AccessByRole(ui.RoleTable, "")
			if !ok {
				t.Fatal("missing table")
			}
			caption, ok := tt.Find(tableCopy(lang, "Caption"))
			if !ok {
				t.Fatal("missing caption")
			}
			colBtn, ok := tt.AccessByRole(ui.RoleMenuButton, tableCopy(lang, "Columns"))
			if !ok {
				t.Fatal("missing Columns trigger")
			}
			if colBtn.Bounds.X < caption.X+caption.W || colBtn.Bounds.X-(caption.X+caption.W) > 20 {
				t.Errorf("Columns button %+v should sit beside caption %+v", colBtn.Bounds, caption)
			}
			mustClick(t, tt, tableCopy(lang, "Columns"))
			tt.Frame()
			var menuLeft, menuRight float32
			foundMenu := false
			for _, a := range tt.AccessAll() {
				if (a.Role == ui.RoleMenuItemCheckBox || a.Role == ui.RoleMenuItem) && !a.Bounds.Empty() {
					if !foundMenu || a.Bounds.X < menuLeft {
						menuLeft = a.Bounds.X
					}
					if !foundMenu || a.Bounds.X+a.Bounds.W > menuRight {
						menuRight = a.Bounds.X + a.Bounds.W
					}
					foundMenu = true
				}
			}
			if !foundMenu {
				t.Fatal("Columns menu items not found")
			}
			ownerHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, tableCopy(lang, "Owner"))
			if !ok {
				t.Fatal("missing owner header")
			}
			statusHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, tableCopy(lang, "Status"))
			if !ok {
				t.Fatal("missing status header")
			}
			if menuLeft < tbl.Bounds.X {
				t.Errorf("Columns menu left %.1f extends past table left %.1f", menuLeft, tbl.Bounds.X)
			}
			if tbl.Bounds.W > tableComfortableMaxWidth+1 {
				t.Errorf("Table-02 width %.1f exceeds comfortable cap %.1f", tbl.Bounds.W, tableComfortableMaxWidth)
			}
			// Account for the floating menu panel's trailing inset so the popup frame clears Owner.
			if menuRight+8 > ownerHdr.Bounds.X {
				t.Errorf("Columns menu right %.1f (+8 inset) overlaps Owner header left %.1f", menuRight, ownerHdr.Bounds.X)
			}
			if menuRight+8 > statusHdr.Bounds.X {
				t.Errorf("Columns menu right %.1f (+8 inset) overlaps Status header left %.1f", menuRight, statusHdr.Bounds.X)
			}
			tableColumnCheckClick(t, tt, tableCopy(lang, "Owner"))
			if !d.Hidden.Has("owner") || !d.ColumnsOpen.Peek() {
				t.Fatal("toggling Owner did not hide it while keeping menu open")
			}
			tt.Key(0, ui.KeyEscape)
			mustClick(t, tt, tableCopy(lang, "Score"))
			if d.Sort.Peek().Column != "score" || d.Rows[0].ID != "cinder" {
				t.Fatalf("sorting after column toggle failed: sort=%+v first=%q", d.Sort.Peek(), d.Rows[0].ID)
			}
			mustClick(t, tt, tableCopy(lang, "ResetSort"))
			if d.Sort.Peek().Column != "" || d.Rows[0].ID != "aurora" {
				t.Fatalf("reset sort failed: sort=%+v first=%q", d.Sort.Peek(), d.Rows[0].ID)
			}
		})
	}
}

func TestTableColumnsSpaceTogglesCurrentRow(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	d.Reduced.Set(true)
	escaped := 0
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeySpace {
				escaped++
			}
			return false
		}).Children(func() { renderTable(d, false) })
	}, 1100, 560)
	mustClick(t, tt, "Aurora redesign")
	if ui.Cmd == ui.Ctrl {
		tt.Key(ui.Ctrl, ui.KeyDown)
	} else {
		// macOS does not move the cursor independently of selection.
		tt.Key(ui.Shift, ui.KeyDown)
		tt.Key(0, ui.KeySpace)
	}
	tt.Key(0, ui.KeySpace)
	tt.KeyRepeat(0, ui.KeySpace)
	if escaped != 0 || d.Selected.PeekLen() != 2 || !d.Selected.PeekHas("aurora") || !d.Selected.PeekHas("billing") {
		t.Fatalf("Space on the second row selected %v, escaped %d times", d.Selected.PeekKeys(), escaped)
	}
	tt.Key(0, ui.KeySpace)
	if d.Selected.PeekLen() != 1 || !d.Selected.PeekHas("aurora") {
		t.Fatalf("second Space selected %v", d.Selected.PeekKeys())
	}
	for _, key := range []ui.Key{ui.KeyA, ui.KeyP, ui.KeyI, ui.KeySpace, ui.KeyG} {
		tt.Key(0, key)
	}
	if escaped != 0 || d.Selected.PeekLen() != 1 || !d.Selected.PeekHas("gateway") {
		t.Fatalf("typing a multiword prefix selected %v, escaped %d times", d.Selected.PeekKeys(), escaped)
	}
}

func TestTableColumnsSpaceWithoutVisibleCursor(t *testing.T) {
	d := (&tableFamily{}).columnsDemo(false, false)
	d.Reduced.Set(true)
	s := New()
	defer s.Close()
	escaped := 0
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeySpace {
				escaped++
			}
			return false
		}).Children(func() {
			renderTable(d, false)
			s.tableSectionsFor(d).Stages[0].Settings()
		})
	}, 1100, 650)
	check := func(step string) {
		t.Helper()
		if err := tt.Focus("评分"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeySpace)
		if escaped != 0 || d.Selected.PeekLen() != 0 {
			t.Errorf("%s: Space escaped %d times, selection %v", step, escaped, d.Selected.PeekKeys())
		}
		escaped = 0
	}
	check("initial")
	mustClick(t, tt, "Aurora redesign")
	mustClick(t, tt, "清除选择")
	check("cleared")
	mustClick(t, tt, "Cinder analytics")
	mustClick(t, tt, "演示空数据")
	check("empty")
	mustClick(t, tt, "演示空数据")
	check("restored")
}

func TestCompactTableSpaceAfterSortHidesCursor(t *testing.T) {
	d := newTableDemo()
	d.Reduced.Set(true)
	escaped := false
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).OnKey(func(k ui.KeyEvent) bool {
			escaped = escaped || k.Key == ui.KeySpace
			return false
		}).Children(func() { renderTable(d, true) })
	}, 1100, 360)
	mustClick(t, tt, "Mobile onboarding")
	d.Sort.Set(ui.SortOrder{Column: "score", Descending: true})
	tt.Frame()
	if tt.HasText("Mobile onboarding") {
		t.Fatal("expected the cursor row outside the compact view")
	}
	tt.Key(0, ui.KeySpace)
	if escaped || d.Selected.PeekLen() != 1 || !d.Selected.PeekHas("mobile") {
		t.Fatalf("Space escaped=%v, selection %v", escaped, d.Selected.PeekKeys())
	}
}
