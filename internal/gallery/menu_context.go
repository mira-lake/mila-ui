package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
)

var contextSessionIDs = []string{"design", "release"}

func contextSessionName(language, id string) string {
	if id == "release" {
		return menuCopy(language, "ContextSessionRelease")
	}
	return menuCopy(language, "ContextSessionDesign")
}
func renderContextMenu(c *ui.Context, d *menuDemo) {
	groups := menuDemoGroups(c, 1, d)
	c.Key("context-target")
	target := surface.InfoCard(c).FillWidth().MinWidth(0).MinHeight(120).Focusable().Role(ui.RoleGroup).Label(menuCopy(c.Locale(), "ContextTarget"))
	target.Children(func() {
		ui.Text(c, menuCopy(c.Locale(), "ContextTarget")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
		ui.Text(c, menuCopy(c.Locale(), "ContextHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(1.6)
	})
	c.Key("context-menu")
	menu.ContextMenu(c, target, &d.Open, groups, menu.ContextMenuOptions{Label: menuCopy(c.Locale(), "ContextLabel"), Disabled: d.Disabled, OnAction: func(id string) { d.Last = menuIntentLabel(groups, id) }})
}
func styleActionMenuDemoRow(c *ui.Context, row ui.Element, selected bool) {
	if !selected {
		return
	}
	tok := theme.TokensOf(c)
	if tok.Mode == theme.AppearanceBlack {
		rtl := c.Direction() == ui.RightToLeft
		mark := tok.Selection.Mark
		radius := tok.Radius.Micro
		row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Base).DrawOver(func(p *ui.Painter, r ui.Rect) {
			w := theme.BorderWidthStrong
			h := max(float32(0), r.H-16)
			if h <= 0 {
				return
			}
			x := r.X + 4
			if rtl {
				x = r.X + r.W - 4 - w
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 8, W: w, H: h}, mark, radius)
		})
		return
	}
	row.Background(tok.Selection.Surface)
}

func renderSessionContextMenu(c *ui.Context, d *menuDemo) {
	language := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		ui.Text(c, galleryText(language, "menuContextCurrent", map[string]any{"name": contextSessionName(language, d.Current)})).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Role(ui.RoleList).Label(menuCopy(language, "ContextSessionList")).Children(func() {
			for index, id := range contextSessionIDs {
				c.Key(id)
				name := contextSessionName(language, id)
				row := button.StyleButton(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet}).FillWidth().Height(48).MinWidth(0).Role(ui.RoleListItem).Label(name).OnClick(func() { d.Current = id })
				styleActionMenuDemoRow(c, row, d.Current == id)
				row.Children(func() {
					ui.Icon(c, icons.MessageSquare()).Size(theme.IconDefault, theme.IconDefault).AccessHidden(true)
					ui.Text(c, name).MinWidth(0).Grow(1).SingleLine()
					actions := []menu.ActionItem{}
					for _, spec := range sessionMenuSpecs(d, language) {
						if !strings.Contains(" rename export delete details ", " "+spec.entry.ID+" ") {
							continue
						}
						e := spec.entry
						actions = append(actions, menu.ActionItem{ID: e.ID, Label: e.Label, Command: e.Prefix, Section: spec.section, Danger: e.Danger, ConfirmLabel: spec.confirm, Shortcut: e.Shortcut, TrailingIcon: e.TrailingIcon, Icon: func(c *ui.Context) { ui.Icon(c, e.Icon).Size(theme.IconDefault, theme.IconDefault) }, Invoke: func(originalID string) {
							d.Last = galleryText(language, "menuContextObjectIntent", map[string]any{"action": e.Label, "name": contextSessionName(language, originalID)})
						}})
					}
					for _, action := range actions {
						if action.Shortcut != nil && !action.Disabled && action.Invoke != nil {
							c.OnShortcut(action.Shortcut.Modifiers, action.Shortcut.Key, func() { action.Invoke(id) })
						}
					}
					menu.ActionMenu(c, &d.Rows[index], menu.ActionMenuOptions{ObjectID: id, Title: name, HeaderIcon: brands.OpenAI(), TriggerLabel: galleryText(language, "menuContextSessionActions", map[string]any{"name": name}), CancelLabel: menuCopy(language, "CancelConfirm"), Actions: actions}, row)
				})
			}
		})
	})
}
func contextMenuCode(language string, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Keep model.Open and model.Checked outside the view.\n// The target is focusable for the context-menu key / Shift+F10.\nc.Key(\"context-target\")\n")
	fmt.Fprintf(&b, "target := surface.InfoCard(c).FillWidth().MinHeight(120).Focusable().\n    Role(ui.RoleGroup).Label(%q)\ntarget.Children(func() { ui.Text(c, %q) })\ngroups := ", menuCopy(language, "ContextTarget"), menuCopy(language, "ContextHint"))
	menuGroupsCode(&b, menuDemoGroupsForLocale(language, 1, d, nil))
	fmt.Fprintf(&b, "\nc.Key(\"context-menu\")\nmenu.ContextMenu(c, target, &model.Open, groups, menu.ContextMenuOptions{\n    Label: %q, Disabled: %t, OnAction: requestedAction,\n})", menuCopy(language, "ContextLabel"), d.Disabled)
	return b.String()
}
func sessionContextMenuCode(language string, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// model.Menus maps stable object IDs to retained *menu.ActionMenuState.\n// model.Current is separate; opening a menu never changes it.\nfor _, object := range objects {\n    c.Key(object.ID)\n    row := button.StyleButton(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet}).\n        FillWidth().Height(48).Role(ui.RoleListItem).Label(object.Title).\n        OnClick(func() { model.Current = object.ID })\n    row.Children(func() {\n        ui.Text(c, object.Title).Grow(1).MinWidth(0).SingleLine()\n        actions := []menu.ActionItem{\n")
	for _, spec := range sessionMenuSpecs(d, language) {
		e := spec.entry
		if !strings.Contains(" rename export delete details ", " "+e.ID+" ") {
			continue
		}
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Command: %q, Section: %d, Danger: %t, ConfirmLabel: %q,\n Shortcut: %s, TrailingIcon: %s,\n Icon: func(c *ui.Context) { ui.Icon(c, %s).Size(theme.IconDefault, theme.IconDefault) },\n Invoke: func(originalID string) { requestOriginal(originalID, %q) }},\n", e.ID, e.Label, e.Prefix, spec.section, e.Danger, spec.confirm, menuShortcutCode(e.Shortcut), iconSource(e.TrailingIcon), iconSource(e.Icon), e.ID)
	}
	b.WriteString("}\n        for _, action := range actions {\n            if action.Shortcut != nil && !action.Disabled && action.Invoke != nil {\n                c.OnShortcut(action.Shortcut.Modifiers, action.Shortcut.Key, func() { action.Invoke(object.ID) })\n            }\n        }\n        menu.ActionMenu(c, model.Menus[object.ID], menu.ActionMenuOptions{\n            ObjectID: object.ID, Title: object.Title,\n            HeaderIcon: brands.OpenAI(), TriggerLabel: object.ActionLabel,\n")
	fmt.Fprintf(&b, "            CancelLabel: %q, Actions: actions,\n        }, row) // same target and actions for the button and right click\n    })\n}", menuCopy(language, "CancelConfirm"))
	return b.String()
}
