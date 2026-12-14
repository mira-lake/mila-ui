package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var contextSessionIDs = []string{"design", "release"}

func contextSessionName(language, id string) string {
	if id == "release" {
		return menuCopy(language, "ContextSessionRelease")
	}
	return menuCopy(language, "ContextSessionDesign")
}

func renderContextMenu(d *menuDemo) {
	c := ui.Current()
	groups := menuDemoGroups(c.Locale(), 1, d)
	target := surface.InfoCard().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(120)).Focusable().Role(ui.RoleGroup).Label(menuCopy(c.Locale(), "ContextTarget"))
	target.Children(func() {
		ui.Text(menuCopy(c.Locale(), "ContextTarget")).Style(paintutil.BodySize(theme.TokensOf()), s.FontWeight(500))
		ui.Text(menuCopy(c.Locale(), "ContextHint")).Style(paintutil.CaptionSize(theme.TokensOf()), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.6))
	})
	menu.ContextMenu(target, d.Open, groups, menu.ContextMenuOptions{Label: prop.Str(menuCopy(c.Locale(), "ContextLabel")), Disabled: d.Disabled.Get, OnAction: func(id string) { d.Last.Set(menuIntentLabel(groups, id)) }})
}

func sessionMenuRow(id, name string, current *ui.Signal[string], height float32) ui.Element {
	c := ui.Current()
	row := button.StyleButton(ui.ButtonBase(), button.Style{Variant: button.Quiet}).Style(s.Width(s.Fill), s.Height(height), s.MinWidth(0)).Role(ui.RoleListItem).Label(name).OnClick(func() { current.Set(id) })
	row.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		if current.Get() != id {
			return s.Attr{}
		}
		if tok.Mode == theme.AppearanceBlack {
			return s.Of(s.Background(tok.Surface.Canvas), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base))
		}
		return s.Background(tok.Selection.Surface)
	}))
	rtl := ui.NewMemo(func() bool { return c.Direction() == ui.RightToLeft })
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := theme.TokensPtrFor(p.Theme())
		if current.Peek() != id || tok.Mode != theme.AppearanceBlack || r.H <= 16 {
			return
		}
		w := theme.BorderWidthStrong
		x := r.X + 4
		if rtl.Peek() {
			x = r.X + r.W - 4 - w
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + 8, W: w, H: r.H - 16}, p.Theme().Resolve(tok.Selection.Mark), tok.Radius.Micro)
	})
	return row
}

func sessionCurrentLabel(language string, current *ui.Signal[string]) {
	ui.Text(func() string {
		return galleryText(language, "menuContextCurrent", map[string]any{"name": contextSessionName(language, current.Get())})
	}).Style(paintutil.CaptionSize(theme.TokensOf()), s.TextColor(s.Palette.TextMuted))
}

func renderSessionContextMenu(d *menuDemo) {
	c := ui.Current()
	language := c.Locale()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		sessionCurrentLabel(language, d.Current)
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Role(ui.RoleList).Label(menuCopy(language, "ContextSessionList")).Children(func() {
			for index, id := range contextSessionIDs {
				name := contextSessionName(language, id)
				row := sessionMenuRow(id, name, d.Current, 48)
				row.Children(func() {
					ui.Icon(icons.MessageSquare()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault)).AccessHidden(true)
					ui.Text(name).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true))
					actions := readers.MemoFunc(func() []menu.ActionItem {
						var actions []menu.ActionItem
						for _, spec := range sessionMenuSpecs(d, language) {
							if !strings.Contains(" rename export delete details ", " "+spec.entry.ID+" ") {
								continue
							}
							e := spec.entry
							actions = append(actions, menu.ActionItem{ID: e.ID, Label: e.Label, Command: e.Prefix, Section: spec.section, Danger: e.Danger, ConfirmLabel: spec.confirm, Shortcut: e.Shortcut, TrailingIcon: e.TrailingIcon, Icon: e.Icon, OnInvoke: func(originalID string) {
								d.Last.Set(galleryText(language, "menuContextObjectIntent", map[string]any{"action": e.Label, "name": contextSessionName(language, originalID)}))
							}})
						}
						return actions
					}, nil)
					bindSessionHints(row, actions, id)
					menu.ActionMenu(&d.Rows[index], menu.ActionMenuOptions{ObjectID: prop.Str(id), Title: prop.Str(name), HeaderIcon: brands.OpenAI, TriggerLabel: prop.Str(galleryText(language, "menuContextSessionActions", map[string]any{"name": name})), CancelLabel: prop.Str(menuCopy(language, "CancelConfirm")), Actions: actions.Get}, row)
				})
			}
		})
	})
}

func contextMenuCode(language string, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// Initialize model.Open and model.Checked with ui.NewSignal(false).\n// The target is focusable for the context-menu key / Shift+F10.\n")
	fmt.Fprintf(&b, "target := surface.InfoCard().Style(style.Width(style.Fill), style.MinHeight(120)).Focusable().\n    Role(ui.RoleGroup).Label(%q)\ntarget.Children(func() { ui.Text(%q) })\ngroups := ", menuCopy(language, "ContextTarget"), menuCopy(language, "ContextHint"))
	menuGroupsCode(&b, menuDemoGroups(language, 1, d))
	disExpr := "prop.False"
	if d.Disabled.Get() {
		disExpr = "prop.True"
	}
	fmt.Fprintf(&b, "\nmenu.ContextMenu(target, model.Open, groups, menu.ContextMenuOptions{\n    Label: prop.Str(%q), Disabled: %s, OnAction: requestedAction,\n})", menuCopy(language, "ContextLabel"), disExpr)
	return b.String()
}

func sessionContextMenuCode(language string, d *menuDemo) string {
	var b strings.Builder
	b.WriteString("// model.Menus maps stable object IDs to retained *menu.ActionMenuState.\n// model.Current is separate; opening a menu never changes it.\nfor _, object := range objects {\n    row := button.StyleButton(ui.ButtonBase(), button.Style{Variant: button.Quiet}).\n        Style(style.Width(style.Fill), style.Height(48)).Role(ui.RoleListItem).Label(object.Title).\n        OnClick(func() { model.Current.Set(object.ID) })\n    row.Children(func() {\n        ui.Text(object.Title).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))\n        actions := []menu.ActionItem{\n")
	for _, spec := range sessionMenuSpecs(d, language) {
		e := spec.entry
		if !strings.Contains(" rename export delete details ", " "+e.ID+" ") {
			continue
		}
		fmt.Fprintf(&b, "{ID: %q, Label: %q, Command: %q, Section: %d, Danger: %t, ConfirmLabel: %q,\n Shortcut: %s, TrailingIcon: %s, Icon: %s,\n OnInvoke: func(originalID string) { requestOriginal(originalID, %q) }},\n", e.ID, e.Label, e.Prefix, spec.section, e.Danger, spec.confirm, menuShortcutCode(e.Shortcut), iconSource(e.TrailingIcon), iconSource(e.Icon), e.ID)
	}
	b.WriteString("}\n        for _, action := range actions {\n            if action.Shortcut != nil && !action.Disabled && action.OnInvoke != nil {\n                row.OnShortcut(action.Shortcut.Modifiers, action.Shortcut.Key, func() { action.OnInvoke(object.ID) })\n            }\n        }\n        menu.ActionMenu(model.Menus[object.ID], menu.ActionMenuOptions{\n            ObjectID: prop.Str(object.ID), Title: prop.Str(object.Title),\n            HeaderIcon: brands.OpenAI, TriggerLabel: prop.Str(object.ActionLabel),\n")
	fmt.Fprintf(&b, "            CancelLabel: prop.Str(%q), Actions: func() []menu.ActionItem { return actions },\n        }, row) // same target and actions for the button and right click\n    })\n}", menuCopy(language, "CancelConfirm"))
	return b.String()
}
