package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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

func filterCounter(readValue func() string, readDisabled func() bool, tokens ui.Reader[*theme.Tokens], secondary ui.Reader[s.Color]) {
	ui.Text(readValue).Style(
		s.FontWeight(s.Regular),
		s.FontFeatures("tnum"),
		s.MaxLines(1),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			ink := tok.Text.Muted
			if secondary != nil {
				ink = secondary.Get()
			} else if readDisabled() {
				ink = tok.Disabled.Text
			}
			return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(ink))
		}),
	).AccessHidden(true)
}

func buildFilterInput(elem ui.Element, selected, open, hovered, pressed, disabled bool) toolbarcore.FilterFaceInput {
	return toolbarcore.FilterFaceInput{
		Disabled:     disabled,
		Selected:     selected,
		Open:         open,
		Hovered:      hovered,
		Pressed:      pressed,
		Focused:      elem.Valid() && elem.Focused(),
		FocusVisible: elem.Valid() && elem.FocusVisible(),
	}
}

func filterStyleAttr(tok *theme.Tokens, elem ui.Element, selected, open, hovered, pressed, disabled bool) s.Attr {
	return themerecipe.ToolbarFilterAttr(tok, buildFilterInput(elem, selected, open, hovered, pressed, disabled))
}

func configureFilterFocusRing(tok *theme.Tokens, elem ui.Element) {
	if !elem.Valid() {
		return
	}
	ring := themerecipe.FilterFocus(tok)
	elem.FocusRingColor(tok.Focus.Ring).FocusRingOffset(ring.Offset).FocusRing(ring.NativeRing)
}

func attachFilterPainters(
	elem ui.Element,
	isFilter ui.Reader[bool],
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
		active := isFilter.Get()
		_ = tokens.Get()
		if active {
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

	readInput := func(dis bool) toolbarcore.FilterFaceInput {
		return readers.UntrackValue(func() toolbarcore.FilterFaceInput {
			return buildFilterInput(elem, readToggled(), readOpen(), readHovered(), readPressed(), dis)
		})
	}
	elem.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isFilter.Peek() {
			return
		}
		tok := tokens.Peek()
		dis := p.Disabled() || ui.Untrack(readDisabled)
		wash, draw := themerecipe.ToolbarFilterWash(tok, readInput(dis))
		if !draw {
			return
		}
		p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 4, W: max(float32(0), r.W-2), H: max(float32(0), r.H-8)}, paintutil.PainterColor(p, tok, wash), tok.Radius.Control)
	})

	elem.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !isFilter.Peek() {
			return
		}
		tok := tokens.Peek()
		dis := p.Disabled() || ui.Untrack(readDisabled)
		underline, ring := themerecipe.ToolbarFilterOverlay(tok, readInput(dis), r.X, r.Y, r.W, r.H)
		if underline.W > 0 {
			p.Fill(ui.Rect{X: underline.X, Y: underline.Y, W: underline.W, H: underline.H}, paintutil.PainterColor(p, tok, underline.Color), underline.Radius)
		}
		if ring.Width > 0 {
			if ring.Halo.A > 0 {
				p.Border(ui.Rect{X: ring.X - 2, Y: ring.Y - 2, W: ring.W + 4, H: ring.H + 4}, paintutil.PainterColor(p, tok, ring.Halo), 2, ring.Radius+2)
			}
			p.Border(ui.Rect{X: ring.X, Y: ring.Y, W: ring.W, H: ring.H}, paintutil.PainterColor(p, tok, ring.Ring), ring.Width, ring.Radius)
		}
	})
}
