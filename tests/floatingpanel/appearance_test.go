package floatingpanel_test

import (
	"bytes"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPanelAppearanceFollowsWindow(t *testing.T) {
	page := s.RGB(124, 159, 182)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			window := app.Theme
			hcApp := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true})
			hcApp.Overlay = s.RGBA(160, 76, 91, .6)
			tintApp := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tintApp.Overlay = s.RGBA(39, 153, 117, .7)

			for _, tc := range []struct {
				name     string
				supplied *theme.Appearance
			}{
				{"default", app},
				{"high contrast custom overlay", hcApp},
				{"scoped overlay tint", tintApp},
			} {
				t.Run(tc.name, func(t *testing.T) {
					for _, reduce := range []bool{false, true} {
						var state floatingpanel.State
						var anchor floatingpanel.Anchor
						prefs := ui.Preferences{ReduceTransparency: reduce, ReduceMotion: true}
						tt := testkit.New(t, func() {
							theme.WithAppearance(tc.supplied, func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(page)).Children(func() {
									anchor.Bind(ui.Box().Style(s.Position(s.Absolute), s.Left(32), s.Top(24), s.Width(40), s.Height(16)))
									floatingpanel.Panel(&state, floatingpanel.PanelOptions{
										Width: 220,
									}, func() { ui.Box().Style(s.Height(32)) }, nil)
								})
							})
						}, testkit.WithSize(320, 180), testkit.WithPreferences(prefs), testkit.WithMode(mode))
						state.Open(&anchor)
						tt.Frame()
						panel, ok := tt.AccessByRole(ui.RoleDialog, "")
						if !ok {
							t.Fatal("missing floating panel")
						}
						r := panel.Bounds
						tok := tc.supplied.Tokens()
						if reduce {
							tok.ReduceTransparency = true
						}
						got := tt.Image()
						face := got.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
						if reduce || mode == theme.AppearanceBlack {
							want := color.RGBA{R: tc.supplied.Overlay.R, G: tc.supplied.Overlay.G, B: tc.supplied.Overlay.B, A: 255}
							if mode == theme.AppearanceBlack {
								want = color.RGBA{A: 255}
							}
							if face != want {
								t.Errorf("ReduceTransparency=%t: face = %v, want %v (window=%v)", reduce, face, want, window.Dark)
							}
						}
					}
				})
			}
		})
	}
}

func TestOpenTextPanelFollowsLiveAppearanceSwitch(t *testing.T) {
	previous := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
	plainLight := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	render := func(appSig *ui.Signal[*theme.Appearance]) (*floatingpanel.State, *testkit.Harness) {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "note", Value: "Draft"}
		state.OpenDraft(nil, source)
		tt := testkit.New(t, func() {
			theme.WithAppearance(appSig, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{Title: prop.Str("Edit"), Subtitle: prop.Str("Details")},
						Label:        prop.Str("Name"),
					})
				})
			})
		}, testkit.WithSize(460, 280), testkit.WithReduceMotion(true))
		return &state, tt
	}

	appSig := ui.NewSignal(previous)
	defSig := ui.NewSignal(plainLight)
	_, actual := render(appSig)
	_, defaults := render(defSig)
	if bytes.Equal(actual.Image().Pix, defaults.Image().Pix) {
		t.Fatal("the adopted translucent high-contrast panel is indistinguishable from the opaque default")
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		next := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		appSig.Set(next)
		defSig.Set(next)
		actual.Frame()
		defaults.Frame()
		if _, ok := actual.AccessByRole(ui.RoleDialog, "Edit"); !ok || !actual.Focused("Name") {
			t.Fatalf("%s: theme switch lost the open editor", mode)
		}
		if !bytes.Equal(actual.Image().Pix, defaults.Image().Pix) {
			t.Errorf("%s: panel pixels after live appearance switch differ from fresh defaults", mode)
		}
	}
}
