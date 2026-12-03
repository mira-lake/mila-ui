package meter_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMeterOLEDEmptyTracksUseSubduedCharcoal(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	want := tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
	wantRGBA := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}

	var barRect ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(20).Gap(16).Children(func() {
			barRect = meter.CapacityBar(c, meter.CapacityBarOptions{
				Label:        "Quota",
				Value:        20,
				Capacity:     100,
				ReduceMotion: true,
			}).Bounds()
		})
	}, 360, 120)
	tt.Frame()
	img := tt.Image()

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
