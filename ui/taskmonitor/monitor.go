package taskmonitor

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func taskMonitorSafeToken(raw string) bool {
	if len(raw) == 0 || len(raw) > 48 || strings.ContainsAny(raw, "\x00\r\n{}") {
		return false
	}
	for i := range len(raw) {
		if raw[i] < 0x20 || raw[i] == 0x7f {
			return false
		}
	}
	return true
}

func taskRowElementKey(key taskRowKey) string {
	if taskMonitorSafeToken(key.id) {
		return fmt.Sprintf("tm-row-k-%d-%s", key.occurrence, key.id)
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(key.id))
	return fmt.Sprintf("tm-row-h-%d-%016x", key.occurrence, h.Sum64())
}

func taskActionElementKey(target taskActionTarget) string {
	if !target.nonUnique {
		if taskMonitorSafeToken(target.key.id) {
			return fmt.Sprintf("tm-act-uk-%d-%s", target.key.occurrence, target.key.id)
		}
		h := fnv.New64a()
		_, _ = h.Write([]byte(target.key.id))
		return fmt.Sprintf("tm-act-uh-%d-%016x", target.key.occurrence, h.Sum64())
	}
	h := fnv.New64a()
	fp := target.fingerprint
	writePart := func(s string) {
		_, _ = h.Write([]byte(strconv.Itoa(len(s))))
		_, _ = h.Write([]byte{':'})
		_, _ = h.Write([]byte(s))
		_, _ = h.Write([]byte{0})
	}
	writePart(target.key.id)
	writePart(fp.id)
	writePart(fp.title)
	writePart(fp.summary)
	_, _ = fmt.Fprintf(h, "%d:%d:%t:%t:%t:%t", fp.kind, fp.status, fp.canOpen, fp.canStop, fp.canDismiss, target.ambiguous)
	return fmt.Sprintf("tm-act-nh-%d-%016x", target.key.occurrence, h.Sum64())
}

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
	tok := theme.TokensOf(c)
	title := resolveTitle(c, opts)
	desc := triggerDescription(c, counts)

	trigger := button.StyleButton(c, ui.ButtonBase(c), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: opts.ReduceMotion,
	}).Bind(&state.trigger).Height(24).MinHeight(24).Padding(0, 6).Gap(4).
		FontFeatures("tnum").Label(title).Description(desc).
		HasPopup(ui.PopupDialog)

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
			}).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
		default:
			c.Key("trigger-empty")
			ui.Icon(c, icons.Activity()).Size(12.5, 12.5).TextColor(tok.Text.Tertiary).AccessHidden(true)
		}
	})

	trigger.OnClick(func() { state.Open = !state.Open })
	mount.Bind(c, trigger, "taskmonitor-mount", state, (*State).Close)
	available := overlay.WatchAnchor(c, trigger, &state.Open, nil)
	trigger.Expanded(state.Open)
	if available == nil {
		return trigger
	}

	w, h := c.Size()
	bounds := trigger.Bounds()
	const gap, edge, maxHeight float32 = 6, 12, 340
	above := bounds.Y - edge - gap
	below := h - bounds.Y - bounds.H - edge - gap
	room, marginTop, marginBottom := above, float32(0), gap
	at, self := ui.AnchorTopEnd, ui.AnchorBottomEnd
	if above < maxHeight && below > above {
		room, marginTop, marginBottom = below, gap, 0
		at, self = ui.AnchorBottomEnd, ui.AnchorTopEnd
	}
	panelWidth := min(float32(368), max(float32(1), w-2*edge))

	panel := ui.PopoverBase(c.Key(fmt.Sprintf("tm-pop-%d", trigger.ID())), trigger, &state.Open, func(panel ui.Element) {
		panel.Column().Width(panelWidth).MaxHeight(max(1, min(maxHeight, room))).MinWidth(0).
			Padding(0).Gap(0).Clip().AttachEdgeMargin(edge).Margin(marginTop, 0, marginBottom, 0).
			AttachTo(trigger, at, self).Label(title)
		tok.ApplyFloating(panel)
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
			ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(600).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			if counts.total > 0 {
				ui.Text(c, triggerDescription(c, counts)).FontSize(tok.Typography.Caption).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
			if opts.OnExpandAll != nil {
				c.Key("expand-all")
				button.IconButton(c, i18n.Text(c, "taskMonitorExpandAll", nil), icons.PanelRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: opts.ReduceMotion,
				}).Size(24, 24).OnClick(func() {
					if available() {
						state.Open = false
						opts.OnExpandAll()
					}
				})
			}
			c.Key("close")
			button.IconButton(c, i18n.Text(c, "taskMonitorClose", nil), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: opts.ReduceMotion,
			}).Size(24, 24).OnClick(func() {
				if available() {
					state.Open = false
					state.trigger.Focus(c)
				}
			})
		})

		// Scrollable task list
		backdrop := tok.Surface.Overlay
		ui.Scroll(c).FillWidth().MinHeight(0).MaxHeight(248).Shrink(1).
			TrackScroll(&state.scroll).Scrollbars(true).Children(func() {
			renderTaskList(c, opts, title, tok, backdrop, available).Padding(6, 8, 8, 8)
		})

		// Optional footer when finished tasks can be cleared
		renderTaskFooter(c, opts, counts, true, tok, available)
	})

	if panel.Dismissed() && !trigger.PressedOutside() {
		state.trigger.Focus(c)
	}
	return trigger
}

func statusDot(c *ui.Context, color ui.Color) ui.Element {
	return ui.Box(c).Size(6, 6).Shrink(0).Radius(theme.RadiusPill).Background(color).AccessHidden(true)
}

func renderTaskList(c *ui.Context, opts Options, listLabel string, tok theme.Tokens, rowBackdrop ui.Color, available func() bool) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(2).Role(ui.RoleList).Label(listLabel).Children(func() {
		if len(opts.Tasks) == 0 {
			ui.Text(c, i18n.Text(c, "taskMonitorEmpty", nil)).FontSize(tok.Typography.Caption).
				TextColor(tok.Text.Muted).Padding(12, 6)
			return
		}
		visitTaskRows(opts.Tasks, func(task Task, rowKey taskRowKey, target taskActionTarget) {
			renderTaskRow(c.Key(taskRowElementKey(rowKey)), target, task, opts, tok, rowBackdrop, available)
		})
	})
}

type taskAction string

const (
	openTask    taskAction = "open"
	stopTask    taskAction = "stop"
	dismissTask taskAction = "dismiss"
)

func (a taskAction) callback(task Task, opts Options) func(string) {
	switch {
	case a == openTask && task.CanOpen:
		return opts.OnOpen
	case a == stopTask && task.CanStop && (task.Status == TaskRunning || task.Status == TaskWaiting):
		return opts.OnStop
	case a == dismissTask && task.CanDismiss && task.Status.isFinished():
		return opts.OnDismiss
	}
	return nil
}

func (a taskAction) invoke(target taskActionTarget, opts Options) {
	task, ok := target.lookup(opts.Tasks)
	if !ok {
		return
	}
	if callback := a.callback(task, opts); callback != nil {
		callback(task.ID)
	}
}

func renderTaskRow(c *ui.Context, target taskActionTarget, task Task, opts Options, tok theme.Tokens, rowBackdrop ui.Color, available func() bool) {
	reduced := motion.Reduced(c, opts.ReduceMotion)
	rtl := c.Direction() == ui.RightToLeft
	rowLabel := i18n.Text(c, "taskMonitorRowAccessible", map[string]any{
		"title":  task.Title,
		"kind":   kindLabel(c, task.Kind),
		"status": statusLabel(c, task.Status),
	})

	canOpen := !target.ambiguous && openTask.callback(task, opts) != nil
	canStop := !target.ambiguous && stopTask.callback(task, opts) != nil
	canDismiss := !target.ambiguous && dismissTask.callback(task, opts) != nil
	hasActions := canOpen || canStop || canDismiss

	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(32).Padding(4, 8).Gap(6).
		Radius(tok.Radius.Control).AlignItems(ui.Center).Role(ui.RoleListItem).Label(rowLabel)
	if task.Summary != "" {
		row.Tooltip(task.Summary)
	}
	rowActive := !row.IsDisabled() && (row.Hovered() || row.FocusWithin())
	if rowActive {
		row.Background(tok.Surface.Hover)
	}
	if !reduced {
		row.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
	}

	row.Children(func() {
		c.Key("status")
		renderStatusMark(c, task.Status, reduced, tok)

		c.Key("kind-icon")
		renderKindIcon(c, task.Kind, tok)

		c.Key("title")
		titleText := ui.Text(c, task.Title).FontSize(tok.Typography.Label).SingleLine().Ellipsis("…").
			Grow(1).MinWidth(0).AccessHidden(true)
		switch task.Status {
		case TaskFailed:
			titleText.FontWeight(500).TextColor(tok.Status.Danger.Text)
		case TaskRunning, TaskWaiting:
			titleText.FontWeight(500).TextColor(tok.Text.Primary)
		default:
			titleText.TextColor(tok.Text.Muted)
		}

		if task.Elapsed != "" {
			c.Key("elapsed")
			ui.Text(c, task.Elapsed).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(tok.Text.Muted).SingleLine().Shrink(0).AccessHidden(true)
		}

		if hasActions {
			// Float row actions over the trailing edge so resting rows use the full
			// width without reserving dead space, while keeping buttons reachable by Tab.
			const fadeW float32 = 14
			hoverFill := theme.Composite(tok.Surface.Hover, rowBackdrop)
			// Changing an occurrence's fingerprint changes its native button
			// identity, so a release cannot hit the replacement's buttons.
			c.Key(taskActionElementKey(target))
			actions := ui.Row(c).Absolute().Top(0).Bottom(0).AlignItems(ui.Center).Gap(2)
			if rtl {
				actions.Left(0).Padding(0, fadeW, 0, 4).Radius(tok.Radius.Control, 0, 0, tok.Radius.Control)
			} else {
				actions.Right(0).Padding(0, 4, 0, fadeW).Radius(0, tok.Radius.Control, tok.Radius.Control, 0)
			}
			actions.Draw(func(p *ui.Painter, r ui.Rect) {
				paintRowActionFade(p, r, fadeW, hoverFill, rtl)
			})
			actions.Children(func() {
				action := func(a taskAction, label string, icon *ui.SVG) {
					button.IconButton(c.Key(string(a)), i18n.Text(c, label, map[string]any{"title": task.Title}), icon, button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: opts.ReduceMotion,
					}).Size(22, 22).OnClick(func() {
						if available() {
							a.invoke(target, opts)
						}
					})
				}
				if canOpen {
					action(openTask, "taskMonitorActionOpen", icons.ExternalLink())
				}
				if canStop {
					action(stopTask, "taskMonitorActionStop", icons.Square())
				}
				if canDismiss {
					action(dismissTask, "taskMonitorActionDismiss", icons.X())
				}
			})
			// Task actions appear immediately on pointer or keyboard entry.
			overlay.ApplyActionReveal(c, row, actions, overlay.ActionRevealOptions{ReduceMotion: true})
		}
	})
}

func renderStatusMark(c *ui.Context, status TaskStatus, reduced bool, tok theme.Tokens) ui.Element {
	box := ui.Box(c).Size(16, 16).Shrink(0).Radius(theme.RadiusPill).Center().AccessHidden(true)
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
			ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(tok.Status.Warning.Mark)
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

func renderTaskFooter(c *ui.Context, opts Options, counts taskCounts, bordered bool, tok theme.Tokens, available func() bool) {
	if !counts.canClear(opts) {
		return
	}
	footer := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center).Gap(8)
	if bordered {
		footer.Padding(6, 10).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
	} else {
		footer.Padding(4, 2, 0, 2)
	}
	footer.Children(func() {
		ui.Box(c).Grow(1)
		c.Key("clear-finished")
		button.Button(c, i18n.Text(c, "taskMonitorClearFinished", nil), button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: opts.ReduceMotion,
			},
		}).Height(24).MinHeight(24).OnClick(func() {
			if available() && countTasks(opts.Tasks).canClear(opts) {
				opts.OnClearFinished()
			}
		})
	})
}

func renderCountBadge(c *ui.Context, count int, bg, fg ui.Color, reduced bool) {
	tok := theme.TokensOf(c)
	ui.Row(c).MinWidth(16).Height(16).Padding(0, 4).Radius(theme.RadiusPill).Clip().
		AlignItems(ui.Center).Justify(ui.Center).Background(bg).Shrink(0).Children(func() {
		motion.NumericText(c, fmt.Sprint(count), float64(count), motion.NumericOptions{
			Tempo:        motion.NumericCompact,
			ReduceMotion: reduced,
		}).FontSize(tok.Typography.Micro).FontWeight(600).LineHeight(1).TextColor(fg).SingleLine()
	})
}

func paintRowActionFade(p *ui.Painter, r ui.Rect, fadeW float32, fill ui.Color, rtl bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	fw := min(fadeW, r.W)
	const steps = 6
	stepW := fw / float32(steps)
	solidX, fadeStartX := r.X+fw, r.X
	if rtl {
		solidX, fadeStartX = r.X, r.X+r.W-fw
	}
	if r.W > fw {
		p.Fill(ui.Rect{X: solidX, Y: r.Y, W: r.W - fw, H: r.H}, fill, 0)
	}
	for i := range steps {
		step := i + 1
		if rtl {
			step = steps - i
		}
		ratio := float32(step) / float32(steps)
		p.Fill(ui.Rect{X: fadeStartX + float32(i)*stepW, Y: r.Y, W: stepW + 0.5, H: r.H}, fill.Alpha(ratio), 0)
	}
}

func renderKindIcon(c *ui.Context, kind TaskKind, tok theme.Tokens) {
	icon := icons.Terminal()
	fg := tok.Text.Muted
	switch kind {
	case TaskAgent:
		icon, fg = icons.Bot(), tok.Selection.Text
	case TaskBuild:
		icon, fg = icons.Hammer(), tok.Text.Secondary
	case TaskSchedule:
		icon, fg = icons.Clock(), tok.Text.Muted
	}
	label := kindLabel(c, kind)
	ui.Box(c).Size(16, 16).Shrink(0).Center().Role(ui.RoleImage).Label(label).Tooltip(label).Children(func() {
		ui.Icon(c, icon).Size(12, 12).TextColor(fg).AccessHidden(true)
	})
}
