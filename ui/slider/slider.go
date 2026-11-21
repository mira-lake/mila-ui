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

// SliderOptions configures a horizontal native slider. Step zero is continuous;
// a positive Step divides Max-Min into equal intervals, including both ends.
// Marks label positions without changing the allowed values. Icons decorate the
// endpoints; Label supplies the actual control's accessible name.
type SliderOptions struct {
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
func Slider(c *ui.Context, value *float64, min, max float64, o SliderOptions) ui.Element {
	checkSliderBounds(min, max, o)
	var control ui.Element
	sliderLayout(c, min, max, o, func(track ui.Element) {
		keySliderControl(c, track, value, o.Disabled)
		if o.Step > 0 {
			control = ui.StepSlider(c, value, min, max, o.Step)
		} else {
			control = ui.Slider(c, value, min, max)
		}
		control.FillWidth().MinWidth(0).Shrink(1).Label(o.Label).Disabled(o.Disabled).OnChange(o.OnChange)
	})
	return control
}

// RangeSlider edits ordered low/high values with two independently focusable
// native thumbs. The thumbs cannot cross; Tab selects the other endpoint.
// The native control clamps supplied values into the ordered range. Initialize
// finite in-range values in the host; this is not a validator for external data.
// The returned element is the native range group, with its Changed notice.
func RangeSlider(c *ui.Context, low, high *float64, min, max float64, o SliderOptions) ui.Element {
	checkSliderBounds(min, max, o)
	// Clamp both inputs before MyGo orders them. Its native normalization
	// clamps only one side of each endpoint and can leave the first build
	// out of order when both supplied values are outside the same bound.
	*low = math.Max(min, math.Min(max, *low))
	*high = math.Max(min, math.Min(max, *high))
	var control ui.Element
	sliderLayout(c, min, max, o, func(track ui.Element) {
		keySliderControl(c, track, [2]*float64{low, high}, o.Disabled)
		control = ui.RangeSlider(c, low, high, min, max, o.Step).
			FillWidth().MinWidth(0).Shrink(1).Label(o.Label).Disabled(o.Disabled).OnChange(o.OnChange)
	})
	return control
}

func sliderLayout(c *ui.Context, min, max float64, o SliderOptions, build func(ui.Element)) {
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
	source T
	key    *sliderControlKey
	seen   bool
	cut    bool
}

type sliderControlKey struct{ _ byte }

func keySliderControl[T comparable](c *ui.Context, scope ui.Element, source T, disabled bool) {
	s := ui.Local(scope, "slider-control", func() sliderControlState[T] {
		return sliderControlState[T]{source: source, key: new(sliderControlKey)}
	})
	visible := scope.InView()
	s.seen = s.seen || visible
	cut := c.WindowHidden() || disabled || scope.IsDisabled() || s.seen && !visible
	if (cut && !s.cut) || source != s.source {
		// Native pointer capture belongs to the old control (or range thumb).
		// Retiring its key ends capture even if the platform sends no release.
		s.key = new(sliderControlKey)
	}
	s.source, s.cut = source, cut
	c.Key(s.key)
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

func checkSliderBounds(min, max float64, o SliderOptions) {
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
