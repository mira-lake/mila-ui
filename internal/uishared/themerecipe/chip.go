package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Chip returns the resting face of a compact neutral item. Apply state
// colors after it to retain the same geometry and elevation.
func Chip(tok *theme.Tokens) s.Attr {
	return s.Of(
		s.Background(tok.Surface.Raised),
		s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle),
		s.Radius(tok.Radius.Small), tok.Shadow.Subtle.Attr(),
	)
}
