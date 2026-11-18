package button_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPrimaryButtonTextContrastAcrossPointerStates(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() {
					button.Button(c, "Save", button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, ReduceMotion: true}})
				})
			}, 240, 100)
			r, _ := tt.Find("Save")
			check := func(state string) {
				t.Helper()
				bg := tt.Image().RGBAAt(int(r.X+8), int(r.Y+8))
				if contrast := 1.05 / (buttonLuminance(bg) + .05); contrast < 4.5 {
					t.Errorf("%s: white label contrast = %.2f, want at least 4.5", state, contrast)
				}
			}
			check("idle")
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			check("hover")
			tt.Press(r.X+r.W/2, r.Y+r.H/2)
			check("pressed")
			tt.Release(r.X+r.W/2, r.Y+r.H/2)
		})
	}
}

func buttonLuminance(c color.RGBA) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}

func TestSelectedToggleKeepsPointerFeedbackAndDisabledAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			on, disabled := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() {
					button.ToggleButton(c, &on, "Fast", button.ButtonOptions{Style: button.ButtonStyle{Disabled: disabled, ReduceMotion: true}})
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
					button.Button(c, "Save", button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, Busy: busy, Disabled: disabled, ReduceMotion: true}})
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
