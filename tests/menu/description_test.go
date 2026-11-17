package menu_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlineDescriptionKeepsCompactGeometryAndAccessibleCopy(t *testing.T) {
	for _, width := range []int{240, 480} {
		for _, dark := range []bool{false, true} {
			open, last := false, ""
			description := strings.Repeat("Manage complex tasks 管理复杂的任务 ", 12)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Padding(12).Children(func() {
					menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "tools", Items: []menu.MenuEntry{
						{ID: "files", Label: "Files"},
						{ID: "goal", Label: "Goal", Description: "Set a goal", InlineDescription: true, Disabled: true},
						{ID: "plan", Label: "Plan mode", Description: description, InlineDescription: true},
					}}}, menu.MenuOptions{Label: "Add", Width: 360, OnAction: func(id string) { last = id }})
				})
			}, width, 400)
			menuClick(t, tt, "Add")
			plain := menuAccess(t, tt, ui.RoleMenuItem, "Files")
			plan := menuAccess(t, tt, ui.RoleMenuItem, "Plan mode")
			if plan.Bounds.H != plain.Bounds.H || plan.Description != description {
				t.Fatalf("inline copy wrapped or lost accessible description: %+v vs %+v", plan, plain)
			}
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if last != "plan" || open || !tt.Focused("Add") {
				t.Fatal("inline description changed navigation, dispatch or focus return")
			}
		}
	}
}
