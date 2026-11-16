package slider_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func elasticInk(tt *ui.Tester, dark bool) image.Rectangle {
	img := tt.Image()
	r := image.Rectangle{}
	for y := 25; y < 90; y++ {
		for x := 5; x < img.Bounds().Dx()-5; x++ {
			p := img.RGBAAt(x, y)
			ink := p.R < 100
			if dark {
				ink = p.R > 160
			}
			if ink {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func saveElastic(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("MILA_ELASTIC_EVIDENCE"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}

func TestElasticSliderNativeScaleAndIndependentInstances(t *testing.T) {
	for _, slim := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			value, other := 60.0, 25.0
			disabled, changes := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(280).Children(func() {
					c.Key("volume")
					slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{Label: "Volume", Slim: slim, Step: 5, Disabled: disabled, OnChange: func() { changes++ }})
					c.Key("other")
					slider.ElasticSlider(c, &other, 0, 100, slider.ElasticSliderOptions{Label: "Other"})
				})
			}, 400, 180)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			a := sliderAccess(t, tt, ui.RoleSlider, "Volume")
			if a.Min != 0 || a.Max != 100 || a.Step != 5 {
				t.Fatalf("scale %+v", a)
			}
			tt.ClickAt(a.Bounds.X+a.Bounds.W*.7, a.Bounds.Y+24)
			want := 70.0
			if rtl {
				want = 30
			}
			if value != want || changes != 1 || other != 25 {
				t.Fatalf("pointer %g changes %d other %g", value, changes, other)
			}
			tt.Key(0, ui.KeyRight)
			if rtl {
				want -= 5
			} else {
				want += 5
			}
			if value != want {
				t.Fatal("native directional step")
			}
			tt.Key(0, ui.KeyEnd)
			if value != 100 {
				t.Fatal("End")
			}
			tt.Press(a.Bounds.X+a.Bounds.W*.5, a.Bounds.Y+24)
			tt.Move(a.Bounds.X-40, a.Bounds.Y+24)
			want = 0
			if rtl {
				want = 100
			}
			if value != want {
				t.Fatal("endpoint exceeded")
			}
			tt.Release(a.Bounds.X-40, a.Bounds.Y+24)
			disabled = true
			tt.Frame()
			before := changes
			tt.Key(0, ui.KeyHome)
			tt.ClickAt(140, 24)
			if value != want || changes != before {
				t.Fatal("disabled edited")
			}
			disabled = false
			value = 45
			tt.Frame()
			if changes != before || other != 25 {
				t.Fatal("external adoption emitted change or leaked state")
			}
		}
	}
}

func TestElasticSliderRenderedSpringReducedMotionAndRest(t *testing.T) {
	for _, slim := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			value := 100.0
			reduced, hidden := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(24).Background(c.Theme().Background).Children(func() {
					ui.Column(c).Width(280).Hidden(hidden).Children(func() {
						c.Key("level")
						slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{Label: "Level", Slim: slim, ReduceMotion: reduced})
					})
				})
			}, 420, 140)
			base := elasticInk(tt, dark)
			resting := 30
			if slim {
				resting = 14
			}
			if base.Dy() != resting {
				t.Fatalf("baseline geometry %+v", base)
			}
			bars, inside := 0, false
			image := tt.Image()
			for x := 5; x < image.Bounds().Dx()-5; x++ {
				pixel := image.RGBAAt(x, 48)
				ink := pixel.R < 100
				if dark {
					ink = pixel.R > 160
				}
				if ink && !inside {
					bars++
				}
				inside = ink
			}
			wantBars := 28
			if slim {
				wantBars = 48
			}
			if bars != wantBars {
				t.Fatalf("segment density: got %d want %d", bars, wantBars)
			}

			saveElastic(t, tt, fmt.Sprintf("slim-%t-dark-%t-idle", slim, dark))
			tt.Press(302, 48)
			tt.Move(370, 48)
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
			pulled := elasticInk(tt, dark)
			if pulled.Max.X <= base.Max.X+4 || pulled.Dy() <= base.Dy()+3 || value != 100 {
				t.Fatalf("no spring deformation base %+v pulled %+v value %g", base, pulled, value)
			}
			saveElastic(t, tt, fmt.Sprintf("slim-%t-dark-%t-pull", slim, dark))
			tt.Release(370, 48)
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			middle := elasticInk(tt, dark)
			saveElastic(t, tt, fmt.Sprintf("slim-%t-dark-%t-return", slim, dark))
			tt.Advance(2 * time.Second)
			tt.Frame()
			if got := elasticInk(tt, dark); math.Abs(float64(got.Max.X-base.Max.X)) > 1 || got.Dy() != resting || tt.FramePending() {
				t.Fatalf("did not settle: middle %+v end %+v pending %t", middle, got, tt.FramePending())
			}
			tt.Press(302, 48)
			tt.Move(370, 48)
			reduced = true
			tt.Frame()
			if got := elasticInk(tt, dark); got != base {
				t.Fatalf("instance reduced motion deforms: %+v base %+v", got, base)
			}
			tt.Release(370, 48)
			reduced = false
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Press(302, 48)
			tt.Move(370, 48)
			if got := elasticInk(tt, dark); got != base {
				t.Fatal("system reduced motion deforms")
			}
			tt.Release(370, 48)
			tt.SetPreferences(ui.Preferences{})
			tt.Press(250, 48)
			tt.Advance(80 * time.Millisecond)
			hidden = true
			tt.Frame()
			tt.Advance(2 * time.Second)
			if tt.FramePending() {
				t.Fatal("hidden control keeps frames pending")
			}
		}
	}
}

func TestElasticSliderDensityChangeRetainsFocusAndValue(t *testing.T) {
	value, slim, changes := 45.0, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("same-volume")
		slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{Label: "Volume", Slim: slim, OnChange: func() { changes++ }}).Width(280)
	}, 360, 100)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Volume") {
		t.Fatal("native focus unavailable")
	}
	for _, size := range []bool{true, false, true} {
		slim = size
		before := changes
		tt.Frame()
		if value != 45 || !tt.Focused("Volume") || changes != before {
			t.Fatal("density change altered value, focus or emitted an edit")
		}
	}
	tt.Key(0, ui.KeyRight)
	if value != 46 || changes != 1 {
		t.Fatal("native keys lost after density changes")
	}
}

func TestElasticSliderFiniteDistantPointer(t *testing.T) {
	value := 50.0
	tt := ui.NewTester(func(c *ui.Context) {
		slider.ElasticSlider(c, &value, 0, 100, slider.ElasticSliderOptions{Label: "Level"}).Width(280)
	}, 400, 120)
	tt.Press(140, 24)
	for _, x := range []float32{math.MaxFloat32, -math.MaxFloat32} {
		tt.Move(x, 24)
		tt.Image()
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
			t.Fatalf("distant pointer changed numeric bounds: %g", value)
		}
	}
	tt.Release(350, 90)
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("distant pointer return did not settle")
	}
}
