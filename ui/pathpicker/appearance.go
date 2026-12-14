package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
		edge, bg := tok.Border.Control, tok.Surface.Base
		if v.readOnly {
			bg = s.Transparent
		}
		switch {
		case v.disabled:
			edge = tok.Disabled.Border
			bg = tok.Disabled.Surface
		case v.invalid:
			edge = tok.Status.Danger.Mark
		case v.sess.target.NotFound:
			edge = tok.Status.Warning.Border
		case v.sess.target.WillCreate:
			edge = tok.Status.Info.Border
		case v.high:
			edge = tok.Border.Strong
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
				return s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent))
			}
			on, down := active.Get(), pressed.Get()
			if tok.Traits.StrokeElevation {
				edge, hoverEdge := s.Transparent, tok.Border.Strong
				if on {
					edge, hoverEdge = tok.Selection.Border, tok.Selection.Border
				}
				if down {
					edge, hoverEdge = tok.Text.Primary, tok.Text.Primary
				}
				return s.Of(
					s.Background(tok.Surface.Canvas),
					s.BorderColor(edge),
					s.Hover(s.BorderColor(hoverEdge)),
				)
			}
			return s.Of(
				tok.InteractiveStyle(on, false, down),
				s.Hover(tok.InteractiveStyle(on, true, down)),
			)
		}),
	)

	rtl := ui.NewMemo(func() bool { return h.c.Direction() == ui.RightToLeft })
	var (
		lastOn, lastDis, lastRTL bool
		lastStamp                uint64
		rev                      uint64
		ready                    bool
	)
	readers.WatchUint64(func() uint64 {
		on, dis, r := active.Get(), disabled.Get(), rtl.Get()
		ts := paintutil.TokenStamp(tokens.Get())
		if !ready || on != lastOn || dis != lastDis || r != lastRTL || ts != lastStamp {
			lastOn, lastDis, lastRTL, lastStamp = on, dis, r, ts
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !ready {
			ready = true
			return
		}
		if row.Valid() {
			row.Repaint()
		}
	})
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || disabled.Peek() || !active.Peek() {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		if !tok.Traits.StrokeElevation {
			return
		}
		paintutil.PaintSelectionMark(p, r, tok, rtl.Peek(), paintutil.SelectionMark{
			InsetX: 3,
			InsetY: 5,
			Width:  3,
			Radius: 1.5,
			Color:  tok.Selection.Mark,
		})
	})
}

func forwardChevron(dir ui.Direction) *ui.SVG {
	if dir == ui.RightToLeft {
		return icons.ChevronLeft()
	}
	return icons.ChevronRight()
}
