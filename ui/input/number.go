package input

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
type NumberOptions struct {
	Label, Min, Max, Step string
	Prefix, Suffix        string
	Size                  theme.ControlSize
	Appearance            Appearance
	Scrub                 bool
	ClampOnBlur           bool
	Disabled, ReadOnly    bool
	ReduceMotion          bool
	OnChange              func(string)
}

type numberInputKey struct{}

type numberMount struct {
	guard        inputcore.MountGuard
	lateDisabled bool
	fallback     string
}

func numberFaultMessage(c *ui.Context, st *inputcore.NumberState) string {
	switch st.Fault() {
	case inputcore.FaultTooExact:
		if st.Scale() == 0 {
			return i18n.Text(c, "numberInputWhole", nil)
		}
		return i18n.Text(c, "numberInputPlaces", map[string]any{"places": st.Scale()})
	case inputcore.FaultBelow:
		return i18n.Text(c, "numberInputBelow", map[string]any{"min": st.MinText()})
	case inputcore.FaultAbove:
		return i18n.Text(c, "numberInputAbove", map[string]any{"max": st.MaxText()})
	case inputcore.FaultInvalid:
		return i18n.Text(c, "numberInputInvalid", nil)
	default:
		return ""
	}
}

// NumberInput builds an exact-decimal numeric input whose digits roll per
// position via motion.NumericText when stepping or horizontally scrubbing, and
// switches cleanly to a native TextInputBase when the user clicks or presses
// Enter to type directly. Invalid drafts remain editable with localized
// feedback until corrected, cancelled with Escape, or replaced by stepping.
// An interaction belongs to the value pointer last passed to NumberInput at
// this position and ends when a call supplies a different pointer. Relative
// steps read the bound string when applied. A caller assignment to the string
// supersedes an active draft or scrub.
func NumberInput(c *ui.Context, value *string, o NumberOptions) ui.Element {
	// Validation precedes the control visually. Its accessible error link is
	// set after building the active editor.
	root := ui.Column(c).Reverse().Justify(ui.End).FillWidth().MinWidth(0).Disabled(o.Disabled).DimDisabled(false)
	disabledWatch := paintutil.BindDisabledWatch(c, root)
	mount := ui.Local(root, numberInputKey{}, func() numberMount { return numberMount{} })
	inView := root.InView()
	disabled := root.IsDisabled()
	unavailable, gen := mount.guard.Sync(value, disabled, mount.lateDisabled, o.ReadOnly, c.WindowHidden(), inView)
	root.Children(func() {
		frame := ui.Row(c.Key("number-frame-" + strconv.FormatUint(gen, 10))).FillWidth().MinWidth(0).
			Height(o.Size.Height()).AlignItems(ui.Center).Gap(0)
		frame.Draw(func(_ *ui.Painter, _ ui.Rect) {
			// Ancestors can set Disabled after building their children.
			disabledWatch.Sample(c, &mount.lateDisabled)
		})
		buildNumberFrame(c, frame, mount, gen, value, o, disabled, unavailable)
	})
	return root
}

func buildNumberFrame(c *ui.Context, frame ui.Element, mount *numberMount, frameGen uint64, value *string, o NumberOptions, disabled, unavailable bool) {
	tok := theme.TokensOf(c)
	st := ui.Local(frame, numberInputKey{}, func() numberFrameState { return numberFrameState{} })
	st.initCallbacks()
	editorKeys := st.editorKeys
	st.editorKeys = nil
	if value == nil {
		mount.fallback = ""
		value = &mount.fallback
	}
	limitsChanged, err := st.core.SyncLimits(o.Min, o.Max, o.Step)
	if err != nil {
		panic("input: " + err.Error())
	}
	if limitsChanged {
		st.core.AdoptHost(*value)
	} else {
		st.core.RefreshHost(*value)
	}
	invalid := st.core.Fault() != inputcore.FaultNone
	showEditor := !disabled && !o.ReadOnly && (st.core.Editing() || invalid)

	st.mount = mount
	st.frameGen = frameGen
	st.value = value
	st.onChange = o.OnChange
	st.clampOnBlur = o.ClampOnBlur
	st.scrub = o.Scrub
	st.showEditor = showEditor

	borderless := o.Appearance == Borderless
	tok.ApplyControl(frame).Radius(tok.Radius.Control)

	focusWithin := !disabled && frame.FocusWithin()
	edge := tok.Border.Control
	filledQuiet := false
	switch o.Appearance {
	case Filled:
		frame.Background(filledInputSurface(tok))
		edge, filledQuiet = resolveFilledBorder(tok, edge, invalid, focusWithin, false, o.ReadOnly)
	case Underlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case Borderless:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0)
	}
	if o.ReadOnly && !borderless {
		filledQuiet = false
		edge = tok.Disabled.Border
		if o.Appearance != Underlined {
			frame.Background(tok.Disabled.Surface)
		} else {
			frame.Background(ui.Transparent)
		}
	}
	if invalid {
		edge = tok.Status.Danger.Mark
	}
	ink, hint := tok.Text.Primary, tok.Text.Muted
	if disabled {
		ink, hint, edge = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Border
		filledQuiet = false
		if o.Appearance != Underlined && !borderless {
			frame.Background(tok.Disabled.Surface)
		}
	}
	if !borderless {
		frame.BorderColor(edge)
	}
	if filledQuiet && tok.Traits.StrokeElevation {
		paintFilledBottomRule(frame, tok.Border.Control, tok.Radius.Control)
	}

	innerH := o.Size.Height() - 2
	if borderless {
		innerH = o.Size.Height()
	}
	fontSize := tok.Typography.Body
	if o.Size == button.Compact || o.Size == button.Mini {
		fontSize = tok.Typography.Caption
	}

	var primaryControl ui.Element
	frame.Children(func() {
		if o.Prefix != "" {
			c.Key("prefix")
			ui.Text(c, o.Prefix).FontSize(fontSize).TextColor(hint).SingleLine().Shrink(0).
				PaddingStart(12).PaddingEnd(4).AccessHidden(true)
		}

		if showEditor {
			c.Key("number-editor-" + strconv.FormatUint(st.core.EditorGeneration(), 10))
			editW := st.core.DisplaySlotWidth()
			if editW <= 0 {
				tw, _ := c.MeasureText(0, ui.Span{Text: st.core.Draft, Font: c.Theme().Font, Size: fontSize, Features: "tnum"})
				editW = st.core.EditWidth(tw)
			}
			ed := ui.TextInputBase(c, &st.core.Draft).
				Width(editW).Grow(1).MinWidth(0).Height(innerH).
				Padding(0, 8, 0, 12).
				FontSize(fontSize).FontFeatures("tnum").TextColor(ink).
				Label(o.Label).ReadOnly(o.ReadOnly).Invalid(invalid).FocusRing(false)
			if o.Prefix != "" {
				ed.PaddingStart(0)
			}
			if o.Suffix != "" {
				ed.PaddingEnd(4)
			}
			if !disabled && !o.ReadOnly && st.core.TakePendingFocusEditor() {
				ed.Focus()
			}
			changed, focused := ed.Changed(), ed.Focused()
			if !unavailable && !st.core.Editing() && (changed || focused) {
				st.core.BeginEditFromInvalid(*value)
			}
			if changed {
				st.core.ValidateDraft()
			}
			st.activeEditGen = st.core.EditorGeneration()
			if !unavailable {
				keys := overlay.TrackPreedit(ed)
				st.activeKeys = keys
				ed.OnTextKey(st.onTextKey).OnSubmit(func() {
					if !frame.IsDisabled() {
						st.submitEdit()
					}
				})
				if keys.Shortcut(ed, 0, ui.KeyEscape) {
					frame.SetChanged().OnChange(func() {
						if !frame.IsDisabled() {
							st.cancelEdit()
						}
					})
				}
				if focused {
					st.editorKeys = keys
					editorKeys = keys
				}
				if st.core.WasEditorFocused() && !focused && st.core.Editing() {
					ed.SetChanged().OnChange(func() {
						if !frame.IsDisabled() {
							st.blurFinishEdit()
						}
					})
				}
			}
			st.core.SetWasEditorFocused(focused)
			primaryControl = ed
		} else {
			st.core.SetWasEditorFocused(false)
			c.Key("display")
			displayText := st.core.Canonical()
			slot := ui.ButtonBase(c).
				Grow(1).MinWidth(0).Height(innerH).
				Padding(0, 8, 0, 12).
				AlignItems(ui.Center).Justify(ui.Start).
				FocusRing(false).Disabled(disabled).DimDisabled(false).
				Role(ui.RoleTextField).ReadOnly(o.ReadOnly).Label(o.Label).Value(displayText)
			if minF, maxF, nowF, ok := st.core.Range(); ok {
				slot.Range(minF, maxF, nowF)
			}
			if o.Prefix != "" {
				slot.PaddingStart(0)
			}
			if o.Suffix != "" {
				slot.PaddingEnd(4)
			}
			if !disabled && !o.ReadOnly {
				if o.Scrub {
					slot.Cursor(ui.CursorResizeEW)
				} else {
					slot.Cursor(ui.CursorText)
				}
			}
			if !disabled && st.core.TakePendingFocusDisplay() {
				slot.Focus()
			}
			if !unavailable {
				slot.HandleInput(st.onDisplayInput)
			}
			slot.Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Clip().AccessHidden(true).Children(func() {
					rollVal := st.core.SyncRollSeq()
					motion.NumericText(c, displayText, rollVal, motion.NumericOptions{
						Tempo:        motion.NumericCompact,
						ReduceMotion: o.ReduceMotion || disabled || o.ReadOnly,
					}).FontSize(fontSize).TextColor(ink).SingleLine().AccessHidden(true)
				})
			})
			st.core.SetDisplaySlotWidth(slot.Bounds().W)
			primaryControl = slot
		}

		if o.Suffix != "" {
			c.Key("suffix")
			ui.Text(c, o.Suffix).FontSize(fontSize).TextColor(hint).SingleLine().Shrink(0).
				PaddingEnd(6).AccessHidden(true)
		}

		c.Key("steppers")
		btnSide := max(float32(22), o.Size.Height()-8)
		stepperPadEnd := float32(3)
		if o.Size.Height() < theme.ControlHeightSmall {
			btnSide = max(float32(16), o.Size.Height()-4)
			stepperPadEnd = 2
		}
		btnRadius := theme.NestedRadius(tok.Radius.Control, 2)
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).PaddingEnd(stepperPadEnd).Children(func() {
			renderNumberStepper(c, frame, st, "decrease", "decrease-disabled", "numberInputDecrease", icons.Minus(), -1, o.Size, disabled || o.ReadOnly, unavailable, o.ReduceMotion, btnSide, btnRadius)
			renderNumberStepper(c, frame, st, "increase", "increase-disabled", "numberInputIncrease", icons.Plus(), 1, o.Size, disabled || o.ReadOnly, unavailable, o.ReduceMotion, btnSide, btnRadius)
		})
	})

	if !disabled && !borderless && frame.FocusWithin() {
		if o.Appearance == Underlined {
			paintUnderlinedFocus(frame.ZIndex(1), tok, invalid)
		} else {
			tok.ApplyFocusRing(frame.ZIndex(1), invalid)
		}
	}

	if msg := numberFaultMessage(c, &st.core); msg != "" {
		c.Key("error")
		errText := ui.Text(c, msg).FontSize(tok.Typography.Caption).LineHeight(1.5).TextColor(tok.Status.Danger.Text)
		if primaryControl.Valid() {
			primaryControl.ErrorMessage(errText)
		}
	}

	// After the editor loses focus, drain only keys it observed. Arrows
	// pressed on the step buttons remain available to the host.
	if !unavailable && editorKeys != nil {
		bindStep := func(mods ui.Modifiers, key ui.Key, steps int64) {
			if (st.core.WasEditorFocused() || editorKeys.PendingShortcut(mods, key)) && editorKeys.Shortcut(frame, mods, key) {
				frame.SetChanged().OnChange(func() {
					st.stepFromEditor(frame, steps)
				})
			}
		}
		bindStep(0, ui.KeyUp, 1)
		bindStep(0, ui.KeyDown, -1)
		bindStep(ui.Shift, ui.KeyUp, 10)
		bindStep(ui.Shift, ui.KeyDown, -10)
	}
	if st.core.HasDisplayEvents() {
		frame.SetChanged().OnChange(func() {
			st.drainDisplayEvents(frame)
		})
	}
}

func renderNumberStepper(c *ui.Context, frame ui.Element, st *numberFrameState, key, disabledKey, labelKey string, icon *ui.SVG, direction int64, size theme.ControlSize, blocked, unavailable, reduceMotion bool, btnSide, btnRadius float32) {
	limited := st.core.AtLimit(direction)
	if limited {
		key = disabledKey
	}
	c.Key(key)
	btn := button.IconButton(c, i18n.Text(c, labelKey, nil), icon, button.Style{
		Variant:      button.Quiet,
		Size:         size,
		Disabled:     blocked || limited,
		ReduceMotion: reduceMotion,
	}).Size(btnSide, btnSide).Radius(btnRadius).Border(0, ui.Transparent)
	if !unavailable {
		btn.OnClick(func() {
			if !frame.IsDisabled() {
				st.stepButton(direction)
			}
		})
	}
}
