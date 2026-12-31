package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/working"
)

func chatCaption() style.Attr {
	return paintutil.MutedCaption(theme.TokensOf())
}

type todoDemo struct {
	popup                         todo.State
	completed                     int // Initial progress supplied by the gallery.
	done                          *ui.Signal[int]
	loading, empty, long, stopped *ui.Signal[bool]
	target                        goal.State
	status                        *ui.Signal[goal.Status]
	monitor                       taskmonitor.State
	tasks                         *ui.Signal[[]taskmonitor.Task]
	next                          int
}

func (d *todoDemo) init() {
	if d.done != nil {
		return
	}
	d.seed(goal.Inactive, nil)
}

func (d *todoDemo) directory() {
	if d.done == nil {
		d.seed(goal.Active, []taskmonitor.Task{{ID: "1", Status: taskmonitor.TaskRunning}})
	}
	button.ActionGroup().Style(style.Justify(style.Center)).Children(d.entries)
}

func (d *todoDemo) seed(status goal.Status, tasks []taskmonitor.Task) {
	d.done = ui.NewSignal(d.completed)
	d.stopped = ui.NewSignal(false)
	d.status = ui.NewSignal(status)
	d.next = len(tasks)
	d.tasks = ui.NewSignalFunc(tasks, nil)
	d.loading, d.empty, d.long = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
}

var todoPlanSteps = [...]string{"inspect", "layout", "keyboard", "verify", "deliver"}

func (d *todoDemo) total() int {
	if d.empty.Get() {
		return 0
	}
	if d.long.Get() {
		return len(todoPlanSteps) + 18
	}
	return len(todoPlanSteps)
}

func (d *todoDemo) items(language string) []todo.Item {
	total := d.total()
	if total == 0 {
		return nil
	}
	items := make([]todo.Item, total)
	completed := d.done.Get()
	for i := range items {
		item := &items[i]
		if i < len(todoPlanSteps) {
			id := todoPlanSteps[i]
			item.ID = id
			item.Title = galleryText(language, "aiTodoTask"+id)
			item.ActiveTitle = galleryText(language, "aiTodoActive"+id)
		} else {
			section := i - len(todoPlanSteps)
			item.ID = fmt.Sprintf("section-%d", section)
			item.Title = galleryText(language, "aiTodoLongTask", map[string]any{"number": section + 1})
			item.Detail = galleryText(language, "aiTodoLongDetail")
		}
		switch {
		case i < completed:
			item.Status = todo.Completed
		case i == completed:
			item.Status = todo.InProgress
		default:
			item.Status = todo.Pending
		}
	}
	return items
}

func (d *todoDemo) preview(_ float32) {
	c := ui.Current()
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(680), style.MinWidth(0), style.Padding(16), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text(liveGallery("aiTodoWorkspace")).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600), style.Grow(1))
			ui.Show(func() bool { return !d.empty.Get() }, func() {
				ui.Text(func() string { return fmt.Sprintf("%d / %d", min(d.done.Get(), d.total()), d.total()) }).Style(chatCaption())
			})
		})
		ui.Text(liveGallery("aiTodoWorkspaceBody")).Style(chatCaption())
		working.Bar(func() working.BarData {
			phase := working.ExecutionWorking
			if d.stopped.Get() {
				phase = working.ExecutionStopped
			}
			return working.BarData{Visible: true, Execution: phase, Snapshot: working.MetricsSnapshot{Metrics: []working.Metric{
				{ID: working.MetricIDElapsed, Label: galleryText(c.Locale(), "entryElapsed"), Value: "12s", Known: true},
				{ID: working.MetricIDTotal, Label: galleryText(c.Locale(), "entryTotal"), Value: "24.8k", Known: true},
			}}}
		}, working.BarOptions{Trailing: func() {
			d.entries()
			button.IconButton(liveGallery("entryStop"), icons.Square(), button.Style{Size: button.Compact, Variant: button.Quiet}).Disabled(d.stopped).OnClick(func() { d.stopped.Set(true) })
		}})
	})
}

func (d *todoDemo) entries() {
	c := ui.Current()
	todo.Popover(&d.popup, func() []todo.Item { return d.items(c.Locale()) }, todo.Options{Loading: d.loading.Get, HideCount: true, HideWhenEmpty: true})
	clear := func() { d.status.Set(goal.Inactive) }
	goal.Popover(&d.target, goal.Options{
		Status: d.status.Get, Title: liveGallery("aiTodoWorkspace"),
		Summary: func() string {
			if d.status.Get() == goal.Blocked {
				return galleryText(c.Locale(), "entryUsageLimit")
			}
			return ""
		},
		OnPause: func() { d.status.Set(goal.Paused) }, OnResume: func() { d.status.Set(goal.Active) },
		OnCancel: clear, OnClear: clear,
	})
	taskmonitor.Popover(&d.monitor, func() []taskmonitor.Task {
		tasks := slices.Clone(d.tasks.Get())
		for i := range tasks {
			tasks[i].Title = galleryText(c.Locale(), "entryJob", map[string]any{"number": tasks[i].ID})
		}
		return tasks
	}, taskmonitor.Options{HideWhenEmpty: true, OnClearFinished: d.clearFinished})
}

func (d *todoDemo) addTask() {
	d.next++
	d.tasks.Set(append(slices.Clone(d.tasks.Peek()), taskmonitor.Task{ID: fmt.Sprint(d.next), Status: taskmonitor.TaskRunning}))
}

func (d *todoDemo) finish(status taskmonitor.TaskStatus) {
	for i, task := range d.tasks.Peek() {
		if task.Status == taskmonitor.TaskRunning {
			tasks := slices.Clone(d.tasks.Peek())
			tasks[i].Status = status
			d.tasks.Set(tasks)
			return
		}
	}
}

func (d *todoDemo) clearFinished() {
	d.tasks.Set(slices.DeleteFunc(slices.Clone(d.tasks.Peek()), func(t taskmonitor.Task) bool { return t.Status != taskmonitor.TaskRunning }))
}

func (d *todoDemo) hideAll() {
	d.empty.Set(true)
	d.status.Set(goal.Inactive)
	d.tasks.Set(nil)
}

func (d *todoDemo) showAll() {
	d.empty.Set(false)
	if d.status.Peek() == goal.Inactive {
		d.status.Set(goal.Active)
	}
	if len(d.tasks.Peek()) == 0 {
		d.addTask()
	}
}

func (d *todoDemo) reset() {
	d.hideAll()
	d.done.Set(d.completed)
	d.empty.Set(false)
	d.loading.Set(false)
	d.long.Set(false)
	d.stopped.Set(false)
}

func (d *todoDemo) settings(ref string) {
	action := func(key string, run func()) ui.Element { return workingChoice(liveGallery(key), nil, run) }
	group := func(key string, body func()) {
		workingSettingGroup(liveGallery(key), func() { button.ActionGroup().Children(body) })
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(14)).Children(func() {
		group("aiTodoPlanLabel", func() {
			workingChoice(liveGallery("aiTodoEmpty"), d.empty.Get, func() { d.empty.Set(true) })
			workingChoice(liveGallery("entryActive"), func() bool { return !d.empty.Get() && d.done.Get() < d.total() }, func() { d.empty.Set(false); d.done.Set(1) })
			workingChoice(liveGallery("aiTodoComplete"), func() bool { return !d.empty.Get() && d.done.Get() >= d.total() }, func() { d.empty.Set(false); d.done.Set(d.total()) })
			action("aiTodoAdvance", func() {
				if n := d.done.Peek(); n < d.total() {
					d.done.Set(n + 1)
				}
			})
			checkbox.Checkbox(d.loading, checkbox.Options{Label: liveGallery("aiTodoLoading")})
			checkbox.Checkbox(d.long, checkbox.Options{Label: liveGallery("aiTodoLong")})
		})
		group("entryGoal", func() {
			choice := func(key string, status goal.Status) {
				workingChoice(liveGallery(key), func() bool { return d.status.Get() == status }, func() { d.status.Set(status) })
			}
			choice("aiTodoEmpty", goal.Inactive)
			choice("entryActive", goal.Active)
			choice("entryPaused", goal.Paused)
			choice("entryBlocked", goal.Blocked)
			choice("entryCompleted", goal.Completed)
			choice("entryStopped", goal.Stopped)
		})
		group("entryTasks", func() {
			action("entryAdd", d.addTask)
			idle := func() bool {
				return !slices.ContainsFunc(d.tasks.Get(), func(task taskmonitor.Task) bool { return task.Status == taskmonitor.TaskRunning })
			}
			action("entryFinish", func() { d.finish(taskmonitor.TaskCompleted) }).Disabled(idle)
			action("entryFail", func() { d.finish(taskmonitor.TaskFailed) }).Disabled(idle)
			action("entryClearFinished", d.clearFinished).Disabled(func() bool {
				return !slices.ContainsFunc(d.tasks.Get(), func(task taskmonitor.Task) bool { return task.Status != taskmonitor.TaskRunning })
			})
			action("entryClear", func() { d.tasks.Set(nil) }).Disabled(func() bool { return len(d.tasks.Get()) == 0 })
		})
		button.ActionGroup().Children(func() {
			action("entryShow", d.showAll)
			action("entryHide", d.hideAll)
			action("aiTodoReset", d.reset)
		})
		button.ActionGroup().Children(func() {
			for _, slug := range []string{"todo", "goal", "task-monitor"} {
				link.Link(agentGuideFallbackPackages[slug][0], repositoryURL+"/blob/"+ref+"/docs/components/"+slug+".md", link.Options{Underline: true, External: true})
			}
		})
	})
}

func (s *State) todoSections() documentDetail {
	d := &s.AITodo
	if s.Browser.ModuleStageOnly {
		d = &s.AITodoModule
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:       "popover",
			Title:    galleryText(s.locale, "aiTodoExample"),
			Preview:  d.preview,
			Settings: func() { d.settings(s.sourceRef()) },
		}},
		Code: compiledExample("StatusEntry-01"),
	}
}

func todoCatalogEntry() CatalogEntry {
	return CatalogEntry{key: "ai-todo-popover", Name: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), ShortName: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), Purpose: galleryText("zh-Hans", "catalog_ai_todo_popover_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "状态栏入口", Topic: "todo", Guide: "todo", relatedGuides: []string{"goal", "task-monitor"}, sourceFile: "todo.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.todoSections() },
	}
}
