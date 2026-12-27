package pathpicker_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type pickerOverlay struct {
	name string
	role ui.AccessRole
}

var pickerOverlays = []pickerOverlay{
	{"Dialog", ui.RoleDialog},
	{"Completion", ui.RolePopup},
	{"KeyboardHelp", ui.RoleTooltip},
	{"HoverHelp", ui.RoleTooltip},
}

type pickerHost struct {
	revision   *ui.Signal[int]
	appearance *theme.Appearance
	foreign    *theme.Appearance
	window     *ui.Theme
}

func (p pickerOverlay) open(t *testing.T, host *pickerHost) *ui.Tester {
	t.Helper()
	state := pathpicker.NewState("~/workspaces")
	t.Cleanup(state.Close)
	load := newFakeFS().load(state)
	value, open := ui.NewSignal("~/workspaces/"), ui.NewSignal(true)
	host.revision = ui.NewSignal(0)
	tt := newEnTester(t, func() {
		// The window and the picker have independent retained theme scopes.
		// Popovers and dialogs must inherit the scope of their anchor.
		theme.AdoptAppearance(func() *theme.Appearance {
			host.revision.Get()
			return host.foreign
		})
		theme.WithAppearance(func() *theme.Appearance {
			host.revision.Get()
			if host.appearance == nil {
				return &theme.Appearance{Theme: host.window, Overlay: theme.TokensFor(host.window).Surface.Overlay}
			}
			return host.appearance
		}, func() {

			theme.WithReducedMotion(ui.NewSignal(true), func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Background(s.RGB(47, 104, 156))).Children(func() {
					opts := pathpicker.Options{OnLoadDirectory: load, HomePath: prop.Str("~")}

					if p.role == ui.RoleDialog {
						pathpicker.PathPickerDialog(open, state, pathpicker.DialogOptions{Options: opts})
					} else {
						pathpicker.PathInput(value, state, pathpicker.InputOptions{Options: opts})
					}
				})
			}).Style(s.Size(s.Fill))
		}).Style(s.Size(s.Fill))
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
			tt.MoveTo(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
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

func opaquePixel(tint s.Color) color.RGBA {
	return color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}
}

func TestCreateConfirmLabelAndIconUseInfoInk(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		t.Run(fmt.Sprintf("%s/%s", preset.Mode, preset.Name), func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID})
			tok := a.Tokens()
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			load := newFakeFS().load(state)
			tt := newEnTester(t, func() {
				theme.AdoptOptions(ui.NewSignal(a.Options))
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					pathpicker.Browser(state, pathpicker.Options{
						CreatePolicy: pathpicker.CreateAuto, HomePath: prop.Str("~"), OnLoadDirectory: load,
						OnConfirm: func(pathpicker.ConfirmEvent) {},
					})
				})
			}, 780, 540)
			focusOmnibar(t, tt)
			tt.Type("new-folder")
			tt.Frame()
			cta, ok := tt.AccessByRole(ui.RoleButton, "Create & Select \"new-folder\"")
			if !ok || cta.Disabled {
				t.Fatalf("create and select action is unavailable: %+v", cta)
			}
			r := cta.Bounds
			ink := tok.Status.Info.OnFill
			if tok.Mode == theme.AppearanceBlack {
				ink = tok.Text.Primary
			}
			want := opaquePixel(ink)
			img := tt.Image()
			for _, part := range []struct {
				name   string
				x0, x1 float32
			}{{"icon", 11, 27}, {"label", 30, r.W - 10}} {
				found := false
				for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
					for x := int(r.X + part.x0); x < int(r.X+part.x1); x++ {
						found = found || img.RGBAAt(x, y) == want
					}
				}
				if !found {
					t.Errorf("create action %s is missing info ink %v", part.name, want)
				}
			}
			checkFace := func(fill s.Color) {
				t.Helper()
				if tok.Mode == theme.AppearanceBlack {
					fill = tok.Surface.Canvas
				}
				got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+3))
				if got != opaquePixel(fill) || theme.ContrastRatio(ink, fill) < theme.ContrastNormalText {
					t.Errorf("create fill = %v, want %v with readable ink %v", got, fill, ink)
				}
			}
			checkFace(tok.Status.Info.Fill)
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			checkFace(tok.Status.Info.FillHover)
			tt.PressButton(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 1)
			checkFace(tok.Status.Info.FillPressed)
		})
	}
}

func TestOpenPickerIgnoresForeignAppearance(t *testing.T) {
	for _, p := range pickerOverlays {
		t.Run(p.name, func(t *testing.T) {
			light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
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
					host.window, host.foreign, host.appearance = tc.window, tc.foreign, nil
					host.revision.Notify()
					tt.Frame()
					face, _ := p.pixels(t, tt)
					want := theme.TokensFor(tc.window).Surface.Overlay
					if face != opaquePixel(want) {
						t.Errorf("first frame after theme change: face = %v, want %v", face, want)
					}
					foreign := bytes.Clone(tt.Image().Pix)
					host.foreign = nil
					host.revision.Notify()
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
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent})
			host := pickerHost{window: app.Theme, appearance: app}
			tt := p.open(t, &host)
			face, _ := p.pixels(t, tt)
			app.Overlay = s.RGB(30, 153, 82).Alpha(float32(app.Overlay.A) / 255)
			host.revision.Notify()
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
				t.Errorf("translucent face = %v, opaque tint = %v", tinted, want)
			}
			options := app.Options
			options.HighContrast = true
			hc := theme.NewAppearance(options)
			hc.Overlay = app.Overlay
			host.window, host.appearance = hc.Theme, hc
			host.revision.Notify()
			tt.Frame()
			_, edge := p.pixels(t, tt)
			solid := *hc
			solid.Overlay = theme.WithAlpha8(hc.Overlay, 255)
			border := solid.TokensPtr().Border.Floating
			if edge == normalEdge || edge != opaquePixel(border) {
				t.Errorf("normal edge = %v, high contrast = %v, want %v", normalEdge, edge, border)
			}
			if ratio := theme.ContrastRatio(border, solid.Overlay); ratio < theme.ContrastNormalText {
				t.Errorf("opaque high-contrast border ratio = %.3f", ratio)
			}

			tt.SetPreferences(ui.Preferences{})
			_, originalEdge := p.pixels(t, tt)
			if want := opaquePixel(hc.TokensPtr().Border.Floating); originalEdge != want {
				t.Errorf("restored high-contrast border = %v, want %v", originalEdge, want)
			}
			black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			black.Overlay = app.Overlay
			host.window, host.appearance = black.Theme, black
			host.revision.Notify()
			tt.Frame()
			if face, _ := p.pixels(t, tt); face != (color.RGBA{A: 255}) {
				t.Errorf("matched OLED face = %v, want opaque black", face)
			}
		})
	}
}

func TestPickerScopedOverlayTint(t *testing.T) {
	for _, p := range pickerOverlays {
		t.Run(p.name, func(t *testing.T) {
			host := pickerHost{window: theme.Theme(false)}
			tt := p.open(t, &host)
			tint := s.RGB(24, 145, 96)
			for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
				host.window = theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
				host.appearance = &theme.Appearance{Theme: host.window, Overlay: tint}
				host.revision.Notify()
				tt.Frame()
				face, _ := p.pixels(t, tt)
				want := opaquePixel(tint)
				if mode == theme.AppearanceBlack {
					want = color.RGBA{A: 255}
				}
				if face != want {
					t.Errorf("%s scoped overlay face = %v, want %v", mode, face, want)
				}

				host.appearance = nil
				host.revision.Notify()
				tt.Frame()
				face, _ = p.pixels(t, tt)
				if face != opaquePixel(theme.TokensFor(host.window).Surface.Overlay) {
					t.Fatalf("%s retained a discarded overlay", mode)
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
		tt := newEnTester(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				pathpicker.Browser(state, pathpicker.Options{
					Mode:                     mode,
					ShowFilesInDirectoryMode: showFiles,
					IconTint:                 tint,
					Width:                    520,
					Height:                   280,
					HideFooter:               true,
				})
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

func TestBreadcrumbCurrentSegmentUsesContrastCorrectedPrimaryText(t *testing.T) {
	custom := *theme.Theme(false)
	custom.Text = s.RGB(223, 223, 223)
	wantTokens := theme.TokensFor(&custom)
	if wantTokens.Text.Primary == custom.Text {
		t.Fatalf("expected light theme contrast correction to adjust %v", custom.Text)
	}

	activeTheme := ui.NewSignal(theme.Theme(true))
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	load := newFakeFS().load(state)
	tt := newEnTester(t, func() {
		ui.Themed(activeTheme).Style(s.Size(s.Fill)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				pathpicker.Browser(state, pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: load,
					HideFooter:      true,
				})
			})
		})
	}, 780, 540)

	// Switch dynamically from dark theme to the custom light theme with low-contrast raw Text.
	activeTheme.Set(&custom)
	tt.Frame()
	tt.Frame()

	cur, ok := tt.AccessByRole(ui.RoleButton, "workspaces")
	if !ok {
		t.Fatal("missing current directory breadcrumb button")
	}
	if cur.Current != ui.CurrentPage {
		t.Fatalf("current breadcrumb Current = %v, want CurrentPage", cur.Current)
	}
	img := tt.Image()
	r := cur.Bounds
	bg := img.RGBAAt(int(r.X+2), int(r.Y+2))
	darkest := bg
	minLum := theme.RelativeLuminance(s.RGB(bg.R, bg.G, bg.B))
	for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
		for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
			px := img.RGBAAt(x, y)
			lum := theme.RelativeLuminance(s.RGB(px.R, px.G, px.B))
			if lum < minLum {
				minLum = lum
				darkest = px
			}
		}
	}
	gotInk := s.RGB(darkest.R, darkest.G, darkest.B)
	bgColor := s.RGB(bg.R, bg.G, bg.B)
	if cr := theme.ContrastRatio(gotInk, bgColor); cr < theme.ContrastNormalText {
		t.Fatalf("current breadcrumb ink %v on %v has contrast %.2f, want >= %.1f (corrected token Text.Primary=%v, raw=%v)",
			darkest, bg, cr, theme.ContrastNormalText, wantTokens.Text.Primary, custom.Text)
	}
	wantLum := theme.RelativeLuminance(wantTokens.Text.Primary)
	if minLum > wantLum+0.05 {
		t.Fatalf("current breadcrumb darkest glyph pixel %v (lum %.3f) is lighter than contrast-corrected Text.Primary %v (lum %.3f)",
			darkest, minLum, wantTokens.Text.Primary, wantLum)
	}
}
