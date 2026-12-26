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
	groups := func() []menu.MenuGroup { return menuDemoGroups(c.Locale(), 1, d) }
	target := surface.InfoCard().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(120)).Focusable().Role(ui.RoleGroup).Label(liveText(menuCopy, "ContextTarget"))
	target.Children(func() {
		ui.Text(liveText(menuCopy, "ContextTarget")).Style(paintutil.BodySize(theme.TokensOf()), s.FontWeight(500))
		ui.Text(liveText(menuCopy, "ContextHint")).Style(paintutil.CaptionSize(theme.TokensOf()), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.6))
	})
	menu.ContextMenu(target, d.Open, groups, menu.ContextMenuOptions{Label: liveText(menuCopy, "ContextLabel"), Disabled: d.Disabled.Get, OnAction: func(id string) { d.Last.Set(menuIntentLabel(groups(), id)) }})
}

func sessionMenuRow(id string, name func() string, current *ui.Signal[string], height float32, state *menu.ActionMenuState, content func(ui.Element, *menu.ActionMenuState)) {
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

func sessionCurrentLabel(current *ui.Signal[string]) {
	c := ui.Current()
	ui.Text(func() string {
		language := c.Locale()
		return galleryText(language, "menuContextCurrent", map[string]any{"name": contextSessionName(language, current.Get())})
	}).Style(paintutil.CaptionSize(theme.TokensOf()), s.TextColor(s.Palette.TextMuted))
}

func renderSessionContextMenu(d *menuDemo) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		sessionCurrentLabel(d.Current)
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Role(ui.RoleList).Label(liveText(menuCopy, "ContextSessionList")).Children(func() {
			for index, id := range contextSessionIDs {
				index, id := index, id
				name := func() string { return contextSessionName(c.Locale(), id) }
				sessionMenuRow(id, name, d.Current, 48, &d.Rows[index], func(row ui.Element, state *menu.ActionMenuState) {
					ui.Icon(icons.MessageSquare()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault)).AccessHidden(true)
					ui.Text(name).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true))
					getActions, peekActions := memoMenuActions(func() []menu.ActionItem {
						language := c.Locale()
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
								loc := c.Locale()
								d.Last.Set(galleryText(loc, "menuContextObjectIntent", map[string]any{"action": label, "name": contextSessionName(loc, originalID)}))
							}
							actions = append(actions, item)
						}
						return actions
					})
					bindSessionHints(row, peekActions, id)
					menu.ActionMenu(state, menu.ActionMenuOptions{
						ObjectID:   prop.Str(id),
						Title:      name,
						HeaderIcon: brands.OpenAI,
						TriggerLabel: func() string {
							return galleryText(c.Locale(), "menuContextSessionActions", map[string]any{"name": name()})
						},
						CancelLabel: liveText(menuCopy, "CancelConfirm"),
						Actions:     getActions,
					}, row)
				})
			}
		})
	})
}
