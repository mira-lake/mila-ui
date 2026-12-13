package button_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPrimaryButtonBoundaryAcrossPresets(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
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
					checkPrimaryButtonBoundary(t, o, surround)
				})
			}
		}
	}
}

func TestPrimaryButtonBoundaryOnGraphiteEmberOverlay(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", highContrast), func(t *testing.T) {
			o := theme.AppearanceOptions{
				Mode: theme.AppearanceDark, DarkPreset: theme.PresetGraphiteEmber, HighContrast: highContrast,
			}
			a := theme.NewAppearance(o)
			checkPrimaryButtonBoundary(t, o, a.Tokens().Surface.Overlay)
		})
	}
}

func checkPrimaryButtonBoundary(t *testing.T, o theme.AppearanceOptions, surround s.Color) {
	t.Helper()
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(surround), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			button.Button("Save", button.Options{
				Style: button.Style{Variant: button.Primary},
			})
		})
	}, testkit.WithSize(110, 70), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(o.HighContrast), testkit.WithReduceMotion(true))
	tok := tt.Tokens().Peek()
	floor := theme.ContrastNonText
	if tok.HighContrast {
		floor = theme.ContrastNormalText
	}
	r := tt.MustFind("Save")
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	check := func(state string, fill s.Color) {
		t.Helper()
		p := tt.Image().RGBAAt(int(pt.X), int(r.Y))
		edge := s.RGB(p.R, p.G, p.B)
		if ratio := theme.ContrastRatio(edge, surround); ratio < floor {
			t.Errorf("%s edge contrast %.2f < %.2f", state, ratio, floor)
		}
		if theme.ContrastRatio(fill, surround) >= floor && edge != fill {
			t.Errorf("%s visible edge changed from fill %v to %v", state, fill, edge)
		}
	}
	check("rest", tok.Action.Primary)
	tt.MoveTo(pt)
	check("hovered", tok.Action.PrimaryHover)
	tt.Press(pt, 0)
	check("pressed", tok.Action.PrimaryPressed)
	tt.Release(pt)
}

func TestSlidePrimaryPuckAndWakeContrast(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	// A solid center samples the glyph ink without antialiasing thin strokes.
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M5 5H19V19H5Z"/></svg>`))
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					confirmed := ui.NewSignal(false)
					busy := ui.NewSignal(false)
					const label, ready, working = "Slide to confirm", "Ready", "Working"
					tt := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Box().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							glyphFn := func() *ui.SVG { return glyph }
							button.SlideConfirm(confirmed, label, button.SlideConfirmOptions{
								Variant: button.SlidePrimary, Icon: glyphFn, ArmedIcon: glyphFn, Threshold: .98,
								ArmedLabel: prop.Str(ready), BusyLabel: prop.Str(working), Busy: busy.Get,
							})
						})
					}, testkit.WithSize(360, 100), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(highContrast))
					tok := tt.Tokens().Peek()
					el := tt.MustAccessByRole(ui.RoleSlider, label)
					r := el.Bounds
					y := int(r.Y + r.H/2)
					const puckCenterInset = 33
					checkPuck := func(blend float32, x float32) s.Color {
						t.Helper()
						img := tt.Image()
						ink, face := img.RGBAAt(int(x), y), img.RGBAAt(int(x)-15, y)
						col := s.RGB(ink.R, ink.G, ink.B)
						floor := theme.ContrastNonText
						if highContrast {
							floor = theme.ContrastNormalText
						}
						if ratio := theme.ContrastRatio(col, s.RGB(face.R, face.G, face.B)); ratio < floor-.06 {
							t.Errorf("armed blend %.2f: glyph contrast %.2f < %.2f (%v / %v)", blend, ratio, floor, ink, face)
						}
						return col
					}
					x := r.X + puckCenterInset
					rest := checkPuck(0, x)
					if o.DarkPreset == theme.PresetQuietNoir && accent.A == 0 && max(rest.R, rest.G, rest.B)-min(rest.R, rest.G, rest.B) > 3 {
						t.Errorf("monochrome theme has a tinted slide glyph: %v", rest)
					}
					if accent.A != 0 && (rest.R <= rest.G || rest.B <= rest.G) {
						t.Errorf("custom magenta accent lost its hue: %v", rest)
					}

					tt.Press(ui.Point{X: x, Y: float32(y)}, 0)
					// Traverse most of the track before the detent so the puck stays
					// under the sample while its fill and glyph animate.
					tt.MoveTo(ui.Point{X: x + .975*(r.W-2*puckCenterInset), Y: float32(y)})
					tt.MoveTo(ui.Point{X: r.X + r.W - 5, Y: float32(y)})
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
						b := tt.MustFind(text)
						img := tt.Image()
						// Sample near the crest, clear of the end puck and lettering.
						crest := img.RGBAAt(int(r.X+r.W)-68, int(r.Y)+13)
						crestColor := s.RGB(crest.R, crest.G, crest.B)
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
						for sx := int(b.X); sx < int(b.X+b.W); sx++ {
							bg := img.RGBAAt(sx, int(r.Y)+13)
							for sy := int(b.Y); sy < int(b.Y+b.H); sy++ {
								p := img.RGBAAt(sx, sy)
								best = max(best, theme.ContrastRatio(s.RGB(p.R, p.G, p.B), s.RGB(bg.R, bg.G, bg.B)))
							}
						}
						if best < theme.ContrastNormalText-.07 {
							t.Errorf("wake label %q contrast %.2f", text, best)
						}
					}
					checkLabel(ready)
					tt.CancelPress()
					busy.Set(true)
					tt.Frame()
					tt.Advance(theme.DurationNormal)
					checkLabel(working)
				})
			}
		}
	}
}
