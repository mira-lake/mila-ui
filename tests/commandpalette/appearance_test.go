package commandpalette_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type paletteWindow struct {
	appearance *theme.Appearance
	host       *ui.Theme
	refresh    *ui.Signal[int]
}

func (w *paletteWindow) open(t *testing.T) *ui.Tester {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	w.refresh = ui.NewSignal(0)
	return tester(t, func() {
		if w.appearance == nil {
			c := ui.Current()
			ui.Watch(w.refresh.Get, func(int, int) { c.SetTheme(w.host) })
		} else if w.appearance.Theme != w.host {
			theme.AdoptAppearance(w.appearance)
			ui.Current().SetTheme(w.host)
		} else {
			theme.AdoptAppearance(func() *theme.Appearance {
				w.refresh.Get()
				if w.appearance != nil && w.appearance.Theme == w.host {
					return w.appearance
				}
				return &theme.Appearance{Theme: w.host, Overlay: theme.TokensFor(w.host).Surface.Overlay}
			})
		}
		ui.Box().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background(st.RGB(24, 72, 160)))
		commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands")})
	}, 480, 320)
}

// Sample the top edge or the empty strip just inside the dialog.
func paletteTopPixel(t *testing.T, tt *ui.Tester, inset int) color.RGBA {
	t.Helper()
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("missing open palette")
	}
	r := dlg.Bounds
	return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)+inset)
}

func opaquePixel(c st.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func TestPaletteIgnoresMismatchedAppearance(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
	otherLight := *glass.Theme
	for _, tc := range []struct {
		name string
		host *ui.Theme
		app  *theme.Appearance
	}{
		{"dark with light", dark.Theme, light},
		{"light with dark", light.Theme, dark},
		{"black with light", black.Theme, light},
		{"equal theme at a different address", &otherLight, glass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref := (&paletteWindow{host: tc.host}).open(t)
			tt := (&paletteWindow{host: tc.host, appearance: tc.app}).open(t)
			check := func(frame string) {
				t.Helper()
				want := opaquePixel(theme.TokensFor(tc.host).Surface.Overlay)
				if got := paletteTopPixel(t, tt, 8); got != want {
					t.Fatalf("%s: face = %v, want %v", frame, got, want)
				}
				if !bytes.Equal(tt.Image().Pix, ref.Image().Pix) {
					t.Fatalf("%s: frame differs from the nil appearance", frame)
				}
			}
			check("open")
			tt.Key(0, ui.KeyDown)
			ref.Key(0, ui.KeyDown)
			check("move selection")
			tt.Type("bet")
			ref.Type("bet")
			check("filter")
		})
	}
}

func TestOpenPaletteFollowsWindowTheme(t *testing.T) {
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent})
	w := paletteWindow{host: glass.Theme, appearance: glass}
	control := paletteWindow{host: glass.Theme}
	tt, ref := w.open(t), control.open(t)
	tt.Type("bet")
	ref.Type("bet")
	if paletteTopPixel(t, tt, 8) == paletteTopPixel(t, ref, 8) {
		t.Fatal("matched translucent appearance painted the default opaque face")
	}
	w.host = theme.Theme(true)
	w.refresh.Update(func(i int) int { return i + 1 })
	control.host = w.host
	control.refresh.Update(func(i int) int { return i + 1 })
	tt.Frame()
	ref.Frame()
	if got, want := paletteTopPixel(t, tt, 8), opaquePixel(theme.TokensFor(w.host).Surface.Overlay); got != want {
		t.Errorf("face after theme change = %v, want %v", got, want)
	}
	if !bytes.Equal(tt.Image().Pix, ref.Image().Pix) {
		t.Error("first frame after theme change differs from the nil appearance")
	}
	tt.Type("a")
	if editor, ok := tt.AccessByRole(ui.RoleComboBox, "Commands"); !ok || editor.Value != "beta" {
		t.Errorf("search input after theme change = %q, want beta", editor.Value)
	}
}

func TestPaletteScopedOverlay(t *testing.T) {
	tint := &theme.Appearance{Overlay: st.RGB(28, 154, 107)}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			host := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
			tint.Theme = host
			tt := (&paletteWindow{host: host, appearance: tint}).open(t)
			want := opaquePixel(tint.Overlay)
			if mode == theme.AppearanceBlack {
				want = color.RGBA{A: 255}
				dlg, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
				if !ok {
					t.Fatal("missing open palette")
				}
				edge := theme.TokensFor(host).Border.Floating
				x := int(dlg.Bounds.X + theme.TokensFor(host).Radius.Panel + 4)
				if got := tt.Image().RGBAAt(x, int(dlg.Bounds.Y)); got != opaquePixel(edge) {
					t.Errorf("OLED near-corner border = %v, want %v", got, edge)
				}
			}
			if got := paletteTopPixel(t, tt, 8); got != want {
				t.Errorf("scoped overlay face = %v, want %v", got, want)
			}
		})
	}
}

func TestPaletteMatchedAppearancePreferences(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			glass := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
			w := paletteWindow{host: glass.Theme, appearance: glass}
			tt := w.open(t)
			translucent := paletteTopPixel(t, tt, 8)
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			if got, want := paletteTopPixel(t, tt, 8), opaquePixel(glass.Overlay); got != want || got == translucent {
				t.Fatalf("reduced transparency face = %v, want %v (translucent %v)", got, want, translucent)
			}
			normal := paletteTopPixel(t, tt, 0)
			adopted := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
			wantBorder := opaquePixel(adopted.Theme.Border)
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true, HighContrast: true})
			if got := paletteTopPixel(t, tt, 0); got != wantBorder || got == normal {
				t.Errorf("system high contrast border = %v, want %v (normal %v)", got, wantBorder, normal)
			}
			tt.SetPreferences(ui.Preferences{})
			if got := paletteTopPixel(t, tt, 8); got != translucent {
				t.Errorf("restored translucent face = %v, want %v", got, translucent)
			}
			// A host can customize the native ring independently of the adopted contrast setting.
			adopted.Theme.FocusRingWidth = 1
			w.host, w.appearance = adopted.Theme, adopted
			w.refresh.Update(func(i int) int { return i + 1 })
			tt.Frame()
			if got, want := paletteTopPixel(t, tt, 0), opaquePixel(adopted.Theme.Border); got != want {
				t.Errorf("adopted high contrast border = %v, want %v", got, want)
			}
		})
	}
}

func TestPaletteSemanticMaterialAndKeyboardSelection(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%v", mode, hc), func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc, PanelMaterial: theme.PanelTranslucent}
				app := theme.NewAppearance(opts)
				s := commandpalette.State{Open: ui.NewSignal(true)}
				items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
				tt := tester(t, func() {
					theme.AdoptAppearance(app)
					ui.Box().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background(st.RGB(210, 120, 40)))
					commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands")})
				}, 700, 380)
				tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
				opts.PanelMaterial = theme.PanelSolid
				tok := theme.NewAppearance(opts).Tokens()
				for _, label := range []string{"Alpha", "Beta"} {
					row, ok := tt.AccessByRole(ui.RoleListItem, label)
					if !ok || !row.Selected {
						t.Fatalf("missing selected option %s", label)
					}
					img := tt.Image()
					r := row.Bounds
					fill := theme.Composite(tok.Selection.Surface, tok.Surface.Overlay)
					want := color.RGBA{R: fill.R, G: fill.G, B: fill.B, A: 255}
					got := img.RGBAAt(int(r.X+r.W-10), int(r.Y+r.H/2))
					if !pixelWithinRounding(got, want) {
						t.Errorf("%s selected fill = %v, want %v", label, got, want)
					}
					tt.Key(0, ui.KeyDown)
				}
			})
		}
	}
}

// The software renderer rounds source-over blending to 8-bit channels.
func pixelWithinRounding(got, want color.RGBA) bool {
	return got.A == want.A &&
		int(max(got.R, want.R))-int(min(got.R, want.R)) <= 1 &&
		int(max(got.G, want.G))-int(min(got.G, want.G)) <= 1 &&
		int(max(got.B, want.B))-int(min(got.B, want.B)) <= 1
}

func TestPaletteCustomLightDarkTokensKeepLegacyBorders(t *testing.T) {
	cases := []struct {
		name            string
		flatBase        bool
		strokeElevation bool
	}{
		{name: "flat-base", flatBase: true},
		{name: "stroke-elevation", strokeElevation: true},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/%s", mode, tc.name), func(t *testing.T) {
				custom := *theme.Resolve(mode, false)
				// Custom Light/Dark tokens with flat resting Base==Canvas or explicit
				// Traits.StrokeElevation=true (and opaque Selection.Surface) must still
				// preserve Border.Frame on the palette shell and Selection.Border on the
				// active row rather than falling into OLED-only branches.
				if tc.flatBase {
					custom.Surface.Base = custom.Surface.Canvas
				} else if custom.Surface.Base == custom.Surface.Canvas {
					t.Fatalf("%s default Base unexpectedly equals Canvas", mode)
				}
				if tc.strokeElevation {
					custom.Traits.StrokeElevation = true
				}
				custom.Border.Frame = st.RGB(214, 92, 48)
				custom.Border.Floating = st.RGB(48, 168, 112)
				custom.Selection.Surface = st.RGB(52, 84, 128)
				custom.Selection.Border = st.RGB(224, 152, 40)
				tokSig := ui.NewSignal(&custom)

				s := commandpalette.State{Open: ui.NewSignal(true)}
				items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
				tt := tester(t, func() {
					theme.AdoptTokens(tokSig)
					commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands")})
				}, 700, 380)

				dlg, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
				if !ok {
					t.Fatal("missing open palette dialog")
				}
				img := tt.Image()
				wantFrame := opaquePixel(custom.Border.Frame)
				if got := img.RGBAAt(int(dlg.Bounds.X+dlg.Bounds.W/2), int(dlg.Bounds.Y)); !pixelWithinRounding(got, wantFrame) {
					t.Errorf("%s/%s custom panel border = %v, want Border.Frame %v", mode, tc.name, got, wantFrame)
				}

				row, ok := tt.AccessByRole(ui.RoleListItem, "Alpha")
				if !ok || !row.Selected {
					t.Fatalf("missing selected option Alpha: %+v", row)
				}
				wantSelBorder := opaquePixel(custom.Selection.Border)
				if got := img.RGBAAt(int(row.Bounds.X+row.Bounds.W/2), int(row.Bounds.Y)); !pixelWithinRounding(got, wantSelBorder) {
					t.Errorf("%s/%s custom opaque selection row border = %v, want Selection.Border %v", mode, tc.name, got, wantSelBorder)
				}
			})
		}
	}
}
