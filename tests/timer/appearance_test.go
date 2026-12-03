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
				tok := appearance.Tokens()
				o := timer.Options{Label: "Countdown", Status: timer.Ending}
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
				wantWarn := tok.Status.Warning.Surface
				wantDanger := tok.Status.Danger.Surface
				if mode == theme.AppearanceBlack {
					wantWarn = tok.Surface.Canvas.Mix(tok.Text.Primary, .10)
					wantDanger = wantWarn
				}
				assertSurface(wantWarn)
				o.Status = timer.Overdue
				tt.Frame()
				assertSurface(wantDanger)
				o.Disabled = true
				tt.Frame()
				assertSurface(tok.Disabled.Surface)
			})
		}
	}
}

func TestRelativeTimeHighContrastDetailPerimeter(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{HighContrast: true})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		ui.Column(c).Fill().Padding(16).Children(func() {
			timer.RelativeTime(c, timer.RelativeTimeOptions{Label: "Event"})
		})
	}, 360, 260)
	if err := tt.Click("Event"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	edge := theme.TokensFor(a.Theme).Border.Floating
	img := tt.Image()
	longest := 0
	for y := 42; y < img.Bounds().Dy(); y++ {
		run := 0
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if p.R == edge.R && p.G == edge.G && p.B == edge.B {
				run++
				longest = max(longest, run)
			} else {
				run = 0
			}
		}
	}
	if longest < 40 {
		t.Fatalf("longest floating perimeter span = %d pixels", longest)
	}
}
