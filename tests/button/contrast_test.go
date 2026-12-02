package button_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"time"
)

func TestPrimaryButtonBoundaryAcrossPresets(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					surround := tok.Surface.Inset
					switch tok.Mode {
					case theme.AppearanceDark:
						surround = tok.Surface.Raised
					case theme.AppearanceBlack:
						surround = tok.Surface.Canvas
					}
					checkPrimaryButtonBoundary(t, a, surround)
				})
			}
		}
	}
}

func TestPrimaryButtonBoundaryOnGraphiteEmberOverlay(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", highContrast), func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{
				Mode: theme.AppearanceDark, DarkPreset: theme.PresetGraphiteEmber, HighContrast: highContrast,
			})
			checkPrimaryButtonBoundary(t, a, a.Tokens().Surface.Overlay)
		})
	}
}

func checkPrimaryButtonBoundary(t *testing.T, a *theme.Appearance, surround ui.Color) {
	t.Helper()
	tok := a.Tokens()
	floor := theme.ContrastNonText
	if tok.HighContrast {
		floor = theme.ContrastNormalText
	}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, a)
		ui.Box(c).Fill().Background(surround).Center().Children(func() {
			button.Button(c, "Save", button.Options{Style: button.Style{Variant: button.Primary, ReduceMotion: true}})
		})
	}, 110, 70)
	r, ok := tt.Find("Save")
	if !ok {
		t.Fatal("missing primary action")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	check := func(state string, fill ui.Color) {
		t.Helper()
		p := tt.Image().RGBAAt(int(x), int(r.Y))
		edge := ui.RGB(p.R, p.G, p.B)
		if ratio := theme.ContrastRatio(edge, surround); ratio < floor {
			t.Errorf("%s edge contrast %.2f < %.2f", state, ratio, floor)
		}
		if theme.ContrastRatio(fill, surround) >= floor && edge != fill {
			t.Errorf("%s visible edge changed from fill %v to %v", state, fill, edge)
		}
	}
	check("rest", tok.Action.Primary)
	tt.Move(x, y)
	check("hovered", tok.Action.PrimaryHover)
	tt.Press(x, y)
	check("pressed", tok.Action.PrimaryPressed)
}

func TestSlidePrimaryPuckAndWakeContrast(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					// A solid center samples the glyph ink without antialiasing thin strokes.
					glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M5 5H19V19H5Z"/></svg>`))
					var confirmed, busy bool
					const label, ready, working = "Slide to confirm", "Ready", "Working"
					tt := ui.NewTester(func(c *ui.Context) {
						theme.Adopt(c, a)
						ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
							button.SlideConfirm(c, &confirmed, label, button.SlideConfirmOptions{
								Variant: button.SlidePrimary, Icon: glyph, ArmedIcon: glyph, Threshold: .98,
								ArmedLabel: ready, BusyLabel: working, Busy: busy,
							})
						})
					}, 360, 100)
					el, ok := tt.AccessByRole(ui.RoleSlider, label)
					if !ok {
						t.Fatal("missing slide control")
					}
					r := el.Bounds
					y := int(r.Y + r.H/2)
					const puckCenterInset = 33
					checkPuck := func(blend float32, x float32) ui.Color {
						t.Helper()
						img := tt.Image()
						ink, face := img.RGBAAt(int(x), y), img.RGBAAt(int(x)-15, y)
						color := ui.RGB(ink.R, ink.G, ink.B)
						floor := theme.ContrastNonText
						if highContrast {
							floor = theme.ContrastNormalText
						}
						if ratio := theme.ContrastRatio(color, ui.RGB(face.R, face.G, face.B)); ratio < floor-.06 {
							t.Errorf("armed blend %.2f: glyph contrast %.2f < %.2f (%v / %v)", blend, ratio, floor, ink, face)
						}
						return color
					}
					x := r.X + puckCenterInset
					rest := checkPuck(0, x)
					if o.DarkPreset == theme.PresetQuietNoir && accent.A == 0 && max(rest.R, rest.G, rest.B)-min(rest.R, rest.G, rest.B) > 3 {
						t.Errorf("monochrome theme has a tinted slide glyph: %v", rest)
					}
					if accent.A != 0 && (rest.R <= rest.G || rest.B <= rest.G) {
						t.Errorf("custom magenta accent lost its hue: %v", rest)
					}

					tt.Press(x, float32(y))
					// Traverse most of the track before the detent so the puck stays
					// under the sample while its fill and glyph animate.
					tt.Move(x+.975*(r.W-2*puckCenterInset), float32(y))
					tt.Move(r.X+r.W-5, float32(y))
					var elapsed time.Duration
					for _, blend := range []float32{0, .25, .35, .4, .5, .55, .75, 1} {
						at := time.Duration(float64(theme.DurationFast) * (1 - math.Cbrt(1-float64(blend))))
						tt.Advance(at - elapsed)
						tt.Frame()
						checkPuck(blend, r.X+r.W-puckCenterInset-3)
						elapsed = at
					}
					tt.Advance(theme.DurationNormal)
					checkLabel := func(text string) {
						t.Helper()
						b, ok := tt.Find(text)
						if !ok {
							t.Fatalf("missing wake label %q", text)
						}
						img := tt.Image()
						// Sample near the crest, clear of the end puck and lettering.
						crest := img.RGBAAt(int(r.X+r.W)-68, int(r.Y)+13)
						crestColor := ui.RGB(crest.R, crest.G, crest.B)
						if ratio := theme.ContrastRatio(tok.Action.OnPrimary, crestColor); ratio < theme.ContrastNormalText-.07 {
							t.Errorf("wake label %q has %.2f contrast against the crest", text, ratio)
						}
						if o.DarkPreset == theme.PresetQuietNoir && accent.A == 0 && max(crest.R, crest.G, crest.B)-min(crest.R, crest.G, crest.B) > 3 {
							t.Errorf("monochrome theme has a tinted wake crest: %v", crest)
						}
						if accent.A != 0 && (crest.R <= crest.G || crest.B <= crest.G) {
							t.Errorf("custom magenta crest lost its hue: %v", crest)
						}
						best := 1.0
						for x := int(b.X); x < int(b.X+b.W); x++ {
							bg := img.RGBAAt(x, int(r.Y)+13)
							for y := int(b.Y); y < int(b.Y+b.H); y++ {
								p := img.RGBAAt(x, y)
								best = max(best, theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), ui.RGB(bg.R, bg.G, bg.B)))
							}
						}
						if best < theme.ContrastNormalText-.07 {
							t.Errorf("wake label %q contrast %.2f", text, best)
						}
					}
					checkLabel(ready)
					tt.CancelPress()
					busy = true
					tt.Frame()
					tt.Advance(theme.DurationNormal)
					checkLabel(working)
				})
			}
		}
	}
}
