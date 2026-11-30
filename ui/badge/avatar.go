package badge

import (
	"math"
	"unicode"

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

// PresenceAvatar renders a circular collaborator avatar or rounded-square
// CLI/server tile with a bottom-end presence badge and surface cutout ring.
// Invisible hides the presence indicator and its status from the accessible
// name while keeping the avatar visible.
func PresenceAvatar(c *ui.Context, o PresenceAvatarOptions) ui.Element {
	tok := theme.TokensOf(c)

	size := o.Size
	if !(size > 0 && size <= math.MaxFloat32) {
		size = 36
	}
	radius := size / 2
	overlap := BadgeCircular
	if o.Shape == AvatarTile {
		switch tok.Radius.Style {
		case theme.RadiusSharp:
			radius = 0
		case theme.RadiusSoft:
			radius = max(tok.Radius.Card, min(tok.Radius.Panel, size*0.24))
		default:
			radius = tok.Radius.Card
		}
		overlap = BadgeRectangular
	}

	bg, fg := o.Background, o.Foreground
	if bg.A == 0 {
		bg = tok.Surface.Base
	}
	if fg.A == 0 {
		fg = tok.Text.Primary
		if o.Background.A != 0 {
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

	badgeSize := BadgeMedium
	if size < 28 {
		badgeSize = BadgeSmall
	}
	bo := Options{
		Presence:     o.Presence,
		Dot:          o.Presence != PresenceNone,
		Invisible:    o.Invisible || o.Presence == PresenceNone,
		Size:         badgeSize,
		Anchor:       BadgeBottomEnd,
		AnchorSet:    true,
		Overlap:      overlap,
		CutoutColor:  o.CutoutColor,
		Decorative:   true,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
	}

	box := BadgeBox(c, bo, func() {
		host := ui.Box(c).Size(size, size).Radius(radius).Clip().Shrink(0).Center().Background(bg)
		if o.Shape == AvatarTile || (tok.Mode == theme.AppearanceBlack && o.Background.A == 0) {
			host.Border(theme.BorderWidthBase, tok.Border.Base)
		}
		host.AccessHidden(true)
		host.Children(func() {
			switch {
			case o.Image != nil:
				ui.Image(c, o.Image).Fit(ui.Cover).Size(size, size).AccessHidden(true)
			case o.Icon != nil:
				iconSz := max(14, min(22, size*0.48))
				ui.Icon(c, o.Icon).Size(iconSz, iconSz).TextColor(fg).AccessHidden(true)
			default:
				mono := o.Monogram
				if mono == "" {
					mono = avatarInitials(o.Name)
				}
				ui.Text(c, mono).FontSize(max(tok.Typography.Micro, size*0.40)).FontWeight(600).
					TextColor(fg).SingleLine().AccessHidden(true)
			}
		})
	})
	if o.Decorative {
		return box.AccessHidden(true)
	}
	accLabel := o.Name
	if !o.Invisible {
		status := o.StatusLabel
		if status == "" && o.Presence != PresenceNone {
			status = PresenceText(c, o.Presence)
		}
		if accLabel == "" {
			accLabel = status
		} else if status != "" {
			accLabel = i18n.Text(c, "presenceAccessible", map[string]any{"name": o.Name, "status": status})
		}
	}
	if accLabel != "" {
		box.Role(ui.RoleImage).Label(accLabel)
	}
	return box
}
