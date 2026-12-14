package menu_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStyleMenuPanelPreservesExplicitUpwardAnchor(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Justify(s.End), s.Align(s.Start)).Children(func() {
			m := button.MenuButton(open, "Actions", button.Options{})
			m.Popup(func(panel ui.Element) {
				menu.StyleMenuPanel(panel).Label("Upward")
				menu.StyleMenuItem(m.Item()).Label("Open").Children(func() { ui.Text("Open") })
			}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 4, EdgeMargin: 12})
		})
	}, testkit.WithSize(520, 280), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	menuClick(t, tt, "Actions")
	for frame := 0; frame < 4; frame++ {
		tt.Frame()
		trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		panel := menuAccess(t, tt, ui.RoleMenu, "Upward").Bounds
		gap := trigger.Y - (panel.Y + panel.H)
		if math.Abs(float64(gap-4)) > 0.2 {
			t.Fatalf("frame %d: explicit upward StyleMenuPanel lost 4 DIP gap: trigger=%v panel=%v gap=%g", frame, trigger, panel, gap)
		}
	}
}

func TestStyleMenuPanelTracksSameAxisPlacementChange(t *testing.T) {
	open := ui.NewSignal(false)
	above := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Justify(s.Center), s.Align(s.Start)).Children(func() {
			ui.DynamicOn(above.Get, func(isAbove bool) {
				pl := menu.MenuBelowStart
				if isAbove {
					pl = menu.MenuAboveStart
				}
				menu.DropdownMenu(open, []menu.MenuGroup{{ID: "g", Items: []menu.Entry{{ID: "open", Label: "Open"}}}}, menu.Options{
					Label:     prop.Str("Actions"),
					Placement: pl,
					OnAction:  func(string) {},
				})
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	menuClick(t, tt, "Actions")
	tt.Frame()
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	panel := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if gap := panel.Y - (trigger.Y + trigger.H); math.Abs(float64(gap-4)) > 0.2 {
		t.Fatalf("initial below placement drifted: trigger=%v panel=%v gap=%g", trigger, panel, gap)
	}

	// Switch from below to above via DynamicOn.
	above.Set(true)
	tt.Frame()
	open.Set(true)
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		trigger = menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		panel = menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		if gap := trigger.Y - (panel.Y + panel.H); math.Abs(float64(gap-4)) > 0.2 {
			t.Fatalf("frame %d: switching to above left stale gap: trigger=%v panel=%v gap=%g", frame, trigger, panel, gap)
		}
	}

	// Switch back from above to below via DynamicOn.
	above.Set(false)
	tt.Frame()
	open.Set(true)
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		trigger = menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		panel = menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		if gap := panel.Y - (trigger.Y + trigger.H); math.Abs(float64(gap-4)) > 0.2 {
			t.Fatalf("frame %d: switching back to below left stale gap: trigger=%v panel=%v gap=%g", frame, trigger, panel, gap)
		}
	}
}

func TestDropdownMenuAboveClampsHeightInShortViewport(t *testing.T) {
	items := make([]menu.Entry, 16)
	for i := range items {
		items[i] = menu.Entry{ID: fmt.Sprintf("item-%02d", i), Label: fmt.Sprintf("Command %02d", i)}
	}
	for _, placement := range []menu.Placement{menu.MenuAboveStart, menu.MenuAboveEnd} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End), s.Align(s.End)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{ID: "cmds", Items: items}}, menu.Options{
					Label:     prop.Str("Commands"),
					Placement: placement,
					OnAction:  func(string) {},
				})
			})
		}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester

		menuClick(t, tt, "Commands")
		tt.Frame()
		trigger := menuAccess(t, tt, ui.RoleMenuButton, "Commands").Bounds
		panel := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds
		gap := trigger.Y - (panel.Y + panel.H)
		if panel.Y < 11.9 {
			t.Fatalf("placement=%d clipped top edge margin: panel=%v", placement, panel)
		}
		if math.Abs(float64(gap-4)) > 0.5 {
			t.Fatalf("placement=%d did not stay strictly above trigger: trigger=%v panel=%v gap=%g", placement, trigger, panel, gap)
		}
	}
}

func TestDropdownMenuCentersInRowAndAvoidsEmptySpaceHover(t *testing.T) {
	t.Run("vertical-center-in-row", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Button("Tall").Style(s.Height(48))
				menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
			})
		}, testkit.WithSize(480, 240), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester

		tall, _ := tt.AccessByRole(ui.RoleButton, "Tall")
		trig := menuAccess(t, tt, ui.RoleMenuButton, "Actions")
		tallMid := tall.Bounds.Y + tall.Bounds.H/2
		trigMid := trig.Bounds.Y + trig.Bounds.H/2
		if math.Abs(float64(tallMid-trigMid)) > 1.5 {
			t.Fatalf("DropdownMenu did not center vertically in Row: tall=%v trigger=%v", tall.Bounds, trig.Bounds)
		}
	})

	t.Run("column-empty-space-does-not-hover-open", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}})
			})
		}, testkit.WithSize(520, 280), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester

		trig := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		if trig.W > 220 {
			t.Fatalf("DropdownMenu trigger stretched in Column: %v", trig)
		}
		// Hover empty space to the right of the trigger inside the same Column row.
		tt.MoveTo(ui.Point{X: trig.X + trig.W + 120, Y: trig.Y + trig.H/2})
		tt.Advance(250 * time.Millisecond)
		if open.Peek() {
			t.Fatal("hovering empty space beside DropdownMenu opened hover menu")
		}
	})
}

func TestStyleMenuItemAndFooterUseNeutralSurfaceHover(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		dark := mode == theme.AppearanceDark
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					m := button.MenuButton(open, "Actions", button.Options{})
					m.Popup(func(panel ui.Element) {
						menu.StyleMenuPanel(panel).Label("Neutral")
						menu.StyleMenuItem(m.Item()).Label("Open").Children(func() { ui.Text("Open") })
					})
				})
			}, testkit.WithSize(420, 260), testkit.WithMode(mode))
			tt := h.Tester

			menuClick(t, tt, "Actions")
			tt.Key(0, ui.KeyDown)
			item := menuAccess(t, tt, ui.RoleMenuItem, "Open").Bounds
			img := tt.Image()
			px := img.RGBAAt(int(item.X+item.W-8), int(item.Y+item.H/2))
			th := theme.Theme(dark)
			distHover := math.Abs(float64(px.R)-float64(th.SurfaceHover.R)) + math.Abs(float64(px.G)-float64(th.SurfaceHover.G)) + math.Abs(float64(px.B)-float64(th.SurfaceHover.B))
			distAccent := math.Abs(float64(px.R)-float64(th.Accent.R)) + math.Abs(float64(px.G)-float64(th.Accent.G)) + math.Abs(float64(px.B)-float64(th.Accent.B))
			if distHover >= distAccent || distHover > 30 {
				t.Fatalf("highlighted StyleMenuItem background (%v) did not match neutral SurfaceHover (%v) vs Accent (%v)", px, th.SurfaceHover, th.Accent)
			}
		})
	}
}

func TestDropdownMenuAutoWidensForInlineDescriptionAndBadge(t *testing.T) {
	open := ui.NewSignal(false)
	selected := ui.NewSignal(true)
	groups := []menu.MenuGroup{{
		ID: "models",
		Items: []menu.Entry{
			{
				ID:                "pro",
				Label:             "Extended Reasoning Model",
				Description:       "Deep multi-step planning",
				InlineDescription: true,
				Badge:             &badge.Item{Text: "NEW", Tone: badge.BadgeAccent},
				Selected:          selected,
			},
			{
				ID:    "fast",
				Label: "Fast",
				Icon:  nil,
			},
		},
	}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label:    prop.Str("Models"),
				OnAction: func(string) {},
				Footer: func() []menu.MenuFooterAction {
					return []menu.MenuFooterAction{{ID: "manage", Label: "Manage", Icon: icons.SlidersHorizontal()}}
				},
			})
		})
	}, testkit.WithSize(720, 360), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	menuClick(t, tt, "Models")
	panel := menuAccess(t, tt, ui.RoleMenu, "Models").Bounds
	if panel.W <= 280 {
		t.Fatalf("menu with long inline description and badge did not widen beyond 280: width=%g", panel.W)
	}
}

func TestDropdownMenuAccountsForIconAndSubtleBadgeWidths(t *testing.T) {
	measurePanel := func(label string, bo badge.Item) (panel, textRect, badgeRect ui.Rect, hasBadgeText bool) {
		t.Helper()
		open := ui.NewSignal(false)
		groups := []menu.MenuGroup{{
			ID: "items",
			Items: []menu.Entry{{
				ID:    "row",
				Label: label,
				Icon:  icons.Sparkles(),
				Badge: &bo,
			}},
		}}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				menu.DropdownMenu(open, groups, menu.Options{
					Label:    prop.Str("Actions"),
					OnAction: func(string) {},
				})
			})
		}, testkit.WithSize(720, 320), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		panel = menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		var ok bool
		textRect, ok = tt.Find(label)
		if !ok {
			t.Fatalf("missing row label %q", label)
		}
		if disp := badge.BadgeDisplayText(bo); disp != "" {
			badgeRect, ok = tt.Find(disp)
			if !ok {
				t.Fatalf("missing badge text %q", disp)
			}
			hasBadgeText = true
			if badgeRect.X < textRect.X || badgeRect.X+badgeRect.W > textRect.X+textRect.W+0.5 || badgeRect.X+badgeRect.W > panel.X+panel.W+0.5 {
				t.Fatalf("badge %q (%+v) overflowed row (%+v) or panel (%+v)", disp, badgeRect, textRect, panel)
			}
		}
		return panel, textRect, badgeRect, hasBadgeText
	}

	const longLabel = "Extended Reasoning Pipeline Runner"
	dotPanel, _, _, _ := measurePanel(longLabel, badge.Item{Dot: true, Tone: badge.BadgeSuccess})
	iconOnlyPanel, _, _, _ := measurePanel(longLabel, badge.Item{Icon: icons.Check(), Tone: badge.BadgeSuccess})
	if iconOnlyPanel.W < dotPanel.W+7 {
		t.Fatalf("pure-icon badge panel width = %g, want >= dot panel %g + 7", iconOnlyPanel.W, dotPanel.W)
	}

	countPanel, _, _, _ := measurePanel(longLabel, badge.Item{Count: 12, Tone: badge.BadgeDanger})
	iconCountPanel, _, _, _ := measurePanel(longLabel, badge.Item{Icon: icons.Bell(), Count: 12, Tone: badge.BadgeDanger})
	if iconCountPanel.W < countPanel.W+10 {
		t.Fatalf("icon+count badge panel width = %g, want >= count panel %g + 10", iconCountPanel.W, countPanel.W)
	}

	textPanel, _, _, _ := measurePanel(longLabel, badge.Item{Text: "PRO", Tone: badge.BadgeBrand})
	iconTextPanel, _, _, _ := measurePanel(longLabel, badge.Item{Icon: icons.Star(), Text: "PRO", Tone: badge.BadgeBrand})
	if iconTextPanel.W < textPanel.W+10 {
		t.Fatalf("icon+text badge panel width = %g, want >= text panel %g + 10", iconTextPanel.W, textPanel.W)
	}

	solidBetaPanel, _, _, _ := measurePanel(longLabel, badge.Item{Text: "BETA", Tone: badge.BadgeAccent})
	subtleBetaPanel, _, _, _ := measurePanel(longLabel, badge.Item{Text: "BETA", Tone: badge.BadgeAccent, Subtle: true})
	if subtleBetaPanel.W < solidBetaPanel.W+1.5 {
		t.Fatalf("subtle+text badge panel width = %g, want >= solid panel %g + 1.5", subtleBetaPanel.W, solidBetaPanel.W)
	}
}
