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
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent})
	otherLight := *glass.Theme
	for _, p := range []struct {
		name   string
		canvas bool
		build  func(*ui.Context, *bool, func())
	}{
		{name: "Dialog", build: func(c *ui.Context, open *bool, body func()) {
			surface.Dialog(c, open, surface.DialogOptions{Title: "Dialog"}, body, nil, nil)
		}},
		{name: "AlertDialog", build: func(c *ui.Context, open *bool, body func()) {
			surface.AlertDialog(c, open, surface.DialogOptions{Title: "Alert"}, body, nil, nil)
		}},
		{name: "Drawer", canvas: true, build: func(c *ui.Context, open *bool, body func()) {
			surface.Drawer(c, open, surface.DrawerOptions{Title: "Drawer"}, body, nil, nil)
		}},
		{name: "Surface", canvas: true, build: func(c *ui.Context, open *bool, body func()) {
			surface.Surface(c, open, surface.Options{Label: "Surface"}, nil, body, nil, nil)
		}},
		{name: "Popover", build: func(c *ui.Context, open *bool, body func()) {
			surface.Popover(c, ui.Button(c, "Anchor"), open, body)
		}},
		{name: "PopoverWith", build: func(c *ui.Context, open *bool, body func()) {
			surface.PopoverWith(c, ui.Button(c, "Anchor"), open, surface.PopoverOptions{}, body)
		}},
		{name: "StylePopover", build: func(c *ui.Context, open *bool, body func()) {
			ui.PopoverBase(c, ui.Button(c, "Anchor"), open, func(panel ui.Element) {
				surface.StylePopover(c, panel)
			}).Children(body)
		}},
		{name: "ApplyFloating", build: func(c *ui.Context, _ *bool, body func()) {
			theme.TokensOf(c).ApplyFloating(ui.Box(c)).Size(180, 80).Center().Children(body)
		}},
	} {
		t.Run(p.name, func(t *testing.T) {
			host, app := glass.Theme, glass
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				c.SetTheme(host)
				ui.Column(c).Fill().Padding(12).Background(ui.RGB(24, 72, 160)).Children(func() {
					p.build(c, &open, func() {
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
				t.Errorf("matched translucent overlay and opaque tint both painted %v", solid)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})

			defaultFace := func(host *ui.Theme) ui.Color {
				tok := theme.TokensFor(host)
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
				{"matched black glass", black.Theme, black, ui.RGB(0, 0, 0)},
			} {
				host, app = tc.host, tc.app
				tt.Frame()
				check(tc.name, tc.want)
			}
		})
	}
}
