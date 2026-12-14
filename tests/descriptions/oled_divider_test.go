package descriptions_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsBorderedOLEDVerticalLabelDivider(t *testing.T) {
	items := []descriptions.DescriptionItem{
		{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
	}
	for _, hc := range []bool{false, true} {
		tok := theme.Resolve(theme.AppearanceBlack, hc)
		wantDivider := tok.Border.Subtle
		if hc {
			wantDivider = tok.Border.Base
		}
		wantDivRGBA := color.RGBA{R: wantDivider.R, G: wantDivider.G, B: wantDivider.B, A: 255}
		wantBlack := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				descriptions.Descriptions(items, descriptions.Options{
					Label:      prop.Str("Specs"),
					Bordered:   true,
					LabelWidth: 110,
				})
			})
		}, testkit.WithSize(480, 200), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}))

		h.Frame()
		img := h.Image()

		labelRect := h.MustFind("Model")
		valueRect := h.MustFind("Sol")

		// Label background stays pure OLED black (#000000).
		if got := img.RGBAAt(int(labelRect.X+4), int(labelRect.Y+4)); got != wantBlack {
			t.Fatalf("hc=%t OLED bordered label background = %v, want %v", hc, got, wantBlack)
		}

		// Between the label cell edge (~X+110) and value text, a 1px vertical column divider must be painted.
		midY := int(valueRect.Y + valueRect.H/2)
		foundDivider := false
		for x := int(labelRect.X + 90); x < int(valueRect.X); x++ {
			if img.RGBAAt(x, midY) == wantDivRGBA {
				foundDivider = true
				break
			}
		}
		if !foundDivider {
			t.Fatalf("hc=%t OLED bordered descriptions missing 1px vertical divider (%v) between label (%+v) and value (%+v)", hc, wantDivRGBA, labelRect, valueRect)
		}
	}
}
