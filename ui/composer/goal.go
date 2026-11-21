package composer

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
// Retain one GoalState per window/session and call Close when unmounting.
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
// emits pause, resume, cancel, or clear intents.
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

type goalPopoverMount struct{ state *GoalState }

// Close dismisses the popover when its trigger unmounts.
func (m *goalPopoverMount) Close() error {
	m.state.Open = false
	return nil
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

	t := c.Theme()
	goalLabel := i18n.Text(c, "composerGoalLabel", nil)
	statusText := goalStatusLabel(c, o.Status)
	accentCol := goalStatusColor(t, o.Status)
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

	trigger := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: o.ReduceMotion,
	}).Bind(&state.trigger).Size(24, 24).MinHeight(24).Padding(0).
		Label(goalLabel).Description(desc).Tooltip(tooltip)

	if o.Status != GoalInactive {
		trigger.HasPopup(ui.PopupDialog).Expanded(state.Open)
	}

	if o.Status == GoalActive {
		trigger.Border(1, accentCol.Alpha(.28)).Background(accentCol.Alpha(.10))
		if trigger.Hovered() || state.Open {
			trigger.Border(1, accentCol.Alpha(.48)).Background(accentCol.Alpha(.16))
		}
	} else if o.Status == GoalPaused {
		// Calm neutral gray for paused goals (avoid dark/muddy amber).
		trigger.Border(1, t.Border.Alpha(.72)).Background(t.Text.Alpha(.06))
		if trigger.Hovered() || state.Open {
			trigger.Border(1, t.Border).Background(t.Text.Alpha(.11))
		}
	}

	oledControl(t, trigger, o.Status != GoalInactive, state.Open)
	trigger.Children(func() {
		// Compact icon-only trigger using the classic bullseye-with-arrow glyph (icons.Goal).
		switch o.Status {
		case GoalActive:
			c.Key("goal-active-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(accentCol).AccessHidden(true)
		case GoalPaused:
			c.Key("goal-paused-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(t.TextMuted).AccessHidden(true)
		case GoalCompleted:
			c.Key("goal-completed-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(accentCol).AccessHidden(true)
		case GoalInactive:
			c.Key("goal-inactive-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(t.TextMuted.Alpha(.52)).AccessHidden(true)
		default:
			c.Key("goal-stopped-indicator")
			ui.Icon(c, icons.Goal()).Size(13.5, 13.5).TextColor(t.TextMuted.Alpha(.75)).AccessHidden(true)
		}
	})

	if o.Status == GoalInactive {
		state.Open = false
		return trigger
	}

	trigger.OnClick(func() { state.Open = !state.Open })
	ui.Local(trigger, "goal-popover-mount", func() goalPopoverMount { return goalPopoverMount{state} })
	if trigger.IsDisabled() || c.WindowHidden() {
		state.Open = false
	}
	if !state.Open {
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
		if root.Shortcut(0, ui.KeyEscape) {
			state.Open = false
			state.trigger.Focus(c)
			c.Invalidate()
		}
		root.Children(func() {
			// Header: icon + Goal + status pill + close
			ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 14).Gap(8).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.35)).Children(func() {
				ui.Icon(c, icons.Goal()).Size(14, 14).TextColor(accentCol).Shrink(0).AccessHidden(true)
				ui.Text(c, goalLabel).FontSize(theme.FontBody).FontWeight(600).SingleLine().Shrink(0)
				ui.Row(c).Height(20).Padding(0, 7).Radius(999).AlignItems(ui.Center).Shrink(0).
					Background(neutralFace(t, accentCol.Alpha(.12))).Border(1, accentCol.Alpha(.28)).Children(func() {
					ui.Text(c, statusText).FontSize(11).FontWeight(500).TextColor(accentCol).SingleLine()
				})
				ui.Spacer(c).MinWidth(4)
				c.Key("goal-close")
				button.IconButton(c, i18n.Text(c, "composerGoalClose", nil), icons.X(), button.ButtonStyle{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: o.ReduceMotion,
				}).Size(24, 24).OnClick(func() {
					state.Open = false
					state.trigger.Focus(c)
				})
			})

			// Body: goal text + optional summary + optional metrics & budget bar
			ui.Column(c).FillWidth().MinWidth(0).Padding(12, 14).Gap(10).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(theme.FontBody).FontWeight(500).
						TextColor(t.Text).Selectable()
				}
				if summary := strings.TrimSpace(o.Summary); summary != "" {
					ui.Text(c, summary).FontSize(theme.FontCaption).
						TextColor(t.TextMuted).Selectable()
				}

				hasMetrics := o.Elapsed != "" || o.Rounds != "" || o.Usage != ""
				if hasMetrics {
					ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).Children(func() {
						if o.Elapsed != "" {
							renderGoalMetric(c, i18n.Text(c, "composerGoalMetricElapsed", nil), o.Elapsed)
						}
						if o.Rounds != "" {
							renderGoalMetric(c, i18n.Text(c, "composerGoalMetricRounds", nil), o.Rounds)
						}
						if o.Usage != "" {
							renderGoalMetric(c, i18n.Text(c, "composerGoalMetricUsage", nil), o.Usage)
						}
					})
				}

				if o.BudgetRatio > 0 {
					ratio := math.Max(0, math.Min(1, o.BudgetRatio))
					barCol := t.Accent
					if ratio >= 0.85 {
						barCol = t.Danger
					} else if ratio >= 0.65 {
						barCol = t.Warning
					}
					ui.Column(c).FillWidth().Gap(4).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Text(c, i18n.Text(c, "composerGoalBudgetLabel", nil)).
								FontSize(11).TextColor(t.TextMuted).SingleLine()
							ui.Text(c, fmt.Sprintf("%.0f%%", ratio*100)).
								FontSize(11).FontWeight(500).FontFeatures("tnum").TextColor(t.TextMuted).SingleLine()
						})
						ui.Box(c).FillWidth().Height(4).Radius(2).Background(t.Border.Alpha(.45)).Children(func() {
							ui.Box(c).WidthPercent(float32(ratio * 100)).Height(4).Radius(2).Background(barCol)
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
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.30)).Children(func() {
					switch o.Status {
					case GoalActive:
						if o.OnPause != nil {
							c.Key("goal-pause")
							button.Button(c, i18n.Text(c, "composerGoalPause", nil), button.ButtonOptions{
								Icon: icons.Pause(),
								Style: button.ButtonStyle{
									Variant:      button.Neutral,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								o.OnPause()
							})
						}
						if o.OnCancel != nil {
							c.Key("goal-cancel")
							button.Button(c, i18n.Text(c, "composerGoalCancel", nil), button.ButtonOptions{
								Icon: icons.Square(),
								Style: button.ButtonStyle{
									Variant:      button.Danger,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								state.Open = false
								o.OnCancel()
							})
						}
					case GoalPaused:
						if o.OnResume != nil {
							c.Key("goal-resume")
							button.Button(c, i18n.Text(c, "composerGoalResume", nil), button.ButtonOptions{
								Icon: icons.Play(),
								Style: button.ButtonStyle{
									Variant:      button.Primary,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								o.OnResume()
							})
						}
						if o.OnCancel != nil {
							c.Key("goal-cancel")
							button.Button(c, i18n.Text(c, "composerGoalCancel", nil), button.ButtonOptions{
								Icon: icons.Square(),
								Style: button.ButtonStyle{
									Variant:      button.Danger,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
								state.Open = false
								o.OnCancel()
							})
						}
					case GoalCompleted, GoalStopped:
						if o.OnClear != nil {
							c.Key("goal-clear")
							button.Button(c, i18n.Text(c, "composerGoalClear", nil), button.ButtonOptions{
								Style: button.ButtonStyle{
									Variant:      button.Quiet,
									Size:         button.Small,
									ReduceMotion: o.ReduceMotion,
								},
							}).OnClick(func() {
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

func renderGoalMetric(c *ui.Context, label, value string) {
	t := c.Theme()
	ui.Column(c).Gap(2).Shrink(0).Children(func() {
		ui.Text(c, label).FontSize(10.5).TextColor(t.TextMuted).SingleLine()
		ui.Text(c, value).FontSize(theme.FontCaption).FontWeight(500).
			FontFeatures("tnum").TextColor(t.Text).SingleLine()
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

func goalStatusColor(t *ui.Theme, st GoalStatus) ui.Color {
	switch st {
	case GoalActive:
		if t.Dark {
			return t.Accent.Mix(t.Text, .22)
		}
		return t.Accent
	case GoalPaused:
		return t.TextMuted
	case GoalCompleted:
		return t.Success
	default:
		return t.TextMuted
	}
}
