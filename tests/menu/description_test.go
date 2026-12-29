package menu_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlineDescriptionKeepsCompactGeometryAndAccessibleCopy(t *testing.T) {
	for _, width := range []float32{240, 480} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			open := ui.NewSignal(false)
			last := ""
			description := strings.Repeat("Manage complex tasks 管理复杂的任务 ", 12)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					menu.DropdownMenu(open, []menu.MenuGroup{{ID: "tools", Items: []menu.Entry{
						{ID: "files", Label: "Files"},
						{ID: "goal", Label: "Goal", Description: "Set a goal", InlineDescription: true, Disabled: true},
						{ID: "plan", Label: "Plan mode", Description: description, InlineDescription: true},
					}}}, menu.Options{Label: prop.Str("Add"), Width: 360, OnAction: func(id string) { last = id }})
				})
			}, testkit.WithSize(width, 400), testkit.WithMode(mode))
			tt := h.Tester
			menuClick(t, tt, "Add")
			plain := menuAccess(t, tt, ui.RoleMenuItem, "Files")
			plan := menuAccess(t, tt, ui.RoleMenuItem, "Plan mode")
			halfLine := h.Tokens().Peek().Typography.Body / 2
			heightDiff := float32(math.Abs(float64(plan.Bounds.H - plain.Bounds.H)))
			if heightDiff >= halfLine || plan.Description != description {
				t.Fatalf("inline copy wrapped or lost accessible description (height diff %g >= %g): %+v vs %+v", heightDiff, halfLine, plan, plain)
			}
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if last != "plan" || open.Peek() || !tt.Focused("Add") {
				t.Fatal("inline description changed navigation, dispatch or focus return")
			}
		}
	}
}

func TestMenuRetainedDescription(t *testing.T) {
	value := ui.NewSignal("")
	tt := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), func() []menu.MenuGroup {
			return []menu.MenuGroup{{Items: []menu.Entry{{ID: "one", Label: "First", Description: "Notes", Value: value.Get()}}}}
		}, menu.Options{Label: prop.Str("Options")})
	}).Tester
	for _, v := range []string{"", "3", "", "4"} {
		value.Set(v)
		tt.Frame()
		got := menuAccess(t, tt, ui.RoleMenuItem, "First").Description
		if strings.Count(got, "Notes") != 1 || !strings.Contains(got, v) {
			t.Fatalf("description with value %q: %q", v, got)
		}
	}
}
