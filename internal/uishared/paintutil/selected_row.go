package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SelectedRow caches the selected style for a mounted control or list.
type SelectedRow struct {
	base                s.Attr
	ring, text, surface s.Color
	style               s.Attr
}

// Style adds an inset focus edge and restores the idle surface when disabled.
func (r *SelectedRow) Style(tok *theme.Tokens) s.Attr {
	base := tok.Recipes.ButtonQuietSelected
	ring, text, surface := tok.Focus.Ring, tok.Disabled.Text, tok.RestingSurface(s.Transparent)
	if r.base != base || r.ring != ring || r.text != text || r.surface != surface {
		r.base, r.ring, r.text, r.surface = base, ring, text, surface
		r.style = s.Of(base, s.FocusVisible(s.BorderColor(ring)),
			s.Disabled(s.Background(surface), s.BorderColor(s.Transparent), s.TextColor(text), s.Scale(1)))
	}
	return r.style
}
