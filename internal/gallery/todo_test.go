package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestAITodoGalleryExternalPopupAndMatchingUsage(t *testing.T) {
	entry, ok := LookupCatalogCode("StatusEntry-01")
	if !ok || entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "状态栏入口" || entry.key != "ai-todo-popover" {
		t.Fatal("AI Todo is not independently discoverable")
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/StatusEntry-01")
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
	want := compiledExample("StatusEntry-01")
	for _, language := range []string{"zh-Hans", "en"} {
		s.locale = language
		for _, loading := range []bool{false, true} {
			s.AITodo.loading.Set(loading)
			s.AITodo.long.Set(true)
			detail := s.todoSections()
			code := detail.resolveCode()
			if detail.BuildCode != nil || code != want {
				t.Fatalf("StatusEntry-01 (%s): expected static compiled example, dynamic=%v", language, detail.BuildCode != nil)
			}
			if !strings.Contains(code, "todo.Popover") || !strings.Contains(code, "todo.Completed") {
				t.Fatal("compiled usage snippet missing todo.Popover API")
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
	entry, _ := LookupCatalogCode("StatusEntry-01")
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
	s.RestoreBrowserLocation("#components/StatusEntry-01")
	tt := newGalleryTester(t, s.View, 1200, 900)
	tt.SetLocale("en")
	entry, _ := LookupCatalogCode("StatusEntry-01")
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
	s.RestoreBrowserLocation("#components/StatusEntry-01")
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
	s.RestoreBrowserLocation("#components/StatusEntry-01")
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
	mustClick(t, tt, "Copy: StatusEntry-01 · Go")
	if got, want := tt.Clipboard(), compiledExample("StatusEntry-01"); got != want {
		t.Fatalf("copied snippet drifted from compiled canonical example:\ngot:\n%s\nwant:\n%s", got, want)
	}
	mustClick(t, tt, "All done")
	if _, ok := tt.AccessByRole(ui.RolePopup, "All done"); !ok {
		t.Fatal("completed plan did not open with its completion title")
	}
}

func TestStatusEntryControls(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Todo-01")
	if s.BrowserLocation() != "#components/StatusEntry-01" {
		t.Fatalf("old route resolved to %q", s.BrowserLocation())
	}
	entry, _ := LookupCatalogCode("StatusEntry-01")
	guide := formatAgentGuidePayload(entry)
	for _, name := range []string{"todo.Popover", "goal.Popover", "taskmonitor.Popover"} {
		if !strings.Contains(guide, name) || !strings.Contains(compiledExample(entry.Code), name) {
			t.Fatalf("missing %s guide or example", name)
		}
	}
	h := newGalleryTester(t, s.View, 1440, 1080)
	h.SetLocale("en")
	elapsed, hasElapsed := h.Find("12s")
	total, hasTotal := h.Find("24.8k")
	details, hasDetails := h.Find("Details")
	if !hasElapsed || !hasTotal || !hasDetails || elapsed.X+elapsed.W > total.X || total.X+total.W > details.X {
		t.Fatalf("expected elapsed and total together before Details, got %v %v %v", elapsed, total, details)
	}
	click := func(label string) {
		t.Helper()
		mustClick(t, h, label)
		for range 14 {
			h.Frame()
		}
	}
	check := func(plan, goal, tasks bool) {
		t.Helper()
		for name, want := range map[string]bool{"Todos": plan, "Goal": goal, "Background tasks": tasks} {
			if _, ok := h.AccessByRole(ui.RoleButton, name); ok != want {
				t.Errorf("%s visible=%t want %t", name, ok, want)
			}
		}
	}
	click("Hide all")
	if _, ok := h.AccessByRole(ui.RoleButton, "Stop"); ok {
		t.Fatal("hiding all entries left a stop button on the status bar")
	}
	check(false, false, false)
	click("Add one")
	click("Finish one")
	check(false, false, true)
	click("Add one")
	click("Fail one")
	if tasks := s.AITodo.tasks.Peek(); len(tasks) != 2 || tasks[0].Status != taskmonitor.TaskCompleted || tasks[1].Status != taskmonitor.TaskFailed {
		t.Fatalf("terminal tasks: %v", tasks)
	}
	click("Show all")
	check(true, true, true)
	click("Goal")
	click("Pause")
	click("Resume")
	click("Cancel goal")
	check(true, false, true)
	click("Blocked")
	click("Goal")
	if !h.HasText("Usage limit reached") {
		t.Fatal("blocked goal did not explain the limit")
	}
	click("Resume")
	if h.HasText("Usage limit reached") || !h.HasText("Pause") {
		t.Fatal("resumed goal kept the blocked presentation")
	}
	click("Cancel goal")
	click("Completed")
	click("Goal")
	click("Clear")
	check(true, false, true)
	click("Clear finished")
	check(true, false, false)
	click("Add one")
	check(true, false, true)
	click("Clear all")
	check(true, false, false)
	click("Reset")
	check(true, false, false)
}
