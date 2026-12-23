package gallery

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func sessionDemoItems(d *menuDemo) []menu.ActionItem {
	items := sidebar.SessionMenuItems(sidebar.SessionMenuOptions{CommandMode: true, HeaderIcon: brands.OpenAI, QueueCommand: prop.Str("codex queue")})
	if !d.ShowHints.Get() {
		for i := range items {
			items[i].Shortcut = nil
		}
	}
	return items
}

func memoMenuActions(fn func() []menu.ActionItem) (get, peek func() []menu.ActionItem) {
	var cur []menu.ActionItem
	ver := memoVersion(func() bool {
		cur = fn()
		return true
	})
	return func() []menu.ActionItem { ver.Get(); return cur },
		func() []menu.ActionItem { ver.Peek(); return cur }
}

func bindSessionHints(owner ui.Element, peekActions func() []menu.ActionItem, objectID string) {
	owner.OnKey(func(k ui.KeyEvent) bool {
		for _, a := range peekActions() {
			if hint := a.Shortcut; hint != nil && !a.Disabled && a.OnInvoke != nil && k.Key == hint.Key && k.Mods == hint.Modifiers {
				a.OnInvoke(objectID)
				return true
			}
		}
		return false
	})
}

func renderSessionMenu(d *menuDemo) {
	c := ui.Current()
	language := c.Locale()
	const objectID = "example-session"
	getActions, peekActions := memoMenuActions(func() []menu.ActionItem {
		result := sessionDemoItems(d)
		for i := range result {
			label := result[i].Label
			switch result[i].ID {
			case string(sidebar.SessionActionArchive):
				label = menuCopy(language, "Archive")
			case string(sidebar.SessionActionDelete):
				label = menuCopy(language, "Delete")
			}
			result[i].OnInvoke = func(originalID string) {
				if originalID == objectID {
					d.Last.Set(label)
				}
			}
		}
		return result
	})
	size := c.Size()
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(48), s.Align(s.Center), s.Gap(12))
	bindSessionHints(row, peekActions, objectID)
	row.Children(func() {
		ui.Box().Style(s.Size(36), s.NoShrink(true), theme.Style(func(tok *theme.Tokens) s.Attr { return s.Radius(tok.Radius.Card) }), s.Background(s.Palette.TextMuted.Alpha(.1)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(brands.OpenAI()).Style(s.Size(20), s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(menuCopy(language, "SessionTitle")).Style(paintutil.BodySize(theme.TokensOf()), s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
			ui.Text(menuCopy(language, "SessionDetail")).Style(paintutil.CaptionSize(theme.TokensOf()), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0))
		})
		ui.DynamicOn(func() uint64 {
			var maxH float32
			if winH := size.Get().Height; winH > 0 && winH <= 960 {
				maxH = max(240, winH-380)
			}
			mode := menuTrailingIconModeValue(d.TrailingMode.Get())
			return (uint64(math.Float32bits(maxH)) << 8) | uint64(mode)
		}, func(packed uint64) {
			maxH := math.Float32frombits(uint32(packed >> 8))
			mode := menu.TrailingIconMode(packed & 0xff)
			menu.ActionMenu(&d.Object, menu.ActionMenuOptions{
				ObjectID:         prop.Str(objectID),
				Title:            prop.Str(menuCopy(language, "SessionTitle")),
				Detail:           prop.Str(menuCopy(language, "SessionDetail")),
				HeaderIcon:       brands.OpenAI,
				TriggerLabel:     prop.Str(menuCopy(language, "SessionTrigger")),
				MaxHeight:        maxH,
				TrailingIconMode: mode,
				Actions:          getActions,
			}, ui.Element{})
		})
	})
}
