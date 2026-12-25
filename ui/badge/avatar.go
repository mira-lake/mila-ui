package badge

import (
	"math"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func avatarInitials(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return "?"
}

func resolveAvatarSize(sz float32) float32 {
	if !(sz > 0 && sz <= math.MaxFloat32) {
		return 36
	}
	return sz
}

func resolveAvatarItem(name string, o PresenceAvatarOptions) AvatarItem {
	var icon *ui.SVG
	if o.Icon != nil {
		icon = o.Icon()
	}
	var img *ui.Bitmap
	if o.Image != nil {
		img = o.Image()
	}
	var bg, fg, cutout s.Color
	if o.Background != nil {
		bg = o.Background()
	}
	if o.Foreground != nil {
		fg = o.Foreground()
	}
	if o.CutoutColor != nil {
		cutout = o.CutoutColor()
	}
	var presence BadgePresence
	if o.Presence != nil {
		presence = o.Presence()
	}
	return AvatarItem{
		Name:        name,
		Monogram:    prop.ReadText(o.Monogram),
		Icon:        icon,
		Image:       img,
		Background:  bg,
		Foreground:  fg,
		Shape:       o.Shape,
		Size:        o.Size,
		Presence:    presence,
		Invisible:   prop.ReadBool(o.Invisible),
		CutoutColor: cutout,
		StatusLabel: prop.ReadText(o.StatusLabel),
		Decorative:  o.Decorative,
	}
}

func avatarBadgeOptions(o PresenceAvatarOptions) Options {
	sz := resolveAvatarSize(o.Size)
	overlap := Circular
	if o.Shape == AvatarTile {
		overlap = Rectangular
	}
	badgeSize := Medium
	if sz < 28 {
		badgeSize = Small
	}
	var invisible prop.Bool
	if o.Presence == nil {
		invisible = prop.True
	} else {
		invisible = func() bool {
			return prop.ReadBool(o.Invisible) || o.Presence() == PresenceNone
		}
	}
	return Options{
		Presence:    o.Presence,
		Dot:         true,
		Invisible:   invisible,
		Size:        badgeSize,
		Anchor:      BottomEnd,
		Overlap:     overlap,
		CutoutColor: o.CutoutColor,
		Decorative:  true,
	}
}

func resolveAvatarColors(tok *theme.Tokens, v AvatarItem, isDisabled bool) (bg, fg s.Color) {
	bg = paintutil.TokenColor(tok, v.Background)
	fg = paintutil.TokenColor(tok, v.Foreground)
	if bg.A == 0 {
		bg = tok.Surface.Base
	}
	if fg.A == 0 {
		fg = tok.Text.Primary
		if paintutil.TokenColor(tok, v.Background).A != 0 {
			face := theme.Composite(bg, tok.Surface.Canvas)
			fg = tok.ToneFromSeed(face).OnFill
			// The supplied avatar background stays intact even if the recipe
			// had to darken its solid fill near the contrast crossover.
			if theme.ContrastRatio(fg, face) < theme.ContrastNormalText {
				fg = tok.ToneFromSeed(fg).OnFill
			}
		}
	}
	if isDisabled {
		bg, fg = tok.Disabled.Surface, tok.Text.Muted
	}
	return bg, fg
}

type avatarContentKind uint8

const (
	avatarContentText avatarContentKind = iota
	avatarContentIcon
	avatarContentImage
)

// PresenceAvatar renders a circular collaborator avatar or rounded-square
// CLI/server tile with a bottom-end presence badge and surface cutout ring.
// Invisible hides the presence indicator and its status from the accessible
// name while keeping the avatar visible.
func PresenceAvatar[S ui.StringValue](name S, o PresenceAvatarOptions) ui.Element {
	readName, nameDyn, initName := readers.String(name)
	return mountPresenceAvatar(readName, nameDyn, initName, o)
}

func mountPresenceAvatar(readName func() string, nameDyn bool, initName string, o PresenceAvatarOptions) ui.Element {
	c := ui.Current()
	sz := resolveAvatarSize(o.Size)
	avatarDyn := nameDyn || o.Monogram != nil || o.Icon != nil || o.Image != nil ||
		o.Background != nil || o.Foreground != nil || o.Presence != nil ||
		o.Invisible != nil || o.CutoutColor != nil || o.StatusLabel != nil
	readAvatar := func() AvatarItem {
		return resolveAvatarItem(readName(), o)
	}
	var initAvatar AvatarItem
	readers.Untrack(func() { initAvatar = resolveAvatarItem(initName, o) })

	renderTarget := func() {
		host := ui.Box().AccessHidden(true)
		tokens := paintutil.ObserveTheme(host)
		disabled := paintutil.EffectiveDisabled(host)
		tinted := o.Shape == AvatarTile && o.TileTint != nil
		ink := func() s.Color {
			tok, v, off := tokens.Get(), readAvatar(), disabled.Get()
			if tinted && !off && v.Image == nil {
				tint := paintutil.TokenColor(tok, o.TileTint())
				if v.Icon == nil {
					return tok.IconWellText(tint)
				}
				return tok.IconWellGlyph(tint)
			}
			_, fg := resolveAvatarColors(tok, v, off)
			return fg
		}
		host.Style(
			s.Width(sz),
			s.Height(sz),
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				v := readAvatar()
				isDis := disabled.Get()
				radius := sz / 2
				if o.Shape == AvatarTile {
					switch tok.Radius.Style {
					case theme.RadiusSharp:
						radius = 0
					case theme.RadiusSoft:
						radius = max(tok.Radius.Card, min(tok.Radius.Panel, sz*0.24))
					default:
						radius = tok.Radius.Card
					}
				}
				if tinted && !isDis && v.Image == nil {
					return s.Of(s.Radius(radius), tok.IconWellStyle(paintutil.TokenColor(tok, o.TileTint())))
				}
				bg, _ := resolveAvatarColors(tok, v, isDis)
				attrs := make([]s.Attr, 0, 4)
				attrs = append(attrs, s.Radius(radius), s.Background(bg))
				if o.Shape == AvatarTile || (paintutil.TokenColor(tok, v.Background).A == 0 && paintutil.TokenColor(tok, bg) == paintutil.TokenColor(tok, tok.Surface.Canvas)) {
					attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base))
				} else {
					attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent))
				}
				return s.Of(attrs...)
			}),
		)

		renderContent := func(kind avatarContentKind) {
			switch kind {
			case avatarContentImage:
				if o.Image != nil {
					ui.Image(func() ui.ImageSource { return o.Image() }).Fit(ui.Cover).AccessHidden(true).Style(
						s.Width(sz),
						s.Height(sz),
					)
				}
			case avatarContentIcon:
				iconSz := max(14, min(22, sz*0.48))
				if tinted {
					iconSz = min(theme.IconLarge, sz*0.56)
				}
				ui.Icon(func() *ui.SVG { return readAvatar().Icon }).AccessHidden(true).Style(
					s.Width(iconSz),
					s.Height(iconSz),
					s.TextColor(ink),
				)
			default:
				var txt ui.Element
				if nameDyn || o.Monogram != nil {
					txt = ui.Text(func() string { return avatarText(readAvatar()) })
				} else {
					txt = ui.Text(avatarText(initAvatar))
				}
				txt.AccessHidden(true).Style(
					s.FontWeight(s.Semibold),
					s.SingleLine(true),
					s.FontSize(func() float32 {
						return max(tokens.Get().Typography.Micro, sz*0.40)
					}),
					s.TextColor(ink),
				)
			}
		}

		host.Children(func() {
			if o.Image != nil || o.Icon != nil {
				mount.KeyedInt(func() int { return int(avatarKind(readAvatar())) }, func(k int) {
					renderContent(avatarContentKind(k))
				})
			} else {
				renderContent(avatarContentText)
			}
		})
	}

	var box ui.Element
	if o.Presence == nil {
		// A plain avatar has no corner indicator to observe or animate.
		box = badgeWrapper().Children(renderTarget)
	} else {
		box = mountBadgeBox(noCount, false, avatarBadgeOptions(o), renderTarget)
	}

	computeAccLabel := func() string {
		if o.Decorative {
			return ""
		}
		v := readAvatar()
		accLabel := v.Name
		if !v.Invisible {
			status := v.StatusLabel
			if status == "" && v.Presence != PresenceNone {
				status = presenceTextIn(c, v.Presence)
			}
			if accLabel == "" {
				accLabel = status
			} else if status != "" {
				accLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "presenceAccessible", map[string]any{"name": v.Name, "status": status})
			}
		}
		return accLabel
	}

	if o.Decorative {
		return box.AccessHidden(true)
	}
	if avatarDyn || (!initAvatar.Invisible && initAvatar.StatusLabel == "" && initAvatar.Presence != PresenceNone) {
		box.Role(ui.RoleImage).Label(computeAccLabel)
	} else if acc := ui.Untrack(computeAccLabel); acc != "" {
		box.Role(ui.RoleImage).Label(acc)
	}
	return box
}

func avatarKind(v AvatarItem) avatarContentKind {
	if v.Image != nil {
		return avatarContentImage
	}
	if v.Icon != nil {
		return avatarContentIcon
	}
	return avatarContentText
}

func avatarText(v AvatarItem) string {
	if v.Monogram != "" {
		return v.Monogram
	}
	return avatarInitials(v.Name)
}
