package surface_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOverlayAppearanceFollowsWindow(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent})

	for _, p := range []struct {
		name  string
		build func(*ui.Signal[bool], func())
	}{
		{name: "Dialog", build: func(open *ui.Signal[bool], body func()) {
			surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Dialog")}, body, nil, nil)
		}},
		{name: "AlertDialog", build: func(open *ui.Signal[bool], body func()) {
			surface.AlertDialog(open, surface.DialogOptions{Title: prop.Str("Alert")}, body, nil, nil)
		}},
		{name: "Drawer", build: func(open *ui.Signal[bool], body func()) {
			surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Drawer")}, body, nil, nil)
		}},
		{name: "Surface", build: func(open *ui.Signal[bool], body func()) {
			surface.Surface(open, surface.Options{Label: prop.Str("Surface")}, nil, body, nil, nil)
		}},
		{name: "Popover", build: func(open *ui.Signal[bool], body func()) {
			surface.Popover(ui.Button("Anchor"), open, body)
		}},
		{name: "PopoverWith", build: func(open *ui.Signal[bool], body func()) {
			surface.PopoverWith(ui.Button("Anchor"), open, surface.PopoverOptions{}, body)
		}},
		{name: "StylePopover", build: func(open *ui.Signal[bool], body func()) {
			ui.PopoverBase(ui.Button("Anchor"), open, func(panel ui.Element) {
				surface.StylePopover(panel)
				body()
			})
		}},
		{name: "FloatingStyle", build: func(_ *ui.Signal[bool], body func()) {
			tokens := theme.TokensOf()
			box := ui.Box().Style(
				s.Dynamic(func() s.Attr { return tokens.Get().FloatingStyle() }),
				s.Size(180, 80),
				s.Align(s.Center),
				s.Justify(s.Center),
			)
			box.MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })
			box.Children(body)
		}},
	} {
		t.Run(p.name, func(t *testing.T) {
			appSig := ui.NewSignal(glass)
			open := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				theme.AdoptAppearance(appSig)
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Background(s.RGB(24, 72, 160))).Children(func() {
					p.build(open, func() {
						ui.Box().Style(s.Size(48, 32)).Label("Fill sample")
					})
				})
			}, testkit.WithSize(480, 320), testkit.WithoutTheme(), testkit.WithReduceMotion(true))

			face := func() color.RGBA {
				t.Helper()
				r := tt.MustFind("Fill sample")
				if r.W <= 0 || r.H <= 0 {
					t.Fatalf("missing fill sample: %v", r)
				}
				return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
			}
			check := func(label string, want s.Color) {
				t.Helper()
				if got := face(); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
					t.Errorf("%s: panel pixel = %v, want %v", label, got, want)
				}
			}

			translucent := face()
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			check("matched reduced transparency", s.RGB(glass.Overlay.R, glass.Overlay.G, glass.Overlay.B))
			if solid := face(); solid == translucent {
				t.Errorf("matched translucent overlay and opaque tint both painted %v", solid)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})

			defaultFace := func(host *ui.Theme) s.Color {
				tok := theme.TokensFor(host)
				return tok.Surface.Overlay
			}
			for _, tc := range []struct {
				name string
				app  *theme.Appearance
				want s.Color
			}{
				{"switch to dark", dark, defaultFace(dark.Theme)},
				{"switch to light", light, defaultFace(light.Theme)},
				{"switch to black glass", black, s.RGB(0, 0, 0)},
				{"switch back to dark", dark, defaultFace(dark.Theme)},
			} {
				appSig.Set(tc.app)
				tt.SettleFrames(2)
				check(tc.name, tc.want)
			}
		})
	}
}

func TestSurfaceOverlaysFollowDynamicNativeThemedSubtree(t *testing.T) {
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, tc := range []struct {
		name  string
		build func(*ui.Signal[bool], func())
	}{
		{"Dialog", func(open *ui.Signal[bool], body func()) {
			surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Themed")}, body, nil, nil)
		}},
		{"Drawer", func(open *ui.Signal[bool], body func()) {
			surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Themed")}, body, nil, nil)
		}},
		{"Popover", func(open *ui.Signal[bool], body func()) {
			surface.Popover(ui.Button("Anchor"), open, body)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			subTheme := ui.NewSignal(dark.Theme)
			open := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Themed(subTheme).Style(s.Size(s.Fill, s.Fill)).Children(func() {
					tc.build(open, func() {
						ui.Box().Style(s.Size(48, 32)).Label("Subtree sample")
					})
				})
			}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			tt.SettleFrames(2)
			sample := func() color.RGBA {
				r := tt.MustFind("Subtree sample")
				return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
			}
			wantDark := theme.TokensFor(dark.Theme).Surface.Overlay
			if got := sample(); got != (color.RGBA{R: wantDark.R, G: wantDark.G, B: wantDark.B, A: 255}) {
				t.Fatalf("initial dark ui.Themed = %v, want %v", got, wantDark)
			}
			subTheme.Set(black.Theme)
			tt.SettleFrames(2)
			if got := sample(); got != (color.RGBA{A: 255}) {
				t.Fatalf("switched black ui.Themed = %v, want opaque black", got)
			}
			subTheme.Set(light.Theme)
			tt.SettleFrames(2)
			wantLight := theme.TokensFor(light.Theme).Surface.Overlay
			if got := sample(); got != (color.RGBA{R: wantLight.R, G: wantLight.G, B: wantLight.B, A: 255}) {
				t.Fatalf("switched light ui.Themed = %v, want %v", got, wantLight)
			}
		})
	}
}

func TestModalBodyFollowsLocalTypography(t *testing.T) {
	options := theme.AppearanceOptions{Mode: theme.AppearanceLight}
	local := ui.NewSignal(options)
	var owner, body ui.Reader[*theme.Tokens]
	tt := testkit.New(t, func() {
		theme.AdoptOptions(ui.NewSignal(options))
		theme.WithOptions(local, func() {
			owner = theme.TokensOf()
			surface.Drawer(ui.NewSignal(true), surface.DrawerOptions{}, func() {
				body = theme.TokensOf()
				ui.Text("Reading")
			}, nil, nil)
		})
	}, testkit.WithSize(900, 600), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SettleFrames(2)
	options.Typography.BaseSize = theme.BaseSizeMax
	local.Set(options)
	tt.SettleFrames(2)
	if got, want := body.Peek().Native.FontSize, owner.Peek().Native.FontSize; got != want {
		t.Fatalf("drawer body font size = %v, owner = %v", got, want)
	}
}
