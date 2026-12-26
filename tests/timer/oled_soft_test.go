package timer_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerOLEDSoftDistinctFromOutline(t *testing.T) {
	var softEl, outlineEl ui.Element
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(20), s.Gap(16), s.Align(s.Start)).Children(func() {
			softEl = timer.Timer(constDuration(42*time.Second), timer.Options{
				Label:   prop.Str("Soft timer"),
				Variant: timer.Soft,
			})
			outlineEl = timer.Timer(constDuration(42*time.Second), timer.Options{
				Label:   prop.Str("Outline timer"),
				Variant: timer.Outline,
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceBlack))
	tt.Frame()
	tok := tt.Tokens().Peek()
	softRect := softEl.Bounds()
	outlineRect := outlineEl.Bounds()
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
	wantSoft := color.RGBA{R: tok.Surface.ActivePill.R, G: tok.Surface.ActivePill.G, B: tok.Surface.ActivePill.B, A: 255}
	if softBg != wantSoft {
		t.Fatalf("OLED TimerSoft background = %v, want Surface.ActivePill %v", softBg, wantSoft)
	}
	if softBg.R < 0x10 || softBg.R > 0x40 {
		t.Fatalf("OLED TimerSoft background %v outside subdued charcoal range", softBg)
	}
}
