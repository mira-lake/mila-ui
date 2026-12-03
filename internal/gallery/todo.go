package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type todoDemo struct {
	popup                checklist.TodoState
	completed            int
	loading, empty, long bool
	code                 exampleCodeCache[string]
}

func (d *todoDemo) options(language string) checklist.TodoOptions {
	o := checklist.TodoOptions{Loading: d.loading}
	if d.empty {
		return o
	}
	for i, id := range []string{"inspect", "layout", "keyboard", "verify", "deliver"} {
		state := checklist.TodoPending
		if i < d.completed {
			state = checklist.TodoCompleted
		} else if i == d.completed {
			state = checklist.TodoInProgress
		}
		o.Items = append(o.Items, checklist.TodoItem{ID: id, Title: galleryText(language, "aiTodoTask"+id), ActiveTitle: galleryText(language, "aiTodoActive"+id), Status: state})
	}
	if d.long {
		for i := 0; i < 18; i++ {
			o.Items = append(o.Items, checklist.TodoItem{ID: fmt.Sprintf("section-%d", i), Title: galleryText(language, "aiTodoLongTask", map[string]any{"number": i + 1}), Detail: galleryText(language, "aiTodoLongDetail")})
		}
	}
	return o
}

func (d *todoDemo) snippet(language string) string {
	key := fmt.Sprintf("%s/%d/%t/%t/%t", language, d.completed, d.loading, d.empty, d.long)
	return d.code.get(key, func() string {
		o := d.options(language)
		var b strings.Builder
		b.WriteString("// Keep todoPopup on the window model; updates replace the host's items.\nchecklist.TodoPopover(c, &todoPopup, checklist.TodoOptions{\n")
		fmt.Fprintf(&b, "    Loading: %t,\n    Items: []checklist.TodoItem{\n", o.Loading)
		for _, item := range o.Items {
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

func (s *State) todoSections() documentDetail {
	d := &s.AITodo
	if s.Browser.ModuleStageOnly {
		d = &s.AITodoModule
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "popover",
			Title: galleryText(s.locale, "aiTodoExample"),
			Preview: func(c *ui.Context, _ float32) {
				tok := theme.TokensOf(c)
				host := ui.Column(c).FillWidth().MaxWidth(560).MinWidth(0).MinHeight(270).Padding(20).Gap(8).Radius(tok.Radius.Panel).Background(c.Theme().Text.Alpha(.025))
				if tok.Mode == theme.AppearanceBlack {
					host.Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Subtle)
				}
				host.Children(func() {
					ui.Text(c, galleryText(c.Locale(), "aiTodoWorkspace")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
					ui.Text(c, galleryText(c.Locale(), "aiTodoWorkspaceBody")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					ui.Box(c).Grow(1).MinHeight(140)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
						ui.Text(c, galleryText(c.Locale(), "aiTodoPlanLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Grow(1)
						c.Key("todo")
						checklist.TodoPopover(c, &d.popup, d.options(c.Locale()))
					})
				})
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for _, setting := range []struct {
						key   string
						value *bool
					}{{"aiTodoLoading", &d.loading}, {"aiTodoEmpty", &d.empty}, {"aiTodoLong", &d.long}} {
						checkbox.Checkbox(c, setting.value, checkbox.Options{Label: galleryText(c.Locale(), setting.key)})
					}
				})
				button.ActionGroup(c).Children(func() {
					for _, action := range []struct {
						key string
						run func()
					}{
						{"aiTodoAdvance", func() { d.completed = min(5, d.completed+1) }},
						{"aiTodoComplete", func() { d.completed = 5 }},
						{"aiTodoReset", func() { d.completed = 1; d.loading, d.empty, d.long = false, false, false }},
					} {
						button.Button(c, galleryText(c.Locale(), action.key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(action.run)
					}
				})
			},
		}},
		Code: d.snippet(s.locale),
	}
}

func todoCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 730, ID: "ai-todo-popover", Name: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), ShortName: galleryText("zh-Hans", "catalog_ai_todo_popover_name"), Purpose: galleryText("zh-Hans", "catalog_ai_todo_popover_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "AI 任务清单", Topic: "task-checklist", Guide: "checklist", sourceFile: "todo.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.todoSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.todoSections(), d.ContentWidth)
		},
	}
}
