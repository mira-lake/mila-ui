package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// MenuButton builds a styled native menu trigger. Fill its Popup with native
// menu items, styled with StyleMenuPanel/StyleMenuItem. Native MyGo owns opening,
// keys, positioning, dismissal and focus return. Parts expire after this build.
func MenuButton(c *ui.Context, open *bool, label string, o ButtonOptions) ui.MenuParts {
	return menuButton(c, open, label, o, o.Style)
}

// Content can be icon-only while its face belongs to a joined action.
func menuButton(c *ui.Context, open *bool, label string, o ButtonOptions, face ButtonStyle) ui.MenuParts {
	p := ui.MenuBase(c, open)
	StyleButton(c, p.Trigger, face).Label(label)
	if p.Open() && !p.Trigger.IsDisabled() {
		t := c.Theme()
		background := t.SurfacePressed
		switch face.Variant {
		case Primary:
			background = t.AccentPressed
		case Danger:
			background = t.Danger.Alpha(.24)
		}
		p.Trigger.Background(background)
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
// The caller owns open, actions and menu outcomes. Native MyGo owns focus/keys.
func SplitButton(c *ui.Context, open *bool, label, menuLabel string, o ButtonOptions) (ui.Element, ui.MenuParts) {
	var action ui.Element
	var menuParts ui.MenuParts
	ui.Row(c).Gap(0).AlignItems(ui.Center).Shrink(0).Children(func() {
		c.Key("main-action")
		main := o
		action = Button(c, label, main).Scale(1, 1) // Fix the seam without suppressing progress.
		c.Key("menu-action")
		menu := ButtonOptions{Style: main.Style, Icon: icons.ChevronDown()}
		menu.Style.IconOnly = true
		menuParts = menuButton(c, open, menuLabel, menu, main.Style)
		menuParts.Trigger.Scale(1, 1)
		r := c.Theme().Radius
		if c.Direction() == ui.RightToLeft {
			action.Radius(0, r, r, 0)
			menuParts.Trigger.Radius(r, 0, 0, r).BorderWidth(1, 0, 1, 1)
		} else {
			action.Radius(r, 0, 0, r)
			menuParts.Trigger.Radius(0, r, r, 0).BorderWidth(1, 1, 1, 0)
		}
	})
	return action, menuParts
}
