package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/ui/working"
)

const composerUtilityRailID = "composer-utility-rail"

type composerUtilityRailEntry struct {
	ID   string
	Mode string // "off", "auto", "always"
}

type composerUtilityRailDemo struct {
	Composer          composer.State
	Context           *meter.ContextCapacityState
	Todo              checklist.TodoState
	Goal              composer.GoalState
	TasksPopover      taskmonitor.State
	TasksSidebar      taskmonitor.State
	Reorder           reorderlist.State
	RailItems         []composerUtilityRailEntry
	WorkingExecKey    string // "working", "thinking", "waiting", "failed", "stopped"
	WorkingActKey     string // "codex", "orb", "particles", "ring"
	ShowMetricElapsed bool
	ShowMetricTotal   bool
	ShowMetricSpeed   bool
	GoalStatusKey     string // "inactive", "active", "paused", "completed"
	GoalTitle         string
	Todos             []checklist.TodoItem
	Tasks             []taskmonitor.Task
	TaskSeq           int
	Provider          string
	Model             string
	Effort            string
	Speed             string
	Fast              bool
	Favorites         map[string]bool
	OverflowOpen      bool
	LastAction        string
	LastDetail        string
	Seeded            bool
}

func (d *composerUtilityRailDemo) close() {
	d.Composer.Close()
	d.Todo.Open = false
	d.Goal.Close()
	d.TasksPopover.Close()
	d.TasksSidebar.Close()
	if d.Context != nil {
		d.Context.Close()
	}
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
	d.Todo.Open = false
	d.Goal.Close()
	d.TasksPopover.Close()
	d.TasksSidebar.SetExpanded(true)
	d.OverflowOpen = false
	d.WorkingExecKey = "working"
	d.WorkingActKey = "codex"
	d.ShowMetricElapsed = true
	d.ShowMetricTotal = true
	d.ShowMetricSpeed = false
	d.GoalStatusKey = "active"
	d.GoalTitle = composerRailCopy(locale, "SeedGoalTitle")
	d.RailItems = []composerUtilityRailEntry{
		{ID: "todo", Mode: "auto"},
		{ID: "goal", Mode: "auto"},
		{ID: "tasks", Mode: "auto"},
		{ID: "side", Mode: "off"},
		{ID: "recap", Mode: "off"},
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
	d.Provider = "codex"
	d.Model = "gpt-6.2-sol"
	d.Effort = "xhigh"
	d.Speed = "standard"
	d.Fast = false
	d.Favorites = map[string]bool{
		"gpt-6.2-sol":     true,
		"claude-opus-4.6": true,
	}
	if d.Context != nil {
		d.Context.Close()
	}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-07",
			Window:   "win-1",
			Snapshot: "snap-07",
			Request:  "req-07",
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

func (d *composerUtilityRailDemo) goalStatus() composer.GoalStatus {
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

func (d *composerUtilityRailDemo) executionOptions(locale string) composer.ExecutionOptions {
	models := composerToolbarExecutionModels(locale, d.Favorites)
	syncExecutionModelSelection(models, d.Model, &d.Effort, &d.Speed, &d.Fast)
	return composer.ExecutionOptions{
		Providers:        composerToolbarExecutionProviders(locale),
		ProviderID:       d.Provider,
		OnProviderChange: func(id string) { d.Provider = id },
		Models:           models,
		ModelID:          d.Model,
		OnModelChange: func(id string) {
			d.Model = id
			syncExecutionModelSelection(models, d.Model, &d.Effort, &d.Speed, &d.Fast)
		},
		OnToggleFavorite: func(modelID string) {
			if d.Favorites == nil {
				d.Favorites = map[string]bool{}
			}
			d.Favorites[modelID] = !d.Favorites[modelID]
		},
		Effort:         d.Effort,
		OnEffortChange: func(id string) { d.Effort = id },
		Speed:          d.Speed,
		OnSpeedChange: func(id string) {
			d.Speed = id
			d.Fast = id != "standard"
		},
		Fast: d.Fast,
		OnFastChange: func(on bool) {
			d.Fast = on
			if !on {
				d.Speed = "standard"
			} else if d.Speed == "standard" || d.Speed == "" {
				d.Speed = "fast"
			}
		},
	}
}

func (d *composerUtilityRailDemo) completionCommands(locale string) []composer.CompletionItem {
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

func (d *composerUtilityRailDemo) taskMonitorOptions(locale string, flat bool) taskmonitor.Options {
	return taskmonitor.Options{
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
		OnExpandAll: func() {
			d.TasksSidebar.SetExpanded(true)
			d.LastAction = "task-expand-sidebar"
			d.LastDetail = composerRailCopy(locale, "FeedbackTaskSidebar")
		},
	}
}

func (d *composerUtilityRailDemo) renderShortcutButton(c *ui.Context, locale, id string, compact bool) {
	label := "/side"
	icon := icons.MessageSquare()
	if id == "recap" {
		label = "/recap"
		icon = icons.History()
	}
	t := c.Theme()
	c.Key("rail-cmd-" + id)
	b := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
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
		d.LastAction = "utility:" + id
		d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{"label": label})
	})
}

func (d *composerUtilityRailDemo) hasVisibleUtility() bool {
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

func (d *composerUtilityRailDemo) workingExecution() (working.ExecutionState, bool) {
	switch d.WorkingExecKey {
	case "thinking":
		return working.ExecutionThinking, true
	case "waiting":
		return working.ExecutionWaiting, false
	case "failed":
		return working.ExecutionFailed, false
	case "stopped":
		return working.ExecutionStopped, false
	default:
		return working.ExecutionWorking, true
	}
}

func (d *composerUtilityRailDemo) workingActivity() working.WorkingActivityVariant {
	switch d.WorkingActKey {
	case "orb":
		return working.WorkingOrb
	case "particles":
		return working.WorkingParticles
	case "ring":
		return working.WorkingParticleRing
	default:
		return working.WorkingCodex
	}
}

func (d *composerUtilityRailDemo) renderTopTray(c *ui.Context, locale string, compactPreview bool) {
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
	hideVerboseMetrics := compactPreview || (trayW > 0 && trayW < 440)
	hasUtility := d.hasVisibleUtility()
	exec, isRunning := d.workingExecution()
	if !isRunning && exec == working.ExecutionStopped && !hasUtility {
		return
	}

	tray.Children(func() {
		ref := working.MetricsRef{
			Session: "composer-07",
			Thread:  "utility-rail",
			Round:   "1",
			Window:  fmt.Sprintf("composer-07-%p", d),
		}
		terminal := exec == working.ExecutionStopped || exec == working.ExecutionFailed
		outcome := ""
		if exec == working.ExecutionStopped {
			outcome = stateCopy(locale, "Stopped")
		} else if exec == working.ExecutionFailed {
			outcome = stateCopy(locale, "Failed")
		}
		metrics := workingStateReadings(locale, "18.4s", "24.1k", "≈ 52", "")
		var ids []string
		if !hideVerboseMetrics {
			if d.ShowMetricElapsed {
				ids = append(ids, "elapsed")
			}
			if d.ShowMetricTotal {
				ids = append(ids, "total")
			}
			if d.ShowMetricSpeed {
				ids = append(ids, "speed")
			}
		}
		if len(ids) == 0 {
			metrics = nil
		}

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
							ReduceMotion: compactPreview,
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
							ReduceMotion:     compactPreview,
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
						opts.ReduceMotion = compactPreview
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
					moreBtn := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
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
									row := ui.ButtonBase(c).FillWidth().Height(28).Padding(0, 8).Radius(6).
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
										d.LastAction = "utility:" + cmdID
										d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{"label": label})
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
			Visible:         true,
			Docked:          true,
			Execution:       exec,
			Activity:        d.workingActivity(),
			AnimateActivity: isRunning,
			ReduceMotion:    compactPreview,
			Trailing:        trailing,
			MetricsOptions: working.MetricsOptions{
				Slot: ref,
				IDs:  ids,
				Snapshot: working.MetricsSnapshot{
					Ref:      ref,
					Terminal: terminal,
					Outcome:  outcome,
					Metrics:  metrics,
				},
			},
		})
	})
}

func (d *composerUtilityRailDemo) itemMeta(locale, id string) (title, detail string, icon *ui.SVG) {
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

func (d *composerUtilityRailDemo) feedback(locale string) string {
	if d.LastDetail != "" {
		return d.LastDetail
	}
	return composerRailCopy(locale, "FeedbackDefault")
}

func renderComposerUtilityRail(c *ui.Context, d *composerUtilityRailDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed(locale)
	t := c.Theme()

	status := composer.StatusIdle
	if _, running := d.workingExecution(); running {
		status = composer.StatusStreaming
	}
	minLines, maxLines := 3, 6
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(720).Gap(14)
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
				d.renderTopTray(c, locale, compactPreview)
			},
			Completion: composer.CompletionOptions{
				Items: d.completionCommands(locale),
				OnCommand: func(item composer.CompletionItem, args string) {
					switch item.ID {
					case "cmd-goal":
						goalText := strings.TrimSpace(args)
						if goalText == "" {
							goalText = composerRailCopy(locale, "SeedGoalTitle")
						}
						d.GoalTitle = goalText
						d.GoalStatusKey = "active"
						d.LastAction = "goal:start"
						d.LastDetail = galleryText(locale, "composerRailFeedbackGoalStarted", map[string]any{"title": goalText})
					case "cmd-side":
						d.LastAction = "utility:side"
						d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{"label": "/side"})
					case "cmd-recap":
						d.LastAction = "utility:recap"
						d.LastDetail = galleryText(locale, "composerOrchFeedbackUtility", map[string]any{"label": "/recap"})
					}
				},
			},
			Toolbar: composer.ToolbarOptions{
				Execution: d.executionOptions(locale),
				Context: composer.ContextOptions{
					State:        d.Context,
					ReduceMotion: compactPreview,
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				trimmed := strings.TrimSpace(ev.Text)
				if strings.HasPrefix(trimmed, "/goal") {
					goalText := strings.TrimSpace(strings.TrimPrefix(trimmed, "/goal"))
					if goalText == "" {
						goalText = composerRailCopy(locale, "SeedGoalTitle")
					}
					d.GoalTitle = goalText
					d.GoalStatusKey = "active"
					d.Composer.ClearDraft()
					d.LastAction = "goal:start"
					d.LastDetail = galleryText(locale, "composerRailFeedbackGoalStarted", map[string]any{"title": goalText})
					return
				}
				d.LastAction = "submit"
				d.LastDetail = galleryText(locale, "composerRailFeedbackSubmit", map[string]any{"text": trimmed})
				d.Composer.ClearDraft()
			},
			OnStop: func() {
				d.WorkingExecKey = "stopped"
				d.LastAction = "stop"
				d.LastDetail = composerOrchCopy(locale, "FeedbackStop")
			},
		})

		if !compactPreview {
			ui.Column(c).FillWidth().MinWidth(0).Gap(14).Children(func() {
				// WorkingBar settings section
				ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
					ui.Text(c, composerRailCopy(locale, "WorkingHeading")).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted).SingleLine()

					ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
						c.Key("rail-exec-seg")
						segmented.Segmented(c, &d.WorkingExecKey, []segmented.SegmentOption{
							{ID: "working", Label: composerRailCopy(locale, "ExecWorking")},
							{ID: "thinking", Label: composerRailCopy(locale, "ExecThinking")},
							{ID: "waiting", Label: composerRailCopy(locale, "ExecWaiting")},
							{ID: "failed", Label: composerRailCopy(locale, "ExecFailed")},
							{ID: "stopped", Label: composerRailCopy(locale, "ExecStopped")},
						}, segmented.SegmentedOptions{})

						c.Key("rail-act-seg")
						segmented.Segmented(c, &d.WorkingActKey, []segmented.SegmentOption{
							{ID: "codex", Label: composerRailCopy(locale, "ActivityCodex")},
							{ID: "orb", Label: composerRailCopy(locale, "ActivityOrb")},
							{ID: "particles", Label: composerRailCopy(locale, "ActivityParticles")},
							{ID: "ring", Label: composerRailCopy(locale, "ActivityRing")},
						}, segmented.SegmentedOptions{})
					})

					ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(14).Children(func() {
						c.Key("rail-metric-elapsed")
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							toggle.Switch(c, &d.ShowMetricElapsed, toggle.SwitchOptions{Label: composerRailCopy(locale, "MetricElapsed")})
							ui.Text(c, composerRailCopy(locale, "MetricElapsed")).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
						})
						c.Key("rail-metric-total")
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							toggle.Switch(c, &d.ShowMetricTotal, toggle.SwitchOptions{Label: composerRailCopy(locale, "MetricTotal")})
							ui.Text(c, composerRailCopy(locale, "MetricTotal")).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
						})
						c.Key("rail-metric-speed")
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							toggle.Switch(c, &d.ShowMetricSpeed, toggle.SwitchOptions{Label: composerRailCopy(locale, "MetricSpeed")})
							ui.Text(c, composerRailCopy(locale, "MetricSpeed")).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
						})
					})
				})

				// Goal & background task simulation controls
				ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
					c.Key("rail-goal-seg")
					segmented.Segmented(c, &d.GoalStatusKey, []segmented.SegmentOption{
						{ID: "inactive", Label: composerRailCopy(locale, "GoalOff")},
						{ID: "active", Label: composerRailCopy(locale, "GoalActive")},
						{ID: "paused", Label: composerRailCopy(locale, "GoalPaused")},
						{ID: "completed", Label: composerRailCopy(locale, "GoalDone")},
					}, segmented.SegmentedOptions{})

					c.Key("rail-add-task")
					button.Button(c, composerRailCopy(locale, "BtnAddTask"), button.ButtonOptions{
						Icon:  icons.Plus(),
						Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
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
					button.Button(c, composerOrchCopy(locale, "BtnReset"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.resetDemo(locale)
					})
				})

				// Drag-to-reorder & toggle switches via ui/reorderlist + ui/toggle
				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, composerRailCopy(locale, "ConfigHeading")).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted).SingleLine()
					items := make([]reorderlist.Item, len(d.RailItems))
					for i := range d.RailItems {
						idx := i
						entry := d.RailItems[idx]
						title, detail, icon := d.itemMeta(locale, entry.ID)
						items[idx] = reorderlist.Item{
							ID:     entry.ID,
							Title:  title,
							Detail: detail,
							Icon:   icon,
							Actions: func(c *ui.Context) {
								c.Key("rail-mode-" + entry.ID)
								opts := []segmented.SegmentOption{
									{ID: "off", Label: composerRailCopy(locale, "ModeOff")},
									{ID: "auto", Label: composerRailCopy(locale, "ModeAuto")},
									{ID: "always", Label: composerRailCopy(locale, "ModeAlways")},
								}
								if entry.ID == "side" || entry.ID == "recap" {
									opts = []segmented.SegmentOption{
										{ID: "off", Label: composerRailCopy(locale, "ModeOff")},
										{ID: "always", Label: composerRailCopy(locale, "ModeAlways")},
									}
								}
								segmented.Segmented(c, &d.RailItems[idx].Mode, opts, segmented.SegmentedOptions{})
							},
						}
					}
					c.Key("rail-reorder-list")
					reorderlist.List(c, &d.Reorder, items, reorderlist.Options{
						Compact:     true,
						HideNumbers: true,
						Label:       composerRailCopy(locale, "ConfigHeading"),
						OnReorder: func(m reorderlist.Move) {
							if m.From >= 0 && m.From < len(d.RailItems) && m.To >= 0 && m.To < len(d.RailItems) && m.From != m.To {
								moved := d.RailItems[m.From]
								rest := append(append([]composerUtilityRailEntry(nil), d.RailItems[:m.From]...), d.RailItems[m.From+1:]...)
								next := make([]composerUtilityRailEntry, 0, len(d.RailItems))
								next = append(next, rest[:m.To]...)
								next = append(next, moved)
								next = append(next, rest[m.To:]...)
								d.RailItems = next
							}
							d.LastAction = "rail-reorder"
							d.LastDetail = composerRailCopy(locale, "FeedbackReordered")
						},
					})
				})

				// Shared sidebar panel mirror (proves same Tasks model works in C1/B2 ExpandableCard)
				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, composerRailCopy(locale, "SidebarMirrorHeading")).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted).SingleLine()
					c.Key("rail-sidebar-panel")
					taskmonitor.Panel(c, &d.TasksSidebar, d.taskMonitorOptions(locale, true))
				})

				ui.Text(c, d.feedback(locale)).Role(ui.RoleStatus).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			})
		}
	})
}

func (d *composerUtilityRailDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/checklist, ui/composer, ui/taskmonitor, ui/working.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    TopTray: func(c *ui.Context) {
        ui.Row(c).FillWidth().Height(36).AlignItems(ui.Center).Gap(8).Children(func() {
            ui.Box(c).Grow(1).MinWidth(0).Height(36).Children(func() {
                working.WorkingBar(c, m.workingOptions())
            })
            ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
                checklist.TodoPopover(c, &m.Todo, checklist.TodoOptions{Items: m.Todos})
                // GoalPopover hides completely when Status == composer.GoalInactive.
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
            })
        })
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
	return []documentSection{
		{ID: "usage", Title: composerRailCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, composerRailCopy(c.Locale(), "Description")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerUtilityRailID,
				Label: composerRailCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposerUtilityRail(c, d, false)
				},
			})
		}},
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
		Doc:              "composer",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerUtilityRailSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerUtilityRailSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
