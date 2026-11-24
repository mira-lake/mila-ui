package shortcut

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	// ConflictFunc supplies custom host conflict detection. Returning non-nil holds the candidate
	// until the user chooses "Use anyway" or "Keep current".
	ConflictFunc func(candidate Chord, selfID, selfScope string) *Conflict
	// Bindings supplies existing bindings for built-in scope-aware conflict checks when ConflictFunc is nil.
	Bindings []Binding
	// ScopesOverlap customizes whether two Scope strings can collide when checking Bindings.
	// When nil, global scopes ("", "Always", "always", "global", "*") overlap every scope and identical non-empty scopes overlap.
	ScopesOverlap func(scopeA, scopeB string) bool
	// OnChange runs after a shortcut is recorded, confirmed over a conflict, cleared, or reset.
	OnChange func(ChangeDetail)
}

// ScopesCollide reports the default scope-overlap rule used when RecorderOptions.ScopesOverlap is nil.
// Global scopes ("", "Always", "always", "global", "*") overlap all scopes, and identical scope strings overlap.
func ScopesCollide(scopeA, scopeB string) bool {
	a := strings.TrimSpace(scopeA)
	b := strings.TrimSpace(scopeB)
	if isGlobalScope(a) || isGlobalScope(b) {
		return true
	}
	return strings.EqualFold(a, b)
}

func isGlobalScope(scope string) bool {
	return scope == "" || scope == "*" || strings.EqualFold(scope, "always") || strings.EqualFold(scope, "global")
}

func resolveConflict(candidate Chord, o RecorderOptions) *Conflict {
	if candidate.IsZero() {
		return nil
	}
	if o.ConflictFunc != nil {
		return o.ConflictFunc(candidate, o.BindingID, o.Scope)
	}
	if len(o.Bindings) == 0 {
		return nil
	}
	overlap := o.ScopesOverlap
	if overlap == nil {
		overlap = ScopesCollide
	}
	for _, b := range o.Bindings {
		if o.BindingID != "" && b.ID == o.BindingID {
			continue
		}
		if b.Chord.IsZero() || !b.Chord.Equal(candidate) {
			continue
		}
		if overlap(o.Scope, b.Scope) {
			return &Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope}
		}
	}
	return nil
}

func commitRecorderChange(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions, next Chord, reason ChangeReason, conflict *Conflict) {
	next = next.Normalized()
	prev := *value
	*value = next
	state.Cancel()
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

// ConflictBanner renders the full-width inline confirmation alert when state.HasConflict() is true.
// Multi-column settings rows can set RecorderOptions.HideConflictBanner and place ConflictBanner
// as a row-level footer spanning both label and shortcut columns.
func ConflictBanner(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	var fallbackChord Chord
	if value == nil {
		value = &fallbackChord
	}
	var fallbackState RecorderState
	if state == nil {
		state = &fallbackState
	}
	if state.HasConflict() && (o.Disabled || c.WindowHidden()) {
		state.Cancel()
	}
	if !state.HasConflict() {
		empty := ui.Box(c).Size(0, 0).AccessHidden(true)
		*ui.Local(empty, "mila-shortcut-banner-visible", func() bool { return false }) = false
		mount.Bind(c, empty, "mila-shortcut-conflict-banner", (*RecorderState)(nil), nil)
		return empty
	}
	return renderConflictBanner(c, value, state, o)
}

func renderConflictBanner(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	t := c.Theme()
	tok := theme.TokensFor(t)
	cand := state.Candidate()
	conf, _ := state.Conflict()
	msg := conflictText(c, conf)
	padY, padX := float32(8), float32(12)
	if o.Size == button.Small {
		padY, padX = 6, 10
	}
	banner := ui.Row(c).
		FillWidth().
		MaxWidthPercent(100).
		MinWidth(0).
		Wrap().
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(8).
		Padding(padY, padX).
		Radius(t.Radius).
		Background(tok.Status.Warning.Surface).
		Border(1, tok.Status.Warning.Border).
		Role(ui.RoleAlert)

	shown := ui.Local(banner, "mila-shortcut-banner-visible", func() bool { return false })
	hasBounds := banner.Bounds().W > 0 && banner.Bounds().H > 0
	hiddenRoute := *shown && !hasBounds
	if hiddenRoute {
		*shown = false
	} else if hasBounds {
		*shown = true
	}
	if banner.IsDisabled() || hiddenRoute {
		state.Cancel()
		*shown = false
		mount.Bind(c, banner, "mila-shortcut-conflict-banner", (*RecorderState)(nil), nil)
		return banner.Hidden(true)
	}
	mount.Bind(c, banner, "mila-shortcut-conflict-banner", state, func(s *RecorderState) {
		if s.HasConflict() {
			s.Cancel()
		}
	})
	if banner.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		state.cancelWithEscape(true)
	}

	banner.Children(func() {
		ui.Column(c).Grow(1).MinWidth(180).MaxWidthPercent(100).Gap(4).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, icons.TriangleAlert()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Status.Warning.Text).Shrink(0).AccessHidden(true)
				Keys(c, cand, KeysOptions{Platform: o.Platform, Size: CapSmall})
			})
			ui.Text(c, msg).FontSize(theme.FontCaption).TextColor(tok.Status.Warning.Text).FillWidth().MinWidth(0)
		})
		ui.Row(c).Shrink(0).Wrap().AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
			c.Key("use-anyway")
			useLabel := i18n.Text(c, "shortcutUseAnyway", nil)
			button.Button(c, useLabel, button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: o.ReduceMotion},
			}).OnClick(func() {
				conflictCopy := conf
				commitRecorderChange(c, value, state, o, cand, ChangeUseAnyway, &conflictCopy)
				state.focusTrigger = true
			})
			c.Key("cancel-conflict")
			keepLabel := i18n.Text(c, "shortcutKeepCurrent", nil)
			button.Button(c, keepLabel, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion},
			}).OnClick(func() {
				state.Cancel()
				state.focusTrigger = true
			})
		})
	})
	return banner
}

// Recorder renders a focusable shortcut recorder control and returns its outer group element.
// Key before calling when used inside dynamic lists. Keep value and state in caller-owned storage.
func Recorder(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	var fallbackChord Chord
	if value == nil {
		value = &fallbackChord
	}
	var fallbackState RecorderState
	if state == nil {
		state = &fallbackState
	}

	current := value.Normalized()
	*value = current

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
	if m.state != state {
		m.Close()
	}
	if state.mount == nil {
		m.state = state
		state.mount = m
	} else if state.mount != m {
		// An accidental second mount cannot mutate the active owner's state.
		state = &fallbackState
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
	windowHidden := c.WindowHidden()
	if o.Disabled || windowHidden || hiddenRoute {
		state.Cancel()
	}
	if state.notice == NoticeReservedSystem || state.notice == NoticeReservedBrowser {
		state.applyReservedNotice(current, o.Platform, o.SuppressReservedWarning)
	}

	commitChange := func(next Chord, reason ChangeReason, conflict *Conflict) {
		commitRecorderChange(c, value, state, o, next, reason, conflict)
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
		c.Key("bar")
		bar := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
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
			btn.OnClick(func() {
				commitChange(Chord{}, ChangeCleared, nil)
				state.focusTrigger = true
			})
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
			btn.OnClick(func() {
				commitChange(o.ResetValue, ChangeReset, nil)
				state.focusTrigger = true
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

		bar.Children(func() {
			if leadingActions && !o.Disabled {
				if state.recording {
					renderCancelRecButton()
				} else if !o.HideActionButtons {
					if o.HasReset && !value.Equal(o.ResetValue) {
						renderResetButton()
					}
					if o.Clearable && !value.IsZero() {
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
				case value.IsZero():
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
				hasBounds := trigger.Bounds().W > 0 && trigger.Bounds().H > 0
				if state.justStarted {
					state.justStarted = false
					state.armedLayout = hasBounds
					if !trigger.Focused() && !o.Disabled {
						trigger.Focus()
					}
				} else if !trigger.Focused() || trigger.FocusLeft() || (state.armedLayout && !hasBounds) {
					state.Cancel()
					wasRecording = false
				} else if hasBounds {
					state.armedLayout = true
				}
			}

			clicked := trigger.Clicked()
			if !o.Disabled && !windowHidden && !state.recording && clicked {
				state.Start()
				state.justStarted = false
				state.focusTrigger = false
				state.armedLayout = trigger.Bounds().W > 0 && trigger.Bounds().H > 0
				trigger.Focus()
				c.Announce(i18n.Text(c, "shortcutRecordingAnnounce", nil))
			}

			if !o.Disabled {
				if state.recording {
					// Claim every recordable key chord on the trigger as soon as recording starts
					// (including the frame that armed recording) so immediate next-key chords beat
					// window shortcuts and dialog Escape handlers. Plain Tab and Shift+Tab remain
					// unclaimed so keyboard users can always tab away to cancel.
					var captured bool
					var capMods ui.Modifiers
					var capKey ui.Key
					if wasRecording && state.fallbackChord.Key != ui.KeyUnknown {
						captured = true
						capMods = state.fallbackChord.Modifiers
						capKey = state.fallbackChord.Key
						state.fallbackChord = Chord{}
					}
					stoppedAt := 0
					if !captured {
						stoppedAt = len(recordableChords)
						for idx, ch := range recordableChords {
							matched := trigger.Shortcut(ch.Modifiers, ch.Key)
							if !matched || !wasRecording || c.ShortcutRepeated() {
								continue
							}
							// Keep named keys claimed during composition, especially Enter.
							if state.composing && (ch.Modifiers != 0 || ch.Key != ui.KeyEscape) {
								continue
							}
							captured = true
							capMods = ch.Modifiers
							capKey = ch.Key
							stoppedAt = idx + 1
							break
						}
					}
					if captured {
						switch {
						case capMods == 0 && capKey == ui.KeyEscape:
							state.cancelWithEscape(false)
						case capMods == 0 && (capKey == ui.KeyBackspace || capKey == ui.KeyDelete) && o.Clearable:
							commitChange(Chord{}, ChangeCleared, nil)
						default:
							candidate := NewChord(capMods, capKey)
							if !candidate.IsZero() {
								if !o.AllowSingleKey && !candidate.HasModifier() && !IsFunctionKey(candidate.Key) {
									state.notice = NoticeModifierRequired
									c.Announce(i18n.Text(c, "shortcutModifierRequired", nil))
								} else if conflict := resolveConflict(candidate, o); conflict != nil && !candidate.Equal(*value) {
									state.Cancel()
									state.pending = candidate
									state.conflict = *conflict
									state.notice = NoticeNone
									c.Announce(conflictText(c, *conflict))
								} else {
									commitChange(candidate, ChangeRecorded, nil)
								}
							}
						}
					}
					if state.recording {
						for _, ch := range recordableChords[stoppedAt:] {
							trigger.Shortcut(ch.Modifiers, ch.Key)
						}
						recState := state
						trigger.InputMethod(false)
						trigger.ObserveInput(func(ev ui.InputEvent) {
							switch ev.Kind {
							case ui.InputCompose:
								recState.composing = ev.Text != ""
							case ui.InputText:
								recState.composing = false
							}
						})
						trigger.HandleInput(func(ev ui.InputEvent) bool {
							if !recState.recording || recState.composing || ev.Kind != ui.InputKeyDown || ev.Repeat {
								return false
							}
							// Named keys flow through trigger.Shortcut so focused-chain shortcuts
							// beat OnWindowShortcut and Dialog OverlayShortcut(Escape) while Tab moves focus.
							if ev.Key != ui.KeyUnknown {
								return false
							}
							chord, ok := EventChord(ev)
							if !ok {
								return false
							}
							recState.fallbackChord = chord
							return true
						})
					}
				} else {
					if o.Clearable && !value.IsZero() && trigger.Focused() {
						if (trigger.Shortcut(0, ui.KeyBackspace) || trigger.Shortcut(0, ui.KeyDelete)) && !c.ShortcutRepeated() {
							commitChange(Chord{}, ChangeCleared, nil)
						}
					}
				}
			}

			triggerHovered = trigger.Hovered()
			triggerFocused = trigger.Focused()

			// Resolve current visual state after handling clicks and shortcuts in the same frame.
			activeCurrent := *value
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
						dot.Draw(func(p *ui.Painter, r ui.Rect) {
							alpha := float32(1)
							if animatePulse {
								const cycle = 1000 * time.Millisecond
								phase := float64(p.Now().UnixMilli()%cycle.Milliseconds()) / float64(cycle.Milliseconds())
								alpha = float32(0.42 + 0.58*(0.5-0.5*math.Cos(phase*2*math.Pi)))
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
		}

		// The group owns Escape while any of its controls has focus. A detached
		// footer also claims Escape for its own buttons.
		if state.HasConflict() {
			if outer.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
				state.cancelWithEscape(true)
			}
		} else if state.escapeHeld {
			// Repeats from the press that canceled capture or a conflict must
			// not dismiss the enclosing overlay as soon as the recorder is idle.
			state.escapeHeld = c.KeyDown(ui.KeyEscape)
			if state.escapeHeld {
				outer.Shortcut(0, ui.KeyEscape)
			}
		}
		if state.HasConflict() && !o.HideConflictBanner {
			c.Key("conflict")
			renderConflictBanner(c, value, state, o)
		} else if !state.HasConflict() && state.Notice() != NoticeNone {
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

func conflictText(c *ui.Context, conf Conflict) string {
	action := strings.TrimSpace(conf.Label)
	if action == "" {
		action = conf.ID
	}
	scope := strings.TrimSpace(conf.Scope)
	if scope != "" && !isGlobalScope(scope) {
		return i18n.Text(c, "shortcutConflictScope", map[string]any{"action": action, "scope": scope})
	}
	return i18n.Text(c, "shortcutConflict", map[string]any{"action": action})
}
