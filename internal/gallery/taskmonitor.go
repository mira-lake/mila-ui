package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type taskMonitorDemo struct {
	popover, panel      taskmonitor.State
	tasks               *ui.Signal[*[]monitorJob]
	nextID              int
	flat, hideWhenEmpty *ui.Signal[bool]
	lastAction          *ui.Signal[*monitorReceipt]
	code                exampleCodeCache
}

type monitorReceipt struct {
	action, id string
	count      int
}

func (d *taskMonitorDemo) init() {
	if d.tasks != nil {
		return
	}
	d.nextID = 11
	d.tasks = ui.NewSignal(new(defaultMonitorTasks()))
	d.flat, d.hideWhenEmpty = ui.NewSignal(false), ui.NewSignal(false)
	d.lastAction = ui.NewSignalFunc(&monitorReceipt{}, func(a, b *monitorReceipt) bool { return *a == *b })
}

// Store host changes separately from the text resolved for each presentation.
type monitorJob struct {
	taskmonitor.Task
	titleKey, summaryKey string
	number               int
}

func defaultMonitorTasks() []monitorJob {
	return []monitorJob{
		{
			titleKey: "taskMonitorDemoTaskBuild", summaryKey: "taskMonitorDemoSummaryBuild",
			Task: taskmonitor.Task{ID: "build-tests", Kind: taskmonitor.TaskBuild, Status: taskmonitor.TaskRunning, Elapsed: "14.2s", CanOpen: true, CanStop: true},
		},
		{
			titleKey: "taskMonitorDemoTaskSleep", summaryKey: "taskMonitorDemoSummarySleep",
			Task: taskmonitor.Task{ID: "sleep-wait", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "28.6s", CanOpen: true, CanStop: true},
		},
		{
			titleKey: "taskMonitorDemoTaskBuildWasm",
			Task:     taskmonitor.Task{ID: "build-wasm", Kind: taskmonitor.TaskBuild, Status: taskmonitor.TaskRunning, Elapsed: "19.4s", CanOpen: true, CanStop: true},
		},
		{
			titleKey: "taskMonitorDemoTaskTypecheck",
			Task:     taskmonitor.Task{ID: "sdk-typecheck", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "8.1s", CanOpen: true, CanStop: true},
		},
		{
			titleKey: "taskMonitorDemoTaskWatch",
			Task:     taskmonitor.Task{ID: "dev-watch", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "5.3s", CanOpen: true, CanStop: true},
		},
		{
			titleKey: "taskMonitorDemoTaskWait", summaryKey: "taskMonitorDemoSummaryWait",
			Task: taskmonitor.Task{ID: "deploy-confirm", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskWaiting, Elapsed: "6.0s", CanOpen: true, CanStop: true},
		},
		{
			titleKey: "taskMonitorDemoTaskFail",
			Task:     taskmonitor.Task{ID: "lint-sweep", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskFailed, Elapsed: "3.9s", Summary: "exit 1", CanOpen: true, CanDismiss: true},
		},
		{
			titleKey: "taskMonitorDemoTaskLocale",
			Task:     taskmonitor.Task{ID: "locale-check", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, Elapsed: "1.4s", Summary: "exit 0", CanOpen: true, CanDismiss: true},
		},
		{
			titleKey: "taskMonitorDemoTaskDone",
			Task:     taskmonitor.Task{ID: "fmt-check", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, Elapsed: "0.8s", Summary: "exit 0", CanOpen: true, CanDismiss: true},
		},
		{
			titleKey: "taskMonitorDemoTaskCancel", summaryKey: "taskMonitorDemoSummaryCanceled",
			Task: taskmonitor.Task{ID: "index-sync", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskCanceled, Elapsed: "2.1s", CanDismiss: true},
		},
	}
}

func (d *taskMonitorDemo) snapshots(language string) []taskmonitor.Task {
	jobs := *d.tasks.Get()
	list := make([]taskmonitor.Task, len(jobs))
	for i, job := range jobs {
		task := job.Task
		if job.number == 0 {
			task.Title = galleryText(language, job.titleKey)
		} else {
			task.Title = galleryText(language, job.titleKey, map[string]any{"number": job.number})
		}
		if job.summaryKey != "" {
			task.Summary = galleryText(language, job.summaryKey)
		}
		list[i] = task
	}
	return list
}

func (d *taskMonitorDemo) options() taskmonitor.Options {
	d.init()
	return taskmonitor.Options{
		OnOpen: func(id string) { d.lastAction.Set(&monitorReceipt{action: "Open", id: id}) },
		OnStop: func(id string) {
			tasks := *d.tasks.Peek()
			for i, t := range tasks {
				if t.ID != id || !t.CanStop {
					continue
				}
				tasks = cloneMonitorJobs(tasks)
				t.Status, t.CanStop, t.CanDismiss = taskmonitor.TaskCanceled, false, true
				t.summaryKey = "taskMonitorDemoSummaryCanceled"
				tasks[i] = t
				d.tasks.Set(new(tasks))
				d.lastAction.Set(&monitorReceipt{action: "Stop", id: id})
				return
			}
		},
		OnDismiss: func(id string) {
			tasks := *d.tasks.Peek()
			for i, t := range tasks {
				if t.ID == id && t.CanDismiss {
					next := make([]monitorJob, 0, len(tasks)-1)
					next = append(next, tasks[:i]...)
					next = append(next, tasks[i+1:]...)
					d.tasks.Set(new(next))
					d.lastAction.Set(&monitorReceipt{action: "Dismiss", id: id})
					return
				}
			}
		},
		OnClearFinished: d.clearFinished,
		OnExpandAll: func() {
			d.panel.SetExpanded(true)
			d.panel.SetFullHeight(true)
			d.lastAction.Set(&monitorReceipt{action: "ExpandAll"})
		},
	}
}

func cloneMonitorJobs(tasks []monitorJob) []monitorJob {
	if tasks == nil {
		return nil
	}
	out := make([]monitorJob, len(tasks))
	copy(out, tasks)
	return out
}

func (d *taskMonitorDemo) clearFinished() {
	tasks := *d.tasks.Peek()
	kept := make([]monitorJob, 0, len(tasks))
	for _, t := range tasks {
		if t.Status == taskmonitor.TaskRunning || t.Status == taskmonitor.TaskWaiting {
			kept = append(kept, t)
		}
	}
	d.tasks.Set(new(kept))
	d.lastAction.Set(&monitorReceipt{action: "Clear", count: len(tasks) - len(kept)})
}

func (d *taskMonitorDemo) addRunning() {
	job := monitorJob{
		titleKey: "taskMonitorDemoAddedTitle", summaryKey: "taskMonitorDemoAddedSummary", number: d.nextID,
		Task: taskmonitor.Task{
			ID:   fmt.Sprintf("job-%d", d.nextID),
			Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning,
			Elapsed: "0.4s", CanOpen: true, CanStop: true,
		},
	}
	d.nextID++
	d.tasks.Set(new(append(cloneMonitorJobs(*d.tasks.Peek()), job)))
}

func (d *taskMonitorDemo) completeOne() {
	tasks := *d.tasks.Peek()
	for i, t := range tasks {
		if t.Status == taskmonitor.TaskRunning || t.Status == taskmonitor.TaskWaiting {
			tasks = cloneMonitorJobs(tasks)
			t.Status, t.CanStop, t.CanDismiss = taskmonitor.TaskCompleted, false, true
			t.summaryKey, t.Summary = "", "exit 0"
			tasks[i] = t
			d.tasks.Set(new(tasks))
			return
		}
	}
}

func (d *taskMonitorDemo) snippet(_ string) string {
	d.init()
	key := [2]bool{d.hideWhenEmpty.Get(), d.flat.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	var b strings.Builder
	b.WriteString("// Retain one taskmonitor.State per surface; host owns tasks and callbacks.\n")
	b.WriteString("opts := taskmonitor.Options{\n")
	fmt.Fprintf(&b, "    HideWhenEmpty: %t,\n    Flat:          %t,\n", key[0], key[1])
	b.WriteString("    OnOpen:          openLog,\n")
	b.WriteString("    OnStop:          stopJob,\n")
	b.WriteString("    OnDismiss:       dismissJob,\n")
	b.WriteString("    OnClearFinished: clearFinished,\n")
	b.WriteString("    OnExpandAll:     focusSidebar,\n")
	b.WriteString("}\n")
	b.WriteString("taskmonitor.Popover(&popoverState, tasks.Get, opts)\n")
	b.WriteString("taskmonitor.Panel(&panelState, tasks.Get, opts)")
	return d.code.store(key, b.String())

}

func (d *taskMonitorDemo) preview(width float32) {
	c := ui.Current()
	opts := d.options()
	tasks := func() []taskmonitor.Task { return d.snapshots(c.Locale()) }
	stage := ui.Row().Style(style.Width(style.Fill), style.MaxWidth(760), style.MinWidth(0), style.Gap(16), style.Align(style.Start))
	size := stage.Size()
	narrow := ui.NewMemo(func() bool {
		w := size.Get().Width
		if w == 0 {
			w = width
		}
		return w > 0 && w < 680
	})
	stage.Style(style.Direction(func() style.Axis {
		if narrow.Get() {
			return style.Vertical
		}
		return style.Horizontal
	}))
	stage.Children(func() {
		// The desktop trigger needs room above it to keep the popup inside this stage.
		popoverStage := ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(16), style.Gap(8), theme.Style(func(t *theme.Tokens) style.Attr { return style.Radius(t.Radius.Panel) }), style.Background(style.Palette.Text.Alpha(.025)), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45)))
		popoverStage.Style(style.Dynamic(func() style.Attr {
			if narrow.Get() {
				return style.Of(style.Width(style.Fill), style.MinHeight(380))
			}
			return style.Height(560)
		}))
		popoverStage.Children(func() {
			ui.Text(galleryText(c.Locale(), "taskMonitorPopoverStageTitle")).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600))
			ui.Text(galleryText(c.Locale(), "taskMonitorPopoverStageBody")).Style(chatCaption())
			ui.Box().Style(style.Grow(1), style.MinHeight(120))

			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8), style.Padding(6, 10), paintutil.ControlRadius(theme.TokensOf()), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.5))).Children(func() {
				ui.Text(galleryText(c.Locale(), "taskMonitorBarLabel")).Style(chatCaption(), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
				ui.DynamicOn(d.hideWhenEmpty.Get, func(hide bool) {
					popOpts := opts
					popOpts.HideWhenEmpty = hide
					taskmonitor.Popover(&d.popover, tasks, popOpts)
				})
			})
		})
		// The fixed-height sidebar owns an independent disclosure and scroll position.
		sidebar := ui.Column().Style(style.MinWidth(0), style.Height(560), style.Padding(10), style.Gap(8), style.Overflow(style.Clip), theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Radius(tok.Radius.Panel), style.Background(tok.Surface.Canvas), style.BorderWidth(1), style.BorderColor(tok.Border.Subtle))
		}))
		sidebar.Style(style.Dynamic(func() style.Attr {
			if narrow.Get() {
				return style.Width(style.Fill)
			}
			return style.Of(style.Width(316), style.NoShrink(true))
		}))
		sidebar.Children(func() {
			ui.Text(galleryText(c.Locale(), "taskMonitorSidebarStageTitle")).
				Style(chatCaption(), style.FontWeight(500), style.Padding(0, 4), style.NoShrink(true))
			ui.DynamicOn(func() [2]bool { return [2]bool{d.flat.Get(), d.hideWhenEmpty.Get()} }, func(cfg [2]bool) {
				panel := opts
				panel.Flat = cfg[0]
				panel.HideWhenEmpty = cfg[1]
				taskmonitor.Panel(&d.panel, tasks, panel)
			})
			ui.Box().Style(style.Grow(1), style.MinHeight(0))

			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(8, 10), theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Subtle), style.BorderWidth(1), style.BorderColor(tok.Border.Hairline))
			})).Children(func() {
				ui.Text(galleryText(c.Locale(), "taskMonitorSidebarFooter")).
					Style(chatCaption(), style.MinWidth(0), style.Grow(1))
			})
		})
	})
}

func (d *taskMonitorDemo) settings() {
	c := ui.Current()
	ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
		checkbox.Checkbox(d.flat, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "taskMonitorSettingFlat") }})
		checkbox.Checkbox(d.hideWhenEmpty, checkbox.Options{Label: func() string { return galleryText(c.Locale(), "taskMonitorSettingHideEmpty") }})
	})
	button.ActionGroup().Children(func() {
		for _, action := range []struct {
			key string
			run func()
		}{
			{"taskMonitorActionAdd", d.addRunning},
			{"taskMonitorActionComplete", func() { d.completeOne() }},
			{"taskMonitorActionClear", d.clearFinished},
			{"taskMonitorActionReset", func() {
				d.tasks.Set(new(defaultMonitorTasks()))
				d.lastAction.Set(&monitorReceipt{})
			}},
		} {
			button.Button(galleryText(c.Locale(), action.key), button.Options{
				Style: button.Style{Size: button.Small},
			}).OnClick(action.run)
		}
	})
}

func (s *State) taskMonitorSections() documentDetail {
	d := &s.TaskMonitor
	if s.Browser.ModuleStageOnly {
		d = &s.TaskMonitorModule
	}
	d.init()

	return documentDetail{
		Stages: []documentStage{{
			ID:       "monitor",
			Title:    galleryText(s.locale, "taskMonitorExample"),
			Preview:  d.preview,
			Settings: d.settings,
			Feedback: func() {
				c := ui.Current()
				ui.Text(func() string {
					r := *d.lastAction.Get()
					if r.action == "" {
						return galleryText(c.Locale(), "taskMonitorFeedbackIdle")
					}
					return galleryText(c.Locale(), "taskMonitorFeedback"+r.action, map[string]any{"id": r.id, "count": r.count})
				}).Style(chatCaption())
			},
		}},
		BuildCode: func() string { return d.snippet(s.locale) },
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
	}
}
