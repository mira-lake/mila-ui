package badge

import (
	"math"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

func avatarOptionsSource[V PresenceAvatarOptionsValue](v V) (read func() PresenceAvatarOptions, dynamic bool, initial PresenceAvatarOptions) {
	switch x := any(v).(type) {
	case PresenceAvatarOptions:
		return func() PresenceAvatarOptions { return x }, false, x
	case func() PresenceAvatarOptions:
		if x == nil {
			return func() PresenceAvatarOptions { return PresenceAvatarOptions{} }, false, PresenceAvatarOptions{}
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[PresenceAvatarOptions]:
		if x == nil {
			return func() PresenceAvatarOptions { return PresenceAvatarOptions{} }, false, PresenceAvatarOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[PresenceAvatarOptions]:
		if x == nil {
			return func() PresenceAvatarOptions { return PresenceAvatarOptions{} }, false, PresenceAvatarOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[PresenceAvatarOptions]:
		if x == nil {
			return func() PresenceAvatarOptions { return PresenceAvatarOptions{} }, false, PresenceAvatarOptions{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() PresenceAvatarOptions { return PresenceAvatarOptions{} }, false, PresenceAvatarOptions{}
	}
}

func resolveAvatarSize(sz float32) float32 {
	if !(sz > 0 && sz <= math.MaxFloat32) {
		return 36
	}
	return sz
}

func avatarBadgeOptions(o PresenceAvatarOptions) Options {
	sz := resolveAvatarSize(o.Size)
	overlap := BadgeCircular
	if o.Shape == AvatarTile {
		overlap = BadgeRectangular
	}
	badgeSize := BadgeMedium
	if sz < 28 {
		badgeSize = BadgeSmall
	}
	return Options{
		Presence:     o.Presence,
		Dot:          o.Presence != PresenceNone,
		Invisible:    o.Invisible || o.Presence == PresenceNone,
		Size:         badgeSize,
		Anchor:       BadgeBottomEnd,
		Overlap:      overlap,
		CutoutColor:  o.CutoutColor,
		Decorative:   true,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
	}
}

func resolveAvatarColors(tok *theme.Tokens, o PresenceAvatarOptions) (bg, fg s.Color) {
	bg = resolveSymbolicColor(tok, o.Background)
	fg = resolveSymbolicColor(tok, o.Foreground)
	if bg.A == 0 {
		bg = tok.Surface.Base
	}
	if fg.A == 0 {
		fg = tok.Text.Primary
		if resolveSymbolicColor(tok, o.Background).A != 0 {
			face := theme.Composite(bg, tok.Surface.Canvas)
			fg = tok.ToneFromSeed(face).OnFill
			// The supplied avatar background stays intact even if the recipe
			// had to darken its solid fill near the contrast crossover.
			if theme.ContrastRatio(fg, face) < theme.ContrastNormalText {
				fg = tok.ToneFromSeed(fg).OnFill
			}
		}
	}
	if o.Disabled {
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
func PresenceAvatar[V PresenceAvatarOptionsValue](o V) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	readOpts, optsDyn, initOpts := avatarOptionsSource(o)

	alive := true
	ui.OnCleanup(func() { alive = false })
	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})

	renderTarget := func() {
		host := ui.Box().AccessHidden(true).Style(
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				opts := readOpts()
				sz := resolveAvatarSize(opts.Size)
				radius := sz / 2
				if opts.Shape == AvatarTile {
					switch tok.Radius.Style {
					case theme.RadiusSharp:
						radius = 0
					case theme.RadiusSoft:
						radius = max(tok.Radius.Card, min(tok.Radius.Panel, sz*0.24))
					default:
						radius = tok.Radius.Card
					}
				}
				bg, _ := resolveAvatarColors(tok, opts)
				attrs := make([]s.Attr, 0, 6)
				attrs = append(attrs, s.Width(sz), s.Height(sz), s.Radius(radius), s.Background(bg))
				if opts.Shape == AvatarTile || (tok.Traits.StrokeElevation && resolveSymbolicColor(tok, opts.Background).A == 0) {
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
				if optsDyn {
					ui.Image(func() ui.ImageSource { return readOpts().Image }).Fit(ui.Cover).AccessHidden(true).Style(
						s.Dynamic(func() s.Attr {
							sz := resolveAvatarSize(readOpts().Size)
							return s.Of(s.Width(sz), s.Height(sz))
						}),
					)
				} else {
					sz := resolveAvatarSize(initOpts.Size)
					ui.Image(initOpts.Image).Fit(ui.Cover).AccessHidden(true).Style(
						s.Width(sz),
						s.Height(sz),
					)
				}
			case avatarContentIcon:
				var ic ui.Element
				if optsDyn {
					ic = ui.Icon(func() *ui.SVG { return readOpts().Icon })
				} else {
					ic = ui.Icon(initOpts.Icon)
				}
				ic.AccessHidden(true).Style(
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						opts := readOpts()
						sz := resolveAvatarSize(opts.Size)
						iconSz := max(14, min(22, sz*0.48))
						_, fg := resolveAvatarColors(tok, opts)
						return s.Of(s.Width(iconSz), s.Height(iconSz), s.TextColor(fg))
					}),
				)
			default:
				var txt ui.Element
				if optsDyn {
					txt = ui.Text(func() string {
						opts := readOpts()
						if opts.Monogram != "" {
							return opts.Monogram
						}
						return avatarInitials(opts.Name)
					})
				} else {
					mono := initOpts.Monogram
					if mono == "" {
						mono = avatarInitials(initOpts.Name)
					}
					txt = ui.Text(mono)
				}
				txt.AccessHidden(true).Style(
					s.FontWeight(s.Semibold),
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						opts := readOpts()
						sz := resolveAvatarSize(opts.Size)
						_, fg := resolveAvatarColors(tok, opts)
						return s.Of(s.FontSize(max(tok.Typography.Micro, sz*0.40)), s.TextColor(fg))
					}),
				)
			}
		}

		host.Children(func() {
			mountThemeProbeDirect(c, baseTokens, overrideTheme, &alive)
			if optsDyn {
				ui.DynamicOn(func() avatarContentKind {
					opts := readOpts()
					switch {
					case opts.Image != nil:
						return avatarContentImage
					case opts.Icon != nil:
						return avatarContentIcon
					default:
						return avatarContentText
					}
				}, renderContent)
			} else {
				switch {
				case initOpts.Image != nil:
					renderContent(avatarContentImage)
				case initOpts.Icon != nil:
					renderContent(avatarContentIcon)
				default:
					renderContent(avatarContentText)
				}
			}
		})
	}

	var box ui.Element
	if optsDyn {
		box = BadgeBox(func() Options { return avatarBadgeOptions(readOpts()) }, renderTarget)
	} else {
		box = BadgeBox(avatarBadgeOptions(initOpts), renderTarget)
	}

	computeAccLabel := func() string {
		opts := readOpts()
		if opts.Decorative {
			return ""
		}
		accLabel := opts.Name
		if !opts.Invisible {
			status := opts.StatusLabel
			if status == "" && opts.Presence != PresenceNone {
				status = PresenceTextIn(c, opts.Presence)
			}
			if accLabel == "" {
				accLabel = status
			} else if status != "" {
				accLabel = i18n.TextFor(i18n.ResolveLocaleIn(c), "presenceAccessible", map[string]any{"name": opts.Name, "status": status})
			}
		}
		return accLabel
	}

	if optsDyn {
		box.AccessHidden(func() bool { return readOpts().Decorative }).
			Role(ui.RoleImage).
			Label(computeAccLabel)
	} else {
		if initOpts.Decorative {
			return box.AccessHidden(true)
		}
		if !initOpts.Invisible && initOpts.StatusLabel == "" && initOpts.Presence != PresenceNone {
			box.Role(ui.RoleImage).Label(computeAccLabel)
		} else if acc := ui.Untrack(computeAccLabel); acc != "" {
			box.Role(ui.RoleImage).Label(acc)
		}
	}
	return box
}
