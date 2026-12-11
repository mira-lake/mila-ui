package choiceface

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	// PressSwellSpring drives the outward tactile cushion swell while pressed.
	PressSwellSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSlow,
		Bounce:    0.34,
		Precision: 0.004,
	}}
	// ReleaseSwellSpring returns an expanded face to rest with a crisp underdamped settle.
	ReleaseSwellSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0.36,
		Precision: 0.004,
	}}
	// FillEnterSpring blooms selection fill swiftly so the incoming stroke reads cleanly.
	FillEnterSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationFast,
		Bounce:    0,
		Precision: 0.004,
	}}
	// FillExitSpring clears selection fill slightly behind the retracting glyph so
	// the outgoing stroke stays high-contrast against the colored box.
	FillExitSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationNormal,
		Bounce:    0,
		Precision: 0.004,
	}}
	// MarkStrokeEnterSpring traces check and mixed glyphs smoothly in along their paths.
	MarkStrokeEnterSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationNormal,
		Bounce:    0,
		Precision: 0.004,
	}}
	// MarkStrokeExitSpring retracts check and mixed glyphs crisply before fill clears.
	MarkStrokeExitSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationFast,
		Bounce:    0,
		Precision: 0.004,
	}}
	// SwitchThumbSpring slides a switch thumb across its track with a crisp visible bounce settle.
	SwitchThumbSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0.44,
		Precision: 0.003,
	}}
	// SwitchLevitateSpring pops the switch thumb proud of its track immediately on press or launch.
	SwitchLevitateSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationNormal,
		Bounce:    0.36,
		Precision: 0.004,
	}}
	// SwitchLandSpring settles a lifted switch thumb back into its resting circle with elastic bounce.
	SwitchLandSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0.42,
		Precision: 0.004,
	}}
	// SwitchDragFollowSpring tracks live pointer dragging tightly without overshoot.
	SwitchDragFollowSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationPress,
		Bounce:    0,
		Precision: 0.002,
	}}
)

const (
	popTriggerCeiling float32 = 0.60
	popApexThreshold  float32 = 0.70
)

// PressSwellOptions configures a mounted press-swell spring controller.
type PressSwellOptions struct {
	// Pressed reports whether the host control is currently pressed.
	Pressed bool
	// PressedReader optionally overrides Pressed reactively.
	PressedReader ui.Reader[bool]
	// Token identifies the control's discrete choice state (for example
	// uint8(checkState)). Changing Token while unpressed triggers a brief
	// tactile pop impulse.
	Token uint8
	// TokenReader optionally overrides Token reactively.
	TokenReader ui.Reader[uint8]
	// Disabled reports whether the host control is explicitly disabled.
	Disabled bool
	// DisabledReader optionally overrides Disabled reactively.
	DisabledReader ui.Reader[bool]
	// ReduceMotion disables spring motion locally in addition to window and
	// system ReduceMotion preferences.
	ReduceMotion bool
	// ReduceMotionReader optionally overrides ReduceMotion reactively.
	ReduceMotionReader ui.Reader[bool]
}

// PressSwell mounts a tactile outward-expansion spring controller scoped to
// the active reactive owner and returns its *ui.Animated value in [0, ~1.1].
// It responds to pointer press/release with underdamped spring motion and fires
// a brief pop impulse on keyboard or rapid-click token transitions. Offscreen,
// hidden, inactive, disabled, and reduced-motion states snap immediately to 0
// with zero idle frames. Container owners automatically sample ancestor
// Disabled state via an inert child probe; leaf owners that cannot host child
// elements (such as ui.Text) should supply DisabledReader.
func PressSwell(owner ui.Element, o PressSwellOptions) *ui.Animated {
	paintDisabled := ui.NewSignal(false)
	if owner.Valid() {
		mountDisabledProbe(owner, paintDisabled)
	}
	return newPressSwell(owner, o, paintDisabled)
}

type swellEnv struct {
	pressed  bool
	token    uint8
	disabled bool
	reduced  bool
	hidden   bool
	active   bool
	inView   bool
}

func newPressSwell(inViewTarget ui.Element, o PressSwellOptions, paintDisabled *ui.Signal[bool]) *ui.Animated {
	c := ui.Current()
	hidden := c.WindowHidden()
	active := c.WindowActive()
	reduced := reduceReader(o.ReduceMotion, o.ReduceMotionReader)
	var inView ui.Reader[bool]
	if inViewTarget.Valid() {
		inView = inViewTarget.InView(ui.InViewOptions{})
	}

	val := ui.NewAnimated(0, ReleaseSwellSpring)
	popRising := ui.NewSignal(false)
	initialized := false
	var lastToken uint8

	ui.Watch(func() swellEnv {
		// Read all reactive sources unconditionally so Watch never becomes static
		// even when ReduceMotion or Disabled is a constant true.
		hid := hidden.Get()
		act := active.Get()
		red := reduced.Get()
		iv := true
		if inView != nil {
			iv = inView.Get()
		}
		pDis := false
		if paintDisabled != nil {
			pDis = paintDisabled.Get()
		}
		dis := readBool(o.Disabled, o.DisabledReader) || pDis
		prs := readBool(o.Pressed, o.PressedReader)
		tok := readUint8(o.Token, o.TokenReader)
		return swellEnv{
			pressed:  prs,
			token:    tok,
			disabled: dis,
			reduced:  red,
			hidden:   hid,
			active:   act,
			inView:   iv,
		}
	}, func(next, _ swellEnv) {
		snap := next.reduced || next.disabled || next.hidden || !next.active || !next.inView
		if !initialized {
			initialized = true
			lastToken = next.token
			if snap || !next.pressed {
				popRising.Set(false)
				snapAnimated(val, 0)
				return
			}
		}
		if snap {
			lastToken = next.token
			popRising.Set(false)
			snapAnimated(val, 0)
			return
		}

		stateChanged := next.token != lastToken
		lastToken = next.token

		if next.pressed {
			popRising.Set(false)
			val.Animate(1, PressSwellSpring)
			return
		}

		if stateChanged && val.Peek() < popTriggerCeiling {
			popRising.Set(true)
			val.Animate(1, PressSwellSpring)
			return
		}
		if popRising.Peek() {
			return
		}
		if val.Peek() == 0 && ui.Untrack(val.Settled) && val.Velocity() == 0 {
			return
		}
		val.Animate(0, ReleaseSwellSpring)
	})

	ui.Watch(func() bool {
		if !popRising.Get() {
			return false
		}
		return val.Get() >= popApexThreshold
	}, func(reached, _ bool) {
		if !reached || !popRising.Peek() {
			return
		}
		popRising.Set(false)
		// Retarget immediately while preserving upward velocity so the face
		// coasts over a smooth apex and settles back to rest.
		val.Animate(0, ReleaseSwellSpring)
	})

	return val
}

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}

func mountDisabledProbe(host ui.Element, out *ui.Signal[bool]) {
	if !host.Valid() || out == nil {
		return
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	defer func() {
		// Leaf elements such as Text cannot host child nodes; skip silently.
		_ = recover()
	}()
	host.Children(func() {
		ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Insets(0),
				s.MinWidth(1),
				s.MinHeight(1),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(p *ui.Painter, _ ui.Rect) {
				if !alive {
					return
				}
				d := p.Disabled()
				if d == out.Peek() {
					return
				}
				c.Post(func() {
					if alive {
						out.Set(d)
					}
				})
			})
	})
}

func reduceReader(static bool, r ui.Reader[bool]) ui.Reader[bool] {
	if static {
		return motion.Reduced(true)
	}
	if !isNilReader(r) {
		return motion.Reduced(r.Get)
	}
	return motion.Reduced(false)
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func readBool(fallback bool, r ui.Reader[bool]) bool {
	if !isNilReader(r) {
		return r.Get()
	}
	return fallback
}

func readUint8(fallback uint8, r ui.Reader[uint8]) uint8 {
	if !isNilReader(r) {
		return r.Get()
	}
	return fallback
}

func readFloat32(fallback float32, r ui.Reader[float32]) float32 {
	if !isNilReader(r) {
		return r.Get()
	}
	return fallback
}

func readCheckState(fallback ui.CheckState, r ui.Reader[ui.CheckState]) ui.CheckState {
	if !isNilReader(r) {
		return r.Get()
	}
	return fallback
}

func resolveColor(p *ui.Painter, c s.Color) s.Color {
	if !c.Themed() || p == nil {
		return c
	}
	if th := p.Theme(); th != nil {
		return th.Resolve(c)
	}
	return c
}

func clamp01(v float32) float32 {
	if !(v > 0) {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
