// Package themerecipe derives shared paint values from resolved theme tokens.
package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// IconSheen returns the resting and highlight inks before painter resolution.
func IconSheen(tok *theme.Tokens) (base, highlight s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	if tok.Mode == theme.AppearanceLight {
		return tok.Text.Secondary, tok.Surface.Raised
	}
	return tok.Text.Muted, tok.Text.Primary
}

// SymbolicSwatch resolves a preview accent against the outer painter while
// preserving the candidate scope's effective contrast preference.
func SymbolicSwatch(opts theme.AppearanceOptions, preview *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if preview != nil {
		opts.HighContrast = preview.HighContrast
	}
	if native == nil {
		native = theme.Resolve(opts.Mode, opts.HighContrast).Native
	}
	opts.Accent = native.Resolve(opts.Accent)
	return theme.ResolveOptions(opts, false)
}
