package floatingpanel_test

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPanelAppearanceFollowsWindow(t *testing.T) {
	page := ui.RGB(124, 159, 182)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
			matched := &theme.Appearance{
				Theme: window, Options: theme.AppearanceOptions{HighContrast: true}, Overlay: ui.RGBA(160, 76, 91, .6),
			}
			tint := &theme.Appearance{Theme: window, Overlay: ui.RGBA(39, 153, 117, .7)}
			foreign := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
			foreign.Overlay = ui.RGB(54, 70, 135)
			otherWindow := *window
			equalTheme := &theme.Appearance{Theme: &otherWindow, Options: matched.Options, Overlay: foreign.Overlay}

			var state floatingpanel.State
			var anchor ui.Handle
			var supplied *theme.Appearance
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, supplied)
				c.SetTheme(window)
				ui.Box(c).Fill().Background(page)
				ui.Box(c).Absolute().Left(32).Top(24).Size(40, 16).Bind(&anchor)
				floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{
					Width: 220, ReduceMotion: true,
				}, func() { ui.Box(c).Height(32) }, nil)
			}, 320, 180)
			state.Open(&anchor)
			base := theme.TokensFor(window)
			for _, tc := range []struct {
				name     string
				supplied *theme.Appearance
				tokens   theme.Tokens
				face     ui.Color
			}{
				{"matched", matched, matched.Tokens(), matched.Overlay},
				{"scoped overlay", tint, base, tint.Overlay},
				{"foreign", foreign, base, base.Surface.Overlay},
				{"equal theme at another address", equalTheme, base, base.Surface.Overlay},
			} {
				t.Run(tc.name, func(t *testing.T) {
					supplied = tc.supplied
					for _, reduce := range []bool{false, true} {
						prefs := ui.Preferences{ReduceTransparency: reduce}
						tt.SetPreferences(prefs)
						tt.Frame()
						panel, ok := tt.AccessByRole(ui.RoleDialog, "")
						if !ok {
							t.Fatal("missing floating panel")
						}
						r := panel.Bounds
						// Render the expected fill, perimeter, corners, shadow and scrim
						// without going through Panel's appearance selection.
						ref := ui.NewTesterWith(func(c *ui.Context) {
							c.SetTheme(window)
							ui.Box(c).Fill().Background(page)
							back := ui.Box(c).Absolute().Fill().Background(tc.tokens.Surface.ScrimSubtle)
							back.Children(func() {
								card := ui.Box(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Clip()
								tokens := tc.tokens
								tokens.Surface.Overlay = tc.face
								tokens.ApplyFloating(card)
								if tc.tokens.HighContrast {
									card.BorderColor(tc.tokens.Border.Base)
								}
								card.Children(func() { ui.Box(c).Height(32) })
							})
						}, 320, 180, ui.TesterOptions{Preferences: prefs})
						got := tt.Image()
						face := got.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
						if reduce || mode == theme.AppearanceBlack {
							want := color.RGBA{R: tc.face.R, G: tc.face.G, B: tc.face.B, A: 255}
							if mode == theme.AppearanceBlack {
								want = color.RGBA{A: 255}
							}
							if face != want {
								t.Errorf("ReduceTransparency=%t: face = %v, want %v", reduce, face, want)
							}
						}
						if !bytes.Equal(got.Pix, ref.Image().Pix) {
							t.Errorf("ReduceTransparency=%t: panel pixels differ from the expected floating surface (face %v)", reduce, face)
						}
					}
				})
			}
		})
	}
}

func TestOpenTextPanelDropsPreviousWindowAppearance(t *testing.T) {
	previous := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
	window := previous.Theme
	render := func(appearance *theme.Appearance) *ui.Tester {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "note", Value: "Draft"}
		state.OpenDraft(nil, source)
		return ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, appearance)
			c.SetTheme(window)
			ui.Box(c).Fill().Background(window.Background)
			floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{Title: "Edit", Subtitle: "Details", ReduceMotion: true},
				Label:        "Name",
			})
		}, 460, 280)
	}
	actual, defaults := render(previous), render(nil)
	if bytes.Equal(actual.Image().Pix, defaults.Image().Pix) {
		t.Fatal("the adopted translucent panel is indistinguishable from the opaque default")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		window = theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
		actual.Frame()
		defaults.Frame()
		if _, ok := actual.AccessByRole(ui.RoleDialog, "Edit"); !ok || !actual.Focused("Name") {
			t.Fatalf("%s: theme switch lost the open editor", mode)
		}
		if !bytes.Equal(actual.Image().Pix, defaults.Image().Pix) {
			t.Errorf("%s: first frame after the switch differs from the window defaults", mode)
		}
	}
}
