package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Appearance changes the resting face, preserving focus and error feedback.
type Appearance uint8

const (
	// Outlined renders a framed inset surface with a full perimeter border (zero-value default).
	Outlined Appearance = iota
	// Filled renders a subtle tinted surface with a quiet resting edge that strengthens on hover or focus.
	Filled
	// Underlined renders a transparent face with a bottom rule rather than a full perimeter box.
	Underlined
	// Borderless removes the outer frame border, background, and frame
	// focus ring for search or edit fields embedded inside a framed header.
	Borderless
)

// Options describes one native editor and its decorative content.
// Prefix, Suffix and glyphs are not part of the bound editable string.
// Keep value and Reveal with the original host; never bind temporary copies.
// Disable the input by chaining Disabled on the returned editor or an ancestor.
type Options struct {
	// Label sets the accessible name for the native text input.
	Label prop.Text
	// Placeholder sets hint text displayed while the input is empty.
	Placeholder prop.Text
	// Prefix renders optional decorative leading text inside the field frame.
	Prefix prop.Text
	// Suffix renders optional decorative trailing text inside the field frame.
	Suffix prop.Text
	// Icon renders an optional leading icon inside the field frame.
	Icon func() *ui.SVG
	// EndIcon renders an optional trailing icon inside the field frame.
	EndIcon func() *ui.SVG
	// Size selects the control height and typography density; zero defaults to theme.ControlMedium.
	Size theme.ControlSize
	// Appearance selects the resting field surface style; zero defaults to Outlined.
	Appearance Appearance
	// BorderColor customizes the enabled edge when non-nil and returning a set color (s.Color.IsSet()).
	// Invalid state takes priority.
	BorderColor func() s.Color
	// ReadOnly prevents editing while allowing focus, selection, and copying.
	ReadOnly prop.Bool
	// Invalid marks the field as invalid for border, focus ring, and accessibility state.
	Invalid prop.Bool
	// Password masks entered text for local secret entry.
	Password bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal *ui.Signal[bool]
	// MaxLength caps the number of editable runes when positive; nonpositive leaves length unbounded.
	MaxLength int
}

// Input builds an inset frame around a real native TextInputBase. It returns
// that editor, so labels, OnChange/OnSubmit, OnTextKey, selection, and Disabled
// target the actual input, not the surrounding layout. The host owns current
// text and all application effects. Passing a nil value creates a local
// fallback draft.
func Input(value *ui.Signal[string], o Options) *ui.TextInputElement {
	_, editor := inputControl(value, o, inputControlCfg{})
	return editor
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal.
// Reveal affects presentation only. Do not supply an existing saved credential.
func PasswordInput(value *ui.Signal[string], o Options) *ui.TextInputElement {
	o.Password = true
	return Input(value, o)
}

type inputSlotCtx struct {
	inputframe.FieldState
	rtl    ui.Reader[bool]
	value  *ui.Signal[string]
	editor *ui.TextInputElement
}

type inputControlCfg struct {
	pill         bool
	groupCorners func() (first, last, trail bool)
	hub          *overlay.InputHub
	before       func()
	onEditor     func(ed *ui.TextInputElement, ctx *inputSlotCtx)
	after        func(ctx *inputSlotCtx)
}

func inputControl(value *ui.Signal[string], o Options, cfg inputControlCfg) (ui.Element, *ui.TextInputElement) {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	if value == nil {
		value = ui.NewSignal("")
	}
	readOnly := inputframe.PropBoolReader(o.ReadOnly)
	invalid := inputframe.PropBoolReader(o.Invalid)
	app := inputframe.Appearance(o.Appearance)

	frame := inputframe.NewFieldFrame()
	tokens := paintutil.ObserveTheme(frame)
	var rtlReader ui.Reader[bool]
	if cfg.groupCorners != nil || cfg.before != nil || cfg.after != nil {
		rtlReader = mount.WatchRTL(c, frame)
	}

	needLeading := o.Icon != nil || o.Prefix != nil
	var hasLeading func() bool
	if needLeading {
		hasLeading = ui.NewMemo(func() bool {
			return (o.Icon != nil && o.Icon() != nil) || prop.ReadText(o.Prefix) != ""
		}).Get
	}
	needTrailing := o.Suffix != nil || o.EndIcon != nil
	var hasTrailing func() bool
	if needTrailing {
		hasTrailing = ui.NewMemo(func() bool {
			return prop.ReadText(o.Suffix) != "" || (o.EndIcon != nil && o.EndIcon() != nil)
		}).Get
	}

	var leadingDis *inputframe.DisabledRelay
	if needLeading {
		leadingDis = inputframe.NewDisabledRelay()
	}

	var editor *ui.TextInputElement
	var edDisabled ui.Reader[bool]
	var state inputframe.FieldState

	frame.Children(func() {
		if cfg.before != nil {
			cfg.before()
		}
		if needLeading {
			leadState := inputframe.FieldState{
				Size: o.Size, Appearance: app,
				Tokens: tokens, Disabled: leadingDis,
				ReadOnly: readOnly, Invalid: invalid,
			}
			ui.Show(hasLeading, func() {
				leadState.AffixRow(true, func() {
					leadState.AffixIcon(o.Icon)
					leadState.AffixText(o.Prefix, s.Attr{})
				})
			})
		}

		mountEditor := func() {
			editor = ui.TextInputBase(value)
			inputframe.StopCaretOnCleanup(editor)
			inputframe.BindTextLabel(editor.Element, o.Label)
			if o.Placeholder != nil {
				editor.Placeholder(o.Placeholder)
			}
			if o.ReadOnly != nil {
				editor.ReadOnly(readOnly.Get)
			}
			if o.Invalid != nil {
				editor.Element.Invalid(invalid.Get)
			}
			if o.Password {
				if o.Reveal != nil {
					editor.Password(func() bool { return !o.Reveal.Get() })
				} else {
					editor.Password(true)
				}
			}
			if o.MaxLength > 0 {
				editor.MaxLength(o.MaxLength)
			}

			edDisabled = paintutil.EffectiveDisabled(editor.Element)
			if leadingDis != nil {
				leadingDis.Bind(edDisabled, &alive)
			}
			state = inputframe.FieldState{
				Size: o.Size, Appearance: app,
				Tokens: tokens, Disabled: edDisabled,
				ReadOnly: readOnly, Invalid: invalid,
			}
			editor.Element.FocusRing(false).DimDisabled(false)
			state.BindEditorStyle(editor.Element, hasLeading, hasTrailing, false)
		}
		if cfg.hub != nil {
			wrap := cfg.hub.Wrap(mountEditor)
			wrap.Style(s.Grow(1), s.MinWidth(0))
		} else {
			mountEditor()
		}

		slotCtx := &inputSlotCtx{
			FieldState: state,
			rtl:        rtlReader,
			value:      value,
			editor:     editor,
		}
		if cfg.onEditor != nil {
			cfg.onEditor(editor, slotCtx)
		}

		if needTrailing {
			ui.Show(hasTrailing, func() {
				state.AffixRow(false, func() {
					state.AffixText(o.Suffix, s.Attr{})
					state.AffixIcon(o.EndIcon)
				})
			})
		}
		if o.Password && o.Reveal != nil {
			side, margin := inputframe.FieldActionGeometry(o.Size)
			inputframe.BindReveal(o.Reveal, edDisabled, func(label func() string, _ func() *ui.SVG) ui.Element {
				return button.Button(label, button.Options{
					Content: func() { revealGlyph(o.Size.IconSize(), o.Reveal, edDisabled, tokens) },
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     o.Size,
						IconOnly: true,
					},
				})
			}).Style(
				s.Size(side),
				s.Margin(margin),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(func() float32 {
					return theme.NestedRadius(inputframe.EffectiveControlRadius(tokens.Get(), o.Size, app, cfg.pill), 2)
				}),
			)
		}
		if cfg.after != nil {
			cfg.after(slotCtx)
		}
	})

	groupCorners := cfg.groupCorners
	borderColor := o.BorderColor
	inputframe.BindFrame(frame, o.Size, func() inputframe.FieldFrame {
		var custom s.Color
		if borderColor != nil {
			custom = borderColor()
		}
		f := state.Frame(frame, false, custom)
		f.Radius = inputframe.EffectiveControlRadius(f.Tokens, o.Size, f.Appearance, cfg.pill)
		if groupCorners != nil && f.Appearance != inputframe.Underlined && f.Appearance != inputframe.Borderless {
			f.Grouped = true
			f.Left, f.Right, f.Trail = groupCorners()
			if rtlReader.Get() {
				f.Left, f.Right = f.Right, f.Left
			}
		}
		return f
	})

	return frame, editor
}

func revealGlyph(size float32, reveal, disabled ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) {
	eye := ui.Icon(icons.Eye()).Style(s.Size(size), s.NoShrink(true)).AccessHidden(true)
	stroke := choiceface.MarkProgress(eye, reveal.Get, disabled.Get, choiceface.MarkStrokeEnterSpring, choiceface.MarkStrokeExitSpring)
	eye.Style(ui.LivePose(func() s.Transform {
		v := stroke.Get()
		return s.Transform{Scale: 1 + 0.24*v*(1-v)}
	}))
	paintutil.RepaintOn(func() any { return stroke.Get() }, eye)
	eye.DrawOver(func(p *ui.Painter, r ui.Rect) {
		v := stroke.Peek()
		if v <= 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := tok.Action.OnGhost
		if p.Disabled() {
			ink = tok.Disabled.Icon
		}
		start, end := size/12, size/12+v*size*5/6
		p.StrokePolyline([][2]float32{{r.X + start, r.Y + start}, {r.X + end, r.Y + end}}, size/12, ink)
	})
}
