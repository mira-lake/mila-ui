package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NumberOptions configures NumberInput, an exact-decimal numeric stepper that
// rolls changing digits via motion.NumericText while stepping or scrubbing and
// switches cleanly to a native TextInputBase during direct text editing.
// Min and Max may be empty. Step defaults to "1" and must be a positive decimal;
// non-empty Min and Max must be valid decimals with at most Step's decimal
// places (matching DecimalInput, invalid Step or bounds panic).
// Omitted fields keep horizontal scrubbing and blur clamping disabled.
// Scrubbing commits steps live; a canceled pointer release ends the scrub
// without entering text editing.
// Optional *Func fields override their static counterparts reactively when non-nil.
type NumberOptions struct {
	Label            string
	LabelFunc        func() string
	Min              string
	MinFunc          func() string
	Max              string
	MaxFunc          func() string
	Step             string
	StepFunc         func() string
	Prefix           string
	PrefixFunc       func() string
	Suffix           string
	SuffixFunc       func() string
	Size             theme.ControlSize
	SizeFunc         func() theme.ControlSize
	Appearance       Appearance
	AppearanceFunc   func() Appearance
	Scrub            bool
	ScrubFunc        func() bool
	ClampOnBlur      bool
	ClampOnBlurFunc  func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// ValueFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	ValueFunc func() *ui.Signal[string]
	OnChange  func(string)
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

// NumberInput builds an exact-decimal numeric input whose digits roll per
// position via motion.NumericText when stepping or horizontally scrubbing, and
// switches cleanly to a native TextInputBase when the user clicks or presses
// Enter to type directly. Invalid drafts remain editable with localized
// feedback until corrected, cancelled with Escape, or replaced by stepping.
// An interaction belongs to the bound signal last supplied to NumberInput at
// this position and ends when ValueFunc supplies a different signal. Relative
// steps read the live bound string when applied. A caller assignment to the
// signal supersedes an active draft or scrub.
func NumberInput(value *ui.Signal[string], o NumberOptions) ui.Element {
	c := ui.Current()
	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readMin, _ := readers.Option(o.Min, o.MinFunc)
	readMax, _ := readers.Option(o.Max, o.MaxFunc)
	readStep, _ := readers.Option(o.Step, o.StepFunc)
	readPrefix, prefixDyn := readers.Option(o.Prefix, o.PrefixFunc)
	readSuffix, suffixDyn := readers.Option(o.Suffix, o.SuffixFunc)
	readSize, _ := readers.Option(o.Size, o.SizeFunc)
	readApp, _ := readers.Option(o.Appearance, o.AppearanceFunc)
	readScrub, _ := readers.Option(o.Scrub, o.ScrubFunc)
	readOwnDis, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readRO, _ := readers.Option(o.ReadOnly, o.ReadOnlyFunc)
	reduceReader := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	readLimits := func() numberLimits {
		return numberLimits{min: readMin(), max: readMax(), step: readStep()}
	}
	b := newNumberBinding(value, o, ui.Untrack(readLimits))
	core := &b.core

	root := ui.Column().BaseStyle(numberRootBase).DimDisabled(false)
	if ownDisDyn {
		root.Disabled(readOwnDis)
	} else if o.Disabled {
		root.Disabled(true)
	}

	probe := attachDisabledProbe(root, true, readOwnDis, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)

	var frame ui.Element
	var primaryEl ui.Element
	var errTextEl ui.Element
	var activeEd *ui.TextInputElement
	var activeEdKeys *overlay.PreeditTracker
	var displaySlot ui.Element
	var decGuard, incGuard *pressReleaseGuard

	everInView := false
	isOffscreenNow := func() bool {
		if inView.Peek() {
			everInView = true
			return false
		}
		return everInView || frame.Valid() && frame.LayoutBounds().W > 0
	}

	isDisabledNow := func() bool {
		return ui.Untrack(readOwnDis) || probe.Peek()
	}

	showEditorMemo := ui.NewMemo(func() bool {
		_ = b.revision.Get()
		return !disabledMemo.Get() && !readOnlyMemo.Get() && (core.Editing() || core.Fault() != inputcore.FaultNone)
	})
	actions := &numberActions{
		binding: b, probe: probe, showEditor: showEditorMemo,
		active: func() bool {
			return b.alive && !isDisabledNow() && !readOnlyMemo.Peek() && !winHidden.Peek() && !isOffscreenNow()
		},
	}

	focusDisplay := func() bool {
		if !displaySlot.Valid() || isDisabledNow() || showEditorMemo.Peek() {
			return false
		}
		displaySlot.Hidden(false)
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
		// Escape can restore an invalid origin that still needs an editor.
		focusEditor := display || submitted && core.TakePendingFocusEditor()
		if focusEditor && showEditorMemo.Peek() && activeEd != nil && activeEd.Valid() && !isDisabledNow() {
			activeEd.Element.Focus()
		}
	}

	// Observe limits and value together so a rebind adopts the new scale.
	type snapshot struct {
		sig      *ui.Signal[string]
		value    string
		limits   numberLimits
		disabled bool
		readOnly bool
		hidden   bool
		inView   bool
	}
	wasUnavailable := disabledMemo.Peek() || readOnlyMemo.Peek() || winHidden.Peek()
	// OnChange can restore the previous value within the same batch.
	// Let RefreshHost compare each publication with the value the core
	// applied, even when the resulting snapshot equals the previous one.
	ui.WatchFunc(func() snapshot {
		sig := b.readValue()
		return snapshot{
			sig:      sig,
			value:    sig.Get(),
			limits:   readLimits(),
			disabled: disabledMemo.Get(),
			readOnly: readOnlyMemo.Get(),
			hidden:   winHidden.Get(),
			inView:   inView.Get(),
		}
	}, func(next, prev snapshot) {
		if !b.alive {
			return
		}
		if next.inView {
			everInView = true
		}
		if prev.sig == nil {
			return
		}
		limitsChanged := b.syncLimits(next.limits)
		unavailable := next.disabled || next.readOnly || next.hidden || (everInView && !next.inView)
		ownerChanged := next.sig != b.owner
		if ownerChanged {
			b.owner = next.sig
			if next.sig == b.fallback {
				b.fallback.Set("")
				next.value = ""
			}
			b.ownerGen++
		}
		retire := ownerChanged || (unavailable && !wasUnavailable)
		if ownerChanged || unavailable != wasUnavailable {
			wasUnavailable = unavailable
			b.availGen.Set(b.availGen.Peek() + 1)
		}
		if retire {
			decGuard.Invalidate()
			incGuard.Invalidate()
		}
		if retire || limitsChanged {
			actions.pending = nil
			core.AdoptHost(next.value)
			b.publish()
			return
		}

		// An external assignment retires the draft before the old editor
		// disappears. Keep its IME candidate key off the replacement.
		if !core.RefreshHost(next.value) {
			return
		}
		actions.pending = nil
		hadFocus := !unavailable && activeEd != nil && activeEd.Valid() && ui.Untrack(activeEd.Element.Focused)
		if hadFocus && (ui.Untrack(activeEd.Composing) || (activeEdKeys != nil && activeEdKeys.Marked())) {
			actions.swallowCandidateKey = true
			c.Post(func() { actions.swallowCandidateKey = false })
		}
		b.publish()
		if hadFocus {
			focusDisplay()
		}
	}, nil)

	invalidMemo := ui.NewMemo(func() bool {
		_ = b.revision.Get()
		return core.Fault() != inputcore.FaultNone
	})
	canonicalMemo := ui.NewMemo(func() string {
		_ = b.revision.Get()
		return core.Canonical()
	})
	rollValMemo := ui.NewMemo(func() float64 {
		_ = b.revision.Get()
		return core.SyncRollSeq()
	})
	atLimitDecMemo := ui.NewMemo(func() bool {
		_ = b.revision.Get()
		return core.AtLimit(-1)
	})
	atLimitIncMemo := ui.NewMemo(func() bool {
		_ = b.revision.Get()
		return core.AtLimit(1)
	})
	faultMsgMemo := ui.NewMemo(func() string {
		_ = b.revision.Get()
		loc := i18n.ResolveLocaleIn(c)
		return numberFaultMessageFor(loc, core)
	})

	actions.watchBlur(c)

	style := &numberStyle{
		tokens: tokens, size: readSize, appearance: readApp,
		disabled: disabledMemo, prefix: readPrefix, suffix: readSuffix,
	}
	setLabel := func(el ui.Element) {
		if labelDyn {
			el.Label(readLabel)
		} else if o.Label != "" {
			el.Label(o.Label)
		}
	}
	setPrimary := func(el ui.Element) {
		primaryEl = el
		if errTextEl.Valid() {
			el.ErrorMessage(errTextEl)
		}
	}

	root.Children(func() {
		frame = ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
		style.frame(frame, readOnlyMemo, invalidMemo)

		renderEditor := func() {
			ui.DynamicOn(b.editorGen.Get, func(gen uint64) {
				hub := overlay.NewInputHub()
				var ed *ui.TextInputElement
				wrap := hub.Wrap(func() {
					ed = ui.TextInputBase(b.draft)
					stopCaretOnCleanup(ed)
					setLabel(ed.Element)
					ed.ReadOnly(readOnlyMemo)
					ed.Element.Invalid(invalidMemo).FocusRing(false).DimDisabled(false)

					style.editor(ed.Element, core)
					// DynamicOn restores focus at layout. Only take focus
					// earlier to consume an IME key still being dispatched.
					activeEdKeys = actions.bindEditor(ed, hub, gen, frame, restoreFocus)
					if !isDisabledNow() && !readOnlyMemo.Peek() && (core.TakePendingFocusEditor() || actions.swallowCandidateKey) {
						ed.Element.Focus()
					}
				})
				wrap.Style(s.Grow(1), s.MinWidth(0)).OnPressOutside(actions.commitBlur)
				activeEd = ed
				setPrimary(ed.Element)
				ui.OnCleanup(func() {
					if activeEd == ed {
						activeEd = nil
						activeEdKeys = nil
					}
				})
			})
		}

		renderDisplay := func() {
			core.SetWasEditorFocused(false)
			slot := ui.ButtonBase().
				FocusRing(false).DimDisabled(false).
				Role(ui.RoleTextField).
				ReadOnly(readOnlyMemo).
				Value(canonicalMemo)
			setLabel(slot)
			style.display(slot, readOnlyMemo, readScrub)

			// Update accessible Range whenever limits/value change.
			hadRange := false
			ui.Watch(b.revision.Get, func(_, _ uint64) {
				if !slot.Valid() {
					return
				}
				minF, maxF, nowF, ok := core.Range()
				if ok {
					slot.Range(minF, maxF, nowF)
				} else if hadRange {
					// The persistent slot keeps its last range until replaced.
					slot.Range(0, 0, 0.0)
				}
				hadRange = ok
			})

			actions.bindDisplay(slot, readScrub)

			slotInView := slot.InView(ui.InViewOptions{})
			slot.Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Overflow(s.Clip)).
					AccessHidden(true).Children(func() {
					motion.NumericText(canonicalMemo, rollValMemo, motion.NumericOptions{
						Tempo: motion.NumericCompact,
						ReduceMotionFunc: func() bool {
							red := reduceReader.Get()
							dis := disabledMemo.Get()
							ro := readOnlyMemo.Get()
							ed := showEditorMemo.Get()
							hid := winHidden.Get()
							act := winActive.Get()
							iv := inView.Get()
							siv := slotInView.Get()
							return red || dis || ro || ed || hid || !act || !iv || !siv
						},
					}).AccessHidden(true).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr { return style.text(false) }),
					)
				})
			})

			displaySlot = slot
			setPrimary(slot)
			ui.Watch(showEditorMemo.Get, func(showEd, _ bool) {
				if !b.alive || !slot.Valid() {
					return
				}
				slot.Hidden(showEd)
				if !showEd {
					core.SetWasEditorFocused(false)
					setPrimary(slot)
					if !isDisabledNow() && core.TakePendingFocusDisplay() {
						slot.Focus()
					}
				}
			})
			ui.OnCleanup(func() {
				if displaySlot == slot {
					displaySlot = ui.Element{}
				}
			})
		}

		renderStepper := func(labelKey string, icon *ui.SVG, direction int64, atLimitMemo *ui.Memo[bool]) *pressReleaseGuard {
			stepBlocked := ui.NewMemo(func() bool {
				return readOwnDis() || readOnlyMemo.Get() || atLimitMemo.Get()
			})
			labelFn := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
			}
			btn := button.Button(labelFn, button.Options{
				Icon: icon,
				Style: button.Style{
					Variant:          button.Quiet,
					Size:             ui.Untrack(readSize),
					IconOnly:         true,
					DisabledFunc:     stepBlocked.Get,
					ReduceMotionFunc: reduceReader.Get,
				},
			}).DimDisabled(false).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				sz := readSize()
				btnSide := max(float32(22), sz.Height()-8)
				if sz.Height() < theme.ControlHeightSmall {
					btnSide = max(float32(16), sz.Height()-4)
				}
				return s.Of(
					s.Width(btnSide),
					s.Height(btnSide),
					s.Radius(theme.NestedRadius(tok.Radius.Control, 2)),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
				)
			}))
			return actions.bindStepper(btn, direction, atLimitMemo, stepBlocked)
		}

		frame.Children(func() {
			style.affix(readPrefix, prefixDyn, s.Padding(s.Pad(0, 4, 0, 12).Logical()))
			renderDisplay()
			ui.Show(showEditorMemo, renderEditor)
			style.affix(readSuffix, suffixDyn, s.Padding(s.Pad(0, 6, 0, 0).Logical()))

			ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(2),
				s.Dynamic(func() s.Attr {
					sz := readSize()
					stepperPadEnd := float32(3)
					if sz.Height() < theme.ControlHeightSmall {
						stepperPadEnd = 2
					}
					return s.Padding(s.Pad(0, stepperPadEnd, 0, 0).Logical())
				}),
			).Children(func() {
				decGuard = renderStepper("numberInputDecrease", icons.Minus(), -1, atLimitDecMemo)
				incGuard = renderStepper("numberInputIncrease", icons.Plus(), 1, atLimitIncMemo)
			})
		})

		ui.Show(func() bool { return faultMsgMemo.Get() != "" }, func() {
			t := ui.Text(faultMsgMemo).Style(
				s.LineHeight(1.5),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Status.Danger.Text),
					)
				}),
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

	return root
}
