package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type sidebarTitleMeasurement struct {
	label, font string
	size        float32
	weight      int
	width       float32
}

// StyleNavigationRow gives sidebar destinations and tree rows a shared 34-DIP
// full-width hit/hover/selection geometry. Apply before adding row content.
func StyleNavigationRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	return navrow.StyleNavigationRow(c, row, depth, selected)
}

func renderNavigationBadges(c *ui.Context, n *SidebarNode, tok *theme.Tokens, selected, rowDisabled, black bool) {
	if n.Icon == nil && n.IconBadge != nil {
		bo := *n.IconBadge
		bo.Size = badge.BadgeSmall
		bo.Decorative = true
		bo.NoCutout = true
		bo.Disabled = bo.Disabled || rowDisabled
		c.Key("icon-badge-fallback")
		badge.Badge(c, bo)
	}
	if n.TrailingBadge != nil {
		bo := *n.TrailingBadge
		bo.Size = badge.BadgeSmall
		bo.Decorative = true
		bo.NoCutout = true
		bo.Disabled = bo.Disabled || rowDisabled
		c.Key("trailing-badge")
		badge.Badge(c, bo)
	}
	if n.Badge != "" {
		badgeColor := tok.Text.Muted
		if selected {
			badgeColor = tok.Text.Secondary
		}
		if rowDisabled {
			badgeColor = tok.Disabled.Text
		}
		ui.Text(c, n.Badge).FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").TextColor(badgeColor).Shrink(0).AccessHidden(true)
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
		chip := tag.Tag(c, n.Status, opts).Height(18).Padding(0, 6).Justify(ui.Center).Background(statusBg).AccessHidden(true)
		if black {
			chip.Border(1, tok.Border.Subtle)
		}
	}

}
