package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	// On composite controls (SearchInput, SelectInput, ActionInput), prefer
	// Options.ReadOnly over chaining ReadOnly on the returned editor so the
	// frame chrome and attached controls stay in sync.
	ReadOnly prop.Bool
	// Invalid marks the field as invalid for border, focus ring, and accessibility state.
	Invalid prop.Bool
	// Password masks entered text for local secret entry.
	Password bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal *ui.Signal[bool]
	// MaxLength caps editable text length in UTF-16 code units (matching native
	// TextInputElement.MaxLength: supplementary-plane characters count as 2, and
	// host Signal.Set values are not truncated); nonpositive leaves length unbounded.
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
	rtl         ui.Reader[bool]
	value       *ui.Signal[string]
	editor      *ui.TextInputElement
	edLayoutDis ui.Reader[bool]
	edDisSync   func() bool
}

func (ctx *inputSlotCtx) disabledNow() bool {
	if ctx == nil || ctx.editor == nil || !ctx.editor.Valid() {
		return true
	}
	if ctx.Disabled != nil && ctx.Disabled.Peek() {
		return true
	}
	return ctx.edDisSync != nil && ctx.edDisSync()
}

type inputControlCfg struct {
	pill                 bool
	needRTL              bool
	needDisabledSync     bool
	needDisabledObserver bool
	segmentDisabled      prop.Bool
	liveAppearance       func() inputframe.Appearance
	groupCorners         func() (first, last, trail bool)
	hub                  *overlay.InputHub
	before               func()
	onEditor             func(ed *ui.TextInputElement, ctx *inputSlotCtx)
	after                func(ctx *inputSlotCtx)
}

func affixVisible(icon func() *ui.SVG, text prop.Text) func() bool {
	if icon == nil && text == nil {
		return nil
	}
	return ui.NewMemo(func() bool {
		return (icon != nil && icon() != nil) || (text != nil && text() != "")
	}).Get
}

func affixPadding(leading bool, outer, gap float32) s.Attr {
	if !leading {
		outer, gap = gap, outer
	}
	return s.Padding(s.Pad(0, gap, 0, outer).Logical())
}

func affixIconWidth(size theme.ControlSize, outer, gap float32) int {
	return int(outer + 2*gap + size.IconSize() + 0.5)
}

func mountAffixRow(
	appearance func() inputframe.Appearance,
	state inputframe.FieldState,
	leading, hasBefore bool,
	icon func() *ui.SVG,
	text, otherText prop.Text,
) {
	size := state.Size
	outer, gap := inputframe.FieldPadding(size, state.Appearance)
	pad := affixPadding(leading, outer, gap)
	if appearance != nil {
		pad = s.Dynamic(func() s.Attr {
			outer, gap := inputframe.FieldPadding(size, appearance())
			return affixPadding(leading, outer, gap)
		})
	}
	limit := s.NoShrink(true)
	if text != nil {
		iconMin := s.MinWidth(affixIconWidth(size, outer, gap))
		if appearance != nil {
			iconMin = s.MinWidth(func() float32 {
				outer, gap := inputframe.FieldPadding(size, appearance())
				return float32(affixIconWidth(size, outer, gap))
			})
		}
		singleCap, bothCap := float32(40), float32(30)
		if hasBefore {
			singleCap, bothCap = 25, 20
		}
		var caps [5]s.Attr
		caps[0] = limit
		for i := 1; i <= 4; i++ {
			minW, capPct := s.MinWidth(0), singleCap
			if i&1 == 0 {
				capPct = bothCap
			}
			if i > 2 {
				minW = iconMin
			}
			caps[i] = s.Of(minW, s.Overflow(s.ClipX), s.MaxWidth(s.Percent(capPct)))
		}
		limit = s.Dynamic(func() s.Attr {
			if text() == "" {
				return caps[0]
			}
			idx := 1
			if otherText != nil && otherText() != "" {
				idx = 2
			}
			if icon != nil && icon() != nil {
				idx += 2
			}
			return caps[idx]
		})
	}
	textLayout := s.Of(s.MinWidth(0), s.Overflow(s.ClipX), s.Shrink(10000))
	ui.Row().Style(
		limit,
		s.Align(s.Center),
		s.Gap(gap),
		pad,
	).Children(func() {
		if leading {
			state.AffixIcon(icon)
			state.AffixText(text, textLayout)
		} else {
			state.AffixText(text, textLayout)
			state.AffixIcon(icon)
		}
	})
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
	var registerRowEntry func(ui.Element)
	if bindFieldRowEntry != nil {
		invalid, registerRowEntry = bindFieldRowEntry(c, invalid, o.Invalid != nil)
	}
	app := inputframe.Appearance(o.Appearance)
	appearance := cfg.liveAppearance

	frame := inputframe.NewFieldFrame()
	tokens := paintutil.ObserveTheme(frame)
	var rtlReader ui.Reader[bool]
	if cfg.groupCorners != nil || cfg.needRTL {
		rtlReader = mount.WatchRTL(c, frame)
	}

	var prefixFn, suffixFn prop.Text
	if o.Prefix != nil {
		prefixFn, _, _ = readers.InitialString("", o.Prefix)
	}
	if o.Suffix != nil {
		suffixFn, _, _ = readers.InitialString("", o.Suffix)
	}

	hasLeading := affixVisible(o.Icon, prefixFn)
	hasTrailing := affixVisible(o.EndIcon, suffixFn)

	var leadingDis *inputframe.DisabledRelay
	if hasLeading != nil {
		leadingDis = inputframe.NewDisabledRelay()
	}

	hasBefore := cfg.before != nil
	var editor *ui.TextInputElement
	var edDisabled ui.Reader[bool]
	var edLayoutDis ui.Reader[bool]
	var edDisSync func() bool
	var state inputframe.FieldState

	frame.Children(func() {
		if cfg.before != nil {
			cfg.before()
		}
		if hasLeading != nil {
			leadState := inputframe.FieldState{
				Size: o.Size, Appearance: app,
				Tokens: tokens, Disabled: leadingDis,
				ReadOnly: readOnly, Invalid: invalid,
			}
			ui.Show(hasLeading, func() {
				mountAffixRow(appearance, leadState, true, hasBefore, o.Icon, prefixFn, suffixFn)
			})
		}

		mountEditor := func() {
			editor = ui.TextInputBase(value)
			inputframe.StopCaretOnCleanup(editor)
			inputframe.BindTextLabel(editor.Element, o.Label)
			if o.Placeholder != nil {
				editor.Placeholder(o.Placeholder)
			}
			// Cancel before Disabled can blur the native editor.
			if cfg.segmentDisabled != nil || o.ReadOnly != nil {
				inputframe.CancelCompositionOn(func() bool {
					return readOnly.Get() || prop.ReadBool(cfg.segmentDisabled)
				}, editor.Composing, func(on bool) { editor.InputMethod(on) })
			}
			if o.ReadOnly != nil {
				editor.ReadOnly(readOnly.Get)
			}
			if o.Invalid != nil {
				editor.Element.Invalid(invalid.Get)
			}
			if registerRowEntry != nil {
				registerRowEntry(editor.Element)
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
			if cfg.needDisabledObserver || (o.Password && o.Reveal != nil) {
				edLayoutDis, edDisSync = paintutil.ObserveDisabled(editor.Element)
			} else if cfg.needDisabledSync {
				ed := editor.Element
				probe := paintutil.DisabledProbe(ed)
				edDisSync = func() bool {
					return !ed.Valid() || !probe.Valid() || paintutil.DisabledSync(ed, probe)
				}
			}
			if leadingDis != nil {
				leadingDis.Bind(edDisabled, &alive)
			}
			state = inputframe.FieldState{
				Size: o.Size, Appearance: app,
				Tokens: tokens, Disabled: edDisabled,
				ReadOnly: readOnly, Invalid: invalid,
			}
			editor.Element.FocusRing(false).DimDisabled(false)
			state.BindEditorStyleWithAppearance(editor.Element, hasLeading, hasTrailing, false, appearance)
		}
		if cfg.hub != nil {
			wrap := cfg.hub.Wrap(mountEditor)
			wrap.Style(s.Grow(1), s.MinWidth(0))
		} else {
			mountEditor()
		}

		slotCtx := &inputSlotCtx{
			FieldState:  state,
			rtl:         rtlReader,
			value:       value,
			editor:      editor,
			edLayoutDis: edLayoutDis,
			edDisSync:   edDisSync,
		}
		if cfg.onEditor != nil {
			cfg.onEditor(editor, slotCtx)
		}

		if hasTrailing != nil {
			ui.Show(hasTrailing, func() {
				mountAffixRow(appearance, state, false, hasBefore, o.EndIcon, suffixFn, prefixFn)
			})
		}
		if o.Password && o.Reveal != nil {
			side, margin := inputframe.FieldActionGeometry(o.Size)
			disabled := readers.Pair[bool]{Read: edDisabled.Get, Sample: func() bool { return slotCtx.disabledNow() }}
			inputframe.BindReveal(o.Reveal, disabled, func(label func() string, _ func() *ui.SVG) ui.Element {
				return button.Button(label, button.Options{
					Content: func() { revealGlyph(o.Size.IconSize(), o.Reveal, edDisabled, edLayoutDis, tokens) },
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     o.Size,
						IconOnly: true,
					},
				}).Style(
					s.Size(side),
					s.Margin(margin),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Radius(func() float32 {
						face := app
						if appearance != nil {
							face = appearance()
						}
						return theme.NestedRadius(inputframe.EffectiveControlRadius(tokens.Get(), o.Size, face, cfg.pill), 2)
					}),
				)
			})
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
		current := state
		if appearance != nil {
			current.Appearance = appearance()
		}
		f := current.Frame(frame, false, custom)
		f.Radius = inputframe.EffectiveControlRadius(f.Tokens, o.Size, f.Appearance, cfg.pill)
		if groupCorners != nil && f.Appearance != inputframe.Underlined && f.Appearance != inputframe.Borderless {
			f.Grouped = true
			f.Left, f.Right, f.Trail = groupCorners()
			f.RTL = rtlReader.Get()
			if f.RTL {
				f.Left, f.Right = f.Right, f.Left
			}
		}
		return f
	})

	return frame, editor
}

func revealGlyph(size float32, reveal, disabled, layoutDisabled ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) {
	eye := ui.Icon(icons.Eye()).Style(s.Size(size), s.NoShrink(true)).AccessHidden(true)
	stroke := choiceface.NewFeedbackWithDisabled(eye, layoutDisabled, nil).
		MarkProgress(reveal.Get, disabled.Get, choiceface.MarkStrokeEnterSpring, choiceface.MarkStrokeExitSpring)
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
