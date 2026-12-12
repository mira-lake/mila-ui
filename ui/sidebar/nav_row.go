package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StyleNavigationRow gives sidebar destinations and tree rows a shared 34-DIP
// full-width hit/hover/selection geometry. Apply before adding row content.
func StyleNavigationRow(row ui.Element, depth int, selected bool) ui.Element {
	return navrow.StyleNavigationRow(row, depth, selected)
}

func renderNavigationBadges(n *SidebarNode, tok *theme.Tokens, selected, rowDisabled, black bool) {

	if n.Icon == nil && n.IconBadge != nil {
		bo := *n.IconBadge
		bo.Size = badge.BadgeSmall
		bo.Decorative = true
		bo.NoCutout = true
		bo.Disabled = bo.Disabled || rowDisabled

		badge.Badge(bo)
	}
	if n.TrailingBadge != nil {
		bo := *n.TrailingBadge
		bo.Size = badge.BadgeSmall
		bo.Decorative = true
		bo.NoCutout = true
		bo.Disabled = bo.Disabled || rowDisabled

		badge.Badge(bo)
	}
	if n.Badge != "" {
		badgeColor := tok.Text.Muted
		if selected {
			badgeColor = tok.Text.Secondary
		}
		if rowDisabled {
			badgeColor = tok.Disabled.Text
		}
		ui.Text(n.Badge).Style(s.FontSize(tok.Typography.Caption-0.5), s.FontFeatures("tnum"), s.TextColor(badgeColor), s.NoShrink(true)).AccessHidden(true)
	}
	if n.Status != "" {
		tone := tok.TintTone(tok.Accent.Blue, theme.Tint{})
		opts := tag.Options{
			Tone:       tag.TagNeutral,
			Size:       tag.TagMicro,
			Borderless: !black,
			Disabled:   rowDisabled,
		}
		statusBg := tone.Surface
		if black {
			statusBg = tok.Surface.Canvas
		} else {
			opts.Color = tone.Mark
		}
		chip := tag.Tag(n.Status, opts).Style(s.Height(18), s.Padding(0, 6), s.Justify(s.Center), s.Background(statusBg)).AccessHidden(true)
		if black {
			chip.Style(s.BorderWidth(1), s.BorderColor(tok.Border.Subtle))
		}
	}

}
