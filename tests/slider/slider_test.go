package slider_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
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
				slider.Slider(c, &v, 0, 100, slider.Options{Label: "Level", Step: 10, Disabled: disabled, StartIcon: icons.Volume1(), EndIcon: icons.Volume2(), OnChange: func() { changes++ }})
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
				slider.Slider(c, &v, 0, 100, slider.Options{Label: "Single"})
				c.Key("range")
				slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{Label: "Budget", Step: 5, OnChange: func() { changes++ }})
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
	v, changes, disabled := 35.0, 0, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(300).Children(func() {
			c.Key("volume")
			slider.SliderInput(c, &v, 0, 100, slider.SliderInputOptions{Options: slider.Options{Label: "Volume", Step: 1, Disabled: disabled, OnChange: func() { changes++ }}, InputLabel: "Exact volume"})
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
	replace("1")
	for _, digit := range []string{"5", "0"} {
		if v != 35 || changes != 0 {
			t.Fatalf("typed prefix committed: %v changes %d", v, changes)
		}
		tt.Type(digit)
	}
	tt.Key(0, ui.KeyEnter)
	a := sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 35 || changes != 0 || a.Value != "150" || !a.Invalid || len(a.ErrorMessage) == 0 {
		t.Fatalf("invalid draft %v %+v", v, a)
	}
	replace("059.0")
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 35 || changes != 0 || a.Value != "059.0" || a.Invalid {
		t.Fatalf("editing kept a stale error or committed: %v %+v changes=%d", v, a, changes)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 59 || changes != 1 || a.Value != "59" || !a.Focused {
		t.Fatalf("Enter failed to format and commit once: %v %+v changes=%d", v, a, changes)
	}
	replace("65")
	tt.Key(0, ui.KeyTab)
	if v != 65 || changes != 2 || !tt.Focused("Next") {
		t.Fatalf("Tab did not commit once: %v changes=%d", v, changes)
	}
	replace("49")
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if v != 49 || changes != 3 {
		t.Fatalf("click outside did not commit once: %v changes=%d", v, changes)
	}
	replace("NaN")
	tt.Key(0, ui.KeyEnter)
	// A slider adjustment is a new value intent and clears the invalid draft.
	s := sliderAccess(t, tt, ui.RoleSlider, "Volume")
	x, y := sliderPoint(s, .25)
	tt.ClickAt(x, y)
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 25 || changes != 4 || a.Value != "25" || a.Invalid {
		t.Fatalf("slider sync %v %+v", v, a)
	}
	replace("NaN")
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if v != 25 || changes != 4 || !a.Invalid || a.Value != "NaN" || len(a.ErrorMessage) == 0 {
		t.Fatalf("nonfinite %+v value%v", a, v)
	}
	v = 80
	tt.Frame()
	a = sliderAccess(t, tt, ui.RoleTextField, "Exact volume")
	if a.Value != "80" || a.Invalid || changes != 4 {
		t.Fatalf("external sync %+v", a)
	}
	disabled = true
	tt.Frame()
	replace("10")
	if v != 80 || changes != 4 {
		t.Fatal("disabled input changed value")
	}
}

func TestSliderInputFractionalStops(t *testing.T) {
	v := .5
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(260).Children(func() {
			slider.SliderInput(c, &v, 0, 1, slider.SliderInputOptions{Options: slider.Options{Label: "Level", Step: .25}, InputLabel: "Number"})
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
	if v != .5 {
		t.Fatalf("draft changed fractional value: %v", v)
	}
	tt.Key(0, ui.KeyEnter)
	if v != .75 {
		t.Fatalf("fraction %v", v)
	}
}

func TestSliderInputSliderIntentReplacesDraft(t *testing.T) {
	for _, draft := range []string{"40", "059", "59.0", "", "-", "999", "NaN", "59.5"} {
		t.Run(draft, func(t *testing.T) {
			value := 40.0
			var changes []float64
			tt := ui.NewTester(func(c *ui.Context) {
				c.Key("volume")
				slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
					Options:    slider.Options{Label: "Volume", Step: 1, OnChange: func() { changes = append(changes, value) }},
					InputLabel: "Number",
				})
			}, 340, 180)
			if err := tt.Click("Number"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(draft)
			a := sliderAccess(t, tt, ui.RoleSlider, "Volume")
			x, y := sliderPoint(a, .25)
			tt.Press(x, y)
			if value != 25 || !slices.Equal(changes, []float64{25}) {
				t.Fatalf("press must adopt once immediately: value=%g changes=%v", value, changes)
			}
			tt.Release(x, y)
			for range 3 {
				tt.Frame()
			}
			number := sliderAccess(t, tt, ui.RoleTextField, "Number")
			if value != 25 || number.Value != "25" || number.Invalid || !slices.Equal(changes, []float64{25}) {
				t.Fatalf("slider intent lost to draft: value=%g number=%+v changes=%v", value, number, changes)
			}
		})
	}
}

func TestSliderInputNoOpSliderIntentReplacesDraft(t *testing.T) {
	value, changes := 0.0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{Label: "Level", Step: 1, OnChange: func() { changes++ }},
			InputLabel: "Number",
		})
	}, 340, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("75")
	a := sliderAccess(t, tt, ui.RoleSlider, "Level")
	x, y := sliderPoint(a, 0)
	tt.ClickAt(x, y)
	number := sliderAccess(t, tt, ui.RoleTextField, "Number")
	if value != 0 || changes != 0 || number.Value != "0" || number.Invalid {
		t.Fatalf("press at current value committed the draft: value=%g changes=%d number=%+v", value, changes, number)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("150")
	tt.Key(ui.Shift, ui.KeyTab)
	if !sliderAccess(t, tt, ui.RoleTextField, "Number").Invalid {
		t.Fatal("navigation to the slider did not validate the draft")
	}
	tt.Key(0, ui.KeyHome)
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if value != 0 || changes != 0 || number.Value != "0" || number.Invalid {
		t.Fatalf("Home at the bound did not clear the draft: value=%g changes=%d number=%+v", value, changes, number)
	}
	tt.Key(0, ui.KeyEnd)
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if value != 100 || changes != 1 || number.Value != "100" {
		t.Fatalf("End did not update both controls once: value=%g changes=%d number=%+v", value, changes, number)
	}
}

func TestSliderInputSameValuePressDiscardsComposition(t *testing.T) {
	value := 0.0
	var changes []float64
	tt := ui.NewTester(func(c *ui.Context) {
		slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{Label: "Level", Step: 1, OnChange: func() { changes = append(changes, value) }},
			InputLabel: "Number",
		})
	}, 340, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Compose("7", 1)
	x, y := sliderPoint(sliderAccess(t, tt, ui.RoleSlider, "Level"), 0)
	tt.Press(x, y)
	if value != 0 || len(changes) != 0 {
		t.Fatalf("same-value press adopted composition: value=%g changes=%v", value, changes)
	}
	tt.Release(x, y)
	if number := sliderAccess(t, tt, ui.RoleTextField, "Number"); number.Value != "0" {
		t.Fatalf("same-value press retained composition: %+v", number)
	}
}

func TestSliderInputBlurRefreshesHostReadout(t *testing.T) {
	value := 60.0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			ui.Text(c, fmt.Sprintf("Host value: %g", value))
			slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: "Level", Step: 1},
				InputLabel: "Number",
			})
			ui.Button(c, "Next")
		})
	}, 340, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("59")
	tt.KeyDown(ui.KeyTab)
	tt.Advance(20 * time.Millisecond)
	if value != 59 || !tt.HasText("Host value: 59") {
		t.Fatalf("blur left stale host readout: value=%g", value)
	}
	tt.KeyUp(ui.KeyTab)
}

func TestSliderInputDraftRetentionAndExternalReplacement(t *testing.T) {
	value, disabled, hidden := 40.0, false, false
	var changes []float64
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(hidden).Disabled(disabled).Children(func() {
			c.Key("level")
			slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: "Level", Step: 1, OnChange: func() { changes = append(changes, value) }},
				InputLabel: "Number",
			})
		})
	}, 340, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("059.0")
	tt.Frame()
	number := sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "059.0" || value != 40 || len(changes) != 0 || !number.Focused {
		t.Fatalf("ordinary build replaced valid draft: number=%+v value=%g changes=%v", number, value, changes)
	}
	disabled = true
	tt.Frame()
	tt.Type("8")
	tt.Key(0, ui.KeyEnter)
	disabled = false
	tt.Frame()
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "059.0" {
		t.Fatalf("disable replaced draft: %+v", number)
	}
	hidden = true
	tt.Frame()
	tt.Frame()
	hidden = false
	tt.Frame()
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "059.0" || value != 40 || len(changes) != 0 {
		t.Fatalf("hide/disable replaced draft or edited: number=%+v value=%g changes=%v", number, value, changes)
	}
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("59.5")
	hidden = true
	tt.Frame()
	tt.Frame()
	hidden = false
	tt.Frame()
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "59.5" || number.Invalid || value != 40 {
		t.Fatalf("hiding finished an off-step draft: number=%+v value=%g", number, value)
	}
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "59.5" || !number.Invalid || value != 40 {
		t.Fatalf("off-step draft was rounded or discarded: number=%+v value=%g", number, value)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("60.0")
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "60.0" || number.Invalid || len(number.ErrorMessage) != 0 || value != 40 || len(changes) != 0 {
		t.Fatalf("editing did not clear error or changed host: number=%+v value=%g changes=%v", number, value, changes)
	}
	value = 80
	tt.Frame()
	number = sliderAccess(t, tt, ui.RoleTextField, "Number")
	if number.Value != "80" || number.Invalid || len(changes) != 0 {
		t.Fatalf("focused external update emitted an edit or kept draft: number=%+v changes=%v", number, changes)
	}
}

func TestSliderInputWindowFocusAndRetainedUndoRedo(t *testing.T) {
	value, hidden := 35.0, false
	var changes []float64
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(hidden).Children(func() {
			slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: "Volume", Step: 1, OnChange: func() { changes = append(changes, value) }},
				InputLabel: "Number",
			})
			ui.Button(c, "Next")
		})
	}, 340, 180)
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("072.0")
	tt.SetFocused(false)
	tt.Frame()
	tt.SetFocused(true)
	if number := sliderAccess(t, tt, ui.RoleTextField, "Number"); value != 35 || len(changes) != 0 || number.Value != "072.0" || !number.Focused {
		t.Fatalf("window focus changed the pending edit: value=%g changes=%v number=%+v", value, changes, number)
	}
	tt.Key(0, ui.KeyEnter)
	hidden = true
	tt.Frame()
	hidden = false
	tt.Frame()
	if err := tt.Click("Number"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if number := sliderAccess(t, tt, ui.RoleTextField, "Number"); value != 72 || number.Value != "35" {
		t.Fatalf("retained undo did not restore a draft: value=%g number=%+v", value, number)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if number := sliderAccess(t, tt, ui.RoleTextField, "Number"); value != 35 || number.Value != "72" {
		t.Fatalf("retained redo did not restore a draft: value=%g number=%+v", value, number)
	}
	tt.Key(0, ui.KeyTab)
	if value != 72 || !slices.Equal(changes, []float64{72, 35, 72}) {
		t.Fatalf("undo and redo commits: value=%g changes=%v", value, changes)
	}
}

func TestSliderReturnedNativeIdentityAndCurrentCallback(t *testing.T) {
	value, step, revision, callbackRevision := 40.0, 0.0, 0, -1
	disabled := false
	var handle ui.Handle
	var changes, notices []float64
	handle.Focus()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(280).Children(func() {
			c.Key("level")
			current := revision
			control := slider.Slider(c, &value, 0, 100, slider.Options{
				Label: "Level", Step: step, Disabled: disabled, OnChange: func() {
					changes = append(changes, value)
					callbackRevision = current
				},
			}).Bind(&handle)
			if control.Changed() {
				notices = append(notices, value)
			}
			ui.Button(c, "Next")
		})
	}, 340, 180)
	if !tt.Focused("Level") {
		t.Fatal("returned control did not accept handle focus")
	}
	step, revision = 10, 1
	tt.Frame()
	if !tt.Focused("Level") {
		t.Fatal("changing continuous to stepped lost native identity")
	}
	tt.Key(0, ui.KeyRight)
	if value != 50 || !slices.Equal(changes, []float64{50}) || !slices.Equal(notices, []float64{50}) || callbackRevision != 1 {
		t.Fatalf("native notice/callback not current: value=%g changes=%v notices=%v revision=%d", value, changes, notices, callbackRevision)
	}
	value = 70
	tt.Frame()
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	a := sliderAccess(t, tt, ui.RoleSlider, "Level")
	x, y := sliderPoint(a, .2)
	tt.ClickAt(x, y)
	tt.Key(0, ui.KeyTab)
	if value != 70 || !slices.Equal(changes, []float64{50}) || !tt.Focused("Next") {
		t.Fatalf("disabled native control edited or trapped Tab: value=%g changes=%v", value, changes)
	}
}

func TestSliderNumericScaleBoundaries(t *testing.T) {
	for _, config := range []struct {
		name           string
		min, max, step float64
	}{
		{name: "large", min: -math.MaxFloat64 / 2, max: math.MaxFloat64 / 2, step: math.MaxFloat64 / 2},
		{name: "tiny", min: 0, max: 4 * math.SmallestNonzeroFloat64, step: math.SmallestNonzeroFloat64},
		{name: "dense", min: 0, max: 1, step: 1e-20},
	} {
		t.Run(config.name, func(t *testing.T) {
			value := config.min
			tt := ui.NewTester(func(c *ui.Context) {
				slider.SliderInput(c, &value, config.min, config.max, slider.SliderInputOptions{
					Options:    slider.Options{Label: "Level", Step: config.step},
					InputLabel: "Number",
				})
			}, 340, 180)
			if err := tt.Click("Number"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(fmt.Sprint(config.max))
			tt.Key(0, ui.KeyEnter)
			if value != config.max || sliderAccess(t, tt, ui.RoleTextField, "Number").Invalid {
				t.Fatalf("finite endpoint rejected: value=%g want=%g", value, config.max)
			}
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			if value != config.min {
				t.Fatalf("Home=%g want=%g", value, config.min)
			}
			tt.Key(0, ui.KeyEnd)
			if value != config.max {
				t.Fatalf("End=%g want=%g", value, config.max)
			}
		})
	}
}

func BenchmarkSliderInputRebuild(b *testing.B) {
	for _, marked := range []bool{false, true} {
		b.Run(fmt.Sprintf("marks=%t", marked), func(b *testing.B) {
			value := 50.0
			options := slider.SliderInputOptions{Options: slider.Options{Label: "Level", Step: 1}, InputLabel: "Number"}
			if marked {
				options.Marks = []slider.SliderMark{{Value: 0, Label: "Low"}, {Value: 50, Label: "Mid"}, {Value: 100, Label: "High"}}
			}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.Key("level")
				slider.SliderInput(c, &value, 0, 100, options)
			}, 340, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestSliderNarrowLayoutAndDraftIdentity(t *testing.T) {
	v, dark := 50.0, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("quantity")
			slider.SliderInput(c, &v, 0, 100, slider.SliderInputOptions{Options: slider.Options{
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
			slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{Label: "Range", Step: 10, Disabled: disabled})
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
	for _, family := range []string{"single", "range", "numeric", "elastic"} {
		for _, config := range []struct {
			name           string
			min, max, step float64
			marks          []slider.SliderMark
		}{
			{name: "equal", min: 0, max: 0},
			{name: "reversed", min: 1, max: 0, step: 1},
			{name: "negative-step", min: 0, max: 100, step: -1},
			{name: "uneven-step", min: 0, max: 100, step: 30},
			{name: "oversized-step", min: 0, max: 100, step: 200},
			{name: "infinite-step", min: 0, max: 1, step: math.Inf(1)},
			{name: "nan-step", min: 0, max: 1, step: math.NaN()},
			{name: "nan-bound", min: math.NaN(), max: 100, step: 1},
			{name: "infinite-bound", min: 0, max: math.Inf(1)},
			{name: "span-overflow", min: -math.MaxFloat64, max: math.MaxFloat64},
			{name: "interval-overflow", min: 0, max: math.MaxFloat64, step: math.SmallestNonzeroFloat64},
			{name: "mark-nan", min: 0, max: 1, marks: []slider.SliderMark{{Value: math.NaN()}}},
			{name: "mark-infinite", min: 0, max: 1, marks: []slider.SliderMark{{Value: math.Inf(1)}}},
			{name: "mark-outside", min: 0, max: 1, marks: []slider.SliderMark{{Value: -1}}},
		} {
			if family == "elastic" && len(config.marks) > 0 {
				continue
			}
			t.Run(family+"/"+config.name, func(t *testing.T) {
				defer func() {
					failure := recover()
					if failure == nil || !strings.HasPrefix(fmt.Sprint(failure), "mila: slider") {
						t.Fatalf("invalid scale must fail explicitly, got %v", failure)
					}
				}()
				value, low, high := config.min, config.min, config.max
				ui.NewTester(func(c *ui.Context) {
					options := slider.Options{Step: config.step, Marks: config.marks}
					switch family {
					case "single":
						slider.Slider(c, &value, config.min, config.max, options)
					case "range":
						slider.RangeSlider(c, &low, &high, config.min, config.max, options)
					case "numeric":
						slider.SliderInput(c, &value, config.min, config.max, slider.SliderInputOptions{Options: options})
					case "elastic":
						slider.ElasticSlider(c, &value, config.min, config.max, slider.ElasticSliderOptions{Step: config.step})
					}
				}, 240, 100)
			})
		}
	}
}

func TestSliderMarksAlignWithNativeThumbInset(t *testing.T) {
	v := 50.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			slider.Slider(c, &v, 0, 100, slider.Options{Label: "Level", Step: 10, Marks: []slider.SliderMark{{Value: 0, Label: "Low"}, {Value: 50, Label: "Mid"}, {Value: 100, Label: "High"}}})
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
		slider.Slider(c, &v, 0, 100, slider.Options{Label: "Volume", Step: 10, StartIcon: start, EndIcon: end})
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

func TestWaveSliderDragCanceled(t *testing.T) {
	for _, cause := range []string{"window", "route", "disabled", "replacement"} {
		t.Run(cause, func(t *testing.T) { testSliderDragCanceled(t, cause) })
	}
}

func testSliderDragCanceled(t *testing.T, cause string) {
	for _, control := range []string{"linear", "range", "elastic", "reasoning"} {
		t.Run(control, func(t *testing.T) {
			first, firstHigh, firstEffort := 25.0, 75.0, "medium"
			second, secondHigh, secondEffort := first, firstHigh, firstEffort
			value, high, effort := &first, &firstHigh, &firstEffort
			hidden, disabled := false, false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Hidden(hidden).Disabled(disabled).Children(func() {
					o := slider.Options{Label: "Level", OnChange: func() { changes++ }}
					switch control {
					case "linear":
						slider.Slider(c, value, 0, 100, o)
					case "range":
						slider.RangeSlider(c, value, high, 0, 100, o)
					case "elastic":
						slider.ElasticSlider(c, value, 0, 100, slider.ElasticSliderOptions{Label: o.Label, OnChange: o.OnChange})
					case "reasoning":
						slider.ReasoningSlider(c, effort, sampleReasoningLevels(), slider.ReasoningSliderOptions{Label: o.Label, OnChange: func(string) { changes++ }})
					}
				})
			}, 340, 120)
			role := ui.RoleSlider
			if control == "range" {
				role = ui.RoleGroup
			}
			track := sliderAccess(t, tt, role, "Level").Bounds
			y := track.Y + track.H/2
			start, end := track.X+track.W*.35, track.X+track.W*.9
			tt.Press(start, y)
			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				tt.SetWindowHidden(false)
			case "route":
				hidden = true
				tt.Frame()
				tt.Frame()
				hidden = false
			case "disabled":
				disabled = true
				tt.Frame()
				disabled = false
			case "replacement":
				second, secondHigh, secondEffort = first, firstHigh, firstEffort
				value, high, effort = &second, &secondHigh, &secondEffort
			}
			wantValue, wantHigh, wantEffort, wantChanges := *value, *high, *effort, changes
			tt.Frame()
			tt.Move(end, y)
			tt.Release(end, y)
			if *value != wantValue || *high != wantHigh || *effort != wantEffort || changes != wantChanges {
				t.Fatalf("canceled drag edited the model: value=%g/%g high=%g/%g effort=%q/%q changes=%d/%d",
					*value, wantValue, *high, wantHigh, *effort, wantEffort, changes, wantChanges)
			}
			tt.ClickAt(end, y)
			if changes == wantChanges {
				t.Fatal("fresh pointer action was not accepted")
			}
		})
	}
}

func TestWaveSliderInputReplacementAtSameValueDiscardsDraft(t *testing.T) {
	first, second := 30.0, 30.0
	current := &first
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		slider.SliderInput(c, current, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{Label: "Level", OnChange: func() { changes++ }},
			InputLabel: "Exact level",
		})
	}, 340, 120)
	editor := sliderAccess(t, tt, ui.RoleTextField, "Exact level")
	tt.ClickAt(editor.Bounds.X+editor.Bounds.W/2, editor.Bounds.Y+editor.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("62")
	current = &second
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if first != 30 || second != 30 || changes != 0 {
		t.Fatalf("draft from previous binding was adopted: first=%g second=%g callbacks=%d", first, second, changes)
	}
}

func TestWaveSliderInputIMECommitKeepsDraft(t *testing.T) {
	value := 25.0
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		slider.SliderInput(c, &value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{OnChange: func() { changes++ }},
			InputLabel: "Exact level",
		})
	}, 340, 120)
	if err := tt.Click("Exact level"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Compose("62", 2)
	tt.Key(0, ui.KeyEnter)
	if value != 25 || changes != 0 {
		t.Fatal("composition Enter committed the slider")
	}
	tt.Type("62")
	draft := sliderAccess(t, tt, ui.RoleTextField, "Exact level").Value
	if value != 25 || changes != 0 || draft != "62" {
		t.Fatalf("IME commit changed value or lost the draft: value=%g changes=%d draft=%q", value, changes, draft)
	}
	tt.Key(0, ui.KeyEnter)
	if value != 62 || changes != 1 {
		t.Fatalf("explicit Enter failed: value=%g changes=%d", value, changes)
	}
}

func TestWaveRangeClampsBothEndpointsBeforeReturning(t *testing.T) {
	for _, tc := range []struct {
		name                string
		low, high, endpoint float64
	}{
		{name: "below", low: -20, high: -10, endpoint: 0},
		{name: "above", low: 130, high: 120, endpoint: 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low, high := tc.low, tc.high
			ui.NewTester(func(c *ui.Context) {
				slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{Step: 5})
				if low != tc.endpoint || high != tc.endpoint {
					t.Fatalf("native construction returned out-of-range endpoints %g, %g; want %g, %g", low, high, tc.endpoint, tc.endpoint)
				}
			}, 340, 120)
		})
	}
}

func TestWaveSliderControlSwitchCancelsDrag(t *testing.T) {
	value, low, high := 25.0, 25.0, 75.0
	useRange := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("level")
		o := slider.Options{Label: "Level"}
		if useRange {
			slider.RangeSlider(c, &low, &high, 0, 100, o)
		} else {
			slider.Slider(c, &value, 0, 100, o)
		}
	}, 340, 120)
	track := sliderAccess(t, tt, ui.RoleSlider, "Level")
	x, y := sliderPoint(track, .4)
	tt.Press(x, y)
	useRange = true
	tt.Frame()
	x, y = sliderPoint(track, .9)
	tt.Release(x, y)
	if low != 25 || high != 75 {
		t.Fatalf("single slider's press moved the new range: low=%g high=%g", low, high)
	}
}

func TestSliderExternalAssignmentSupersedesHeldDrag(t *testing.T) {
	for _, control := range []string{"single", "single-stepped", "range", "range-stepped"} {
		for _, mode := range []string{"host-frame", "host-frame-outside", "onchange-override"} {
			t.Run(control+"/"+mode, func(t *testing.T) {
				v, low, high := 50.0, 20.0, 80.0
				changes := 0
				override := false
				step := 0.0
				if strings.HasSuffix(control, "-stepped") {
					step = 5
				}
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Width(280).Padding(16).Children(func() {
						c.Key("slider")
						o := slider.Options{
							Label: "Level",
							Step:  step,
							OnChange: func() {
								changes++
								if override {
									if strings.HasPrefix(control, "range") {
										low = 15
									} else {
										v = 15
									}
								}
							},
						}
						if strings.HasPrefix(control, "range") {
							slider.RangeSlider(c, &low, &high, 0, 100, o)
						} else {
							slider.Slider(c, &v, 0, 100, o)
						}
					})
				}, 320, 160)

				role := ui.RoleSlider
				if strings.HasPrefix(control, "range") {
					role = ui.RoleGroup
				}
				track := sliderAccess(t, tt, role, "Level")
				startX, midY := sliderPoint(track, .30)
				endX, _ := sliderPoint(track, .90)

				if mode == "onchange-override" {
					override = true
					tt.Press(startX, midY)
					override = false
				} else {
					tt.Press(startX, midY)
					if mode == "host-frame-outside" {
						// Move vertically outside the track while still holding primary capture.
						tt.Move(startX+15, midY+60)
					}
					if strings.HasPrefix(control, "range") {
						low = 15
					} else {
						v = 15
					}
					tt.Frame()
				}

				wantChanges := changes
				if strings.HasPrefix(control, "range") {
					if low != 15 {
						t.Fatalf("host assignment did not hold on frame: low=%g high=%g", low, high)
					}
				} else {
					if v != 15 {
						t.Fatalf("host assignment did not hold on frame: v=%g", v)
					}
				}

				// Residual drag motion and release from the old pointer press must not overwrite the host value.
				tt.Move(endX, midY)
				tt.Frame()
				tt.Release(endX, midY)
				tt.Frame()
				if strings.HasPrefix(control, "range") {
					if low != 15 || high != 80 || changes != wantChanges {
						t.Fatalf("stale range drag overwrote host value: low=%g high=%g changes=%d/%d", low, high, changes, wantChanges)
					}
				} else {
					if v != 15 || changes != wantChanges {
						t.Fatalf("stale single drag overwrote host value: v=%g changes=%d/%d", v, changes, wantChanges)
					}
				}

				// A fresh click/drag afterwards must work normally.
				freshX, _ := sliderPoint(track, .40)
				tt.ClickAt(freshX, midY)
				if changes <= wantChanges {
					t.Fatalf("fresh click after retired drag did not update slider: changes=%d/%d", changes, wantChanges)
				}
				if strings.HasPrefix(control, "range") {
					if math.Abs(low-40) > 1 {
						t.Fatalf("fresh range click got low=%g, want ~40", low)
					}
				} else {
					if math.Abs(v-40) > 1 {
						t.Fatalf("fresh single click got v=%g, want ~40", v)
					}
				}
			})
		}
	}
}

func TestSliderKeyboardStepWhilePointerHeldRetiresDragAndKeepsFocus(t *testing.T) {
	for _, step := range []float64{10, 0} {
		t.Run(fmt.Sprintf("step=%g", step), func(t *testing.T) {
			v := 50.0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(280).Padding(16).Children(func() {
					c.Key("slider")
					slider.Slider(c, &v, 0, 100, slider.Options{Label: "Level", Step: step})
				})
			}, 320, 140)

			track := sliderAccess(t, tt, ui.RoleSlider, "Level")
			midX, midY := sliderPoint(track, .50)
			leftX, _ := sliderPoint(track, .20)

			tt.Press(midX, midY)
			if math.Abs(v-50) > 1 {
				t.Fatalf("initial press got v=%g, want ~50", v)
			}
			// Step with keyboard while primary pointer is still held.
			tt.Key(0, ui.KeyRight)
			stepped := v
			if stepped <= 50 {
				t.Fatalf("KeyRight while held did not advance value: v=%g", v)
			}
			// Subsequent frame, pointer move, and release must not pull value back.
			tt.Frame()
			tt.Move(leftX, midY)
			tt.Frame()
			tt.Release(leftX, midY)
			tt.Frame()
			if v != stepped {
				t.Fatalf("held pointer pulled keyboard-stepped value back: got %g, want %g", v, stepped)
			}
			// Keyboard focus must remain on the slider for continued stepping.
			if !tt.Focused("Level") {
				t.Fatal("slider lost focus after keyboard step retired held drag")
			}
			tt.Key(0, ui.KeyRight)
			if v <= stepped {
				t.Fatalf("follow-up KeyRight failed after drag retirement: got %g, want > %g", v, stepped)
			}
		})
	}
}

func TestSliderExternalWriteWhileNotPressedPreservesFocus(t *testing.T) {
	v, low, high := 40.0, 20.0, 80.0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(280).Padding(16).Gap(12).Children(func() {
			c.Key("single")
			slider.Slider(c, &v, 0, 100, slider.Options{Label: "Single", Step: 10})
			c.Key("range")
			slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{Label: "Range", Step: 10})
		})
	}, 320, 200)

	// Single slider keeps focus across external assignment when idle.
	sTrack := sliderAccess(t, tt, ui.RoleSlider, "Single")
	sx, sy := sliderPoint(sTrack, .4)
	tt.ClickAt(sx, sy)
	if !tt.Focused("Single") {
		t.Fatal("single slider did not focus")
	}
	v = 70
	tt.Frame()
	if !tt.Focused("Single") {
		t.Fatal("idle external write dropped single slider focus")
	}
	tt.Key(0, ui.KeyRight)
	if v != 80 {
		t.Fatalf("single slider arrow after idle write got %g, want 80", v)
	}

	// Range slider keeps thumb focus across external assignment when idle.
	rTrack := sliderAccess(t, tt, ui.RoleGroup, "Range")
	rx, ry := sliderPoint(rTrack, .2)
	tt.ClickAt(rx, ry)
	if !sliderAccess(t, tt, ui.RoleSlider, "Range minimum").Focused {
		t.Fatal("range minimum thumb did not focus")
	}
	low = 40
	tt.Frame()
	if !sliderAccess(t, tt, ui.RoleSlider, "Range minimum").Focused {
		t.Fatal("idle external write dropped range thumb focus")
	}
	tt.Key(0, ui.KeyRight)
	if low != 50 {
		t.Fatalf("range thumb arrow after idle write got %g, want 50", low)
	}
}

func TestRangeSliderKeyboardTakesHeldThumb(t *testing.T) {
	for _, tc := range []struct {
		name              string
		low, high, dragTo float64
		thumb             string
		key               ui.Key
		wantLow, wantHigh float64
		rtl, cancel       bool
	}{
		{"minimum right", 20, 90, 40, "minimum", ui.KeyRight, 45, 90, false, false},
		{"maximum page down", 20, 80, 65, "maximum", ui.KeyPageDown, 20, 55, false, false},
		{"minimum mirrored left", 20, 80, 35, "minimum", ui.KeyLeft, 40, 80, true, true},
		{"overlapping minimum home", 50, 50, 35, "minimum", ui.KeyHome, 0, 50, false, true},
		{"overlapping maximum end", 50, 50, 65, "maximum", ui.KeyEnd, 50, 100, true, false},
		{"maximum page up", 10, 75, 65, "maximum", ui.KeyPageUp, 10, 75, false, false},
		{"minimum at maximum", 20, 80, 80, "minimum", ui.KeyEnd, 80, 80, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low, high, changes := tc.low, tc.high, 0
			tt := ui.NewTester(func(c *ui.Context) {
				slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
					Step: 5, Label: "Range", ReduceMotion: true, OnChange: func() { changes++ },
					FormatBubble: func(v float64) string { return fmt.Sprintf("Value %.0f", v) },
				})
			}, 400, 140)
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			thumbLabel := "Range " + tc.thumb
			thumb := sliderAccess(t, tt, ui.RoleSlider, thumbLabel).Bounds
			track := sliderAccess(t, tt, ui.RoleGroup, "Range")
			x, y := thumb.X+thumb.W/2, thumb.Y+thumb.H/2
			at := float32(tc.dragTo / 100)
			if tc.rtl {
				at = 1 - at
			}
			end, _ := sliderPoint(track, at)
			tt.Press(x, y)
			tt.Move(end, y)
			if !tt.Focused(thumbLabel) || sliderAccess(t, tt, ui.RoleSlider, thumbLabel).Now != tc.dragTo {
				t.Fatalf("drag fixture: focus=%t range=%g..%g want %s at %g", tt.Focused(thumbLabel), low, high, tc.thumb, tc.dragTo)
			}
			wantChanges := changes
			if low != tc.wantLow || high != tc.wantHigh {
				wantChanges++
			}
			tt.Key(0, tc.key)
			tt.Move(x, y)
			if tc.cancel {
				tt.CancelPress()
			} else {
				tt.Release(x, y)
			}
			if low != tc.wantLow || high != tc.wantHigh || changes != wantChanges || !tt.Focused(thumbLabel) {
				t.Fatalf("after key and release: range=%g..%g changes=%d focus=%t, want %g..%g changes=%d",
					low, high, changes, tt.Focused(thumbLabel), tc.wantLow, tc.wantHigh, wantChanges)
			}
			bubbleValue := low
			if tc.thumb == "maximum" {
				bubbleValue = high
			}
			if !tc.cancel && !tt.HasText(fmt.Sprintf("Value %.0f", bubbleValue)) {
				t.Fatal("release cleared the keyboard step bubble")
			}
			fresh, _ := sliderPoint(track, .25)
			tt.ClickAt(fresh, y)
			if changes != wantChanges+1 || low > high {
				t.Fatalf("new press: range=%g..%g changes=%d", low, high, changes)
			}
		})
	}
}

func TestRangeSliderKeyboardAndTrackClickInOneFrame(t *testing.T) {
	low, high, changes := 20.0, 80.0, 0
	var events []func()
	tt := ui.NewTester(func(c *ui.Context) {
		slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
			Step: 5, Label: "Range", OnChange: func() { changes++ },
		}).KeepFocus()
		for _, event := range events {
			c.WriteClipboardThen("", func(error) { event() })
		}
		events = nil
	}, 400, 140)
	tt.Key(0, ui.KeyTab)
	x, y := sliderPoint(sliderAccess(t, tt, ui.RoleGroup, "Range"), .4)
	events = []func(){func() { tt.Press(x, y) }, func() { tt.Key(0, ui.KeyRight) }, func() { tt.Release(x, y) }}
	tt.Frame()
	if low != 25 || high != 80 || changes != 1 || !tt.Focused("Range minimum") {
		t.Fatalf("track click and step: range=%g..%g changes=%d focus=%t", low, high, changes, tt.Focused("Range minimum"))
	}
}

func TestRangeSliderKeyClaimEndsOnRebindOrNewPress(t *testing.T) {
	for _, mode := range []string{"rebind", "new press before build"} {
		t.Run(mode, func(t *testing.T) {
			pairs := [2][2]float64{{20, 90}, {10, 70}}
			source := 0
			var events []func()
			tt := ui.NewTester(func(c *ui.Context) {
				slider.RangeSlider(c, &pairs[source][0], &pairs[source][1], 0, 100, slider.Options{Label: "Range", Step: 5})
				for _, event := range events {
					c.WriteClipboardThen("", func(error) { event() })
				}
				events = nil
			}, 400, 140)
			track := sliderAccess(t, tt, ui.RoleGroup, "Range")
			x, y := sliderPoint(track, .2)
			middle, _ := sliderPoint(track, .4)
			next, _ := sliderPoint(track, .7)
			tt.Press(x, y)
			tt.Move(middle, y)
			tt.Key(0, ui.KeyRight)
			if pairs[0][0] != 45 {
				t.Fatalf("key did not take the thumb: %v", pairs[0])
			}
			if mode == "rebind" {
				source = 1
				tt.Frame()
				tt.Move(next, y)
				tt.Release(next, y)
				if pairs[1] != [2]float64{10, 70} {
					t.Fatalf("previous press reached new binding: %v", pairs[1])
				}
				x, _ = sliderPoint(track, .3)
				tt.ClickAt(x, y)
				if pairs[1] != [2]float64{30, 70} {
					t.Fatalf("fresh press missed new binding: %v", pairs[1])
				}
			} else {
				events = []func(){func() { tt.Release(middle, y) }, func() { tt.Press(next, y) }}
				tt.Frame()
				tt.Release(next, y)
				if pairs[0] != [2]float64{45, 70} {
					t.Fatalf("fresh press after keyboard edit: %v", pairs[0])
				}
			}
		})
	}
}
