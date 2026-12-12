package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	virtualRowThreshold          = 40
	virtualOverscan              = 6
	defaultMaxSuggest            = 7
	popoverMinWidth      float32 = 340
	popoverMaxHeight     float32 = 360
)

func neutralFace(tok theme.Tokens, face s.Color) s.Color {
	return tok.RestingSurface(face)
}

func dividerColor(tok theme.Tokens, highContrast bool) s.Color {
	if tok.Traits.StrongBorders || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Hairline
}

func (h *binding) control(frame ui.Element) {
	frame.Style(s.Dynamic(func() s.Attr {
		v := h.view.Get()
		tok := v.tok
		edge, bg := tok.Border.Control, tok.Surface.Base
		if v.ReadOnly {
			bg = s.Transparent
		}
		switch {
		case v.Disabled:
			edge = tok.Disabled.Border
			bg = tok.Disabled.Surface
		case v.Invalid:
			edge = tok.Status.Danger.Mark
		case v.sess.target.NotFound:
			edge = tok.Status.Warning.Border
		case v.sess.target.WillCreate:
			edge = tok.Status.Info.Border
		case v.high:
			edge = tok.Border.Strong
		}
		return s.Of(tok.ControlStyle(), s.BorderColor(edge), s.Background(neutralFace(*tok, bg)))
	}))
	overlay.ApplySearchRowFocus(frame, 0)
}

func styleSelectableRow(h *binding, row ui.Element, active, pressed func() bool, disabled bool) {
	tok := h.view.Peek().tok
	row.Style(s.Radius(tok.Radius.Control))
	if disabled {
		return
	}
	if tok.Traits.StrokeElevation {
		row.Style(s.Background(tok.Surface.Canvas), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(s.Transparent), s.Hover(s.BorderColor(tok.Border.Strong)), s.When(pressed, s.BorderColor(tok.Text.Primary)))
		row.Children(func() {
			ui.Show(active, func() {
				tok := h.view.Peek().tok
				marker := ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Selection.Border), s.Radius(tok.Radius.Control)).PassThrough(true).AccessHidden(true)
				rtl := ui.Untrack(h.c.Direction) == ui.RightToLeft
				marker.Draw(func(p *ui.Painter, r ui.Rect) {
					nt := p.Theme()
					x := r.X + 3
					if rtl {
						x = r.X + r.W - 6
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 3, H: max(0, r.H-10)}, nt.Resolve(theme.TokensPtrFor(nt).Selection.Mark), 1.5)
				})
			})
		})
		return
	}
	row.Style(s.Dynamic(func() s.Attr {
		tok := h.view.Get().tok
		on, down := active(), pressed()
		return s.Of(tok.InteractiveStyle(on, false, down), s.Hover(tok.InteractiveStyle(on, true, down)))
	}))
}

func forwardChevron(dir ui.Direction) *ui.SVG {
	if dir == ui.RightToLeft {
		return icons.ChevronLeft()
	}
	return icons.ChevronRight()
}
