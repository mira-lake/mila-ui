package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SelectedRow caches the selected style for a mounted control or list.
type SelectedRow struct {
	base, quiet s.Attr
	style       s.Attr
}

// Style adds an inset focus edge and restores the idle surface when disabled.
func (r *SelectedRow) Style(tok *theme.Tokens) s.Attr {
	// Both recipes are compiled together. QuietInteractive carries the
	// focus and disabled layers, including the flat resting surface.
	base, quiet := tok.Recipes.ButtonQuietSelected, tok.Recipes.QuietInteractive
	if r.base != base || r.quiet != quiet {
		r.base, r.quiet = base, quiet
		r.style = s.Of(base,
			s.FocusVisible(s.BorderColor(tok.Focus.Ring)),
			s.Disabled(s.Background(tok.RestingSurface(s.Transparent)), s.BorderColor(s.Transparent), s.TextColor(tok.Disabled.Text), s.Scale(1)))
	}
	return r.style
}
