package filter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	filterControlHeight float32 = 28
	filterRowHeight     float32 = 30
	filterPopoverPad    float32 = 6
)

// styleFilterRow styles a filter menu row reactively while leaving input
// ownership with the native menu or list host.
func styleFilterRow(
	row ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readSelected func() bool,
	readHighlighted func() bool,
	readDisabled func() bool,
	useNativeFocusHighlight bool,
) {
	row.Group().Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		selected := readSelected()
		disabled := readDisabled()
		highlighted := readHighlighted != nil && readHighlighted() && !disabled
		rest := tok.MenuRowSurface(selected, highlighted, false)
		hover := tok.MenuRowSurface(selected, true, false)
		pressed := tok.MenuRowSurface(selected, true, true)
		ink := tok.Text.Primary
		if disabled {
			ink = tok.Disabled.Text
		}
		attrs := []s.Attr{
			s.Radius(tok.Radius.Control),
			s.Background(rest),
			s.TextColor(ink),
		}
		if !disabled {
			if useNativeFocusHighlight {
				attrs = append(attrs, s.Hover(s.Background(hover)))
				// Native focus overrides pressed styles. Use the base fill for
				// focus when the floating row has distinct pointer feedback.
				if hover == tok.InteractiveSurface(selected, true, false) {
					attrs = append(attrs, s.Focused(s.Background(hover)))
				} else if row.Focused() {
					attrs = append(attrs, s.Background(hover))
				}
			}
			attrs = append(attrs, s.Pressed(s.Background(pressed)))
		}
		return s.Of(attrs...)
	}))

	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink, draw := tok.HighlightOutline()
		if !draw || p.Disabled() {
			return
		}
		hi := false
		if useNativeFocusHighlight {
			hi = ui.Untrack(row.Focused)
		} else if readHighlighted != nil {
			hi = ui.Untrack(readHighlighted)
		}
		if !hi {
			return
		}
		ring := paintutil.Color(p.Theme(), ink)
		p.Border(r, ring, theme.BorderWidthBase, tok.Radius.Control)
	})
}
