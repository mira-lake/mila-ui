package theme_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEditorBackdropContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{"", theme.AppearanceLight, theme.AppearanceDark} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		for _, bg := range []s.Color{s.Hex("#ffffff"), s.Hex("#000000")} {
			app.Editor.Background = bg
			app.Editor.Added, app.Editor.Modified, app.Editor.Deleted = bg, bg, bg
			for _, d := range []theme.DiffTokens{theme.DiffTokensFor(app.Theme.Background, mode, app.Editor), app.TokensPtr().Diff} {
				checkInk(t, "added", d.AddedText, theme.Composite(d.AddedSurface, bg), 4.5)
				checkInk(t, "deleted", d.DeletedText, theme.Composite(d.DeletedSurface, bg), 4.5)
				checkInk(t, "modified", d.ModifiedText, theme.Composite(d.ModifiedSurface, bg), 4.5)
			}
		}
	}
}

func checkTrackAndSeries(t *testing.T, tok *theme.Tokens, bg s.Color) {
	t.Helper()
	if ratio := theme.ContrastRatio(tok.Selection.Track, bg); ratio < theme.ContrastNonText {
		t.Errorf("%s Selection.Track %s on %s = %.4f", tok.Preset, theme.FormatHex(tok.Selection.Track), theme.FormatHex(bg), ratio)
	}
	for i, ink := range tok.Chart.Series {
		if ratio := theme.ContrastRatio(ink, bg); ratio < theme.ContrastNonText {
			t.Errorf("%s Chart.Series[%d] %s on %s = %.4f", tok.Preset, i, theme.FormatHex(ink), theme.FormatHex(bg), ratio)
		}
	}
}

func TestHostTrackAndSeriesContrast(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	app.Theme.Surface = s.Hex("#484848")
	checkTrackAndSeries(t, app.TokensPtr(), app.Theme.Surface)
}

func TestHostSurfaceContrast(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	bg := s.Hex("#404040")
	app.Theme.Surface, app.Theme.Background, app.Theme.Focus = bg, bg, bg
	tok := app.TokensPtr()
	for role, ink := range map[string]s.Color{"focus": tok.Focus.Ring, "control": tok.Border.Control, "primary": tok.Action.PrimaryBorder, "hover": tok.Action.PrimaryBorderHover, "pressed": tok.Action.PrimaryBorderPressed, "progress": tok.Progress.Complete, "info": tok.Status.Info.Mark} {
		if ratio := theme.ContrastRatio(ink, bg); ratio < 3 {
			t.Errorf("%s contrast %.3f", role, ratio)
		}
	}
	for _, tone := range []theme.Tone{tok.Status.Danger, tok.Status.Info, tok.Accent.Brand} {
		checkInk(t, "status text", tone.Text, theme.Composite(tone.SurfacePressed, bg), 4.5)
	}
}

func TestOverlayInkContrast(t *testing.T) {
	tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent, Accent: s.Hex("#2867a8")}, false)
	bg := theme.Composite(tok.Surface.Overlay, s.Hex("#ffffff"))
	checkInk(t, "focus", tok.Focus.Ring, bg, 3)
	checkInk(t, "link", tok.Action.InlineText, bg, 4.5)
}

func TestIconWellContrastOverContent(t *testing.T) {
	tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent}, false)
	bg := theme.Composite(tok.Surface.Overlay, s.Hex("#000000"))
	seed := s.Hex("#808080")
	checkInk(t, "icon well", tok.IconWellText(seed), theme.Composite(seed.Alpha(.1), bg), 4.5)
}

func TestTintedStates(t *testing.T) {
	black := theme.Resolve(theme.AppearanceBlack, false)
	if black.TintTone(black.Status.Neutral, theme.TintAmount(.4)) != black.Status.Neutral {
		t.Error("identical endpoints changed")
	}
	tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent}, false)
	bg := theme.Composite(tok.Surface.Overlay, s.Hex("#ffffff"))
	tone := tok.TintTone(tok.Status.Danger, theme.TintAmount(.99))
	checkInk(t, "tint", tone.Text, theme.Composite(tone.SurfacePressed, bg), 4.5)
}

func TestRowSupportingInk(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		tok := theme.Resolve(mode, false)
		for _, selected := range []bool{false, true} {
			for _, pressed := range []bool{false, true} {
				row := tok.Recipes.SelectableRow(selected, true, pressed, false, false)
				checkInk(t, "row", row.MutedInk, theme.Composite(row.Fill, tok.Surface.Canvas), 4.5)
			}
		}
	}
}

func TestTransparentLayerAndToneSeed(t *testing.T) {
	wide := s.Oklch(.75, .35, 145)
	if theme.Composite(s.Transparent, wide) != wide {
		t.Error("transparent layer lost native color")
	}
	tok := theme.Resolve(theme.AppearanceLight, false)
	if tok.ToneFromSeed(wide) == tok.ToneFromSeed(s.RGB(wide.R, wide.G, wide.B)) {
		t.Error("seed lost native color")
	}
	copy := *tok
	copy.Mode = ""
	if copy.ToneFromSeed(wide) != tok.ToneFromSeed(wide) {
		t.Error("empty mode must use light polarity")
	}
}

func TestGlassContrastAcrossPalettes(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.Mode == theme.AppearanceBlack {
			continue
		}
		opts.PanelMaterial = theme.PanelTranslucent
		tok := theme.ResolveOptions(opts, false)
		for _, host := range []s.Color{s.Hex("#000000"), s.Hex("#ffffff")} {
			overlay := theme.Composite(tok.Surface.Overlay, host)
			checkTrackAndSeries(t, tok, overlay)
			for _, role := range tok.Catalog() {
				face := overlay
				switch role.Name {
				case "Diff.AddedText":
					face = theme.Composite(tok.Diff.AddedSurface, overlay)
				case "Diff.DeletedText":
					face = theme.Composite(tok.Diff.DeletedSurface, overlay)
				case "Diff.ModifiedText":
					face = theme.Composite(tok.Diff.ModifiedSurface, overlay)
				case "Action.InlineText", "Action.InlineHover", "Progress.Active", "Progress.ActiveDim", "Progress.Complete":
				default:
					if (role.Group != theme.GroupAccent && role.Group != theme.GroupStatus) || !strings.HasSuffix(role.Name, ".Mark") {
						continue
					}
				}
				ratio := theme.ContrastRatio(role.Color, face)
				if ratio < role.Contrast.MinRatio() {
					t.Errorf("%s %s %s on %s = %.4f", comboName(opts), role.Name, theme.FormatHex(role.Color), theme.FormatHex(face), ratio)
				}
			}
		}
	}
}
