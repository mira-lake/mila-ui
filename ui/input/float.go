package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FloatStyle selects where a FloatInput label settles when raised.
type FloatStyle uint8

const (
	// FloatNotch rests the raised label inside an opening in the top border
	// while preserving the standard 28 / 36 / 44 DIP input height.
	FloatNotch FloatStyle = iota
	// FloatInside keeps the raised label inside a taller framed lane with zero
	// vertical overhang outside the control bounds.
	FloatInside
)

var floatLabelAnim = ui.Animation{
	Duration: theme.DurationSlow,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
}

var (
	floatRootBase = s.Of(
		s.Direction(s.Vertical),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
	)
	floatLabelOverlayBase = s.Of(
		s.Direction(s.Horizontal),
		s.Position(s.Absolute),
		s.Top(0),
		s.Bottom(0),
		s.Align(s.Center),
	)
	floatLabelTextBase = s.Of(
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
		s.FontWeight(500),
		s.SingleLine(true),
		s.Ellipsis("…"),
	)
)

// FloatOptions configures FloatInput, a single-line native text editor whose
// label rests centered inside an empty unfocused field and smoothly rises at a
// reduced scale when focused, populated, or composing with an input method.
// Placeholders appear only after the label floats clear of the input line.
// Style defaults to FloatNotch (standard 28 / 36 / 44 DIP height with a notched
// top border); FloatInside selects a taller contained field with zero overhang.
// Keep value and Reveal with the original host; never bind temporary copies.
// Optional *Func fields override their static counterparts reactively when non-nil.
type FloatOptions struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	Help            string
	HelpFunc        func() string
	Error           string
	ErrorFunc       func() string
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	EndIcon         *ui.SVG
	EndIconFunc     func() *ui.SVG
	Size            theme.ControlSize
	SizeFunc        func() theme.ControlSize
	Appearance      Appearance
	AppearanceFunc  func() Appearance
	Style           FloatStyle
	StyleFunc       func() FloatStyle
	// BorderColor customizes the enabled resting edge when set (s.Color.IsSet()).
	// Invalid and disabled states take priority.
	BorderColor     s.Color
	BorderColorFunc func() s.Color
	Disabled        bool
	DisabledFunc    func() bool
	ReadOnly        bool
	ReadOnlyFunc    func() bool
	Invalid         bool
	InvalidFunc     func() bool
	Password        bool
	PasswordFunc    func() bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It affects presentation only and never alters the bound string.
	Reveal     *ui.Signal[bool]
	RevealFunc func() *ui.Signal[bool]
	// ValueFunc selects the text signal as in [Options]. A source
	// notification in the same batch discards a TextKey.SetText rewrite.
	ValueFunc        func() *ui.Signal[string]
	MaxLength        int
	MaxLengthFunc    func() int
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// FloatInput builds a framed single-line field with an animated floating label
// around a real native TextInputBase. It returns that editor so OnChange,
// OnSubmit, OnTextKey, and native selection target the actual text control.
// Passing a nil value creates a local fallback draft.
func FloatInput(value *ui.Signal[string], o FloatOptions) *ui.TextInputElement {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	readValue, source := editorValueReaders(value, o.ValueFunc)
	ownerGen := ui.NewSignal(uint64(1)).OwnedWrite()
	password := floatPasswordFor(&o, ownerGen, &alive)
	label := floatTextFor(o.Label, o.LabelFunc)
	placeholder, _ := readers.Option(o.Placeholder, o.PlaceholderFunc)
	help := floatTextFor(o.Help, o.HelpFunc)
	message := floatTextFor(o.Error, o.ErrorFunc)
	leading := floatIconFor(o.Icon, o.IconFunc)
	end := floatIconFor(o.EndIcon, o.EndIconFunc)
	size, _ := readers.Option(o.Size, o.SizeFunc)
	appearance, _ := readers.Option(o.Appearance, o.AppearanceFunc)
	style, styleDyn := readers.Option(o.Style, o.StyleFunc)
	border, _ := readers.Option(o.BorderColor, o.BorderColorFunc)
	ownDisabled, disabledDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readOnly, _ := readers.Option(o.ReadOnly, o.ReadOnlyFunc)
	invalid, _ := readers.Option(o.Invalid, o.InvalidFunc)
	reduce := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	hidden, active := c.WindowHidden(), c.WindowActive()

	root := ui.Column().BaseStyle(floatRootBase).DimDisabled(false)
	if disabledDyn {
		root.Disabled(ownDisabled)
	} else if o.Disabled {
		root.Disabled(true)
	}
	probe := attachDisabledProbe(root, true, ownDisabled, nil)
	state := floatState{
		tokens:   probe.Tokens(),
		disabled: ui.NewMemo(func() bool { return ownDisabled() || probe.Get() }),
		readOnly: ui.NewMemo(readOnly),
		invalid:  ui.NewMemo(func() bool { return invalid() || message.read() != "" }),
	}
	rtl := mount.WatchRTL(c, root)
	notched := ui.NewMemo(func() bool { return style() != FloatInside })
	hasLabel := ui.NewMemo(func() bool { return label.read() != "" })
	metrics := ui.NewMemo(func() floatMetrics {
		return floatMeasure(size(), appearance(), notched.Get(), leading.read(), end.read(), password.hasReveal())
	})
	motion := floatStartMotion(ui.Untrack(readValue).Peek() != "")
	overlay := floatLabel{text: label, metrics: metrics, rtl: rtl, state: state, motion: motion}
	dynamicLabel := styleDyn || label.dynamic

	var firstEditor *ui.TextInputElement
	root.Children(func() {
		frame := ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
		inView := frame.InView(ui.InViewOptions{})
		chrome := ui.NewMemo(func() floatFrame {
			return state.frame(frame, appearance(), notched.Get(), border())
		})
		var notchLabel ui.Element
		floatBindPaint(frame, chrome, metrics, motion.lift, rtl, label.read, &notchLabel)
		frame.Children(func() {
			floatLeading(leading, size, state, motion.focus)
			// The editor stays outside all conditional branches, even when its
			// source or the position of the label changes.
			ui.Box().Style(
				s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr { return s.Height(metrics.Get().innerH) }),
			).Children(func() {
				firstEditor = floatMountEditor(readValue, source, ownerGen, &alive)
				floatConfigureEditor(firstEditor, &o, label, password, state)
				floatStyleEditor(firstEditor, metrics, state, motion.lift, hasLabel, placeholder)
				floatShow(dynamicLabel, func() bool {
					return !notched.Get() && hasLabel.Get()
				}, overlay.inside)
			})
			floatTrailing(end, password, size, metrics, state, probe, ownDisabled)
		})

		focused := ui.NewMemo(func() bool {
			return !state.disabled.Get() && firstEditor.Valid() && firstEditor.Element.Focused()
		})
		floating := ui.NewMemo(func() bool {
			return readValue().Get() != "" || focused.Get() ||
				(!state.disabled.Get() && !state.readOnly.Get() && firstEditor.Valid() && firstEditor.Composing())
		})
		frame.Children(func() {
			floatShow(dynamicLabel, func() bool {
				return notched.Get() && hasLabel.Get()
			}, func() { overlay.notch(floating, &notchLabel) })
		})
		floatStyleFrame(frame, chrome, metrics, floating, motion)

		// The editor advances ownerGen after retiring focus and preedit.
		// A motion preference can change before that in the same batch.
		readers.WatchSnapshot(func() floatMotionTarget {
			return floatMotionTarget{
				floating: floating.Get(),
				focused:  focused.Get(),
				ownerGen: ownerGen.Get(),
				instant:  reduce.Get() || hidden.Get() || !active.Get() || !inView.Get() || state.disabled.Get(),
			}
		}, func(next, prev floatMotionTarget) {
			if alive {
				motion.update(next, prev)
			}
		})
		floatCaptions(firstEditor.Element, state, message, help)
	})
	return firstEditor
}

// Static slots need no group. A dynamic slot owns its children and their
// subscriptions only while its condition holds.
func floatShow(dynamic bool, visible func() bool, build func()) {
	if dynamic {
		ui.Show(visible, build)
	} else if ui.Untrack(visible) {
		build()
	}
}

type floatState struct {
	tokens   ui.Reader[*theme.Tokens]
	disabled *ui.Memo[bool]
	readOnly *ui.Memo[bool]
	invalid  *ui.Memo[bool]
}

type floatMotion struct {
	lift, focus *ui.Animated
}

type floatMotionTarget struct {
	floating, focused, instant bool
	ownerGen                   uint64
}

func floatStartMotion(populated bool) floatMotion {
	var initial float32
	if populated {
		initial = 1
	}
	m := floatMotion{lift: ui.NewAnimated(initial, floatLabelAnim), focus: ui.NewAnimated(0, floatLabelAnim)}
	ui.OnCleanup(func() {
		m.lift.Stop()
		m.focus.Stop()
	})
	return m
}

func (m floatMotion) update(next, prev floatMotionTarget) {
	snap := next.instant || next.ownerGen != prev.ownerGen
	move := func(anim *ui.Animated, on, wasOn bool) {
		var target float32
		if on {
			target = 1
		}
		if snap {
			if anim.Peek() != target || !anim.Settled() {
				anim.Jump(target)
			}
		} else if on != wasOn {
			anim.Animate(target, floatLabelAnim)
		}
	}
	move(m.lift, next.floating, prev.floating)
	move(m.focus, next.focused, prev.focused)
}
