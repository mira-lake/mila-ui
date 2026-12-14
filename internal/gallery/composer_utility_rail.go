package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	changed, tick *ui.Signal[int]
	cancelTurn    func()
	closed        bool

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
	OverflowOpen    *ui.Signal[bool]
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
	d.closed = true
	d.advanceTurnClock(time.Time{}, false)
	d.Todo.Close()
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
	defer d.changed.Notify()
	d.WorkingSettings = newComposerWorkingSettings()
	d.RailItems = append([]composerUtilityRailEntry(nil), defaultComposerRailSnapshot[:]...)
}

func (d *composerTopTray) isWorkingDefault() bool {
	d.changed.Get()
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
	d.Todo.Close()
	d.Goal.Close()
	d.TasksPopover.Close()
	if d.changed == nil {
		d.changed = ui.NewSignal(0)
		d.tick = ui.NewSignal(0)
		d.OverflowOpen = ui.NewSignal(false)
	} else {
		d.TasksSidebar.SetExpanded(true)
		d.OverflowOpen.Set(false)
		defer d.changed.Notify()
	}
	d.WorkingExecKey = "working"
	d.Round = 1
	d.TurnFresh = false
	d.TurnTick = 0
	d.turnNextTick = time.Time{}
	d.GoalStatusKey = "active"
	d.GoalTitle = composerRailCopy(locale, "SeedGoalTitle")
	if d.WorkingSettings == nil {
		d.WorkingSettings = newComposerWorkingSettings()
		d.RailItems = append([]composerUtilityRailEntry(nil), defaultComposerRailSnapshot[:]...)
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
			ID:      "task-watch",
			Title:   composerRailCopy(locale, "SeedTask2Title"),
			Kind:    taskmonitor.TaskCommand,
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
	d.changed.Notify()
	return true
}

func (d *composerTopTray) taskMonitorOptions(locale string, flat bool) taskmonitor.Options {
	opts := taskmonitor.Options{
		HideWhenEmpty: false,
		Flat:          flat,
		OnOpen: func(id string) {
			defer d.changed.Notify()
			d.LastAction = "task-open:" + id
			d.LastDetail = galleryText(locale, "composerRailFeedbackTaskOpen", map[string]any{"id": id})
		},
		OnStop: func(id string) {
			defer d.changed.Notify()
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
			defer d.changed.Notify()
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
			defer d.changed.Notify()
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
			defer d.changed.Notify()
			d.TasksSidebar.SetExpanded(true)
			d.LastAction = "task-expand-sidebar"
			d.LastDetail = composerRailCopy(locale, "FeedbackTaskSidebar")
		}
	}
	return opts
}

func (d *composerTopTray) renderShortcutButton(locale, id string, compact bool) {
	label := "/side"
	icon := icons.MessageSquare()
	if id == "recap" {
		label = "/recap"
		icon = icons.History()
	}

	b := button.StyleButton(ui.Button(""), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Key("rail-cmd-"+id).Style(style.Height(24), style.MinHeight(24), style.Padding(0, 6), style.Gap(4)).Label(label)
	fg := style.Palette.TextMuted.Alpha(.82)
	b.Children(func() {
		ui.Icon(icon).Style(style.Width(11.5), style.Height(11.5), style.TextColor(fg)).AccessHidden(true)

		ui.Text(label).Style(style.FontSize(11), style.TextColor(fg), style.SingleLine(true))
	})
	composerAction(b, func() {
		defer d.changed.Notify()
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
	defer d.changed.Notify()
	d.WorkingExecKey = "working"
	d.Round++
	d.TurnFresh = true
	d.TurnTick = 0
	d.turnNextTick = time.Time{}
}

func (d *composerTopTray) advanceTurnClock(now time.Time, active bool) time.Duration {
	_, running := d.workingExecution()
	if !active || !running || !d.TurnFresh || d.closed {
		if d.cancelTurn != nil {
			d.cancelTurn()
			d.cancelTurn = nil
		}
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

// Only the visible stage owns the deadline. A newly dispatched turn
// starts at zero, including when it immediately follows another.
func (d *composerTopTray) bindTurnClock(stage ui.Element) {
	c := ui.Current()
	visible := stage.InView(ui.InViewOptions{})
	var schedule func()
	schedule = func() {
		d.cancelTurn = nil
		before := d.TurnTick
		wait := d.advanceTurnClock(c.Now(), visible.Peek() && c.WindowActive().Peek() && !c.WindowHidden().Peek())
		if wait > 0 {
			d.cancelTurn = c.After(wait, schedule)
		}
		if d.TurnTick != before {
			d.tick.Notify()
		}
	}
	ui.Watch(func() int {
		d.changed.Get()
		_, running := d.workingExecution()
		if d.TurnFresh && running && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get() {
			return d.Round
		}
		return 0
	}, func(round, _ int) {
		d.advanceTurnClock(c.Now(), false)
		if round > 0 {
			schedule()
		}
	})
	ui.OnCleanup(func() { d.advanceTurnClock(c.Now(), false) })
}

func (d *composerTopTray) bindExecution(e *composerExecutionSettings) {
	type info struct {
		settings      *composerWorkingSettings
		model, effort string
	}
	readers.WatchSnapshot(func() info {
		d.changed.Get()
		e.selection.Get()
		e.effortChange.Get()
		return info{d.WorkingSettings, e.Model, e.Effort}
	}, func(v, _ info) {
		v.settings.model, v.settings.effort = v.model, v.effort
		d.tick.Notify()
	})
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

func (d *composerTopTray) renderExecutionControls() {
	c := ui.Current()
	locale := c.Locale()

	phase := ui.NewSignal(d.WorkingExecKey)
	ui.Watch(func() string { d.changed.Get(); return d.WorkingExecKey }, func(v, _ string) { phase.Set(v) })
	workingSettingGroup(workCopy(locale, "ExecutionSettings"), func() {
		segmented.Segmented(phase, []segmented.SegmentOption{
			{ID: "working", Label: workCopy(locale, "Running")},
			{ID: "thinking", Label: workCopy(locale, "Thinking")},
			{ID: "waiting", Label: workCopy(locale, "Waiting")},
			{ID: "paused", Label: workCopy(locale, "Paused")},
			{ID: "completed", Label: workCopy(locale, "Completed")},
			{ID: "stopped", Label: workCopy(locale, "Stopped")},
			{ID: "failed", Label: workCopy(locale, "Failed")},
		}, segmented.Options{Label: prop.Str(workCopy(locale, "ExecutionSettings")), Size: button.Small, OnChange: func(v string) { d.WorkingExecKey = v; d.changed.Notify() }}).Key("working-phase")
	})
}

func (d *composerTopTray) renderTopTray(locale, session string, compactPreview bool) {
	tray := ui.Column().Key("utility-top-tray").Style(style.Width(style.Fill), style.MinWidth(0), style.PaddingX(12))
	narrow := ui.NewMemo(func() bool { w := tray.Size().Get().Width; return compactPreview || w > 0 && w < 520 })
	reduced := func() bool { d.changed.Get(); return compactPreview || d.WorkingSettings.data.Reduced }
	type trayBarCfg struct {
		minimal      bool
		hideActivity bool
		activity     working.ActivityVariant
		hasUtility   bool
		idsKey       string
		detailIDsKey string
	}
	readBarCfg := func() trayBarCfg {
		d.changed.Get()
		settings := d.WorkingSettings
		m := settings.metricsForTurn(locale, working.MetricsRef{}, false, "", compactPreview, false, 0)
		return trayBarCfg{
			minimal:      settings.mode == "minimal",
			hideActivity: !settings.showActivity,
			activity:     working.ActivityVariant(settings.data.activityIndex(5)),
			hasUtility:   d.hasVisibleUtility(),
			idsKey:       strings.Join(m.IDs, ","),
			detailIDsKey: strings.Join(m.DetailIDs, ","),
		}
	}
	readBarData := func() working.BarData {
		d.changed.Get()
		d.tick.Get()
		exec, isRunning := d.workingExecution()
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
		m := d.WorkingSettings.metricsForTurn(locale, ref, terminal, outcome, compactPreview, d.TurnFresh, d.TurnTick)
		return working.BarData{
			Snapshot:        m.Snapshot,
			Slot:            m.Slot,
			Visible:         d.WorkingExecKey != "idle",
			Execution:       exec,
			AnimateActivity: isRunning,
		}
	}
	buildTrailing := func() {
		ui.DynamicOn(func() string {
			d.changed.Get()
			var ids strings.Builder
			for _, item := range d.RailItems {
				if item.Mode == "off" || item.Mode == "auto" && (item.ID == "todo" && len(d.Todos) == 0 || item.ID == "goal" && d.goalStatus() == composer.GoalInactive) {
					continue
				}
				ids.WriteString(item.ID + ":" + item.Mode + ",")
			}
			if narrow.Get() {
				ids.WriteString("narrow")
			}
			return ids.String()
		}, func(_ string) {
			narrowRail := narrow.Peek()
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
					galleryWithReduced(func() bool { _, running := d.workingExecution(); return reduced() || !running }, func() {
						checklist.TodoPopover(&d.Todo, func() []checklist.TodoItem { d.changed.Get(); return d.Todos }, checklist.TodoOptions{
							HideCount: true,
						}).Key("rail-todo")
					})
				case "goal":
					composer.GoalPopover(&d.Goal, composer.GoalOptions{OptionsFunc: func() composer.GoalOptions {
						d.changed.Get()
						return composer.GoalOptions{
							Status:           d.goalStatus(),
							ShowWhenInactive: item.Mode == "always",
							Title:            d.GoalTitle,
							Summary:          composerRailCopy(locale, "SeedGoalSummary"),
							Elapsed:          "4m 18s",
							Rounds:           "6 / 12",
							Usage:            "42.8k tokens",
							BudgetRatio:      0.48,
							ReduceMotion:     reduced(),
							OnPause: func() {
								defer d.changed.Notify()
								d.GoalStatusKey = "paused"
								d.LastAction = "goal:pause"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalPaused")
							},
							OnResume: func() {
								defer d.changed.Notify()
								d.GoalStatusKey = "active"
								d.LastAction = "goal:resume"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalResumed")
							},
							OnCancel: func() {
								defer d.changed.Notify()
								d.GoalStatusKey = "inactive"
								d.LastAction = "goal:cancel"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalCanceled")
							},
							OnClear: func() {
								defer d.changed.Notify()
								d.GoalStatusKey = "inactive"
								d.LastAction = "goal:clear"
								d.LastDetail = composerRailCopy(locale, "FeedbackGoalCleared")
							},
						}
					}}).Key("rail-goal")
				case "tasks":
					opts := d.taskMonitorOptions(locale, false)
					opts.HideWhenEmpty = item.Mode == "auto"
					galleryWithReduced(reduced, func() {
						taskmonitor.Popover(&d.TasksPopover, func() []taskmonitor.Task { d.changed.Get(); return d.Tasks }, opts).Key("rail-tasks")
					})
				case "side", "recap":
					if narrowRail {
						overflowCmds = append(overflowCmds, item.ID)
					} else {
						d.renderShortcutButton(locale, item.ID, compactPreview)
					}
				}
			}

			if len(overflowCmds) > 0 && !compactPreview {
				moreLabel := galleryText(locale, "menuBarMore")

				moreBtn := button.StyleButton(ui.Button(""), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).Key("rail-overflow-btn").Style(style.Size(24), style.Padding(0)).HasPopup(ui.PopupMenu).Expanded(d.OverflowOpen).
					Label(moreLabel).Tooltip(moreLabel)
				moreBtn.Children(func() {
					ui.Icon(icons.Ellipsis()).Style(style.Width(12.5), style.Height(12.5), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
				})
				composerAction(moreBtn, toggleFlag(d.OverflowOpen))
				surface.PopoverWith(moreBtn, d.OverflowOpen, surface.PopoverOptions{
					Placement: surface.PlacementBelowEnd,
					Width:     152,
					Padding:   4,
					Gap:       4,
				}, func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
						for _, cmdID := range overflowCmds {
							cmdID := cmdID
							label := "/side"
							icon := icons.MessageSquare()
							if cmdID == "recap" {
								label = "/recap"
								icon = icons.History()
							}

							row := button.StyleButton(ui.Button(""), button.Style{Variant: button.Quiet, Size: button.Small}).Key("rail-overflow-"+cmdID).Style(style.Width(style.Fill), style.Height(28), style.Padding(0, 8), paintutil.ControlRadius(theme.TokensOf()), style.Align(style.Center), style.Gap(7), style.Cursor(style.CursorPointer)).Label(label)

							row.Style(style.Hover(style.Background(style.Palette.SurfaceHover)), style.Focused(style.Background(style.Palette.SurfaceHover)))
							row.Children(func() {
								ui.Icon(icon).Style(style.Width(12), style.Height(12), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
								ui.Text(label).Style(style.FontSize(12), style.TextColor(style.Palette.Text), style.SingleLine(true))
							})
							composerAction(row, func() {
								defer d.changed.Notify()
								d.OverflowOpen.Set(false)
								d.runUtility(locale, label, "")
							})
						}
					})
				})
			}
		})
	}
	tray.Children(func() {
		galleryWithReduced(reduced, func() {
			ui.DynamicOn(readBarCfg, func(cfg trayBarCfg) {
				m := d.WorkingSettings.metricsForTurn(locale, working.MetricsRef{}, false, "", compactPreview, false, 0)
				var trailing func()
				if cfg.hasUtility {
					trailing = buildTrailing
				}
				working.WorkingBar(readBarData, working.BarOptions{
					MetricsOptions: m.MetricsOptions,
					Activity:       cfg.activity,
					Docked:         true,
					Minimal:        cfg.minimal,
					HideActivity:   cfg.hideActivity,
					Trailing:       trailing,
				}).Key("working-bar")
			})
		}, style.Width(style.Fill), style.MinWidth(0))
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

func (d *composerTopTray) renderUtilitySettings(locale string) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		ui.Text(composerRailCopy(locale, "ConfigHeading")).
			Style(composerCaptionSize(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		order := ui.NewSignal(0)
		items := func() []reorderlist.Item {
			order.Get()
			items := make([]reorderlist.Item, len(d.RailItems))
			for i := range d.RailItems {
				idx := i
				entry := d.RailItems[idx]
				title, _, icon := d.itemMeta(locale, entry.ID)
				items[idx] = reorderlist.Item{
					ID:    entry.ID,
					Title: title,
					Icon:  icon,
					Actions: func() {
						mode := ui.NewSignal(entry.Mode)
						opts := []picker.SelectOption{
							{ID: "off", Label: composerRailCopy(locale, "ModeOff")},
							{ID: "auto", Label: composerRailCopy(locale, "ModeAuto")},
							{ID: "always", Label: composerRailCopy(locale, "ModeAlways")},
						}
						if entry.ID == "side" || entry.ID == "recap" {
							opts = append(opts[:1], opts[2])
						}
						picker.Select(mode, opts, picker.SelectOptions{
							OnChange: func() {
								v := mode.Peek()
								for i := range d.RailItems {
									if d.RailItems[i].ID == entry.ID {
										d.RailItems[i].Mode = v
										d.changed.Notify()
										break
									}
								}
							},
							Label:   prop.Str(title + " · " + composerRailCopy(locale, "Visibility")),
							Variant: picker.SelectMinimal,
						}).Key("rail-mode-" + entry.ID).Style(style.Width(112))
					},
				}
			}

			return items
		}
		galleryWithReduced(func() bool { d.changed.Get(); return d.WorkingSettings.data.Reduced }, func() {
			reorderlist.List(&d.Reorder, items, reorderlist.Options{
				Surface:     reorderlist.SurfaceInset,
				DragHandle:  reorderlist.HandleRow,
				Compact:     true,
				HideNumbers: true,
				Label:       prop.Str(composerRailCopy(locale, "ConfigHeading")),
				OnReorder: func(m reorderlist.Move) {
					defer d.changed.Notify()
					defer order.Notify()
					d.RailItems = reorderlist.MoveSlice(d.RailItems, m.From, m.To)
					d.LastAction = "rail-reorder"
					d.LastDetail = composerRailCopy(locale, "FeedbackReordered")
				},
			}).Key("rail-reorder-list")
		}, style.Width(style.Fill), style.MinWidth(0))
	})
}

func renderComposerUtilityRail(d *composerUtilityRailDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seed(locale)
	d.bindExecution(&d.composerExecutionSettings)
	status := readers.Memo(func() composer.Status {
		d.changed.Get()
		if _, running := d.workingExecution(); running {
			return composer.StatusStreaming
		}
		return composer.StatusIdle
	})
	minLines, maxLines := 3, 6
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(720))
	stage.Children(func() {
		composer.Composer(&d.Composer, composer.Options{OptionsFunc: func() composer.Options {
			return composer.Options{
				Label:              composerRailCopy(locale, "Label"),
				Placeholder:        composerRailCopy(locale, "Placeholder"),
				Status:             status.Get(),
				SendModeVisibility: composer.SendModeHidden,
				SubmitShortcut:     composer.SubmitEnter,
				MinLines:           minLines,
				MaxLines:           maxLines,
				ReduceMotion:       compactPreview,
				TopTray: func() {
					d.renderTopTray(locale, "composer-06", compactPreview)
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
					defer d.changed.Notify()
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
					defer d.changed.Notify()
					d.WorkingExecKey = "stopped"
					d.LastAction = "stop"
					d.LastDetail = composerOrchCopy(locale, "FeedbackStopped")
				},
			}
		}}).Key("composer-utility-rail-live")
	})
}

func renderComposerUtilityRailControls(d *composerUtilityRailDemo) {
	c := ui.Current()
	locale := c.Locale()

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(720), style.Gap(14)).Children(func() {
		d.renderExecutionControls()

		ui.Text(composerRailCopy(locale, "GoalStatusHeading")).
			Style(composerCaptionSize(), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
			goal := ui.NewSignal(d.GoalStatusKey)
			ui.Watch(func() string { d.changed.Get(); return d.GoalStatusKey }, func(v, _ string) { goal.Set(v) })
			segmented.Segmented(goal, []segmented.SegmentOption{
				{ID: "inactive", Label: composerRailCopy(locale, "GoalOff")},
				{ID: "active", Label: composerRailCopy(locale, "GoalActive")},
				{ID: "paused", Label: composerRailCopy(locale, "GoalPaused")},
				{ID: "completed", Label: composerRailCopy(locale, "GoalDone")},
			}, segmented.Options{OnChange: func(v string) { d.GoalStatusKey = v; d.changed.Notify() }}).Key("rail-goal-seg")

			composerAction(button.Button(composerRailCopy(locale, "BtnAddTask"), button.Options{
				Icon:  icons.Plus,
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("rail-add-task"), func() {
				defer d.changed.Notify()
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

			composerAction(button.Button(composerOrchCopy(locale, "BtnReset"), button.Options{
				Icon:  icons.RotateCcw,
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("rail-reset"), func() {
				defer d.changed.Notify()
				d.resetDemo(locale)
			})
		})

		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Text(composerRailCopy(locale, "SidebarMirrorHeading")).
				Style(composerCaptionSize(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))

			taskmonitor.Panel(&d.TasksSidebar, func() []taskmonitor.Task { d.changed.Get(); return d.Tasks }, d.taskMonitorOptions(locale, true)).Key("rail-sidebar-panel")
		})

		ui.Text(func() string { d.changed.Get(); return d.feedback(locale) }).Role(ui.RoleStatus).
			Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
	})
}

func (d *composerUtilityRailDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/checklist, ui/composer, ui/taskmonitor, ui/working.
composer.Composer(&m.Composer, composer.Options{
    OptionsFunc: func() composer.Options {
        return composer.Options{
            TopTray: func() {
                working.WorkingBar(m.workingData, working.BarOptions{
                    Docked: true,
                    Trailing: func() {
                        checklist.TodoPopover(&m.Todo, m.Todos.Get, checklist.TodoOptions{})
                        composer.GoalPopover(&m.Goal, composer.GoalOptions{OptionsFunc: func() composer.GoalOptions {
                            return composer.GoalOptions{
                                Status:   m.GoalStatus.Get(),
                                Title:    m.GoalTitle.Get(),
                                OnPause:  m.pauseGoal,
                                OnResume: m.resumeGoal,
                                OnCancel: m.cancelGoal,
                            }
                        }})
                        taskmonitor.Popover(&m.TasksPopover, m.Tasks.Get, taskmonitor.Options{
                            OnOpen: m.openTaskLog,
                            OnStop: m.stopTask,
                        })
                    },
                })
            },
            Toolbar: composer.ToolbarOptions{
                Execution: m.executionOptions(),
                Context:   composer.ContextOptions{State: m.Context},
            },
            OnSubmit: m.handleSubmit,
        }
    },
}).Key("chat-composer")`
}

func (s *State) composerUtilityRailDetail() documentDetail {
	d := &s.Composers.UtilityRailForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.UtilityRailModule
	}
	d.seed(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "preview",
			Title: galleryText(s.locale, "documentSections01"),
			Preview: func(_ float32) {
				renderComposerUtilityRail(d, false)
			},
			Settings: func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
					renderComposerUtilityRailControls(d)
					ui.DynamicOn(func() *composerWorkingSettings { d.changed.Get(); return d.WorkingSettings }, func(settings *composerWorkingSettings) { settings.render(&d.composerTopTray) })
				})
			},
		}},
		Code: d.source(),
	}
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
		Guide:            "composer",
		sourceFile:       "composer_utility_rail.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerUtilityRailDetail() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.composerUtilityRailDetail(), d.ContentWidth)
		},
	}
}
