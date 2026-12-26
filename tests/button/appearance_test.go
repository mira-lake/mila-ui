package button_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPrimaryButtonTextContrastAcrossPointerStates(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
						button.Button("Save", button.Options{
							Style: button.Style{Variant: button.Primary},
						})
					})
				}, testkit.WithSize(240, 100), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         mode,
					HighContrast: highContrast,
				}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
				tok := tt.Tokens().Peek()
				r := tt.MustFind("Save")
				check := func(state string, want s.Color) {
					t.Helper()
					bg := tt.Image().RGBAAt(int(r.X+8), int(r.Y+8))
					if bg != buttonPixel(want) {
						t.Fatalf("%s: fill = %v, want %v", state, bg, want)
					}
					if contrast := theme.ContrastRatio(tok.Action.OnPrimary, want); contrast < theme.ContrastNormalText {
						t.Errorf("%s: label contrast = %.2f, want at least 4.5", state, contrast)
					}
				}
				check("idle", tok.Action.Primary)
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				tt.MoveTo(pt)
				check("hover", tok.Action.PrimaryHover)
				tt.Press(pt, 0)
				check("pressed", tok.Action.PrimaryPressed)
				tt.Release(pt)
			})
		}
	}
}

func TestOLEDButtonPointerEdgesStaySeparateFromFocus(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		for _, variant := range []button.Variant{button.Neutral, button.Quiet} {
			t.Run(fmt.Sprintf("highContrast=%t/variant=%d", highContrast, variant), func(t *testing.T) {
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						button.Button("Continue", button.Options{
							Style: button.Style{Variant: variant},
						})
					})
				}, testkit.WithSize(240, 100), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         theme.AppearanceBlack,
					HighContrast: highContrast,
				}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
				tok := tt.Tokens().Peek()
				r := tt.MustFind("Continue")
				x := r.X + r.W/2
				checkFace := func(wantFill, wantEdge s.Color) {
					t.Helper()
					img := tt.Image()
					if edge := img.RGBAAt(int(x), int(r.Y)); edge != buttonPixel(wantEdge) {
						t.Errorf("edge = %v, want %v", edge, wantEdge)
					}
					if fill := img.RGBAAt(int(x), int(r.Y+6)); fill != buttonPixel(wantFill) {
						t.Errorf("OLED face fill = %v, want %v", fill, wantFill)
					}
				}
				restFill, hoverFill, pressFill := tok.Surface.Canvas, tok.Action.SecondaryHover, tok.Action.SecondaryPressed
				restEdge, hoverEdge, pressEdge := tok.Border.Control, tok.Action.SecondaryBorderHover, tok.Action.SecondaryBorderPressed
				if variant == button.Quiet {
					restFill, hoverFill, pressFill = tok.Surface.Canvas, tok.Action.GhostHover, tok.Action.GhostPressed
					restEdge, hoverEdge, pressEdge = tok.Surface.Canvas, tok.Action.GhostHover, tok.Action.GhostPressed
					if highContrast {
						hoverEdge, pressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
					}
				}
				checkFace(restFill, restEdge)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Continue") {
					t.Fatal("button did not take keyboard focus")
				}
				img := tt.Image()
				matchingRingPixels := 0
				for y := int(r.Y) - 8; y < int(r.Y)-1; y++ {
					if img.RGBAAt(int(x), y) == buttonPixel(tok.Focus.Ring) {
						matchingRingPixels++
					}
				}
				if matchingRingPixels != int(tok.Focus.Width) {
					t.Fatalf("outer focus ring pixels = %d, want %g", matchingRingPixels, tok.Focus.Width)
				}
				checkFace(restFill, restEdge)
				pt := ui.Point{X: x, Y: r.Y + r.H/2}
				tt.MoveTo(pt)
				checkFace(hoverFill, hoverEdge)
				tt.Press(pt, 0)
				checkFace(pressFill, pressEdge)
				tt.Release(pt)
			})
		}
	}
}

func TestOLEDFaceOwnsNativeButtonPointerPaint(t *testing.T) {
	for _, styled := range []bool{false, true} {
		for _, variant := range []button.Variant{button.Neutral, button.Quiet} {
			t.Run(fmt.Sprintf("styled=%t/variant=%d", styled, variant), func(t *testing.T) {
				clicks := 0
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Selection.SurfacePressed) }),
					).Children(func() {
						var b ui.Element
						if styled {
							b = ui.Button("Continue")
						} else {
							b = ui.ButtonBase().Children(func() { ui.Text("Continue") })
						}
						button.StyleButton(b, button.Style{Variant: variant}).
							Label("Action").OnClick(func() { clicks++ })
					})
				}, testkit.WithSize(240, 100), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
				tok := tt.Tokens().Peek()
				r := tt.MustFind("Action")
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				check := func(state string, fill, edge s.Color) {
					t.Helper()
					img := tt.Image()
					if got := img.RGBAAt(int(pt.X), int(r.Y)); got != buttonPixel(edge) {
						t.Errorf("%s border = %v, want %v", state, got, edge)
					}
					if got := img.RGBAAt(int(pt.X), int(r.Y)+2); got != buttonPixel(fill) {
						t.Errorf("%s face = %v, want %v", state, got, fill)
					}
				}
				hoverFill, pressFill := tok.Action.SecondaryHover, tok.Action.SecondaryPressed
				hoverEdge, pressEdge := tok.Action.SecondaryBorderHover, tok.Action.SecondaryBorderPressed
				if variant == button.Quiet {
					hoverFill, pressFill = tok.Action.GhostHover, tok.Action.GhostPressed
					hoverEdge, pressEdge = tok.Action.GhostHover, tok.Action.GhostPressed
				}
				tt.MoveTo(pt)
				check("hover", hoverFill, hoverEdge)
				tt.Press(pt, 0)
				check("press", pressFill, pressEdge)
				tt.Release(pt)
				if clicks != 1 {
					t.Errorf("click count = %d, want 1", clicks)
				}
			})
		}
	}
}

func buttonPixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func TestSelectedToggleKeepsPointerFeedbackAndDisabledAppearance(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			on := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					button.ToggleButton(on, "Fast", button.Options{}).Disabled(disabled)
				})
			}, testkit.WithSize(240, 100), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			r := tt.MustFind("Fast")
			face := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+8), int(r.Y+8)) }
			idle := face()
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.MoveTo(pt)
			hover := face()
			tt.Press(pt, 0)
			pressed := face()
			if idle == hover || hover == pressed || idle == pressed {
				t.Fatalf("selected feedback missing: idle=%v hover=%v pressed=%v", idle, hover, pressed)
			}
			outside := ui.Point{X: 200, Y: 80}
			tt.MoveTo(outside)
			tt.Release(outside)
			if !on.Peek() {
				t.Fatal("cancelled press changed selection")
			}
			disabled.Set(true)
			tt.Frame()
			unavailable := face()
			tt.MoveTo(pt)
			tt.Press(pt, 0)
			if face() != unavailable || !on.Peek() {
				t.Fatal("disabled selected toggle responded to the pointer")
			}
			tt.Release(pt)
		})
	}
}

func TestBusyFaceHonorsExplicitAndInheritedDisable(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			busy := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			parentDisabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Disabled(parentDisabled).Children(func() {
					button.Button("Save", button.Options{
						Style: button.Style{
							Variant: button.Primary,
							Busy:    busy.Get,
						},
					}).Disabled(disabled)
				})
			}, testkit.WithSize(240, 100), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			r := tt.MustFind("Save")
			face := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+8), int(r.Y+8)) }
			idle := face()
			busy.Set(true)
			tt.Frame()
			if face() != idle {
				t.Fatal("busy dimmed an available action")
			}
			disabled.Set(true)
			tt.Frame()
			if face() == idle {
				t.Fatal("explicitly disabled busy action did not dim")
			}
			disabled.Set(false)
			parentDisabled.Set(true)
			tt.Frame()
			if face() == idle {
				t.Fatal("busy action ignored its disabled parent")
			}
			inherited := face()
			busy.Set(false)
			tt.Frame()
			if face() != inherited {
				t.Fatal("busy applied extra dimming inside a disabled parent")
			}
		})
	}
}

func TestPrimaryButtonBorderMatchesPrecomputedTokensAndSizeAlias(t *testing.T) {
	var sz theme.ControlSize = button.Small
	if sz != theme.ControlSmall || button.Medium != theme.ControlMedium || button.Large != theme.ControlLarge || button.Compact != theme.ControlCompact || button.Mini != theme.ControlMini {
		t.Fatal("button.Size constants diverged from theme.ControlSize")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						button.Button("Primary", button.Options{
							Style: button.Style{Variant: button.Primary, Size: sz},
						})
					})
				}, testkit.WithSize(200, 100), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         mode,
					HighContrast: hc,
				}), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))
				tok := tt.Tokens().Peek()
				r := tt.MustFind("Primary")
				topMid := func() color.RGBA {
					return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y))
				}
				toRGBA := func(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255} }
				if got, want := topMid(), toRGBA(tok.Action.PrimaryBorder); got != want {
					t.Fatalf("rest primary border = %v, want %v", got, want)
				}
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				tt.MoveTo(pt)
				if got, want := topMid(), toRGBA(tok.Action.PrimaryBorderHover); got != want {
					t.Fatalf("hover primary border = %v, want %v", got, want)
				}
				tt.Press(pt, 0)
				if got, want := topMid(), toRGBA(tok.Action.PrimaryBorderPressed); got != want {
					t.Fatalf("pressed primary border = %v, want %v", got, want)
				}
				tt.Release(ui.Point{})
			})
		}
	}
}
