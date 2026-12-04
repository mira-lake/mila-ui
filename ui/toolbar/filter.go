package toolbar

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item Item) filterValue() string {
	if item.Variant != VariantFilter || item.Badge == nil || item.isSwitch() {
		return ""
	}
	return badge.BadgeDisplayText(*item.Badge)
}

func (item Item) accessibleLabel() string {
	if value := item.filterValue(); value != "" {
		return item.Label + " " + value
	}
	return item.Label
}

func measureTrailingBadge(c *ui.Context, item Item, b badge.Options) float32 {
	if value := item.filterValue(); value != "" {
		w, _ := c.MeasureText(0, ui.Span{Text: value, Font: c.Theme().Font, Size: theme.TokensOf(c).Typography.Micro, Weight: 400, Features: "tnum"})
		return float32(math.Ceil(float64(w)))
	}
	return measureSmallBadgeWidth(c, b)
}

func filterCounter(c *ui.Context, value string, disabled bool) {
	tok := theme.TokensOf(c)
	ink := tok.Text.Muted
	if disabled {
		ink = tok.Disabled.Text
	}
	ui.Text(c.Key("filter-value"), value).FontSize(tok.Typography.Micro).FontWeight(400).FontFeatures("tnum").
		TextColor(ink).SingleLine().Shrink(0).AccessHidden(true)
}

func styleFilter(tok theme.Tokens, elem ui.Element, selected, open bool) {
	ink := tok.Text.Secondary
	if elem.IsDisabled() {
		ink = tok.Disabled.Text
	} else if selected || open || elem.Hovered() || elem.Focused() {
		ink = tok.Text.Primary
	}
	elem.Background(ui.Transparent).Border(1, ui.Transparent).TextColor(ink)
	tok.ConfigureFocusRing(elem, false).FocusRingOffset(-3)
	if tok.Mode == theme.AppearanceBlack {
		styleBlackToolbarAction(tok, elem, open)
	} else if !elem.IsDisabled() && (selected || open || elem.Hovered() || elem.Pressed()) {
		wash := tok.Surface.Hover
		switch {
		case selected || open:
			wash = tok.Selection.Surface
			if elem.Pressed() {
				wash = tok.Selection.SurfacePressed
			} else if elem.Hovered() {
				wash = tok.Selection.SurfaceHover
			}
		case elem.Pressed():
			wash = tok.Surface.Pressed
		}
		radius := tok.Radius.Control
		elem.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: max(0, r.W-2), H: max(0, r.H-8)}, wash, radius)
		})
	}
	if selected || open {
		mark := tok.Selection.Mark
		if elem.IsDisabled() {
			mark = tok.Disabled.Icon
		}
		paintOLEDFocus := tok.Mode == theme.AppearanceBlack && !elem.IsDisabled() && elem.FocusVisible()
		var drawFocus func(*ui.Painter, ui.Rect)
		if paintOLEDFocus {
			focus, radius := tok.Focus, tok.Radius.Control
			width := focus.Width
			if width <= 0 {
				width = theme.BorderWidthStrong
			}
			expand := focus.Offset + width
			ringRadius, ring := max(0, radius+expand), focus.Ring
			drawFocus = func(p *ui.Painter, r ui.Rect) {
				outer := ui.Rect{X: r.X - expand, Y: r.Y - expand, W: r.W + 2*expand, H: r.H + 2*expand}
				p.Stroke(outer, ring, ringRadius, width)
			}
		}
		elem.DrawOver(func(p *ui.Painter, r ui.Rect) {
			w := min(float32(24), r.W-10)
			if w > 0 {
				p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H - 4, W: w, H: 1.75}, mark, .875)
			}
			if drawFocus != nil {
				drawFocus(p, r)
			}
		})
	}
}

func styleBlackToolbarAction(tok theme.Tokens, elem ui.Element, open bool) {
	edge := ui.Transparent
	if !elem.IsDisabled() && (open || elem.Hovered() || elem.Pressed()) {
		edge = tok.Border.Strong
	}
	elem.FocusRing(false).Background(tok.Surface.Canvas).Border(1, edge)
	if !elem.IsDisabled() && elem.FocusVisible() {
		tok.ApplyFocusRing(elem, false)
	}
}
