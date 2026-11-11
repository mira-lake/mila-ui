package mila

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// MenuBarMenu is a named top-level menu. IDs are stable and unique in the bar;
// Groups use the same entries, icons, checks and submenus as DropdownMenu.
type MenuBarMenu struct {
	ID, Label string
	Icon      *ui.SVG
	Disabled  bool
	Groups    []MenuGroup
}

// MenuBarOptions describes an in-window application menu bar. Width/MaxHeight
// bound its popups as in MenuOptions. Commands and shortcut registration belong
// to the host; displaying a shortcut does not register it.
type MenuBarOptions struct {
	Label            string
	Disabled         bool
	Width, MaxHeight float32
	Appearance       *Appearance
	OnAction         func(string)
}

// MenuBar builds one native horizontal focus group of native menu triggers.
// Retain openID with the original window; empty means closed. Only one top-level
// popup opens. The closed bar uses native roving focus; the open bar switches on
// pointer entry, or Left/Right at the root (Right opens a highlighted submenu).
// Native menus own item navigation, typeahead, checks, dismissal and focus return.
// The returned bar and all native parts expire after this build.
func MenuBar(c *ui.Context, openID *string, menus []MenuBarMenu, o MenuBarOptions) ui.Element {
	bar := ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Role(ui.RoleMenuBar).
		Label(o.Label).FocusGroup(ui.Horizontal).Disabled(o.Disabled).
		Padding(3).Radius(c.Theme().Radius).Border(1, c.Theme().Border)
	hover := ui.Local(bar, "hover", func() string { return "" })
	parts := make([]ui.MenuParts, len(menus))
	opened := make([]bool, len(menus))
	previous := *openID
	active, hovered := -1, ""
	bar.Children(func() {
		ui.Row(c).Gap(2).Children(func() {
			for i, menu := range menus {
				c.Key(menu.ID)
				opened[i] = !o.Disabled && !menu.Disabled && menu.ID == previous
				parts[i] = ui.MenuBase(c, &opened[i])
				trigger := parts[i].Trigger
				StyleButton(c, trigger, ButtonStyle{Variant: Quiet, Size: Small, Disabled: o.Disabled || menu.Disabled, ReduceMotion: true}).
					Role(ui.RoleMenuItem).Label(menu.Label).Gap(SpaceInline)
				trigger.Children(func() {
					if menu.Icon != nil {
						ui.Icon(c, menu.Icon).Size(IconSmall, IconSmall)
					}
					ui.Text(c, menu.Label)
				})
				if trigger.IsDisabled() {
					opened[i] = false
				}
				if opened[i] {
					active = i
				}
				if trigger.Hovered() && !trigger.IsDisabled() {
					hovered = menu.ID
				}
			}
		})
		// Construct every native trigger before choosing the winner, so a click
		// later in the row can replace an earlier open menu in the same pass.
		for i, menu := range menus {
			if opened[i] && menu.ID != previous {
				active = i
			}
		}
		if active >= 0 && hovered != "" && hovered != *hover && c.Preferences().Hover() {
			for i, menu := range menus {
				if menu.ID == hovered {
					active = i
					break
				}
			}
		}
		*hover = hovered
		*openID = ""
		for i := range opened {
			opened[i] = i == active
		}
		if active < 0 {
			return
		}
		*openID = menus[active].ID
		trigger := parts[active].Trigger
		if *openID != previous {
			// The new overlay must remember a surviving trigger as its opener,
			// rather than the old menu panel that is about to disappear.
			trigger.Focus()
			// A hovered trigger initializes its native popup on the next pass.
			c.After(time.Nanosecond)
		}
		trigger.Background(c.Theme().SurfacePressed)
		trigger.ScrollIntoView()
		navigate := func(panel ui.Element, submenu bool) {
			if !panel.Focused() {
				return
			}
			into, out := ui.KeyRight, ui.KeyLeft
			if c.Direction() == ui.RightToLeft {
				into, out = out, into
			}
			step := 0
			if panel.Shortcut(0, out) {
				step = -1
			} else if !submenu && panel.Shortcut(0, into) {
				step = 1
			}
			if step == 0 {
				return
			}
			for n := 1; n <= len(menus); n++ {
				i := (active + step*n + len(menus)) % len(menus)
				if !menus[i].Disabled {
					*openID = menus[i].ID
					parts[i].Trigger.Focus()
					return
				}
			}
		}
		buildMenuPopupNavigation(c, parts[active], menus[active].Groups, MenuOptions{
			Label: menus[active].Label, Width: o.Width, MaxHeight: o.MaxHeight,
			Appearance: o.Appearance, OnAction: o.OnAction,
		}, true, navigate)
		if *openID == menus[active].ID && !opened[active] {
			*openID = ""
		}
	})
	return bar
}
