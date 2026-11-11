package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
	"github.com/mira-lake/mila-ui/icons/brands"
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
	target := mila.InfoCard(c).FillWidth().MinWidth(0).MinHeight(120).Focusable().Role(ui.RoleGroup).Label(menuCopy(c.Locale(), "ContextTarget"))
	target.Children(func() {
		ui.Text(c, menuCopy(c.Locale(), "ContextTarget")).FontSize(mila.FontBody).FontWeight(500)
		ui.Text(c, menuCopy(c.Locale(), "ContextHint")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted).LineHeight(1.6)
	})
	c.Key("context-menu")
	mila.ContextMenu(c, target, &d.Open, groups, mila.ContextMenuOptions{Label: menuCopy(c.Locale(), "ContextLabel"), Disabled: d.Disabled, OnAction: func(id string) { d.Last = menuIntentLabel(groups, id) }})
}
func renderSessionContextMenu(c *ui.Context, d *menuDemo) {
	language := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceInline).Children(func() {
		ui.Text(c, galleryText(language, "menuContextCurrent", map[string]any{"name": contextSessionName(language, d.Current)})).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceMicro).Role(ui.RoleList).Label(menuCopy(language, "ContextSessionList")).Children(func() {
			for index, id := range contextSessionIDs {
				c.Key(id)
				name := contextSessionName(language, id)
				row := mila.StyleButton(c, ui.ButtonBase(c), mila.ButtonStyle{Variant: mila.Quiet}).FillWidth().Height(48).MinWidth(0).Role(ui.RoleListItem).Label(name).OnClick(func() { d.Current = id })
				if d.Current == id {
					row.Background(c.Theme().Accent.Alpha(.12))
				}
				row.Children(func() {
					ui.Icon(c, icons.MessageSquare()).Size(mila.IconDefault, mila.IconDefault).AccessHidden(true)
					ui.Text(c, name).MinWidth(0).Grow(1).SingleLine()
					actions := []mila.ObjectAction{}
					for _, spec := range sessionMenuSpecs(d, language) {
						if !strings.Contains(" rename export delete details ", " "+spec.entry.ID+" ") {
							continue
						}
						e := spec.entry
						actions = append(actions, mila.ObjectAction{ID: e.ID, Label: e.Label, Command: e.Prefix, Section: spec.section, Danger: e.Danger, ConfirmLabel: spec.confirm, Shortcut: e.Shortcut, TrailingIcon: e.TrailingIcon, Icon: func(c *ui.Context) { ui.Icon(c, e.Icon).Size(mila.IconDefault, mila.IconDefault) }, Invoke: func(originalID string) {
							d.Last = galleryText(language, "menuContextObjectIntent", map[string]any{"action": e.Label, "name": contextSessionName(language, originalID)})
						}})
					}
					for _, action := range actions {
						if action.Shortcut != nil && !action.Disabled && action.Invoke != nil {
							c.OnShortcut(action.Shortcut.Modifiers, action.Shortcut.Key, func() { action.Invoke(id) })
						}
					}
					mila.ObjectMenu(c, &d.Rows[index], mila.ObjectMenuOptions{ObjectID: id, Title: name, HeaderIcon: brands.OpenAI(), TriggerLabel: galleryText(language, "menuContextSessionActions", map[string]any{"name": name}), CancelLabel: menuCopy(language, "CancelConfirm"), Actions: actions}, row)
				})
			}
		})
	})
}
func contextMenuCode(c *ui.Context, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Keep model.Open and model.Checked outside the view.\n// The target is focusable for the context-menu key / Shift+F10.\nc.Key(\"context-target\")\n")
	fmt.Fprintf(&b, "target := mila.InfoCard(c).FillWidth().MinHeight(120).Focusable().\n    Role(ui.RoleGroup).Label(%q)\ntarget.Children(func() { ui.Text(c, %q) })\ngroups := ", menuCopy(c.Locale(), "ContextTarget"), menuCopy(c.Locale(), "ContextHint"))
	menuGroupsCode(&b, menuDemoGroups(c, 1, d))
	fmt.Fprintf(&b, "\nc.Key(\"context-menu\")\nmila.ContextMenu(c, target, &model.Open, groups, mila.ContextMenuOptions{\n    Label: %q, Disabled: %t, OnAction: requestedAction,\n})", menuCopy(c.Locale(), "ContextLabel"), d.Disabled)
	return b.String()
}
func sessionContextMenuCode(c *ui.Context, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// model.Menus maps stable object IDs to retained *mila.ObjectMenuState.\n// model.Current is separate; opening a menu never changes it.\nfor _, object := range objects {\n    c.Key(object.ID)\n    row := mila.StyleButton(c, ui.ButtonBase(c), mila.ButtonStyle{Variant: mila.Quiet}).\n        FillWidth().Height(48).Role(ui.RoleListItem).Label(object.Title).\n        OnClick(func() { model.Current = object.ID })\n    row.Children(func() {\n        ui.Text(c, object.Title).Grow(1).MinWidth(0).SingleLine()\n        actions := []mila.ObjectAction{\n")
	for _, spec := range sessionMenuSpecs(d, c.Locale()) {
		e := spec.entry
		if !strings.Contains(" rename export delete details ", " "+e.ID+" ") {
			continue
		}
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Command: %q, Section: %d, Danger: %t, ConfirmLabel: %q,\n Shortcut: %s, TrailingIcon: %s,\n Icon: func(c *ui.Context) { ui.Icon(c, %s).Size(mila.IconDefault, mila.IconDefault) },\n Invoke: func(originalID string) { requestOriginal(originalID, %q) }},\n", e.ID, e.Label, e.Prefix, spec.section, e.Danger, spec.confirm, menuShortcutCode(e.Shortcut), menuIconCode(e.TrailingIcon), menuIconCode(e.Icon), e.ID)
	}
	b.WriteString("}\n        for _, action := range actions {\n            if action.Shortcut != nil && !action.Disabled && action.Invoke != nil {\n                c.OnShortcut(action.Shortcut.Modifiers, action.Shortcut.Key, func() { action.Invoke(object.ID) })\n            }\n        }\n        mila.ObjectMenu(c, model.Menus[object.ID], mila.ObjectMenuOptions{\n            ObjectID: object.ID, Title: object.Title,\n            HeaderIcon: brands.OpenAI(), TriggerLabel: object.ActionLabel,\n")
	fmt.Fprintf(&b, "            CancelLabel: %q, Actions: actions,\n        }, row) // same target and actions for the button and right click\n    })\n}", menuCopy(c.Locale(), "CancelConfirm"))
	return b.String()
}
