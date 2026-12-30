package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultDialogWidth   float32 = 720
	defaultDialogHeight  float32 = 520
	defaultBrowserHeight float32 = 496
	placesRailWidth      float32 = 192
	narrowBreakpoint     float32 = 560
	entryRowHeight       float32 = 34
	compactRowHeight     float32 = 32
	entryRowGap          float32 = 2
	defaultMaxSuggest            = 7
	popoverMinWidth      float32 = 340
	popoverMaxHeight     float32 = 360
)

func (h *binding) control(frame ui.Element) {
	tokens := h.gate.tokens
	frame.Style(s.Dynamic(func() s.Attr {
		v := h.view.Get()
		tok := tokens.Get()
		edge, bg := tok.Border.Control, themerecipe.EditableTriggerSurface(tok, tok.Surface.Base)
		if v.readOnly {
			bg = s.Transparent
		}
		switch {
		case v.disabled:
			edge = tok.Disabled.Border
			bg = tok.Disabled.Surface
		case v.invalid:
			edge = tok.Status.Danger.Mark
		case v.pathMissing():
			edge = tok.Status.Warning.Border
		case v.creationHint():
			edge = tok.Status.Info.Border
		}
		return s.Of(tok.ControlStyle(), s.BorderColor(edge), s.Background(tok.RestingSurface(bg)))
	}))
	overlay.ApplySearchRowFocus(frame, 0)
}

func styleSelectableRow(h *binding, row ui.Element, active, pressed, disabled ui.Reader[bool]) {
	tokens := h.gate.tokens
	row.Style(
		paintutil.ControlRadius(tokens),
		s.BorderWidth(theme.BorderWidthBase),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			if disabled.Get() {
				return themerecipe.SelectableRowAttr(tok, false, false, true)
			}
			return themerecipe.SelectableRowAttr(tok, active.Get(), pressed.Get(), false)
		}),
	)

	rtl := ui.NewMemo(func() bool { return h.gate.dir.Get() == ui.RightToLeft })
	type rowPaintSnap struct {
		on, dis, rtl bool
		stamp        uint64
	}
	paintutil.RepaintOn(func() any {
		return rowPaintSnap{
			on:    active.Get(),
			dis:   disabled.Get(),
			rtl:   rtl.Get(),
			stamp: paintutil.TokenStamp(tokens.Get()),
		}
	}, row)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || disabled.Peek() || !active.Peek() {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		mark := themerecipe.SelectionMark(tok, true, 3, 5, 3, 1.5)
		if mark.Width <= 0 {
			return
		}
		paintutil.PaintSelectionMark(p, r, tok, rtl.Peek(), paintutil.SelectionMark{
			InsetX: mark.InsetX,
			InsetY: mark.InsetY,
			Width:  mark.Width,
			Radius: mark.Radius,
			Color:  mark.Color,
		})
	})
}

func forwardChevron(dir ui.Direction) *ui.SVG {
	if dir == ui.RightToLeft {
		return icons.ChevronLeft()
	}
	return icons.ChevronRight()
}
