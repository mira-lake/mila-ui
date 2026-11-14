package menu_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestShortMenuFitsContentAndKeepsGapAfterFlip(t *testing.T) {
	for _, bottom := range []bool{false, true} {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			parent := ui.Column(c).Fill().Padding(20).AlignItems(ui.Start)
			if bottom {
				parent.Justify(ui.End)
			}
			parent.Children(func() {
				m := button.MenuButton(c, &open, "Actions", button.ButtonOptions{})
				m.Popup(func(panel ui.Element) {
					menu.StyleMenuPanel(c, panel).Label("Short")
					menu.StyleMenuItem(c, m.Item()).Label("Open").Children(func() { ui.Text(c, "Open") })
				})
			})
		}, 600, 300)
		menuClick(t, tt, "Actions")
		for frame := 0; frame < 4; frame++ {
			tt.Frame()
			trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
			panel := menuAccess(t, tt, ui.RoleMenu, "Short").Bounds
			gap := panel.Y - trigger.Y - trigger.H
			if bottom {
				gap = trigger.Y - panel.Y - panel.H
			}
			if panel.W < 120 || panel.W > 200 || math.Abs(float64(gap-4)) > .1 {
				t.Fatalf("short panel or flipped gap drifted: trigger=%v panel=%v gap=%g", trigger, panel, gap)
			}
		}
	}
}

func TestDropdownMenuKeepsExplicitAndRichWidths(t *testing.T) {
	for _, variant := range []string{"short", "rich", "explicit"} {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			groups := []menu.MenuGroup{{ID: "actions", Items: []menu.MenuEntry{{ID: "open", Label: "Open"}}}}
			o := menu.MenuOptions{Label: "Actions", OnAction: func(string) {}}
			if variant == "rich" {
				groups[0].Items[0].Description = "A longer explanation of this action"
			} else if variant == "explicit" {
				o.Width = 240
			}
			ui.Column(c).Padding(20).Children(func() { menu.DropdownMenu(c, &open, groups, o) })
		}, 600, 300)
		menuClick(t, tt, "Actions")
		width := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds.W
		if (variant == "short" && (width < 120 || width > 200)) || (variant == "rich" && width != 280) || (variant == "explicit" && width != 240) {
			t.Fatalf("%s panel width = %g", variant, width)
		}
	}
}
