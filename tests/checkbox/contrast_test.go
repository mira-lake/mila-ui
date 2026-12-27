package checkbox_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIconCheckboxTooltipInversePerimeter(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				const label = "Favorite"
				checked := ui.NewSignal(false)
				h := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						checkbox.IconCheckbox(checked, checkbox.IconCheckboxOptions{Label: prop.Str(label)})
					})
				}, testkit.WithSize(200, 144), testkit.WithAppearanceOptions(o))

				tok := h.Tokens().Peek()
				r := checkboxAccess(t, h, label).Bounds
				h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				h.Advance(time.Second)
				tip, ok := h.AccessByRole(ui.RoleTooltip, label)
				if !ok {
					t.Fatal("hover did not show the tooltip")
				}
				edge, bounds := tok.Surface.Inverse, tip.Bounds
				px := h.Image().RGBAAt(int(bounds.X+bounds.W/2), int(math.Round(float64(bounds.Y))))
				want := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}
				if px != want || theme.ContrastRatio(edge, tok.Surface.Canvas) < theme.ContrastNonText {
					t.Errorf("tooltip edge pixel %v, want contrasting inverse face %v", px, want)
				}
			})
		}
	}
}
