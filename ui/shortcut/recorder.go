package shortcut

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RecorderOptions configures a capture-scoped shortcut recorder.
type RecorderOptions struct {
	// BindingID is the caller's stable identifier for this binding.
	BindingID string
	// Scope identifies the context or "When" condition in which this binding applies.
	Scope string
	// Label names the action being configured for accessibility announcements.
	Label string
	// Placeholder overrides the localized unassigned prompt ("Record shortcut").
	Placeholder string
	// RecordingPrompt overrides the localized active capture prompt ("Press keys…").
	RecordingPrompt string
	Platform        Platform
	Size            button.Size
	// Compact sizes the recorder pill to its content for right-aligned settings columns.
	Compact bool
	// AutoHideActions places secondary clear/reset buttons before a compact trigger and hides
	// the idle clear button until the recorder is hovered or focused, keeping right-aligned keycap columns flush.
	// A Small recorder reserves the hidden clear button's space to keep flexible rows from reflowing on hover.
	AutoHideActions bool
	// HideConflictBanner omits the built-in conflict alert inside Recorder so multi-column
	// settings rows can render ConflictBanner as a full-width row footer.
	HideConflictBanner bool
	// HideActionButtons omits inline reset/clear icon buttons when a caller renders external
	// row actions (such as a second mobile touch row), while preserving Backspace/Delete clearing.
	HideActionButtons bool
	// Disabled prevents starting capture, clearing, or resetting, and cancels active capture.
	Disabled bool
	// Clearable enables clearing an assigned shortcut via Backspace, Delete, or the clear button.
	Clearable bool
	// HasReset enables a reset button whenever the bound value differs from ResetValue.
	HasReset   bool
	ResetValue Chord
	// AllowSingleKey permits non-function keys without Ctrl, Alt, Shift, or Super.
	// When false (default), bare letters, digits, and punctuation prompt for a modifier while F1–F12 remain allowed.
	AllowSingleKey bool
	// SuppressReservedWarning disables inline warnings for OS- or browser-intercepted combinations.
	SuppressReservedWarning bool
	// ReduceMotion disables the recording indicator pulse animation.
	ReduceMotion bool
	// ConflictFunc supplies custom host conflict detection. It is queried when recording,
	// while displaying a pending conflict, and again when confirming it.
	ConflictFunc func(candidate Chord, selfID, selfScope string) *Conflict
	// Bindings supplies existing bindings for built-in scope-aware conflict checks when ConflictFunc is nil.
	Bindings []Binding
	// ScopesOverlap customizes whether two Scope strings can collide when checking Bindings.
	// When nil, global scopes ("", "Always", "always", "global", "*") overlap every scope and identical non-empty scopes overlap.
	ScopesOverlap func(scopeA, scopeB string) bool
	// OnChange runs after a shortcut is recorded, confirmed over a conflict, cleared, or reset.
	OnChange func(ChangeDetail)
}

func boundChord(value *Chord) Chord {
	if value == nil {
		return Chord{}
	}
	return value.Normalized()
}

func commitRecorderChange(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions, next Chord, reason ChangeReason, conflict *Conflict, focusTrigger bool) {
	next = next.Normalized()
	prev := boundChord(value)
	if value != nil {
		*value = next
	}
	state.Cancel()
	state.focusTrigger = focusTrigger
	state.applyReservedNotice(next, o.Platform, o.SuppressReservedWarning)
	if next.IsZero() {
		c.Announce(i18n.Text(c, "shortcutCleared", nil))
	} else {
		c.Announce(i18n.Text(c, "shortcutRecordedAnnounce", map[string]any{"shortcut": next.Spoken(o.Platform)}))
	}
	if o.OnChange != nil && (!prev.Equal(next) || reason == ChangeUseAnyway || reason == ChangeReset) {
		o.OnChange(ChangeDetail{
			ID:       o.BindingID,
			Scope:    o.Scope,
			Previous: prev,
			Current:  next,
			Reason:   reason,
			Conflict: conflict,
		})
	}
}

// Recorder renders a focusable shortcut recorder control and returns its outer group element.
// Key before calling when used inside dynamic lists. Keep value and state in caller-owned storage.
func Recorder(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	current := boundChord(value)

	t := c.Theme()
	tok := theme.TokensFor(t)
	small := o.Size == button.Small
	capSize := CapMedium
	if small || o.Compact {
		capSize = CapSmall
	}
	controlHeight := o.Size.Height()
	if o.Compact && o.Size == button.Medium {
		controlHeight = 30
	}

	labelBase := o.Label
	if labelBase == "" {
		labelBase = i18n.Text(c, "shortcutLabel", nil)
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		if o.Compact {
			placeholder = i18n.Text(c, "shortcutUnassigned", nil)
		} else {
			placeholder = i18n.Text(c, "shortcutPlaceholder", nil)
		}
	}
	recordingPrompt := o.RecordingPrompt
	if recordingPrompt == "" {
		recordingPrompt = i18n.Text(c, "shortcutRecording", nil)
	}

	outer := ui.Column(c).MinWidth(0).Gap(theme.SpaceInline).Role(ui.RoleGroup).Label(labelBase).Disabled(o.Disabled)
	m := ui.Local(outer, "mila-shortcut-recorder", func() recorderMount { return recorderMount{} })
	if state == nil {
		state = ui.Local(outer, "mila-shortcut-default-state", func() RecorderState { return RecorderState{} })
	}
	binding := recorderBinding{value: value, state: state, id: o.BindingID, scope: o.Scope}
	if m.recorderBinding != binding {
		if m.state != nil && m.state.mount == m && m.state.HasConflict() {
			// A detached footer may already have built the retiring prompt.
			c.Invalidate()
		}
		m.Close()
		m.recorderBinding = binding
	}
	if state.mount == nil {
		state.mount = m
	} else if state.mount != m {
		// An accidental second mount cannot mutate the active owner's state.
		state = &RecorderState{}
	}

	shown := ui.Local(outer, "mila-shortcut-visible", func() bool { return false })
	hasBounds := outer.Bounds().W > 0 && outer.Bounds().H > 0
	hiddenRoute := *shown && !hasBounds
	if hiddenRoute {
		*shown = false
	} else if hasBounds {
		*shown = true
	}

	o.Disabled = outer.IsDisabled()
	unavailable := o.Disabled || c.WindowHidden() || hiddenRoute
	interactive := !unavailable && c.WindowActive()
	pending := state.pending
	if unavailable || state.recording && !interactive {
		state.Cancel()
	} else if pending != nil {
		if pending.owns(value, o) {
			pending.options = o
			pending.refresh(c, state)
		} else {
			state.Cancel()
		}
	}
	if o.HideConflictBanner && state.pending != pending {
		// A footer built earlier in this pass may still show the retired prompt.
		c.Invalidate()
	}
	if state.notice == NoticeReservedSystem || state.notice == NoticeReservedBrowser {
		state.applyReservedNotice(current, o.Platform, o.SuppressReservedWarning)
	}

	commitChange := func(next Chord, reason ChangeReason, focusTrigger bool) {
		commitRecorderChange(c, value, state, o, next, reason, nil, focusTrigger)
	}

	if !o.Compact {
		outer.FillWidth()
	} else {
		outer.Shrink(0)
		if !o.HideConflictBanner && state.HasConflict() {
			outer.MaxWidthPercent(100)
		}
	}

	outer.Children(func() {
		// Descendant keys inherit the binding, including a press held across builds.
		bar := ui.Row(c.Key(binding)).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
		if !o.Compact {
			bar.FillWidth().MinHeight(controlHeight).Padding(0, 4, 0, 10).Radius(t.Radius).Border(1, tok.Border.Control).Disabled(o.Disabled)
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
			c.Key("clear")
			clearLabel := i18n.Text(c, "shortcutClear", nil)
			btn := button.Button(c, clearLabel, button.Options{
				Icon:  icons.X(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
			}).Size(actionSize, actionSize).Shrink(0).Tooltip(clearLabel)
			if !btn.Hovered() && !btn.Focused() {
				btn.TextColor(tok.Text.Muted)
			}
			if interactive {
				btn.OnClick(func() { commitChange(Chord{}, ChangeCleared, true) })
			}
		}

		renderResetButton := func() {
			c.Key("reset")
			resetLabel := i18n.Text(c, "shortcutReset", nil)
			btn := button.Button(c, resetLabel, button.Options{
				Icon:  icons.RotateCcw(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
			}).Size(actionSize, actionSize).Shrink(0).Tooltip(resetLabel)
			if !btn.Hovered() && !btn.Focused() {
				btn.TextColor(tok.Text.Muted)
			}
			if interactive {
				btn.OnClick(func() { commitChange(o.ResetValue, ChangeReset, true) })
			}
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
				trigger.MinHeight(controlHeight).Radius(t.Radius).Border(1, tok.Border.Control)
				switch {
				case state.recording:
					trigger.Padding(padY, 10).MinWidth(recMinW).Justify(ui.Center)
				case current.IsZero():
					trigger.Padding(padY, 8).MinWidth(emptyMinW).Justify(ui.Center)
				default:
					trigger.Padding(padY, 5).Justify(ui.Center)
				}
			} else {
				trigger.MinHeight(controlHeight-2).MinWidth(0).Grow(1).Padding(2, 6, 2, 0).Justify(ui.Start)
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
			if interactive && !state.recording && clicked {
				state.Start()
				state.justStarted = false
				state.focusTrigger = false
				trigger.Focus()
				c.Announce(i18n.Text(c, "shortcutRecordingAnnounce", nil))
			}

			if state.recording && !overlay.WatchAnchorLayout(c, trigger, trigger, nil) {
				state.Cancel()
			}
			if interactive {
				if state.recording {
					state.captureKeys(c, trigger, value, o, wasRecording)
				} else if o.Clearable && !current.IsZero() && trigger.Focused() {
					if (trigger.Shortcut(0, ui.KeyBackspace) || trigger.Shortcut(0, ui.KeyDelete)) && !c.ShortcutRepeated() {
						commitChange(Chord{}, ChangeCleared, false)
					}
				}
			}

			triggerHovered = trigger.Hovered()
			triggerFocused = trigger.Focused()

			// Resolve current visual state after handling clicks and shortcuts in the same frame.
			activeCurrent := boundChord(value)
			emphasis := tok.Action.InlineText
			if o.Compact {
				bg := ui.Color{}
				edge := ui.Color{}
				if activeCurrent.IsZero() && !state.recording && !state.HasConflict() {
					edge = tok.Border.Control
					if small {
						bg = tok.Surface.Inset
					}
				}
				if !o.Disabled {
					if triggerHovered {
						bg = tok.Surface.Hover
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
				trigger.Background(bg).BorderColor(edge)
				if triggerFocused && !o.Disabled {
					tok.ApplyFocusRingRadius(trigger, t.Radius, false)
				}
			}
			if !o.Disabled {
				trigger.Cursor(ui.CursorPointer)
			}

			// Accessible description and persistent pressed state reflect current value and recording mode.
			accessText := labelBase + ": "
			switch {
			case state.recording:
				accessText += recordingPrompt
			case activeCurrent.IsZero():
				accessText += placeholder
			default:
				accessText += activeCurrent.Spoken(o.Platform)
			}
			trigger.Label(accessText).Checked(state.recording)

			var heldMods ui.Modifiers
			if state.recording {
				heldMods = c.Modifiers() & knownModifiers
			}
			animatePulse := state.recording && !o.ReduceMotion && !c.Preferences().ReduceMotion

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
								p.AnimationFrameRate(30)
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
								ui.Text(c, "…").FontSize(theme.FontCaption).TextColor(emphasis).SingleLine().AccessHidden(true)
							})
						} else {
							ui.Text(c, recordingPrompt).FontSize(theme.FontCaption).FontWeight(500).TextColor(emphasis).SingleLine().AccessHidden(true)
						}
					})
					return
				}

				if activeCurrent.IsZero() {
					c.Key("empty-body")
					ui.Text(c, placeholder).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
					return
				}

				c.Key("bound-body")
				Keys(c, activeCurrent, KeysOptions{
					Platform: o.Platform,
					Size:     capSize,
					Muted:    o.Disabled,
				}).AccessHidden(true)
			})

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
			bg := tok.Surface.Inset
			edge := tok.Border.Control
			if !o.Disabled {
				if triggerHovered {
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
			bar.Background(bg).BorderColor(edge)
			if triggerFocused && !o.Disabled {
				tok.ApplyFocusRingRadius(bar, t.Radius, false)
			}
		}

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
					ui.Text(c, noteText).FontSize(theme.FontCaption).TextColor(tone).MinWidth(0)
				})
			}
		}
	})
	return outer
}
