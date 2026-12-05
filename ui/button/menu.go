package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuButton builds a styled native menu trigger. Fill its Popup with native
// menu items, styled with StyleMenuPanel/StyleMenuItem. Native MyGo owns opening,
// keys, positioning, dismissal and focus return. Parts expire after this build.
func MenuButton(c *ui.Context, open *bool, label string, o Options) ui.MenuParts {
	if o.Progress && o.Style.Busy {
		*open = false
		trigger := motionButtonBase(c, true).Role(ui.RoleMenuButton).HasPopup(ui.PopupMenu)
		parts := ui.ContextMenuBase(c, trigger, open)
		// Discard a secondary-button request delivered to the preceding tree.
		*open = false
		parts.Trigger.Expanded(false)
		return styleMenuButton(c, parts, label, o, o.Style)
	}
	return styleMenuButton(c, ui.MenuBase(c, open), label, o, o.Style)
}

// Content can be icon-only while its face belongs to a joined action.
func styleMenuButton(c *ui.Context, p ui.MenuParts, label string, o Options, face Style) ui.MenuParts {
	styleContentButton(c, p.Trigger, Options{Style: face, Progress: o.Progress}).Label(label)
	if p.Open() && !p.Trigger.IsDisabled() {
		applyActionFace(p.Trigger, theme.TokensOf(c), face, false, false, true)
	}
	if o.Style.IconOnly && !face.IconOnly {
		p.Trigger.Width(o.Style.Size.Height()).Padding(0)
		if p.Open() {
			o.Icon = icons.ChevronUp()
		}
	}
	if o.EndIcon == nil && !o.Style.IconOnly {
		o.EndIcon = icons.ChevronDown()
		if p.Open() {
			o.EndIcon = icons.ChevronUp()
		}
	}
	RenderContent(c, p.Trigger, label, o)
	if o.Style.IconOnly {
		p.Trigger.Tooltip(label)
	}
	return p
}

// SplitButton joins a main action to a separate menu trigger. The main action
// never opens the menu. menuLabel names the menu's purpose for icon-only use.
// Keep open non-nil with the split's identity. When the split becomes disabled
// or busy, its menu closes. The caller owns actions and menu outcomes.
func SplitButton(c *ui.Context, open *bool, label, menuLabel string, o Options) (ui.Element, ui.MenuParts) {
	var action ui.Element
	var menuParts ui.MenuParts
	ui.Row(c).Gap(0).AlignItems(ui.Center).Shrink(0).Children(func() {
		c.Key("main-action")
		main := o
		r := buttonRadius(theme.TokensOf(c), main.Style)
		rtl := c.Direction() == ui.RightToLeft
		actionRadii := [4]float32{r, 0, 0, r}
		if rtl {
			actionRadii = [4]float32{0, r, r, 0}
		}
		action = buildButton(c, label, main, &actionRadii).Scale(1, 1) // Fix the seam without suppressing progress.
		c.Key("menu-action")
		menu := Options{Style: main.Style, Icon: icons.ChevronDown()}
		menu.Style.IconOnly = true
		parts := ui.MenuBase(c, open)
		if *open && (action.IsDisabled() || main.Style.Busy) {
			// MenuBase handles input against the previously built trigger.
			// Apply this build's availability before Popup can dispatch a choice.
			*open = false
			parts.Trigger.Expanded(false)
		}
		menuParts = styleMenuButton(c, parts, menuLabel, menu, main.Style)
		menuParts.Trigger.Scale(1, 1)
		if rtl {
			action.Radius(0, r, r, 0)
			menuParts.Trigger.Radius(r, 0, 0, r).BorderWidth(1, 0, 1, 1)
		} else {
			action.Radius(r, 0, 0, r)
			menuParts.Trigger.Radius(0, r, r, 0).BorderWidth(1, 1, 1, 0)
		}
	})
	return action, menuParts
}
