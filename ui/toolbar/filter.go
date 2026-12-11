package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item Item) filterValue() string {
	if item.Variant != VariantFilter || item.Badge == nil || itemMeta(item).IsSwitch() {
		return ""
	}
	return toolbarcore.FilterValue(coreVariant(item.Variant), true, false, badge.BadgeDisplayText(*item.Badge))
}

func (item Item) accessibleLabel() string {
	return toolbarcore.AccessibleLabel(item.Label, item.filterValue())
}

func measureTrailingBadge(c *ui.Context, item Item, b badge.Options) float32 {
	if value := item.filterValue(); value != "" {
		w, _ := c.MeasureText(0, ui.Span{Text: value, Font: c.Theme().Font, Size: theme.TokensOf(c).Typography.Micro, Weight: 400, Features: "tnum"})
		return toolbarcore.FilterBadgeWidth(w)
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

func filterWashColor(tok theme.Tokens, kind toolbarcore.FilterWashKind) ui.Color {
	switch kind {
	case toolbarcore.FilterWashSelectionPressed:
		return tok.Selection.SurfacePressed
	case toolbarcore.FilterWashSelectionHover:
		return tok.Selection.SurfaceHover
	case toolbarcore.FilterWashSelection:
		return tok.Selection.Surface
	case toolbarcore.FilterWashSurfacePressed:
		return tok.Surface.Pressed
	default:
		return tok.Surface.Hover
	}
}

func styleFilter(tok theme.Tokens, elem ui.Element, selected, open bool) {
	res := toolbarcore.ResolveFilterFace(toolbarcore.FilterFaceInput{
		Disabled: elem.IsDisabled(), Selected: selected, Open: open,
		Hovered: elem.Hovered(), Pressed: elem.Pressed(), Focused: elem.Focused(),
		FocusVisible: elem.FocusVisible(), StrokeElevation: tok.Traits.StrokeElevation,
		FocusOffset: tok.Focus.Offset, FocusWidth: tok.Focus.Width,
		StrongBorderW: theme.BorderWidthStrong, ControlRadius: tok.Radius.Control,
	})
	ink := tok.Text.Secondary
	if res.DisabledInk {
		ink = tok.Disabled.Text
	} else if res.PrimaryInk {
		ink = tok.Text.Primary
	}
	elem.Background(ui.Transparent).Border(1, ui.Transparent).TextColor(ink)
	tok.ConfigureFocusRing(elem, false).FocusRingOffset(-3)
	if tok.Traits.StrokeElevation {
		styleBlackToolbarAction(tok, elem, open)
	} else if res.Wash != toolbarcore.FilterWashNone {
		wash, radius := filterWashColor(tok, res.Wash), tok.Radius.Control
		elem.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: max(0, r.W-2), H: max(0, r.H-8)}, wash, radius)
		})
	}
	if res.ShowUnderline {
		mark := tok.Selection.Mark
		if res.DisabledMark {
			mark = tok.Disabled.Icon
		}
		ring := tok.Focus.Ring
		elem.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if ux, uy, uw, uh, ur, ok := toolbarcore.FilterUnderlineGeometry(r.X, r.Y, r.W, r.H); ok {
				p.Fill(ui.Rect{X: ux, Y: uy, W: uw, H: uh}, mark, ur)
			}
			if res.PaintOLEDFocus {
				e := res.OLEDFocusExpand
				p.Stroke(ui.Rect{X: r.X - e, Y: r.Y - e, W: r.W + 2*e, H: r.H + 2*e}, ring, res.OLEDFocusRadius, res.OLEDFocusWidth)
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
