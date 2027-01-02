package goal

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Status reports the host-owned lifecycle state of a long-running /goal
// task. Inactive is the zero value and hides the trigger by default.
type Status uint8

const (
	// Inactive means no goal is currently active.
	Inactive Status = iota
	// Active means the host is actively pursuing the goal.
	Active
	// Paused means automatic goal continuation is paused and can be resumed.
	Paused
	// Completed means the host marked the goal as achieved.
	Completed
	// Stopped means the goal ended before completion or was canceled.
	Stopped
	// Blocked means the goal cannot progress without user intervention.
	// The host supplies the reason in Options.Summary.
	Blocked
)

// State retains presentation state for one mounted Popover instance.
// Retain one State per window/session.
type State struct {
	open *ui.Signal[bool]
	// Open reports whether the goal popover is currently open; call Refresh after direct edits.
	Open    bool
	trigger ui.Element
}

// Dismiss closes the goal control popover while keeping the state reusable.
// Safe on a nil receiver and idempotent.
func (s *State) Dismiss() {
	if s == nil {
		return
	}
	s.Open = false
	if s.open != nil {
		s.open.Set(false)
	}
}

// SetOpen updates whether the goal control popover is open on the window thread.
func (s *State) SetOpen(open bool) {
	if s == nil || s.Open == open {
		return
	}
	s.Open = open
	if s.open != nil {
		s.open.Set(open)
	}
}

// Refresh publishes a direct change to Open.
func (s *State) Refresh() {
	if s != nil && s.open != nil {
		s.open.Set(s.Open)
	}
}

// Options configures Popover. All status, metrics, and execution
// transitions stay host-owned; Popover only presents the active goal and
// emits pause, resume, cancel, or clear intents. BudgetRatio is a fraction in [0, 1].
// Disable Popover with native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type Options struct {
	// Status supplies the current host-owned Status lifecycle stage.
	Status func() Status
	// ShowWhenInactive shows a disabled trigger while Status returns Inactive.
	ShowWhenInactive bool
	// Title is the concise goal heading displayed in the popover and trigger tooltip.
	Title prop.Text
	// Summary supplies an optional multi-line status summary rendered inside the popover body.
	Summary prop.Text
	// Elapsed supplies the caller-formatted elapsed runtime readout.
	Elapsed prop.Text
	// Rounds supplies the caller-formatted round or iteration count readout.
	Rounds prop.Text
	// Usage supplies the caller-formatted token or budget usage readout.
	Usage prop.Text
	// BudgetRatio supplies the normalized [0, 1] budget consumption fraction for the progress indicator.
	BudgetRatio prop.Float64
	// OnPause is invoked when the user activates the pause action while active; nil hides the button.
	OnPause func()
	// OnResume is invoked when the user resumes a paused or blocked goal; nil hides the button.
	OnResume func()
	// OnCancel is invoked when the user activates the stop/cancel action; nil hides the button.
	OnCancel func()
	// OnClear is invoked when the user dismisses or clears a completed or stopped goal; nil hides the button.
	OnClear func()
}

func readGoalStatus(fn func() Status) Status {
	if fn == nil {
		return Inactive
	}
	return fn()
}

func readGoalBudget(fn func() float64) float64 {
	if fn == nil {
		return 0
	}
	return fn()
}

// Popover renders a calm, non-spinning status pill and upward control
// popover for an active, paused, blocked, completed, or stopped /goal run. A nil state hides
// the trigger. Inactive collapses Open and hides the trigger unless
// ShowWhenInactive is set. To switch owners, wrap Popover in
// ui.DynamicOn keyed by the active *State.
func Popover(state *State, o Options) ui.Element {
	host := ui.Column().Style(style.MinWidth(0))
	gate := composerface.ObserveHostGate(host)
	host.Children(func() {
		if state == nil {
			return
		}
		state.open = composerface.PopupFlag(&state.Open)
		open := state.open
		ui.OnCleanup(func() {
			if state.open == open {
				state.open = nil
				state.Dismiss()
				state.trigger = ui.Element{}
			}
		})
		ui.Watch(func() bool {
			return open.Get() && (gate.Unavailable.Get() || readGoalStatus(o.Status) == Inactive)
		}, func(off, _ bool) {
			if off {
				state.Dismiss()
			}
		})
		read := func() Status { return readGoalStatus(o.Status) }
		build := func(status *ui.Memo[Status]) {
			renderGoal(state, o, status, gate.Tokens, func() bool {
				return state.open == open && read() != Inactive && !gate.InputBlocked()
			})
		}
		if o.ShowWhenInactive {
			status := ui.NewMemo(read)
			ui.DynamicOn(func() bool { return status.Get() == Inactive }, func(bool) { build(status) })
		} else {
			mount.StatusEntry(host, read, Inactive, build)
		}
	})
	return host
}

func renderGoal(state *State, o Options, status *ui.Memo[Status], tokens ui.Reader[*theme.Tokens], enabled func() bool) {
	c := ui.Current()
	goalLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalLabel", nil) }
	statusText := func() string { return goalStatusLabelIn(c, status.Get()) }
	tone := func() theme.Tone { return goalStatusTone(*tokens.Get(), status.Get()) }
	accentCol := func() style.Color { return tone().Text }
	title := func() string { return strings.TrimSpace(prop.ReadText(o.Title)) }
	desc := func() string {
		v := title()
		st := statusText()
		if v == "" {
			return st
		}
		if st == "" {
			return v
		}
		return st + " · " + v
	}
	tooltip := func() string {
		gl := goalLabel()
		if text := desc(); text != "" {
			return gl + " · " + text
		}
		return gl
	}

	trigger := button.IconButton(ui.Untrack(goalLabel), icons.Goal(), button.Style{
		Variant: button.Quiet,
		Size:    button.Compact,
	}).Ref(&state.trigger).Style(style.Size(24, 24)).Style(style.MinHeight(24)).Style(style.Padding(0)).
		Label(goalLabel).Description(desc).Tooltip(tooltip)

	if status.Peek() != Inactive {
		trigger.Disabled(c.WindowHidden().Get).HasPopup(ui.PopupDialog).Expanded(state.open)
	} else {
		trigger.Disabled(true).TabStop(false)
	}

	// Clear the button's press transition so hiding the window stops all tracks.
	trigger.Style(ui.Animate(nil), motion.Animate(motion.ColorTransition(theme.DurationFast), c.WindowHidden().Get), style.Dynamic(func() style.Attr {
		status := status.Get()
		tok := tokens.Get()
		var face style.Attr
		ink := tok.Text.Muted
		switch status {
		case Active, Blocked:
			face = tok.ToneInteractiveStyle(tone(), false)
			ink = accentCol()
		case Completed:
			ink = accentCol()
		case Paused:
			bg, edge := tok.Surface.Subtle, tok.Border.Control
			if state.open.Get() {
				bg, edge = tok.Surface.Hover, tok.Border.Strong
			}
			face = style.Of(style.BorderWidth(1), style.BorderColor(edge), style.Background(bg),
				style.Hover(style.Background(tok.RestingSurface(tok.Surface.Hover)), style.BorderColor(tok.Border.Strong)))
		}
		return style.Of(face, tok.CompactControlStyle(status != Inactive, state.open.Get()), style.TextColor(ink))
	}))
	composerface.BindOLEDFocus(tokens, trigger)

	if status.Peek() == Inactive {
		return
	}

	mount.IgnoreInheritedRepeat(trigger)
	var revision uint64
	ui.Watch(status.Get, func(Status, Status) { revision++ })
	blocked := mount.GuardTargetRelease(trigger, func() func() bool {
		phase, start := status.Peek(), revision
		return func() bool { return revision == start && readGoalStatus(o.Status) == phase }
	})
	trigger.OnClick(func() {
		if !blocked() && enabled() {
			state.open.Set(!state.open.Peek())
		}
	})
	available := composerface.WatchPickerAnchor(trigger, state.open, func() { state.Dismiss() })
	guard := func() bool { return enabled() && available() }
	restoreTriggerFocus := func(open *ui.Signal[bool]) {
		c.Post(func() {
			if state.open == open && !state.Open && enabled() && state.trigger.Valid() &&
				!c.FocusInOverlay() && !c.Root().FocusWithin() && !c.FocusTakesText() {
				state.trigger.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}

	panelWidthFor := func(w float32) float32 {
		return min(float32(344), max(float32(220), w-24))
	}

	surface.PopoverWith(trigger, state.open, surface.PopoverOptions{
		Label:     goalLabel,
		Role:      ui.RoleDialog,
		Placement: surface.PlacementAboveEnd,
		Width:     panelWidthFor(c.Size().Peek().Width),
		MaxHeight: 380,
		NoPadding: true,
		Configure: func(panel ui.Element) {
			panel.Style(style.Width(func() float32 {
				return panelWidthFor(c.Size().Get().Width)
			}))
		},
	}, func() {
		root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(0)).
			Focusable().TabStop(false).FocusRing(false).AutoFocus()
		dismiss := func() {
			if guard() {
				open := state.open
				state.Dismiss()
				restoreTriggerFocus(open)
			}
		}
		root.OnShortcut(0, ui.KeyEscape, dismiss)
		border := style.BorderColor(func() style.Color { return tokens.Get().Border.Subtle })
		root.Children(func() {
			// Header: icon + Goal + status pill + close
			ui.Row().
				Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(10, 14),
					style.Gap(8), style.Align(style.Center), border, style.BorderWidth(0, 0, 1, 0)).
				Children(func() {
					ui.Icon(icons.Goal()).Style(style.Width(14), style.Height(14), style.TextColor(accentCol), style.NoShrink(true)).AccessHidden(true)
					ui.Text(goalLabel).Style(paintutil.BodySize(tokens), style.FontWeight(600), style.SingleLine(true), style.NoShrink(true))
					tag.Tag(statusText, tag.Options{
						Tone:  func() tag.Tone { return tag.Neutral },
						Size:  tag.Micro,
						Pill:  true,
						Color: func() style.Color { return composerface.TagMark(tokens.Get(), tone()) },
					}).Style(
						style.Height(20),
						style.Padding(0, 7),
						style.BorderWidth(1),
						style.Background(func() style.Color { return tone().Surface }),
						style.BorderColor(func() style.Color { return tone().Border }),
					)
					ui.Spacer().Style(style.MinWidth(4))

					closeBtn := button.IconButton(i18n.Live(c, "composerGoalClose"), icons.X(), button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					}).Style(style.Size(24, 24))
					mount.BindGuardedClick(closeBtn, guard, dismiss)
				})

			// Body: goal text + optional summary + optional metrics & budget bar
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(12, 14), style.Gap(10)).Children(func() {
				ui.Show(func() bool { return title() != "" }, func() {
					ui.Text(title).Style(paintutil.BodySize(tokens), style.FontWeight(500), paintutil.PrimaryText(tokens)).Selectable()
				})
				summary := func() string { return strings.TrimSpace(prop.ReadText(o.Summary)) }
				ui.Show(func() bool { return summary() != "" }, func() {
					ui.Text(summary).Style(paintutil.MutedCaption(tokens)).Selectable()
				})
				metrics := func() bool {
					return prop.ReadText(o.Elapsed) != "" || prop.ReadText(o.Rounds) != "" || prop.ReadText(o.Usage) != ""
				}
				ui.Show(metrics, func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12)).Children(func() {
						renderGoalMetric(tokens, func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalMetricElapsed", nil) }, func() string { return prop.ReadText(o.Elapsed) })
						renderGoalMetric(tokens, func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalMetricRounds", nil) }, func() string { return prop.ReadText(o.Rounds) })
						renderGoalMetric(tokens, func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalMetricUsage", nil) }, func() string { return prop.ReadText(o.Usage) })
					})
				})
				ui.Show(func() bool { return readGoalBudget(o.BudgetRatio) > 0 }, func() {
					ratio := func() float32 { return float32(math.Max(0, math.Min(1, readGoalBudget(o.BudgetRatio)))) }
					color := func() style.Color {
						tok := tokens.Get()
						if ratio() >= .85 {
							return tok.Status.Danger.Mark
						}
						if ratio() >= .65 {
							return tok.Status.Warning.Mark
						}
						return tok.Status.Info.Mark
					}
					ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
							ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalBudgetLabel", nil) }).
								Style(paintutil.MutedCaption(tokens), style.SingleLine(true))
							ui.Text(func() string { return fmt.Sprintf("%.0f%%", ratio()*100) }).
								Style(paintutil.MutedCaption(tokens), style.FontWeight(500), style.FontFeatures("tnum"), style.SingleLine(true))
						})
						ui.Box().Style(
							style.Width(style.Fill),
							style.Height(4),
							paintutil.MicroRadius(tokens),
							style.Background(func() style.Color { return tokens.Get().Border.Subtle }),
						).Children(func() {
							ui.Box().Style(
								style.Dynamic(func() style.Attr { return style.Width(style.Percent(ratio() * 100)) }),
								style.Height(4),
								paintutil.MicroRadius(tokens),
								style.Background(color),
							)
						})
					})
				})
			})

			var clicks mount.RowClicks[ui.Element]
			mount.KeyedInt(func() int { return int(status.Get()) }, func(code int) {
				status := Status(code)
				renderGoalActions(root, state, o, status, func() bool {
					if !guard() {
						return false
					}
					matches := false
					pending := ui.Untrack(func() bool {
						return ui.IsPending(func() { matches = readGoalStatus(o.Status) == status })
					})
					return matches && !pending
				}, border, &clicks, restoreTriggerFocus)
			})
		})
	})
}

func renderGoalActions(root ui.Element, state *State, o Options, status Status, guard func() bool, border style.Attr, clicks *mount.RowClicks[ui.Element], restoreTriggerFocus func(*ui.Signal[bool])) {
	resumable := status == Paused || status == Blocked
	cancel := (status == Active || resumable) && o.OnCancel != nil
	pause := status == Active && o.OnPause != nil
	resume := resumable && o.OnResume != nil
	clearGoal := (status == Completed || status == Stopped) && o.OnClear != nil
	if !pause && !resume && !cancel && !clearGoal {
		return
	}

	c := ui.Current()
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Padding(8, 14, 10, 14), style.Gap(8),
		style.Align(style.Center), style.Justify(style.End), border, style.BorderWidth(1, 0, 0, 0)).
		Children(func() {
			handoff := mount.HandoffOnRemoval{Target: root, PreventScroll: true}
			action := func(key string, icon func() *ui.SVG, variant button.Variant, fn func()) {
				btn := button.Button(i18n.Live(c, key), button.Options{
					Icon: icon, Style: button.Style{Variant: variant, Size: button.Small},
				}).Style(style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.Shrink(1)).TooltipTruncated()
				handoff.Watch(btn)
				blocked := mount.GuardTargetRelease(btn, func() func() bool {
					// guard checks the phase captured when this panel was mounted.
					startOK := guard()
					return func() bool { return startOK && guard() }
				})
				click := clicks.Guard(btn, btn, func() bool {
					fn()
					return true
				})
				btn.OnKey(mount.RepeatActivation).OnClick(func() {
					if !blocked() && guard() {
						click()
					}
				})
			}
			if cancel {
				action("composerGoalCancel", icons.Square, button.Danger, func() {
					open := state.open
					state.Dismiss()
					o.OnCancel()
					// Return focus only if the host left this goal mounted.
					restoreTriggerFocus(open)
				})
			}
			if pause {
				action("composerGoalPause", icons.Pause, button.Neutral, o.OnPause)
			}
			if resume {
				action("composerGoalResume", icons.Play, button.Primary, o.OnResume)
			}
			if clearGoal {
				action("composerGoalClear", nil, button.Quiet, func() { state.Dismiss(); o.OnClear() })
			}
		})
}

func renderGoalMetric(tokens ui.Reader[*theme.Tokens], label, value func() string) {
	ui.Show(func() bool { return value() != "" }, func() {
		ui.Column().Style(style.Gap(2), style.MinWidth(0), style.MaxWidth(style.Percent(100))).Children(func() {
			ui.Text(label).Style(composerface.MicroStyle(tokens), style.SingleLine(true))
			ui.Text(value).Style(paintutil.CaptionSize(tokens), style.FontWeight(500), style.FontFeatures("tnum"), paintutil.PrimaryText(tokens), style.SingleLine(true)).TooltipTruncated()
		})
	})
}

func goalStatusLabelIn(c *ui.Context, st Status) string {
	loc := i18n.ResolveLocaleIn(c)
	switch st {
	case Active:
		return i18n.TextFor(loc, "composerGoalStatusActive", nil)
	case Paused:
		return i18n.TextFor(loc, "composerGoalStatusPaused", nil)
	case Blocked:
		return i18n.TextFor(loc, "composerGoalStatusBlocked", nil)
	case Completed:
		return i18n.TextFor(loc, "composerGoalStatusCompleted", nil)
	case Stopped:
		return i18n.TextFor(loc, "composerGoalStatusStopped", nil)
	default:
		return ""
	}
}

func goalStatusTone(tok theme.Tokens, st Status) theme.Tone {
	switch st {
	case Active:
		return tok.Status.Info
	case Blocked:
		return tok.Status.Warning
	case Completed:
		return tok.Status.Success
	default:
		return tok.Status.Neutral
	}
}
