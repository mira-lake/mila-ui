package slider

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderMark names a position on the numerical scale. Use sparse, short labels
// that remain distinct at the consuming layout's narrowest width.
type SliderMark struct {
	Value float64
	Label string
}

// Options configures a horizontal native slider. Step zero is continuous;
// a positive Step divides Max-Min into equal intervals, including both ends.
// Marks label positions without changing the allowed values. Icons decorate the
// endpoints; Label supplies the actual control's accessible name.
type Options struct {
	Label              string
	Step               float64
	Marks              []SliderMark
	StartIcon, EndIcon *ui.SVG
	Disabled           bool
	OnChange           func()
}

// Slider sets a caller-owned value. It returns the native focusable slider for
// this build, including its Changed notice and native pointer/keyboard behavior.
// Keep value and a stable key with the original host. Bounds must be finite,
// min < max, and Step must be zero or a positive divisor of max-min.
func Slider(c *ui.Context, value *float64, min, max float64, o Options) ui.Element {
	checkSliderBounds(min, max, o)
	var control ui.Element
	sliderLayout(c, min, max, o, func(track ui.Element) {
		state := keySliderSingleControl(c, track, value, o.Disabled)
		if o.Step > 0 {
			control = ui.StepSlider(c, value, min, max, o.Step)
		} else {
			control = ui.Slider(c, value, min, max)
		}
		control.FillWidth().MinWidth(0).Shrink(1).Label(o.Label).Disabled(o.Disabled).OnChange(o.OnChange)
		recordSliderSingleControl(c, track, control, state, value)
	})
	return control
}

// RangeSlider edits ordered low/high values with two independently focusable
// native thumbs. The thumbs cannot cross; Tab selects the other endpoint.
// The native control clamps supplied values into the ordered range. Initialize
// finite in-range values in the host; this is not a validator for external data.
// The returned element is the native range group, with its Changed notice.
func RangeSlider(c *ui.Context, low, high *float64, min, max float64, o Options) ui.Element {
	checkSliderBounds(min, max, o)
	// Clamp both inputs before MyGo orders them. Its native normalization
	// clamps only one side of each endpoint and can leave the first build
	// out of order when both supplied values are outside the same bound.
	*low = math.Max(min, math.Min(max, *low))
	*high = math.Max(min, math.Min(max, *high))
	var control ui.Element
	sliderLayout(c, min, max, o, func(track ui.Element) {
		state := keySliderRangeControl(c, track, low, high, o.Disabled)
		control = ui.RangeSlider(c, low, high, min, max, o.Step).
			FillWidth().MinWidth(0).Shrink(1).Label(o.Label).Disabled(o.Disabled).OnChange(o.OnChange)
		recordSliderRangeControl(track, control, state, low, high)
	})
	return control
}

func sliderLayout(c *ui.Context, min, max float64, o Options, build func(ui.Element)) {
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
		endpoint := func(key string, icon *ui.SVG) {
			if icon != nil {
				c.Key(key)
				ui.Box(c).Size(theme.IconLarge, 36).Center().Children(func() {
					ui.Icon(c, icon).Size(theme.IconLarge, theme.IconLarge).TextColor(theme.TokensFor(c.Theme()).Text.Muted).AccessHidden(true)
				})
			}
		}
		endpoint("start", o.StartIcon)
		c.Key("track")
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			track := ui.Row(c).FillWidth().MinWidth(0).MinHeight(36).AlignItems(ui.Center)
			track.Children(func() { build(track) })
			if len(o.Marks) > 0 {
				sliderMarks(c, min, max, o.Marks)
			}
		})
		endpoint("end", o.EndIcon)
	})
}

type sliderControlState[T comparable] struct {
	source         T
	key            *sliderControlKey
	seen           bool
	cut            bool
	pressed        bool
	hasValue       bool
	lastValue      float64
	hasPair        bool
	lastLow        float64
	lastHigh       float64
	pendingKeyStep bool
	retireNext     bool
	restoreFocus   bool
	observeKey     func(ui.InputEvent)
	observeRange   func(ui.InputEvent)
}

type sliderControlKey struct{ _ byte }

func sameSliderFloat(a, b float64) bool {
	return a == b || (math.IsNaN(a) && math.IsNaN(b))
}

func isSliderStepKey(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown || ev.Mods != 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd:
		return true
	}
	return false
}

func keySliderControlState[T comparable](c *ui.Context, scope ui.Element, source T, disabled bool) (*sliderControlState[T], bool, bool) {
	s := ui.Local(scope, "slider-control", func() sliderControlState[T] {
		return sliderControlState[T]{source: source, key: new(sliderControlKey)}
	})
	visible := scope.InView()
	s.seen = s.seen || visible
	cut := c.WindowHidden() || disabled || scope.IsDisabled() || s.seen && !visible
	rebound := source != s.source
	rotated := false
	if (cut && !s.cut) || rebound {
		// Native pointer capture belongs to the old control (or range thumb).
		// Retiring its key ends capture even if the platform sends no release.
		s.key = new(sliderControlKey)
		s.pressed = false
		s.pendingKeyStep = false
		s.retireNext = false
		s.restoreFocus = false
		if rebound {
			s.hasValue = false
			s.hasPair = false
		}
		rotated = true
	}
	s.source, s.cut = source, cut
	return s, cut, rotated
}

func keySliderControl[T comparable](c *ui.Context, scope ui.Element, source T, disabled bool) bool {
	s, cut, _ := keySliderControlState(c, scope, source, disabled)
	c.Key(s.key)
	return cut
}

func keySliderSingleControl(c *ui.Context, scope ui.Element, value *float64, disabled bool) *sliderControlState[*float64] {
	s, _, rotated := keySliderControlState(c, scope, value, disabled)
	if !rotated {
		externalWrite := s.hasValue && !sameSliderFloat(*value, s.lastValue)
		switch {
		case s.retireNext:
			s.key = new(sliderControlKey)
			s.pressed = false
			s.pendingKeyStep = false
			s.retireNext = false
			s.restoreFocus = true
		case s.pressed && externalWrite:
			// An external host assignment while primary pointer capture is held
			// supersedes the in-flight drag; rotate key before native input runs.
			s.key = new(sliderControlKey)
			s.pressed = false
			s.pendingKeyStep = false
			s.retireNext = false
			s.restoreFocus = false
		}
	}
	c.Key(s.key)
	return s
}

func recordSliderSingleControl(c *ui.Context, scope, control ui.Element, s *sliderControlState[*float64], value *float64) {
	if s.restoreFocus && !control.IsDisabled() && !c.WindowHidden() {
		control.Focus()
	}
	s.restoreFocus = false
	s.hasValue, s.lastValue = true, *value
	btn, held := control.PressedButton()
	s.pressed = held && btn == 0 && !control.IsDisabled()
	if s.pendingKeyStep {
		s.pendingKeyStep = false
		if s.pressed {
			s.retireNext = true
		}
	}
	if s.pressed {
		if s.observeKey == nil {
			s.observeKey = func(ev ui.InputEvent) {
				if s.pressed && isSliderStepKey(ev) {
					s.pendingKeyStep = true
				}
			}
		}
		scope.ObserveInput(s.observeKey)
	}
}

func keySliderRangeControl(c *ui.Context, scope ui.Element, low, high *float64, disabled bool) *sliderControlState[[2]*float64] {
	s, _, rotated := keySliderControlState(c, scope, [2]*float64{low, high}, disabled)
	if !rotated {
		externalWrite := s.hasPair && (!sameSliderFloat(*low, s.lastLow) || !sameSliderFloat(*high, s.lastHigh))
		if s.pressed && externalWrite {
			s.key = new(sliderControlKey)
			s.pressed = false
		}
	}
	c.Key(s.key)
	return s
}

func recordSliderRangeControl(scope, control ui.Element, s *sliderControlState[[2]*float64], low, high *float64) {
	s.hasPair, s.lastLow, s.lastHigh = true, *low, *high
	if control.IsDisabled() || s.cut {
		s.pressed = false
		return
	}
	if s.observeRange == nil {
		s.observeRange = func(ev ui.InputEvent) {
			if ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				s.pressed = true
			case ui.InputPointerUp:
				s.pressed = false
			}
		}
	}
	scope.ObserveInput(s.observeRange)
}

func sliderMarks(c *ui.Context, min, max float64, marks []SliderMark) {
	// Match the native thumb's half-width, not the surrounding hit rectangle.
	ui.Box(c).FillWidth().Height(20).PaddingX(c.Theme().Space(2.5)).AccessHidden(true).Children(func() {
		ui.Box(c).FillWidth().Height(20).Children(func() {
			for i, mark := range marks {
				c.Key(i)
				at := float32((mark.Value - min) / (max - min))
				label := ui.Text(c, mark.Label).Absolute().Top(0).StartPercent(at * 100).
					Width(48).MarginStart(-24).FontSize(theme.FontCaption).TextColor(theme.TokensFor(c.Theme()).Text.Muted).SingleLine().TextAlign(ui.Center)
				if at == 0 {
					label.MarginStart(0).TextAlign(ui.Start)
				} else if at == 1 {
					label.MarginStart(-48).TextAlign(ui.End)
				}
			}
		})
	})
}

func checkSliderBounds(min, max float64, o Options) {
	span := max - min
	if math.IsNaN(min) || math.IsNaN(max) || math.IsInf(min, 0) || math.IsInf(max, 0) || span <= 0 || math.IsInf(span, 0) {
		panic("mila: slider requires finite increasing bounds")
	}
	if math.IsNaN(o.Step) || math.IsInf(o.Step, 0) || o.Step < 0 {
		panic("mila: slider step must be finite and nonnegative")
	}
	if o.Step > 0 {
		intervals := span / o.Step
		// Native tick painting assumes that the final stop reaches the endpoint.
		if math.IsInf(intervals, 0) || intervals < 1 || math.Abs(intervals-math.Round(intervals)) > 1e-8 {
			panic("mila: slider step must divide its range into equal intervals")
		}
	}
	for _, mark := range o.Marks {
		if math.IsNaN(mark.Value) || mark.Value < min || mark.Value > max {
			panic("mila: slider mark must be within its range")
		}
	}
}

// paintSliderFocus follows the native outer ring geometry at the painted
// thumb or track bounds rather than the enclosing slider hit box.
func paintSliderFocus(p *ui.Painter, r ui.Rect, radius float32, focus theme.FocusTokens) {
	width := focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	d := focus.Offset + width
	r = ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
	if r.W > 0 && r.H > 0 {
		p.Stroke(r, focus.Ring, max(0, radius+d), width)
	}
}
