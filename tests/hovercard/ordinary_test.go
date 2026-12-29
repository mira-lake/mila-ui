package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCardOrdinaryOverlay(t *testing.T) {
	for _, mode := range []string{"select", "menu"} {
		t.Run(mode, func(t *testing.T) {
			var scope hovercard.Scope
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(24), s.Align(s.Start)).Children(func() {
					hovercard.HoverCard(ui.Button("Details"), hovercard.Options{Interactive: true, Scope: &scope}, func() {
						if mode == "menu" {
							menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{ID: "a", Label: "Alpha"}}}}, menu.Options{Label: prop.Str("Model"), OnAction: func(string) {}})
						} else {
							picker.Select(ui.NewSignal(""), []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: prop.Str("Model")})
						}
					})
				})
			}, testkit.WithSize(800, 600))
			moveToHoverTrigger(t, h, "Details")
			h.Advance(time.Second)
			h.Advance(time.Second)
			trigger := ui.RolePopUpButton
			if mode == "menu" {
				trigger = ui.RoleMenuButton
			}
			h.ClickAt(h.MustAccessByRole(trigger, "Model").Bounds.Center())
			h.Frame()
			h.Key(0, ui.KeyHome)
			if !scope.Open() || !h.Focused("Alpha") {
				t.Fatal("missing child focus")
			}
			h.MoveTo(ui.Point{X: 780, Y: 570})
			h.Advance(180 * time.Millisecond)
			if !scope.Open() {
				t.Fatal("closed while child held focus")
			}
		})
	}
}
