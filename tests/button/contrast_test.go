package button_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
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
