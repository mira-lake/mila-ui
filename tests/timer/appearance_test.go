package timer_test

import (
	"fmt"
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

func TestTimerSemanticStatusSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
				statusSig := ui.NewSignal(timer.Ending)
				disabledSig := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						timer.Timer(nil, timer.Options{
							Label:  prop.Str("Countdown"),
							Status: statusSig.Get,
						}).Style(s.AlignSelf(s.Start)).Disabled(disabledSig)
					})
				}, testkit.WithSize(220, 90), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         mode,
					HighContrast: highContrast,
				}))
				tok := tt.Tokens().Peek()
				assertSurface := func(ink s.Color) {
					t.Helper()
					tolerance := 0
					if ink.A < 255 {
						// The software renderer and token compositor round blending separately.
						tolerance = 1
					}
					ink = theme.Composite(ink, tok.Surface.Canvas)
					node, ok := tt.AccessByRole(ui.RoleTimer, "Countdown")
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
					wantWarn = tok.Surface.ActivePill
					wantDanger = wantWarn
				}
				assertSurface(wantWarn)
				statusSig.Set(timer.Overdue)
				tt.Frame()
				assertSurface(wantDanger)
				disabledSig.Set(true)
				tt.Frame()
				assertSurface(tok.Disabled.Surface)
			})
		}
	}
}

func TestTimerDynamicThemedSubtree(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	subTheme := ui.NewSignal(lightApp.Theme)

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Padding(16)).Children(func() {
			timer.Timer(nil, timer.Options{
				Label:  prop.Str("ThemedTimer"),
				Status: constStatus(timer.Ending),
			}).Style(s.AlignSelf(s.Start))
		})
	}, testkit.WithSize(220, 90), testkit.WithMode(theme.AppearanceLight))

	node := tt.MustAccessByRole(ui.RoleTimer, "ThemedTimer")
	x, y := int(node.Bounds.X+node.Bounds.W/2), int(node.Bounds.Y+4)
	lightPx := tt.Image().RGBAAt(x, y)

	subTheme.Set(darkApp.Theme)
	tt.Frame()
	_ = tt.Image()
	tt.Frame()
	darkPx := tt.Image().RGBAAt(x, y)

	if lightPx == darkPx {
		t.Fatalf("Timer did not follow dynamic ui.Themed(signal) switch: light=%v dark=%v", lightPx, darkPx)
	}
}

func TestRelativeTimeHighContrastDetailPerimeter(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			timer.RelativeTime(nil, nil, timer.RelativeTimeOptions{Label: prop.Str("Event")})
		})
	}, testkit.WithSize(360, 260), testkit.WithAppearanceOptions(theme.AppearanceOptions{HighContrast: true}))
	if err := tt.Click("Event"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	edge := tt.Tokens().Peek().Border.Floating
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

func TestTimerThreeThemeTextContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, st := range []struct {
				name   string
				status timer.Status
			}{
				{"running", timer.Running},
				{"ending", timer.Ending},
				{"overdue", timer.Overdue},
			} {
				t.Run(fmt.Sprintf("%s/hc=%t/%s", mode, hc, st.name), func(t *testing.T) {
					var pill ui.Element
					tt := testkit.NewCanvas(t, func() {
						ui.Column().Style(s.Padding(16)).Children(func() {
							pill = timer.Timer(constDuration(90*time.Second), timer.Options{
								Label:   prop.Str("Contrast timer"),
								Variant: timer.Soft,
								Status:  constStatus(st.status),
							}).Style(s.AlignSelf(s.Start))
						})
					}, testkit.WithSize(240, 90), testkit.WithAppearanceOptions(theme.AppearanceOptions{
						Mode:         mode,
						HighContrast: hc,
					}), testkit.WithReduceMotion(true))
					tt.Frame()

					r := pill.Bounds()
					img := tt.Image()
					bg := img.RGBAAt(int(r.X+r.W/2), int(r.Y+3))
					inset := ui.Rect{X: r.X + 4, Y: r.Y + 4, W: max(1, r.W-8), H: max(1, r.H-8)}
					if peak := testkit.PeakContrast(img, tt.PixelRect(inset), bg); peak < theme.ContrastNormalText {
						t.Errorf("timer %s text peak contrast = %.2f:1 on bg %v, want >= %.1f:1", st.name, peak, bg, theme.ContrastNormalText)
					}
				})
			}
		}
	}
}
