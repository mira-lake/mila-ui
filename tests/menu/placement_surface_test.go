package menu_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStyleMenuPanelPreservesExplicitUpwardAnchor(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Justify(ui.End).AlignItems(ui.Start).Children(func() {
			m := button.MenuButton(c, &open, "Actions", button.Options{})
			m.Popup(func(panel ui.Element) {
				panel.AttachTo(m.Trigger, ui.AnchorTopStart, ui.AnchorBottomStart)
				menu.StyleMenuPanel(c, panel).Label("Upward")
				menu.StyleMenuItem(c, m.Item()).Label("Open").Children(func() { ui.Text(c, "Open") })
			})
		})
	}, 520, 280)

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
	open, above := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Justify(ui.Center).AlignItems(ui.Start).Children(func() {
			m := button.MenuButton(c, &open, "Actions", button.Options{})
			m.Popup(func(panel ui.Element) {
				if above {
					panel.AttachTo(m.Trigger, ui.AnchorTopStart, ui.AnchorBottomStart)
				} else {
					panel.AttachTo(m.Trigger, ui.AnchorBottomStart, ui.AnchorTopStart)
				}
				menu.StyleMenuPanel(c, panel).Label("Dynamic")
				menu.StyleMenuItem(c, m.Item()).Label("Open").Children(func() { ui.Text(c, "Open") })
			})
		})
	}, 520, 320)

	menuClick(t, tt, "Actions")
	tt.Frame()
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	panel := menuAccess(t, tt, ui.RoleMenu, "Dynamic").Bounds
	if gap := panel.Y - (trigger.Y + trigger.H); math.Abs(float64(gap-4)) > 0.2 {
		t.Fatalf("initial below placement drifted: trigger=%v panel=%v gap=%g", trigger, panel, gap)
	}

	// Switch from below to above on the same vertical axis while open.
	above = true
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		trigger = menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		panel = menuAccess(t, tt, ui.RoleMenu, "Dynamic").Bounds
		if gap := trigger.Y - (panel.Y + panel.H); math.Abs(float64(gap-4)) > 0.2 {
			t.Fatalf("frame %d: switching to above left stale gap: trigger=%v panel=%v gap=%g", frame, trigger, panel, gap)
		}
	}

	// Switch back from above to below while still open.
	above = false
	for frame := 0; frame < 3; frame++ {
		tt.Frame()
		trigger = menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		panel = menuAccess(t, tt, ui.RoleMenu, "Dynamic").Bounds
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
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Justify(ui.End).AlignItems(ui.End).Children(func() {
				menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "cmds", Items: items}}, menu.Options{
					Label:     "Commands",
					Placement: placement,
					OnAction:  func(string) {},
				})
			})
		}, 480, 260)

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
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Row(c).FillWidth().Padding(16).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Button(c, "Tall").Height(48)
				menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", OnAction: func(string) {}})
			})
		}, 480, 240)

		tall, _ := tt.AccessByRole(ui.RoleButton, "Tall")
		trig := menuAccess(t, tt, ui.RoleMenuButton, "Actions")
		tallMid := tall.Bounds.Y + tall.Bounds.H/2
		trigMid := trig.Bounds.Y + trig.Bounds.H/2
		if math.Abs(float64(tallMid-trigMid)) > 1.5 {
			t.Fatalf("DropdownMenu did not center vertically in Row: tall=%v trigger=%v", tall.Bounds, trig.Bounds)
		}
	})

	t.Run("column-empty-space-does-not-hover-open", func(t *testing.T) {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(20).Children(func() {
				menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", Hover: true, OnAction: func(string) {}})
			})
		}, 520, 280)

		trig := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		if trig.W > 220 {
			t.Fatalf("DropdownMenu trigger stretched in Column: %v", trig)
		}
		// Hover empty space to the right of the trigger inside the same Column row.
		tt.Move(trig.X+trig.W+120, trig.Y+trig.H/2)
		tt.Advance(250 * time.Millisecond)
		if open {
			t.Fatal("hovering empty space beside DropdownMenu opened hover menu")
		}
	})
}

func TestStyleMenuItemAndFooterUseNeutralSurfaceHover(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() {
					m := button.MenuButton(c, &open, "Actions", button.Options{})
					m.Popup(func(panel ui.Element) {
						menu.StyleMenuPanel(c, panel).Label("Neutral")
						menu.StyleMenuItem(c, m.Item()).Label("Open").Children(func() { ui.Text(c, "Open") })
					})
				})
			}, 420, 260)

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
	open := false
	selected := true
	groups := []menu.MenuGroup{{
		ID: "models",
		Items: []menu.Entry{
			{
				ID:                "pro",
				Label:             "Extended Reasoning Model",
				Description:       "Deep multi-step planning",
				InlineDescription: true,
				Badge:             &badge.Options{Text: "NEW", Tone: badge.BadgeAccent},
				Selected:          &selected,
			},
			{
				ID:    "fast",
				Label: "Fast",
				Icon:  nil,
			},
		},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label:    "Models",
				OnAction: func(string) {},
				Footer:   []menu.MenuFooterAction{{ID: "manage", Label: "Manage", Icon: icons.SlidersHorizontal()}},
			})
		})
	}, 720, 360)

	menuClick(t, tt, "Models")
	panel := menuAccess(t, tt, ui.RoleMenu, "Models").Bounds
	if panel.W <= 280 {
		t.Fatalf("menu with long inline description and badge did not widen beyond 280: width=%g", panel.W)
	}
}

func TestDropdownMenuAccountsForIconAndSubtleBadgeWidths(t *testing.T) {
	measurePanel := func(label string, bo badge.Options) (panel, textRect, badgeRect ui.Rect, hasBadgeText bool) {
		t.Helper()
		open := false
		groups := []menu.MenuGroup{{
			ID: "items",
			Items: []menu.Entry{{
				ID:    "row",
				Label: label,
				Icon:  icons.Sparkles(),
				Badge: &bo,
			}},
		}}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(20).Children(func() {
				menu.DropdownMenu(c, &open, groups, menu.Options{
					Label:    "Actions",
					OnAction: func(string) {},
				})
			})
		}, 720, 320)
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
	dotPanel, _, _, _ := measurePanel(longLabel, badge.Options{Dot: true, Tone: badge.BadgeSuccess})
	iconOnlyPanel, _, _, _ := measurePanel(longLabel, badge.Options{Icon: icons.Check(), Tone: badge.BadgeSuccess})
	if iconOnlyPanel.W < dotPanel.W+7 {
		t.Fatalf("pure-icon badge panel width = %g, want >= dot panel %g + 7", iconOnlyPanel.W, dotPanel.W)
	}

	countPanel, _, _, _ := measurePanel(longLabel, badge.Options{Count: 12, Tone: badge.BadgeDanger})
	iconCountPanel, _, _, _ := measurePanel(longLabel, badge.Options{Icon: icons.Bell(), Count: 12, Tone: badge.BadgeDanger})
	if iconCountPanel.W < countPanel.W+10 {
		t.Fatalf("icon+count badge panel width = %g, want >= count panel %g + 10", iconCountPanel.W, countPanel.W)
	}

	textPanel, _, _, _ := measurePanel(longLabel, badge.Options{Text: "PRO", Tone: badge.BadgeBrand})
	iconTextPanel, _, _, _ := measurePanel(longLabel, badge.Options{Icon: icons.Star(), Text: "PRO", Tone: badge.BadgeBrand})
	if iconTextPanel.W < textPanel.W+10 {
		t.Fatalf("icon+text badge panel width = %g, want >= text panel %g + 10", iconTextPanel.W, textPanel.W)
	}

	solidBetaPanel, _, _, _ := measurePanel(longLabel, badge.Options{Text: "BETA", Tone: badge.BadgeAccent})
	subtleBetaPanel, _, _, _ := measurePanel(longLabel, badge.Options{Text: "BETA", Tone: badge.BadgeAccent, Subtle: true})
	if subtleBetaPanel.W < solidBetaPanel.W+1.5 {
		t.Fatalf("subtle+text badge panel width = %g, want >= solid panel %g + 1.5", subtleBetaPanel.W, solidBetaPanel.W)
	}
}
