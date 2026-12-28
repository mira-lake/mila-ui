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
	} {
		tok := *base
		tc.edit(&tok)
		if tok.Recipes.ValidFor(&tok) {
			t.Errorf("%s mutation reused cached identity", tc.name)
		}
	}
}

// The stored RGBA bytes match exactly. Only the painter's interpretation
// of the color changes, so a byte-only stamp would reuse the old bundle.
func TestFrameInputsInvalidateCachesForEqualRGBA(t *testing.T) {
	black := s.RGB(0, 0, 0)
	wide := s.P3(1, 0, 0)
	for _, tc := range []struct {
		name          string
		before, after s.Color
		differs       func(s.Color, s.Color) bool
	}{
		{"symbolic", black, s.Palette.Text, func(a, b s.Color) bool { return a.Token() != b.Token() }},
		{"adaptive", black, s.LightDark(black, s.Palette.Surface), func(a, b s.Color) bool {
			_, _, x := a.Pair()
			_, _, y := b.Pair()
			return x != y
		}},
		{"wide", wide.SRGB(), wide, func(a, b s.Color) bool {
			_, _, _, x := a.Wide()
			_, _, _, y := b.Wide()
			return x != y
		}},
		{"set", black, s.Color{A: 255}, func(a, b s.Color) bool { return a.IsSet() != b.IsSet() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			native := *theme.Resolve(theme.AppearanceDark, false).Native
			native.Focus = tc.before
			tok := theme.TokensFor(&native)
			a, b := tok.Focus.Ring, tc.after
			if a != tc.before || a.R != b.R || a.G != b.G || a.B != b.B || a.A != b.A || !tc.differs(a, b) {
				t.Fatalf("invalid color pair %#v, %#v", a, b)
			}
			if !tok.Recipes.ValidFor(&tok) {
				t.Fatal("fresh recipe invalid")
			}
			tok.Focus.Ring = b
			if tok.Recipes.ValidFor(&tok) {
				t.Error("color metadata change reused cached recipe")
			}
		})
	}
}

func TestFrameStyleNeedsFrameInputs(t *testing.T) {
	var tok theme.Tokens
	tok.Text.Primary = s.Palette.Text
	if tok.FrameStyle(8, false, false) != (s.Attr{}) {
		t.Error("text alone produced a frame")
	}
	tok.Border.FrameHover = s.Palette.Surface
	if tok.FrameStyle(8, true, false) == (s.Attr{}) {
		t.Error("hover border was ignored")
	}
	tok.Border.FrameHover = s.Color{}
	tok.Traits.StrokeElevation = true
	if tok.FrameStyle(8, false, false) == (s.Attr{}) {
		t.Error("stroke elevation was ignored")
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
