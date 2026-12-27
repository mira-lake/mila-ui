package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item Item) filterValue() string {
	if item.Variant != VariantFilter || item.Badge == nil || itemMeta(item).IsSwitch() {
		return ""
	}
	return toolbarcore.FilterValue(coreVariant(item.Variant), true, false, badge.DisplayText(*item.Badge))
}

func (item Item) accessibleLabel() string {
	return toolbarcore.AccessibleLabel(item.Label, item.filterValue())
}

func measureTrailingBadge(c *ui.Context, mt *textmeasure.Table, tok *theme.Tokens, item Item, b badge.Item) float32 {
	if value := item.filterValue(); value != "" {
		w := textmeasure.WidthIn(c, mt, value, nativeFont(tok), tok.Typography.Micro, s.Regular, "tnum")
		return toolbarcore.FilterBadgeWidth(w)
	}
	return measureSmallBadgeWidth(c, mt, tok, b)
}

func filterCounter(readValue func() string, readDisabled func() bool, tokens ui.Reader[*theme.Tokens]) {
	ui.Text(readValue).Style(
		s.FontWeight(s.Regular),
		s.FontFeatures("tnum"),
		s.MaxLines(1),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			ink := tok.Text.Muted
			if readDisabled() {
				ink = tok.Disabled.Text
			}
			return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(ink))
		}),
	).AccessHidden(true)
}

func filterWashColor(tok *theme.Tokens, kind toolbarcore.FilterWashKind) s.Color {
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

func resolveFilterResult(tok *theme.Tokens, elem ui.Element, selected, open, hovered, pressed, disabled bool) toolbarcore.FilterFaceResult {
	focused := elem.Valid() && elem.Focused()
	focusVis := elem.Valid() && elem.FocusVisible()
	return toolbarcore.ResolveFilterFace(toolbarcore.FilterFaceInput{
		Disabled:        disabled,
		Selected:        selected,
		Open:            open,
		Hovered:         hovered,
		Pressed:         pressed,
		Focused:         focused,
		FocusVisible:    focusVis,
		StrokeElevation: tok.Traits.StrokeElevation,
		FocusOffset:     tok.Focus.Offset,
		FocusWidth:      tok.Focus.Width,
		StrongBorderW:   theme.BorderWidthStrong,
		ControlRadius:   tok.Radius.Control,
	})
}

func filterStyleAttr(tok *theme.Tokens, elem ui.Element, selected, open, hovered, pressed, disabled bool) s.Attr {
	res := resolveFilterResult(tok, elem, selected, open, hovered, pressed, disabled)
	ink := tok.Text.Secondary
	if res.DisabledInk {
		ink = tok.Disabled.Text
	} else if res.PrimaryInk {
		ink = tok.Text.Primary
	}
	if tok.Traits.StrokeElevation {
		bg := tok.Surface.Canvas
		edge := s.Transparent
		if !disabled && (open || hovered || pressed) {
			edge = tok.Border.Strong
		}
		ov := s.Of(s.Background(bg), s.BorderColor(edge), s.TextColor(ink))
		return s.Of(
			s.Background(bg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			s.TextColor(ink),
			s.Hover(ov),
			s.Pressed(ov),
			s.Disabled(ov),
		)
	}
	ov := s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(ink))
	return s.Of(
		s.Background(s.Transparent),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(s.Transparent),
		s.TextColor(ink),
		s.Hover(ov),
		s.Pressed(ov),
		s.Disabled(ov),
	)
}

func configureFilterFocusRing(tok *theme.Tokens, elem ui.Element) {
	if !elem.Valid() {
		return
	}
	if tok.Traits.StrokeElevation {
		elem.FocusRing(false)
		return
	}
	tok.ConfigureFocusRing(elem, false).FocusRingOffset(-3)
}

func attachFilterPainters(
	elem ui.Element,
	faceMemo ui.Reader[toolbarcore.InlineFaceResult],
	readToggled func() bool,
	readOpen func() bool,
	readHovered func() bool,
	readPressed func() bool,
	readDisabled func() bool,
	tokens ui.Reader[*theme.Tokens],
) {
	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		isFilter := faceMemo.Get().IsFilter
		_ = tokens.Get()
		if isFilter {
			_ = readToggled()
			_ = readOpen()
			_ = readHovered()
			_ = readPressed()
			_ = readDisabled()
			_ = elem.Focused()
			_ = elem.FocusVisible()
			elem.Repaint()
		}
	})

	face := func(tok *theme.Tokens, dis bool) toolbarcore.FilterFaceResult {
		return readers.UntrackValue(func() toolbarcore.FilterFaceResult {
			return resolveFilterResult(tok, elem, readToggled(), readOpen(), readHovered(), readPressed(), dis)
		})
	}
	elem.Draw(func(p *ui.Painter, r ui.Rect) {
		if !faceMemo.Peek().IsFilter {
			return
		}
		tok := tokens.Peek()
		dis := p.Disabled() || ui.Untrack(readDisabled)
		res := face(tok, dis)
		if res.Wash == toolbarcore.FilterWashNone {
			return
		}
		wash := paintutil.PainterColor(p, tok, filterWashColor(tok, res.Wash))
		p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: max(float32(0), r.W-2), H: max(float32(0), r.H-8)}, wash, tok.Radius.Control)
	})

	elem.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !faceMemo.Peek().IsFilter {
			return
		}
		tok := tokens.Peek()
		dis := p.Disabled() || ui.Untrack(readDisabled)
		res := face(tok, dis)
		if res.ShowUnderline {
			mark := tok.Selection.Mark
			if res.DisabledMark {
				mark = tok.Disabled.Icon
			}
			mark = paintutil.PainterColor(p, tok, mark)
			if ux, uy, uw, uh, ur, ok := toolbarcore.FilterUnderlineGeometry(r.X, r.Y, r.W, r.H); ok {
				p.Fill(ui.Rect{X: ux, Y: uy, W: uw, H: uh}, mark, ur)
			}
		}
		if res.PaintOLEDFocus {
			ring := paintutil.PainterColor(p, tok, tok.Focus.Ring)
			e := res.OLEDFocusExpand
			bounds := ui.Rect{X: r.X - e, Y: r.Y - e, W: r.W + 2*e, H: r.H + 2*e}
			if kernelbase.IsFinite32(bounds.X) && kernelbase.IsFinite32(bounds.Y) && kernelbase.PosFinite32(bounds.W) && kernelbase.PosFinite32(bounds.H) {
				p.Border(bounds, ring, res.OLEDFocusWidth, res.OLEDFocusRadius)
			}
		} else if tok.Traits.StrokeElevation && !dis && elem.Valid() && ui.Untrack(elem.FocusVisible) {
			tok.PaintFocusRing(p, r, tok.Radius.Control, false)
		}
	})
}

func blackToolbarActionAttr(tok *theme.Tokens, open, hovered, pressed, disabled bool) s.Attr {
	edge := s.Transparent
	if !disabled && (open || hovered || pressed) {
		edge = tok.Border.Strong
	}
	ov := s.Of(s.Background(tok.Surface.Canvas), s.BorderColor(edge))
	return s.Of(
		s.Background(tok.Surface.Canvas),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(edge),
		s.Hover(ov),
		s.Pressed(ov),
		s.Disabled(ov),
	)
}
