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
	invisible := func() bool {
		return prop.ReadBool(o.Invisible) || o.Presence() == PresenceNone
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

func resolveAvatarColors(tok *theme.Tokens, rawBg, rawFg s.Color, isDisabled bool) (bg, fg s.Color) {
	resolvedBg := paintutil.TokenColor(tok, rawBg)
	bg = resolvedBg
	fg = paintutil.TokenColor(tok, rawFg)
	if bg.A == 0 {
		bg = tok.Surface.Base
	}
	if fg.A == 0 {
		fg = tok.Text.Primary
		if resolvedBg.A != 0 {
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

func readColorOpt(fn func() s.Color) s.Color {
	if fn == nil {
		return s.Color{}
	}
	return fn()
}

type avatarContentKind uint8

const (
	avatarContentText avatarContentKind = iota
	avatarContentIcon
	avatarContentImage
)

// PresenceAvatar renders a circular collaborator avatar or rounded-square
// CLI/server tile with a bottom-end presence badge and surface cutout ring.
// Setting Invisible or PresenceNone (or omitting Presence) hides the presence
// indicator and suppresses any presence or StatusLabel suffix from the
// accessible name while keeping the avatar visible.
func PresenceAvatar[S ui.StringValue](name S, o PresenceAvatarOptions) ui.Element {
	readName, nameDyn, initName := readers.String(name)
	return mountPresenceAvatar(readName, nameDyn, initName, o)
}

func mountPresenceAvatar(readName func() string, nameDyn bool, initName string, o PresenceAvatarOptions) ui.Element {
	c := ui.Current()
	sz := resolveAvatarSize(o.Size)
	initialText := ""
	if !nameDyn && o.Monogram == nil {
		initialText = avatarInitials(initName)
	}

	renderTarget := func() {
		host := ui.Box().AccessHidden(true)
		tokens := paintutil.ObserveTheme(host)
		disabled := paintutil.EffectiveDisabled(host)
		tinted := o.Shape == AvatarTile && o.TileTint != nil

		var kindMemo *ui.Memo[int]
		if o.Image != nil || o.Icon != nil {
			kindMemo = ui.NewMemo(func() int {
				if o.Image != nil && o.Image() != nil {
					return int(avatarContentImage)
				}
				if o.Icon != nil && o.Icon() != nil {
					return int(avatarContentIcon)
				}
				return int(avatarContentText)
			})
		}
		currentKind := func() avatarContentKind {
			if kindMemo == nil {
				return avatarContentText
			}
			return avatarContentKind(kindMemo.Get())
		}

		ink := func() s.Color {
			tok := tokens.Get()
			off := disabled.Get()
			if tinted && !off {
				kind := currentKind()
				if kind != avatarContentImage {
					tint := paintutil.TokenColor(tok, o.TileTint())
					if kind == avatarContentText {
						return tok.IconWellText(tint)
					}
					return tok.IconWellGlyph(tint)
				}
			}
			_, fg := resolveAvatarColors(tok, readColorOpt(o.Background), readColorOpt(o.Foreground), off)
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
				if tinted && !isDis && currentKind() != avatarContentImage {
					return s.Of(s.Radius(radius), tok.IconWellStyle(paintutil.TokenColor(tok, o.TileTint())))
				}
				rawBg := readColorOpt(o.Background)
				bg, _ := resolveAvatarColors(tok, rawBg, s.Color{}, isDis)
				var attrs [4]s.Attr
				attrs[0] = s.Radius(radius)
				attrs[1] = s.Background(bg)
				if o.Shape == AvatarTile || (paintutil.TokenColor(tok, rawBg).A == 0 && paintutil.TokenColor(tok, bg) == paintutil.TokenColor(tok, tok.Surface.Canvas)) {
					attrs[2] = s.BorderWidth(theme.BorderWidthBase)
					attrs[3] = s.BorderColor(tok.Border.Base)
				} else {
					attrs[2] = s.BorderWidth(0)
					attrs[3] = s.BorderColor(s.Transparent)
				}
				return s.Of(attrs[:]...)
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
				if o.Icon != nil {
					iconSz := max(14, min(22, sz*0.48))
					if tinted {
						iconSz = min(theme.IconLarge, sz*0.56)
					}
					ui.Icon(o.Icon).AccessHidden(true).Style(
						s.Width(iconSz),
						s.Height(iconSz),
						s.TextColor(ink),
					)
				}
			default:
				var txt ui.Element
				if nameDyn || o.Monogram != nil {
					txt = ui.Text(func() string {
						if mono := prop.ReadText(o.Monogram); mono != "" {
							return mono
						}
						return avatarInitials(readName())
					})
				} else {
					txt = ui.Text(initialText)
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
			if kindMemo != nil {
				mount.KeyedInt(kindMemo.Get, func(k int) {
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
		box = mountBadgeBox(noCount, avatarBadgeOptions(o), renderTarget)
	}
	box.Style(s.Width(sz), s.Height(sz))

	if o.Decorative {
		return box.AccessHidden(true)
	}

	computeAccLabel := func() string {
		name := readName()
		accLabel := name
		if o.Presence != nil && !prop.ReadBool(o.Invisible) {
			if pres := o.Presence(); pres != PresenceNone {
				status := prop.ReadText(o.StatusLabel)
				if status == "" {
					status = presenceTextIn(c, pres)
				}
				if accLabel == "" {
					accLabel = status
				} else if status != "" {
					accLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "presenceAccessible", map[string]any{"name": name, "status": status})
				}
			}
		}
		return accLabel
	}

	if nameDyn || o.Presence != nil {
		box.Role(ui.RoleImage).Label(computeAccLabel)
	} else if initName != "" {
		box.Role(ui.RoleImage).Label(initName)
	}
	return box
}
