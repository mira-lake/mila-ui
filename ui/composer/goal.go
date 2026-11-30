package composer

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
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
	Open    bool
	trigger ui.Handle
}

// Close dismisses the goal control popover.
func (s *GoalState) Close() {
	if s == nil {
		return
	}
	s.Open = false
}

// GoalOptions configures GoalPopover. All status, metrics, and execution
// transitions stay host-owned; GoalPopover only presents the active goal and
// emits pause, resume, cancel, or clear intents. BudgetRatio is a fraction in [0, 1].
type GoalOptions struct {
	Status           GoalStatus
	ShowWhenInactive bool
	Title            string
	Summary          string
	Elapsed          string
	Rounds           string
	Usage            string
	BudgetRatio      float64
	Appearance       *theme.Appearance
	ReduceMotion     bool
	OnPause          func()
	OnResume         func()
	OnCancel         func()
	OnClear          func()
}

// GoalPopover renders a calm, non-spinning status pill and upward control
// popover for an active, paused, completed, or stopped /goal run. When state is
// nil or o.Status is GoalInactive with ShowWhenInactive false, GoalPopover
// collapses Open and emits no element.
func GoalPopover(c *ui.Context, state *GoalState, o GoalOptions) ui.Element {
	if state == nil || (o.Status == GoalInactive && !o.ShowWhenInactive) {
		if state != nil {
			state.Open = false
		}
		// Consume the caller's pending key so it never leaks to the next sibling.
		ui.Box(c).Hidden(true)
		return ui.Element{}
	}

	tok := composerTokens(c, o.Appearance)
	goalLabel := i18n.Text(c, "composerGoalLabel", nil)
	statusText := goalStatusLabel(c, o.Status)
	tone := goalStatusTone(tok, o.Status)
	accentCol := tone.Text
	title := strings.TrimSpace(o.Title)
	desc := statusText
	if title != "" {
		if desc != "" {
			desc = desc + " · " + title
		} else {
			desc = title
		}
	}

	tooltip := goalLabel
	if desc != "" {
		tooltip = goalLabel + " · " + desc
	}

	trigger := button.StyleButton(c, ui.Button(c, ""), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: o.ReduceMotion,
	}).Bind(&state.trigger).Size(24, 24).MinHeight(24).Padding(0).
		Label(goalLabel).Description(desc).Tooltip(tooltip).Disabled(c.WindowHidden())

	if o.Status != GoalInactive {
		trigger.HasPopup(ui.PopupDialog).Expanded(state.Open)
	}

	if o.Status == GoalActive {
		tok.ApplyToneInteractive(trigger, tone, false, trigger.Hovered() || state.Open, trigger.Pressed())
	} else if o.Status == GoalPaused {
		// Calm neutral gray for paused goals (avoid dark/muddy amber).
		trigger.Border(1, tok.Border.Control).Background(tok.Surface.Subtle)
		if trigger.Hovered() || state.Open {
			trigger.Border(1, tok.Border.Strong).Background(tok.Surface.Hover)
		}
	}

	oledControl(tok, trigger, o.Status != GoalInactive, state.Open)
	trigger.Children(func() {
		// Compact icon-only trigger using the classic bullseye-with-arrow glyph (icons.Goal).
		switch o.Status {
		case GoalActive:
			c.Key("goal-active-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(accentCol).AccessHidden(true)
		case GoalPaused:
			c.Key("goal-paused-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(tok.Text.Muted).AccessHidden(true)
		case GoalCompleted:
			c.Key("goal-completed-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(accentCol).AccessHidden(true)
		case GoalInactive:
			c.Key("goal-inactive-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(tok.Text.Muted).AccessHidden(true)
		default:
			c.Key("goal-stopped-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(tok.Text.Muted).AccessHidden(true)
		}
	})

	mount.Bind(c, trigger, "goal-popover-mount", state, (*GoalState).Close)
	if o.Status == GoalInactive {
		state.Close()
		return trigger
	}

	trigger.OnClick(func() {
		if !trigger.IsDisabled() && trigger.InView() && !c.WindowHidden() {
			state.Open = !state.Open
		}
	})
	guard := overlay.WatchAnchor(c, trigger, &state.Open, state.Close)
	if guard == nil {
		trigger.Expanded(false)
		return trigger
	}

	w, _ := c.Size()
	panelWidth := min(float32(344), max(float32(220), w-24))

	c.Key("goal-popover")
	panel := surface.PopoverWith(c, trigger, &state.Open, surface.PopoverOptions{
		Placement:  surface.PopoverAboveEnd,
		Width:      panelWidth,
		MaxHeight:  380,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).
			Focusable().TabStop(false).FocusRing(false).AutoFocus()
		root.OnShortcut(0, ui.KeyEscape, func() {
			if guard() {
				state.Open = false
				state.trigger.Focus(c)
				c.Invalidate()
			}
		})
		root.Children(func() {
			// Header: icon + Goal + status pill + close
			ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 14).Gap(8).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Subtle).Children(func() {
				ui.Icon(c, icons.Goal()).Size(14, 14).TextColor(accentCol).Shrink(0).AccessHidden(true)
				ui.Text(c, goalLabel).FontSize(tok.Typography.Body).FontWeight(600).SingleLine().Shrink(0)
				ui.Row(c).Height(20).Padding(0, 7).Radius(theme.RadiusPill).AlignItems(ui.Center).Shrink(0).
					Background(tone.Surface).Border(1, tone.Border).Children(func() {
					ui.Text(c, statusText).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(accentCol).SingleLine()
				})
				ui.Spacer(c).MinWidth(4)
				c.Key("goal-close")
				button.IconButton(c, i18n.Text(c, "composerGoalClose", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: o.ReduceMotion,
				}).Size(24, 24).OnClick(func() {
					if !guard() {
						return
					}
					state.Open = false
					state.trigger.Focus(c)
				})
			})

			// Body: goal text + optional summary + optional metrics & budget bar
			ui.Column(c).FillWidth().MinWidth(0).Padding(12, 14).Gap(10).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(500).
						TextColor(tok.Text.Primary).Selectable()
				}
				if summary := strings.TrimSpace(o.Summary); summary != "" {
					ui.Text(c, summary).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Muted).Selectable()
				}

				hasMetrics := o.Elapsed != "" || o.Rounds != "" || o.Usage != ""
				if hasMetrics {
					ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).Children(func() {
						if o.Elapsed != "" {
							renderGoalMetric(c, tok, i18n.Text(c, "composerGoalMetricElapsed", nil), o.Elapsed)
						}
						if o.Rounds != "" {
							renderGoalMetric(c, tok, i18n.Text(c, "composerGoalMetricRounds", nil), o.Rounds)
						}
						if o.Usage != "" {
							renderGoalMetric(c, tok, i18n.Text(c, "composerGoalMetricUsage", nil), o.Usage)
						}
					})
				}

				if o.BudgetRatio > 0 {
					ratio := math.Max(0, math.Min(1, o.BudgetRatio))
					barCol := tok.Status.Info.Mark
					if ratio >= 0.85 {
						barCol = tok.Status.Danger.Mark
					} else if ratio >= 0.65 {
						barCol = tok.Status.Warning.Mark
					}
					ui.Column(c).FillWidth().Gap(4).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Text(c, i18n.Text(c, "composerGoalBudgetLabel", nil)).
								FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
							ui.Text(c, fmt.Sprintf("%.0f%%", ratio*100)).
								FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
						})
						ui.Box(c).FillWidth().Height(4).Radius(tok.Radius.Micro).Background(tok.Border.Subtle).Children(func() {
							ui.Box(c).WidthPercent(float32(ratio * 100)).Height(4).Radius(tok.Radius.Micro).Background(barCol)
						})
					})
				}
			})

			// Footer actions: Pause/Resume + Cancel or Clear
			hasActions := (o.Status == GoalActive && (o.OnPause != nil || o.OnCancel != nil)) ||
				(o.Status == GoalPaused && (o.OnResume != nil || o.OnCancel != nil)) ||
				((o.Status == GoalCompleted || o.Status == GoalStopped) && o.OnClear != nil)
			if hasActions {
				ui.Row(c).FillWidth().MinWidth(0).Padding(8, 14, 10, 14).Gap(8).
					AlignItems(ui.Center).Justify(ui.End).
					BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Subtle).Children(func() {
					switch o.Status {
					case GoalActive:
						if o.OnPause != nil {
							c.Key("goal-pause")
							button.Button(c, i18n.Text(c, "composerGoalPause", nil), button.Options{
								Icon: icons.Pause(),
								Style: button.Style{
									Variant:      button.Neutral,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								if !guard() {
									return
								}
								o.OnPause()
							})
						}
						if o.OnCancel != nil {
							c.Key("goal-cancel")
							button.Button(c, i18n.Text(c, "composerGoalCancel", nil), button.Options{
								Icon: icons.Square(),
								Style: button.Style{
									Variant:      button.Danger,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								if !guard() {
									return
								}
								state.Open = false
								o.OnCancel()
							})
						}
					case GoalPaused:
						if o.OnResume != nil {
							c.Key("goal-resume")
							button.Button(c, i18n.Text(c, "composerGoalResume", nil), button.Options{
								Icon: icons.Play(),
								Style: button.Style{
									Variant:      button.Primary,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								if !guard() {
									return
								}
								o.OnResume()
							})
						}
						if o.OnCancel != nil {
							c.Key("goal-cancel")
							button.Button(c, i18n.Text(c, "composerGoalCancel", nil), button.Options{
								Icon: icons.Square(),
								Style: button.Style{
									Variant:      button.Danger,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								if !guard() {
									return
								}
								state.Open = false
								o.OnCancel()
							})
						}
					case GoalCompleted, GoalStopped:
						if o.OnClear != nil {
							c.Key("goal-clear")
							button.Button(c, i18n.Text(c, "composerGoalClear", nil), button.Options{
								Style: button.Style{
									Variant:      button.Quiet,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								if !guard() {
									return
								}
								state.Open = false
								o.OnClear()
							})
						}
					}
				})
			}
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RoleDialog).Label(goalLabel)
		if panel.Dismissed() && !trigger.PressedOutside() {
			state.trigger.Focus(c)
		}
	}

	return trigger
}

func renderGoalMetric(c *ui.Context, tok theme.Tokens, label, value string) {
	ui.Column(c).Gap(2).Shrink(0).Children(func() {
		ui.Text(c, label).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
		ui.Text(c, value).FontSize(tok.Typography.Caption).FontWeight(500).
			FontFeatures("tnum").TextColor(tok.Text.Primary).SingleLine()
	})
}

func goalStatusLabel(c *ui.Context, st GoalStatus) string {
	switch st {
	case GoalActive:
		return i18n.Text(c, "composerGoalStatusActive", nil)
	case GoalPaused:
		return i18n.Text(c, "composerGoalStatusPaused", nil)
	case GoalCompleted:
		return i18n.Text(c, "composerGoalStatusCompleted", nil)
	case GoalStopped:
		return i18n.Text(c, "composerGoalStatusStopped", nil)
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
