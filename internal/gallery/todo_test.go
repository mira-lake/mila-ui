package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAITodoGalleryExternalPopupAndMatchingUsage(t *testing.T) {
	entry, ok := LookupCatalogCode("TodoList-01")
	if !ok || entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "AI 任务清单" || entry.ID != "ai-todo-popover" {
		t.Fatal("AI Todo is not independently discoverable")
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TodoList-01")
	tt := ui.NewTester(s.View, 1200, 900)
	if _, found := tt.AccessByRole(ui.RoleListItem, "正在调整布局与间距，进行中"); found {
		t.Fatal("Todo list appeared inline before opening its trigger")
	}
	mustClick(t, tt, "任务清单")
	if _, found := tt.AccessByRole(ui.RolePopup, "任务清单"); !found || !s.AITodo.popup.Open {
		t.Fatal("count button did not open its external popup")
	}
	if _, found := tt.AccessByRole(ui.RoleListItem, "正在调整布局与间距，进行中"); !found {
		t.Fatal("popup does not consume the real public AI Todo component")
	}
	s.AITodo.completed = 5
	tt.Frame()
	if _, found := tt.AccessByRole(ui.RolePopup, "全部完成"); !found {
		t.Fatal("host update did not reach the mounted popup")
	}
	for _, language := range []string{"zh-Hans", "en"} {
		for _, loading := range []bool{false, true} {
			s.AITodo.loading, s.AITodo.long = loading, true
			code := s.AITodo.snippet(language)
			if !strings.Contains(code, "checklist.TodoPopover") || !strings.Contains(code, "section-17") || !strings.Contains(code, "checklist.TodoCompleted") {
				t.Fatal("usage snippet is stale or hides the selected long-list setting")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc build() {\n"+code+"\n}", parser.AllErrors); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAITodoDirectoryPreviewUsesIndependentPublicControl(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	entry, _ := LookupCatalogCode("TodoList-01")
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() { s.browserPreview(c, entry) })
	}, 500, 600)
	tt.SetLocale("en")
	mustClick(t, tt, "Todos")
	if !s.AITodoPreview.popup.Open || s.AITodo.popup.Open {
		t.Fatal("directory popup is missing or shares presentation with the detail example")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Adjusting layout and spacing, In progress"); !ok {
		t.Fatal("directory card does not mount the genuine Todo control")
	}
}

func TestAITodoModuleAndDetailKeepIndependentOwners(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TodoList-01")
	tt := ui.NewTester(s.View, 1200, 900)
	tt.SetLocale("en")
	entry, _ := LookupCatalogCode("TodoList-01")
	module := browserModuleSlug(browserModuleKey(entry.NavigationGroup, entry.NavigationModule))
	s.RestoreBrowserLocation("#components/module/" + module)
	tt.Frame()
	mustClick(t, tt, "Todos")
	if !s.AITodoModule.popup.Open || s.AITodo.popup.Open || s.AITodoPreview.popup.Open {
		t.Fatal("module popup reused another presentation's owner")
	}
	s.AITodoModule.completed = 4
	tt.Frame()
	if !tt.HasText("4 / 5") || s.AITodo.completed != 1 {
		t.Fatal("module updates leaked into the detail fixture")
	}
	s.RestoreBrowserLocation("#components/TodoList-01")
	tt.Frame()
	mustClick(t, tt, "Todos")
	if !s.AITodo.popup.Open || !tt.HasText("1 / 5") {
		t.Fatal("detail round trip lost its independent popup or task facts")
	}
}
