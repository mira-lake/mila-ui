package theme_test

import (
	"bytes"
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScopedFloatingRecipes(t *testing.T) {
	variants := []struct {
		name  string
		build func(tok ui.Reader[*theme.Tokens])
	}{
		{"floating", func(tok ui.Reader[*theme.Tokens]) {
			ui.Box().
				Style(s.Size(80, 60), theme.Style(func(t *theme.Tokens) s.Attr { return t.Recipes.Floating })).
				MaterialFunc(func() ui.Material { return tok.Get().FloatingMaterial() })
		}},
		{"floating-elevation", func(tok ui.Reader[*theme.Tokens]) {
			ui.Box().
				Style(
					s.Size(80, 60),
					s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Overlay })),
					theme.Style(func(t *theme.Tokens) s.Attr { return t.FloatingElevationStyle() }),
				).
				MaterialFunc(func() ui.Material { return tok.Get().FloatingMaterial() })
		}},
	}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				render := func(material theme.PanelMaterial, reduce bool) *image.RGBA {
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: material})
					tt := testkit.New(t, func() {
						theme.AdoptAppearance(app)
						tok := theme.TokensOf()
						ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(20, 70, 150)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							v.build(tok)
						})
					}, testkit.WithSize(140, 100), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceTransparency: reduce}))
					defer tt.Close()
					img := tt.Image()
					cp := *img
					cp.Pix = append([]byte(nil), img.Pix...)
					return &cp
				}
				solid := render(theme.PanelSolid, false)
				if got := render(theme.PanelTranslucent, true); !bytes.Equal(got.Pix, solid.Pix) {
					t.Errorf("%s reduced transparency differs from solid", mode)
				}
				glass := render(theme.PanelTranslucent, false)
				if bytes.Equal(glass.Pix, solid.Pix) != (mode == theme.AppearanceBlack) {
					t.Errorf("%s floating material mismatch", mode)
				}
			}
		})
	}
}

func TestDarkGlassContrastOnBrightHost(t *testing.T) {
	for _, hc := range []bool{false, true} {
		app := theme.NewAppearance(theme.AppearanceOptions{
			Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent,
			HighContrast: hc, Accent: s.Hex("#ffffff"),
		})
		tok := app.Tokens()
		tone := tok.ToneFromSeed(s.Hex("#242f3d"))
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(app)
			live := theme.TokensOf()
			ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#ffffff")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Row().
					Style(
						s.Size(120, 48),
						s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Overlay })),
						theme.Style(func(t *theme.Tokens) s.Attr { return t.FloatingElevationStyle() }),
					).
					MaterialFunc(func() ui.Material { return live.Get().FloatingMaterial() }).
					Children(func() {
						ui.Box().Style(s.Size(40, 48))
						ui.Box().Style(s.Size(40, 48), s.Background(tok.Selection.SurfacePressed))
						ui.Box().Style(s.Size(40, 48), s.Background(tone.SurfacePressed))
					})
			})
		}, testkit.WithSize(160, 80), testkit.WithoutTheme())
		defer tt.Close()
		img := tt.Image()
		for _, sample := range []struct {
			x   int
			ink s.Color
		}{{40, tok.Text.Muted}, {80, tok.Selection.Text}, {120, tone.Text}} {
			px := img.RGBAAt(sample.x, 40)
			checkInk(t, "painted dark panel", sample.ink, s.RGB(px.R, px.G, px.B), theme.ContrastNormalText)
		}
	}
}
