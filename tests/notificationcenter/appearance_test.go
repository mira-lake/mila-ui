package notificationcenter_test

import (
	"bytes"
	"image/color"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type centerWindow struct {
	appearance *theme.Appearance
	host       *ui.Theme
	refresh    *ui.Signal[int]
}

func (w *centerWindow) open(t *testing.T) *ui.Tester {
	t.Helper()
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	if err := s.SetItems([]notificationcenter.Item{
		{ID: "new", Title: "New update", Detail: "Update details"},
		{ID: "read", Title: "Previous update", Read: true},
	}); err != nil {
		t.Fatal(err)
	}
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
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Style(st.Align(st.End)).Style(st.Background(st.RGB(48, 96, 160))).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{})
		})
	}, 520, 440, true)
}

func panelBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	popup, ok := tt.AccessByRole(ui.RolePopup, "通知")
	if !ok {
		t.Fatal("missing open notification center")
	}
	return popup.Bounds
}

// panelPixel reads the midpoint of the top border or the empty padding below it.
func panelPixel(t *testing.T, tt *ui.Tester, inset int) color.RGBA {
	t.Helper()
	r := panelBounds(t, tt)
	return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)+inset)
}

func opaquePixel(c st.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func assertDefaultFrame(t *testing.T, tt, control *ui.Tester, host *ui.Theme, frame string) {
	t.Helper()
	if got, want := panelPixel(t, tt, 5), opaquePixel(theme.TokensFor(host).Surface.Overlay); got != want {
		t.Fatalf("%s: panel face = %v, want %v", frame, got, want)
	}
	if !bytes.Equal(tt.Image().Pix, control.Image().Pix) {
		t.Fatalf("%s: frame differs from the nil appearance", frame)
	}
}

func TestCenterIgnoresMismatchedAppearance(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
	glass.Theme.FocusRingWidth = 1
	otherLight := *glass.Theme
	for _, tc := range []struct {
		name string
		host *ui.Theme
		app  *theme.Appearance
	}{
		{"dark with light", dark.Theme, light},
		{"light with dark", light.Theme, dark},
		{"black with light", black.Theme, light},
		{"equal theme at different address", &otherLight, glass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := (&centerWindow{host: tc.host, appearance: tc.app}).open(t)
			control := (&centerWindow{host: tc.host}).open(t)
			assertDefaultFrame(t, tt, control, tc.host, "open")
			for _, step := range []struct {
				button                     string
				readVisible, detailVisible bool
			}{
				{"未读", false, false},
				{"New update", false, true},
				{"全部", true, true},
			} {
				click(t, tt, step.button)
				click(t, control, step.button)
				if _, ok := tt.AccessByRole(ui.RoleButton, "Previous update"); ok != step.readVisible {
					t.Fatalf("after %q: read row visible = %t, want %t", step.button, ok, step.readVisible)
				}
				if got := tt.HasText("Update details"); got != step.detailVisible {
					t.Fatalf("after %q: detail visible = %t, want %t", step.button, got, step.detailVisible)
				}
				assertDefaultFrame(t, tt, control, tc.host, step.button)
			}
		})
	}
}

func TestOpenCenterFollowsWindowTheme(t *testing.T) {
	glass := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent})
	window := centerWindow{host: glass.Theme, appearance: glass}
	reference := centerWindow{host: glass.Theme}
	tt, control := window.open(t), reference.open(t)
	click(t, tt, "New update")
	click(t, control, "New update")
	if !tt.HasText("Update details") {
		t.Fatal("missing expanded detail before theme change")
	}
	if panelPixel(t, tt, 5) == panelPixel(t, control, 5) {
		t.Fatal("matched translucent panel painted the default opaque face")
	}
	window.host = theme.Theme(true)
	window.refresh.Update(func(i int) int { return i + 1 })
	reference.host = window.host
	reference.refresh.Update(func(i int) int { return i + 1 })
	tt.Frame()
	control.Frame()
	assertDefaultFrame(t, tt, control, window.host, "first frame after theme change")
	if !tt.HasText("Update details") {
		t.Fatal("expanded detail disappeared on theme change")
	}
}

func TestCenterScopedOverlay(t *testing.T) {
	tint := &theme.Appearance{Overlay: st.RGB(38, 152, 108)}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			host := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
			tint.Theme = host
			// Distinguish the window's text from the stock theme even in Light.
			host.Text = host.Text.Mix(tint.Overlay, .25)
			window := centerWindow{host: host, appearance: tint}
			tt := window.open(t)
			control := (&centerWindow{host: host}).open(t)
			if mode == theme.AppearanceBlack {
				assertDefaultFrame(t, tt, control, host, "OLED scoped overlay")
				r := panelBounds(t, tt)
				tok := theme.TokensFor(host)
				restEdge := tok.OLEDFrameBorder(theme.OLEDFrameRest)
				assertCenterPixel(t, tt.Image(), int(r.X+tok.Radius.Panel+4), int(r.Y), restEdge, "OLED near-corner border")
				assertCenterPixel(t, tt.Image(), int(r.X+r.W/2), int(r.Y), restEdge, "OLED perimeter")
				tt.SetPreferences(ui.Preferences{HighContrast: true})
				r = panelBounds(t, tt)
				hcEdge := theme.Resolve(theme.AppearanceBlack, true).OLEDFrameBorder(theme.OLEDFrameRest)
				assertCenterPixel(t, tt.Image(), int(r.X+tok.Radius.Panel+4), int(r.Y), hcEdge, "OLED high contrast near-corner border")
				assertCenterPixel(t, tt.Image(), int(r.X+r.W/2), int(r.Y), hcEdge, "OLED high contrast perimeter")
				return
			}
			if got, want := panelPixel(t, tt, 5), opaquePixel(tint.Overlay); got != want {
				t.Errorf("scoped overlay face = %v, want %v", got, want)
			}
			window.appearance = &theme.Appearance{Theme: host, Overlay: theme.TokensFor(host).Surface.Overlay}
			window.refresh.Update(func(i int) int { return i + 1 })
			tt.Frame()
			assertDefaultFrame(t, tt, control, host, "scoped overlay with the window fill")
		})
	}
}

func TestCenterMatchedAppearancePreferences(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			glass := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
			window := centerWindow{host: glass.Theme, appearance: glass}
			tt := window.open(t)
			translucent := panelPixel(t, tt, 5)
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			if got, want := panelPixel(t, tt, 5), opaquePixel(glass.Overlay); got != want || got == translucent {
				t.Fatalf("reduced transparency face = %v, want %v (translucent %v)", got, want, translucent)
			}
			adopted := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true})
			tt.SetPreferences(ui.Preferences{HighContrast: true, ReduceTransparency: true})
			if got, want := panelPixel(t, tt, 0), opaquePixel(adopted.Tokens().Border.Strong); got != want {
				t.Errorf("system high contrast border = %v, want %v", got, want)
			}
			tt.SetPreferences(ui.Preferences{})
			if got := panelPixel(t, tt, 5); got != translucent {
				t.Errorf("restored translucent face = %v, want %v", got, translucent)
			}

			// The host customizes the native focus ring independently of high contrast.
			adopted.Theme.FocusRingWidth = 1
			window.host, window.appearance = adopted.Theme, adopted
			window.refresh.Update(func(i int) int { return i + 1 })
			tt.Frame()
			if got, want := panelPixel(t, tt, 0), opaquePixel(adopted.Tokens().Border.Strong); got != want {
				t.Errorf("adopted high contrast border = %v, want %v", got, want)
			}
		})
	}
}
