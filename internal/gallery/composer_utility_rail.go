package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

const composerUtilityRailID = "composer-utility-rail"

type composerUtilityRailEntry struct {
	ID   string
	Mode string // "off", "auto", "always"
}

type composerUtilityRailDemo struct {
	Composer composer.State
	Context  *meter.ContextCapacityState
	composerTopTray
	composerExecutionSettings
	Seeded bool
}

type composerTopTray struct {
	Todo            checklist.TodoState
	Goal            composer.GoalState
	TasksPopover    taskmonitor.State
	TasksSidebar    taskmonitor.State
	Reorder         reorderlist.State
	RailItems       []composerUtilityRailEntry
	WorkingExecKey  string
	GoalStatusKey   string // "inactive", "active", "paused", "completed"
	GoalTitle       string
	Todos           []checklist.TodoItem
	Tasks           []taskmonitor.Task
	Round           int
	TurnFresh       bool
	TurnTick        int
	turnNextTick    time.Time
	TaskSeq         int
	OverflowOpen    bool
	ShowTaskSidebar bool
	WorkingSettings *composerWorkingSettings
	LastAction      string
	LastDetail      string
}

func (d *composerUtilityRailDemo) close() {
	d.Composer.Close()
	d.composerTopTray.close()
	if d.Context != nil {
		d.Context.Close()
	}
}

func (d *composerTopTray) close() {
	d.Todo.Open = false
	d.Goal.Close()
	d.TasksPopover.Close()
	d.TasksSidebar.Close()
}

func composerRailCopy(language, key string) string {
	return galleryText(language, "composerRail"+key)
}

func (d *composerUtilityRailDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.resetDemo(locale)
}

func (d *composerUtilityRailDemo) resetDemo(locale string) {
	d.Composer.ClearDraft()
	d.composerTopTray.reset(locale)
	d.ShowTaskSidebar = true
	d.composerExecutionSettings.reset()
	if d.Context != nil {
		d.Context.Close()
	}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-06",
			Window:   "win-1",
			Snapshot: "snap-06",
			Request:  "req-06",
			Source:   "observed",
		},
		Percent:              "28.5%",
		Used:                 meter.ContextAmount{Known: true, Amount: 57000, Text: "57k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 143000, Text: "143k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCopy(locale, "CatSystem"), Value: meter.ContextAmount{Known: true, Amount: 14000, Text: "14k"}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: composerToolbarCopy(locale, "CatFiles"), Value: meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: composerToolbarCopy(locale, "CatTools"), Value: meter.ContextAmount{Known: true, Amount: 9000, Text: "9k"}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
			{ID: "history", Name: composerToolbarCopy(locale, "CatHistory"), Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
		},
	})
	d.LastAction = ""
	d.LastDetail = ""
}

var defaultComposerRailSnapshot = [...]composerUtilityRailEntry{
	{ID: "todo", Mode: "auto"},
	{ID: "goal", Mode: "auto"},
	{ID: "tasks", Mode: "auto"},
	{ID: "side", Mode: "off"},
	{ID: "recap", Mode: "off"},
}

func (d *composerTopTray) resetWorkingDefaults() {
	d.WorkingSettings = newComposerWorkingSettings()
	d.RailItems = append([]composerUtilityRailEntry(nil), defaultComposerRailSnapshot[:]...)
}

func (d *composerTopTray) isWorkingDefault() bool {
	if !d.WorkingSettings.isDefault() {
		return false
	}
	if len(d.RailItems) != len(defaultComposerRailSnapshot) {
		return false
	}
	for i := range defaultComposerRailSnapshot {
		if d.RailItems[i] != defaultComposerRailSnapshot[i] {
			return false
		}
	}
	return true
}

func (d *composerTopTray) reset(locale string) {
	d.Todo.Open = false
	d.Goal.Close()
	d.TasksPopover.Close()
	d.TasksSidebar.SetExpanded(true)
	d.OverflowOpen = false
	d.WorkingExecKey = "working"
	d.Round = 1
	d.TurnFresh = false
	d.TurnTick = 0
	d.turnNextTick = time.Time{}
	d.GoalStatusKey = "active"
	d.GoalTitle = composerRailCopy(locale, "SeedGoalTitle")
	if d.WorkingSettings == nil {
		d.resetWorkingDefaults()
	}
	d.Todos = []checklist.TodoItem{
		{
			ID:     "todo-1",
			Title:  composerRailCopy(locale, "SeedTodo1"),
			Status: checklist.TodoCompleted,
		},
		{
			ID:          "todo-2",
			Title:       composerRailCopy(locale, "SeedTodo2"),
			ActiveTitle: composerRailCopy(locale, "SeedTodo2Active"),
			Status:      checklist.TodoInProgress,
		},
		{
			ID:     "todo-3",
			Title:  composerRailCopy(locale, "SeedTodo3"),
			Status: checklist.TodoPending,
		},
	}
	d.Tasks = []taskmonitor.Task{
		{
			ID:      "task-build",
			Title:   composerRailCopy(locale, "SeedTask1Title"),
			Kind:    taskmonitor.TaskBuild,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "18.4s",
			Summary: composerRailCopy(locale, "SeedTask1Summary"),
			CanStop: true,
			CanOpen: true,
		},
		{
			ID:      "task-agent",
			Title:   composerRailCopy(locale, "SeedTask2Title"),
			Kind:    taskmonitor.TaskAgent,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "41.2s",
			Summary: composerRailCopy(locale, "SeedTask2Summary"),
			CanStop: true,
			CanOpen: true,
		},
		{
			ID:         "task-test",
			Title:      composerRailCopy(locale, "SeedTask3Title"),
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "2.9s",
			Summary:    "exit 0",
			CanOpen:    true,
			CanDismiss: true,
		},
	}
	d.TaskSeq = 3
	d.LastAction = ""
	d.LastDetail = ""
}

func (d *composerTopTray) goalStatus() composer.GoalStatus {
	switch d.GoalStatusKey {
	case "active":
		return composer.GoalActive
	case "paused":
		return composer.GoalPaused
	case "completed":
		return composer.GoalCompleted
	default:
		return composer.GoalInactive
	}
}

func (d *composerTopTray) completionCommands(locale string) []composer.CompletionItem {
	return []composer.CompletionItem{
		{
			ID:          "cmd-goal",
			Trigger:     composer.TriggerCommand,
			Label:       "/goal",
			ShortToken:  "/goal",
			ArgHint:     composerRailCopy(locale, "CmdGoalArg"),
			Description: composerRailCopy(locale, "CmdGoalDesc"),
			Icon:        icons.Goal(),
		},
		{
			ID:              "cmd-side",
			Trigger:         composer.TriggerCommand,
			Label:           "/side",
			ShortToken:      "/side",
			ArgHint:         composerRailCopy(locale, "CmdSideArg"),
			Description:     composerRailCopy(locale, "CmdSideDesc"),
			Icon:            icons.MessageSquare(),
			ExecuteOnSelect: true,
		},
		{
			ID:              "cmd-recap",
			Trigger:         composer.TriggerCommand,
			Label:           "/recap",
			ShortToken:      "/recap",
			Description:     composerRailCopy(locale, "CmdRecapDesc"),
			Icon:            icons.History(),
			ExecuteOnSelect: true,
		},
	}
}

func splitComposerCommand(text string) (token, args string) {
	text = strings.TrimSpace(text)
	firstSpace := strings.IndexAny(text, " \t\n\r")
	if firstSpace < 0 {
		return text, ""
	}
	return text[:firstSpace], strings.TrimSpace(text[firstSpace:])
}

func (d *composerTopTray) runUtility(locale, token, args string) bool {
	switch token {
	case "/goal":
		if args == "" {
			args = composerRailCopy(locale, "SeedGoalTitle")
		}
		d.GoalTitle = args
		d.GoalStatusKey = "active"
		d.LastAction = "goal:start"
		d.LastDetail = galleryText(locale, "composerRailFeedbackGoalStarted", map[string]any{"title": args})
	case "/side", "/recap":
		d.LastAction = "utility:" + strings.TrimPrefix(token, "/")
		d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{"label": token})
	default:
		return false
	}
	return true
}

func (d *composerTopTray) taskMonitorOptions(locale string, flat bool) taskmonitor.Options {
	opts := taskmonitor.Options{
		Tasks:         d.Tasks,
		HideWhenEmpty: false,
		Flat:          flat,
		OnOpen: func(id string) {
			d.LastAction = "task-open:" + id
			d.LastDetail = galleryText(locale, "composerRailFeedbackTaskOpen", map[string]any{"id": id})
		},
		OnStop: func(id string) {
			for i := range d.Tasks {
				if d.Tasks[i].ID == id && d.Tasks[i].Status == taskmonitor.TaskRunning {
					d.Tasks[i].Status = taskmonitor.TaskCanceled
					d.Tasks[i].CanStop = false
					d.Tasks[i].CanDismiss = true
					d.Tasks[i].Summary = composerRailCopy(locale, "TaskStoppedSummary")
					break
				}
			}
			d.LastAction = "task-stop:" + id
			d.LastDetail = galleryText(locale, "composerRailFeedbackTaskStop", map[string]any{"id": id})
		},
		OnDismiss: func(id string) {
			next := make([]taskmonitor.Task, 0, len(d.Tasks))
			for _, tk := range d.Tasks {
				if tk.ID != id {
					next = append(next, tk)
				}
			}
			d.Tasks = next
			d.LastAction = "task-dismiss:" + id
			d.LastDetail = galleryText(locale, "composerRailFeedbackTaskDismiss", map[string]any{"id": id})
		},
		OnClearFinished: func() {
			next := make([]taskmonitor.Task, 0, len(d.Tasks))
			for _, tk := range d.Tasks {
				if tk.Status == taskmonitor.TaskRunning || tk.Status == taskmonitor.TaskWaiting {
					next = append(next, tk)
				}
			}
			d.Tasks = next
			d.LastAction = "task-clear"
			d.LastDetail = composerRailCopy(locale, "FeedbackTaskClear")
		},
	}
	if d.ShowTaskSidebar {
		opts.OnExpandAll = func() {
			d.TasksSidebar.SetExpanded(true)
			d.LastAction = "task-expand-sidebar"
			d.LastDetail = composerRailCopy(locale, "FeedbackTaskSidebar")
		}
	}
	return opts
}

func (d *composerTopTray) renderShortcutButton(c *ui.Context, locale, id string, compact bool) {
	label := "/side"
	icon := icons.MessageSquare()
	if id == "recap" {
		label = "/recap"
		icon = icons.History()
	}
	t := c.Theme()
	c.Key("rail-cmd-" + id)
	b := button.StyleButton(c, ui.Button(c, ""), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		ReduceMotion: compact,
	}).Height(24).MinHeight(24).Padding(0, 6).Gap(4).Label(label)
	fg := t.TextMuted.Alpha(.82)
	if b.Hovered() || b.Focused() {
		fg = t.Text
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(11.5, 11.5).TextColor(fg).AccessHidden(true)
		ui.Text(c, label).FontSize(11).TextColor(fg).SingleLine()
	})
	b.OnClick(func() {
		d.runUtility(locale, label, "")
	})
}

func (d *composerTopTray) hasVisibleUtility() bool {
	for _, item := range d.RailItems {
		if item.Mode == "off" {
			continue
		}
		switch item.ID {
		case "todo":
			if item.Mode == "always" || len(d.Todos) > 0 {
				return true
			}
		case "goal":
			if item.Mode == "always" || d.goalStatus() != composer.GoalInactive {
				return true
			}
		case "tasks":
			if item.Mode == "always" || len(d.Tasks) > 0 {
				return true
			}
		case "side", "recap":
			return true
		}
	}
	return false
}

func (d *composerTopTray) startTurn() {
	d.WorkingExecKey = "working"
	d.Round++
	d.TurnFresh = true
	d.TurnTick = 0
	d.turnNextTick = time.Time{}
}

func (d *composerTopTray) advanceTurnClock(now time.Time, active bool) time.Duration {
	_, running := d.workingExecution()
	if !active || !running || !d.TurnFresh {
		d.turnNextTick = time.Time{}
		return 0
	}
	if d.turnNextTick.IsZero() {
		d.turnNextTick = now.Add(time.Second)
		return time.Second
	}
	if !now.Before(d.turnNextTick) {
		steps := int(now.Sub(d.turnNextTick)/time.Second) + 1
		d.TurnTick += steps
		d.turnNextTick = d.turnNextTick.Add(time.Duration(steps) * time.Second)
	}
	wait := d.turnNextTick.Sub(now)
	if wait < time.Millisecond {
		wait = time.Millisecond
	}
	return wait
}

func (s *State) advanceComposerTurnClocks(c *ui.Context) {
	visible := !s.closed && c.WindowActive() && !c.WindowHidden()
	pageID := ""
	if s.Mode == "" {
		pageID = catalogEntry(s.Page).ID
	}
	composerModKey := browserModuleKey("AI 组件", "AI 输入框")
	now := c.Now()
	for _, slot := range []struct {
		tray  *composerTopTray
		shown bool
	}{
		{&s.Composers.ConversationForm.tray, s.Mode == "" && pageID == composerConversationID},
		{&s.Composers.ConversationModule.tray, s.moduleSectionActive(composerModKey, composerConversationID)},
		{&s.Composers.ConversationPreview.tray, false},
		{&s.Composers.OrchestrationForm.composerTopTray, s.Mode == "" && pageID == composerOrchestrationID && !s.Browser.OriginalSizeOpen},
		{&s.Composers.OrchestrationModule.composerTopTray, s.moduleSectionActive(composerModKey, composerOrchestrationID)},
		{&s.Composers.OrchestrationPreview.composerTopTray, false},
	} {
		if wait := slot.tray.advanceTurnClock(now, visible && slot.shown); wait > 0 {
			c.After(wait)
		}
	}
}

func (d *composerTopTray) workingExecution() (working.ExecutionState, bool) {
	switch d.WorkingExecKey {
	case "idle":
		return working.ExecutionUnspecified, false
	case "thinking":
		return working.ExecutionThinking, true
	case "waiting":
		return working.ExecutionWaiting, false
	case "paused":
		return working.ExecutionPaused, false
	case "failed":
		return working.ExecutionFailed, false
	case "completed":
		return working.ExecutionCompleted, false
	case "stopped":
		return working.ExecutionStopped, false
	default:
		return working.ExecutionWorking, true
	}
}

func (d *composerTopTray) renderExecutionControls(c *ui.Context) {
	locale := c.Locale()
	c.Key("working-phase")
	workingSettingGroup(c, workCopy(locale, "ExecutionSettings"), func() {
		segmented.Segmented(c, &d.WorkingExecKey, []segmented.SegmentOption{
			{ID: "working", Label: workCopy(locale, "Running")},
			{ID: "thinking", Label: workCopy(locale, "Thinking")},
			{ID: "waiting", Label: workCopy(locale, "Waiting")},
			{ID: "paused", Label: workCopy(locale, "Paused")},
			{ID: "completed", Label: workCopy(locale, "Completed")},
			{ID: "stopped", Label: workCopy(locale, "Stopped")},
			{ID: "failed", Label: workCopy(locale, "Failed")},
		}, segmented.Options{Label: workCopy(locale, "ExecutionSettings"), Size: button.Small})
	})
}

func (d *composerTopTray) renderTopTray(c *ui.Context, locale, session string, compactPreview bool) {
	t := c.Theme()
	c.Key("utility-top-tray")
	// Docked shoulder tray: inset 12 DIP on each side so the 16-DIP composer card
	// top corners stay crisp, seated flush with zero bottom gap.
	tray := ui.Box(c).FillWidth().MinWidth(0).Padding(0, 12, 0, 12)
	trayW := tray.Bounds().W
	if trayW <= 0 {
		trayW, _ = c.Size()
	}
	narrowRail := compactPreview || (trayW > 0 && trayW < 520)
	hasUtility := d.hasVisibleUtility()
	exec, isRunning := d.workingExecution()

	tray.Children(func() {
		ref := working.MetricsRef{
			Session: session,
			Thread:  "utility-rail",
			Round:   strconv.Itoa(d.Round),
			Window:  fmt.Sprintf("%s-%p", session, d),
		}
		terminal := exec == working.ExecutionStopped || exec == working.ExecutionFailed || exec == working.ExecutionCompleted
		outcome := ""
		if exec == working.ExecutionStopped {
			outcome = stateCopy(locale, "Stopped")
		} else if exec == working.ExecutionFailed {
			outcome = stateCopy(locale, "Failed")
		} else if exec == working.ExecutionCompleted {
			outcome = stateCopy(locale, "Completed")
		}
		settings := d.WorkingSettings
		motionReduced := compactPreview || settings.data.Reduced

		var trailing func(*ui.Context)
		if hasUtility {
			trailing = func(c *ui.Context) {
				var overflowCmds []string
				for _, item := range d.RailItems {
					if item.Mode == "off" {
						continue
					}
					switch item.ID {
					case "todo":
						if item.Mode == "auto" && len(d.Todos) == 0 {
							continue
						}
						c.Key("rail-todo")
						checklist.TodoPopover(c, &d.Todo, checklist.TodoOptions{
							Items:        d.Todos,
							HideCount:    true,
							ReduceMotion: motionReduced || !isRunning,
						})
					case "goal":
						c.Key("rail-goal")
						composer.GoalPopover(c, &d.Goal, composer.GoalOptions{
							Status:           d.goalStatus(),
							ShowWhenInactive: item.Mode == "always",
							Title:            d.GoalTitle,
							Summary:          composerRailCopy(locale, "SeedGoalSummary"),
							Elapsed:          "4m 18s",
							Rounds:           "6 / 12",
							Usage:            "42.8k tokens",
							BudgetRatio:      0.48,
							ReduceMotion:     motionReduced,
							OnPause: func() {
								d.GoalStatusKey = "paused"
								d.LastAction = "goal:pause"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalPaused")
							},
							OnResume: func() {
								d.GoalStatusKey = "active"
								d.LastAction = "goal:resume"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalResumed")
							},
							OnCancel: func() {
								d.GoalStatusKey = "inactive"
								d.LastAction = "goal:cancel"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalCanceled")
							},
							OnClear: func() {
								d.GoalStatusKey = "inactive"
								d.LastAction = "goal:clear"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalCleared")
							},
						})
					case "tasks":
						c.Key("rail-tasks")
						opts := d.taskMonitorOptions(locale, false)
						opts.HideWhenEmpty = item.Mode == "auto"
						opts.ReduceMotion = motionReduced
						taskmonitor.Popover(c, &d.TasksPopover, opts)
					case "side", "recap":
						if narrowRail {
							overflowCmds = append(overflowCmds, item.ID)
						} else {
							d.renderShortcutButton(c, locale, item.ID, compactPreview)
						}
					}
				}

				if len(overflowCmds) > 0 && !compactPreview {
					moreLabel := galleryText(locale, "menuBarMore")
					c.Key("rail-overflow-btn")
					moreBtn := button.StyleButton(c, ui.Button(c, ""), button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					}).Size(24, 24).Padding(0).HasPopup(ui.PopupMenu).Expanded(d.OverflowOpen).
						Label(moreLabel).Tooltip(moreLabel)
					moreBtn.Children(func() {
						ui.Icon(c, icons.Ellipsis()).Size(12.5, 12.5).TextColor(t.TextMuted).AccessHidden(true)
					})
					moreBtn.OnClick(func() { d.OverflowOpen = !d.OverflowOpen })
					if d.OverflowOpen {
						c.Key("rail-overflow-popover")
						surface.PopoverWith(c, moreBtn, &d.OverflowOpen, surface.PopoverOptions{
							Placement: surface.PopoverBelowEnd,
							Width:     152,
							Padding:   4,
							Gap:       4,
						}, func() {
							ui.Column(c).FillWidth().Gap(2).Children(func() {
								for _, cmdID := range overflowCmds {
									cmdID := cmdID
									label := "/side"
									icon := icons.MessageSquare()
									if cmdID == "recap" {
										label = "/recap"
										icon = icons.History()
									}
									c.Key("rail-overflow-" + cmdID)
									row := ui.ButtonBase(c).FillWidth().Height(28).Padding(0, 8).Radius(theme.TokensOf(c).Radius.Control).
										AlignItems(ui.Center).Gap(7).Cursor(ui.CursorPointer).Label(label)
									if row.Hovered() || row.Focused() {
										row.Background(t.SurfaceHover)
									}
									row.Children(func() {
										ui.Icon(c, icon).Size(12, 12).TextColor(t.TextMuted).AccessHidden(true)
										ui.Text(c, label).FontSize(12).TextColor(t.Text).SingleLine()
									})
									row.OnClick(func() {
										d.OverflowOpen = false
										d.runUtility(locale, label, "")
									})
								}
							})
						})
					}
				} else {
					d.OverflowOpen = false
				}
			}
		}

		c.Key("working-bar")
		working.WorkingBar(c, working.WorkingBarOptions{
			Visible:         d.WorkingExecKey != "idle",
			Docked:          true,
			Minimal:         settings.mode == "minimal",
			HideActivity:    !settings.showActivity,
			Execution:       exec,
			Activity:        working.WorkingActivityVariant(settings.data.activityIndex(5)),
			AnimateActivity: isRunning,
			ReduceMotion:    motionReduced,
			Trailing:        trailing,
			MetricsOptions:  settings.metricsForTurn(locale, ref, terminal, outcome, compactPreview, d.TurnFresh, d.TurnTick),
		})
	})
}

func (d *composerTopTray) itemMeta(locale, id string) (title, detail string, icon *ui.SVG) {
	switch id {
	case "todo":
		return composerRailCopy(locale, "ItemTodoTitle"), composerRailCopy(locale, "ItemTodoDetail"), icons.ListTodo()
	case "goal":
		return composerRailCopy(locale, "ItemGoalTitle"), composerRailCopy(locale, "ItemGoalDetail"), icons.Goal()
	case "tasks":
		return composerRailCopy(locale, "ItemTasksTitle"), composerRailCopy(locale, "ItemTasksDetail"), icons.Activity()
	case "side":
		return "/side", composerRailCopy(locale, "ItemSideDetail"), icons.MessageSquare()
	default:
		return "/recap", composerRailCopy(locale, "ItemRecapDetail"), icons.History()
	}
}

func (d *composerTopTray) feedback(locale string) string {
	if d.LastDetail != "" {
		return d.LastDetail
	}
	return composerRailCopy(locale, "FeedbackDefault")
}

func (d *composerTopTray) renderUtilitySettings(c *ui.Context, locale string) {
	t := c.Theme()
	ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
		ui.Text(c, composerRailCopy(locale, "ConfigHeading")).
			FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted).SingleLine()
		items := make([]reorderlist.Item, len(d.RailItems))
		for i := range d.RailItems {
			idx := i
			entry := d.RailItems[idx]
			title, _, icon := d.itemMeta(locale, entry.ID)
			items[idx] = reorderlist.Item{
				ID:    entry.ID,
				Title: title,
				Icon:  icon,
				Actions: func(c *ui.Context) {
					c.Key("rail-mode-" + entry.ID)
					opts := []picker.SelectOption{
						{ID: "off", Label: composerRailCopy(locale, "ModeOff")},
						{ID: "auto", Label: composerRailCopy(locale, "ModeAuto")},
						{ID: "always", Label: composerRailCopy(locale, "ModeAlways")},
					}
					if entry.ID == "side" || entry.ID == "recap" {
						opts = append(opts[:1], opts[2])
					}
					picker.Select(c, &d.RailItems[idx].Mode, opts, picker.SelectOptions{
						Label:   title + " · " + composerRailCopy(locale, "Visibility"),
						Variant: picker.SelectMinimal,
					}).Width(112)
				},
			}
		}
		c.Key("rail-reorder-list")
		reorderlist.List(c, &d.Reorder, items, reorderlist.Options{
			Surface:      reorderlist.SurfaceInset,
			DragHandle:   reorderlist.HandleRow,
			Compact:      true,
			HideNumbers:  true,
			ReduceMotion: d.WorkingSettings.data.Reduced,
			Label:        composerRailCopy(locale, "ConfigHeading"),
			OnReorder: func(m reorderlist.Move) {
				d.RailItems = reorderlist.MoveSlice(d.RailItems, m.From, m.To)
				d.LastAction = "rail-reorder"
				d.LastDetail = composerRailCopy(locale, "FeedbackReordered")
			},
		})
	})
}

func renderComposerUtilityRail(c *ui.Context, d *composerUtilityRailDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed(locale)
	d.WorkingSettings.model, d.WorkingSettings.effort = d.Model, d.Effort

	status := composer.StatusIdle
	if _, running := d.workingExecution(); running {
		status = composer.StatusStreaming
	}
	minLines, maxLines := 3, 6
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(720)
	stage.Children(func() {
		c.Key("composer-utility-rail-live")
		composer.Composer(c, &d.Composer, composer.Options{
			Label:              composerRailCopy(locale, "Label"),
			Placeholder:        composerRailCopy(locale, "Placeholder"),
			Status:             status,
			SendModeVisibility: composer.SendModeHidden,
			SubmitShortcut:     composer.SubmitEnter,
			MinLines:           minLines,
			MaxLines:           maxLines,
			ReduceMotion:       compactPreview,
			TopTray: func(c *ui.Context) {
				d.renderTopTray(c, locale, "composer-06", compactPreview)
			},
			Completion: composer.CompletionOptions{
				Items: d.completionCommands(locale),
				OnCommand: func(item composer.CompletionItem, args string) {
					d.runUtility(locale, item.ShortToken, args)
				},
			},
			Toolbar: composer.ToolbarOptions{
				Execution: d.composerExecutionSettings.options(locale, nil),
				Context: composer.ContextOptions{
					State:        d.Context,
					ReduceMotion: compactPreview,
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				trimmed := strings.TrimSpace(ev.Text)
				token, args := splitComposerCommand(trimmed)
				if d.runUtility(locale, token, args) {
					d.Composer.ClearDraft()
					return
				}
				d.LastAction = "submit"
				d.LastDetail = galleryText(locale, "composerRailFeedbackSubmit", map[string]any{"text": trimmed})
				d.Composer.ClearDraft()
			},
			OnStop: func() {
				d.WorkingExecKey = "stopped"
				d.LastAction = "stop"
				d.LastDetail = composerOrchCopy(locale, "FeedbackStopped")
			},
		})
	})
}

func renderComposerUtilityRailControls(c *ui.Context, d *composerUtilityRailDemo) {
	locale := c.Locale()
	t := c.Theme()
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(720).Gap(14).Children(func() {
		d.renderExecutionControls(c)
		ui.Text(c, composerRailCopy(locale, "GoalStatusHeading")).
			FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(t.TextMuted)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
			c.Key("rail-goal-seg")
			segmented.Segmented(c, &d.GoalStatusKey, []segmented.SegmentOption{
				{ID: "inactive", Label: composerRailCopy(locale, "GoalOff")},
				{ID: "active", Label: composerRailCopy(locale, "GoalActive")},
				{ID: "paused", Label: composerRailCopy(locale, "GoalPaused")},
				{ID: "completed", Label: composerRailCopy(locale, "GoalDone")},
			}, segmented.Options{})

			c.Key("rail-add-task")
			button.Button(c, composerRailCopy(locale, "BtnAddTask"), button.Options{
				Icon:  icons.Plus(),
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.TaskSeq++
				id := fmt.Sprintf("task-%d", d.TaskSeq)
				d.Tasks = append([]taskmonitor.Task{{
					ID:      id,
					Title:   galleryText(locale, "composerRailAddedTaskTitle", map[string]any{"n": fmt.Sprint(d.TaskSeq)}),
					Kind:    taskmonitor.TaskCommand,
					Status:  taskmonitor.TaskRunning,
					Elapsed: "0.4s",
					Summary: composerRailCopy(locale, "AddedTaskSummary"),
					CanStop: true,
					CanOpen: true,
				}}, d.Tasks...)
				d.LastAction = "task-add"
				d.LastDetail = galleryText(locale, "composerRailFeedbackTaskAdd", map[string]any{"n": fmt.Sprint(d.TaskSeq)})
			})

			c.Key("rail-reset")
			button.Button(c, composerOrchCopy(locale, "BtnReset"), button.Options{
				Icon:  icons.RotateCcw(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				d.resetDemo(locale)
			})
		})

		ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
			ui.Text(c, composerRailCopy(locale, "SidebarMirrorHeading")).
				FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(t.TextMuted).SingleLine()
			c.Key("rail-sidebar-panel")
			taskmonitor.Panel(c, &d.TasksSidebar, d.taskMonitorOptions(locale, true))
		})

		ui.Text(c, d.feedback(locale)).Role(ui.RoleStatus).
			FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
	})
}

func (d *composerUtilityRailDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/checklist, ui/composer, ui/taskmonitor, ui/working.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    TopTray: func(c *ui.Context) {
        bar := m.workingOptions()
        bar.Docked = true
        bar.Trailing = func(c *ui.Context) {
            checklist.TodoPopover(c, &m.Todo, checklist.TodoOptions{Items: m.Todos})
            composer.GoalPopover(c, &m.Goal, composer.GoalOptions{
                Status:   m.GoalStatus,
                Title:    m.GoalTitle,
                OnPause:  m.pauseGoal,
                OnResume: m.resumeGoal,
                OnCancel: m.cancelGoal,
            })
            taskmonitor.Popover(c, &m.TasksPopover, taskmonitor.Options{
                Tasks:  m.Tasks,
                OnOpen: m.openTaskLog,
                OnStop: m.stopTask,
            })
        }
        working.WorkingBar(c, bar)
    },
    Toolbar: composer.ToolbarOptions{
        Execution: m.executionOptions(),
        Context:   composer.ContextOptions{State: m.Context},
    },
    OnSubmit: m.handleSubmit,
})`
}

func (s *State) composerUtilityRailSections() []documentSection {
	d := &s.Composers.UtilityRailForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.UtilityRailModule
	}
	d.seed(s.locale)
	sections := []documentSection{
		{ID: "preview", Title: galleryText(s.locale, "documentSections01"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, composerRailCopy(c.Locale(), "Description")).
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID: composerUtilityRailID,
				Preview: func() {
					renderComposerUtilityRail(c, d, false)
				},
			})
		}},
		{ID: "state-controls", Title: composerRailCopy(s.locale, "ControlsHeading"), Body: func(c *ui.Context, _ float32) {
			if s.Browser.ModuleStageOnly {
				ui.Text(c, composerRailCopy(c.Locale(), "ControlsHeading")).Role(ui.RoleHeading).
					FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			}
			renderComposerUtilityRailControls(c, d)
		}},
		{ID: "working-settings", Title: composerRailCopy(s.locale, "WorkingHeading"), Body: func(c *ui.Context, _ float32) {
			if s.Browser.ModuleStageOnly {
				ui.Text(c, composerRailCopy(c.Locale(), "WorkingHeading")).Role(ui.RoleHeading).
					FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			}
			d.WorkingSettings.render(c, &d.composerTopTray)
		}},
	}
	if s.Browser.ModuleStageOnly {
		return sections
	}
	return append(sections, documentSection{
		ID:    "usage",
		Title: galleryText(s.locale, "documentSections02"),
		Body: func(c *ui.Context, _ float32) {
			s.documentCode(c, composerUtilityRailID, composerRailCopy(c.Locale(), "Title"), d.source())
		},
	})
}

func composerUtilityRailCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            763,
		ID:               composerUtilityRailID,
		Name:             composerRailCopy("zh-Hans", "Title"),
		ShortName:        galleryText("zh-Hans", "catalog_composer_utility_rail_short"),
		Purpose:          galleryText("zh-Hans", "catalog_composer_utility_rail_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		sourceFile:       "composer_utility_rail.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerUtilityRailSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerUtilityRailSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
