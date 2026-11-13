package gauge_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
	"testing"
	"time"
)

func TestGaugePaintOnlyRetargetAndSettled(t *testing.T) {
	value, builds := 67.0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(themeui.Theme(false))
		gaugecore.Gauge(c, gaugecore.GaugeOptions{Label: "Usage", Value: value, Thresholds: []gaugecore.GaugeThreshold{{From: 0, Label: "Normal"}, {From: 70, Label: "High", Tone: gaugecore.GaugeWarning}}})
	}, 240, 240)
	a, ok := tt.AccessByRole(ui.RoleMeter, "Usage")
	if !ok || a.Value != "67% · Normal" || a.Focusable {
		t.Fatalf("incorrect meter fact: %+v", a)
	}
	before, pixels := builds, bytes.Clone(tt.Image().Pix)
	tt.Advance(150 * time.Millisecond)
	if bytes.Equal(pixels, tt.Image().Pix) || before != builds {
		t.Fatal("animation should change pixels without rebuilding")
	}
	value = 95
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleMeter, "Usage")
	if a.Value != "95% · High" {
		t.Fatal("accessible reading must expose current host fact")
	}
	tt.Advance(120 * time.Millisecond)
	value = 20
	tt.Frame()
	tt.Advance(time.Second)
	final := bytes.Clone(tt.Image().Pix)
	before = builds
	tt.Advance(5 * time.Second)
	if !bytes.Equal(final, tt.Image().Pix) || before != builds || value != 20 {
		t.Fatal("settled meter must neither repaint motion nor change host data")
	}
}
func TestGaugeInvalidUnknownAndZero(t *testing.T) {
	cases := []struct {
		name  string
		o     gaugecore.GaugeOptions
		want  string
		known bool
	}{
		{"zero", gaugecore.GaugeOptions{}, "0%", true},
		{"clamp", gaugecore.GaugeOptions{Value: 150}, "100%", true},
		{"units", gaugecore.GaugeOptions{Value: 36, Min: -20, Max: 120, Unit: "°C", Decimals: 1}, "36.0°C", true},
		{"nan", gaugecore.GaugeOptions{Value: math.NaN()}, "", false},
		{"infinity", gaugecore.GaugeOptions{Value: math.Inf(1)}, "", false},
		{"bounds", gaugecore.GaugeOptions{Min: 5, Max: 5}, "", false},
		{"reverse", gaugecore.GaugeOptions{Min: 20, Max: 10}, "", false},
		{"unknown", gaugecore.GaugeOptions{Unknown: true}, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.o.Label = "Reading"
			tc.o.ReduceMotion = true
			tt := ui.NewTester(func(c *ui.Context) { gaugecore.Gauge(c, tc.o) }, 240, 240)
			a, ok := tt.AccessByRole(ui.RoleMeter, "Reading")
			if tc.known {
				if !ok || a.Value != tc.want {
					t.Fatalf("wrong reading: %+v", a)
				}
			} else {
				if ok {
					t.Fatal("unavailable data must not claim a numerical meter")
				}
				a, ok = tt.AccessByRole(ui.RoleGroup, "Reading")
				if !ok || a.Value == "" {
					t.Fatal("unavailable reading needs a named state")
				}
			}
			before := bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("static reading animated")
			}
		})
	}
}
func TestGaugeCompactStableBoundsAndIndependentWindows(t *testing.T) {
	value := 0.0
	view := func(c *ui.Context) {
		gaugecore.Gauge(c, gaugecore.GaugeOptions{Label: "Context", Value: value, Compact: true, Decimals: 1, ReduceMotion: true})
	}
	a := ui.NewTester(view, 390, 80)
	r, _ := a.Access("Context")
	value = 100
	a.Frame()
	next, _ := a.Access("Context")
	if r.Bounds.W != next.Bounds.W || r.Bounds.H != next.Bounds.H || next.Value != "100.0%" {
		t.Fatal("compact reading shifted layout")
	}
	b := ui.NewTester(view, 390, 80)
	value = 25
	a.Frame()
	aa, _ := a.Access("Context")
	bb, _ := b.Access("Context")
	if !strings.HasPrefix(aa.Value, "25.0") || bb.Value != "100.0%" {
		t.Fatal("window state leaked")
	}
}

// A complete reading must replace the track on the same circular centerline.
// Rectangle strokes are inset whereas polyline strokes straddle their path.
func TestGaugeFullReadingCoversTrack(t *testing.T) {
	for _, compact := range []bool{false, true} {
		value := 0.0
		theme := themeui.Theme(false)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme)
			gaugecore.Gauge(c, gaugecore.GaugeOptions{Value: value, Compact: compact, ReduceMotion: true})
		}, 240, 240)
		trackPixels := func() int {
			n := 0
			p := tt.Image().Pix
			for i := 0; i < len(p); i += 4 {
				if p[i] == theme.Border.R && p[i+1] == theme.Border.G && p[i+2] == theme.Border.B {
					n++
				}
			}
			return n
		}
		if trackPixels() < 5 {
			t.Fatal("empty ring has no visible track")
		}
		value = 100
		tt.Frame()
		if n := trackPixels(); n != 0 {
			t.Fatalf("full ring left %d track pixels exposed", n)
		}
	}
}

func TestGaugeSystemReducedMotionLandsDuringTransition(t *testing.T) {
	value := 67.0
	tt := ui.NewTester(func(c *ui.Context) { gaugecore.Gauge(c, gaugecore.GaugeOptions{Label: "Usage", Value: value}) }, 240, 240)
	tt.Advance(80 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	pixels := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(pixels, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("system reduced motion kept animating")
	}
	value = 100
	tt.Frame()
	pixels = bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if !bytes.Equal(pixels, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("system reduced motion animated an update")
	}
}
