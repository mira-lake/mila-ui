package composer

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// GoalStatus reports the host-owned lifecycle state of a long-running /goal
// task. GoalInactive is the zero value and hides the trigger completely so
// starting a goal remains driven by the standard /goal command.
type GoalStatus uint8

const (
	// GoalInactive means no goal is currently active; GoalPopover renders nothing.
	GoalInactive GoalStatus = iota
	// GoalActive means the host is actively pursuing the goal.
	GoalActive
	// GoalPaused means automatic goal continuation is paused and can be resumed.
	GoalPaused
	// GoalCompleted means the host marked the goal as achieved.
	GoalCompleted
	// GoalStopped means the goal ended before completion or was canceled.
	GoalStopped
)

// GoalState retains presentation state for one mounted GoalPopover instance.
// Retain one GoalState per window/session.
type GoalState struct {
	open *ui.Signal[bool]
	// Open reports whether the goal popover is currently open; call Refresh after direct edits.
	Open    bool
	trigger ui.Element
}

// Dismiss closes the goal control popover while keeping the state reusable.
// Safe on a nil receiver and idempotent.
func (s *GoalState) Dismiss() {
	if s == nil {
		return
	}
	s.Open = false
	if s.open != nil {
		s.open.Set(false)
	}
}

// SetOpen updates whether the goal control popover is open on the window thread.
func (s *GoalState) SetOpen(open bool) {
	if s == nil || s.Open == open {
		return
	}
	s.Open = open
	if s.open != nil {
		s.open.Set(open)
	}
}

// Refresh publishes a direct change to Open.
func (s *GoalState) Refresh() {
	if s != nil && s.open != nil {
		s.open.Set(s.Open)
	}
}

// GoalOptions configures GoalPopover. All status, metrics, and execution
// transitions stay host-owned; GoalPopover only presents the active goal and
// emits pause, resume, cancel, or clear intents. BudgetRatio is a fraction in [0, 1].
// Disable GoalPopover with native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type GoalOptions struct {
	// Status supplies the current host-owned GoalStatus lifecycle stage.
	Status func() GoalStatus
	// ShowWhenInactive keeps the goal trigger rendered even while Status returns GoalInactive.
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
	// OnResume is invoked when the user activates the resume action while paused; nil hides the button.
	OnResume func()
	// OnCancel is invoked when the user activates the stop/cancel action; nil hides the button.
	OnCancel func()
	// OnClear is invoked when the user dismisses or clears a completed or stopped goal; nil hides the button.
	OnClear func()
}

func readGoalStatus(fn func() GoalStatus) GoalStatus {
	if fn == nil {
		return GoalInactive
	}
	return fn()
}

func readGoalBudget(fn func() float64) float64 {
	if fn == nil {
		return 0
	}
	return fn()
}

// GoalPopover renders a calm, non-spinning status pill and upward control
// popover for an active, paused, completed, or stopped /goal run. When state is
// nil or Status reports GoalInactive with ShowWhenInactive false, GoalPopover
// collapses Open and hides the trigger. To switch owners, wrap GoalPopover in
// ui.DynamicOn keyed by the active *GoalState.
func GoalPopover(state *GoalState, o GoalOptions) ui.Element {
	host := ui.Column().Style(style.MinWidth(0))
	gate := observeHostGate(host)
	host.Children(func() {
		if state == nil {
			return
		}
		state.open = popupFlag(&state.Open)
		open := state.open
		ui.OnCleanup(func() {
			if state.open == open {
				state.open = nil
				state.Dismiss()
				state.trigger = ui.Element{}
			}
		})
		ui.Watch(func() bool {
			return gate.unavailable.Get() || readGoalStatus(o.Status) == GoalInactive
		}, func(off, _ bool) {
			if off {
				state.Dismiss()
			}
		})
		mount.KeyedInt(func() int {
			return int(readGoalStatus(o.Status))
		}, func(statusCode int) {
			st := GoalStatus(statusCode)
			if st == GoalInactive && !o.ShowWhenInactive {
				return
			}
			renderGoal(state, o, st, func() bool {
				return state.open == open && ui.Untrack(func() GoalStatus { return readGoalStatus(o.Status) }) == st && !gate.inputBlocked()
			})
		})
	})
	return host
}

func renderGoal(state *GoalState, o GoalOptions, status GoalStatus, enabled func() bool) {
	c := ui.Current()
	goalLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalLabel", nil) }
	statusText := func() string { return goalStatusLabelIn(c, status) }
	tokens := theme.TokensOf()
	tone := func() theme.Tone { return goalStatusTone(*tokens.Get(), status) }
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
		Label(goalLabel).Description(desc).Tooltip(tooltip).Disabled(c.WindowHidden().Get)

	if status != GoalInactive {
		trigger.HasPopup(ui.PopupDialog).Expanded(state.open)
	}

	trigger.Style(style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		var face style.Attr
		ink := tok.Text.Muted
		switch status {
		case GoalActive:
			face = tok.ToneInteractiveStyle(tone(), false)
			ink = accentCol()
		case GoalCompleted:
			ink = accentCol()
		case GoalPaused:
			bg, edge := tok.Surface.Subtle, tok.Border.Control
			if state.open.Get() {
				bg, edge = tok.Surface.Hover, tok.Border.Strong
			}
			face = style.Of(style.BorderWidth(1), style.BorderColor(edge), style.Background(bg),
				style.Hover(style.Background(tok.RestingSurface(tok.Surface.Hover)), style.BorderColor(tok.Border.Strong)))
		}
		return style.Of(face, tok.CompactControlStyle(status != GoalInactive, state.open.Get()), style.TextColor(ink))
	}))
	bindOLEDFocus(tokens, trigger)

	if status == GoalInactive {
		return
	}

	mount.BindGuardedClick(trigger, enabled, func() {
		state.open.Set(!state.open.Peek())
	})
	available := overlay.WatchAnchor(trigger, state.open, func() { state.Dismiss() })
	guard := func() bool { return enabled() && available() }
	if available == nil {
		trigger.Expanded(false)
		return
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
				state.Dismiss()
				state.trigger.Focus()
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
						Color: func() style.Color { return tagMark(tokens.Get(), tone()) },
					}).Style(
						style.Height(20),
						style.Padding(0, 7),
						style.BorderWidth(1),
						style.Background(func() style.Color { return tone().Surface }),
						style.BorderColor(func() style.Color { return tone().Border }),
					)
					ui.Spacer().Style(style.MinWidth(4))

					closeLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerGoalClose", nil) }
					closeBtn := button.IconButton(ui.Untrack(closeLabel), icons.X(), button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					}).Label(closeLabel).Style(style.Size(24, 24))
					mount.BindGuardedClick(closeBtn, guard, dismiss)
				})

			// Body: goal text + optional summary + optional metrics & budget bar
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(12, 14), style.Gap(10)).Children(func() {
				ui.Show(func() bool { return title() != "" }, func() {
					ui.Text(title).Style(paintutil.BodySize(tokens), style.FontWeight(500), paintutil.PrimaryText(tokens)).Selectable()
				})
				summary := func() string { return strings.TrimSpace(prop.ReadText(o.Summary)) }
				ui.Show(func() bool { return summary() != "" }, func() {
					ui.Text(summary).Style(captionStyle(tokens)).Selectable()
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
								Style(captionStyle(tokens), style.SingleLine(true))
							ui.Text(func() string { return fmt.Sprintf("%.0f%%", ratio()*100) }).
								Style(captionStyle(tokens), style.FontWeight(500), style.FontFeatures("tnum"), style.SingleLine(true))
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

			// Footer actions: Pause/Resume + Cancel or Clear
			hasActions := (status == GoalActive && (o.OnPause != nil || o.OnCancel != nil)) ||
				(status == GoalPaused && (o.OnResume != nil || o.OnCancel != nil)) ||
				((status == GoalCompleted || status == GoalStopped) && o.OnClear != nil)
			if hasActions {
				ui.Row().
					Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 14, 10, 14), style.Gap(8),
						style.Align(style.Center), style.Justify(style.End), border, style.BorderWidth(1, 0, 0, 0)).
					Children(func() {
						guardPhase := func(btn ui.Element, fn func()) {
							blocked := mount.GuardTargetRelease(btn, func() func() bool {
								startStatus := ui.Untrack(func() GoalStatus { return readGoalStatus(o.Status) })
								startOK := guard()
								return func() bool {
									return startOK && guard() && ui.Untrack(func() GoalStatus { return readGoalStatus(o.Status) }) == startStatus
								}
							})
							btn.OnClick(func() {
								if !blocked() && guard() {
									fn()
								}
							})
						}
						switch status {
						case GoalActive:
							if o.OnPause != nil {
								pauseBtn := button.Button(i18n.Live(c, "composerGoalPause"), button.Options{
									Icon: icons.Pause,
									Style: button.Style{
										Variant: button.Neutral,
										Size:    button.Small,
									},
								})
								guardPhase(pauseBtn, o.OnPause)
							}
							if o.OnCancel != nil {
								cancelBtn := button.Button(i18n.Live(c, "composerGoalCancel"), button.Options{
									Icon: icons.Square,
									Style: button.Style{
										Variant: button.Danger,
										Size:    button.Small,
									},
								})
								guardPhase(cancelBtn, func() {
									state.Dismiss()
									o.OnCancel()
								})
							}
						case GoalPaused:
							if o.OnResume != nil {
								resumeBtn := button.Button(i18n.Live(c, "composerGoalResume"), button.Options{
									Icon: icons.Play,
									Style: button.Style{
										Variant: button.Primary,
										Size:    button.Small,
									},
								})
								guardPhase(resumeBtn, o.OnResume)
							}
							if o.OnCancel != nil {
								cancelBtn := button.Button(i18n.Live(c, "composerGoalCancel"), button.Options{
									Icon: icons.Square,
									Style: button.Style{
										Variant: button.Danger,
										Size:    button.Small,
									},
								})
								guardPhase(cancelBtn, func() {
									state.Dismiss()
									o.OnCancel()
								})
							}
						case GoalCompleted, GoalStopped:
							if o.OnClear != nil {
								clearBtn := button.Button(i18n.Live(c, "composerGoalClear"), button.Options{
									Style: button.Style{
										Variant: button.Quiet,
										Size:    button.Small,
									},
								})
								guardPhase(clearBtn, func() {
									state.Dismiss()
									o.OnClear()
								})
							}
						}
					})
			}
		})
	})
}

func renderGoalMetric(tokens ui.Reader[*theme.Tokens], label, value func() string) {
	ui.Show(func() bool { return value() != "" }, func() {
		ui.Column().Style(style.Gap(2), style.NoShrink(true)).Children(func() {
			ui.Text(label).Style(microStyle(tokens), style.SingleLine(true))
			ui.Text(value).Style(paintutil.CaptionSize(tokens), style.FontWeight(500), style.FontFeatures("tnum"), paintutil.PrimaryText(tokens), style.SingleLine(true))
		})
	})
}

func goalStatusLabelIn(c *ui.Context, st GoalStatus) string {
	loc := i18n.ResolveLocaleIn(c)
	switch st {
	case GoalActive:
		return i18n.TextFor(loc, "composerGoalStatusActive", nil)
	case GoalPaused:
		return i18n.TextFor(loc, "composerGoalStatusPaused", nil)
	case GoalCompleted:
		return i18n.TextFor(loc, "composerGoalStatusCompleted", nil)
	case GoalStopped:
		return i18n.TextFor(loc, "composerGoalStatusStopped", nil)
	default:
		return ""
	}
}

func goalStatusTone(tok theme.Tokens, st GoalStatus) theme.Tone {
	switch st {
	case GoalActive:
		return tok.Status.Info
	case GoalCompleted:
		return tok.Status.Success
	default:
		return tok.Status.Neutral
	}
}
