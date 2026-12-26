package floatinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Style selects where an Input label settles when raised.
type Style uint8

const (
	// Notch rests the raised label inside an opening in the top border
	// while preserving the standard 28 / 36 / 44 DIP input height.
	Notch Style = iota
	// Inside keeps the raised label inside a taller framed lane with zero
	// vertical overhang outside the control bounds.
	Inside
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

// Options configures Input, a single-line native text editor whose
// label rests centered inside an empty unfocused field and rises at a reduced
// scale on focus. A value or IME preedit immediately raises the label.
// Placeholders appear only after the label floats clear of the input line.
// Style defaults to Notch (standard 28 / 36 / 44 DIP height with a notched
// top border); Inside selects a taller contained field with zero overhang.
// Keep value and Reveal with the original host; never bind temporary copies.
// Disable the field by chaining Disabled on the returned editor or an ancestor.
type Options struct {
	// Label sets the floating field label and accessible editor name.
	Label prop.Text
	// Placeholder sets hint text shown only after the label has floated clear of the input line.
	Placeholder prop.Text
	// Help supplies optional supporting text displayed below the field.
	Help prop.Text
	// Error supplies optional validation error text displayed below the field; non-empty text marks the field invalid.
	Error prop.Text
	// Icon renders an optional leading icon inside the field frame.
	Icon func() *ui.SVG
	// EndIcon renders an optional trailing icon inside the field frame.
	EndIcon func() *ui.SVG
	// Size selects the control height and typography density; zero defaults to theme.ControlMedium.
	// ControlMini and ControlCompact use ControlSmall to leave room for both lines.
	Size theme.ControlSize
	// Appearance selects the resting field surface style; zero defaults to input.Outlined.
	Appearance input.Appearance
	// Style selects where the raised label settles; zero defaults to Notch.
	Style Style
	// BorderColor customizes the enabled resting edge when non-nil and returning a set color (s.Color.IsSet()).
	// Invalid and disabled states take priority.
	BorderColor func() s.Color
	// ReadOnly prevents editing while allowing focus, selection, and copying.
	ReadOnly prop.Bool
	// Invalid marks the field as invalid for border, label, focus ring, and accessibility state.
	Invalid prop.Bool
	// Password masks entered text for local secret entry.
	Password bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It affects presentation only and never alters the bound string.
	Reveal *ui.Signal[bool]
	// MaxLength caps the number of editable UTF-16 code units when positive; nonpositive leaves length unbounded.
	MaxLength int
}

// Input builds a framed single-line field with an animated floating label
// around a real native TextInputBase. It returns that editor so OnChange,
// OnSubmit, OnTextKey, native selection, and Disabled target the actual text
// control. Passing a nil value creates a local fallback draft.
func Input(value *ui.Signal[string], o Options) *ui.TextInputElement {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	if value == nil {
		value = ui.NewSignal("")
	}

	if o.Size == theme.ControlMini || o.Size == theme.ControlCompact {
		o.Size = theme.ControlSmall
	}

	reduced := motion.Reduced()
	hidden, active := c.WindowHidden(), c.WindowActive()

	root := ui.Column().BaseStyle(floatRootBase).DimDisabled(false)
	tokens := paintutil.ObserveTheme(root)
	rtl := mount.WatchRTL(c, root)

	readOnly := inputframe.PropBoolReader(o.ReadOnly)
	app := inputframe.Appearance(o.Appearance)
	var invalid ui.Reader[bool]
	if o.Invalid != nil || o.Error != nil {
		invalid = ui.NewMemo(func() bool {
			return prop.ReadBool(o.Invalid) || prop.ReadText(o.Error) != ""
		})
	} else {
		invalid = readers.FlagOf(nil)
	}

	notched := o.Style != Inside
	hasReveal := o.Password && o.Reveal != nil
	var hasLabel ui.Reader[bool]
	if o.Label != nil {
		o.Label = ui.NewMemo(o.Label).Get
		hasLabel = ui.NewMemo(func() bool { return o.Label() != "" })
	} else {
		hasLabel = readers.FlagOf(nil)
	}

	if o.EndIcon != nil {
		o.EndIcon = ui.NewMemo(o.EndIcon).Get
	}
	var readMetrics func() *floatMetrics
	if o.Icon == nil && o.EndIcon == nil {
		m := floatMeasure(o.Size, app, notched, nil, nil, hasReveal)
		readMetrics = func() *floatMetrics { return &m }
	} else {
		metricsMemo := ui.NewMemoFunc(func() *floatMetrics {
			var leadSVG, endSVG *ui.SVG
			if o.Icon != nil {
				leadSVG = o.Icon()
			}
			if o.EndIcon != nil {
				endSVG = o.EndIcon()
			}
			m := floatMeasure(o.Size, app, notched, leadSVG, endSVG, hasReveal)
			return &m
		}, func(a, b *floatMetrics) bool { return *a == *b })
		readMetrics = metricsMemo.Get
	}

	prev := floatTarget{floating: value.Peek() != ""}
	fm := floatStartMotion(prev.floating)

	var leadingDis *inputframe.DisabledRelay
	if o.Icon != nil {
		leadingDis = inputframe.NewDisabledRelay()
	}

	var editor *ui.TextInputElement
	var edDisabled ui.Reader[bool]
	var state inputframe.FieldState

	root.Children(func() {
		frame := inputframe.NewFieldFrame()
		inView := frame.InView(ui.InViewOptions{})
		var notchLabel ui.Element

		frame.Children(func() {
			if o.Icon != nil {
				leadState := inputframe.FieldState{
					Size: o.Size, Appearance: app,
					Tokens: tokens, Disabled: leadingDis,
					ReadOnly: readOnly, Invalid: invalid,
				}
				floatLeading(o.Icon, o.Size, leadState, fm.focus)
			}

			ui.Box().Style(
				s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip),
				s.Height(ui.Untrack(readMetrics).innerH),
			).Children(func() {
				editor = ui.TextInputBase(value)
				inputframe.StopCaretOnCleanup(editor)
				edDisabled = paintutil.EffectiveDisabled(editor.Element)
				if leadingDis != nil {
					leadingDis.Bind(edDisabled, &alive)
				}
				state = inputframe.FieldState{
					Size: o.Size, Appearance: app,
					Tokens: tokens, Disabled: edDisabled,
					ReadOnly: readOnly, Invalid: invalid,
				}
				floatConfigureEditor(editor, &o, readOnly, invalid)
				floatStyleEditor(editor, readMetrics, state, fm.lift, hasLabel, o.Placeholder)

				if !notched && o.Label != nil {
					labelOverlay := floatLabel{text: o.Label, metrics: readMetrics, rtl: rtl, state: state, motion: fm}
					ui.Show(hasLabel.Get, func() { labelOverlay.inside() })
				}
			})

			if o.EndIcon != nil || hasReveal {
				floatTrailing(o.EndIcon, o.Reveal, hasReveal, o.Size, readMetrics, state)
			}
		})

		chrome := inputframe.FrameMemo(func() inputframe.FieldFrame {
			var custom s.Color
			if o.BorderColor != nil {
				custom = o.BorderColor()
			}
			return state.Frame(frame, notched, custom)
		})
		floatBindPaint(frame, chrome, readMetrics, fm.lift, rtl, o.Label, &notchLabel)

		focused := ui.NewMemo(func() bool {
			return !edDisabled.Get() && editor.Valid() && editor.Element.Focused()
		})
		content := ui.NewMemo(func() bool {
			return value.Get() != "" || (!edDisabled.Get() && !readOnly.Get() && editor.Valid() && editor.Composing())
		})
		floating := ui.NewMemo(func() bool { return content.Get() || focused.Get() })

		if notched && o.Label != nil {
			labelOverlay := floatLabel{text: o.Label, metrics: readMetrics, rtl: rtl, state: state, motion: fm}
			frame.Children(func() {
				ui.Show(hasLabel.Get, func() { labelOverlay.notch(&notchLabel) })
			})
		}
		floatStyleFrame(frame, chrome, readMetrics, floating, fm)

		var next floatTarget
		readers.Watch(func() bool {
			next = floatTarget{
				floating: floating.Get(),
				focused:  focused.Get(),
				instant:  reduced.Get() || hidden.Get() || !active.Get() || !inView.Get() || edDisabled.Get(),
				// Text appears immediately, even during an empty-field focus animation.
				snapLift: !hasLabel.Get() || content.Get(),
			}
			return next == prev
		}, func() {
			if alive {
				fm.update(next, prev)
				prev = next
			}
		})
		floatCaptions(editor.Element, state, o.Error, o.Help)
	})
	return editor
}

type floatTarget struct {
	floating, focused bool
	instant, snapLift bool
}

type floatMotion struct {
	lift, focus *ui.Animated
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

func (m floatMotion) update(next, prev floatTarget) {
	move := func(anim *ui.Animated, on, wasOn, instant bool) {
		var target float32
		if on {
			target = 1
		}
		if instant {
			if anim.Peek() != target || !anim.Settled() {
				anim.Jump(target)
			}
		} else if on != wasOn {
			anim.Animate(target, floatLabelAnim)
		}
	}
	move(m.lift, next.floating, prev.floating, next.instant || next.snapLift)
	move(m.focus, next.focused, prev.focused, next.instant)
}
