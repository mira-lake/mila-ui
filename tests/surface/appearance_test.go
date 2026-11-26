package surface_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOverlayAppearanceFollowsWindow(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true, OverlayOpacity: .5})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, OverlayOpacity: .5})
	tint := &theme.Appearance{Overlay: ui.RGB(28, 154, 107)}
	otherLight := *glass.Theme
	for _, p := range []struct {
		name   string
		canvas bool
		build  func(*ui.Context, *bool, *theme.Appearance, func())
	}{
		{name: "Dialog", build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			surface.Dialog(c, open, surface.DialogOptions{Title: "Dialog", Appearance: app}, body, nil, nil)
		}},
		{name: "AlertDialog", build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			surface.AlertDialog(c, open, surface.DialogOptions{Title: "Alert", Appearance: app}, body, nil, nil)
		}},
		{name: "Drawer", canvas: true, build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			surface.Drawer(c, open, surface.DrawerOptions{Title: "Drawer", Appearance: app}, body, nil, nil)
		}},
		{name: "Surface", canvas: true, build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			surface.Surface(c, open, surface.Options{Label: "Surface", Appearance: app}, nil, body, nil, nil)
		}},
		{name: "Popover", build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			surface.Popover(c, ui.Button(c, "Anchor"), open, body, app)
		}},
		{name: "PopoverWith", build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			surface.PopoverWith(c, ui.Button(c, "Anchor"), open, surface.PopoverOptions{Appearance: app}, body)
		}},
		{name: "StylePopover", build: func(c *ui.Context, open *bool, app *theme.Appearance, body func()) {
			ui.PopoverBase(c, ui.Button(c, "Anchor"), open, func(panel ui.Element) {
				surface.StylePopover(c, panel, app)
			}).Children(body)
		}},
		{name: "StyleFloating", build: func(c *ui.Context, _ *bool, app *theme.Appearance, body func()) {
			surface.StyleFloating(c, ui.Box(c), []*theme.Appearance{app}).Size(180, 80).Center().Children(body)
		}},
	} {
		t.Run(p.name, func(t *testing.T) {
			host, app := glass.Theme, glass
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(host)
				ui.Column(c).Fill().Padding(12).Background(ui.RGB(24, 72, 160)).Children(func() {
					p.build(c, &open, app, func() {
						ui.Box(c).Size(48, 32).Label("Fill sample")
					})
				})
			}, 480, 320)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			face := func() color.RGBA {
				t.Helper()
				r, ok := tt.Find("Fill sample")
				if !ok || r.W <= 0 || r.H <= 0 {
					t.Fatalf("missing fill sample: %v", r)
				}
				return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
			}
			check := func(label string, want ui.Color) {
				t.Helper()
				if got := face(); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
					t.Errorf("%s: panel pixel = %v, want %v", label, got, want)
				}
			}

			translucent := face()
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			check("matched reduced transparency", ui.RGB(glass.Overlay.R, glass.Overlay.G, glass.Overlay.B))
			if solid := face(); solid == translucent {
				t.Errorf("matched half-opacity overlay and opaque tint both painted %v", solid)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})

			defaultFace := func(host *ui.Theme) ui.Color {
				tok := theme.TokensFor(host)
				if p.canvas {
					return tok.Surface.Canvas
				}
				return tok.Surface.Overlay
			}
			for _, tc := range []struct {
				name string
				host *ui.Theme
				app  *theme.Appearance
				want ui.Color
			}{
				{"switch to dark with retained appearance", dark.Theme, glass, defaultFace(dark.Theme)},
				{"dark with light appearance", dark.Theme, light, defaultFace(dark.Theme)},
				{"light with dark appearance", light.Theme, dark, defaultFace(light.Theme)},
				{"black with light appearance", black.Theme, light, ui.RGB(0, 0, 0)},
				{"distinct but equal light theme", &otherLight, glass, defaultFace(&otherLight)},
				{"dark default", dark.Theme, nil, defaultFace(dark.Theme)},
				{"light default", light.Theme, nil, defaultFace(light.Theme)},
				{"black default", black.Theme, nil, ui.RGB(0, 0, 0)},
				{"dark tint", dark.Theme, tint, tint.Overlay},
				{"light tint", light.Theme, tint, tint.Overlay},
				{"black tint", black.Theme, tint, ui.RGB(0, 0, 0)},
				{"matched black glass", black.Theme, black, ui.RGB(0, 0, 0)},
			} {
				host, app = tc.host, tc.app
				tt.Frame()
				check(tc.name, tc.want)
			}
		})
	}
}

func TestStyleFloatingUsesOnlyFirstAppearance(t *testing.T) {
	host := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	other := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tint := &theme.Appearance{Overlay: ui.RGB(80, 150, 200)}
	fallback := theme.TokensFor(host.Theme).Surface.Overlay
	for _, tc := range []struct {
		name string
		apps []*theme.Appearance
		want ui.Color
	}{
		{"empty", nil, fallback},
		{"nil first", []*theme.Appearance{nil, tint}, fallback},
		{"mismatched first", []*theme.Appearance{other, tint}, fallback},
		{"overlay first", []*theme.Appearance{tint, other}, tint.Overlay},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(host.Theme)
				surface.StyleFloating(c, ui.Box(c).Fill(), tc.apps)
			}, 64, 64)
			want := color.RGBA{R: tc.want.R, G: tc.want.G, B: tc.want.B, A: tc.want.A}
			if got := tt.Image().RGBAAt(32, 32); got != want {
				t.Errorf("panel pixel = %v, want %v", got, want)
			}
		})
	}
}
