package meter_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMeterOLEDEmptyTracksUseSubduedCharcoal(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	want := tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
	wantRGBA := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}

	var barEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
			barEl = meter.CapacityBar(20.0, 100.0, meter.CapacityBarOptions{
				Label: prop.Str("Quota"),
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.Frame()
	barRect := barEl.Bounds()
	img := h.Image()

	// Sample the unfilled trailing region of the bar (around 80% along the track).
	probeX := int(barRect.X + barRect.W*0.8)
	foundSubdued := false
	for y := int(barRect.Y); y < int(barRect.Y+barRect.H); y++ {
		if img.RGBAAt(probeX, y) == wantRGBA {
			foundSubdued = true
			break
		}
	}
	if !foundSubdued {
		t.Fatalf("OLED CapacityBar unfilled track did not paint subdued charcoal %v in column x=%d (bar=%+v)", wantRGBA, probeX, barRect)
	}
}
