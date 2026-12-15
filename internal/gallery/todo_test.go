package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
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
	tt := newGalleryTester(t, s.View, 1200, 900)
	if _, found := tt.AccessByRole(ui.RoleListItem, "正在调整布局与间距，进行中"); found {
		t.Fatal("Todo list appeared inline before opening its trigger")
	}
	mustClick(t, tt, "任务清单")
	if _, found := tt.AccessByRole(ui.RolePopup, "任务清单"); !found || !s.AITodo.popup.IsOpen() {
		t.Fatal("count button did not open its external popup")
	}
	if _, found := tt.AccessByRole(ui.RoleListItem, "正在调整布局与间距，进行中"); !found {
		t.Fatal("popup does not consume the real public AI Todo component")
	}
	s.AITodo.done.Set(5)
	tt.Frame()
	if _, found := tt.AccessByRole(ui.RolePopup, "全部完成"); !found {
		t.Fatal("host update did not reach the mounted popup")
	}
	want := compiledExample("TodoList-01")
	for _, language := range []string{"zh-Hans", "en"} {
		s.locale = language
		for _, loading := range []bool{false, true} {
			s.AITodo.loading.Set(loading)
			s.AITodo.long.Set(true)
			detail := s.todoSections()
			code := detail.resolveCode()
			if detail.BuildCode != nil || code != want {
				t.Fatalf("TodoList-01 (%s): expected static compiled example, dynamic=%v", language, detail.BuildCode != nil)
			}
			if !strings.Contains(code, "checklist.TodoPopover") || !strings.Contains(code, "checklist.TodoCompleted") {
				t.Fatal("compiled usage snippet missing checklist.TodoPopover API")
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
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() { s.browserPreview(entry) })
	}, 500, 600)
	tt.SetLocale("en")
	mustClick(t, tt, "Todos")
	if !s.AITodoPreview.popup.IsOpen() || s.AITodo.popup.IsOpen() {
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
	tt := newGalleryTester(t, s.View, 1200, 900)
	tt.SetLocale("en")
	entry, _ := LookupCatalogCode("TodoList-01")
	module := browserModuleSlug(browserModuleKey(entry.NavigationGroup, entry.NavigationModule))
	s.RestoreBrowserLocation("#components/module/" + module)
	tt.Frame()
	mustClick(t, tt, "Todos")
	if !s.AITodoModule.popup.IsOpen() || s.AITodo.popup.IsOpen() || s.AITodoPreview.popup.IsOpen() {
		t.Fatal("module popup reused another presentation's owner")
	}
	s.AITodoModule.done.Set(4)
	tt.Frame()
	if !tt.HasText("4 / 5") || s.AITodo.done.Peek() != 1 {
		t.Fatal("module updates leaked into the detail fixture")
	}
	s.RestoreBrowserLocation("#components/TodoList-01")
	tt.Frame()
	mustClick(t, tt, "Todos")
	if !s.AITodo.popup.IsOpen() || !tt.HasText("1 / 5") {
		t.Fatal("detail round trip lost its independent popup or task facts")
	}
}

func TestTodoLivePlanEscapeAndRetirement(t *testing.T) {
	d := todoDemo{completed: 1}
	d.init()
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted, func() { d.preview(560) })
	}, 620, 760)
	tt.SetLocale("en")
	mustClick(t, tt, "Todos")
	d.done.Set(5)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, "All done"); !ok {
		t.Fatal("open plan did not update")
	}
	tt.Key(0, ui.KeyEscape)
	if d.popup.IsOpen() {
		t.Fatal("Escape left the plan open")
	}
	mustClick(t, tt, "All done")
	if !d.popup.IsOpen() {
		t.Fatal("completed plan did not reopen")
	}
	mounted.Set(false)
	tt.Frame()
	if d.popup.IsOpen() || tt.Timers() != 0 {
		t.Fatal("unmounted plan retained popup ownership or an active timer")
	}
	mounted.Set(true)
	tt.Frame()
	if d.popup.IsOpen() || !tt.HasText("5 / 5") {
		t.Fatal("remount lost facts or reopened a retired popup")
	}
}

func TestTodoLongListCompletesEveryStepAndCopiesState(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TodoList-01")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetLocale("en")
	mustClick(t, tt, "Long list")
	if !tt.HasText("1 / 23") {
		t.Fatal("long plan did not include the additional steps")
	}
	for range 5 {
		mustClick(t, tt, "Complete current step")
	}
	if !tt.HasText("6 / 23") {
		t.Errorf("completing step six left %d of 23 completed", s.AITodo.done.Peek())
	}
	mustClick(t, tt, "Todos")
	next := galleryText("en", "aiTodoLongTask", map[string]any{"number": 2})
	if _, ok := tt.AccessByRole(ui.RoleListItem, next+", In progress"); !ok {
		t.Error("the seventh item is not in progress")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "Complete all")
	if !tt.HasText("23 / 23") {
		t.Errorf("complete all left %d of 23 completed", s.AITodo.done.Peek())
	}
	mustClick(t, tt, "Complete current step")
	if !tt.HasText("23 / 23") || s.AITodo.done.Peek() != 23 {
		t.Fatal("the completed plan advanced beyond the last item")
	}
	mustClick(t, tt, "Copy: TodoList-01 · Go")
	if got, want := tt.Clipboard(), compiledExample("TodoList-01"); got != want {
		t.Fatalf("copied snippet drifted from compiled canonical example:\ngot:\n%s\nwant:\n%s", got, want)
	}
	mustClick(t, tt, "All done")
	if _, ok := tt.AccessByRole(ui.RolePopup, "All done"); !ok {
		t.Fatal("completed plan did not open with its completion title")
	}
}
