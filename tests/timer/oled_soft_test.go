package timer_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerOLEDSoftDistinctFromOutline(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	var softRect, outlineRect ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Row(c).Fill().Padding(20).Gap(16).AlignItems(ui.Start).Children(func() {
			softRect = timer.Timer(c, timer.Options{
				Label:    "Soft timer",
				Duration: 42 * time.Second,
				Variant:  timer.Soft,
			}).Bounds()
			outlineRect = timer.Timer(c, timer.Options{
				Label:    "Outline timer",
				Duration: 42 * time.Second,
				Variant:  timer.Outline,
			}).Bounds()
		})
	}, 360, 120)
	tt.Frame()
	img := tt.Image()

	softBg := img.RGBAAt(int(softRect.X+softRect.W/2), int(softRect.Y+3))
	outlineBg := img.RGBAAt(int(outlineRect.X+outlineRect.W/2), int(outlineRect.Y+3))
	wantBlack := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

	if outlineBg != wantBlack {
		t.Fatalf("OLED TimerOutline background = %v, want %v", outlineBg, wantBlack)
	}
	if softBg == outlineBg {
		t.Fatalf("OLED TimerSoft interior (%v) indistinguishable from TimerOutline (%v)", softBg, outlineBg)
	}
	if softBg.R < 0x10 || softBg.R > 0x26 {
		t.Fatalf("OLED TimerSoft background %v outside subdued charcoal range", softBg)
	}
}
