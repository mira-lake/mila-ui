package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var recipeReceivers = []struct {
	name string
	read func(*theme.Appearance) [4]ui.Color
}{
	{"value", func(app *theme.Appearance) [4]ui.Color {
		return [4]ui.Color{
			app.Tokens().RestingSurface(ui.Transparent), app.Tokens().PanelBorder(),
			app.Tokens().InsetBorder(), app.Tokens().SelectionOutline(),
		}
	}},
	{"pointer", func(app *theme.Appearance) [4]ui.Color {
		return [4]ui.Color{
			app.TokensPtr().RestingSurface(ui.Transparent), app.TokensPtr().PanelBorder(),
			app.TokensPtr().InsetBorder(), app.TokensPtr().SelectionOutline(),
		}
	}},
}

func TestRecipeReceivers(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	want := [4]ui.Color{tok.Surface.Canvas, tok.OLEDFrameBorder(theme.OLEDFrameRest), tok.Border.Base, tok.Selection.Border}
	for _, tc := range recipeReceivers {
		t.Run(tc.name, func(t *testing.T) {
			var got [4]ui.Color
			allocs := testing.AllocsPerRun(100, func() { got = tc.read(app) })
			if got != want || allocs != 0 {
				t.Errorf("got %v, %g allocations per run, want %v, zero allocations", got, allocs, want)
			}
		})
	}
}

func BenchmarkRecipeReceivers(b *testing.B) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	for _, tc := range recipeReceivers {
		b.Run(tc.name, func(b *testing.B) {
			_ = tc.read(app)
			b.ReportAllocs()
			for b.Loop() {
				_ = tc.read(app)
			}
		})
	}
}

func TestResolvedTraitsAndRecipes(t *testing.T) {
	fill := ui.RGB(127, 24, 83)
	for _, o := range allPresetCombos() {
		t.Run(comboName(o), func(t *testing.T) {
			app := theme.NewAppearance(o)
			black := o.Mode == theme.AppearanceBlack
			want := theme.AppearanceTraits{
				FlatRestingSurfaces: black, StrokeElevation: black, SuppressShadows: black,
				OpaqueFloating: black, StrongBorders: o.HighContrast || black, FocusHalo: o.HighContrast && !black,
			}
			for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(app.Theme)} {
				if tok.Traits != want || theme.TraitsFor(o.Mode, o.HighContrast) != want || (tok.Focus.Halo.A > 0) != want.FocusHalo {
					t.Fatalf("got traits %+v, halo %v, want %+v", tok.Traits, tok.Focus.Halo, want)
				}
				inset, rest, outline := tok.Border.Subtle, fill, ui.Transparent
				if want.StrongBorders {
					inset, outline = tok.Border.Base, tok.Selection.Border
				}
				panel := inset
				if black {
					panel, rest = tok.OLEDFrameBorder(theme.OLEDFrameRest), tok.Surface.Canvas
				}
				if n := testing.AllocsPerRun(20, func() {
					if tok.PanelBorder() != panel || tok.InsetBorder() != inset || tok.RestingSurface(fill) != rest || tok.SelectionOutline() != outline {
						t.Fatal("wrong panel, inset, resting face or selected outline")
					}
				}); n != 0 {
					t.Fatalf("color recipes allocated %g times", n)
				}
			}
		})
	}
}

func TestRecipesHonorManualTokensAndEditedCopies(t *testing.T) {
	tok := theme.Tokens{Mode: theme.AppearanceBlack, Surface: theme.SurfaceTokens{Canvas: ui.RGB(0, 0, 0)}}
	if tok.InteractiveSurface(false, false, false) != tok.Surface.Canvas {
		t.Fatal("hand-built black tokens lost their resting surface")
	}
	tok = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	tok.Mode = theme.AppearanceLight
	if tok.InteractiveSurface(false, false, false) != ui.Transparent {
		t.Fatal("edited mode used stale flat-surface traits")
	}
	tok.HighContrast = true
	if tok.InsetBorder() != tok.Border.Base {
		t.Fatal("edited contrast used stale border traits")
	}
}

func TestNativeGamutSurvivesFitting(t *testing.T) {
	wide := ui.Oklch(.75, .35, 145)
	srgb := ui.RGB(wide.R, wide.G, wide.B)
	if wide == srgb {
		t.Fatal("test needs an out-of-gamut color")
	}
	if theme.Composite(wide, ui.RGB(0, 0, 0)) != wide || theme.ScaleAlpha(wide, .35) != wide.Alpha(.35) {
		t.Fatal("opaque composition or alpha scaling discarded the native gamut")
	}
	// A custom editor ink over white needs a darker mix. Its native color
	// interpolates in a wider gamut than its eight-bit sRGB fallback.
	app := theme.NewAppearance(theme.AppearanceOptions{})
	white := ui.RGB(255, 255, 255)
	app.Editor.Background, app.Editor.Added = white, wide
	got := theme.DiffTokensFor(white, theme.AppearanceLight, app.Editor)
	app.Editor.Added = srgb
	narrow := theme.DiffTokensFor(white, theme.AppearanceLight, app.Editor)
	if got.AddedSurface != wide.Alpha(.11) || got.AddedText == narrow.AddedText || got.AddedText == wide {
		t.Errorf("native wide ink did not survive fitting: got %v, sRGB fit %v", got.AddedText, narrow.AddedText)
	}
}
