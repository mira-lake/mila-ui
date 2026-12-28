package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReaderScopeFrame returns the stroked card frame for an annotation reader
// scope on stroke-elevated appearances, or an empty attribute otherwise.
func ReaderScopeFrame(tok *theme.Tokens) s.Attr {
	if tok == nil || !tok.Traits.StrokeElevation {
		return s.Attr{}
	}
	return s.Of(
		s.Padding(14),
		s.Radius(tok.Radius.Card),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(tok.Border.Hairline),
	)
}

// ReviewCardStyle returns the surface, radius, border, and compensated padding
// attributes for an annotation review card.
func ReviewCardStyle(tok *theme.Tokens, selected, rtl bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	bg := s.Transparent
	borderColor := tok.Border.Base
	bw := s.BorderWidth(1)
	pad := s.Padding(12)
	if selected {
		bg = tok.Selection.Surface
		borderColor = tok.Selection.Border
		if tok.Traits.StrokeElevation {
			borderColor = tok.Focus.Ring
			// Compensate the +2 DIP leading accent stroke so text stays aligned.
			if rtl {
				bw = s.BorderWidth(1, 3, 1, 1)
				pad = s.Padding(12, 10, 12, 12)
			} else {
				bw = s.BorderWidth(1, 1, 1, 3)
				pad = s.Padding(12, 12, 12, 10)
			}
		}
	}
	return s.Of(
		pad,
		s.Radius(tok.Radius.Card),
		bw,
		s.BorderColor(borderColor),
		s.Background(bg),
	)
}
