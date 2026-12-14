package menu_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestShortMenuFitsContentAndKeepsGapAfterFlip(t *testing.T) {
	for _, bottom := range []bool{false, true} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			attrs := []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Start)}
			if bottom {
				attrs = append(attrs, s.Justify(s.End))
			}
			ui.Column().Style(attrs...).Children(func() {
				m := button.MenuButton(open, "Actions", button.Options{})
				m.Popup(func(panel ui.Element) {
					menu.StyleMenuPanel(panel).Label("Short")
					menu.StyleMenuItem(m.Item()).Label("Open").Children(func() { ui.Text("Open") })
				})
			})
		}, testkit.WithSize(600, 300))
		tt := h.Tester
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
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			groups := []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{{ID: "open", Label: "Open"}}}}
			o := menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}}
			if variant == "rich" {
				groups[0].Items[0].Description = "A longer explanation of this action"
			} else if variant == "explicit" {
				o.Width = 240
			}
			ui.Column().Style(s.Padding(20)).Children(func() { menu.DropdownMenu(open, groups, o) })
		}, testkit.WithSize(600, 300))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		width := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds.W
		if (variant == "short" && (width < 120 || width > 200)) || (variant == "rich" && width != 280) || (variant == "explicit" && width != 240) {
			t.Fatalf("%s panel width = %g", variant, width)
		}
	}
}

func TestDropdownMenuNaNDimensionsUseDefaults(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{{ID: "copy", Label: "Copy"}}}},
				menu.Options{Label: prop.Str("Actions"), Placement: menu.MenuAfter, Width: float32(math.NaN()), MaxHeight: float32(math.NaN()), OnAction: func(string) {}})
		})
	}, testkit.WithSize(640, 340))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	popup := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if !(popup.W == 280 && popup.X >= trigger.X+trigger.W+3.9 && popup.X+popup.W <= 628.1 && popup.H > 0 && popup.H <= 316) {
		t.Fatalf("invalid dimensions broke side attachment: trigger=%+v panel=%+v", trigger, popup)
	}
}
