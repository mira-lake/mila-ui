package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

type footerSlot struct {
	widgetKey string
	key       menucore.IdentityKey
}

func menuAvatar(
	readAvatar func() badge.PresenceAvatarOptions,
	size float32,
	disabled ui.Reader[bool],
	cutout ui.Reader[s.Color],
) {
	badge.PresenceAvatar(func() badge.PresenceAvatarOptions {
		av := readAvatar()
		av.Size = size
		av.Decorative = true
		av.Disabled = av.Disabled || readers.Flag(disabled)
		if cutout != nil {
			av.CutoutColor = cutout.Get()
		}
		return av
	})
}

func menuIdentityContent(
	tokens ui.Reader[*theme.Tokens],
	readIdentity func() MenuIdentity,
	size float32,
	disabled ui.Reader[bool],
) {
	cutout := ui.NewMemo(func() s.Color { return tokens.Get().Surface.Overlay })
	menuAvatar(func() badge.PresenceAvatarOptions {
		id := readIdentity()
		av := id.Avatar
		if av.Name == "" {
			av.Name = id.Name
		}
		return av
	}, size, disabled, cutout)

	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		ui.Text(func() string { return readIdentity().Name }).Style(
			s.FontWeight(s.Semibold),
			s.SingleLine(true),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				return s.FontSize(tokens.Get().Typography.Body)
			}),
		)
		hasDetail := ui.NewMemo(func() bool { return readIdentity().Detail != "" })
		ui.Show(hasDetail, func() {
			ui.Text(func() string { return readIdentity().Detail }).Style(
				s.SingleLine(true),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
		})
	})
}

func styleIdentityTrigger(
	trigger ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readIdentity func() MenuIdentity,
	readLabel func() string,
	labelDyn bool,
	face button.Style,
	open ui.Reader[bool],
	disabled ui.Reader[bool],
) {
	face.Variant, face.IconOnly = button.Neutral, false
	button.StyleButton(trigger, face)
	bindLabelOpt(trigger, readLabel, labelDyn)
	trigger.Description(func() string {
		id := readIdentity()
		if id.Detail == "" {
			return id.Name
		}
		return id.Name + " · " + id.Detail
	})
	trigger.Style(
		s.Height(56),
		s.MaxWidth(280),
		s.MinWidth(0),
		s.Padding(8, 10),
		s.Gap(10),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			attrs := []s.Attr{s.Radius(tok.Radius.Panel)}
			if readers.Flag(open) && !readers.Flag(disabled) && !tok.Traits.StrokeElevation {
				attrs = append(attrs, s.Background(tok.Surface.Hover))
			}
			return s.Of(attrs...)
		}),
	)
	styleBlackMenuTrigger(trigger, tokens, func() button.Variant { return button.Neutral }, open, disabled)
	trigger.Children(func() {
		menuIdentityContent(tokens, readIdentity, 32, disabled)
		ui.Icon(icons.ChevronsUpDown()).Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				return s.TextColor(tokens.Get().Text.Muted)
			}),
		).AccessHidden(true)
	})
}

func menuFooter(
	tokens ui.Reader[*theme.Tokens],
	parts *ui.MenuParts,
	readFooter func() []MenuFooterAction,
	onAction func(string),
	anchorAvail func() bool,
	onAnchorRetired func(),
) {
	hasFooter := ui.NewMemo(func() bool { return len(readFooter()) > 0 })
	ui.Show(hasFooter, func() {
		slots := ui.NewMemoFunc(func() []footerSlot {
			actions := readFooter()
			var tracker menucore.OccurrenceTracker
			defer tracker.Reset()
			out := make([]footerSlot, len(actions))
			for i := range actions {
				k := tracker.Next(actions[i].ID)
				out[i] = footerSlot{
					widgetKey: menucore.EncodeWidgetKey(k),
					key:       k,
				}
			}
			return out
		}, nil)

		type footerActionSnap struct {
			action MenuFooterAction
			ok     bool
		}

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Children(func() {
			menuSeparator()
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Padding(4), s.Gap(8)).Children(func() {
				ui.For(slots, func(sl footerSlot) string { return sl.widgetKey }, func(sl footerSlot) {
					key := sl.key
					curAction := ui.NewMemoFunc(func() footerActionSnap {
						actions := readFooter()
						idx := menucore.FindOccurrenceIndex(len(actions), key, func(i int) string { return actions[i].ID })
						if idx < 0 {
							return footerActionSnap{}
						}
						return footerActionSnap{action: actions[idx], ok: true}
					}, nil)

					disMemo := ui.NewMemo(func() bool {
						st := curAction.Get()
						return !st.ok || !menucore.CanDispatchFooterAction(st.action.Disabled, onAction != nil)
					})

					item := parts.Item().
						Label(func() string {
							return curAction.Get().action.Label
						}).
						Disabled(disMemo)

					pressedSig := trackItemPressed(item)
					styleMenuItemReactive(item, tokens, disMemo, pressedSig, nil, func(tok *theme.Tokens, _ menucore.ItemStyleResult[s.Color]) s.Attr {
						return s.Of(
							s.Grow(1),
							s.MinHeight(34),
							s.Justify(s.Center),
							s.Gap(6),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Control),
							s.FontSize(tok.Typography.Caption),
							s.FontWeight(s.Medium),
						)
					})

					item.Children(func() {
						hasIcon := ui.NewMemo(func() bool {
							st := curAction.Get()
							return st.ok && st.action.Icon != nil
						})
						ui.Show(hasIcon, func() {
							iconReader := ui.NewMemo(func() *ui.SVG {
								return curAction.Get().action.Icon
							})
							hiReader := ui.NewMemo(func() bool {
								return item.Focused() && !disMemo.Get()
							})
							inkReader := ui.NewMemo(func() s.Color {
								tok := tokens.Get()
								pal := itemStylePalette(tok)
								dis := disMemo.Get()
								hi := hiReader.Get()
								pr := pressedSig.Get() && !dis
								st := menucore.ResolveItemStyle(&uiColorOps, &pal, false, hi, pr, dis)
								return menucore.ResolveFooterIconInk(&uiColorOps, &pal, st.Cutout, hi, dis)
							})
							menuGlyph(iconReader, 14, inkReader, hiReader, tokens)
						})
						ui.Text(func() string {
							return curAction.Get().action.Label
						}).Style(s.SingleLine(true), s.MinWidth(0))
						mount.KeepFocusWhileDisabled(disMemo)
					})

					item.OnClick(func() {
						if onAction == nil {
							return
						}
						if anchorAvail != nil && !anchorAvail() {
							if onAnchorRetired != nil {
								onAnchorRetired()
							}
							return
						}
						actions := ui.Untrack(readFooter)
						idx := menucore.FindOccurrenceIndex(len(actions), key, func(i int) string { return actions[i].ID })
						if idx < 0 {
							return
						}
						live := &actions[idx]
						if !menucore.CanDispatchFooterAction(live.Disabled, true) {
							return
						}
						onAction(live.ID)
					})
				})
			})
		})
	})
}
