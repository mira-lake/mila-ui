package theme_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var floatingRecipes = []struct {
	name       string
	apply      func(ui.Element, *ui.Theme, ...*theme.Appearance) ui.Element
	withTokens func(theme.Tokens, ui.Element, ...*theme.Appearance) ui.Element
}{
	{"ApplyFloating", theme.ApplyFloating, theme.Tokens.ApplyFloating},
	{"ApplyFloatingMaterial", theme.ApplyFloatingMaterial, theme.Tokens.ApplyFloatingMaterial},
}

func floatingPanel(c *ui.Context, apply func(ui.Element)) {
	ui.Box(c).Fill().Background(ui.RGB(80, 80, 80)).Padding(24).Children(func() {
		apply(ui.Box(c).Size(96, 64).Border(2, ui.RGB(20, 92, 60)).Radius(7))
	})
}

func renderFloating(host *ui.Theme, reduceTransparency bool, apply func(ui.Element)) *image.RGBA {
	tt := ui.NewTesterWith(func(c *ui.Context) {
		if host != nil {
			c.SetTheme(host)
		}
		floatingPanel(c, apply)
	}, 144, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: reduceTransparency}})
	return tt.Image()
}

func TestFloatingAppearanceFollowsWindow(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, OverlayOpacity: .5})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	otherLight := *light.Theme
	for _, recipe := range floatingRecipes {
		t.Run(recipe.name, func(t *testing.T) {
			host := light.Theme
			apps := []*theme.Appearance{light}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(host)
				floatingPanel(c, func(el ui.Element) { recipe.apply(el, c.Theme(), apps...) })
			}, 144, 120)
			matched := renderFloating(host, false, func(el ui.Element) {
				recipe.withTokens(theme.TokensForAppearance(light), el, light)
			})
			if !bytes.Equal(tt.Image().Pix, matched.Pix) {
				t.Fatal("initial frame differs from the adopted appearance")
			}

			for _, tc := range []struct {
				name string
				host *ui.Theme
				apps []*theme.Appearance
			}{
				{"switch to dark with retained light", dark.Theme, apps},
				{"light with dark", light.Theme, []*theme.Appearance{dark}},
				{"black with light", black.Theme, []*theme.Appearance{light}},
				{"equal theme at another address", &otherLight, []*theme.Appearance{light}},
				{"nil first", dark.Theme, []*theme.Appearance{nil, light}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					host, apps = tc.host, tc.apps
					want := renderFloating(host, false, func(el ui.Element) { recipe.apply(el, host) })
					for frame := range 2 {
						tt.Frame()
						if !bytes.Equal(tt.Image().Pix, want.Pix) {
							t.Fatalf("frame %d differs from the window without an appearance", frame+1)
						}
					}
				})
			}
		})
	}
}

func TestFloatingAcceptedAppearance(t *testing.T) {
	tint := &theme.Appearance{Overlay: ui.RGBA(40, 150, 205, .5)}
	for _, recipe := range floatingRecipes {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, OverlayOpacity: .5})
			host := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true}).Theme
			// The appearance still requests high contrast after the window narrows its focus ring.
			app.Theme.FocusRingWidth = 1
			for _, tc := range []struct {
				name string
				host *ui.Theme
				app  *theme.Appearance
				tok  theme.Tokens
			}{
				{"matched", app.Theme, app, theme.TokensForAppearance(app)},
				{"overlay only", host, tint, theme.TokensFor(host)},
			} {
				t.Run(recipe.name+"/"+string(mode)+"/"+tc.name, func(t *testing.T) {
					opaque := rgbaOf(tc.app.Overlay)
					opaque.A = 255
					if mode == theme.AppearanceBlack {
						opaque = rgbaOf(ui.RGB(0, 0, 0))
					}
					for _, reduce := range []bool{false, true} {
						got := renderFloating(tc.host, reduce, func(el ui.Element) { recipe.apply(el, tc.host, tc.app) })
						want := renderFloating(tc.host, reduce, func(el ui.Element) { recipe.withTokens(tc.tok, el, tc.app) })
						if !bytes.Equal(got.Pix, want.Pix) {
							t.Fatalf("ReduceTransparency=%t: pixels differ from the expected tokens and overlay", reduce)
						}
						face := got.RGBAAt(72, 56)
						if reduce || mode == theme.AppearanceBlack {
							if face != opaque {
								t.Errorf("ReduceTransparency=%t: face = %v, want %v", reduce, face, opaque)
							}
						} else if face == opaque {
							t.Errorf("translucent face rendered the opaque tint %v", face)
						}
					}
				})
			}
		}
		t.Run(recipe.name+"/nil theme with overlay", func(t *testing.T) {
			got := renderFloating(nil, false, func(el ui.Element) { recipe.apply(el, nil, tint) })
			want := renderFloating(nil, false, func(el ui.Element) { recipe.withTokens(theme.TokensFor(nil), el, tint) })
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("pixels differ from the default light tokens with the overlay")
			}
		})
	}
}
