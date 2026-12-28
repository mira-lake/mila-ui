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

func TestSolidFloatingFaces(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	app.Overlay = s.RGBA(120, 100, 0, .25)
	tok := app.TokensPtr()
	if got := tok.FloatingFillFor(s.RGB(255, 0, 0).Alpha(0)); got != tok.Surface.OverlayOpaque {
		t.Errorf("transparent fallback %v", got)
	}
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(60, 40), tok.Recipes.Floating)
	}, testkit.WithMode(theme.AppearanceDark), testkit.WithSize(80, 80))
	if got, want := h.Image().RGBAAt(30, 20), rgbaOf(tok.Surface.OverlayOpaque); got != want {
		t.Errorf("floating pixel %v want %v", got, want)
	}
}

func TestSuppressedModalShadow(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	tok.Traits.SuppressShadows = true
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
			ui.Box().Style(s.Size(60, 40), tok.DialogStyle())
		})
	}, testkit.WithMode(theme.AppearanceDark), testkit.WithSize(80, 80))
	if got, want := h.Image().RGBAAt(30, 44), rgbaOf(tok.Surface.Canvas); got != want {
		t.Errorf("shadow pixel %v want %v", got, want)
	}
}

func TestInputFocusSurvivesHover(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceDark, false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(80, 40), tok.Recipes.InputSurface).Focusable()
	}, testkit.WithSize(96, 64), testkit.WithMode(theme.AppearanceDark))
	h.Key(0, ui.KeyTab)
	h.MoveTo(ui.Point{X: 30, Y: 10})
	if got, want := h.Image().RGBAAt(40, 0), rgbaOf(tok.Focus.Ring); got != want {
		t.Errorf("focused border %v want %v", got, want)
	}
}

func TestNarrowSelectionMark(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceDark, false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(40), s.Background(tok.Surface.Canvas)).Draw(func(p *ui.Painter, _ ui.Rect) {
			for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				tok.PaintSelectionMark(p, ui.Rect{X: 16, Y: 10, W: 2, H: 20}, dir)
			}
		})
	}, testkit.WithSize(40, 40), testkit.WithMode(theme.AppearanceDark))
	img := h.Image()
	for x := range 40 {
		if (x < 16 || x >= 18) && img.RGBAAt(x, 20) != rgbaOf(tok.Surface.Canvas) {
			t.Errorf("paint outside mark at %d", x)
		}
	}
}

func TestTransparentMaterialFallback(t *testing.T) {
	tok := theme.ResolveOptions(theme.AppearanceOptions{PanelMaterial: theme.PanelTranslucent}, false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Material(tok.FloatingMaterialFor(s.Hex("#ff0000").Alpha(0)))
	}, testkit.WithSize(50, 50), testkit.WithPreferences(ui.Preferences{ReduceTransparency: true}))
	if got := h.Image().RGBAAt(25, 25); got != rgbaOf(tok.Surface.OverlayOpaque) {
		t.Errorf("unexpected reduced fill %v", got)
	}
}

func TestSharpAndCollapsedFocusRing(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Focus.Width = 2
	tok.Focus.Offset = 2
	tok.Focus.Halo = s.Hex("#ff0000")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#ffffff"))).Draw(func(p *ui.Painter, _ ui.Rect) {
			tok.PaintFocusRing(p, ui.Rect{X: 10, Y: 10, W: 20, H: 20}, 0, false)
			tok.PaintFocusRing(p, ui.Rect{X: 60, Y: 20}, 0, false)
			tok.Focus.Offset = -4
			tok.PaintFocusRing(p, ui.Rect{X: 80, Y: 20, W: 3, H: 3}, 0, false)
			tok.Focus.Offset = 2
		})
	}, testkit.WithSize(100, 50))
	img := h.Image()
	if got := img.RGBAAt(4, 4); got != rgbaOf(tok.Focus.Halo) {
		t.Errorf("sharp halo corner %v", got)
	}
	for x := 45; x < 95; x++ {
		for y := 10; y < 30; y++ {
			if img.RGBAAt(x, y) != rgbaOf(s.Hex("#ffffff")) {
				t.Fatalf("collapsed ring at %d,%d", x, y)
			}
		}
	}
}
