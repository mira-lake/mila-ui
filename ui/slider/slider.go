package slider

import (
	"math"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var sliderControlKeyGen atomic.Uint64

func nextSliderControlKeyGen() uint64 {
	return sliderControlKeyGen.Add(1)
}

// SliderMark names a position on the numerical scale. Use sparse, short labels
// that remain distinct at the consuming layout's narrowest width.
type SliderMark struct {
	Value float64
	Label string
}

// Options configures a horizontal precision slider. Step zero is continuous;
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
	// FormatBubble formats the value shown in the floating bubble while
	// dragging or adjusting with the keyboard. When nil, the value is
	// formatted automatically from the step and range precision.
	FormatBubble func(float64) string
	// HideBubble disables the floating value bubble while keeping the
	// precision track and hollow ring thumb.
	HideBubble bool
	// ReduceMotion disables spring overshoot and velocity-driven bubble tilt,
	// combining with the window's reduced-motion preference.
	ReduceMotion bool
}

// Slider sets a caller-owned value with a precision monochrome track, hollow
// ring thumb, and an inverse value bubble during active drag or keyboard
// adjustment. It returns the native focusable slider for this build, including
// its Changed notice and native pointer/keyboard behavior. Keep value and a
// stable key with the original host. Bounds must be finite, min < max, and
// Step must be zero or a positive divisor of max-min.
func Slider(c *ui.Context, value *float64, min, max float64, o Options) ui.Element {
	checkSliderBounds(min, max, o)
	var control ui.Element
	sliderLayout(c, min, max, o, func(track ui.Element) {
		state, rotated := keySliderSingleControl(c, track, value, o.Disabled)
		ticks := sliderTickCount(min, max, o.Step)
		inset := c.Theme().Space(2.5)
		height := c.Theme().Space(5)
		if ticks > 0 {
			height = c.Theme().Space(7)
		}
		control = ui.SliderBase(c, value, min, max).
			Step(o.Step).
			Height(height).
			PaddingX(inset).
			FocusRing(false).
			DimDisabled(false).
			FillWidth().
			MinWidth(0).
			Shrink(1).
			Label(o.Label).
			Disabled(o.Disabled).
			OnChange(o.OnChange)
		recordSliderSingleControl(c, track, control, state, value)

		bs := ui.Local(track, "slider-bubble", func() sliderBubbleState { return sliderBubbleState{} })
		watch := paintutil.BindDisabledWatch(c, control)
		disabled := control.IsDisabled() || state.cut || bs.paintDisabled
		keyStepFired, keyStepAt := state.keyStepFired, state.keyStepAt
		state.keyStepFired = false

		visible := control.InView() && !c.WindowHidden()
		windowActive := c.WindowActive()
		focused := control.FocusVisible() && !disabled && windowActive
		hasFocus := control.Focused() && !disabled && windowActive
		pressed := state.pressed && !disabled && visible && windowActive
		hovered := control.Hovered() && !disabled && windowActive
		rtl := c.Direction() == ui.RightToLeft

		bf := bs.resolveFrame(c, o, disabled, visible, rotated, pressed, focused, hasFocus, keyStepFired, keyStepAt)

		hoverTarget := float32(0)
		if hovered || pressed {
			hoverTarget = 1
		}
		activeTarget := float32(0)
		if pressed || focused {
			activeTarget = 1
		}
		hoverLevel := animatePrecisionLevel(track, "slider-thumb-hover", hoverTarget, bf.still || rotated)
		activeLevel := animatePrecisionLevel(track, "slider-thumb-active", activeTarget, bf.still || rotated)

		tok := theme.TokensOf(c)
		pal, disabledPal := resolvePrecisionPalette(tok, disabled), resolvePrecisionPalette(tok, true)
		visualFrac := sliderVisualFraction(*value, min, max, rtl)
		cyOffset := c.Theme().Space(2.5)
		control.Draw(func(p *ui.Painter, r ui.Rect) {
			paintDisabled, _ := watch.Sample(c, &bs.paintDisabled)
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawPal := pal
			drawHover, drawActive, drawFocused := hoverLevel, activeLevel, focused
			if paintDisabled && !disabled {
				drawPal = disabledPal
				drawHover, drawActive, drawFocused = 0, 0, false
			}
			cy := r.Y + cyOffset
			thumbX := sliderThumbCenterX(r.X, r.W, inset, visualFrac)
			fillStart := precisionFillStart(r, inset, rtl)
			paintPrecisionTrack(p, r, inset, cy, drawPal, ticks, fillStart, thumbX)
			paintPrecisionThumb(p, thumbX, cy, drawHover, drawActive, drawFocused, drawPal)
		})

		layout := control.LayoutBounds()
		localX := sliderThumbCenterX(0, layout.W, inset, visualFrac)
		renderSliderBubble(c, track, control, bs, bubbleRenderParams{
			value:    *value,
			minVal:   min,
			maxVal:   max,
			step:     o.Step,
			thumbIdx: 0,
			localX:   localX,
			cy:       cyOffset,
			active:   bf.bubbleActive,
			dragging: pressed,
			still:    bf.still,
			hardCut:  bf.hardCut,
			palette:  pal,
			format:   o.FormatBubble,
		})
	})
	return control
}

func sliderLayout(c *ui.Context, min, max float64, o Options, build func(ui.Element)) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
		endpoint := func(key string, icon *ui.SVG) {
			if icon != nil {
				c.Key(key)
				ui.Box(c).Size(theme.IconLarge, 36).Center().Children(func() {
					ui.Icon(c, icon).Size(theme.IconLarge, theme.IconLarge).TextColor(tok.Text.Muted).AccessHidden(true)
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
	keyGen         uint64
	seen           bool
	cut            bool
	pressed        bool
	hasValue       bool
	lastValue      float64
	hasPair        bool
	lastLow        float64
	lastHigh       float64
	pendingKeyStep bool
	keyStepFired   bool
	keyStepAt      time.Time
	retireNext     bool
	restoreFocus   bool
	observeKey     func(ui.InputEvent)
}

func sliderControlKeyString(gen uint64) string {
	return "slider-ctrl-" + strconv.FormatUint(gen, 10)
}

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
		return sliderControlState[T]{source: source, keyGen: nextSliderControlKeyGen()}
	})
	visible := scope.InView()
	s.seen = s.seen || visible
	cut := c.WindowHidden() || disabled || scope.IsDisabled() || s.seen && !visible
	rebound := source != s.source
	rotated := false
	if (cut && !s.cut) || rebound {
		// Native pointer capture belongs to the old control (or range thumb).
		// Retiring its key ends capture even if the platform sends no release.
		s.keyGen = nextSliderControlKeyGen()
		s.pressed = false
		s.pendingKeyStep = false
		s.keyStepFired = false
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
	c.Key(sliderControlKeyString(s.keyGen))
	return cut
}

func keySliderSingleControl(c *ui.Context, scope ui.Element, value *float64, disabled bool) (*sliderControlState[*float64], bool) {
	s, _, rotated := keySliderControlState(c, scope, value, disabled)
	if !rotated {
		externalWrite := s.hasValue && !sameSliderFloat(*value, s.lastValue)
		switch {
		case s.retireNext:
			s.keyGen = nextSliderControlKeyGen()
			s.pressed = false
			s.pendingKeyStep = false
			s.retireNext = false
			s.restoreFocus = true
			rotated = true
		case s.pressed && externalWrite:
			// An external host assignment while primary pointer capture is held
			// supersedes the in-flight drag; rotate key before native input runs.
			s.keyGen = nextSliderControlKeyGen()
			s.pressed = false
			s.pendingKeyStep = false
			s.retireNext = false
			s.restoreFocus = false
			rotated = true
		}
	}
	c.Key(sliderControlKeyString(s.keyGen))
	return s, rotated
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
			s.keyStepFired = true
			s.keyStepAt = c.Now()
		}
	}
	if !control.IsDisabled() && !s.cut {
		if s.observeKey == nil {
			s.observeKey = func(ev ui.InputEvent) {
				if !isSliderStepKey(ev) {
					return
				}
				if s.pressed {
					s.pendingKeyStep = true
				} else {
					s.keyStepFired = true
					s.keyStepAt = ev.Time
				}
			}
		}
		scope.ObserveInput(s.observeKey)
	}
}

func keySliderRangeControl(c *ui.Context, scope ui.Element, low, high *float64, disabled bool) (*sliderControlState[[2]*float64], bool) {
	s, _, rotated := keySliderControlState(c, scope, [2]*float64{low, high}, disabled)
	if !rotated {
		externalWrite := s.hasPair && (!sameSliderFloat(*low, s.lastLow) || !sameSliderFloat(*high, s.lastHigh))
		if s.pressed && externalWrite {
			s.keyGen = nextSliderControlKeyGen()
			s.pressed = false
			rotated = true
		}
	}
	c.Key(sliderControlKeyString(s.keyGen))
	return s, rotated
}

func sliderMarks(c *ui.Context, min, max float64, marks []SliderMark) {
	tok := theme.TokensOf(c)
	// Match the native thumb's half-width, not the surrounding hit rectangle.
	ui.Box(c).FillWidth().Height(20).PaddingX(c.Theme().Space(2.5)).AccessHidden(true).Children(func() {
		ui.Box(c).FillWidth().Height(20).Children(func() {
			for i, mark := range marks {
				c.Key(i)
				at := float32((mark.Value - min) / (max - min))
				label := ui.Text(c, mark.Label).Absolute().Top(0).StartPercent(at * 100).
					Width(48).MarginStart(-24).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().TextAlign(ui.Center)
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
