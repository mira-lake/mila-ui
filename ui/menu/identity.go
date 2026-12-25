package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuIdentity identifies a person or workspace using an avatar and two text
// levels. Image resources and their lifetime remain with the caller. Name and
// Detail stay readable; the avatar itself is decorative.
type MenuIdentity struct {
	// Name is the primary display name of the person or workspace.
	Name string
	// Detail is optional secondary copy shown beneath Name.
	Detail string
	// Avatar configures the decorative avatar rendered beside Name and Detail.
	Avatar badge.AvatarItem
}

// MenuFooterAction is a leaf command in the popup's separated, wrapping footer.
// It remains a native menu item in Up/Down order, rather than a nested button.
// IDs must be unique across the footer and all other actions in this menu.
type MenuFooterAction struct {
	// ID uniquely identifies this footer command across the entire menu.
	ID string
	// Label is the visible text and accessible name of the footer command.
	Label string
	// Icon optionally renders a leading SVG glyph beside Label.
	Icon *ui.SVG
	// Disabled marks the footer action unavailable and skips it in keyboard navigation.
	Disabled bool
}

func menuAvatar(
	readAvatar func() badge.AvatarItem,
	size float32,
	disabled ui.Reader[bool],
	cutout func() s.Color,
) {
	mount.KeyedInt(func() int { return int(readAvatar().Shape) }, func(raw int) {
		el := badge.PresenceAvatar(func() string { return readAvatar().Name }, badge.PresenceAvatarOptions{
			Monogram:   func() string { return readAvatar().Monogram },
			Icon:       func() *ui.SVG { return readAvatar().Icon },
			Image:      func() *ui.Bitmap { return readAvatar().Image },
			Background: func() s.Color { return readAvatar().Background },
			Foreground: func() s.Color { return readAvatar().Foreground },
			Shape:      badge.AvatarShape(raw),
			Size:       size,
			Presence:   func() badge.BadgePresence { return readAvatar().Presence },
			Invisible:  func() bool { return readAvatar().Invisible },
			CutoutColor: func() s.Color {
				if cutout != nil {
					return cutout()
				}
				return readAvatar().CutoutColor
			},
			StatusLabel: func() string { return readAvatar().StatusLabel },
			Decorative:  true,
		})
		if !readers.IsNil(disabled) {
			el.Disabled(disabled.Get)
		}
	})
}

func menuIdentityContent(
	tokens ui.Reader[*theme.Tokens],
	readIdentity func() MenuIdentity,
	size float32,
	disabled ui.Reader[bool],
) {
	cutout := func() s.Color { return tokens.Get().Surface.Overlay }
	menuAvatar(func() badge.AvatarItem {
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
			paintutil.BodySize(tokens),
		)
		ui.Show(func() bool { return readIdentity().Detail != "" }, func() {
			ui.Text(func() string { return readIdentity().Detail }).Style(
				s.SingleLine(true),
				s.MinWidth(0),
				paintutil.Caption(tokens),
			)
		})
	})
}

func styleIdentityTrigger(
	trigger ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readIdentity func() MenuIdentity,
	label prop.Text,
	face button.Style,
	open, disabled, hovered ui.Reader[bool],
) {
	face.Variant, face.IconOnly = button.Neutral, false
	button.StyleButton(trigger, face)
	bindPropLabel(trigger, label)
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
			if readers.Flag(open) && !readers.Flag(disabled) {
				attrs = append(attrs, s.Background(tok.RestingSurface(tok.Surface.Hover)))
			}
			return s.Of(attrs...)
		}),
	)
	styleBlackMenuTrigger(trigger, tokens, func() button.Variant { return button.Neutral }, open, disabled, hovered)
	trigger.Children(func() {
		menuIdentityContent(tokens, readIdentity, 32, disabled)
		ui.Icon(icons.ChevronsUpDown()).Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			paintutil.MutedText(tokens),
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
	footer := readers.MemoFunc(func() *menuRows[MenuFooterAction] {
		actions := readFooter()
		var tracker menucore.OccurrenceTracker
		rows := newMenuRows[MenuFooterAction](len(actions))
		for _, action := range actions {
			rows.add(rowSlot{key: tracker.Next(action.ID)}, action)
		}
		return &rows
	}, func(a, b *menuRows[MenuFooterAction]) bool { return a == b })
	ui.Show(func() bool { return len(footer.Get().order) > 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Children(func() {
			menuSeparator()
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Padding(4), s.Gap(8)).Children(func() {
				mountRows(func() []rowSlot { return footer.Get().order }, func(sl rowSlot) {
					action := func() MenuFooterAction { return footer.Get().data[sl] }
					disMemo := ui.NewMemo(func() bool {
						a, ok := footer.Get().data[sl]
						return !ok || !menucore.CanDispatchFooterAction(a.Disabled, onAction != nil)
					})
					label := func() string { return action().Label }
					item := parts.Item().Label(label).Disabled(disMemo.Get)
					pressedSig := trackItemPressed(item)
					styleMenuItemReactive(item, tokens, disMemo, pressedSig, nil, nil, func(tok *theme.Tokens, _ menucore.ItemStyleResult) s.Attr {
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
						ui.Show(func() bool { return action().Icon != nil }, func() {
							iconReader := readers.MemoFunc(func() *ui.SVG { return action().Icon }, func(a, b *ui.SVG) bool { return a == b })
							hiReader := ui.NewMemo(func() bool {
								return item.Focused() && !disMemo.Get()
							})
							var curInk s.Color
							var hasInk bool
							inkVer := readers.VersionMemo(func() bool {
								tok := tokens.Get()
								pal := itemStylePalette(tok)
								dis := disMemo.Get()
								hi := hiReader.Get()
								pr := pressedSig.Get() && !dis
								st := menucore.ResolveItemStyle(&pal, false, hi, pr, dis)
								next := fromRGBA8(menucore.ResolveFooterIconInk(&pal, st.Cutout, hi, dis))
								if !hasInk || next != curInk {
									curInk = next
									hasInk = true
									return true
								}
								return false
							})
							menuGlyph(iconReader, 14, func() s.Color { inkVer.Get(); return curInk }, hiReader, tokens)
						})
						ui.Text(label).Style(s.SingleLine(true), s.MinWidth(0))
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
						actions := readers.UntrackValue(readFooter)
						idx := menucore.FindOccurrenceIndex(len(actions), sl.key, func(i int) string { return actions[i].ID })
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
