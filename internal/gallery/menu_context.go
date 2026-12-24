package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func sessionMenuRow(id, name string, current *ui.Signal[string], height float32, state *menu.ActionMenuState, content func(ui.Element, *menu.ActionMenuState)) {
	c := ui.Current()
	row := button.StyleButton(ui.ButtonBase(), button.Style{Variant: button.Quiet}).Style(s.Width(s.Fill), s.Height(height), s.MinWidth(0)).Role(ui.RoleListItem).Label(name).OnClick(func() { current.Set(id) })
	// Mount the menu before subscribing to its lazily initialized signals.
	row.Children(func() { content(row, state) })
	row.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		selected := current.Get() == id
		open := state.IsOpen() || state.IsContextOpen()
		if !selected && !open {
			return s.Attr{}
		}
		if tok.Traits.StrokeElevation {
			if open {
				return s.Of(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Action.GhostBorderPressed), s.Hover())
			}
			return s.Of(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Border.Base), s.Hover(s.BorderColor(tok.Border.Strong)))
		}
		if selected {
			return s.Of(s.Background(tok.InteractiveSurface(true, open, false)),
				s.Hover(s.Background(tok.Selection.SurfaceHover)), s.Pressed(s.Background(tok.Selection.SurfacePressed)))
		}
		return s.Background(tok.Action.GhostHover)
	}))
	rtl := ui.NewMemo(func() bool { return c.Direction() == ui.RightToLeft })
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := theme.TokensPtrFor(p.Theme())
		if current.Peek() != id || !tok.Traits.StrokeElevation || r.H <= 16 {
			return
		}
		w := theme.BorderWidthStrong
		x := r.X + 4
		if rtl.Peek() {
			x = r.X + r.W - 4 - w
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + 8, W: w, H: r.H - 16}, p.Theme().Resolve(tok.Selection.Mark), tok.Radius.Micro)
	})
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
				sessionMenuRow(id, name, d.Current, 48, &d.Rows[index], func(row ui.Element, state *menu.ActionMenuState) {
					ui.Icon(icons.MessageSquare()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault)).AccessHidden(true)
					ui.Text(name).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true))
					getActions, peekActions := memoMenuActions(func() []menu.ActionItem {
						var actions []menu.ActionItem
						for _, item := range sessionDemoItems(d) {
							switch item.ID {
							case "rename", "export", "details":
							case "delete":
								item.HoldDuration = 0
								item.Label = menuCopy(language, "Delete")
								item.ConfirmLabel = menuCopy(language, "DeleteConfirm")
							default:
								continue
							}
							label := item.Label
							item.OnInvoke = func(originalID string) {
								d.Last.Set(galleryText(language, "menuContextObjectIntent", map[string]any{"action": label, "name": contextSessionName(language, originalID)}))
							}
							actions = append(actions, item)
						}
						return actions
					})
					bindSessionHints(row, peekActions, id)
					menu.ActionMenu(state, menu.ActionMenuOptions{ObjectID: prop.Str(id), Title: prop.Str(name), HeaderIcon: brands.OpenAI, TriggerLabel: prop.Str(galleryText(language, "menuContextSessionActions", map[string]any{"name": name})), CancelLabel: prop.Str(menuCopy(language, "CancelConfirm")), Actions: getActions}, row)
				})
			}
		})
	})
}
