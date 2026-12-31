package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	popup                           todo.State
	completed                       int // Initial progress supplied by the gallery.
	done                            *ui.Signal[int]
	loading, empty, long, utilities *ui.Signal[bool]
}

func (d *todoDemo) options() todo.Options {
	d.init()
	return todo.Options{Loading: d.loading.Get}
}

func (d *todoDemo) init() {
	if d.done != nil {
		return
	}
	d.done = ui.NewSignal(d.completed)
	d.utilities = ui.NewSignal(false)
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
	host := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(560), style.MinWidth(0), style.MinHeight(270), style.Padding(20), style.Gap(8), theme.Style(func(tok *theme.Tokens) style.Attr {
		if tok.Mode == theme.AppearanceBlack {
			return style.Of(style.Radius(tok.Radius.Panel), style.Background(tok.Surface.Base), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
		}
		return style.Of(style.Radius(tok.Radius.Panel), style.Background(style.Palette.Text.Alpha(.025)))
	}))
	host.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text(liveGallery("aiTodoWorkspace")).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600), style.Grow(1))
			ui.Show(func() bool { return !d.empty.Get() }, func() {
				ui.Text(func() string { return fmt.Sprintf("%d / %d", min(d.done.Get(), d.total()), d.total()) }).Style(chatCaption())
			})
		})
		ui.Text(liveGallery("aiTodoWorkspaceBody")).Style(chatCaption())
		ui.Box().Style(style.Grow(1), style.MinHeight(140))
		working.Bar(func() working.BarData {
			return working.BarData{Visible: true, Status: galleryText(c.Locale(), "composerRailExecWorking") + " · 12s"}
		}, working.BarOptions{Trailing: func() {
			todo.Popover(&d.popup, func() []todo.Item { return d.items(c.Locale()) }, todo.Options{
				Loading: d.loading.Get, HideCount: true, HideWhenEmpty: true,
			})
			ui.Show(d.utilities, func() {
				goal.Popover(&goal.State{}, goal.Options{
					Status: func() goal.Status { return goal.Active },
					Title:  liveGallery("aiTodoWorkspace"),
				})
				taskmonitor.Popover(&taskmonitor.State{}, func() []taskmonitor.Task {
					return []taskmonitor.Task{{ID: "build", Title: galleryText(c.Locale(), "composerRailSeedTask1Title"), Status: taskmonitor.TaskRunning}}
				}, taskmonitor.Options{HideWhenEmpty: true})
			})
		}})
	})
}

func (d *todoDemo) settings() {
	c := ui.Current()
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, setting := range []struct {
			key   string
			value *ui.Signal[bool]
		}{{"aiTodoLoading", d.loading}, {"aiTodoEmpty", d.empty}, {"aiTodoLong", d.long}, {"aiTodoUtilities", d.utilities}} {
			checkbox.Checkbox(setting.value, checkbox.Options{Label: func() string { return galleryText(c.Locale(), setting.key) }})
		}
	})
	button.ActionGroup().Children(func() {
		for _, action := range []struct {
			key string
			run func()
		}{
			{"aiTodoAdvance", func() {
				if done := d.done.Peek(); done < d.total() {
					d.done.Set(done + 1)
				}
			}},
			{"aiTodoComplete", func() {
				if total := d.total(); total > d.done.Peek() {
					d.done.Set(total)
				}
			}},
			{"aiTodoReset", func() {
				d.done.Set(1)
				d.loading.Set(false)
				d.empty.Set(false)
				d.long.Set(false)
				d.utilities.Set(false)
			}},
		} {
			action := action
			button.Button(liveGallery(action.key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(action.run)
		}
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
			Settings: d.settings,
		}},
		Code: compiledExample("Todo-01"),
	}
}

func todoCatalogEntry() CatalogEntry {
	return CatalogEntry{key: "ai-todo-popover", Name: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), ShortName: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), Purpose: galleryText("zh-Hans", "catalog_ai_todo_popover_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "AI 任务清单", Topic: "todo", Guide: "todo", sourceFile: "todo.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.todoSections() },
	}
}
