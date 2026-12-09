package button_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPrimaryButtonTextContrastAcrossPointerStates(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := a.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Children(func() {
						button.Button(c, "Save", button.Options{Style: button.Style{Variant: button.Primary, ReduceMotion: true}})
					})
				}, 240, 100)
				r, _ := tt.Find("Save")
				check := func(state string, want ui.Color) {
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
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				check("hover", tok.Action.PrimaryHover)
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
				check("pressed", tok.Action.PrimaryPressed)
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
			})
		}
	}
}

func TestOLEDButtonPointerEdgesStaySeparateFromFocus(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		for _, variant := range []button.Variant{button.Neutral, button.Quiet} {
			t.Run(fmt.Sprintf("highContrast=%t/variant=%d", highContrast, variant), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast})
				tok := a.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
						button.Button(c, "Continue", button.Options{Style: button.Style{Variant: variant, ReduceMotion: true}})
					})
				}, 240, 100)
				r, _ := tt.Find("Continue")
				x := r.X + r.W/2
				checkFace := func(wantEdge ui.Color) {
					t.Helper()
					img := tt.Image()
					if edge := img.RGBAAt(int(x), int(r.Y)); edge != buttonPixel(wantEdge) {
						t.Errorf("edge = %v, want %v", edge, wantEdge)
					}
					if fill := img.RGBAAt(int(x), int(r.Y+6)); fill != buttonPixel(tok.Surface.Canvas) {
						t.Errorf("OLED face has a non-black fill: %v", fill)
					}
				}
				rest, hover, press := tok.Border.Control, tok.Action.SecondaryBorderHover, tok.Action.SecondaryBorderPressed
				if variant == button.Quiet {
					rest, hover, press = tok.Surface.Canvas, tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
				}
				checkFace(rest)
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
				checkFace(rest)
				tt.Move(x, r.Y+r.H/2)
				checkFace(hover)
				tt.Press(x, r.Y+r.H/2)
				checkFace(press)
				tt.Release(x, r.Y+r.H/2)
			})
		}
	}
}

func TestOLEDFaceOwnsNativeButtonPointerPaint(t *testing.T) {
	for _, styled := range []bool{false, true} {
		for _, variant := range []button.Variant{button.Neutral, button.Quiet} {
			t.Run(fmt.Sprintf("styled=%t/variant=%d", styled, variant), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
				tok := a.Tokens()
				clicks := 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Background(tok.Surface.Pressed).Children(func() {
						var b ui.Element
						if styled {
							b = ui.Button(c, "Continue")
						} else {
							b = ui.ButtonBase(c).Children(func() { ui.Text(c, "Continue") })
						}
						button.StyleButton(c, b, button.Style{Variant: variant, ReduceMotion: true}).
							Label("Action").OnClick(func() { clicks++ })
					})
				}, 240, 100)
				r, ok := tt.Find("Action")
				if !ok {
					t.Fatal("missing styled button")
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				check := func(state string, edge ui.Color) {
					t.Helper()
					img := tt.Image()
					if got := img.RGBAAt(int(x), int(r.Y)); got != buttonPixel(edge) {
						t.Errorf("%s border = %v, want %v", state, got, edge)
					}
					if got := img.RGBAAt(int(x), int(r.Y)+2); got != (color.RGBA{A: 255}) {
						t.Errorf("%s face = %v, want opaque black", state, got)
					}
				}
				hover, pressed := tok.Action.SecondaryBorderHover, tok.Action.SecondaryBorderPressed
				if variant == button.Quiet {
					hover, pressed = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
				}
				tt.Move(x, y)
				check("hover", hover)
				tt.Press(x, y)
				check("press", pressed)
				tt.Release(x, y)
				if clicks != 1 {
					t.Errorf("click count = %d, want 1", clicks)
				}
			})
		}
	}
}

func buttonPixel(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func TestSelectedToggleKeepsPointerFeedbackAndDisabledAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			on, disabled := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() {
					button.ToggleButton(c, &on, "Fast", button.Options{Style: button.Style{Disabled: disabled, ReduceMotion: true}})
				})
			}, 240, 100)
			r, _ := tt.Find("Fast")
			face := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+8), int(r.Y+8)) }
			idle := face()
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Move(x, y)
			hover := face()
			tt.Press(x, y)
			pressed := face()
			if idle == hover || hover == pressed || idle == pressed {
				t.Fatalf("selected feedback missing: idle=%v hover=%v pressed=%v", idle, hover, pressed)
			}
			tt.Move(200, 80)
			tt.Release(200, 80)
			if !on {
				t.Fatal("cancelled press changed selection")
			}
			disabled = true
			tt.Frame()
			unavailable := face()
			tt.Move(x, y)
			tt.Press(x, y)
			if face() != unavailable || !on {
				t.Fatal("disabled selected toggle responded to the pointer")
			}
			tt.Release(x, y)
		})
	}
}

func TestBusyFaceHonorsExplicitAndInheritedDisable(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			busy, disabled, parentDisabled := false, false, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Disabled(parentDisabled).Children(func() {
					button.Button(c, "Save", button.Options{Style: button.Style{Variant: button.Primary, Busy: busy, Disabled: disabled, ReduceMotion: true}})
				})
			}, 240, 100)
			r, _ := tt.Find("Save")
			face := func() color.RGBA { return tt.Image().RGBAAt(int(r.X+8), int(r.Y+8)) }
			idle := face()
			busy = true
			tt.Frame()
			if face() != idle {
				t.Fatal("busy dimmed an available action")
			}
			disabled = true
			tt.Frame()
			if face() == idle {
				t.Fatal("explicitly disabled busy action did not dim")
			}
			disabled, parentDisabled = false, true
			tt.Frame()
			if face() == idle {
				t.Fatal("busy action ignored its disabled parent")
			}
			inherited := face()
			busy = false
			tt.Frame()
			if face() != inherited {
				t.Fatal("busy applied extra dimming inside a disabled parent")
			}
		})
	}
}

func TestPrimaryButtonBorderMatchesPrecomputedTokensAndSizeAlias(t *testing.T) {
	// Verify button.Size aliases theme.ControlSize seamlessly.
	var sz theme.ControlSize = button.Small
	if sz != theme.ControlSmall || button.Medium != theme.ControlMedium || button.Large != theme.ControlLarge || button.Compact != theme.ControlCompact || button.Mini != theme.ControlMini {
		t.Fatal("button.Size constants diverged from theme.ControlSize")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := app.Tokens()
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
						button.Button(c, "Primary", button.Options{
							Style: button.Style{Variant: button.Primary, Size: sz, ReduceMotion: true},
						})
					})
				}, 200, 100)
				r, ok := tt.Find("Primary")
				if !ok {
					t.Fatal("missing primary button")
				}
				topMid := func() color.RGBA {
					return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y))
				}
				toRGBA := func(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255} }
				if got, want := topMid(), toRGBA(tok.Action.PrimaryBorder); got != want {
					t.Fatalf("rest primary border = %v, want %v", got, want)
				}
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				if got, want := topMid(), toRGBA(tok.Action.PrimaryBorderHover); got != want {
					t.Fatalf("hover primary border = %v, want %v", got, want)
				}
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
				if got, want := topMid(), toRGBA(tok.Action.PrimaryBorderPressed); got != want {
					t.Fatalf("pressed primary border = %v, want %v", got, want)
				}
				tt.Release(0, 0)
			})
		}
	}
}
