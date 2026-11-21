package timer_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerSemanticStatusSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := theme.TokensForAppearance(appearance)
				o := timer.TimerOptions{Label: "Countdown", Status: timer.Ending}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Padding(16).Children(func() {
						timer.Timer(c, o).AlignSelf(ui.Start)
					})
				}, 220, 90)
				assertSurface := func(ink ui.Color) {
					t.Helper()
					tolerance := 0
					if ink.A < 255 {
						// The software renderer and token compositor round blending separately.
						tolerance = 1
					}
					ink = theme.Composite(ink, tok.Surface.Canvas)
					node, ok := tt.AccessByRole(ui.RoleTimer, o.Label)
					if !ok {
						t.Fatal("missing timer")
					}
					r := node.Bounds
					x, y := int(r.X+r.W/2), int(r.Y+4)
					got := tt.Image().RGBAAt(x, y)
					want := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A}
					closeChannel := func(a, b uint8) bool { return int(max(a, b)-min(a, b)) <= tolerance }
					if got.A != want.A || !closeChannel(got.R, want.R) || !closeChannel(got.G, want.G) || !closeChannel(got.B, want.B) {
						t.Errorf("timer face = %v, want %v", got, want)
					}
				}
				assertSurface(tok.Status.Warning.Surface)
				o.Status = timer.Overdue
				tt.Frame()
				assertSurface(tok.Status.Danger.Surface)
				o.Disabled = true
				tt.Frame()
				assertSurface(tok.Disabled.Surface)
			})
		}
	}
}
