package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIconWellRestingContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, "", theme.AppearanceDark} {
		native := theme.Theme(mode == theme.AppearanceDark)
		if native.Dark {
			native.Surface = s.Hex("#404040")
		}
		tok := theme.TokensFor(native)
		tok.Mode = mode
		for _, seed := range []s.Color{s.Hex("#909090"), s.Hex("#b0b0b0")} {
			alpha := float32(.10)
			if native.Dark {
				alpha = .16
			}
			for _, base := range []s.Color{tok.Surface.Inset, tok.Surface.Base, tok.Surface.Overlay} {
				bg := theme.Composite(seed.Alpha(alpha), base)
				checkInk(t, "well text", tok.IconWellText(seed), bg, 4.5)
				checkInk(t, "well glyph", tok.IconWellGlyph(seed), bg, 3)
			}
		}
	}
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Traits.FlatRestingSurfaces = true
	seed := s.Hex("#202020")
	checkInk(t, "flat well", tok.IconWellText(seed), s.Hex("#000000").Mix(seed, .16), 4.5)
}

func TestTranslucentSurfaceContrast(t *testing.T) {
	t.Run("base", func(t *testing.T) {
		host := theme.Theme(false)
		host.Surface = s.RGBA(0, 0, 0, .06)
		host.Accent = s.Hex("#e8e8e8")
		tok := theme.TokensPtrFor(host)
		base := theme.Composite(host.Surface, host.Background)
		checkInk(t, "primary", tok.Action.Primary, base, 3)
		checkInk(t, "inline", tok.Action.InlineText, base, 4.5)
		checkTrackAndSeries(t, tok, base)
	})
	t.Run("focus", func(t *testing.T) {
		host := theme.Theme(true)
		host.Surface = s.RGBA(255, 255, 255, .08)
		host.Focus = s.Hex("#202020")
		tok := theme.TokensPtrFor(host)
		checkInk(t, "focus", tok.Focus.Ring, theme.Composite(host.Surface, host.Background), 3)
		if tok.Progress.Active == tok.Progress.ActiveDim {
			t.Error("progress levels collapsed")
		}
	})
	t.Run("canvas", func(t *testing.T) {
		host := theme.Theme(false)
		host.Background = s.Hex("#191919").Alpha(.5)
		host.Surface = s.Hex("#d6d6d6")
		tok := theme.TokensPtrFor(host)
		checkInk(t, "control", tok.Border.Control, host.Surface, 3)
		checkInk(t, "complete", tok.Progress.Complete, host.Surface, 3)
	})
}

func TestNativeAccentOpacity(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, seed := range []s.Color{{}, s.RGBA(0, 0, 0, .70)} {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			app.Theme.Accent = seed
			tok := theme.TokensPtrFor(app.Theme)
			a := tok.Action
			for _, ink := range []s.Color{a.Primary, a.PrimaryHover, a.PrimaryPressed, a.InlineText, a.InlineHover} {
				if ink.A != 255 {
					t.Errorf("%s accent %v returned translucent %v", mode, seed, ink)
				}
			}
			checkInk(t, "primary text", a.OnPrimary, theme.Composite(a.Primary, tok.Surface.Base), 4.5)
		}
	}
}

func TestCustomSurfaceRoles(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	app.Theme.Surface = s.Hex("#484848")
	tok := app.TokensPtr()
	t.Run("cursor", func(t *testing.T) { checkInk(t, "cursor", tok.Chart.Cursor, tok.Surface.Base, 3) })
	t.Run("brand", func(t *testing.T) { checkInk(t, "brand", tok.Brand.Primary, tok.Surface.Base, 3) })
	t.Run("border", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
		app.Theme.Surface = s.Hex("#484848")
		app.Theme.Background = app.Theme.Surface
		checkInk(t, "base border", app.TokensPtr().Border.Base, app.Theme.Surface, 3)
	})
	t.Run("glass", func(t *testing.T) {
		tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetGraphiteEmber, PanelMaterial: theme.PanelTranslucent}, false)
		checkInk(t, "cursor", tok.Chart.Cursor, theme.Composite(tok.Surface.Overlay, s.Hex("#ffffff")), 3)
	})
}

func TestCustomDiffContrast(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent})
	app.Theme.Background = s.Hex("#202020")
	app.Editor.Background = app.Theme.Background
	tok := app.TokensPtr()
	bg := theme.Composite(tok.Surface.Overlay, s.Hex("#ffffff"))
	checkInk(t, "deleted", tok.Diff.DeletedText, theme.Composite(tok.Diff.DeletedSurface, bg), 4.5)
}

func TestCustomInvalidHalo(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
	app.Theme.Surface = s.Hex("#505050")
	app.Theme.Background = app.Theme.Surface
	focus := app.TokensPtr().Focus
	if focus.InvalidHalo != focus.InvalidRing.Alpha(.22) {
		t.Errorf("invalid halo %v mismatches ring %v", focus.InvalidHalo, focus.InvalidRing)
	}
}

func TestPressedSeedContrast(t *testing.T) {
	native := theme.Theme(true)
	native.Surface = s.Hex("#505050")
	tone := theme.TokensPtrFor(native).ToneFromSeed(s.Hex("#ffffff"))
	checkInk(t, "pressed", tone.Text, theme.Composite(tone.SurfacePressed, native.Surface), 4.5)
}

func TestMixedSurfaceGlassDiff(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
		app.Theme.Surface = s.Hex("#808080")
		tok := app.TokensPtr()
		d := tok.Diff
		if d.AddedText == d.DeletedText || d.ModifiedText == d.AddedText || d.ModifiedText == d.DeletedText {
			t.Errorf("%s glass collapsed diff colors", mode)
		}
		pole := s.Hex("#000000")
		if mode == theme.AppearanceDark {
			pole = s.Hex("#ffffff")
		}
		for _, base := range []s.Color{tok.Surface.Canvas, theme.Composite(tok.Surface.Overlay, pole)} {
			checkInk(t, "added", d.AddedText, theme.Composite(d.AddedSurface, base), 4.5)
			checkInk(t, "deleted", d.DeletedText, theme.Composite(d.DeletedSurface, base), 4.5)
			checkInk(t, "modified", d.ModifiedText, theme.Composite(d.ModifiedSurface, base), 4.5)
		}
	}
}
