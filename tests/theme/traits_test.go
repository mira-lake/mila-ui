package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var recipeReceivers = []struct {
	name string
	read func(*theme.Appearance) [11]ui.Color
}{
	{"value", func(app *theme.Appearance) [11]ui.Color {
		checkFill, checkInk := app.Tokens().CheckFill()
		ring, halo := app.Tokens().PaintedFocusColors(false)
		invRing, invHalo := app.Tokens().PaintedFocusColors(true)
		return [11]ui.Color{
			app.Tokens().RestingSurface(ui.Transparent), app.Tokens().PanelBorder(),
			app.Tokens().InsetBorder(), app.Tokens().ControlInsetBorder(),
			app.Tokens().SelectionOutline(), checkFill, checkInk,
			ring, halo, invRing, invHalo,
		}
	}},
	{"pointer", func(app *theme.Appearance) [11]ui.Color {
		checkFill, checkInk := app.TokensPtr().CheckFill()
		ring, halo := app.TokensPtr().PaintedFocusColors(false)
		invRing, invHalo := app.TokensPtr().PaintedFocusColors(true)
		return [11]ui.Color{
			app.TokensPtr().RestingSurface(ui.Transparent), app.TokensPtr().PanelBorder(),
			app.TokensPtr().InsetBorder(), app.TokensPtr().ControlInsetBorder(),
			app.TokensPtr().SelectionOutline(), checkFill, checkInk,
			ring, halo, invRing, invHalo,
		}
	}},
}

func TestRecipeReceivers(t *testing.T) {
	for _, tcMode := range []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"black", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{"light-hc", theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}},
	} {
		t.Run(tcMode.name, func(t *testing.T) {
			app := theme.NewAppearance(tcMode.opts)
			tok := app.Tokens()
			want := [11]ui.Color{
				tok.Surface.Canvas, tok.OLEDFrameBorder(theme.OLEDFrameRest),
				tok.Border.Base, tok.Border.Control, tok.Selection.Border,
				tok.Text.Primary, tok.Surface.Canvas,
				tok.Focus.Ring, ui.Color{}, tok.Focus.InvalidRing, ui.Color{},
			}
			if tcMode.opts.Mode != theme.AppearanceBlack {
				want = [11]ui.Color{
					ui.Transparent, tok.Border.Base,
					tok.Border.Base, tok.Border.Control, tok.Selection.Border,
					tok.Action.Primary, tok.Action.OnPrimary,
					tok.Focus.Ring, tok.Focus.Halo, tok.Focus.InvalidRing, tok.Focus.InvalidHalo,
				}
			}
			for _, tc := range recipeReceivers {
				t.Run(tc.name, func(t *testing.T) {
					var got [11]ui.Color
					allocs := testing.AllocsPerRun(100, func() { got = tc.read(app) })
					if got != want || allocs != 0 {
						t.Errorf("got %v, %g allocations per run, want %v, zero allocations", got, allocs, want)
					}
				})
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
				inset, controlInset, rest, outline := tok.Border.Subtle, tok.Border.Subtle, fill, ui.Transparent
				if want.StrongBorders {
					inset, controlInset, outline = tok.Border.Base, tok.Border.Control, tok.Selection.Border
				}
				panel := inset
				checkFill, checkInk := tok.Action.Primary, tok.Action.OnPrimary
				focusHalo, invalidHalo := tok.Focus.Halo, tok.Focus.InvalidHalo
				if black {
					panel, rest = tok.OLEDFrameBorder(theme.OLEDFrameRest), tok.Surface.Canvas
					checkFill, checkInk = tok.Text.Primary, tok.Surface.Canvas
					focusHalo, invalidHalo = ui.Color{}, ui.Color{}
				}
				if n := testing.AllocsPerRun(20, func() {
					gotCheckFill, gotCheckInk := tok.CheckFill()
					gotRing, gotHalo := tok.PaintedFocusColors(false)
					gotInvRing, gotInvHalo := tok.PaintedFocusColors(true)
					if tok.PanelBorder() != panel || tok.InsetBorder() != inset ||
						tok.ControlInsetBorder() != controlInset || tok.RestingSurface(fill) != rest ||
						tok.SelectionOutline() != outline || gotCheckFill != checkFill || gotCheckInk != checkInk ||
						gotRing != tok.Focus.Ring || gotHalo != focusHalo ||
						gotInvRing != tok.Focus.InvalidRing || gotInvHalo != invalidHalo {
						t.Fatal("wrong panel, inset, control inset, resting face, check fill, focus colors, or selected outline")
					}
				}); n != 0 {
					t.Fatalf("color recipes allocated %g times", n)
				}
			}
		})
	}
}

func TestRecipesHonorManualTokensAndEditedCopies(t *testing.T) {
	ring, halo := ui.RGB(20, 120, 240), ui.RGBA(20, 120, 240, .4)
	invRing, invHalo := ui.RGB(220, 40, 40), ui.RGBA(220, 40, 40, .4)
	tok := theme.Tokens{
		Mode:    theme.AppearanceBlack,
		Surface: theme.SurfaceTokens{Canvas: ui.RGB(0, 0, 0)},
		Text:    theme.TextTokens{Primary: ui.RGB(255, 255, 255)},
		Action:  theme.ActionTokens{Primary: ui.RGB(10, 90, 210), OnPrimary: ui.RGB(250, 250, 250)},
		Border:  theme.BorderTokens{Subtle: ui.RGB(28, 28, 28), Control: ui.RGB(107, 107, 107)},
		Focus:   theme.FocusTokens{Ring: ring, Halo: halo, InvalidRing: invRing, InvalidHalo: invHalo},
	}
	if tok.InteractiveSurface(false, false, false) != tok.Surface.Canvas {
		t.Fatal("hand-built black tokens lost their resting surface")
	}
	if fill, ink := tok.CheckFill(); fill != tok.Text.Primary || ink != tok.Surface.Canvas {
		t.Fatal("hand-built black tokens lost their check fill pair")
	}
	if tok.ControlInsetBorder() != tok.Border.Control {
		t.Fatal("hand-built black tokens lost their control inset border")
	}
	if r, h := tok.PaintedFocusColors(false); r != ring || h != (ui.Color{}) {
		t.Fatalf("hand-built black tokens kept focus halo: got (%v, %v)", r, h)
	}
	if r, h := tok.PaintedFocusColors(true); r != invRing || h != (ui.Color{}) {
		t.Fatalf("hand-built black tokens kept invalid focus halo: got (%v, %v)", r, h)
	}

	manualFocus := theme.Tokens{
		Focus: theme.FocusTokens{Ring: ring, Halo: halo, InvalidRing: invRing, InvalidHalo: invHalo},
	}
	if r, h := manualFocus.PaintedFocusColors(false); r != ring || h != halo {
		t.Fatalf("hand-built focus tokens lost halo: got (%v, %v)", r, h)
	}
	if r, h := manualFocus.PaintedFocusColors(true); r != invRing || h != invHalo {
		t.Fatalf("hand-built focus tokens lost invalid halo: got (%v, %v)", r, h)
	}
	manualFocus.Traits = theme.AppearanceTraits{StrokeElevation: true}
	if r, h := manualFocus.PaintedFocusColors(false); r != ring || h != (ui.Color{}) {
		t.Fatalf("explicit StrokeElevation trait kept focus halo: got (%v, %v)", r, h)
	}
	if r, h := manualFocus.PaintedFocusColors(true); r != invRing || h != (ui.Color{}) {
		t.Fatalf("explicit StrokeElevation trait kept invalid focus halo: got (%v, %v)", r, h)
	}

	tok = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	tok.Focus.Halo, tok.Focus.InvalidHalo = halo, invHalo
	tok.Mode = theme.AppearanceLight
	if tok.InteractiveSurface(false, false, false) != ui.Transparent {
		t.Fatal("edited mode used stale flat-surface traits")
	}
	if fill, ink := tok.CheckFill(); fill != tok.Action.Primary || ink != tok.Action.OnPrimary {
		t.Fatal("edited mode used stale check fill traits")
	}
	if tok.ControlInsetBorder() != tok.Border.Subtle {
		t.Fatal("edited mode used stale control inset border traits")
	}
	if _, h := tok.PaintedFocusColors(false); h != halo {
		t.Fatal("edited mode used stale stroke-elevation focus halo traits")
	}
	tok.HighContrast = true
	if tok.InsetBorder() != tok.Border.Base || tok.ControlInsetBorder() != tok.Border.Control {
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
