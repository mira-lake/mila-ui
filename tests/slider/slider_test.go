package slider_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"testing"
)

func sliderAccess(t *testing.T, tt *ui.Tester, role ui.Role, label string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q", role, label)
	}
	return a
}

func sliderPoint(a ui.AccessInfo, at float32) (float32, float32) {
	return a.Bounds.X + 10 + (a.Bounds.W-20)*at, a.Bounds.Y + 10
}

func TestSliderNativeInputStepsAndDisabled(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		v, disabled, changes := 50.0, false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Width(280).Children(func() {
				c.Key("level")
				slider.Slider(c, &v, 0, 100, slider.SliderOptions{Label: "Level", Step: 10, Disabled: disabled, StartIcon: icons.Volume1(), EndIcon: icons.Volume2(), OnChange: func() { changes++ }})
			})
		}, 320, 150)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		a := sliderAccess(t, tt, ui.RoleSlider, "Level")
		if a.Min != 0 || a.Max != 100 || a.Now != 50 || a.Step != 10 {
			t.Fatalf("range metadata: %+v", a)
		}
		x, y := sliderPoint(a, .74)
		tt.ClickAt(x, y)
		want := 70.0
		if rtl {
			want = 30
		}
		if v != want || changes != 1 {
			t.Fatalf("click value=%v changes=%d rtl=%t", v, changes, rtl)
		}
		tt.Key(0, ui.KeyRight)
		if rtl {
			want -= 10
		} else {
			want += 10
		}
		if v != want {
			t.Fatalf("arrow value %v", v)
		}
		tt.Key(0, ui.KeyHome)
		if v != 0 {
			t.Fatal("Home")
		}
		tt.Key(0, ui.KeyEnd)
		if v != 100 {
			t.Fatal("End")
		}
		before := changes
		tt.Frame()
		if changes != before {
			t.Fatal("render emitted change")
		}
		disabled = true
		tt.Frame()
		tt.ClickAt(x, y)
		tt.Key(0, ui.KeyHome)
		if v != 100 || changes != before {
			t.Fatal("disabled changed value")
		}
	}
}

func TestSliderDragReleaseAndRangeEndpoints(t *testing.T) {
	for _, dark := range []bool{false, true} {
		v, low, high, changes := 0.0, 20.0, 80.0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(260).Gap(20).Children(func() {
				c.Key("single")
				slider.Slider(c, &v, 0, 100, slider.SliderOptions{Label: "Single"})
				c.Key("range")
				slider.RangeSlider(c, &low, &high, 0, 100, slider.SliderOptions{Label: "Budget", Step: 5, OnChange: func() { changes++ }})
			})
		}, 300, 200)
		a := sliderAccess(t, tt, ui.RoleSlider, "Single")
		x, y := sliderPoint(a, .1)
		tt.Press(x, y)
		x, y = sliderPoint(a, .9)
		tt.Release(x, y)
		if math.Abs(v-90) > .001 {
			t.Fatalf("release %g", v)
		}
		r := sliderAccess(t, tt, ui.RoleGroup, "Budget")
		x, y = sliderPoint(r, .68)
		tt.ClickAt(x, y)
		if low != 20 || high != 70 || changes != 1 {
			t.Fatalf("closest endpoint %v %v %d", low, high, changes)
		}
		// The high thumb was selected by the pointer; Shift-Tab reaches low.
		tt.Key(ui.Shift, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if low != 25 {
			t.Fatalf("low arrow %v", low)
		}
		tt.Key(0, ui.KeyEnd)
		if low != high {
			t.Fatal("low crossed high")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyHome)
		if high != low {
			t.Fatal("high crossed low")
		}
		for _, name := range []string{"Budget minimum", "Budget maximum"} {
			a := sliderAccess(t, tt, ui.RoleSlider, name)
			if a.Now != low || !a.Focusable {
				t.Fatalf("endpoint %+v", a)
			}
		}
	}
}

func TestSliderInputKeepsDraftAndSharesValue(t *testing.T) {
	v, changes, disabled := 40.0, 0, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(300).Children(func() {
			c.Key("volume")
			slider.SliderInput(c, &v, 0, 100, slider.SliderInputOptions{SliderOptions: slider.SliderOptions{Label: "Volume", Step: 1, Disabled: disabled, OnChange: func() { changes++ }}, InputLabel: "Exact volume"})
			ui.Button(c, "Next")
		})
	}, 340, 200)
	replace := func(text string) {
		t.Helper()
		if err := tt.Click("Exact volume"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(text)
	}
	replace("59")
	if v != 59 || changes != 1 {
		t.Fatalf("typed %v changes %d", v, changes)
	}
	replace("999")
	tt.Key(0, ui.KeyEnter)
	a := sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 59 || a.Value != "999" || !a.Invalid || len(a.ErrorMessage) == 0 {
		t.Fatalf("invalid draft %v %+v", v, a)
	}
	// A slider adjustment is a new value intent and clears the invalid draft.
	s := sliderAccess(t, tt, ui.RoleSlider, "Volume")
	x, y := sliderPoint(s, .25)
	tt.ClickAt(x, y)
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 25 || a.Value != "25" || a.Invalid {
		t.Fatalf("slider sync %v %+v", v, a)
	}
	replace("NaN")
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 25 || !a.Invalid || a.Value != "NaN" {
		t.Fatalf("nonfinite %+v value%v", a, v)
	}
	v = 80
	tt.Frame()
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if a.Value != "80" || a.Invalid {
		t.Fatalf("external sync %+v", a)
	}
	disabled = true
	tt.Frame()
	replace("10")
	if v != 80 {
		t.Fatal("disabled input changed value")
	}
}

func TestSliderInputFractionalStops(t *testing.T) {
	v := .5
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(260).Children(func() {
			slider.SliderInput(c, &v, 0, 1, slider.SliderInputOptions{SliderOptions: slider.SliderOptions{Label: "Level", Step: .25}, InputLabel: "Number"})
		})
	}, 300, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("0.6")
	tt.Key(0, ui.KeyEnter)
	if v != .5 || !sliderAccess(t, tt, ui.RoleTextField, "Number").Invalid {
		t.Fatal("accepted off-stop number")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("0.75")
	if v != .75 {
		t.Fatalf("fraction %v", v)
	}
}

func TestSliderNarrowLayoutAndDraftIdentity(t *testing.T) {
	v, dark := 50.0, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("quantity")
			slider.SliderInput(c, &v, 0, 100, slider.SliderInputOptions{SliderOptions: slider.SliderOptions{
				Label: "Level", Step: 1, StartIcon: icons.Volume1(), EndIcon: icons.Volume2(),
			}, InputLabel: "Number"})
		})
	}, 280, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("unfinished")
	dark = true
	tt.SetSize(240, 180)
	tt.SetLocale("en")
	tt.Frame()
	for _, item := range []struct {
		role ui.Role
		name string
	}{{ui.RoleSlider, "Level"}, {ui.RoleTextField, "Number"}} {
		a := sliderAccess(t, tt, item.role, item.name)
		if a.Bounds.W <= 0 || a.Bounds.X < 16 || a.Bounds.X+a.Bounds.W > 224.1 {
			t.Fatalf("narrow bounds: %+v", a)
		}
	}
	a := sliderAccess(t, tt, ui.RoleTextField, "Number")
	if !a.Focused || a.Value != "unfinished" || v != 50 {
		t.Fatalf("presentation lost draft/focus %+v value%v", a, v)
	}
	tt.Key(0, ui.KeyEnter)
	a = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if !a.Invalid || len(a.ErrorMessage) == 0 || !tt.HasText("Enter a valid value from 0 to 100, in steps of 1.") {
		t.Fatalf("localized error %+v", a)
	}
}

func TestSliderRangeDisabledAndMirrored(t *testing.T) {
	low, high, disabled := 20.0, 80.0, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(240).Children(func() {
			slider.RangeSlider(c, &low, &high, 0, 100, slider.SliderOptions{Label: "Range", Step: 10, Disabled: disabled})
		})
	}, 280, 120)
	tt.SetDirection(ui.RightToLeft)
	a := sliderAccess(t, tt, ui.RoleGroup, "Range")
	x, y := sliderPoint(a, .7)
	tt.ClickAt(x, y)
	if low != 30 || high != 80 {
		t.Fatalf("mirrored range %v–%v", low, high)
	}
	tt.Key(0, ui.KeyRight)
	if low != 20 {
		t.Fatal("mirrored arrow")
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tttX, tttY := sliderPoint(a, .5)
	tt.ClickAt(tttX, tttY)
	if low != 20 || high != 80 {
		t.Fatal("disabled range moved")
	}
}

func TestSliderRejectsMisleadingScale(t *testing.T) {
	for _, config := range []struct{ min, max, step float64 }{
		{0, 0, 0}, {1, 0, 1}, {0, 100, -1}, {0, 100, 30}, {0, 1, math.Inf(1)}, {math.NaN(), 100, 1},
	} {
		t.Run("scale", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid scale accepted")
				}
			}()
			v := 0.0
			ui.NewTester(func(c *ui.Context) {
				slider.Slider(c, &v, config.min, config.max, slider.SliderOptions{Step: config.step})
			}, 200, 100)
		})
	}
}

func TestSliderMarksAlignWithNativeThumbInset(t *testing.T) {
	v := 50.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			slider.Slider(c, &v, 0, 100, slider.SliderOptions{Label: "Level", Step: 10, Marks: []slider.SliderMark{{Value: 0, Label: "Low"}, {Value: 50, Label: "Mid"}, {Value: 100, Label: "High"}}})
		})
	}, 280, 150)
	s := sliderAccess(t, tt, ui.RoleSlider, "Level").Bounds
	low, ok := tt.Find("Low")
	if !ok {
		t.Fatal("low mark")
	}
	high, ok := tt.Find("High")
	if !ok {
		t.Fatal("high mark")
	}
	mid, ok := tt.Find("Mid")
	if !ok {
		t.Fatal("middle mark")
	}
	if math.Abs(float64(low.X-(s.X+10))) > .1 || math.Abs(float64(high.X+high.W-(s.X+s.W-10))) > .1 || math.Abs(float64(mid.X+mid.W/2-(s.X+s.W/2))) > .1 {
		t.Fatalf("marks do not match native scale: slider=%+v low=%+v mid=%+v high=%+v", s, low, mid, high)
	}
}

func TestSliderStartIconTogglePreservesFocus(t *testing.T) {
	v := 40.0
	decorated := false
	tt := ui.NewTester(func(c *ui.Context) {
		var start, end *ui.SVG
		if decorated {
			start, end = icons.Volume1(), icons.Volume2()
		}
		slider.Slider(c, &v, 0, 100, slider.SliderOptions{Label: "Volume", Step: 10, StartIcon: start, EndIcon: end})
	}, 320, 120)
	if err := tt.Click("Volume"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Volume") {
		t.Fatal("slider did not receive focus")
	}
	decorated = true
	tt.Frame()
	if !tt.Focused("Volume") {
		t.Fatal("toggling endpoint icons dropped native slider focus")
	}
	before := v
	tt.Key(0, ui.KeyRight)
	if v <= before {
		t.Fatalf("keyboard step failed after icon toggle: before=%g after=%g", before, v)
	}
}
