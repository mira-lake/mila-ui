package numberinput

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NumberOptions configures NumberInput, an exact-decimal numeric stepper that
// rolls changing digits via motion.NumericText while stepping or scrubbing and
// switches cleanly to a native text editor during direct text editing.
// Min and Max may be empty. Step defaults to "1" and must be a positive decimal;
// non-empty Min and Max must be valid decimals with at most Step's decimal
// places (matching DecimalInput, invalid Step or bounds panic).
// Reversed bounds are swapped. There is no digit limit. Validation scans
// the draft linearly, while stepping and scrubbing use exact integer arithmetic.
// Omitted fields keep horizontal scrubbing and blur clamping disabled.
// Scrubbing commits steps live; a canceled pointer release ends the scrub
// without entering text editing.
// Disable the field by chaining Disabled on the returned editor or an ancestor.
type NumberOptions struct {
	// Label sets the accessible name for the display and native editor.
	Label prop.Text
	// Min sets an optional inclusive lower bound as an exact decimal string; empty leaves the lower bound open.
	Min string
	// Max sets an optional inclusive upper bound as an exact decimal string; empty leaves the upper bound open.
	Max string
	// Step sets the exact decimal increment and fixed decimal precision; empty defaults to "1".
	Step string
	// Prefix renders optional decorative leading text inside the field frame.
	Prefix prop.Text
	// Suffix renders optional decorative trailing text inside the field frame.
	Suffix prop.Text
	// Size selects the control height and typography density; zero defaults to theme.ControlMedium.
	Size theme.ControlSize
	// Appearance selects the resting field surface style; zero defaults to input.Outlined.
	Appearance input.Appearance
	// Scrub enables horizontal pointer dragging on the display surface to step the value live; false disables scrubbing.
	Scrub bool
	// ClampOnBlur clamps out-of-range numeric drafts to [Min, Max] on blur instead of leaving them invalid; false preserves invalid drafts.
	ClampOnBlur bool
	// ReadOnly prevents editing, stepping, and scrubbing while keeping the display focusable without opening a selectable native editor.
	ReadOnly prop.Bool
	// OnChange runs when user stepping, scrubbing, or direct editing commits a changed value.
	OnChange func(string)
}

var numberRootBase = s.Of(
	s.Direction(s.Vertical),
	s.Reverse(true),
	s.Justify(s.End),
	s.Width(s.Fill),
	s.MinWidth(0),
	s.Gap(0),
)

func numberFaultMessageFor(loc string, st *inputcore.NumberState) string {
	switch st.Fault() {
	case inputcore.FaultTooExact:
		if st.Scale() == 0 {
			return i18n.TextFor(loc, "numberInputWhole", nil)
		}
		return i18n.TextFor(loc, "numberInputPlaces", map[string]any{"places": st.Scale()})
	case inputcore.FaultBelow:
		return i18n.TextFor(loc, "numberInputBelow", map[string]any{"min": st.MinText()})
	case inputcore.FaultAbove:
		return i18n.TextFor(loc, "numberInputAbove", map[string]any{"max": st.MaxText()})
	case inputcore.FaultInvalid:
		return i18n.TextFor(loc, "numberInputInvalid", nil)
	default:
		return ""
	}
}

func numberFeedback(c *ui.Context, core *inputcore.NumberState, revision *ui.Signal[uint64]) (*ui.Memo[bool], *ui.Memo[string]) {
	invalid := ui.NewMemo(func() bool {
		revision.Get()
		return core.Fault() != inputcore.FaultNone
	})
	message := ui.NewMemo(func() string {
		revision.Get()
		return numberFaultMessageFor(i18n.ResolveLocaleIn(c), core)
	})
	return invalid, message
}

func stepButton(direction int64, core *inputcore.NumberState, revision *ui.Signal[uint64], style button.Style, disabled func() bool) (ui.Element, ui.Element) {
	c := ui.Current()
	label, icon := "numberInputDecrease", icons.Minus
	if direction > 0 {
		label, icon = "numberInputIncrease", icons.Plus
	}
	blocked := ui.NewMemo(func() bool {
		revision.Get()
		return (disabled != nil && disabled()) || core.AtLimit(direction)
	})
	style.IconOnly, style.Variant = true, button.Quiet
	var glyph ui.Element
	btn := button.Button(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), label, nil)
	}, button.Options{Style: style, Content: func() {
		glyph = ui.Icon(icon()).Style(s.Size(style.Size.IconSize()), s.NoShrink(true)).AccessHidden(true)
	}}).Disabled(blocked.Get)
	return btn.DimDisabled(false), glyph
}

// NumberInput builds an exact-decimal numeric input whose digits roll per
// position via motion.NumericText when stepping or horizontally scrubbing, and
// switches cleanly to direct editing on its persistent native TextInputElement
// when the user clicks or presses Enter/Space. Invalid drafts remain editable
// with localized feedback until corrected, cancelled with Escape, or replaced
// by stepping. Chaining Disabled on the returned editor disables the entire
// control (display, steppers, and scrub) and re-enables cleanly.
//
// To intercept Enter or Shift+Enter before validation, register ed.Element.OnKey
// on the returned editor. Return false while ed.Composing() and true for keys
// you handle. OnTextKey runs after validation.
func NumberInput(value *ui.Signal[string], o NumberOptions) *ui.TextInputElement {
	c := ui.Current()

	b := bindNumeric(value, numberLimits{min: o.Min, max: o.Max, step: o.Step}, o.ClampOnBlur, o.OnChange)
	core := &b.core

	buf := ui.NewTextBuffer(core.Draft)
	lastBufVer := buf.Version()
	lastEdGen := core.EditorGeneration()
	resetEditorBuffer := func() {
		buf.Set(core.Draft)
		lastBufVer = buf.Version()
		lastEdGen = core.EditorGeneration()
	}
	b.onSync = func() {
		curGen := core.EditorGeneration()
		if buf.String() != core.Draft || curGen != lastEdGen {
			buf.Set(core.Draft)
			lastBufVer = buf.Version()
			lastEdGen = curGen
		}
	}

	root := ui.Column().BaseStyle(numberRootBase).DimDisabled(false)
	tokens := paintutil.ObserveTheme(root)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	readOnlyMemo := inputframe.PropBoolReader(o.ReadOnly)
	app := inputframe.Appearance(o.Appearance)

	invalidMemo, faultMsgMemo := numberFeedback(c, core, b.revision)
	canonicalMemo := ui.NewMemo(func() string {
		_ = b.revision.Get()
		return core.Canonical()
	})

	var prefixDis *inputframe.DisabledRelay
	if o.Prefix != nil {
		prefixDis = inputframe.NewDisabledRelay()
	}

	var frame ui.Element
	var primaryEl ui.Element
	var errTextEl ui.Element
	var editor *ui.TextInputElement
	var edDisabled ui.Reader[bool]
	var edKeys *overlay.PreeditTracker
	var displaySlot ui.Element
	var showEditorMemo *ui.Memo[bool]
	var actions *numberActions

	setPrimary := func(el ui.Element) {
		primaryEl = el
		if errTextEl.Valid() {
			el.ErrorMessage(errTextEl)
		}
	}

	everInView := false
	isOffscreenNow := func() bool {
		if inView.Peek() {
			everInView = true
			return false
		}
		return everInView || frame.Valid() && frame.LayoutBounds().W > 0
	}

	root.Children(func() {
		frame = inputframe.NewFieldFrame()
		hub := overlay.NewInputHub()
		var wrap ui.Element

		frame.Children(func() {
			if o.Prefix != nil {
				prefState := inputframe.FieldState{
					Size: o.Size, Appearance: app,
					Tokens: tokens, Disabled: prefixDis,
					ReadOnly: readOnlyMemo, Invalid: invalidMemo,
				}
				prefState.AffixText(o.Prefix, numberPrefixStyle)
			}

			// Keep the persistent editor and rolling display in the same grid
			// measurement slot so toggling edit mode causes zero layout jump
			// and EffectiveDisabled keeps observing the editor in display mode.
			ui.Box().Style(
				s.Columns(s.Repeat(1, s.Fr(1))),
				s.Grow(1),
				s.MinWidth(0),
				s.Align(s.Center),
			).DimDisabled(false).Children(func() {
				wrap = hub.Wrap(func() {
					editor = ui.TextInputBufferBase(buf)
					inputframe.StopCaretOnCleanup(editor)
					inputframe.BindTextLabel(editor.Element, o.Label)
					if o.ReadOnly != nil {
						editor.ReadOnly(readOnlyMemo.Get)
					}
					editor.Element.Invalid(invalidMemo).FocusRing(false).DimDisabled(false)
					edDisabled = paintutil.EffectiveDisabled(editor.Element)
					if prefixDis != nil {
						prefixDis.Bind(edDisabled, &b.alive)
					}
				})
				wrap.Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)

				showEditorMemo = ui.NewMemo(func() bool {
					_ = b.revision.Get()
					return !edDisabled.Get() && !readOnlyMemo.Get() && (core.Editing() || core.Fault() != inputcore.FaultNone)
				})

				state := inputframe.FieldState{
					Size: o.Size, Appearance: app,
					Tokens: tokens, Disabled: edDisabled,
					ReadOnly: readOnlyMemo, Invalid: invalidMemo,
				}
				ns := &numberStyle{FieldState: state, prefix: o.Prefix, suffix: o.Suffix}
				ns.editor(editor.Element, showEditorMemo)

				actions = &numberActions{
					binding:    b,
					disabled:   edDisabled,
					showEditor: showEditorMemo,
					active: func() bool {
						return b.alive && !edDisabled.Peek() && !readOnlyMemo.Peek() && !winHidden.Peek() && !isOffscreenNow()
					},
				}
				actions.blurProbe = inputframe.AttachBlurProbe(editor.Element, &b.alive, func(dis bool) {
					actions.onBlurPaint(c, dis)
				})
				wrap.OnPressOutside(func() { actions.commitBlur() })

				displaySlot = ui.ButtonBase().
					FocusRing(false).DimDisabled(false).
					Role(ui.RoleTextField).
					Invalid(invalidMemo).
					Disabled(edDisabled.Get).
					Value(canonicalMemo)
				if o.ReadOnly != nil {
					displaySlot.ReadOnly(readOnlyMemo.Get)
				}
				inputframe.BindTextLabel(displaySlot, o.Label)
				ns.display(displaySlot, showEditorMemo, o.Scrub)

				b.bindRange(displaySlot)
				actions.bindDisplay(displaySlot, o.Scrub)

				slotInView := displaySlot.InView(ui.InViewOptions{})
				rollActive := ui.NewMemo(func() bool {
					dis := edDisabled.Get()
					ro := readOnlyMemo.Get()
					edOn := showEditorMemo.Get()
					hid := winHidden.Get()
					act := winActive.Get()
					iv := inView.Get()
					siv := slotInView.Get()
					return !dis && !ro && !edOn && !hid && act && iv && siv
				})
				rollValue := func() float64 {
					if !rollActive.Get() {
						core.ResetRollBaseline()
						return math.NaN()
					}
					canonicalMemo.Get()
					return core.SyncRollSeq()
				}
				displaySlot.Children(func() {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Overflow(s.Clip)).
						AccessHidden(true).Children(func() {
						motion.NumericText(canonicalMemo, rollValue, motion.NumericOptions{
							Tempo: motion.NumericCompact,
						}).AccessHidden(true).Style(
							s.SingleLine(true),
							ns.TextStyle(false),
						)
					})
				})
			})

			state := inputframe.FieldState{
				Size: o.Size, Appearance: app,
				Tokens: tokens, Disabled: edDisabled,
				ReadOnly: readOnlyMemo, Invalid: invalidMemo,
			}
			ns := &numberStyle{FieldState: state, prefix: o.Prefix, suffix: o.Suffix}
			ns.AffixText(o.Suffix, numberSuffixStyle)

			stepperPadEnd := float32(3)
			btnSide := max(float32(22), o.Size.Height()-8)
			if o.Size.Height() < theme.ControlHeightSmall {
				stepperPadEnd = 2
				btnSide = max(float32(16), o.Size.Height()-4)
			}
			locked := func() bool { return edDisabled.Get() || readOnlyMemo.Get() }
			renderStepper := func(direction int64) ui.Element {
				btn, glyph := stepButton(direction, core, b.revision, button.Style{
					Size: o.Size,
				}, locked)
				btn.Style(
					s.Width(btnSide),
					s.Height(btnSide),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Radius(func() float32 { return theme.NestedRadius(tokens.Get().Radius.Control, 2) }),
				)
				pulse, fire := choiceface.MicroPulse(btn, locked)
				actions.feedback[stepIndex(direction)] = fire
				glyph.Style(ui.LivePose(func() s.Transform {
					v := pulse.Get()
					if v != 0 && core.AtLimit(direction) {
						return s.Transform{Y: -1.5 * float32(direction) * v}
					}
					return s.Transform{Scale: 1 + 0.10*v}
				}))
				actions.bindStepper(btn, direction, &primaryEl)
				return btn
			}
			var buttons [2]ui.Element
			row := ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(2),
				s.Padding(s.Pad(0, stepperPadEnd, 0, 0).Logical()),
			).Children(func() {
				buttons = [2]ui.Element{renderStepper(-1), renderStepper(1)}
			})
			// At a limit the native button stays disabled, including for accessibility.
			// Observe the press at the row without turning it into an activation.
			mount.ObserveInput(row, func(ev ui.InputEvent) {
				if ev.Kind != ui.InputPointerDown || ev.Button != 0 || !actions.active() {
					return
				}
				x, y := row.LocalToWindow(ev.X, ev.Y)
				for i, btn := range buttons {
					if core.AtLimit(int64(2*i-1)) && btn.Bounds().Contains(ui.Point{X: x, Y: y}) {
						actions.feedback[i]()
					}
				}
			})
		})

		state := inputframe.FieldState{
			Size: o.Size, Appearance: app,
			Tokens: tokens, Disabled: edDisabled,
			ReadOnly: readOnlyMemo, Invalid: invalidMemo,
		}
		inputframe.BindFrame(frame, o.Size, func() inputframe.FieldFrame {
			return state.Frame(frame, false, s.Color{})
		})

		focusDisplay := func() bool {
			if !displaySlot.Valid() || !ui.Untrack(editor.Focused) || edDisabled.Peek() || showEditorMemo.Peek() {
				return false
			}
			displaySlot.IgnoreInput(false).PassThrough(false).AccessHidden(false)
			displaySlot.Focus()
			return true
		}
		restoreFocus := func(submitted bool) {
			if !b.alive {
				return
			}
			display := core.TakePendingFocusDisplay()
			if display && focusDisplay() {
				return
			}
			// Escape or empty submit can restore an invalid origin that still needs the editor.
			focusEditor := display || submitted && core.TakePendingFocusEditor()
			if focusEditor && showEditorMemo.Peek() && editor.Valid() && !edDisabled.Peek() {
				// Restoring an invalid origin can leave focus unchanged, so
				// the focus watcher will not start the next edit.
				if core.Fault() != inputcore.FaultNone && actions.active() {
					core.BeginEditFromInvalid(b.sig.Peek())
				}
				editor.Element.Focus()
			}
		}

		edKeys = actions.bindEditor(editor, wrap, hub, buf, &lastBufVer, frame, restoreFocus)

		applyMode := func(showEd, initial bool) {
			if !b.alive || !editor.Valid() || !displaySlot.Valid() {
				return
			}
			if showEd {
				if !initial {
					resetEditorBuffer()
				}
				editor.Element.IgnoreInput(false).PassThrough(false).AccessHidden(false)
				displaySlot.IgnoreInput(true).PassThrough(true).AccessHidden(true)
				setPrimary(editor.Element)
				if !edDisabled.Peek() && !readOnlyMemo.Peek() && (core.TakePendingFocusEditor() || actions.swallowCandidateKey) {
					editor.Element.Focus()
					end := buf.Len()
					editor.SetTextSelection(end, end)
				}
			} else {
				displaySlot.IgnoreInput(false).PassThrough(false).AccessHidden(false)
				// IgnoreInput clears focus. Transfer it only while the editor
				// still owns it, before disabling input on the old slot.
				if !edDisabled.Peek() && core.TakePendingFocusDisplay() && ui.Untrack(editor.Focused) {
					displaySlot.Focus()
				}
				editor.Element.IgnoreInput(true).PassThrough(true).AccessHidden(true)
				setPrimary(displaySlot)
			}
		}
		applyMode(showEditorMemo.Peek(), true)
		readers.WatchBool(showEditorMemo.Get, func(showEd, _ bool) {
			applyMode(showEd, false)
		})

		// Watch host value and availability together. Use nil equality so a
		// same-batch rejection restoring the previous value still runs RefreshHost.
		wasUnavailable := edDisabled.Peek() || readOnlyMemo.Peek() || winHidden.Peek()
		mounted := false
		var curVal string
		var curDis, curRO, curHid, curIV bool
		var watchTick uint64
		readers.WatchFunc(func() uint64 {
			curVal = b.sig.Get()
			curDis = edDisabled.Get()
			curRO = readOnlyMemo.Get()
			curHid = winHidden.Get()
			curIV = inView.Get()
			watchTick++
			return watchTick
		}, func(_, _ uint64) {
			if !b.alive {
				return
			}
			if curIV {
				everInView = true
			}
			if !mounted {
				return
			}
			unavailable := curDis || curRO || curHid || (everInView && !curIV)
			retire := unavailable && !wasUnavailable
			if unavailable != wasUnavailable {
				wasUnavailable = unavailable
				actions.availSession++
			}
			if retire {
				actions.pending = nil
				core.AdoptHost(curVal)
				b.publish()
				return
			}
			if !core.RefreshHost(curVal) {
				return
			}
			actions.pending = nil
			hadFocus := !unavailable && editor.Valid() && ui.Untrack(editor.Element.Focused)
			if hadFocus && (ui.Untrack(editor.Composing) || (edKeys != nil && edKeys.Marked())) {
				actions.swallowCandidateKey = true
				c.Post(func() { actions.swallowCandidateKey = false })
			}
			b.publish()
			if hadFocus {
				focusDisplay()
			}
		}, nil)
		mounted = true

		ui.Show(func() bool { return faultMsgMemo.Get() != "" }, func() {
			t := ui.Text(faultMsgMemo).Style(
				s.LineHeight(1.5),
				paintutil.DangerCaption(tokens),
			)
			errTextEl = t
			if primaryEl.Valid() {
				primaryEl.ErrorMessage(t)
			}
			ui.OnCleanup(func() {
				if errTextEl == t {
					errTextEl = ui.Element{}
				}
			})
		})
	})

	return editor
}
