package pathpicker_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type pickerOverlay struct {
	name string
	role ui.Role
}

var pickerOverlays = []pickerOverlay{
	{"Dialog", ui.RoleDialog},
	{"Completion", ui.RolePopup},
	{"KeyboardHelp", ui.RoleTooltip},
	{"HoverHelp", ui.RoleTooltip},
}

type pickerHost struct {
	window     *ui.Theme
	appearance *theme.Appearance
}

func (p pickerOverlay) open(t *testing.T, host *pickerHost) *ui.Tester {
	t.Helper()
	state := pathpicker.NewState("~/workspaces")
	t.Cleanup(state.Close)
	load := newFakeFS().load(state)
	value, open := "~/workspaces/", true
	tt := newEnTester(func(c *ui.Context) {
		c.SetTheme(host.window)
		ui.Column(c).Fill().Padding(24).Background(ui.RGB(47, 104, 156)).Children(func() {
			opts := pathpicker.Options{Appearance: host.appearance, OnLoadDirectory: load, HomePath: "~", ReduceMotion: true}
			c.Key("picker")
			if p.role == ui.RoleDialog {
				pathpicker.PathPickerDialog(c, &open, state, pathpicker.DialogOptions{Options: opts})
			} else {
				pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{Options: opts})
			}
		})
	}, 820, 620)
	if p.role != ui.RoleDialog {
		focusOmnibar(t, tt)
		switch p.name {
		case "KeyboardHelp":
			tt.Key(0, ui.KeyF1)
		case "HoverHelp":
			button, ok := tt.AccessByRole(ui.RoleButton, "Navigation & Shortcuts")
			if !ok {
				t.Fatal("missing help trigger")
			}
			tt.Move(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
			tt.Advance(250 * time.Millisecond)
		}
	}
	return tt
}

func (p pickerOverlay) pixels(t *testing.T, tt *ui.Tester) (face, edge color.RGBA) {
	t.Helper()
	panel, ok := tt.AccessByRole(p.role, "")
	if !ok || panel.Bounds.W <= 0 || panel.Bounds.H <= 0 {
		t.Fatalf("%s is closed", p.name)
	}
	if p.role == ui.RoleTooltip && !tt.HasText("Move selection") {
		t.Fatal("missing shortcut help content")
	}
	// Sample the empty left gutter and the straight edge next to it.
	b := panel.Bounds
	x, y := int(b.X), int(b.Y+b.H/2)
	img := tt.Image()
	return img.RGBAAt(x+3, y), img.RGBAAt(x, y)
}

func opaquePixel(tint ui.Color) color.RGBA {
	return color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}
}

func TestOpenPickerIgnoresForeignAppearance(t *testing.T) {
	for _, p := range pickerOverlays {
		t.Run(p.name, func(t *testing.T) {
			light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, OverlayOpacity: .5, HighContrast: true})
			dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			otherLight := *light.Theme
			host := pickerHost{window: light.Theme, appearance: light}
			tt := p.open(t, &host)
			p.pixels(t, tt)

			for _, tc := range []struct {
				name    string
				window  *ui.Theme
				foreign *theme.Appearance
			}{
				{"dark with retained light", dark.Theme, light},
				{"light with dark", light.Theme, dark},
				{"black with light", black.Theme, light},
				{"equal light themes at different addresses", &otherLight, light},
			} {
				t.Run(tc.name, func(t *testing.T) {
					host.window, host.appearance = tc.window, tc.foreign
					tt.Frame()
					face, _ := p.pixels(t, tt)
					want := theme.TokensFor(tc.window).Surface.Overlay
					if face != opaquePixel(want) {
						t.Errorf("first frame after theme change: face = %v, want %v", face, want)
					}
					foreign := bytes.Clone(tt.Image().Pix)
					host.appearance = nil
					tt.Frame()
					p.pixels(t, tt)
					if !bytes.Equal(foreign, tt.Image().Pix) {
						t.Error("foreign appearance changed pixels compared with the window theme alone")
					}
				})
			}
		})
	}
}

func TestPickerOverlayMaterial(t *testing.T) {
	for _, p := range pickerOverlays {
		t.Run(p.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, OverlayOpacity: .5})
			host := pickerHost{window: app.Theme, appearance: app}
			tt := p.open(t, &host)
			face, _ := p.pixels(t, tt)
			app.Overlay = ui.RGB(30, 153, 82).Alpha(app.Options.OverlayOpacity)
			tt.Frame()
			tinted, _ := p.pixels(t, tt)
			if tinted == face {
				t.Errorf("changing the matched overlay tint left the face at %v", tinted)
			}
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			opaque, normalEdge := p.pixels(t, tt)
			want := opaquePixel(app.Overlay)
			if opaque != want {
				t.Errorf("reduced transparency face = %v, want %v", opaque, want)
			}
			if (tinted == want) != (p.name == "HoverHelp") {
				t.Errorf("half-opacity face = %v, opaque tint = %v", tinted, want)
			}
			options := app.Options
			options.HighContrast = true
			hc := theme.NewAppearance(options)
			hc.Overlay = app.Overlay
			host.window, host.appearance = hc.Theme, hc
			tt.Frame()
			_, edge := p.pixels(t, tt)
			border := hc.Tokens().Border.Floating
			if p.name == "HoverHelp" {
				border = hc.Tokens().Border.Base
			}
			if edge == normalEdge || edge != opaquePixel(border) {
				t.Errorf("normal edge = %v, high contrast = %v, want %v", normalEdge, edge, border)
			}

			tt.SetPreferences(ui.Preferences{})
			black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			black.Overlay = app.Overlay
			host.window, host.appearance = black.Theme, black
			tt.Frame()
			if face, _ := p.pixels(t, tt); face != (color.RGBA{A: 255}) {
				t.Errorf("matched OLED face = %v, want opaque black", face)
			}
		})
	}
}

func TestPickerOverlayOnlyTint(t *testing.T) {
	for _, p := range pickerOverlays {
		t.Run(p.name, func(t *testing.T) {
			host := pickerHost{window: theme.Theme(false)}
			tt := p.open(t, &host)
			tint := ui.RGB(24, 145, 96)
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				host.window = theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
				host.appearance = &theme.Appearance{Overlay: tint}
				tt.Frame()
				face, _ := p.pixels(t, tt)
				want := opaquePixel(tint)
				if mode == theme.AppearanceBlack {
					want = color.RGBA{A: 255}
				}
				if face != want {
					t.Errorf("%s overlay-only face = %v, want %v", mode, face, want)
				}

				plain := bytes.Clone(tt.Image().Pix)
				other := theme.AppearanceLight
				if mode == theme.AppearanceLight {
					other = theme.AppearanceDark
				}
				host.appearance.Options = theme.AppearanceOptions{Mode: other, HighContrast: true, OverlayOpacity: .5}
				tt.Frame()
				if !bytes.Equal(plain, tt.Image().Pix) {
					t.Errorf("%s used appearance options from a tint with no theme", mode)
				}
			}
		})
	}
}

func TestPathPickerIconTintAndContextMonochrome(t *testing.T) {
	renderBrowser := func(mode pathpicker.Mode, showFiles bool, tint theme.Tint, entries []pathpicker.Entry) []byte {
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		state.ApplyDirectoryResult(pathpicker.DirectoryResult{
			Path:    "~/workspaces",
			Status:  pathpicker.LoadReady,
			Entries: entries,
		})
		tt := newEnTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			pathpicker.Browser(c, state, pathpicker.Options{
				Mode:                     mode,
				ShowFilesInDirectoryMode: showFiles,
				IconTint:                 tint,
				Width:                    520,
				Height:                   280,
				HideFooter:               true,
				ReduceMotion:             true,
			})
		}, 540, 300)
		return bytes.Clone(tt.Image().Pix)
	}

	normal := []pathpicker.Entry{
		{Name: "mila-ui", IsDir: true},
		{Name: "main.go", IsDir: false},
	}
	mono := renderBrowser(pathpicker.ModeFile, false, theme.TintPercent(0), normal)
	def := renderBrowser(pathpicker.ModeFile, false, theme.Tint{}, normal)
	vivid := renderBrowser(pathpicker.ModeFile, false, theme.TintPercent(100), normal)
	if bytes.Equal(mono, def) || bytes.Equal(def, vivid) || bytes.Equal(mono, vivid) {
		t.Fatal("PathPicker Browser should reflect 0%, 40% default, and 100% IconTint")
	}

	// Context files in directory mode and disabled entries must remain 0% monochrome.
	mutedOnly := []pathpicker.Entry{
		{Name: "locked-dir", IsDir: true, Disabled: true},
		{Name: "main.go", IsDir: false},
	}
	ctxMono := renderBrowser(pathpicker.ModeDirectory, true, theme.TintPercent(0), mutedOnly)
	ctxVivid := renderBrowser(pathpicker.ModeDirectory, true, theme.TintPercent(100), mutedOnly)
	if !bytes.Equal(ctxMono, ctxVivid) {
		t.Fatal("disabled and context rows in PathPicker must remain 0% monochrome")
	}
}
