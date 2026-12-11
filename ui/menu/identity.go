package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuIdentity identifies a person or workspace using an avatar and two text
// levels. Image resources and their lifetime remain with the caller. Name and
// Detail stay readable; the avatar itself is decorative.
type MenuIdentity struct {
	Name, Detail string
	Avatar       badge.PresenceAvatarOptions
}

// MenuFooterAction is a leaf command in the popup's separated, wrapping footer.
// It remains a native menu item in Up/Down order, rather than a nested button.
// IDs must be unique across the footer and all other actions in this menu.
type MenuFooterAction struct {
	ID, Label string
	Icon      *ui.SVG
	Disabled  bool
}

type footerFrameEnv struct {
	actions []MenuFooterAction
	invoke  func(string)
}

func (e *footerFrameEnv) dispatch(key menucore.IdentityKey) {
	idx := menucore.FindOccurrenceIndex(len(e.actions), key, func(i int) string { return e.actions[i].ID })
	if idx < 0 {
		return
	}
	live := &e.actions[idx]
	if !menucore.CanDispatchFooterAction(live.Disabled, e.invoke != nil) {
		return
	}
	e.invoke(live.ID)
}

func menuAvatar(c *ui.Context, avatar badge.PresenceAvatarOptions, size float32, disabled bool, cutout ui.Color) {
	avatar.Size = size
	avatar.Decorative = true
	avatar.Disabled = avatar.Disabled || disabled
	avatar.CutoutColor = cutout
	badge.PresenceAvatar(c, avatar)
}

func menuIdentityContent(c *ui.Context, tok *theme.Tokens, identity MenuIdentity, size float32) {
	avatar := identity.Avatar
	if avatar.Name == "" {
		avatar.Name = identity.Name
	}
	menuAvatar(c, avatar, size, false, tok.Surface.Overlay)
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, identity.Name).FontSize(tok.Typography.Body).FontWeight(600).SingleLine().MinWidth(0)
		if identity.Detail != "" {
			ui.Text(c, identity.Detail).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().MinWidth(0)
		}
	})
}

func styleIdentityTrigger(c *ui.Context, trigger ui.Element, identity MenuIdentity, o Options, open bool) {
	tok := theme.TokensOf(c)
	face := o.Trigger.Style
	face.Variant, face.IconOnly = button.Neutral, false
	button.StyleButton(c, trigger, face).Label(o.Label).Description(identity.Name+" · "+identity.Detail).
		Height(56).MaxWidth(280).MinWidth(0).Padding(8, 10).Gap(10).Radius(tok.Radius.Panel)
	if open && !trigger.IsDisabled() {
		trigger.Background(tok.Surface.Hover)
	}
	styleBlackMenuTrigger(c, trigger, face.Variant, open)
	trigger.Children(func() {
		menuIdentityContent(c, &tok, identity, 32)
		chevron := icons.ChevronsUpDown()
		ui.Icon(c, chevron).Size(14, 14).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
	})
}

func menuFooter(c *ui.Context, tok *theme.Tokens, parts ui.MenuParts, actions []MenuFooterAction, invoke func(string)) {
	if len(actions) == 0 {
		return
	}
	stylePal := itemStylePalette(tok)
	env := &footerFrameEnv{actions: actions, invoke: invoke}
	var tracker menucore.OccurrenceTracker
	defer tracker.Reset()
	ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() {
		menuSeparator(c)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Padding(4).Gap(8).Children(func() {
			for _, action := range actions {
				actionKey := tracker.Next(action.ID)
				c.Key(menucore.EncodeWidgetKey(actionKey))
				item := parts.Item().Label(action.Label).Disabled(!menucore.CanDispatchFooterAction(action.Disabled, invoke != nil))
				style := styleMenuItem(item, &stylePal, tok.Radius.Control, false)
				item.Grow(1).MinHeight(34).Justify(ui.Center).Gap(6).
					Border(1, tok.Border.Control).FontSize(tok.Typography.Caption).FontWeight(500)
				item.Children(func() {
					if action.Icon != nil {
						disabled := item.IsDisabled()
						highlighted := item.Highlighted() && !disabled
						ink := menucore.ResolveFooterIconInk(&uiColorOps, &stylePal, style.Cutout, highlighted, disabled)
						menuGlyph(c, action.Icon, 14, ink, highlighted)
					}
					ui.Text(c, action.Label).SingleLine().MinWidth(0)
				})
				if menucore.CanDispatchFooterAction(action.Disabled, invoke != nil) {
					key := actionKey
					item.OnClick(func() { env.dispatch(key) })
				}
			}
		})
	})
}
