package slider_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestSliderNativeInputStepsAndDisabled(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		v := ui.NewSignal(50.0)
		disabled := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{
					Label:     prop.Str("Level"),
					Step:      10,
					StartIcon: icons.Volume1(),
					EndIcon:   icons.Volume2(),
					OnChange:  func() { changes++ },
				}).Disabled(disabled)
			})
		}, testkit.WithSize(320, 150), testkit.WithMode(theme.AppearanceDark))
		if rtl {
			h.SetDirection(ui.RightToLeft)
		}
		a := sliderAccess(t, h, ui.RoleSlider, "Level")
		if a.Min != 0 || a.Max != 100 || a.Now != 50 || a.Step != 10 {
			t.Fatalf("range metadata: %+v", a)
		}
		x, y := sliderPoint(a, .74)
		clickXY(h, x, y)
		want := 70.0
		if rtl {
			want = 30
		}
		if v.Peek() != want || changes != 1 {
			t.Fatalf("click value=%v changes=%d rtl=%t", v.Peek(), changes, rtl)
		}
		h.Key(0, ui.KeyRight)
		if rtl {
			want -= 10
		} else {
			want += 10
		}
		if v.Peek() != want {
			t.Fatalf("arrow value %v", v.Peek())
		}
		h.Key(0, ui.KeyHome)
		if v.Peek() != 0 {
			t.Fatal("Home")
		}
		h.Key(0, ui.KeyEnd)
		if v.Peek() != 100 {
			t.Fatal("End")
		}
		before := changes
		h.Frame()
		if changes != before {
			t.Fatal("render emitted change")
		}
		disabled.Set(true)
		h.Frame()
		clickXY(h, x, y)
		h.Key(0, ui.KeyHome)
		if v.Peek() != 100 || changes != before {
			t.Fatal("disabled changed value")
		}
	}
}

func TestSliderDragReleaseAndRangeEndpoints(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		v := ui.NewSignal(0.0)
		low := ui.NewSignal(20.0)
		high := ui.NewSignal(80.0)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260), s.Gap(20)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Single")})
				slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Budget"), Step: 5, OnChange: func() { changes++ }})
			})
		}, testkit.WithSize(300, 200), testkit.WithMode(mode))
		h.SetLocale("en")
		a := sliderAccess(t, h, ui.RoleSlider, "Single")
		x, y := sliderPoint(a, .1)
		pressXY(h, x, y)
		x, y = sliderPoint(a, .9)
		releaseXY(h, x, y)
		if math.Abs(v.Peek()-90) > .001 {
			t.Fatalf("release %g", v.Peek())
		}
		r := sliderAccess(t, h, ui.RoleGroup, "Budget")
		x, y = sliderPoint(r, .68)
		clickXY(h, x, y)
		if low.Peek() != 20 || high.Peek() != 70 || changes != 1 {
			t.Fatalf("closest endpoint %v %v %d", low.Peek(), high.Peek(), changes)
		}
		// The high thumb was selected by the pointer; Shift-Tab reaches low.
		h.Key(ui.Shift, ui.KeyTab)
		h.Key(0, ui.KeyRight)
		if low.Peek() != 25 {
			t.Fatalf("low arrow %v", low.Peek())
		}
		h.Key(0, ui.KeyEnd)
		if low.Peek() != high.Peek() {
			t.Fatal("low crossed high")
		}
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyHome)
		if high.Peek() != low.Peek() {
			t.Fatal("high crossed low")
		}
		for _, name := range []string{"Budget minimum", "Budget maximum"} {
			a := sliderAccess(t, h, ui.RoleSlider, name)
			if a.Now != low.Peek() || !a.Focusable {
				t.Fatalf("endpoint %+v", a)
			}
		}
	}
}

func TestSliderInputKeepsDraftAndSharesValue(t *testing.T) {
	v := ui.NewSignal(35.0)
	disabled := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			slider.Input(v, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: prop.Str("Volume"), Step: 1, OnChange: func() { changes++ }},
				InputLabel: prop.Str("Exact volume"),
			}).Disabled(disabled)
			ui.Button("Next")
		})
	}, testkit.WithSize(340, 200), testkit.WithMode(theme.AppearanceLight))
	replace := func(text string) {
		t.Helper()
		h.MustClick("Exact volume")
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type(text)
	}
	replace("1")
	for _, digit := range []string{"5", "0"} {
		if v.Peek() != 35 || changes != 0 {
			t.Fatalf("typed prefix committed: %v changes %d", v.Peek(), changes)
		}
		h.Type(digit)
	}
	h.Key(0, ui.KeyEnter)
	a := sliderAccess(t, h, ui.RoleTextField, "Exact volume")
	if v.Peek() != 35 || changes != 0 || a.Value != "150" || !a.Invalid || len(a.ErrorMessage) == 0 {
		t.Fatalf("invalid draft %v %+v", v.Peek(), a)
	}
	replace("059.0")
	a = sliderAccess(t, h, ui.RoleTextField, "Exact volume")
	if v.Peek() != 35 || changes != 0 || a.Value != "059.0" || a.Invalid {
		t.Fatalf("editing kept a stale error or committed: %v %+v changes=%d", v.Peek(), a, changes)
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	a = sliderAccess(t, h, ui.RoleTextField, "Exact volume")
	if v.Peek() != 59 || changes != 1 || a.Value != "59" || !a.Focused {
		t.Fatalf("Enter failed to format and commit once: %v %+v changes=%d", v.Peek(), a, changes)
	}
	replace("65")
	h.Key(0, ui.KeyTab)
	if v.Peek() != 65 || changes != 2 || !h.Focused("Next") {
		t.Fatalf("Tab did not commit once: %v changes=%d", v.Peek(), changes)
	}
	replace("49")
	h.MustClick("Next")
	if v.Peek() != 49 || changes != 3 {
		t.Fatalf("click outside did not commit once: %v changes=%d", v.Peek(), changes)
	}
	replace("NaN")
	h.Key(0, ui.KeyEnter)
	// A slider adjustment is a new value intent and clears the invalid draft.
	sl := sliderAccess(t, h, ui.RoleSlider, "Volume")
	x, y := sliderPoint(sl, .25)
	clickXY(h, x, y)
	a = sliderAccess(t, h, ui.RoleTextField, "Exact volume")
	if v.Peek() != 25 || changes != 4 || a.Value != "25" || a.Invalid {
		t.Fatalf("slider sync %v %+v", v.Peek(), a)
	}
	replace("NaN")
	h.MustClick("Next")
	a = sliderAccess(t, h, ui.RoleTextField, "Exact volume")
	if v.Peek() != 25 || changes != 4 || !a.Invalid || a.Value != "NaN" || len(a.ErrorMessage) == 0 {
		t.Fatalf("nonfinite %+v value %v", a, v.Peek())
	}
	v.Set(80)
	h.Frame()
	a = sliderAccess(t, h, ui.RoleTextField, "Exact volume")
	if a.Value != "80" || a.Invalid || changes != 4 {
		t.Fatalf("external sync %+v", a)
	}
	disabled.Set(true)
	h.Frame()
	clickXY(h, a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("10")
	if v.Peek() != 80 || changes != 4 {
		t.Fatal("disabled input changed value")
	}
}

func TestSliderInputFractionalStops(t *testing.T) {
	v := ui.NewSignal(.5)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260)).Children(func() {
			slider.Input(v, 0, 1, slider.SliderInputOptions{
				Options:    slider.Options{Label: prop.Str("Level"), Step: .25},
				InputLabel: prop.Str("Number"),
			})
		})
	}, testkit.WithSize(300, 180))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("0.6")
	h.Key(0, ui.KeyEnter)
	if v.Peek() != .5 || !sliderAccess(t, h, ui.RoleTextField, "Number").Invalid {
		t.Fatal("accepted off-stop number")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("0.75")
	if v.Peek() != .5 {
		t.Fatalf("draft changed fractional value: %v", v.Peek())
	}
	h.Key(0, ui.KeyEnter)
	if v.Peek() != .75 {
		t.Fatalf("fraction %v", v.Peek())
	}
}

func TestSliderInputSliderIntentReplacesDraft(t *testing.T) {
	for _, draft := range []string{"40", "059", "59.0", "", "-", "999", "NaN", "59.5"} {
		t.Run(draft, func(t *testing.T) {
			value := ui.NewSignal(40.0)
			var changes []float64
			h := testkit.New(t, func() {
				slider.Input(value, 0, 100, slider.SliderInputOptions{
					Options:    slider.Options{Label: prop.Str("Volume"), Step: 1, OnChange: func() { changes = append(changes, value.Peek()) }},
					InputLabel: prop.Str("Number"),
				})
			}, testkit.WithSize(340, 180))
			h.MustClick("Number")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type(draft)
			a := sliderAccess(t, h, ui.RoleSlider, "Volume")
			x, y := sliderPoint(a, .25)
			pressXY(h, x, y)
			if value.Peek() != 25 || !slices.Equal(changes, []float64{25}) {
				t.Fatalf("press must adopt once immediately: value=%g changes=%v", value.Peek(), changes)
			}
			releaseXY(h, x, y)
			for range 3 {
				h.Frame()
			}
			number := sliderAccess(t, h, ui.RoleTextField, "Number")
			if value.Peek() != 25 || number.Value != "25" || number.Invalid || !slices.Equal(changes, []float64{25}) {
				t.Fatalf("slider intent lost to draft: value=%g number=%+v changes=%v", value.Peek(), number, changes)
			}
		})
	}
}

func TestSliderInputNoOpSliderIntentReplacesDraft(t *testing.T) {
	value := ui.NewSignal(0.0)
	changes := 0
	h := testkit.New(t, func() {
		slider.Input(value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{Label: prop.Str("Level"), Step: 1, OnChange: func() { changes++ }},
			InputLabel: prop.Str("Number"),
		})
	}, testkit.WithSize(340, 180))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("75")
	a := sliderAccess(t, h, ui.RoleSlider, "Level")
	x, y := sliderPoint(a, 0)
	clickXY(h, x, y)
	number := sliderAccess(t, h, ui.RoleTextField, "Number")
	if value.Peek() != 0 || changes != 0 || number.Value != "0" || number.Invalid {
		t.Fatalf("press at current value committed the draft: value=%g changes=%d number=%+v", value.Peek(), changes, number)
	}
	h.Key(0, ui.KeyTab)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("150")
	h.Key(ui.Shift, ui.KeyTab)
	if !sliderAccess(t, h, ui.RoleTextField, "Number").Invalid {
		t.Fatal("navigation to the slider did not validate the draft")
	}
	h.Key(0, ui.KeyHome)
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if value.Peek() != 0 || changes != 0 || number.Value != "0" || number.Invalid {
		t.Fatalf("Home at the bound did not clear the draft: value=%g changes=%d number=%+v", value.Peek(), changes, number)
	}
	h.Key(0, ui.KeyEnd)
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if value.Peek() != 100 || changes != 1 || number.Value != "100" {
		t.Fatalf("End did not update both controls once: value=%g changes=%d number=%+v", value.Peek(), changes, number)
	}
}

func TestSliderInputSameValuePressDiscardsComposition(t *testing.T) {
	value := ui.NewSignal(0.0)
	var changes []float64
	h := testkit.New(t, func() {
		slider.Input(value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{Label: prop.Str("Level"), Step: 1, OnChange: func() { changes = append(changes, value.Peek()) }},
			InputLabel: prop.Str("Number"),
		})
	}, testkit.WithSize(340, 180))
	h.MustClick("Number")
	h.Key(0, ui.KeyEnd)
	h.Compose("7", 1)
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleSlider, "Level"), 0)
	pressXY(h, x, y)
	if value.Peek() != 0 || len(changes) != 0 {
		t.Fatalf("same-value press adopted composition: value=%g changes=%v", value.Peek(), changes)
	}
	releaseXY(h, x, y)
	if number := sliderAccess(t, h, ui.RoleTextField, "Number"); number.Value != "0" {
		t.Fatalf("same-value press retained composition: %+v", number)
	}
}

func TestSliderInputBlurRefreshesHostReadout(t *testing.T) {
	value := ui.NewSignal(60.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("Host value: %g", value.Get()) })
			slider.Input(value, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: prop.Str("Level"), Step: 1},
				InputLabel: prop.Str("Number"),
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(340, 180))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("59")
	h.KeyPress(0, ui.KeyTab)
	h.Advance(20 * time.Millisecond)
	if value.Peek() != 59 || !h.HasText("Host value: 59") {
		t.Fatalf("blur left stale host readout: value=%g texts=%v", value.Peek(), h.Texts())
	}
	h.KeyRelease(0, ui.KeyTab)
}

func TestSliderInputDraftRetentionAndExternalReplacement(t *testing.T) {
	value := ui.NewSignal(40.0)
	disabled := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	var changes []float64
	h := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Disabled(disabled).Children(func() {
			slider.Input(value, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: prop.Str("Level"), Step: 1, OnChange: func() { changes = append(changes, value.Peek()) }},
				InputLabel: prop.Str("Number"),
			})
		})
	}, testkit.WithSize(340, 180))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("059.0")
	h.Frame()
	number := sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "059.0" || value.Peek() != 40 || len(changes) != 0 || !number.Focused {
		t.Fatalf("ordinary build replaced valid draft: number=%+v value=%g changes=%v", number, value.Peek(), changes)
	}
	disabled.Set(true)
	h.Frame()
	h.Type("8")
	h.Key(0, ui.KeyEnter)
	disabled.Set(false)
	h.Frame()
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "059.0" {
		t.Fatalf("disable replaced draft: %+v", number)
	}
	hidden.Set(true)
	h.Frame()
	h.Frame()
	hidden.Set(false)
	h.Frame()
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "059.0" || value.Peek() != 40 || len(changes) != 0 {
		t.Fatalf("hide/disable replaced draft or edited: number=%+v value=%g changes=%v", number, value.Peek(), changes)
	}
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("59.5")
	hidden.Set(true)
	h.Frame()
	h.Frame()
	hidden.Set(false)
	h.Frame()
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "59.5" || number.Invalid || value.Peek() != 40 {
		t.Fatalf("hiding finished an off-step draft: number=%+v value=%g", number, value.Peek())
	}
	h.MustClick("Number")
	h.Key(0, ui.KeyEnter)
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "59.5" || !number.Invalid || value.Peek() != 40 {
		t.Fatalf("off-step draft was rounded or discarded: number=%+v value=%g", number, value.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("60.0")
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "60.0" || number.Invalid || len(number.ErrorMessage) != 0 || value.Peek() != 40 || len(changes) != 0 {
		t.Fatalf("editing did not clear error or changed host: number=%+v value=%g changes=%v", number, value.Peek(), changes)
	}
	value.Set(80)
	h.Frame()
	number = sliderAccess(t, h, ui.RoleTextField, "Number")
	if number.Value != "80" || number.Invalid || len(changes) != 0 {
		t.Fatalf("focused external update emitted an edit or kept draft: number=%+v changes=%v", number, changes)
	}
}

func TestSliderInputWindowFocusAndRetainedUndoRedo(t *testing.T) {
	value := ui.NewSignal(35.0)
	hidden := ui.NewSignal(false)
	var changes []float64
	h := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			slider.Input(value, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: prop.Str("Volume"), Step: 1, OnChange: func() { changes = append(changes, value.Peek()) }},
				InputLabel: prop.Str("Number"),
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(340, 180))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("072.0")
	h.SetFocused(false)
	h.Frame()
	h.SetFocused(true)
	if number := sliderAccess(t, h, ui.RoleTextField, "Number"); value.Peek() != 35 || len(changes) != 0 || number.Value != "072.0" || !number.Focused {
		t.Fatalf("window focus changed the pending edit: value=%g changes=%v number=%+v", value.Peek(), changes, number)
	}
	h.Key(0, ui.KeyEnter)
	hidden.Set(true)
	h.Frame()
	hidden.Set(false)
	h.Frame()
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyZ)
	if number := sliderAccess(t, h, ui.RoleTextField, "Number"); value.Peek() != 72 || number.Value != "35" {
		t.Fatalf("retained undo did not restore a draft: value=%g number=%+v", value.Peek(), number)
	}
	h.Key(0, ui.KeyEnter)
	h.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if number := sliderAccess(t, h, ui.RoleTextField, "Number"); value.Peek() != 35 || number.Value != "72" {
		t.Fatalf("retained redo did not restore a draft: value=%g number=%+v", value.Peek(), number)
	}
	h.Key(0, ui.KeyTab)
	if value.Peek() != 72 || !slices.Equal(changes, []float64{72, 35, 72}) {
		t.Fatalf("undo and redo commits: value=%g changes=%v", value.Peek(), changes)
	}
}

func TestSliderReturnedNativeIdentityAndCurrentCallback(t *testing.T) {
	value := ui.NewSignal(40.0)
	disabled := ui.NewSignal(false)
	var control ui.Element
	var changes, notices []float64
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			control = slider.Slider(value, 0, 100, slider.Options{
				Label:    prop.Str("Level"),
				Step:     10,
				OnChange: func() { changes = append(changes, value.Peek()) },
			}).Disabled(disabled).OnChange(func() {
				notices = append(notices, value.Peek())
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(340, 180))
	control.Focus()
	h.Frame()
	if !h.Focused("Level") {
		t.Fatal("returned control did not accept Focus")
	}
	h.Key(0, ui.KeyRight)
	if value.Peek() != 50 || !slices.Equal(changes, []float64{50}) || !slices.Equal(notices, []float64{50}) {
		t.Fatalf("native notice/callback not current: value=%g changes=%v notices=%v", value.Peek(), changes, notices)
	}
	value.Set(70)
	h.Frame()
	disabled.Set(true)
	h.Frame()
	h.Key(0, ui.KeyHome)
	a := sliderAccess(t, h, ui.RoleSlider, "Level")
	x, y := sliderPoint(a, .2)
	clickXY(h, x, y)
	h.Key(0, ui.KeyTab)
	if value.Peek() != 70 || !slices.Equal(changes, []float64{50}) || !h.Focused("Next") {
		t.Fatalf("disabled native control edited or trapped Tab: value=%g changes=%v", value.Peek(), changes)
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
			value := ui.NewSignal(config.min)
			h := testkit.New(t, func() {
				slider.Input(value, config.min, config.max, slider.SliderInputOptions{
					Options:    slider.Options{Label: prop.Str("Level"), Step: config.step},
					InputLabel: prop.Str("Number"),
				})
			}, testkit.WithSize(340, 180))
			h.MustClick("Number")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type(fmt.Sprint(config.max))
			h.Key(0, ui.KeyEnter)
			if value.Peek() != config.max || sliderAccess(t, h, ui.RoleTextField, "Number").Invalid {
				t.Fatalf("finite endpoint rejected: value=%g want=%g", value.Peek(), config.max)
			}
			h.Key(ui.Shift, ui.KeyTab)
			h.Key(0, ui.KeyHome)
			if value.Peek() != config.min {
				t.Fatalf("Home=%g want=%g", value.Peek(), config.min)
			}
			h.Key(0, ui.KeyEnd)
			if value.Peek() != config.max {
				t.Fatalf("End=%g want=%g", value.Peek(), config.max)
			}
		})
	}
}

// BenchmarkSliderInputWarmFrame measures steady-state warm frames for
// slider.Input with and without marks.
func BenchmarkSliderInputWarmFrame(b *testing.B) {
	for _, marked := range []bool{false, true} {
		b.Run(fmt.Sprintf("marks=%t", marked), func(b *testing.B) {
			value := ui.NewSignal(50.0)
			options := slider.SliderInputOptions{Options: slider.Options{Label: prop.Str("Level"), Step: 1}, InputLabel: prop.Str("Number")}
			if marked {
				options.Marks = []slider.SliderMark{{Value: 0, Label: "Low"}, {Value: 50, Label: "Mid"}, {Value: 100, Label: "High"}}
			}
			h := testkit.New(b, func() {
				slider.Input(value, 0, 100, options)
			}, testkit.WithSize(340, 180), testkit.WithReduceMotion(true))
			h.Advance(time.Second)
			h.Frame()
			b.ReportAllocs()
			for b.Loop() {
				h.Frame()
			}
		})
	}
}

func TestSliderNarrowLayoutAndDraftIdentity(t *testing.T) {
	v := ui.NewSignal(50.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			slider.Input(v, 0, 100, slider.SliderInputOptions{
				Options: slider.Options{
					Label:     prop.Str("Level"),
					Step:      1,
					StartIcon: icons.Volume1(),
					EndIcon:   icons.Volume2(),
				},
				InputLabel: prop.Str("Number"),
			})
		})
	}, testkit.WithSize(280, 180), testkit.WithMode(theme.AppearanceLight))
	h.MustClick("Number")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("unfinished")
	h.SetMode(theme.AppearanceDark)
	h.Resize(240, 180)
	h.SetLocale("en")
	h.Frame()
	for _, item := range []struct {
		role ui.AccessRole
		name string
	}{{ui.RoleSlider, "Level"}, {ui.RoleTextField, "Number"}} {
		a := sliderAccess(t, h, item.role, item.name)
		if a.Bounds.W <= 0 || a.Bounds.X < 16 || a.Bounds.X+a.Bounds.W > 224.1 {
			t.Fatalf("narrow bounds: %+v", a)
		}
	}
	a := sliderAccess(t, h, ui.RoleTextField, "Number")
	if !a.Focused || a.Value != "unfinished" || v.Peek() != 50 {
		t.Fatalf("presentation lost draft/focus %+v value %v", a, v.Peek())
	}
	h.Key(0, ui.KeyEnter)
	a = sliderAccess(t, h, ui.RoleTextField, "Number")
	if !a.Invalid || len(a.ErrorMessage) == 0 || !h.HasText("Enter a valid value from 0 to 100, in steps of 1.") {
		t.Fatalf("localized error %+v texts=%v", a, h.Texts())
	}
}

func TestSliderRangeDisabledAndMirrored(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Range"), Step: 10}).Disabled(disabled)
		})
	}, testkit.WithSize(280, 120))
	h.SetDirection(ui.RightToLeft)
	a := sliderAccess(t, h, ui.RoleGroup, "Range")
	x, y := sliderPoint(a, .7)
	clickXY(h, x, y)
	if low.Peek() != 30 || high.Peek() != 80 {
		t.Fatalf("mirrored range %v–%v", low.Peek(), high.Peek())
	}
	h.Key(0, ui.KeyRight)
	if low.Peek() != 20 {
		t.Fatal("mirrored arrow")
	}
	disabled.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnd)
	tttX, tttY := sliderPoint(a, .5)
	clickXY(h, tttX, tttY)
	if low.Peek() != 20 || high.Peek() != 80 {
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
				value := ui.NewSignal(config.min)
				low := ui.NewSignal(config.min)
				high := ui.NewSignal(config.max)
				testkit.New(t, func() {
					options := slider.Options{Step: config.step, Marks: config.marks}
					switch family {
					case "single":
						slider.Slider(value, config.min, config.max, options)
					case "range":
						slider.RangeSlider(low, high, config.min, config.max, options)
					case "numeric":
						slider.Input(value, config.min, config.max, slider.SliderInputOptions{Options: options})
					case "elastic":
						slider.ElasticSlider(value, config.min, config.max, slider.ElasticSliderOptions{Step: config.step})
					}
				}, testkit.WithSize(240, 100))
			})
		}
	}
}

func TestSliderMarksRemountUpdatesLabels(t *testing.T) {
	rev := ui.NewSignal(0)
	marksSets := [][]slider.SliderMark{
		{{Value: 0, Label: "Low"}, {Value: 100, Label: "High"}},
		{{Value: 50, Label: "Middle"}, {Value: 100, Label: "High"}},
		{{Value: 50, Label: "Middle"}},
	}
	h := testkit.New(t, func() {
		ui.DynamicOn(rev.Get, func(i int) {
			slider.Slider(ui.NewSignal(50.0), 0, 100, slider.Options{Label: prop.Str("Level"), Marks: marksSets[i]})
		})
	}, testkit.WithSize(280, 120))
	before := h.MustFind("Low")
	rev.Set(1)
	h.Frame()
	if h.HasText("Low") || h.MustFind("Middle").X <= before.X {
		t.Fatalf("updated mark did not move and relabel: %v", h.Texts())
	}
	rev.Set(2)
	h.Frame()
	if h.HasText("High") || !h.HasText("Middle") {
		t.Fatalf("unexpected marks after truncation: %v", h.Texts())
	}
}

func TestSliderMarksAlignWithNativeThumbInset(t *testing.T) {
	v := ui.NewSignal(50.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			slider.Slider(v, 0, 100, slider.Options{
				Label: prop.Str("Level"),
				Step:  10,
				Marks: []slider.SliderMark{{Value: 0, Label: "Low"}, {Value: 50, Label: "Mid"}, {Value: 100, Label: "High"}},
			})
		})
	}, testkit.WithSize(280, 150), testkit.WithMode(theme.AppearanceDark))
	sl := sliderAccess(t, h, ui.RoleSlider, "Level").Bounds
	low := h.MustFind("Low")
	high := h.MustFind("High")
	mid := h.MustFind("Mid")
	if math.Abs(float64(low.X-(sl.X+10))) > .1 || math.Abs(float64(high.X+high.W-(sl.X+sl.W-10))) > .1 || math.Abs(float64(mid.X+mid.W/2-(sl.X+sl.W/2))) > .1 {
		t.Fatalf("marks do not match native scale: slider=%+v low=%+v mid=%+v high=%+v", sl, low, mid, high)
	}
}

func TestSliderEndpointIconsAllowKeyboardStep(t *testing.T) {
	v := ui.NewSignal(40.0)
	h := testkit.New(t, func() {
		slider.Slider(v, 0, 100, slider.Options{
			Label:     prop.Str("Volume"),
			Step:      10,
			StartIcon: icons.Volume1(),
			EndIcon:   icons.Volume2(),
		})
	}, testkit.WithSize(320, 120))
	h.MustClick("Volume")
	if !h.Focused("Volume") {
		t.Fatal("slider did not receive focus")
	}
	before := v.Peek()
	h.Key(0, ui.KeyRight)
	if v.Peek() <= before {
		t.Fatalf("keyboard step failed with endpoint icons: before=%g after=%g", before, v.Peek())
	}
}

func TestSliderDragCanceled(t *testing.T) {
	for _, cause := range []string{"window", "route", "disabled", "remount"} {
		t.Run(cause, func(t *testing.T) { testSliderDragCanceled(t, cause) })
	}
}

func testSliderDragCanceled(t *testing.T, cause string) {
	for _, control := range []string{"linear", "range", "elastic", "reasoning"} {
		t.Run(control, func(t *testing.T) {
			first := ui.NewSignal(25.0)
			firstHigh := ui.NewSignal(75.0)
			firstEffort := ui.NewSignal("medium")
			second := ui.NewSignal(25.0)
			secondHigh := ui.NewSignal(75.0)
			secondEffort := ui.NewSignal("medium")

			useSecond := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			changes := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
					ui.DynamicOn(useSecond.Get, func(alt bool) {
						valSig, hiSig, effSig := first, firstHigh, firstEffort
						if alt {
							valSig, hiSig, effSig = second, secondHigh, secondEffort
						}
						o := slider.Options{
							Label:    prop.Str("Level"),
							OnChange: func() { changes++ },
						}
						switch control {
						case "linear":
							slider.Slider(valSig, 0, 100, o)
						case "range":
							slider.RangeSlider(valSig, hiSig, 0, 100, o)
						case "elastic":
							slider.ElasticSlider(valSig, 0, 100, slider.ElasticSliderOptions{
								Label:    o.Label,
								OnChange: o.OnChange,
							})
						case "reasoning":
							modelpicker.ReasoningSlider(effSig, []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "medium", Label: "Medium"}, {ID: "high", Label: "High"}, {ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true}}, modelpicker.ReasoningSliderOptions{
								Label:    o.Label,
								OnChange: func(string) { changes++ },
							})
						}
					})
				})
			}, testkit.WithSize(340, 120))

			role := ui.RoleSlider
			if control == "range" {
				role = ui.RoleGroup
			}
			track := sliderAccess(t, h, role, "Level").Bounds
			y := track.Y + track.H/2
			start, end := track.X+track.W*.35, track.X+track.W*.9
			pressXY(h, start, y)
			switch cause {
			case "window":
				h.SetWindowHidden(true)
				h.SetWindowHidden(false)
			case "route":
				hidden.Set(true)
				h.Frame()
				h.Frame()
				hidden.Set(false)
			case "disabled":
				disabled.Set(true)
				h.Frame()
				disabled.Set(false)
			case "remount":
				second.Set(first.Peek())
				secondHigh.Set(firstHigh.Peek())
				secondEffort.Set(firstEffort.Peek())
				useSecond.Set(true)
			}
			curVal, curHigh, curEffort := first, firstHigh, firstEffort
			if useSecond.Peek() {
				curVal, curHigh, curEffort = second, secondHigh, secondEffort
			}
			wantValue := curVal.Peek()
			wantHigh := curHigh.Peek()
			wantEffort := curEffort.Peek()
			wantChanges := changes
			h.Frame()
			moveXY(h, end, y)
			releaseXY(h, end, y)
			if curVal.Peek() != wantValue || curHigh.Peek() != wantHigh || curEffort.Peek() != wantEffort || changes != wantChanges {
				t.Fatalf("canceled drag edited the model: value=%g/%g high=%g/%g effort=%q/%q changes=%d/%d",
					curVal.Peek(), wantValue, curHigh.Peek(), wantHigh, curEffort.Peek(), wantEffort, changes, wantChanges)
			}
			clickXY(h, end, y)
			if changes == wantChanges {
				t.Fatal("fresh pointer action was not accepted")
			}
		})
	}
}

func TestSliderInputRemountAtSameValueDiscardsDraft(t *testing.T) {
	first := ui.NewSignal(30.0)
	second := ui.NewSignal(30.0)
	useSecond := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(useSecond.Get, func(alt bool) {
			sig := first
			if alt {
				sig = second
			}
			slider.Input(sig, 0, 100, slider.SliderInputOptions{
				Options:    slider.Options{Label: prop.Str("Level"), OnChange: func() { changes++ }},
				InputLabel: prop.Str("Exact level"),
			})
		})
	}, testkit.WithSize(340, 120))
	editor := sliderAccess(t, h, ui.RoleTextField, "Exact level")
	clickXY(h, editor.Bounds.X+editor.Bounds.W/2, editor.Bounds.Y+editor.Bounds.H/2)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("62")
	useSecond.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if first.Peek() != 30 || second.Peek() != 30 || changes != 0 {
		t.Fatalf("draft from previous binding was adopted: first=%g second=%g callbacks=%d", first.Peek(), second.Peek(), changes)
	}
}

func TestSliderInputIMECommitKeepsDraft(t *testing.T) {
	value := ui.NewSignal(25.0)
	changes := 0
	h := testkit.New(t, func() {
		slider.Input(value, 0, 100, slider.SliderInputOptions{
			Options:    slider.Options{OnChange: func() { changes++ }},
			InputLabel: prop.Str("Exact level"),
		})
	}, testkit.WithSize(340, 120))
	h.MustClick("Exact level")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Compose("62", 2)
	h.Key(0, ui.KeyEnter)
	if value.Peek() != 25 || changes != 0 {
		t.Fatal("composition Enter committed the slider")
	}
	h.Type("62")
	draft := sliderAccess(t, h, ui.RoleTextField, "Exact level").Value
	if value.Peek() != 25 || changes != 0 || draft != "62" {
		t.Fatalf("IME commit changed value or lost the draft: value=%g changes=%d draft=%q", value.Peek(), changes, draft)
	}
	h.Key(0, ui.KeyEnter)
	if value.Peek() != 62 || changes != 1 {
		t.Fatalf("explicit Enter failed: value=%g changes=%d", value.Peek(), changes)
	}
}

func TestRangeClampsBothEndpointsBeforeReturning(t *testing.T) {
	for _, tc := range []struct {
		name                string
		low, high, endpoint float64
	}{
		{name: "below", low: -20, high: -10, endpoint: 0},
		{name: "above", low: 130, high: 120, endpoint: 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low := ui.NewSignal(tc.low)
			high := ui.NewSignal(tc.high)
			testkit.New(t, func() {
				slider.RangeSlider(low, high, 0, 100, slider.Options{Step: 5})
				if low.Peek() != tc.endpoint || high.Peek() != tc.endpoint {
					t.Fatalf("construction returned out-of-range endpoints %g, %g; want %g, %g", low.Peek(), high.Peek(), tc.endpoint, tc.endpoint)
				}
			}, testkit.WithSize(340, 120))
		})
	}
}

func TestSliderControlSwitchCancelsDrag(t *testing.T) {
	value := ui.NewSignal(25.0)
	low := ui.NewSignal(25.0)
	high := ui.NewSignal(75.0)
	useRange := ui.NewSignal(false)
	h := testkit.New(t, func() {
		o := slider.Options{Label: prop.Str("Level")}
		ui.Show(useRange, func() {
			slider.RangeSlider(low, high, 0, 100, o)
		}, func() {
			slider.Slider(value, 0, 100, o)
		})
	}, testkit.WithSize(340, 120))
	track := sliderAccess(t, h, ui.RoleSlider, "Level")
	x, y := sliderPoint(track, .4)
	pressXY(h, x, y)
	useRange.Set(true)
	h.Frame()
	x, y = sliderPoint(track, .9)
	releaseXY(h, x, y)
	if low.Peek() != 25 || high.Peek() != 75 {
		t.Fatalf("single slider's press moved the new range: low=%g high=%g", low.Peek(), high.Peek())
	}
}

func TestSliderExternalAssignmentSupersedesHeldDrag(t *testing.T) {
	for _, control := range []string{"single", "single-stepped", "range", "range-stepped"} {
		for _, mode := range []string{"host-frame", "host-frame-outside", "onchange-override"} {
			t.Run(control+"/"+mode, func(t *testing.T) {
				v := ui.NewSignal(50.0)
				low := ui.NewSignal(20.0)
				high := ui.NewSignal(80.0)
				changes := 0
				override := false
				step := 0.0
				if strings.HasSuffix(control, "-stepped") {
					step = 5
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
						o := slider.Options{
							Label: prop.Str("Level"),
							Step:  step,
							OnChange: func() {
								changes++
								if override {
									if strings.HasPrefix(control, "range") {
										low.Set(15)
									} else {
										v.Set(15)
									}
								}
							},
						}
						if strings.HasPrefix(control, "range") {
							slider.RangeSlider(low, high, 0, 100, o)
						} else {
							slider.Slider(v, 0, 100, o)
						}
					})
				}, testkit.WithSize(320, 160))

				role := ui.RoleSlider
				if strings.HasPrefix(control, "range") {
					role = ui.RoleGroup
				}
				track := sliderAccess(t, h, role, "Level")
				startX, midY := sliderPoint(track, .30)
				endX, _ := sliderPoint(track, .90)

				if mode == "onchange-override" {
					override = true
					pressXY(h, startX, midY)
					override = false
				} else {
					pressXY(h, startX, midY)
					if mode == "host-frame-outside" {
						// Move vertically outside the track while still holding primary capture.
						moveXY(h, startX+15, midY+60)
					}
					if strings.HasPrefix(control, "range") {
						low.Set(15)
					} else {
						v.Set(15)
					}
					h.Frame()
				}

				wantChanges := changes
				if strings.HasPrefix(control, "range") {
					if low.Peek() != 15 {
						t.Fatalf("host assignment did not hold on frame: low=%g high=%g", low.Peek(), high.Peek())
					}
				} else {
					if v.Peek() != 15 {
						t.Fatalf("host assignment did not hold on frame: v=%g", v.Peek())
					}
				}

				// Residual drag motion and release from the old pointer press must not overwrite the host value.
				moveXY(h, endX, midY)
				h.Frame()
				releaseXY(h, endX, midY)
				h.Frame()
				if strings.HasPrefix(control, "range") {
					if low.Peek() != 15 || high.Peek() != 80 || changes != wantChanges {
						t.Fatalf("stale range drag overwrote host value: low=%g high=%g changes=%d/%d", low.Peek(), high.Peek(), changes, wantChanges)
					}
				} else {
					if v.Peek() != 15 || changes != wantChanges {
						t.Fatalf("stale single drag overwrote host value: v=%g changes=%d/%d", v.Peek(), changes, wantChanges)
					}
				}

				// A fresh click/drag afterwards must work normally.
				freshX, _ := sliderPoint(track, .40)
				clickXY(h, freshX, midY)
				if changes <= wantChanges {
					t.Fatalf("fresh click after retired drag did not update slider: changes=%d/%d", changes, wantChanges)
				}
				if strings.HasPrefix(control, "range") {
					if math.Abs(low.Peek()-40) > 1 {
						t.Fatalf("fresh range click got low=%g, want ~40", low.Peek())
					}
				} else {
					if math.Abs(v.Peek()-40) > 1 {
						t.Fatalf("fresh single click got v=%g, want ~40", v.Peek())
					}
				}
			})
		}
	}
}

func TestSliderKeyboardStepWhilePointerHeldRetiresDragAndKeepsFocus(t *testing.T) {
	for _, step := range []float64{10, 0} {
		t.Run(fmt.Sprintf("step=%g", step), func(t *testing.T) {
			v := ui.NewSignal(50.0)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
					slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Level"), Step: step})
				})
			}, testkit.WithSize(320, 140))

			track := sliderAccess(t, h, ui.RoleSlider, "Level")
			midX, midY := sliderPoint(track, .50)
			leftX, _ := sliderPoint(track, .20)

			pressXY(h, midX, midY)
			if math.Abs(v.Peek()-50) > 1 {
				t.Fatalf("initial press got v=%g, want ~50", v.Peek())
			}
			// Step with keyboard while primary pointer is still held.
			h.Key(0, ui.KeyRight)
			stepped := v.Peek()
			if stepped <= 50 {
				t.Fatalf("KeyRight while held did not advance value: v=%g", v.Peek())
			}
			// Subsequent frame, pointer move, and release must not pull value back.
			h.Frame()
			moveXY(h, leftX, midY)
			h.Frame()
			releaseXY(h, leftX, midY)
			h.Frame()
			if v.Peek() != stepped {
				t.Fatalf("held pointer pulled keyboard-stepped value back: got %g, want %g", v.Peek(), stepped)
			}
			// Keyboard focus must remain on the slider for continued stepping.
			if !h.Focused("Level") {
				t.Fatal("slider lost focus after keyboard step retired held drag")
			}
			h.Key(0, ui.KeyRight)
			if v.Peek() <= stepped {
				t.Fatalf("follow-up KeyRight failed after drag retirement: got %g, want > %g", v.Peek(), stepped)
			}
		})
	}
}

func TestSliderExternalWriteWhileNotPressedPreservesFocus(t *testing.T) {
	v := ui.NewSignal(40.0)
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(16), s.Gap(12)).Children(func() {
			slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Single"), Step: 10})
			slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Range"), Step: 10})
		})
	}, testkit.WithSize(320, 200))
	h.SetLocale("en")

	// Single slider keeps focus across external assignment when idle.
	sTrack := sliderAccess(t, h, ui.RoleSlider, "Single")
	sx, sy := sliderPoint(sTrack, .4)
	clickXY(h, sx, sy)
	if !h.Focused("Single") {
		t.Fatal("single slider did not focus")
	}
	v.Set(70)
	h.Frame()
	if !h.Focused("Single") {
		t.Fatal("idle external write dropped single slider focus")
	}
	h.Key(0, ui.KeyRight)
	if v.Peek() != 80 {
		t.Fatalf("single slider arrow after idle write got %g, want 80", v.Peek())
	}

	// Range slider keeps thumb focus across external assignment when idle.
	rTrack := sliderAccess(t, h, ui.RoleGroup, "Range")
	rx, ry := sliderPoint(rTrack, .2)
	clickXY(h, rx, ry)
	if !sliderAccess(t, h, ui.RoleSlider, "Range minimum").Focused {
		t.Fatal("range minimum thumb did not focus")
	}
	low.Set(40)
	h.Frame()
	if !sliderAccess(t, h, ui.RoleSlider, "Range minimum").Focused {
		t.Fatal("idle external write dropped range thumb focus")
	}
	h.Key(0, ui.KeyRight)
	if low.Peek() != 50 {
		t.Fatalf("range thumb arrow after idle write got %g, want 50", low.Peek())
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
			low := ui.NewSignal(tc.low)
			high := ui.NewSignal(tc.high)
			changes := 0
			h := testkit.New(t, func() {
				slider.RangeSlider(low, high, 0, 100, slider.Options{
					Step:         5,
					Label:        prop.Str("Range"),
					OnChange:     func() { changes++ },
					FormatBubble: func(v float64) string { return fmt.Sprintf("Value %.0f", v) },
				})
			}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if tc.rtl {
				h.SetDirection(ui.RightToLeft)
			}
			thumbLabel := "Range " + tc.thumb
			thumb := sliderAccess(t, h, ui.RoleSlider, thumbLabel).Bounds
			track := sliderAccess(t, h, ui.RoleGroup, "Range")
			x, y := thumb.X+thumb.W/2, thumb.Y+thumb.H/2
			at := float32(tc.dragTo / 100)
			if tc.rtl {
				at = 1 - at
			}
			end, _ := sliderPoint(track, at)
			pressXY(h, x, y)
			moveXY(h, end, y)
			if !h.Focused(thumbLabel) || sliderAccess(t, h, ui.RoleSlider, thumbLabel).Now != tc.dragTo {
				t.Fatalf("drag fixture: focus=%t range=%g..%g want %s at %g", h.Focused(thumbLabel), low.Peek(), high.Peek(), tc.thumb, tc.dragTo)
			}
			wantChanges := changes
			if low.Peek() != tc.wantLow || high.Peek() != tc.wantHigh {
				wantChanges++
			}
			h.Key(0, tc.key)
			moveXY(h, x, y)
			if tc.cancel {
				h.CancelPress()
			} else {
				releaseXY(h, x, y)
			}
			if low.Peek() != tc.wantLow || high.Peek() != tc.wantHigh || changes != wantChanges || !h.Focused(thumbLabel) {
				t.Fatalf("after key and release: range=%g..%g changes=%d focus=%t, want %g..%g changes=%d",
					low.Peek(), high.Peek(), changes, h.Focused(thumbLabel), tc.wantLow, tc.wantHigh, wantChanges)
			}
			bubbleValue := low.Peek()
			if tc.thumb == "maximum" {
				bubbleValue = high.Peek()
			}
			if !tc.cancel && !h.HasText(fmt.Sprintf("Value %.0f", bubbleValue)) {
				t.Fatal("release cleared the keyboard step bubble")
			}
			fresh, _ := sliderPoint(track, .25)
			clickXY(h, fresh, y)
			if changes != wantChanges+1 || low.Peek() > high.Peek() {
				t.Fatalf("new press: range=%g..%g changes=%d", low.Peek(), high.Peek(), changes)
			}
		})
	}
}

func TestRangeSliderKeyboardAndTrackClickInOneFrame(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)
	changes := 0
	h := testkit.New(t, func() {
		slider.RangeSlider(low, high, 0, 100, slider.Options{
			Step:     5,
			Label:    prop.Str("Range"),
			OnChange: func() { changes++ },
		}).KeepFocus()
	}, testkit.WithSize(400, 140))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleGroup, "Range"), .4)
	pressXY(h, x, y)
	h.Key(0, ui.KeyRight)
	releaseXY(h, x, y)
	h.Frame()
	if low.Peek() != 45 || high.Peek() != 80 || changes != 2 || !h.Focused("Range minimum") {
		t.Fatalf("track click and step: range=%g..%g changes=%d focus=%t", low.Peek(), high.Peek(), changes, h.Focused("Range minimum"))
	}
}

func TestRangeSliderKeyClaimEndsOnRemountOrNewPress(t *testing.T) {
	for _, mode := range []string{"remount", "new press before build"} {
		t.Run(mode, func(t *testing.T) {
			low0, high0 := ui.NewSignal(20.0), ui.NewSignal(90.0)
			low1, high1 := ui.NewSignal(10.0), ui.NewSignal(70.0)
			useSecond := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.DynamicOn(useSecond.Get, func(alt bool) {
					lo, hi := low0, high0
					if alt {
						lo, hi = low1, high1
					}
					slider.RangeSlider(lo, hi, 0, 100, slider.Options{
						Label: prop.Str("Range"),
						Step:  5,
					})
				})
			}, testkit.WithSize(400, 140))
			track := sliderAccess(t, h, ui.RoleGroup, "Range")
			x, y := sliderPoint(track, .2)
			middle, _ := sliderPoint(track, .4)
			next, _ := sliderPoint(track, .7)
			pressXY(h, x, y)
			moveXY(h, middle, y)
			h.Key(0, ui.KeyRight)
			if low0.Peek() != 45 {
				t.Fatalf("key did not take the thumb: %g..%g", low0.Peek(), high0.Peek())
			}
			if mode == "remount" {
				useSecond.Set(true)
				h.Frame()
				moveXY(h, next, y)
				releaseXY(h, next, y)
				if low1.Peek() != 10 || high1.Peek() != 70 {
					t.Fatalf("previous press reached new binding: %g..%g", low1.Peek(), high1.Peek())
				}
				x, _ = sliderPoint(track, .3)
				clickXY(h, x, y)
				if low1.Peek() != 30 || high1.Peek() != 70 {
					t.Fatalf("fresh press missed new binding: %g..%g", low1.Peek(), high1.Peek())
				}
			} else {
				releaseXY(h, middle, y)
				pressXY(h, next, y)
				releaseXY(h, next, y)
				if low0.Peek() != 45 || high0.Peek() != 70 {
					t.Fatalf("fresh press after keyboard edit: %g..%g", low0.Peek(), high0.Peek())
				}
			}
		})
	}
}

func TestSliderCallerOnHoverPreservesInternalHoverState(t *testing.T) {
	val := ui.NewSignal(50.0)
	callerHover := false
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(20)).Children(func() {
			slider.Slider(val, 0, 100, slider.Options{
				Label: prop.Str("Volume"),
			}).OnHover(func(in bool) { callerHover = in })
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	moveXY(h, 4, 4)
	h.Frame()

	sl := h.MustAccessByRole(ui.RoleSlider, "Volume").Bounds
	before := testkit.CloneRGBA(h.Image())

	moveXY(h, sl.X+sl.W/2, sl.Y+sl.H/2)
	h.Frame()
	after := h.Image()

	if !callerHover {
		t.Fatal("caller OnHover was not notified")
	}
	diffs := 0
	for y := int(sl.Y); y < int(sl.Y+sl.H); y++ {
		for x := int(sl.X); x < int(sl.X+sl.W); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				diffs++
			}
		}
	}
	if diffs == 0 {
		t.Fatal("caller OnHover clobbered internal Slider hover visual state")
	}
}

func TestRangeSliderThumbLabelsFollowLocale(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)

	h := testkit.New(t, func() {
		c := ui.Current()
		ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
			slider.RangeSlider(low, high, 0, 100, slider.Options{
				Label: func() string {
					if c.Locale() == "en" {
						return "Spend range"
					}
					return "消耗范围"
				},
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))

	h.SetLocale("zh-Hans")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleSlider, "消耗范围 最小值"); !ok {
		t.Fatalf("zh-Hans range missing localized minimum thumb label: %+v", h.AccessAll())
	}
	if _, ok := h.AccessByRole(ui.RoleSlider, "消耗范围 最大值"); !ok {
		t.Fatalf("zh-Hans range missing localized maximum thumb label: %+v", h.AccessAll())
	}
	if _, ok := h.AccessByRole(ui.RoleSlider, "消耗范围 minimum"); ok {
		t.Fatal("zh-Hans range exposed hardcoded English minimum suffix")
	}

	h.SetLocale("en")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleSlider, "Spend range minimum"); !ok {
		t.Fatalf("en range missing minimum thumb label: %+v", h.AccessAll())
	}
	if _, ok := h.AccessByRole(ui.RoleSlider, "Spend range maximum"); !ok {
		t.Fatalf("en range missing maximum thumb label: %+v", h.AccessAll())
	}
}
