package menubar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuBarMenu is a named top-level menu. IDs are stable and unique in the bar;
// Groups use the same entries, icons, checks and submenus as DropdownMenu.
type MenuBarMenu struct {
	ID, Label        string
	Icon             *ui.SVG
	IconBadge, Badge *badge.Options
	Disabled         bool
	Groups           []menupkg.MenuGroup
}

// Options describes an in-window application menu bar. Width/MaxHeight
// bound its popups as in menu.Options. Commands and shortcut registration belong
// to the host; displaying a shortcut does not register it.
type Options struct {
	Label            string
	Disabled         bool
	Width, MaxHeight float32
	OnAction         func(string)
}

type menuBarInteraction struct {
	owner          *string
	active         string
	id             string
	pointer        [2]float32
	keyboardReturn string
	quietPointer   bool
}

type menuBarMountKey struct{}

func closeMenuBar(openID *string) { *openID = "" }

// MenuBar builds one native horizontal focus group of native menu triggers.
// Retain openID with the original window; empty means closed. Only one top-level
// popup opens. The closed bar uses native roving focus; the open bar switches on
// pointer entry, or Left/Right at the root (Right opens a highlighted submenu).
// Native menus own item navigation, typeahead, checks, dismissal and focus return.
// The returned bar and all native parts expire after this build.
func MenuBar(c *ui.Context, openID *string, menus []MenuBarMenu, o Options) ui.Element {
	bar := ui.ScrollHorizontal(c)
	mount.Bind(c, bar, menuBarMountKey{}, openID, closeMenuBar)
	if openID == nil {
		bar.Hidden(true)
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	bar.FillWidth().MinWidth(0).Role(ui.RoleMenuBar).
		Label(o.Label).FocusGroup(ui.Horizontal).Disabled(o.Disabled).
		Padding(3).Radius(tok.Radius.Control).Border(1, tok.Border.Base)
	wasVisible := ui.Local(bar, "visible", func() bool { return false })
	visible := bar.InView()
	*wasVisible = *wasVisible || visible
	unavailable := c.WindowHidden() || bar.IsDisabled() || *wasVisible && !visible
	interaction := ui.Local(bar, "interaction", func() menuBarInteraction { return menuBarInteraction{} })
	if unavailable {
		*openID = ""
	}
	if unavailable || interaction.owner != openID {
		*interaction = menuBarInteraction{owner: openID}
	}
	bar.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			interaction.keyboardReturn = ""
			interaction.quietPointer = false
		}
	})
	var partScratch [16]ui.MenuParts
	var openScratch [len(partScratch)]bool
	n := len(menus)
	var parts []ui.MenuParts
	var opened []bool
	if n <= len(partScratch) {
		parts, opened = partScratch[:n], openScratch[:n]
	} else {
		parts, opened = make([]ui.MenuParts, n), make([]bool, n)
	}
	type menubarOpenBinding struct {
		openID *string
		epoch  uint64
	}
	openBinding := ui.Local(bar, "menubar-open-binding", func() menubarOpenBinding { return menubarOpenBinding{openID: openID} })
	if openBinding.openID != openID {
		openBinding.openID = openID
		openBinding.epoch++
	}
	itemsKey := "menubar-items-" + strconv.FormatUint(openBinding.epoch, 10)
	previous := *openID
	active, hovered := -1, ""
	bar.Children(func() {
		ui.Row(c.Key(itemsKey)).Gap(2).Children(func() {
			for i, menu := range menus {
				c.Key(menu.ID)
				opened[i] = !unavailable && !menu.Disabled && menu.ID == previous
				parts[i] = ui.MenuBase(c, &opened[i])
				trigger := parts[i].Trigger
				trigDisabled := o.Disabled || menu.Disabled
				button.StyleButton(c, trigger, button.Style{Variant: button.Quiet, Size: button.Small, Disabled: trigDisabled, ReduceMotion: true}).
					Role(ui.RoleMenuItem).Label(menu.Label).Gap(theme.SpaceInline).FocusRingOffset(-2)
				var description string
				if menu.IconBadge != nil {
					description = badge.AccessibleSummary(c, *menu.IconBadge)
				}
				if menu.Badge != nil {
					if summary := badge.AccessibleSummary(c, *menu.Badge); summary != "" && summary != description {
						if description == "" {
							description = summary
						} else {
							description += " · " + summary
						}
					}
				}
				if description != "" {
					trigger.Description(description)
				}
				if unavailable || trigger.IsDisabled() {
					opened[i] = false
				}
				if opened[i] {
					active = i
				}
				if !unavailable && trigger.Hovered() && !trigger.IsDisabled() {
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
		x, y, _ := bar.PointerPosition()
		x, y = bar.LocalToWindow(x, y)
		pointer := [2]float32{x, y}
		moved := overlay.PointerMoved(x, y, interaction.pointer[0], interaction.pointer[1], 1e-3)
		if moved {
			interaction.quietPointer = false
		}
		if active >= 0 && c.Preferences().Hover() {
			// Scrolling or reordering can move a different trigger beneath a
			// stationary pointer. Only actual pointer entry takes over from keys.
			if previous != "" && hovered != "" && hovered != interaction.id && moved {
				for i, menu := range menus {
					if menu.ID == hovered {
						active = i
						break
					}
				}
			}
		}
		interaction.pointer = pointer
		interaction.id = hovered
		*openID = ""
		for i, menu := range menus {
			opened[i] = i == active
			trigger := parts[i].Trigger
			background := ui.Transparent
			switch {
			case opened[i] || (active < 0 && !trigger.IsDisabled() && trigger.Pressed()):
				background = tok.Surface.Pressed
			case active < 0 && !interaction.quietPointer && menu.ID == hovered:
				background = tok.Surface.Hover
			}
			trigger.Background(background)
			if active < 0 && menu.ID == interaction.keyboardReturn && trigger.Focused() && !trigger.FocusVisible() {
				// Escape dismisses a pointer-opened native popup without
				// setting native focus-visible. Mark the returned opener.
				trigger.BorderColor(tok.Focus.Ring)
			}
			cutout := theme.Composite(background, tok.Surface.Canvas)
			menuBarTriggerContent(c, trigger, menu, cutout)
		}
		if active < 0 {
			interaction.active = ""
			return
		}
		*openID = menus[active].ID
		trigger := parts[active].Trigger
		if *openID != interaction.active {
			// Native overlays remember the focus at creation. This also covers
			// a host changing openID while focus is in the outgoing popup.
			trigger.Focus()
			interaction.keyboardReturn = ""
			interaction.active = *openID
		}
		if *openID != previous {
			// A hovered trigger initializes its native popup on the next pass.
			c.After(time.Nanosecond)
		}
		trigger.ScrollIntoView()
		activeID := menus[active].ID
		navigate := func(panel ui.Element, submenu bool) {
			panel.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && ev.Key == ui.KeyEscape {
					interaction.keyboardReturn = activeID
					interaction.quietPointer = true
				}
			})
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
			for n := 1; n < len(menus); n++ {
				i := (active + step*n + len(menus)) % len(menus)
				if !menus[i].Disabled {
					*openID = menus[i].ID
					parts[i].Trigger.Focus()
					return
				}
			}
		}
		menupkg.BuildPopupNavigation(c, parts[active], menus[active].Groups, menupkg.Options{
			Label: menus[active].Label, Width: o.Width, MaxHeight: o.MaxHeight,
			OnAction: o.OnAction,
		}, true, navigate)
		if *openID == activeID && !opened[active] {
			*openID = ""
			interaction.active = ""
			if interaction.keyboardReturn == activeID {
				// The native overlay restores focus after this build.
				c.After(time.Nanosecond)
			}
		}
	})
	return bar
}

func menuBarTriggerContent(c *ui.Context, trigger ui.Element, menu MenuBarMenu, cutout ui.Color) {
	trigDisabled := trigger.IsDisabled()
	trigger.Children(func() {
		if menu.Icon != nil {
			if menu.IconBadge != nil {
				bo := *menu.IconBadge
				bo.Size = badge.BadgeSmall
				bo.Decorative = true
				bo.Disabled = bo.Disabled || trigDisabled
				if bo.CutoutColor.A == 0 && !bo.NoCutout {
					bo.CutoutColor = cutout
				}
				c.Key("icon-badge")
				badge.BadgeBox(c, bo, func() {
					ui.Icon(c, menu.Icon).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
				})
			} else {
				ui.Icon(c, menu.Icon).Size(theme.IconSmall, theme.IconSmall)
			}
		}
		ui.Text(c, menu.Label)
		if menu.Icon == nil && menu.IconBadge != nil {
			bo := *menu.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || trigDisabled
			c.Key("icon-badge-fallback")
			badge.Badge(c, bo)
		}
		if menu.Badge != nil {
			bo := *menu.Badge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || trigDisabled
			c.Key("badge")
			badge.Badge(c, bo)
		}
	})
}
