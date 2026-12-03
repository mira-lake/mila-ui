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
	styleNavigationRow(row, 16*float32(depth), selected, theme.TokensOf(c))
	return row
}

func styleNavigationRow(row ui.Element, indent float32, selected bool, tok theme.Tokens) ui.Color {
	radius := tok.Radius.Control
	interactive := !row.IsDisabled()
	row.FillWidth().MinWidth(0).Height(34).Shrink(0).AlignItems(ui.Center).Padding(0, 8).PaddingStart(8 + indent).Gap(sidebarRowGap).Radius(radius).Selected(selected)
	fill := navigationRowFill(tok, selected, interactive && row.Hovered(), interactive && row.Pressed())
	row.Background(fill)
	if selected {
		row.TextColor(tok.Selection.Text)
	}
	if tok.Mode == theme.AppearanceBlack {
		styleBlackNavigationRow(row, tok, radius, selected)
	} else if row.FocusVisible() {
		paintNavigationFocus(row, tok, radius)
	}
	return fill
}

func navigationRowFill(tok theme.Tokens, selected, hovered, pressed bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		switch {
		case selected && pressed:
			return tok.Selection.SurfacePressed
		case selected && hovered:
			return tok.Selection.SurfaceHover
		case selected:
			return tok.Selection.Surface
		case pressed:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.25)
		case hovered:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.50)
		default:
			return tok.Surface.Canvas
		}
	}
	switch {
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

func styleBlackNavigationRow(row ui.Element, tok theme.Tokens, radius float32, selected bool) {
	if row.FocusVisible() {
		paintNavigationFocus(row, tok, radius)
		return
	}
	if tok.HighContrast && selected {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, tok.Selection.Border, radius, 1) })
	}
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
