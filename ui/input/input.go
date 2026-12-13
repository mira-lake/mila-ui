package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Appearance changes the resting face, preserving focus and error feedback.
type Appearance uint8

const (
	Outlined Appearance = iota
	Filled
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
	Label       prop.Text
	Placeholder prop.Text
	Prefix      prop.Text
	Suffix      prop.Text
	Icon        func() *ui.SVG
	EndIcon     func() *ui.SVG
	Size        theme.ControlSize
	Appearance  Appearance
	// BorderColor customizes the enabled edge when non-nil and returning a set color (s.Color.IsSet()).
	// Invalid state takes priority.
	BorderColor func() s.Color
	ReadOnly    prop.Bool
	Invalid     prop.Bool
	Password    bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal    *ui.Signal[bool]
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

// stopCaretOnCleanup cancels the native editor's pending blink when its
// owner goes away. A live editor keeps its ReadOnly bindings across blur.
func stopCaretOnCleanup(ed *ui.TextInputElement) {
	c := ui.Current()
	ui.OnCleanup(func() {
		// A row can retire its nodes before cleanup. An editor removed
		// earlier can also have its slot reused by the focused input.
		if !ed.Valid() && c.FocusTakesText() {
			return
		}
		ed.ReadOnly(true)
	})
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal.
// Reveal affects presentation only. Do not supply an existing saved credential.
func PasswordInput(value *ui.Signal[string], o Options) *ui.TextInputElement {
	o.Password = true
	return Input(value, o)
}

type inputSlotCtx struct {
	fieldState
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
	readOnly := propBoolReader(o.ReadOnly)
	invalid := propBoolReader(o.Invalid)

	frame := newFieldFrame()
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

	var leadingDis *disabledRelay
	if needLeading {
		leadingDis = newDisabledRelay()
	}

	var editor *ui.TextInputElement
	var edDisabled ui.Reader[bool]
	var state fieldState

	frame.Children(func() {
		if cfg.before != nil {
			cfg.before()
		}
		if needLeading {
			leadState := fieldState{
				size: o.Size, appearance: o.Appearance,
				tokens: tokens, disabled: leadingDis,
				readOnly: readOnly, invalid: invalid,
			}
			ui.Show(hasLeading, func() {
				leadState.affixRow(true, func() {
					leadState.affixIcon(o.Icon)
					leadState.affixText(o.Prefix, s.Attr{})
				})
			})
		}

		mountEditor := func() {
			editor = ui.TextInputBase(value)
			stopCaretOnCleanup(editor)
			bindTextLabel(editor.Element, o.Label)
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
				leadingDis.bind(edDisabled, &alive)
			}
			state = fieldState{
				size: o.Size, appearance: o.Appearance,
				tokens: tokens, disabled: edDisabled,
				readOnly: readOnly, invalid: invalid,
			}
			editor.Element.FocusRing(false).DimDisabled(false)
			state.bindEditorStyle(editor.Element, hasLeading, hasTrailing, false)
		}
		if cfg.hub != nil {
			wrap := cfg.hub.Wrap(mountEditor)
			wrap.Style(s.Grow(1), s.MinWidth(0))
		} else {
			mountEditor()
		}

		slotCtx := &inputSlotCtx{
			fieldState: state,
			rtl:        rtlReader,
			value:      value,
			editor:     editor,
		}
		if cfg.onEditor != nil {
			cfg.onEditor(editor, slotCtx)
		}

		if needTrailing {
			ui.Show(hasTrailing, func() {
				state.affixRow(false, func() {
					state.affixText(o.Suffix, s.Attr{})
					state.affixIcon(o.EndIcon)
				})
			})
		}
		if o.Password && o.Reveal != nil {
			side, margin := fieldActionGeometry(o.Size)
			bindReveal(o.Reveal, o.Size, edDisabled).Style(
				s.Size(side),
				s.Margin(margin),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(func() float32 {
					return theme.NestedRadius(effectiveControlRadius(tokens.Get(), o.Size, o.Appearance, cfg.pill), 2)
				}),
			)
		}
		if cfg.after != nil {
			cfg.after(slotCtx)
		}
	})

	groupCorners := cfg.groupCorners
	borderColor := o.BorderColor
	bindFrame(frame, o.Size, func() fieldFrame {
		var custom s.Color
		if borderColor != nil {
			custom = borderColor()
		}
		f := state.frame(frame, false, custom)
		f.radius = effectiveControlRadius(f.tok, o.Size, f.app, cfg.pill)
		if groupCorners != nil && f.app != Underlined && f.app != Borderless {
			f.grouped = true
			f.left, f.right, f.trail = groupCorners()
			if rtlReader.Get() {
				f.left, f.right = f.right, f.left
			}
		}
		return f
	})

	return frame, editor
}
