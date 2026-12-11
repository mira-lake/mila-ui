package checklist_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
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
			checklist.TaskChecklist(checklist.TaskChecklistOptions{
				Title:        "Review",
				ItemsFunc:    func() []checklist.TaskChecklistItem { rev.Get(); return items },
				ShowSummary:  true,
				ReduceMotion: true,
				OnAction:     func(id string) { opened = append(opened, id) },
			})
		})
	}, testkit.WithSize(390, 600))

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
					checklist.TaskChecklist(checklist.TaskChecklistOptions{
						Title:        "窄容器内的任务清单",
						Description:  "说明不会覆盖任务或操作。",
						ShowSummary:  true,
						ReduceMotion: true,
						Items:        []checklist.TaskChecklistItem{{ID: "long", Title: title, Detail: strings.Repeat("说明跟随任务正文换行。", 4), ActionLabel: "查看", State: statusui.StatusFailed}},
						OnAction:     func(string) {},
					})
				})
			}, testkit.WithSize(width, 900), testkit.WithMode(mode))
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
			checklist.TaskChecklist(checklist.TaskChecklistOptions{
				ItemsFunc:    items.Get,
				ShowSummary:  true,
				ReduceMotion: true,
			})
			ui.Button("After")
		})
	}, testkit.WithSize(390, 500))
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
