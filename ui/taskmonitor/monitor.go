package taskmonitor

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type popoverMount struct{ state *State }

// Close dismisses the popover when its owning trigger unmounts.
func (m *popoverMount) Close() error {
	m.state.Open = false
	return nil
}

// Popover renders a compact ghost trigger button with live status and count
// indicators plus an upward anchored floating task list. When HideWhenEmpty is
// true and Tasks is empty, Popover collapses Open and emits no element. Escape,
// outside clicks, and the close button dismiss the popup; Escape and explicit
// close return focus to the trigger. Closed popovers build no task rows.
func Popover(c *ui.Context, state *State, opts Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	counts := countTasks(opts.Tasks)
	if counts.total == 0 && opts.HideWhenEmpty {
		state.Open = false
		return ui.Element{}
	}
	t := c.Theme()
	title := resolveTitle(c, opts)
	desc := triggerDescription(c, counts)

	trigger := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: opts.ReduceMotion,
	}).Bind(&state.trigger).Height(24).MinHeight(24).Padding(0, 6).Gap(4).
		FontFeatures("tnum").Label(title).Description(desc).
		HasPopup(ui.PopupDialog).Expanded(state.Open)

	trigger.Children(func() {
		// Quiet numeric badge: never spins in the trigger so WorkingBar
		// remains the sole motion focal point in the top shoulder tray.
		switch {
		case counts.running > 0:
			c.Key("trigger-running")
			accent := t.Accent
			if t.Dark {
				accent = t.Accent.Mix(t.Text, .22)
			}
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(t.Text.Alpha(.82)).AccessHidden(true)
			renderCountBadge(c, counts.running, accent.Alpha(.15), accent)
		case counts.failed > 0:
			c.Key("trigger-failed")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(t.Danger.Alpha(.85)).AccessHidden(true)
			renderCountBadge(c, counts.failed, t.Danger.Alpha(.15), t.Danger)
		case counts.waiting > 0:
			c.Key("trigger-waiting")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(t.Warning.Alpha(.88)).AccessHidden(true)
			renderCountBadge(c, counts.waiting, t.Warning.Alpha(.16), t.Warning)
		case counts.total > 0:
			c.Key("trigger-idle")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(t.TextMuted.Alpha(.78)).AccessHidden(true)
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(11).FontFeatures("tnum").
				TextColor(t.TextMuted.Alpha(.82)).SingleLine()
		default:
			c.Key("trigger-empty")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(t.TextMuted.Alpha(.58)).AccessHidden(true)
		}
	})

	trigger.OnClick(func() { state.Open = !state.Open })
	ui.Local(trigger, "taskmonitor-mount", func() popoverMount { return popoverMount{state} })
	if trigger.IsDisabled() || c.WindowHidden() {
		state.Open = false
	}
	if !state.Open {
		return trigger
	}

	w, h := c.Size()
	bounds := trigger.Bounds()
	room := max(bounds.Y, h-bounds.Y-bounds.H) - 24
	panelWidth := min(float32(368), max(float32(1), w-24))
	tasks := orderedTasks(opts.Tasks)

	panel := ui.PopoverBase(c, trigger, &state.Open, func(panel ui.Element) {
		panel.Column().Width(panelWidth).MaxHeight(max(1, min(440, room))).MinWidth(0).
			Padding(0).Gap(0).Radius(theme.RadiusPanel).AttachEdgeMargin(12).Margin(0, 0, 6, 0).
			AttachTo(trigger, ui.AnchorTopEnd, ui.AnchorBottomEnd).Label(title)
		borderCol := t.Border.Alpha(.82)
		if theme.ModeOf(t) == theme.AppearanceBlack {
			borderCol = theme.FloatingBorderColor(t)
		} else if t.Dark {
			borderCol = t.Border.Mix(ui.RGB(255, 255, 255), .08)
		}
		surface.StyleFloating(c, panel, []*theme.Appearance{opts.Appearance}).Border(1, borderCol)

		// Popover header
		ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 14).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.35)).Children(func() {
			ui.Text(c, title).FontSize(theme.FontBody).FontWeight(600).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if counts.total > 0 {
				ui.Text(c, triggerDescription(c, counts)).FontSize(theme.FontCaption).FontFeatures("tnum").
					TextColor(t.TextMuted).SingleLine().Shrink(0)
			}
			if opts.OnExpandAll != nil {
				c.Key("expand-all")
				button.IconButton(c, i18n.Text(c, "taskMonitorExpandAll", nil), icons.PanelRight(), button.ButtonStyle{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: opts.ReduceMotion,
				}).Size(24, 24).OnClick(func() {
					state.Open = false
					opts.OnExpandAll()
				})
			}
			c.Key("close")
			button.IconButton(c, i18n.Text(c, "taskMonitorClose", nil), icons.X(), button.ButtonStyle{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: opts.ReduceMotion,
			}).Size(24, 24).OnClick(func() {
				state.Open = false
				state.trigger.Focus(c)
			})
		})

		// Scrollable task list
		ui.Scroll(c).FillWidth().MinHeight(0).MaxHeight(max(1, min(320, room-96))).
			TrackScroll(&state.scroll).Scrollbars(true).Children(func() {
			renderTaskList(c, opts, tasks, title).Padding(6, 8, 8, 8)
		})

		// Optional footer when finished tasks can be cleared
		if counts.finished > 0 && opts.OnClearFinished != nil {
			renderTaskFooter(c, opts, true)
		}
	})

	if panel.Dismissed() && !trigger.PressedOutside() {
		state.trigger.Focus(c)
	}
	return trigger
}

func statusDot(c *ui.Context, color ui.Color) ui.Element {
	return ui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(color).AccessHidden(true)
}

func renderTaskList(c *ui.Context, opts Options, tasks []Task, listLabel string) ui.Element {
	t := c.Theme()
	return ui.Column(c).FillWidth().MinWidth(0).Gap(2).Role(ui.RoleList).Label(listLabel).Children(func() {
		if len(tasks) == 0 {
			ui.Text(c, i18n.Text(c, "taskMonitorEmpty", nil)).FontSize(theme.FontCaption).
				TextColor(t.TextMuted).Padding(12, 6)
			return
		}
		for i, task := range tasks {
			key := task.ID
			if key == "" {
				key = fmt.Sprintf("task-%d", i)
			}
			c.Key(key)
			renderTaskRow(c, task, opts)
		}
	})
}

func renderTaskRow(c *ui.Context, task Task, opts Options) {
	t := c.Theme()
	reduced := opts.ReduceMotion || c.Preferences().ReduceMotion
	rowLabel := i18n.Text(c, "taskMonitorRowAccessible", map[string]any{
		"title":  task.Title,
		"kind":   kindLabel(c, task.Kind),
		"status": statusLabel(c, task.Status),
	})

	canOpen := task.CanOpen && opts.OnOpen != nil
	canStop := task.CanStop && opts.OnStop != nil && (task.Status == TaskRunning || task.Status == TaskWaiting)
	canDismiss := task.CanDismiss && opts.OnDismiss != nil && task.Status.isFinished()
	hasActions := canOpen || canStop || canDismiss

	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(32).Padding(4, 8).Gap(7).
		Radius(6).AlignItems(ui.Center).Role(ui.RoleListItem).Label(rowLabel)
	if row.Hovered() || row.FocusWithin() {
		row.Background(t.Text.Alpha(.04))
	}
	row.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})

	row.Children(func() {
		c.Key("status")
		renderStatusMark(c, task.Status, reduced)

		c.Key("kind-tag")
		renderKindTag(c, task.Kind)

		c.Key("title")
		titleText := ui.Text(c, task.Title).FontSize(12.5).SingleLine().Ellipsis("…").
			Grow(1).MinWidth(0).AccessHidden(true)
		switch task.Status {
		case TaskRunning, TaskWaiting, TaskFailed:
			titleText.FontWeight(500).TextColor(t.Text)
		default:
			titleText.TextColor(t.TextMuted)
		}

		if task.Elapsed != "" {
			c.Key("elapsed")
			ui.Text(c, task.Elapsed).FontSize(theme.FontCaption).FontFeatures("tnum").
				TextColor(t.TextMuted).SingleLine().Shrink(0).AccessHidden(true)
		}

		if hasActions {
			c.Key("actions")
			actions := ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center)
			actions.Children(func() {
				if canOpen {
					c.Key("open")
					button.IconButton(c, i18n.Text(c, "taskMonitorActionOpen", map[string]any{"title": task.Title}), icons.ExternalLink(), button.ButtonStyle{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() { opts.OnOpen(task.ID) })
				}
				if canStop {
					c.Key("stop")
					button.IconButton(c, i18n.Text(c, "taskMonitorActionStop", map[string]any{"title": task.Title}), icons.Square(), button.ButtonStyle{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() { opts.OnStop(task.ID) })
				}
				if canDismiss {
					c.Key("dismiss")
					button.IconButton(c, i18n.Text(c, "taskMonitorActionDismiss", map[string]any{"title": task.Title}), icons.X(), button.ButtonStyle{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() { opts.OnDismiss(task.ID) })
				}
			})
			if !row.Hovered() && !row.FocusWithin() {
				actions.Opacity(0).IgnoreInput(true)
			}
		}
	})
}

func renderStatusMark(c *ui.Context, status TaskStatus, reduced bool) ui.Element {
	t := c.Theme()
	box := ui.Box(c).Size(16, 16).Shrink(0).Radius(8).Center().AccessHidden(true)
	switch status {
	case TaskRunning:
		return box.Children(func() {
			spinner.Spinner(c, spinner.Options{
				Size:         spinner.XSmall,
				Color:        t.Text,
				ReduceMotion: reduced,
			}).AccessHidden(true)
		})
	case TaskWaiting:
		return box.Background(t.Warning.Alpha(.14)).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(t.Warning)
		})
	case TaskFailed:
		return box.Background(t.Danger.Alpha(.12)).Children(func() {
			ui.Icon(c, icons.X()).Size(11, 11).TextColor(t.Danger)
		})
	case TaskCompleted:
		return box.Background(t.Text.Alpha(.08)).Children(func() {
			ui.Icon(c, icons.Check()).Size(11, 11).TextColor(t.TextMuted)
		})
	default: // TaskCanceled
		return box.Background(t.Text.Alpha(.06)).Children(func() {
			ui.Icon(c, icons.Slash()).Size(10, 10).TextColor(t.TextMuted.Alpha(.75))
		})
	}
}

func renderTaskFooter(c *ui.Context, opts Options, bordered bool) ui.Element {
	t := c.Theme()
	footer := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center).Gap(8)
	if bordered {
		footer.Padding(6, 10).BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.35))
	} else {
		footer.Padding(4, 2, 0, 2)
	}
	return footer.Children(func() {
		ui.Box(c).Grow(1)
		c.Key("clear-finished")
		button.Button(c, i18n.Text(c, "taskMonitorClearFinished", nil), button.ButtonOptions{
			Style: button.ButtonStyle{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: opts.ReduceMotion,
			},
		}).Height(24).MinHeight(24).OnClick(func() {
			opts.OnClearFinished()
		})
	})
}

func renderCountBadge(c *ui.Context, count int, bg, fg ui.Color) {
	ui.Row(c).MinWidth(16).Height(16).Padding(0, 4).Radius(999).
		AlignItems(ui.Center).Justify(ui.Center).Background(bg).Shrink(0).Children(func() {
		ui.Text(c, fmt.Sprint(count)).FontSize(10).FontWeight(600).
			FontFeatures("tnum").TextColor(fg).SingleLine()
	})
}

func renderKindTag(c *ui.Context, kind TaskKind) {
	t := c.Theme()
	bg := t.Text.Alpha(.06)
	fg := t.TextMuted
	switch kind {
	case TaskAgent:
		accent := t.Accent
		if t.Dark {
			accent = t.Accent.Mix(t.Text, .22)
		}
		bg = accent.Alpha(.11)
		fg = accent
	case TaskBuild:
		bg = t.Text.Alpha(.07)
		fg = t.Text.Alpha(.76)
	case TaskSchedule:
		bg = t.Text.Alpha(.06)
		fg = t.TextMuted
	}
	ui.Row(c).Height(18).Padding(0, 5).Radius(4).Shrink(0).
		AlignItems(ui.Center).Background(bg).AccessHidden(true).Children(func() {
		ui.Text(c, kindLabel(c, kind)).FontSize(10).FontWeight(500).
			TextColor(fg).SingleLine()
	})
}
