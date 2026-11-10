package mila_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestSidebarThreeLevelGroupsRetainSelectionAndIndependentDisclosure(t *testing.T) {
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor"><rect x="3" y="6" width="18" height="12" rx="2"/></svg>`))
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			selected, outer, inner, changes := "text", true, true, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				mila.Sidebar(c, &selected, mila.SidebarOptions{
					Label: "Nested navigation",
					Items: []mila.SidebarEntry{{ID: "all", Label: "All"}},
					Groups: []mila.SidebarGroup{{ID: "foundation", Label: "Foundation", Open: &outer,
						Groups: []mila.SidebarGroup{{ID: "buttons", Label: "Buttons", Open: &inner, Icon: glyph,
							Entries: []mila.SidebarEntry{{ID: "text", Label: "Text button"}, {ID: "icon", Label: "Icon button"}}}},
					}},
					Select: func(string) { changes++ },
				}).Width(280).Height(440)
				ui.Button(c, "After sidebar")
			}, 390, 500)
			root, _ := tt.Find("Foundation")
			module, _ := tt.Find("Buttons")
			leaf, _ := tt.Find("Text button")
			if !(root.X < module.X && module.X < leaf.X) {
				t.Fatalf("levels have no progressive indent: %v / %v / %v", root, module, leaf)
			}
			heading, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
			if !ok {
				t.Fatal("icon heading lost its accessible name")
			}
			for _, label := range []string{"Foundation", "Text button", "Icon button"} {
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || row.Bounds.X != heading.Bounds.X || row.Bounds.W != heading.Bounds.W || row.Bounds.H != heading.Bounds.H {
					t.Fatalf("row backgrounds have different bounds: %s=%v heading=%v", label, row.Bounds, heading.Bounds)
				}
			}
			// Hit the decorative icon, not only the label beside it.
			tt.ClickAt(heading.Bounds.X+16, heading.Bounds.Y+heading.Bounds.H/2)
			if inner || !outer || selected != "text" || changes != 0 {
				t.Fatal("folding a subgroup navigated or changed its parent")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After sidebar") {
				t.Fatal("icon heading added an extra Tab stop")
			}
			if err := tt.Click("Foundation"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Foundation"); err != nil {
				t.Fatal(err)
			}
			if inner || selected != "text" || changes != 0 {
				t.Fatal("reopening parent reset subgroup state")
			}
			if err := tt.Click("Buttons"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Text button"); err != nil {
				t.Fatal(err)
			}
			if changes != 0 {
				t.Fatal("selecting current leaf dispatched again")
			}
			tt.Key(0, ui.KeyDown)
			if selected != "icon" || changes != 1 {
				t.Fatal("native keys did not traverse nested leaves")
			}
			tt.Key(0, ui.KeyHome)
			if selected != "all" || changes != 2 {
				t.Fatal("nested sidebar stopped acting as one native navigation list")
			}
		})
	}
}

func TestSidebarIconsPreserveExpandableSemantics(t *testing.T) {
	for _, icon := range []*ui.SVG{nil, glyphForSidebar()} {
		open, selected := false, "leaf"
		tt := ui.NewTester(func(c *ui.Context) {
			mila.Sidebar(c, &selected, mila.SidebarOptions{Groups: []mila.SidebarGroup{{
				ID: "group", Label: "Group", Open: &open, Icon: icon,
				Entries: []mila.SidebarEntry{{ID: "leaf", Label: "Leaf"}},
			}}}).Width(260).Height(400)
		}, 390, 500)
		header, ok := tt.AccessByRole(ui.RoleTreeItem, "Group")
		if !ok || !header.Expandable || header.Expanded || tt.HasText("Leaf") {
			t.Fatalf("closed group lost native disclosure: %+v", header)
		}
		if err := tt.Click("Group"); err != nil {
			t.Fatal(err)
		}
		header, _ = tt.AccessByRole(ui.RoleTreeItem, "Group")
		if !open || !header.Expandable || !header.Expanded || !tt.HasText("Leaf") {
			t.Fatal("opening lost native disclosure state")
		}
	}
}

func glyphForSidebar() *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><circle cx="12" cy="12" r="8"/></svg>`))
}

func TestSidebarNativeSelectionAndDisclosure(t *testing.T) {
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor"><rect x="3" y="5" width="18" height="14" rx="2"/></svg>`))
	for name, icon := range map[string]*ui.SVG{"text": nil, "icons": glyph} {
		t.Run(name, func(t *testing.T) {
			selected, open, changes := "buttons", true, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(false))
				mila.Sidebar(c, &selected, mila.SidebarOptions{
					Label: "组件导航",
					Items: []mila.SidebarEntry{{ID: "all", Label: "全部组件"}},
					Groups: []mila.SidebarGroup{{ID: "basic", Label: "基础控件", Open: &open,
						Entries: []mila.SidebarEntry{{ID: "buttons", Label: "按钮", Icon: icon}, {ID: "fields", Label: "输入框"}}}},
					Select: func(id string) {
						if id != selected {
							t.Error("selection callback did not receive the native choice")
						}
						changes++
					},
				}).Width(240).Height(400)
				ui.Button(c, "导航之后")
			}, 480, 500)
			if err := tt.Click("基础控件"); err != nil {
				t.Fatal(err)
			}
			if open || selected != "buttons" || changes != 0 {
				t.Fatal("folding a section changed the selected destination")
			}
			if err := tt.Click("基础控件"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("按钮"); err != nil {
				t.Fatal(err)
			}
			if changes != 0 {
				t.Fatal("choosing the current destination dispatched again")
			}
			tt.Key(0, ui.KeyDown)
			if selected != "fields" || changes != 1 {
				t.Fatalf("native keyboard choice: selected=%q callbacks=%d", selected, changes)
			}
			tt.Key(0, ui.KeyHome)
			if selected != "all" || changes != 2 {
				t.Fatal("Home did not select the first visible destination")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("导航之后") {
				t.Fatal("sidebar did not behave as one Tab stop")
			}
		})
	}
}
