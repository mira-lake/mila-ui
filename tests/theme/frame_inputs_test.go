package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFrameInputsInvalidateCaches(t *testing.T) {
	base := theme.Resolve(theme.AppearanceDark, false)
	for _, tc := range []struct {
		name string
		edit func(*theme.Tokens)
	}{
		{"high contrast", func(tok *theme.Tokens) { tok.HighContrast = true }},
		{"strong borders", func(tok *theme.Tokens) { tok.Traits.StrongBorders = true }},
		{"flat rest", func(tok *theme.Tokens) { tok.Traits.FlatRestingSurfaces = true }},
		{"stroke elevation", func(tok *theme.Tokens) { tok.Traits.StrokeElevation = true }},
		{"suppress shadows", func(tok *theme.Tokens) { tok.Traits.SuppressShadows = true }},
		{"opaque", func(tok *theme.Tokens) { tok.Traits.OpaqueFloating = true }},
		{"halo", func(tok *theme.Tokens) { tok.Traits.FocusHalo = !tok.Traits.FocusHalo }},
		{"transparency", func(tok *theme.Tokens) { tok.ReduceTransparency = true }},
		{"card", func(tok *theme.Tokens) { tok.Surface.Card = s.Palette.Surface }},
		{"hover", func(tok *theme.Tokens) { tok.Border.FrameHover = s.Palette.Surface }},
		{"focus", func(tok *theme.Tokens) { tok.Border.FrameFocus = s.Palette.Surface }},
		{"shadow", func(tok *theme.Tokens) { tok.Shadow.Card.Blur++ }},
		{"symbolic", func(tok *theme.Tokens) { tok.Focus.Ring = s.Palette.Surface }},
		{"adaptive", func(tok *theme.Tokens) { tok.Focus.Ring = s.LightDark(tok.Text.Primary, tok.Surface.Card) }},
		{"wide", func(tok *theme.Tokens) { tok.Focus.Ring = s.P3(1, 0, 0) }},
	} {
		tok := *base
		tc.edit(&tok)
		if tok.Recipes.ValidFor(&tok) {
			t.Errorf("%s mutation reused cached identity", tc.name)
		}
	}
}

// Both colors encode opaque black in RGBA. Only the latter follows the
// painter's palette, so replacing one with the other invalidates the bundle.
func TestFrameInputsInvalidateCachesForSymbolicBlack(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceBlack, false)
	if tok.Surface.Canvas != s.RGB(0, 0, 0) {
		t.Fatal("expected a black canvas")
	}
	tok.Surface.Canvas = s.Palette.Text
	if tok.Recipes.ValidFor(&tok) {
		t.Error("symbolic canvas reused a literal fill")
	}
}

func TestFrameRecipesAcrossThemeSwitch(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	oled := theme.Resolve(theme.AppearanceBlack, false)
	if allocs := testing.AllocsPerRun(100, func() {
		if !light.Recipes.ValidFor(light) || light.Recipes.ValidFor(dark) || dark.Recipes.ValidFor(oled) || oled.Recipes.ValidFor(light) {
			t.Fatal("frame recipes retained across different appearances")
		}
	}); allocs != 0 {
		t.Fatalf("validating frame recipes allocated %g times", allocs)
	}
	swapped := *light
	swapped.Recipes = oled.Recipes
	checkFrame(t, &swapped)
}
