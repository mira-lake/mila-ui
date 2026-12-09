package shortcut

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type recorderViewCtx struct {
	binding         recorderBinding
	bindingGen      uint64
	state           *RecorderState
	o               RecorderOptions
	current         Chord
	interactive     bool
	labelBase       string
	placeholder     string
	recordingPrompt string
	controlHeight   float32
	capSize         CapSize
	commitChange    func(Chord, ChangeReason, bool)
}

func renderRecorderView(c *ui.Context, outer ui.Element, v recorderViewCtx) {
	binding, state, o, current := v.binding, v.state, v.o, v.current
	tok := theme.TokensOf(c)
	small := o.Size == button.Small
	outer.Children(func() {
		// Descendant keys inherit the binding, including a press held across builds.
		bar := ui.Row(c.Key("shortcut-bar-" + strconv.FormatUint(v.bindingGen, 10))).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
		if !o.Compact {
			bar.FillWidth().MinHeight(v.controlHeight).Padding(0, 4, 0, 10).Radius(tok.Radius.Control).Border(1, tok.Border.Control).Disabled(o.Disabled)
		} else {
			bar.Justify(ui.End)
		}

		barActive := bar.Hovered() || bar.FocusWithin()
		leadingActions := o.Compact && o.AutoHideActions
		actionSize := float32(26)
		if small {
			actionSize = 24
		}

		renderClearButton := func() {
			recorderAction(c, tok, o, "clear", "shortcutClear", icons.X(), actionSize, v.interactive, func() {
				v.commitChange(Chord{}, ChangeCleared, true)
			})
		}
		renderResetButton := func() {
			recorderAction(c, tok, o, "reset", "shortcutReset", icons.RotateCcw(), actionSize, v.interactive, func() {
				v.commitChange(o.ResetValue, ChangeReset, true)
			})
		}

		renderCancelRecButton := func() {
			c.Key("cancel-rec")
			cancelLabel := i18n.Text(c, "shortcutCancelRecording", nil)
			btn := button.Button(c, cancelLabel, button.Options{
				Icon:  icons.X(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
			}).Size(actionSize, actionSize).Shrink(0).Tooltip(cancelLabel).KeepFocus()
			btn.OnClick(func() {
				state.Cancel()
				state.focusTrigger = true
			})
		}

		var triggerHovered, triggerFocused bool
		var activeConflictMsg string
		checkedInitialConflict := !state.recording && !state.HasConflict()
		if checkedInitialConflict {
			activeConflictMsg = activeConflictsText(c, resolveActiveConflicts(current, o))
		}

		bar.Children(func() {
			if leadingActions && !o.Disabled {
				if state.recording {
					renderCancelRecButton()
				} else if !o.HideActionButtons {
					if o.HasReset && !current.Equal(o.ResetValue) {
						renderResetButton()
					}
					if o.Clearable && !current.IsZero() {
						if barActive {
							renderClearButton()
						} else if small {
							ui.Box(c.Key("clear-space")).Size(actionSize, actionSize).Shrink(0).AccessHidden(true)
						}
					}
				}
			}
			var leadingConflictBadge ui.Element
			if o.Compact && activeConflictMsg != "" {
				leadingConflictBadge = renderActiveConflictBadgeShell(c, tok, small)
			}

			c.Key("trigger")
			trigger := ui.Row(c).
				AlignItems(ui.Center).
				Gap(theme.SpaceInline).
				Disabled(o.Disabled).
				TabStop(!o.Disabled).
				FocusRing(false).
				Role(ui.RoleButton)

			if o.Compact {
				padY := float32(3)
				recMinW := float32(120)
				emptyMinW := float32(72)
				if small {
					padY = 2
					recMinW = 112
					emptyMinW = 60
				}
				trigger.MinHeight(v.controlHeight).Radius(tok.Radius.Control).Border(1, tok.Border.Control)
				switch {
				case state.recording:
					trigger.Padding(padY, 10).MinWidth(recMinW).Justify(ui.Center)
				case current.IsZero():
					trigger.Padding(padY, 8).MinWidth(emptyMinW).Justify(ui.Center)
				default:
					trigger.Padding(padY, 5).Justify(ui.Center)
				}
			} else {
				trigger.MinHeight(v.controlHeight-2).MinWidth(0).Grow(1).Padding(2, 6, 2, 0).Justify(ui.Start)
			}

			if state.focusTrigger && !o.Disabled {
				trigger.Focus()
				state.focusTrigger = false
			}

			wasRecording := state.recording
			if state.recording {
				if state.justStarted {
					state.justStarted = false
					if !trigger.Focused() && !o.Disabled {
						trigger.Focus()
					}
				} else if !trigger.Focused() || trigger.FocusLeft() {
					state.Cancel()
					wasRecording = false
				}
			}

			clicked := trigger.Clicked()
			if v.interactive && !state.recording && clicked {
				state.Start()
				state.justStarted = false
				state.focusTrigger = false
				trigger.Focus()
				c.Announce(i18n.Text(c, "shortcutRecordingAnnounce", nil))
			}

			if state.recording && !overlay.WatchAnchorLayout(c, trigger, trigger, nil) {
				state.Cancel()
			}
			if v.interactive {
				if state.recording {
					state.captureKeys(c, trigger, binding.value, o, wasRecording)
				} else if o.Clearable && !current.IsZero() && trigger.Focused() {
					if (trigger.Shortcut(0, ui.KeyBackspace) || trigger.Shortcut(0, ui.KeyDelete)) && !c.ShortcutRepeated() {
						v.commitChange(Chord{}, ChangeCleared, false)
					}
				}
			}

			triggerHovered = trigger.Hovered()
			triggerFocused = trigger.Focused()

			// Resolve current visual state after handling clicks and shortcuts in the same frame.
			activeCurrent := boundChord(binding.value)
			if state.recording || state.HasConflict() {
				activeConflictMsg = ""
			} else if !checkedInitialConflict || activeCurrent != current {
				activeConflictMsg = activeConflictsText(c, resolveActiveConflicts(activeCurrent, o))
			}
			if leadingConflictBadge.Valid() {
				if activeConflictMsg == "" {
					leadingConflictBadge.Hidden(true)
				} else {
					leadingConflictBadge.Label(activeConflictMsg).Description(activeConflictMsg).Tooltip(activeConflictMsg)
				}
			} else if o.Compact && activeConflictMsg != "" {
				c.Invalidate()
			}
			if o.Compact {
				styleRecorderSurface(trigger, tok, o, state, activeCurrent, small, triggerHovered, triggerFocused)
			}
			if !o.Disabled {
				trigger.Cursor(ui.CursorPointer)
			}

			// Accessible description and persistent pressed state reflect current value and recording mode.
			accessText := v.labelBase + ": "
			switch {
			case state.recording:
				accessText += v.recordingPrompt
			case activeCurrent.IsZero():
				accessText += v.placeholder
			default:
				accessText += activeCurrent.Spoken(o.Platform)
			}
			trigger.Label(accessText).Checked(state.recording)

			var heldMods ui.Modifiers
			if state.recording {
				curMods := c.Modifiers() & knownModifiers
				if dropped := logicalModifiers(state.lastRuntimeMods) &^ logicalModifiers(curMods); dropped != 0 {
					state.heldModCodes = state.heldModCodes.clearGroups(dropped)
				}
				state.lastRuntimeMods = curMods
				heldMods = (curMods | state.heldModCodes.runtimeModifiers()) & knownModifiers
			}
			switch {
			case state.recording && heldMods != 0:
				trigger.Description(modifierSpoken(heldMods, o.Platform))
			case activeConflictMsg != "":
				trigger.Description(activeConflictMsg)
			}
			renderRecorderTriggerBody(c, trigger, tok, state, o, activeCurrent, heldMods, v.placeholder, v.recordingPrompt, v.capSize)

			if !o.Compact && activeConflictMsg != "" {
				renderActiveConflictBadge(c, tok, small, activeConflictMsg)
			}

			if !o.Disabled && !leadingActions {
				if state.recording {
					renderCancelRecButton()
				} else if !o.HideActionButtons {
					if o.Clearable && !activeCurrent.IsZero() {
						renderClearButton()
					}
					if o.HasReset && !activeCurrent.Equal(o.ResetValue) {
						renderResetButton()
					}
				}
			}
		})

		if !o.Compact {
			styleRecorderSurface(bar, tok, o, state, current, small, triggerHovered, triggerFocused)
		}

		renderRecorderFooter(c, outer, tok, state, o)
	})
}

func styleRecorderSurface(
	el ui.Element,
	tok theme.Tokens,
	o RecorderOptions,
	state *RecorderState,
	activeCurrent Chord,
	small, triggerHovered, triggerFocused bool,
) {
	var bg, edge ui.Color
	if o.Compact {
		if activeCurrent.IsZero() && !state.recording && !state.HasConflict() {
			edge = tok.Border.Control
			if small {
				bg = tok.Surface.Inset
			}
		}
	} else {
		bg = tok.Surface.Inset
		edge = tok.Border.Control
	}
	if !o.Disabled {
		if triggerHovered {
			if o.Compact {
				bg = tok.Surface.Hover
			}
			edge = tok.Border.Strong
		}
		if triggerFocused {
			edge = tok.Focus.Ring
		}
	}
	if state.HasConflict() {
		edge = tok.Status.Warning.Border
		bg = tok.Status.Warning.Surface
	}
	if state.recording {
		edge = tok.Selection.Border
		bg = tok.Selection.Surface
	}
	el.Background(bg).BorderColor(edge)
	if triggerFocused && !o.Disabled {
		tok.ApplyFocusRingRadius(el, tok.Radius.Control, false)
	}
}

func renderRecorderTriggerBody(
	c *ui.Context,
	trigger ui.Element,
	tok theme.Tokens,
	state *RecorderState,
	o RecorderOptions,
	activeCurrent Chord,
	heldMods ui.Modifiers,
	placeholder, recordingPrompt string,
	capSize CapSize,
) {
	emphasis := tok.Action.InlineText
	animatePulse := state.recording && !motion.Reduced(c, o.ReduceMotion)
	var pulsePace motion.FramePace
	if animatePulse {
		pulsePace = motion.PaceOf(c, motion.CadenceAmbient)
	}
	trigger.Children(func() {
		if state.recording {
			c.Key("recording-body")
			dotSize := float32(7)
			modGap := float32(5)
			if capSize == CapSmall {
				dotSize = 6
				modGap = 4
			}
			ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				dot := ui.Box(c).Size(dotSize, dotSize).Shrink(0).AccessHidden(true)
				watch := paintutil.BindDisabledWatch(c, dot)
				dot.Draw(func(p *ui.Painter, r ui.Rect) {
					alpha := float32(1)
					if animatePulse && paintutil.PaintActive(c, r, p.Visible()) && !watch.Disabled(c) {
						wave := paintutil.CosinePulse(p.Now().Truncate(time.Millisecond), time.Second)
						alpha = 0.42 + 0.58*wave
						motion.RequestFrame(p, pulsePace)
					}
					p.Fill(r, emphasis.Alpha(alpha), min(r.W, r.H)/2)
				})
				modCaps := ModifierParts(heldMods, o.Platform)
				if len(modCaps) > 0 {
					ui.Row(c).Gap(modGap).AlignItems(ui.Center).Shrink(0).Children(func() {
						for idx, part := range modCaps {
							c.Key(idx)
							renderKbd(c, part, KbdOptions{Size: capSize, Pressed: true}, true)
						}
						ui.Text(c, "…").FontSize(tok.Typography.Caption).TextColor(emphasis).SingleLine().AccessHidden(true)
					})
				} else {
					ui.Text(c, recordingPrompt).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(emphasis).SingleLine().AccessHidden(true)
				}
			})
			return
		}

		if activeCurrent.IsZero() {
			c.Key("empty-body")
			ui.Text(c, placeholder).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
			return
		}

		c.Key("bound-body")
		Keys(c, activeCurrent, KeysOptions{
			Platform: o.Platform,
			Size:     capSize,
			Muted:    o.Disabled,
		}).AccessHidden(true)
	})
}

func renderRecorderFooter(c *ui.Context, outer ui.Element, tok theme.Tokens, state *RecorderState, o RecorderOptions) {
	// The group owns Escape while any of its controls has focus. A detached
	// footer also claims Escape for its own buttons.
	if state.HasConflict() {
		if outer.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
			state.cancelWithEscape(true)
		}
	} else if overlay.HoldEscapeUntilRelease(&state.escapeHeld, func() bool { return c.KeyDown(ui.KeyEscape) }) {
		// Repeats from the press that canceled capture or a conflict must
		// not dismiss the enclosing overlay as soon as the recorder is idle.
		outer.Shortcut(0, ui.KeyEscape)
	}
	if p := state.pending; p != nil && o.HideConflictBanner {
		p.bindRecorder(c, outer, state)
	} else if p != nil {
		p.recorder = nil
		c.Key("conflict")
		renderConflictBanner(c, state, o)
	} else if state.Notice() != NoticeNone {
		c.Key("notice")
		var noteText string
		tone := tok.Text.Muted
		switch state.Notice() {
		case NoticeModifierRequired:
			noteText = i18n.Text(c, "shortcutModifierRequired", nil)
			tone = tok.Status.Warning.Text
		case NoticeReservedSystem:
			noteText = i18n.Text(c, "shortcutReservedSystem", nil)
			tone = tok.Status.Warning.Text
		case NoticeReservedBrowser:
			noteText = i18n.Text(c, "shortcutReservedBrowser", nil)
		}
		if noteText != "" {
			ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Role(ui.RoleStatus).Children(func() {
				ui.Icon(c, icons.CircleAlert()).Size(theme.IconSmall, theme.IconSmall).TextColor(tone).Shrink(0).AccessHidden(true)
				ui.Text(c, noteText).FontSize(tok.Typography.Caption).TextColor(tone).MinWidth(0)
			})
		}
	}
}

func recorderAction(c *ui.Context, tok theme.Tokens, o RecorderOptions, key, labelKey string, icon *ui.SVG, size float32, interactive bool, action func()) {
	c.Key(key)
	label := i18n.Text(c, labelKey, nil)
	btn := button.Button(c, label, button.Options{
		Icon:  icon,
		Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
	}).Size(size, size).Shrink(0).Tooltip(label)
	if !btn.Hovered() && !btn.Focused() {
		btn.TextColor(tok.Text.Muted)
	}
	if interactive {
		btn.OnClick(action)
	}
}
