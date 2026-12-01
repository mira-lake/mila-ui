package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type sidebarTitleMeasurement struct {
	label, font string
	size        float32
	weight      int
	width       float32
}

const sidebarRowGap = 8

// StyleNavigationRow gives sidebar destinations and tree rows a shared 34-DIP
// full-width hit/hover/selection geometry. Apply before adding row content.
func StyleNavigationRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	styleNavigationRow(c, row, 16*float32(depth), selected, false, theme.TokensOf(c))
	return row
}

func styleNavigationRow(c *ui.Context, row ui.Element, indent float32, selected, hasChapterMark bool, tok theme.Tokens) ui.Color {
	radius := tok.Radius.Control
	interactive := !row.IsDisabled()
	row.FillWidth().MinWidth(0).Height(34).Shrink(0).AlignItems(ui.Center).Padding(0, 8).PaddingStart(8 + indent).Gap(sidebarRowGap).Radius(radius).Selected(selected)
	fill := navigationRowFill(tok, selected, interactive && row.Hovered(), interactive && row.Pressed())
	row.Background(fill)
	if selected {
		row.TextColor(tok.Selection.Text)
	}
	if tok.Mode == theme.AppearanceBlack {
		styleBlackNavigationRow(c, row, tok, radius, indent, interactive, selected && !hasChapterMark)
	} else if row.FocusVisible() {
		paintNavigationFocus(row, tok, radius)
	}
	return fill
}

func navigationRowFill(tok theme.Tokens, selected, hovered, pressed bool) ui.Color {
	switch {
	case tok.Mode == theme.AppearanceBlack:
		return tok.Surface.Canvas
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case hovered:
		return tok.Surface.Hover
	default:
		return ui.Transparent
	}
}

func paintNavigationFocus(row ui.Element, tok theme.Tokens, radius float32) {
	ring := tok.Focus
	row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ring.Ring, radius, ring.Width) })
}

func styleBlackNavigationRow(c *ui.Context, row ui.Element, tok theme.Tokens, radius, indent float32, interactive, selected bool) {
	if selected {
		rtl := c.Direction() == ui.RightToLeft
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X + 3 + indent
			if rtl {
				x = r.X + r.W - 5 - indent
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 2, H: 14}, tok.Selection.Mark, 0)
		})
	}
	var edge ui.Color
	switch {
	case row.FocusVisible():
		paintNavigationFocus(row, tok, radius)
		return
	case interactive && row.Pressed():
		edge = tok.Selection.Border
	case interactive && row.Hovered():
		edge = tok.Border.Strong
	default:
		return
	}
	row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
}

func renderNavigationBadges(c *ui.Context, n *SidebarNode, tok *theme.Tokens, selected, rowDisabled, black bool) {
	styleTokens := theme.TokensOf(c)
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
		ui.Text(c, n.Badge).FontSize(styleTokens.Typography.Caption - 0.5).FontFeatures("tnum").TextColor(badgeColor).Shrink(0).AccessHidden(true)
	}
	if n.Status != "" {
		tone := tok.TintTone(tok.Accent.Blue, theme.Tint{})
		statusText, statusBg := tone.Text, tone.Surface
		if black {
			statusText = tok.Text.Secondary
			statusBg = tok.Surface.Canvas
		}
		if rowDisabled {
			statusText = tok.Disabled.Text
		}
		chip := ui.Box(c).Height(18).Padding(0, 6).Radius(tok.Radius.Small).Shrink(0).Center().Background(statusBg).AccessHidden(true)
		if black {
			chip.Border(1, tok.Border.Subtle)
		}
		chip.Children(func() {
			ui.Text(c, n.Status).FontSize(styleTokens.Typography.Micro).FontWeight(500).TextColor(statusText).SingleLine().AccessHidden(true)
		})
	}

}
