package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// InputSegment is one independently edited member of a compact input group.
// Width <= 0 shares remaining space. Supply stable IDs and retained value/Handle.
type InputSegment struct {
	ID      string
	Value   *string
	Options Options
	Width   float32
	Handle  *ui.Handle
}

// InputGroup joins fields without mixing their values, labels or editing state.
// This is for independent fields (area code/phone), not OTP or segmented choice.
func InputGroup(c *ui.Context, label string, segments []InputSegment) ui.Element {
	root := ui.Row(c).FillWidth().MinWidth(0).Gap(0).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, segment := range segments {
			c.Key(segment.ID)
			cell := ui.Column(c).MinWidth(0)
			if segment.Width > 0 {
				cell.Width(segment.Width).Shrink(0)
			} else {
				cell.Grow(1)
			}
			cell.Children(func() {
				frame, input := inputControl(c, segment.Value, segment.Options, nil, nil)
				if segment.Handle != nil {
					input.Bind(segment.Handle)
				}
				r := theme.TokensOf(c).Radius.Control
				a, b, d, e := float32(0), float32(0), float32(0), float32(0)
				first, last := i == 0, i == len(segments)-1
				if c.Direction() == ui.RightToLeft {
					first, last = last, first
				}
				if first {
					a, e = r, r
				}
				if last {
					b, d = r, r
				}
				frame.Radius(a, b, d, e)
				if i > 0 {
					frame.BorderStartWidth(0)
				}
			})
		}
	})
	return root
}

// ActionInputOptions combines an editor with one real host-owned action.
// Busy disables repeated submission, not editing. OnSubmit receives current text
// at activation; it must own the actual request and subsequent outcome.
type ActionInputOptions struct {
	Input          Options
	Action         string
	Icon           *ui.SVG
	IconOnly, Busy bool
	Progress       bool
	Variant        buttonpkg.Variant
	OnSubmit       func(string)
}

type actionInputKey struct{}

type actionInputState struct {
	ownerGen  uint64
	pending   bool
	suppress  bool
	keys      *overlay.PreeditTracker
	onPreedit func(ui.InputEvent, bool)
	onTextKey func(ui.TextKey) bool
}

func (s *actionInputState) initCallbacks() {
	if s.onPreedit != nil {
		return
	}
	s.onPreedit = func(ev ui.InputEvent, marked bool) {
		if ev.Kind == ui.InputKeyDown && submitKey(ev.Key, ev.Mods) {
			// The native notice coalesces. With caller-owned key routing,
			// use the last submit-capable key's observed composition state.
			s.pending = marked
		}
	}
	s.onTextKey = func(k ui.TextKey) bool {
		if !submitKey(k.Key, k.Mods) {
			return false
		}
		// This handler lets only ordinary Enter reach the native submit.
		// A later candidate key cannot cancel an earlier native notice.
		s.pending = false
		return s.keys != nil && s.keys.Composing(k)
	}
}

// ActionInput routes Enter and the attached button to the same explicit action.
// It preserves the draft and never clears or submits from rendering/OnChange.
func ActionInput(c *ui.Context, value *string, o ActionInputOptions) ui.Element {
	var frame ui.Element
	var st *actionInputState
	var builtGen uint64
	submit := func() {
		if !frame.IsDisabled() && st != nil && st.ownerGen == builtGen && !o.Busy && o.OnSubmit != nil && value != nil {
			o.OnSubmit(*value)
		}
	}
	var input ui.Element
	frame, input = inputControl(c, value, o.Input, nil, func(f ui.Element, disabled bool, ownerGen uint64) {
		st = ui.Local(f, actionInputKey{}, func() actionInputState { return actionInputState{} })
		st.initCallbacks()
		if st.ownerGen != ownerGen {
			st.ownerGen = ownerGen
			st.pending = false
			st.suppress = false
		}
		builtGen = ownerGen

		c.Key(genKey(&actionKeys, "action-", ownerGen))
		ctrlRadius := theme.TokensOf(c).Radius.Control
		inner := theme.NestedRadius(ctrlRadius, theme.BorderWidthBase)
		style := buttonpkg.Style{Size: o.Input.Size, Variant: o.Variant, Busy: o.Busy, Disabled: disabled || o.Input.Disabled || o.OnSubmit == nil, IconOnly: o.IconOnly}
		button := buttonpkg.Button(c, o.Action, buttonpkg.Options{Style: style, Icon: o.Icon, Progress: o.Progress}).Height(o.Input.Size.Height()-2).
			Radius(0, inner, inner, 0).Border(0, ui.Transparent).
			Scale(1, 1) // Keep the joined edge fixed without freezing busy progress.
		if c.Direction() == ui.RightToLeft {
			button.Radius(inner, 0, 0, inner)
		}
		if o.IconOnly {
			button.Size(o.Input.Size.Height()-8, o.Input.Size.Height()-8).Margin(3).
				Radius(theme.NestedRadius(ctrlRadius, 2))
		}
		button.OnClick(submit)
	})
	if o.Input.ReadOnly && !frame.IsDisabled() && !o.Busy && o.OnSubmit != nil {
		// The read-only native editor leaves Enter to scoped shortcuts.
		input.OnShortcut(0, ui.KeyEnter, submit)
	}
	bindActionEnter(frame, input, st, submit)
	return input
}

func submitKey(key ui.Key, mods ui.Modifiers) bool {
	// Both Enter and Shift+Enter submit a native single-line editor.
	return key == ui.KeyEnter && mods&^ui.Shift == 0
}

func bindActionEnter(frame, editor ui.Element, st *actionInputState, submit func()) {
	st.suppress = overlay.TakePreeditSubmit(&st.pending)
	// A caller may replace both input hooks on the returned editor. Keep
	// the surface fallback on its frame for any native submit it leaves.
	st.keys = overlay.TrackPreeditOn(editor, frame, st.onPreedit)
	editor.OnTextKey(st.onTextKey).OnSubmit(func() {
		if !st.suppress {
			submit()
		}
	})
}

// SelectInputOptions configures the independent choice preceding an editor.
type SelectInputOptions struct {
	Input       Options
	SelectLabel string
}

// SelectInput keeps the selection and typed value separate; choosing an option
// never clears, replaces or submits the text. Native Select owns its popup/keys.
func SelectInput(c *ui.Context, selected *string, choices []string, value *string, o SelectInputOptions) ui.Element {
	_, input := inputControl(c, value, o.Input, func() {
		c.Key("choice")
		tok := theme.TokensOf(c)
		choice := ui.Select(c, selected, choices).Label(o.SelectLabel).Width(104).MinWidth(0).Shrink(0).Height(o.Input.Size.Height()-2).
			Background(ui.Transparent).Radius(0).Border(0, ui.Transparent).BorderEndWidth(1).
			FocusRing(false).Disabled(o.Input.Disabled || o.Input.ReadOnly).DimDisabled(false)
		ink, edge := tok.Text.Primary, tok.Border.Control
		if choice.IsDisabled() {
			ink, edge = tok.Disabled.Text, tok.Disabled.Border
		}
		choice.TextColor(ink).BorderColor(edge)
	}, nil)
	return input
}

// DecimalInputOptions configures the pinned native exact-decimal stepper.
// Min/Max may be empty. Step defaults to 1 and must be a positive decimal.
type DecimalInputOptions struct {
	Label, Min, Max, Step string
	Disabled              bool
}

type decimalMountKey struct{}

type decimalMount struct {
	binding       inputcore.BindingGuard
	gen           uint64
	state         inputcore.NumberState
	fallback      string
	pendingNotify bool
}

var (
	decStepDecKeys = [16]string{
		"decrease-0", "decrease-1", "decrease-2", "decrease-3",
		"decrease-4", "decrease-5", "decrease-6", "decrease-7",
		"decrease-8", "decrease-9", "decrease-10", "decrease-11",
		"decrease-12", "decrease-13", "decrease-14", "decrease-15",
	}
	decStepDecDisKeys = [16]string{
		"decrease-disabled-0", "decrease-disabled-1", "decrease-disabled-2", "decrease-disabled-3",
		"decrease-disabled-4", "decrease-disabled-5", "decrease-disabled-6", "decrease-disabled-7",
		"decrease-disabled-8", "decrease-disabled-9", "decrease-disabled-10", "decrease-disabled-11",
		"decrease-disabled-12", "decrease-disabled-13", "decrease-disabled-14", "decrease-disabled-15",
	}
	decStepIncKeys = [16]string{
		"increase-0", "increase-1", "increase-2", "increase-3",
		"increase-4", "increase-5", "increase-6", "increase-7",
		"increase-8", "increase-9", "increase-10", "increase-11",
		"increase-12", "increase-13", "increase-14", "increase-15",
	}
	decStepIncDisKeys = [16]string{
		"increase-disabled-0", "increase-disabled-1", "increase-disabled-2", "increase-disabled-3",
		"increase-disabled-4", "increase-disabled-5", "increase-disabled-6", "increase-disabled-7",
		"increase-disabled-8", "increase-disabled-9", "increase-disabled-10", "increase-disabled-11",
		"increase-disabled-12", "increase-disabled-13", "increase-disabled-14", "increase-disabled-15",
	}
)

// DecimalInput uses an exact-decimal editor with shared vector minus/plus
// stepper icons. Its contract retains invalid typed text separately, formats
// valid text on blur, and restores the last value after an empty edit loses
// focus. Validation reasons display below the stepper, and explicit stepping
// from an invalid draft starts from the last accepted value.
func DecimalInput(c *ui.Context, value *string, o DecimalInputOptions) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
	inner := *t
	inner.Danger = tok.Status.Danger.Text
	origOwner := value
	var field ui.Element
	// A private form lets the empty label collapse horizontally and keeps it
	// out of the label alignment of any enclosing host form.
	ui.Form(c, func() {
		var faultMsg string
		innerField := ui.Field(c, "", func() {
			ui.Themed(c, &inner).AlignSelf(ui.Start).MinWidth(0).Shrink(1).Children(func() {
				field = ui.Row(c).AlignSelf(ui.Start).MinWidth(0).Shrink(1).
					Height(buttonpkg.Medium.Height()).Padding(3, 4).Gap(4).
					AlignItems(ui.Center).Label(o.Label).Disabled(o.Disabled).DimDisabled(false)
				disabled := field.IsDisabled()
				if disabled {
					tok.ApplyDisabled(field)
				} else {
					tok.ApplyControl(field)
				}
				field.Radius(tok.Radius.Control)

				mount := ui.Local(field, decimalMountKey{}, func() decimalMount { return decimalMount{} })
				ownerChanged, gen := mount.binding.Sync(origOwner)
				if ownerChanged {
					mount.state = inputcore.NumberState{}
					mount.pendingNotify = false
				}
				mount.gen = gen
				if value == nil {
					if ownerChanged {
						mount.fallback = ""
					}
					value = &mount.fallback
				}
				st := &mount.state
				limitsChanged, err := st.SyncLimits(o.Min, o.Max, o.Step)
				if err != nil {
					panic("input: " + err.Error())
				}
				if limitsChanged {
					st.AdoptHost(*value)
				} else {
					st.RefreshHost(*value)
				}
				if mount.pendingNotify {
					mount.pendingNotify = false
					if !disabled {
						field.SetChanged()
					}
				}

				ink := tok.Text.Primary
				if disabled {
					ink = tok.Disabled.Text
				}
				btnSide := max(float32(22), buttonpkg.Medium.Height()-10)
				btnRadius := theme.NestedRadius(tok.Radius.Control, 2)

				field.Children(func() {
					c.Key(genKey(&decimalEditorKeys, "decimal-editor-", gen))
					ed := ui.TextInputBase(c, &st.Draft).
						Width(t.Space(20)).Shrink(1).MinWidth(0).Height(buttonpkg.Medium.Height()-8).
						Padding(0, 6).FontSize(tok.Typography.Body).FontFeatures("tnum").
						Label(o.Label).TextColor(ink).PlaceholderColor(tok.Text.Muted).
						Invalid(st.Fault() != inputcore.FaultNone).Disabled(disabled).DimDisabled(false).
						FocusRing(false)
					if !disabled {
						keys := overlay.TrackPreedit(ed)
						if ed.Changed() {
							if next, changed := st.ApplyDecimalDraft(*value); changed {
								*value = next
								field.SetChanged()
							}
						}
						if keys.Shortcut(ed, 0, ui.KeyUp) {
							ed.SetChanged().OnChange(func() {
								if field.IsDisabled() || mount.gen != gen {
									return
								}
								if next, changed := st.StepDecimal(*value, 1); changed {
									*value = next
									mount.pendingNotify = true
								}
							})
						}
						if keys.Shortcut(ed, 0, ui.KeyDown) {
							ed.SetChanged().OnChange(func() {
								if field.IsDisabled() || mount.gen != gen {
									return
								}
								if next, changed := st.StepDecimal(*value, -1); changed {
									*value = next
									mount.pendingNotify = true
								}
							})
						}
						if !ed.Focused() && st.NormalizeDecimalOnBlur() {
							ed.SetChanged()
						}
					}

					renderDecimalStepper(c, field, mount, gen, value, &decStepDecKeys, "decrease-", &decStepDecDisKeys, "decrease-disabled-", i18n.Text(c, "numberInputDecrease", nil), icons.Minus(), -1, disabled, btnSide, btnRadius)
					renderDecimalStepper(c, field, mount, gen, value, &decStepIncKeys, "increase-", &decStepIncDisKeys, "increase-disabled-", i18n.Text(c, "numberInputIncrease", nil), icons.Plus(), 1, disabled, btnSide, btnRadius)
					if minF, maxF, nowF, ok := st.Range(); ok {
						ed.Range(minF, maxF, nowF)
					}
					ed.Invalid(st.Fault() != inputcore.FaultNone)
				})
				if !disabled && field.FocusWithin() {
					tok.ApplyFocusRing(field.ZIndex(1), st.Fault() != inputcore.FaultNone)
				}
				if st.Fault() != inputcore.FaultNone {
					faultMsg = numberFaultMessage(c, st)
				}
			})
		}).Gap(0).MinWidth(0)
		if faultMsg != "" {
			innerField.Error(faultMsg)
		}
	}).MinWidth(0).AlignSelf(ui.Start)
	return field
}

func renderDecimalStepper(c *ui.Context, field ui.Element, mount *decimalMount, gen uint64, value *string, keyTbl *[16]string, keyPrefix string, disTbl *[16]string, disPrefix, label string, icon *ui.SVG, direction int64, disabled bool, btnSide, btnRadius float32) {
	st := &mount.state
	limited := st.AtLimit(direction)
	if limited {
		c.Key(genKey(disTbl, disPrefix, gen))
	} else {
		c.Key(genKey(keyTbl, keyPrefix, gen))
	}
	btn := buttonpkg.IconButton(c, label, icon, buttonpkg.Style{
		Variant:  buttonpkg.Quiet,
		Size:     buttonpkg.Medium,
		Disabled: disabled || limited,
	}).Size(btnSide, btnSide).Radius(btnRadius).Border(0, ui.Transparent)
	if !disabled && !limited {
		btn.OnClick(func() {
			if field.IsDisabled() || mount.gen != gen || st.AtLimit(direction) {
				return
			}
			if next, changed := st.StepDecimal(*value, direction); changed {
				*value = next
				mount.pendingNotify = true
			}
		})
	}
}
