package themerecipe_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIconSheenWithoutTokens(t *testing.T) {
	if a, b := themerecipe.IconSheen(nil); a != (s.Color{}) || b != (s.Color{}) {
		t.Error("missing tokens produced ink")
	}
}

func TestIconSheenInks(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Text.Secondary = s.Palette.Accent
	tok.Surface.Raised = s.P3(1, 0, 0)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, ""} {
		tok.Mode = mode
		base, hi := tok.Text.Muted, tok.Text.Primary
		if mode == theme.AppearanceLight {
			base, hi = tok.Text.Secondary, tok.Surface.Raised
		}
		if a, b := themerecipe.IconSheen(&tok); a != base || b != hi {
			t.Errorf("wrong resting inks in %q", mode)
		}

	}
}

func TestSymbolicSwatchScope(t *testing.T) {
	native := ui.DarkTheme()
	native.Accent = s.RGB(17, 36, 150)
	for _, preview := range []*theme.Tokens{nil, theme.Resolve(theme.AppearanceBlack, false), theme.Resolve(theme.AppearanceDark, true)} {
		opts := theme.AppearanceOptions{Mode: theme.AppearanceLight, Accent: s.Palette.Accent, HighContrast: preview == nil || !preview.HighContrast}
		for _, outer := range []*ui.Theme{nil, native} {
			want := opts
			if preview != nil {
				want.HighContrast = preview.HighContrast
			}
			source := outer
			if source == nil {
				source = theme.Resolve(opts.Mode, want.HighContrast).Native
			}
			want.Accent = source.Resolve(opts.Accent)
			expected := theme.ResolveOptions(want, false)
			if got := themerecipe.SymbolicSwatch(opts, preview, outer); !got.EqualValues(*expected) {
				t.Fatalf("swatch mismatch for preview=%t override=%t", preview != nil, outer != nil)
			}
			if n := testing.AllocsPerRun(100, func() { _ = themerecipe.SymbolicSwatch(opts, preview, outer) }); n != 0 {
				t.Errorf("cached swatch allocs = %g", n)
			}
		}
	}
}
