package taskmonitor

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Popover renders a compact ghost trigger button with live status and count
// indicators plus a floating task list that prefers opening above the trigger
// and uses the space below when it has more room in a short window. When
// HideWhenEmpty is true and Tasks is empty, Popover collapses Open and emits
// no element. Escape, outside clicks, and the close button dismiss the popup;
// Escape and explicit close return focus to the trigger. Closed popovers
// build no task rows.
func Popover(c *ui.Context, state *State, opts Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	counts := countTasks(opts.Tasks)
	if counts.total == 0 && opts.HideWhenEmpty {
		state.Open = false
		return ui.Element{}
	}
	tok := theme.TokensFor(c.Theme())
	title := resolveTitle(c, opts)
	desc := triggerDescription(c, counts)

	trigger := button.StyleButton(c, ui.Button(c, ""), button.Style{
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
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(tok.Text.Secondary).AccessHidden(true)
			renderCountBadge(c, counts.running, tok.Status.Info.Surface, tok.Status.Info.Text, opts.ReduceMotion)
		case counts.failed > 0:
			c.Key("trigger-failed")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(tok.Status.Danger.Mark).AccessHidden(true)
			renderCountBadge(c, counts.failed, tok.Status.Danger.Surface, tok.Status.Danger.Text, opts.ReduceMotion)
		case counts.waiting > 0:
			c.Key("trigger-waiting")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(tok.Status.Warning.Mark).AccessHidden(true)
			renderCountBadge(c, counts.waiting, tok.Status.Warning.Surface, tok.Status.Warning.Text, opts.ReduceMotion)
		case counts.total > 0:
			c.Key("trigger-idle")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(tok.Text.Muted).AccessHidden(true)
			motion.NumericText(c, fmt.Sprint(counts.total), float64(counts.total), motion.NumericOptions{
				Tempo:        motion.NumericCompact,
				ReduceMotion: opts.ReduceMotion,
			}).FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
		default:
			c.Key("trigger-empty")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(tok.Text.Tertiary).AccessHidden(true)
		}
	})

	trigger.OnClick(func() { state.Open = !state.Open })
	mount.Bind(c, trigger, "taskmonitor-mount", state, (*State).Close)
	if trigger.IsDisabled() || c.WindowHidden() {
		state.Open = false
	}
	if !state.Open {
		return trigger
	}

	w, h := c.Size()
	bounds := trigger.Bounds()
	const gap, edge, maxHeight float32 = 6, 12, 440
	above := bounds.Y - edge - gap
	below := h - bounds.Y - bounds.H - edge - gap
	room, marginTop, marginBottom := above, float32(0), gap
	at, self := ui.AnchorTopEnd, ui.AnchorBottomEnd
	if above < maxHeight && below > above {
		room, marginTop, marginBottom = below, gap, 0
		at, self = ui.AnchorBottomEnd, ui.AnchorTopEnd
	}
	panelWidth := min(float32(368), max(float32(1), w-2*edge))
	tasks := orderedTasks(opts.Tasks)

	panel := ui.PopoverBase(c.Key(overlay.AnchorKey(trigger.ID())), trigger, &state.Open, func(panel ui.Element) {
		panel.Column().Width(panelWidth).MaxHeight(max(1, min(maxHeight, room))).MinWidth(0).
			Padding(0).Gap(0).Radius(theme.RadiusPanel).Clip().AttachEdgeMargin(edge).Margin(marginTop, 0, marginBottom, 0).
			AttachTo(trigger, at, self).Label(title)
		surface.StyleFloating(c, panel, []*theme.Appearance{opts.Appearance}).Border(1, tok.Border.Floating)
		services := c.Services()
		panel.Draw(func(_ *ui.Painter, _ ui.Rect) {
			// Rebudget when native layout moves the trigger after this build.
			r := state.trigger.Bounds(c)
			if r.Y != bounds.Y || r.H != bounds.H {
				services.Invalidate()
			}
		})

		// Popover header
		ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 14).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, title).FontSize(theme.FontBody).FontWeight(600).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if counts.total > 0 {
				ui.Text(c, triggerDescription(c, counts)).FontSize(theme.FontCaption).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
			if opts.OnExpandAll != nil {
				c.Key("expand-all")
				button.IconButton(c, i18n.Text(c, "taskMonitorExpandAll", nil), icons.PanelRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: opts.ReduceMotion,
				}).Size(24, 24).OnClick(func() {
					state.Open = false
					opts.OnExpandAll()
				})
			}
			c.Key("close")
			button.IconButton(c, i18n.Text(c, "taskMonitorClose", nil), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: opts.ReduceMotion,
			}).Size(24, 24).OnClick(func() {
				state.Open = false
				state.trigger.Focus(c)
			})
		})

		// Scrollable task list
		ui.Scroll(c).FillWidth().MinHeight(0).MaxHeight(320).Shrink(1).
			TrackScroll(&state.scroll).Scrollbars(true).Children(func() {
			renderTaskList(c, opts, tasks, title, tok).Padding(6, 8, 8, 8)
		})

		// Optional footer when finished tasks can be cleared
		if counts.finished > 0 && opts.OnClearFinished != nil {
			renderTaskFooter(c, opts, true, tok)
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

func renderTaskList(c *ui.Context, opts Options, tasks []Task, listLabel string, tok theme.Tokens) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(2).Role(ui.RoleList).Label(listLabel).Children(func() {
		if len(tasks) == 0 {
			ui.Text(c, i18n.Text(c, "taskMonitorEmpty", nil)).FontSize(theme.FontCaption).
				TextColor(tok.Text.Muted).Padding(12, 6)
			return
		}
		for i, task := range tasks {
			key := task.ID
			if key == "" {
				key = fmt.Sprintf("task-%d", i)
			}
			c.Key(key)
			renderTaskRow(c, task, opts, tok)
		}
	})
}

func renderTaskRow(c *ui.Context, task Task, opts Options, tok theme.Tokens) {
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
		row.Background(tok.Surface.Hover)
	}
	if !reduced {
		row.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})
	}

	row.Children(func() {
		c.Key("status")
		renderStatusMark(c, task.Status, reduced, tok)

		c.Key("kind-tag")
		renderKindTag(c, task.Kind, tok)

		c.Key("title")
		titleText := ui.Text(c, task.Title).FontSize(theme.FontLabel).SingleLine().Ellipsis("…").
			Grow(1).MinWidth(0).AccessHidden(true)
		switch task.Status {
		case TaskRunning, TaskWaiting, TaskFailed:
			titleText.FontWeight(500).TextColor(tok.Text.Primary)
		default:
			titleText.TextColor(tok.Text.Muted)
		}

		if task.Elapsed != "" {
			c.Key("elapsed")
			ui.Text(c, task.Elapsed).FontSize(theme.FontCaption).FontFeatures("tnum").
				TextColor(tok.Text.Muted).SingleLine().Shrink(0).AccessHidden(true)
		}

		if hasActions {
			c.Key("actions")
			actions := ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center)
			actions.Children(func() {
				if canOpen {
					c.Key("open")
					button.IconButton(c, i18n.Text(c, "taskMonitorActionOpen", map[string]any{"title": task.Title}), icons.ExternalLink(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() { opts.OnOpen(task.ID) })
				}
				if canStop {
					c.Key("stop")
					button.IconButton(c, i18n.Text(c, "taskMonitorActionStop", map[string]any{"title": task.Title}), icons.Square(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() { opts.OnStop(task.ID) })
				}
				if canDismiss {
					c.Key("dismiss")
					button.IconButton(c, i18n.Text(c, "taskMonitorActionDismiss", map[string]any{"title": task.Title}), icons.X(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() { opts.OnDismiss(task.ID) })
				}
			})
			// Task actions have always appeared immediately on pointer or keyboard entry.
			overlay.ApplyActionReveal(c, row, actions, overlay.ActionRevealOptions{ReduceMotion: true})
		}
	})
}

func renderStatusMark(c *ui.Context, status TaskStatus, reduced bool, tok theme.Tokens) ui.Element {
	box := ui.Box(c).Size(16, 16).Shrink(0).Radius(8).Center().AccessHidden(true)
	switch status {
	case TaskRunning:
		return box.Children(func() {
			spinner.Spinner(c, spinner.Options{
				Size:         spinner.XSmall,
				Color:        tok.Status.Info.Mark,
				ReduceMotion: reduced,
			}).AccessHidden(true)
		})
	case TaskWaiting:
		return box.Background(tok.Status.Warning.Surface).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(tok.Status.Warning.Mark)
		})
	case TaskFailed:
		return box.Background(tok.Status.Danger.Surface).Children(func() {
			ui.Icon(c, icons.X()).Size(11, 11).TextColor(tok.Status.Danger.Mark)
		})
	case TaskCompleted:
		return box.Background(tok.Status.Success.Surface).Children(func() {
			ui.Icon(c, icons.Check()).Size(11, 11).TextColor(tok.Status.Success.Mark)
		})
	default: // TaskCanceled
		return box.Background(tok.Surface.Subtle).Children(func() {
			ui.Icon(c, icons.Slash()).Size(10, 10).TextColor(tok.Status.Neutral.Mark)
		})
	}
}

func renderTaskFooter(c *ui.Context, opts Options, bordered bool, tok theme.Tokens) ui.Element {
	footer := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center).Gap(8)
	if bordered {
		footer.Padding(6, 10).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
	} else {
		footer.Padding(4, 2, 0, 2)
	}
	return footer.Children(func() {
		ui.Box(c).Grow(1)
		c.Key("clear-finished")
		button.Button(c, i18n.Text(c, "taskMonitorClearFinished", nil), button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: opts.ReduceMotion,
			},
		}).Height(24).MinHeight(24).OnClick(func() {
			opts.OnClearFinished()
		})
	})
}

func renderCountBadge(c *ui.Context, count int, bg, fg ui.Color, reduced bool) {
	ui.Row(c).MinWidth(16).Height(16).Padding(0, 4).Radius(999).Clip().
		AlignItems(ui.Center).Justify(ui.Center).Background(bg).Shrink(0).Children(func() {
		motion.NumericText(c, fmt.Sprint(count), float64(count), motion.NumericOptions{
			Tempo:        motion.NumericCompact,
			ReduceMotion: reduced,
		}).FontSize(theme.FontMicro).FontWeight(600).LineHeight(1).TextColor(fg).SingleLine()
	})
}

func renderKindTag(c *ui.Context, kind TaskKind, tok theme.Tokens) {
	bg, fg := tok.Surface.Subtle, tok.Text.Muted
	switch kind {
	case TaskAgent:
		bg, fg = tok.Selection.TextSurface, tok.Selection.Text
	case TaskBuild:
		bg, fg = tok.Surface.Inset, tok.Text.Secondary
	}
	ui.Row(c).Height(18).Padding(0, 5).Radius(4).Shrink(0).
		AlignItems(ui.Center).Background(bg).AccessHidden(true).Children(func() {
		ui.Text(c, kindLabel(c, kind)).FontSize(theme.FontMicro).FontWeight(500).
			TextColor(fg).SingleLine()
	})
}
