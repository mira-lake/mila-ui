package checklist_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	statusui "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func motionPending(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Animating() || h.Timers() > 0
}

func TestTaskChecklistKeepsOriginalActionsAndExplicitCounts(t *testing.T) {
	items := []checklist.TaskChecklistItem{
		{ID: "first", Title: "First", State: statusui.StatusDone, ActionLabel: "View"},
		{ID: "second", Title: "Second", Detail: "Original detail", State: statusui.StatusRunning, ActionLabel: "View"},
		{ID: "unknown", Title: "Unknown", State: 255},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	var opened []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			checklist.TaskChecklist(func() []checklist.TaskChecklistItem { rev.Get(); return items }, checklist.TaskChecklistOptions{
				Title:       prop.Str("Review"),
				ShowSummary: true,
				OnAction:    func(id string) { opened = append(opened, id) },
			})
		})
	}, testkit.WithSize(390, 600), testkit.WithReduceMotion(true))

	if !h.HasText("当前清单：1 / 3 已完成") {
		t.Fatal("summary inferred completion or counted an unknown state")
	}
	st := h.MustAccessByRole(ui.RoleStatus, "Second，处理中")
	if st.Description != "Original detail" {
		t.Fatalf("task detail is not associated with its status: %+v", st)
	}
	if err := h.Click("View：Second"); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(items)
	bump()
	h.Frame()
	if !h.Focused("View：Second") {
		t.Fatal("reordering replaced the original row's native button identity")
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(opened, []string{"second", "second"}) || items[1].State != statusui.StatusRunning || !h.HasText("当前清单：1 / 3 已完成") {
		t.Fatal("action followed order/selection or changed a task fact")
	}
	items[1].State, items[1].Detail = statusui.StatusDone, ""
	bump()
	h.Frame()
	if !h.HasText("当前清单：2 / 3 已完成") {
		t.Fatal("explicit caller completion did not update the current checklist count")
	}
	st = h.MustAccessByRole(ui.RoleStatus, "Second，已完成")
	if st.Description != "" {
		t.Fatal("hiding detail retained stale accessible description")
	}
}

func TestTaskChecklistLongTextAndActionsFitTheirContainer(t *testing.T) {
	for _, width := range []float32{220, 300, 640} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			title := strings.Repeat("任务标题需要自然换行", 6)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(width)).Children(func() {
					checklist.TaskChecklist(
						[]checklist.TaskChecklistItem{{ID: "long", Title: title, Detail: strings.Repeat("说明跟随任务正文换行。", 4), ActionLabel: "查看", State: statusui.StatusFailed}},
						checklist.TaskChecklistOptions{
							Title:       prop.Str("窄容器内的任务清单"),
							Description: prop.Str("说明不会覆盖任务或操作。"),
							ShowSummary: true,
							OnAction:    func(string) {},
						},
					)
				})
			}, testkit.WithSize(width, 900), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			st := h.MustAccessByRole(ui.RoleStatus, title+"，失败")
			action := h.MustAccessByRole(ui.RoleButton, "查看："+title)
			if st.Bounds.X < 0 || action.Bounds.X+action.Bounds.W > width+1 || st.Bounds.X+st.Bounds.W > action.Bounds.X || st.Bounds.H <= 28 {
				t.Fatalf("task/action overlap or long title does not wrap at %v: status=%v action=%v", width, st.Bounds, action.Bounds)
			}
			group := h.MustAccessByRole(ui.RoleGroup, "窄容器内的任务清单")
			if group.Bounds.W > width+1 || group.Bounds.Y+group.Bounds.H > 900 {
				t.Fatalf("composition exceeds parent at %v: %v", width, group.Bounds)
			}
		}
	}
}

func TestTaskChecklistMissingCapabilityAndEmptyData(t *testing.T) {
	items := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "first", Title: "First", ActionLabel: "View", State: statusui.StatusPending},
	}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			checklist.TaskChecklist(items, checklist.TaskChecklistOptions{
				ShowSummary: true,
			})
			ui.Button("After")
		})
	}, testkit.WithSize(390, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	btn := h.MustAccessByRole(ui.RoleButton, "View: First")
	if !btn.Disabled || !h.HasText("This list: 0 of 1 completed") {
		t.Fatalf("missing capability or translated summary is wrong: %+v", btn)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("read-only status or unavailable action added a Tab stop")
	}
	items.Set(nil)
	h.Frame()
	if !h.HasText("No checklist items supplied") || h.HasText("0 of 0") {
		t.Fatal("empty supplied data fabricated progress")
	}
}

func TestChecklistKeysSeparateEmptyDuplicateAndEmbeddedNUL(t *testing.T) {
	items := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "x", Title: "First X", State: statusui.StatusPending, ActionLabel: "Run"},
		{ID: "x", Title: "Second X", State: statusui.StatusDone, ActionLabel: "Run"},
		{ID: "x\x001", Title: "Literal NUL", State: statusui.StatusFailed, ActionLabel: "Run"},
		{ID: "", Title: "Empty A", State: statusui.StatusPending},
		{ID: "", Title: "Empty B", State: statusui.StatusDone},
	}, nil)
	var calls []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			checklist.TaskChecklist(items, checklist.TaskChecklistOptions{
				ShowSummary: true,
				OnAction:    func(id string) { calls = append(calls, id) },
			})
		})
	}, testkit.WithSize(400, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	for _, title := range []string{"First X", "Second X", "Literal NUL", "Empty A", "Empty B"} {
		if !h.HasText(title) {
			t.Fatalf("missing row %q (key collision overwrote row)", title)
		}
	}
	if err := h.Click("Run: Literal NUL"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Run: Second X"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{"x\x001", "x"}) {
		t.Fatalf("action IDs = %q, want [x\\x001 x]", calls)
	}

	// Reorder and verify every row stays distinct.
	reordered := slices.Clone(items.Peek())
	slices.Reverse(reordered)
	items.Set(reordered)
	h.Frame()
	for _, title := range []string{"First X", "Second X", "Literal NUL", "Empty A", "Empty B"} {
		if !h.HasText(title) {
			t.Fatalf("after reorder missing row %q", title)
		}
	}
}

func TestChecklistDisabledContract(t *testing.T) {
	t.Run("TaskChecklist", func(t *testing.T) {
		items := ui.NewSignalFunc([]checklist.TaskChecklistItem{
			{ID: "a", Title: "Alpha", Detail: "Initial", ActionLabel: "Open", State: statusui.StatusPending},
		}, nil)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return checklist.TaskChecklist(items, checklist.TaskChecklistOptions{
					Title:       prop.Str("Steps"),
					ShowSummary: true,
					OnAction:    func(string) { fires++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				items.Set([]checklist.TaskChecklistItem{
					{ID: "a", Title: "Alpha", Detail: "Updated", ActionLabel: "Open", State: statusui.StatusDone},
				})
				h.Frame()
				items.Set([]checklist.TaskChecklistItem{
					{ID: "a", Title: "Alpha", Detail: "Initial", ActionLabel: "Open", State: statusui.StatusPending},
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, ""); ok {
					h.ClickAt(testkit.AccessCenter(btn))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("TodoPopover", func(t *testing.T) {
		items := ui.NewSignalFunc([]checklist.TodoItem{
			{ID: "a", Title: "First", Status: checklist.TodoPending},
		}, nil)
		var st *checklist.TodoState
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = checklist.NewTodoState()
				return checklist.TodoPopover(st, items, checklist.TodoOptions{
					Title: prop.Str("Plan"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				items.Set([]checklist.TodoItem{
					{ID: "a", Title: "First", Status: checklist.TodoCompleted},
				})
			},
			Trigger: func(h *testkit.Harness) {
				wasOpen := st.IsOpen()
				_ = h.Click("Plan")
				if st.IsOpen() != wasOpen {
					fires++
				}
			},
			Fires: func() int { return fires },
		})
	})
}
