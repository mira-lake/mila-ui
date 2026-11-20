package toolbar

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const filterValueSize = 11

func (item Item) filterValue() string {
	if item.Variant != VariantFilter || item.Badge == nil || (item.Switch && item.Checked != nil) {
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

func measureTrailingBadge(c *ui.Context, item Item, b badge.BadgeOptions) float32 {
	if value := item.filterValue(); value != "" {
		w, _ := c.MeasureText(0, ui.Span{Text: value, Font: c.Theme().Font, Size: filterValueSize, Weight: 400, Features: "tnum"})
		return float32(math.Ceil(float64(w)))
	}
	return measureSmallBadgeWidth(c, b)
}

func filterCounter(c *ui.Context, value string) {
	ui.Text(c.Key("filter-value"), value).FontSize(filterValueSize).FontWeight(400).FontFeatures("tnum").
		TextColor(c.Theme().TextMuted).SingleLine().Shrink(0).AccessHidden(true)
}

func styleFilter(c *ui.Context, elem ui.Element, selected, open bool) {
	t := c.Theme()
	ink := t.TextMuted.Mix(t.Text, .28)
	if selected || open || !elem.IsDisabled() && (elem.Hovered() || elem.Focused()) {
		ink = t.TextMuted.Mix(t.Text, .86)
	}
	elem.Background(ui.Transparent).Border(1, ui.Transparent).TextColor(ink).FocusRingOffset(-3)
	if theme.ModeOf(t) == theme.AppearanceBlack {
		styleBlackToolbarAction(t, elem, open)
	} else if !elem.IsDisabled() && (selected || open || elem.Hovered() || elem.Pressed()) {
		wash := t.Text.Alpha(.045)
		if selected || open {
			wash = t.Text.Alpha(.055)
		}
		if elem.Hovered() {
			wash = t.Text.Alpha(.065)
		}
		if elem.Pressed() {
			wash = t.Text.Alpha(.095)
		}
		elem.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: max(0, r.W-2), H: max(0, r.H-8)}, wash, 5)
		})
	}
	if selected || open {
		accent := t.Focus.Mix(t.Text, .28)
		elem.DrawOver(func(p *ui.Painter, r ui.Rect) {
			w := min(float32(24), r.W-10)
			if w > 0 {
				p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H - 4, W: w, H: 1.75}, accent.Alpha(.88), .875)
			}
		})
	}
}

func styleBlackToolbarAction(t *ui.Theme, elem ui.Element, open bool) {
	edge, width := ui.Transparent, float32(1)
	if !elem.IsDisabled() {
		if elem.FocusVisible() {
			edge, width = t.Focus, max(1, t.FocusRingWidth)
		} else if open || elem.Hovered() || elem.Pressed() {
			edge = t.TextMuted
		}
	}
	elem.FocusRing(false).Background(t.Background).Border(width, edge)
}
