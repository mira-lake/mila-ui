package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type taskMonitorDemo struct {
	initialized   bool
	popover       taskmonitor.State
	panel         taskmonitor.State
	tasks         []taskmonitor.Task
	nextID        int
	flat          bool
	hideWhenEmpty bool
	lastAction    string
	code          exampleCodeCache[string]
}

func (d *taskMonitorDemo) init(language string) {
	if d.initialized {
		return
	}
	d.initialized = true
	d.nextID = 11
	d.tasks = defaultMonitorTasks(language)
}

func defaultMonitorTasks(language string) []taskmonitor.Task {
	return []taskmonitor.Task{
		{
			ID:      "build-tests",
			Title:   galleryText(language, "taskMonitorDemoTaskBuild"),
			Kind:    taskmonitor.TaskBuild,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "14.2s",
			Summary: galleryText(language, "taskMonitorDemoSummaryBuild"),
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:      "agent-review",
			Title:   galleryText(language, "taskMonitorDemoTaskAgent"),
			Kind:    taskmonitor.TaskAgent,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "28.6s",
			Summary: galleryText(language, "taskMonitorDemoSummaryAgent"),
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:      "build-wasm",
			Title:   galleryText(language, "taskMonitorDemoTaskBuildWasm"),
			Kind:    taskmonitor.TaskBuild,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "19.4s",
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:      "sdk-typecheck",
			Title:   galleryText(language, "taskMonitorDemoTaskTypecheck"),
			Kind:    taskmonitor.TaskCommand,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "8.1s",
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:      "agent-docs",
			Title:   galleryText(language, "taskMonitorDemoTaskAgentDocs"),
			Kind:    taskmonitor.TaskAgent,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "5.3s",
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:      "deploy-confirm",
			Title:   galleryText(language, "taskMonitorDemoTaskWait"),
			Kind:    taskmonitor.TaskSchedule,
			Status:  taskmonitor.TaskWaiting,
			Elapsed: "6.0s",
			Summary: galleryText(language, "taskMonitorDemoSummaryWait"),
			CanOpen: true,
			CanStop: true,
		},
		{
			ID:         "lint-sweep",
			Title:      galleryText(language, "taskMonitorDemoTaskFail"),
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskFailed,
			Elapsed:    "3.9s",
			Summary:    "exit 1",
			CanOpen:    true,
			CanDismiss: true,
		},
		{
			ID:         "locale-check",
			Title:      galleryText(language, "taskMonitorDemoTaskLocale"),
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "1.4s",
			Summary:    "exit 0",
			CanOpen:    true,
			CanDismiss: true,
		},
		{
			ID:         "fmt-check",
			Title:      galleryText(language, "taskMonitorDemoTaskDone"),
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "0.8s",
			Summary:    "exit 0",
			CanOpen:    true,
			CanDismiss: true,
		},
		{
			ID:         "index-sync",
			Title:      galleryText(language, "taskMonitorDemoTaskCancel"),
			Kind:       taskmonitor.TaskSchedule,
			Status:     taskmonitor.TaskCanceled,
			Elapsed:    "2.1s",
			Summary:    galleryText(language, "taskMonitorDemoSummaryCanceled"),
			CanDismiss: true,
		},
	}
}

func (d *taskMonitorDemo) options(language string) taskmonitor.Options {
	d.init(language)
	return taskmonitor.Options{
		Tasks:         d.tasks,
		HideWhenEmpty: d.hideWhenEmpty,
		Flat:          d.flat,

		OnOpen: func(id string) {
			d.lastAction = galleryText(language, "taskMonitorFeedbackOpen", map[string]any{"id": id})
		},
		OnStop: func(id string) {
			for i := range d.tasks {
				if d.tasks[i].ID == id {
					d.tasks[i].Status = taskmonitor.TaskCanceled
					d.tasks[i].CanStop = false
					d.tasks[i].CanDismiss = true
					d.tasks[i].Summary = galleryText(language, "taskMonitorDemoSummaryCanceled")
					break
				}
			}
			d.lastAction = galleryText(language, "taskMonitorFeedbackStop", map[string]any{"id": id})
		},
		OnDismiss: func(id string) {
			kept := d.tasks[:0]
			for _, task := range d.tasks {
				if task.ID != id {
					kept = append(kept, task)
				}
			}
			d.tasks = kept
			d.lastAction = galleryText(language, "taskMonitorFeedbackDismiss", map[string]any{"id": id})
		},
		OnClearFinished: func() {
			kept := d.tasks[:0]
			removed := 0
			for _, task := range d.tasks {
				if task.Status == taskmonitor.TaskRunning || task.Status == taskmonitor.TaskWaiting {
					kept = append(kept, task)
				} else {
					removed++
				}
			}
			d.tasks = kept
			d.lastAction = galleryText(language, "taskMonitorFeedbackClear", map[string]any{"count": removed})
		},
		OnExpandAll: func() {
			d.panel.SetExpanded(true)
			d.panel.SetFullHeight(true)
			d.lastAction = galleryText(language, "taskMonitorFeedbackExpandAll")
		},
	}
}

func (d *taskMonitorDemo) addRunning(language string) {
	id := fmt.Sprintf("job-%d", d.nextID)
	d.nextID++
	d.tasks = append(d.tasks, taskmonitor.Task{
		ID:      id,
		Title:   galleryText(language, "taskMonitorDemoAddedTitle", map[string]any{"number": d.nextID - 1}),
		Kind:    taskmonitor.TaskCommand,
		Status:  taskmonitor.TaskRunning,
		Elapsed: "0.4s",
		Summary: galleryText(language, "taskMonitorDemoAddedSummary"),
		CanOpen: true,
		CanStop: true,
	})
}

func (d *taskMonitorDemo) completeOne(language string) {
	for i := range d.tasks {
		if d.tasks[i].Status == taskmonitor.TaskRunning || d.tasks[i].Status == taskmonitor.TaskWaiting {
			d.tasks[i].Status = taskmonitor.TaskCompleted
			d.tasks[i].CanStop = false
			d.tasks[i].CanDismiss = true
			d.tasks[i].Summary = "exit 0"
			return
		}
	}
}

func (d *taskMonitorDemo) snippet(language string) string {
	key := fmt.Sprintf("%s/%t/%t/%d", language, d.flat, d.hideWhenEmpty, len(d.tasks))
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one taskmonitor.State per surface; host owns tasks and callbacks.\n")
		b.WriteString("opts := taskmonitor.Options{\n")
		fmt.Fprintf(&b, "    HideWhenEmpty: %t,\n    Flat:          %t,\n", d.hideWhenEmpty, d.flat)
		b.WriteString("    Tasks:         tasks,\n")
		b.WriteString("    OnOpen:          openLog,\n")
		b.WriteString("    OnStop:          stopJob,\n")
		b.WriteString("    OnDismiss:       dismissJob,\n")
		b.WriteString("    OnClearFinished: clearFinished,\n")
		b.WriteString("    OnExpandAll:     focusSidebar,\n")
		b.WriteString("}\n")
		b.WriteString("taskmonitor.Popover(c, &popoverState, opts)\n")
		b.WriteString("taskmonitor.Panel(c, &panelState, opts)")
		return b.String()
	})
}

func (s *State) taskMonitorSections() documentDetail {
	d := &s.TaskMonitor
	if s.Browser.ModuleStageOnly {
		d = &s.TaskMonitorModule
	}
	d.init(s.locale)
	opts := d.options(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "monitor",
			Title: galleryText(s.locale, "taskMonitorExample"),
			Preview: func(c *ui.Context, width float32) {
				d.init(c.Locale())
				narrow := width > 0 && width < 680
				render := func() {
					// Left: Composer top bar ghost trigger + upward popover.
					// Match the 560-DIP height of the right sidebar stage on desktop so
					// the upward popover opens cleanly inside this stage card instead of
					// shooting upward over the page title.
					popoverStage := ui.Column(c).Grow(1).MinWidth(0).Padding(16).Gap(8).
						Radius(theme.TokensOf(c).Radius.Panel).Background(c.Theme().Text.Alpha(.025)).
						Border(1, c.Theme().Border.Alpha(.45))
					if narrow {
						popoverStage.FillWidth().MinHeight(380)
					} else {
						popoverStage.Height(560)
					}
					popoverStage.Children(func() {
						ui.Text(c, galleryText(c.Locale(), "taskMonitorPopoverStageTitle")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
						ui.Text(c, galleryText(c.Locale(), "taskMonitorPopoverStageBody")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						ui.Box(c).Grow(1).MinHeight(120)
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
							Padding(6, 10).Radius(c.Theme().Radius).
							Background(c.Theme().Surface).Border(1, c.Theme().Border.Alpha(.5)).Children(func() {
							ui.Text(c, galleryText(c.Locale(), "taskMonitorBarLabel")).FontSize(theme.TokensOf(c).Typography.Caption).
								TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
							c.Key("tm-popover")
							taskmonitor.Popover(c, &d.popover, opts)
						})
					})
					// Right: Fixed-height inspector sidebar stage demonstrating 3-stage height
					// (collapsed -> compact bounded scroll -> natural full expansion with overflow scroll).
					tok := theme.TokensFor(c.Theme())
					sidebar := ui.Column(c).MinWidth(0).Height(560).Padding(10).Gap(8).
						Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Canvas).
						Border(1, tok.Border.Subtle).Clip()
					if narrow {
						sidebar.FillWidth()
					} else {
						sidebar.Width(316).Shrink(0)
					}
					sidebar.Children(func() {
						ui.Text(c, galleryText(c.Locale(), "taskMonitorSidebarStageTitle")).
							FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).
							Padding(0, 4).Shrink(0)
						c.Key("tm-panel")
						taskmonitor.Panel(c, &d.panel, opts)
						ui.Box(c).Grow(1).MinHeight(0)
						ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Padding(8, 10).
							Radius(theme.TokensOf(c).Radius.Control).Background(tok.Surface.Subtle).
							Border(1, tok.Border.Hairline).Children(func() {
							ui.Text(c, galleryText(c.Locale(), "taskMonitorSidebarFooter")).
								FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).
								MinWidth(0).Grow(1)
						})
					})
				}
				if narrow {
					ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(render)
				} else {
					ui.Row(c).FillWidth().MaxWidth(760).MinWidth(0).Gap(16).AlignItems(ui.Start).Children(render)
				}
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(12).Children(func() {
					checkbox.Checkbox(c, &d.flat, checkbox.Options{Label: galleryText(c.Locale(), "taskMonitorSettingFlat")})
					checkbox.Checkbox(c, &d.hideWhenEmpty, checkbox.Options{Label: galleryText(c.Locale(), "taskMonitorSettingHideEmpty")})
				})
				button.ActionGroup(c).Children(func() {
					for _, action := range []struct {
						key string
						run func()
					}{
						{"taskMonitorActionAdd", func() { d.addRunning(c.Locale()) }},
						{"taskMonitorActionComplete", func() { d.completeOne(c.Locale()) }},
						{"taskMonitorActionClear", func() { opts.OnClearFinished() }},
						{"taskMonitorActionReset", func() {
							d.tasks = defaultMonitorTasks(c.Locale())
							d.lastAction = ""
						}},
					} {
						button.Button(c, galleryText(c.Locale(), action.key), button.Options{
							Style: button.Style{Size: button.Small},
						}).OnClick(action.run)
					}
				})
			},
			Feedback: func(c *ui.Context) {
				msg := d.lastAction
				if msg == "" {
					msg = galleryText(c.Locale(), "taskMonitorFeedbackIdle")
				}
				ui.Text(c, msg).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			},
		}},
		Code: d.snippet(s.locale),
	}
}

func taskmonitorCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            765,
		ID:               "task-monitor",
		Name:             galleryText("zh-Hans", "catalog_task_monitor_name"),
		ShortName:        galleryText("zh-Hans", "catalog_task_monitor_name"),
		Purpose:          galleryText("zh-Hans", "catalog_task_monitor_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "后台任务",
		Topic:            "task-monitor", Guide: "task-monitor",
		sourceFile:  "taskmonitor.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.taskMonitorSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.taskMonitorSections(), d.ContentWidth)
		},
	}
}
