package sidebar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNeutralSelectionRetainsSurfaceAndSemanticIcon(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			neutral := false
			themeValue := theme.Theme(dark)
			tint := ui.Hex("#79bc92")
			nodes := []sidebar.SidebarNode{{ID: "root", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "current", Label: "Current conversation", Icon: icons.Circle(), IconColor: tint},
			}}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(themeValue)
				sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{TreeGuides: true, SelectedID: "current", NeutralSelection: neutral}).Width(320).Height(200)
			}, 340, 220)
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Current conversation")
			if !ok || !row.Selected {
				t.Fatal("selected destination missing")
			}
			label, ok := tt.Find("Current conversation")
			if !ok {
				t.Fatal("title missing")
			}
			inkCount := func(r ui.Rect, color ui.Color) int {
				count := 0
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						p := tt.Image().RGBAAt(x, y)
						if p.R == color.R && p.G == color.G && p.B == color.B {
							count++
						}
					}
				}
				return count
			}
			if inkCount(label, themeValue.Text) != 0 {
				t.Fatal("default selection unexpectedly uses neutral title ink")
			}
			x, y := int(row.Bounds.X+row.Bounds.W-8), int(row.Bounds.Y+5)
			background := tt.Image().RGBAAt(x, y)
			icon := ui.Rect{X: label.X - 28, Y: label.Y + (label.H-16)/2, W: 16, H: 16}
			beforeIcon := inkCount(icon, tint)
			neutral = true
			tt.Frame()
			after, ok := tt.AccessByRole(ui.RoleTreeItem, "Current conversation")
			if !ok || !after.Selected || after.Bounds != row.Bounds || tt.Image().RGBAAt(x, y) != background {
				t.Fatal("neutral ink changed selected surface, geometry or semantics")
			}
			if inkCount(label, themeValue.Text) == 0 || beforeIcon == 0 || inkCount(icon, tint) != beforeIcon {
				t.Fatal("neutral title ink is missing or replaced the supplied status tint")
			}
		})
	}
}
