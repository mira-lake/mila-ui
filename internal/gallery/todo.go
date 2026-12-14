package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chatCaption() style.Attr {
	return theme.Style(func(t *theme.Tokens) style.Attr {
		return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Muted))
	})
}

type todoDemo struct {
	popup                checklist.TodoState
	completed            int // Initial progress supplied by the gallery.
	done                 *ui.Signal[int]
	loading, empty, long *ui.Signal[bool]
	code                 exampleCodeCache
}

func (d *todoDemo) options(language string) checklist.TodoOptions {
	d.init()
	return checklist.TodoOptions{LoadingFunc: d.loading.Get, ItemsFunc: func() []checklist.TodoItem { return d.items(language) }}
}

func (d *todoDemo) init() {
	if d.done != nil {
		return
	}
	d.done = ui.NewSignal(d.completed)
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

func (d *todoDemo) items(language string) []checklist.TodoItem {
	total := d.total()
	if total == 0 {
		return nil
	}
	items := make([]checklist.TodoItem, total)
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
			item.Status = checklist.TodoCompleted
		case i == completed:
			item.Status = checklist.TodoInProgress
		default:
			item.Status = checklist.TodoPending
		}
	}
	return items
}

func (d *todoDemo) snippet(language string) string {
	d.init()
	key := fmt.Sprintf("%s/%d/%t/%t/%t", language, d.done.Get(), d.loading.Get(), d.empty.Get(), d.long.Get())
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		items := d.items(language)
		var b strings.Builder
		b.WriteString("// Keep todoPopup on the window model; updates replace the host's items.\nchecklist.TodoPopover(&todoPopup, checklist.TodoOptions{\n")
		fmt.Fprintf(&b, "    Loading: %t,\n    Items: []checklist.TodoItem{\n", d.loading.Get())
		for _, item := range items {
			state := "checklist.TodoPending"
			if item.Status == checklist.TodoCompleted {
				state = "checklist.TodoCompleted"
			} else if item.Status == checklist.TodoInProgress {
				state = "checklist.TodoInProgress"
			}
			fmt.Fprintf(&b, "        {ID: %q, Title: %q, ActiveTitle: %q, Detail: %q, Status: %s},\n", item.ID, item.Title, item.ActiveTitle, item.Detail, state)
		}
		b.WriteString("    },\n})")
		return b.String()
	})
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
		ui.Text(galleryText(c.Locale(), "aiTodoWorkspace")).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600))
		ui.Text(galleryText(c.Locale(), "aiTodoWorkspaceBody")).Style(chatCaption())
		ui.Box().Style(style.Grow(1), style.MinHeight(140))
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12)).Children(func() {
			ui.Text(galleryText(c.Locale(), "aiTodoPlanLabel")).Style(chatCaption(), style.Grow(1))
			checklist.TodoPopover(&d.popup, d.options(c.Locale()))
		})
	})
}

func (d *todoDemo) settings() {
	c := ui.Current()
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, setting := range []struct {
			key   string
			value *ui.Signal[bool]
		}{{"aiTodoLoading", d.loading}, {"aiTodoEmpty", d.empty}, {"aiTodoLong", d.long}} {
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
			}},
		} {
			button.Button(galleryText(c.Locale(), action.key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(action.run)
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
		BuildCode: func() string { return d.snippet(s.locale) },
	}
}

func todoCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 730, ID: "ai-todo-popover", Name: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), ShortName: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), Purpose: galleryText("zh-Hans", "catalog_ai_todo_popover_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "AI 任务清单", Topic: "task-checklist", Guide: "checklist", sourceFile: "todo.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.todoSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.todoSections(), d.ContentWidth)
		},
	}
}
