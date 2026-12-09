package checklist_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	statusui "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"strings"
	"testing"
)

func TestTaskChecklistKeepsOriginalActionsAndExplicitCounts(t *testing.T) {
	items := []checklist.TaskChecklistItem{
		{ID: "first", Title: "First", State: statusui.StatusDone, ActionLabel: "View"},
		{ID: "second", Title: "Second", Detail: "Original detail", State: statusui.StatusRunning, ActionLabel: "View"},
		{ID: "unknown", Title: "Unknown", State: 255},
	}
	var opened []string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() {
			c.Key("task-group-window")
			checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: "Review", Items: items, ShowSummary: true, ReduceMotion: true, OnAction: func(id string) { opened = append(opened, id) }})
		})
	}, 390, 600)
	if !tt.HasText("当前清单：1 / 3 已完成") {
		t.Fatal("summary inferred completion or counted an unknown state")
	}
	status, ok := tt.AccessByRole(ui.RoleStatus, "Second，处理中")
	if !ok || status.Description != "Original detail" {
		t.Fatalf("task detail is not associated with its status: %+v", status)
	}
	if err := tt.Click("View：Second"); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(items)
	tt.Frame()
	if !tt.Focused("View：Second") {
		t.Fatal("reordering replaced the original row's native button identity")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(opened, []string{"second", "second"}) || items[1].State != statusui.StatusRunning || !tt.HasText("当前清单：1 / 3 已完成") {
		t.Fatal("action followed order/selection or changed a task fact")
	}
	items[1].State, items[1].Detail = statusui.StatusDone, ""
	tt.Frame()
	if !tt.HasText("当前清单：2 / 3 已完成") {
		t.Fatal("explicit caller completion did not update the current checklist count")
	}
	status, _ = tt.AccessByRole(ui.RoleStatus, "Second，已完成")
	if status.Description != "" {
		t.Fatal("hiding detail retained stale accessible description")
	}
}

func TestTaskChecklistLongTextAndActionsFitTheirContainer(t *testing.T) {
	for _, width := range []int{220, 300, 640} {
		for _, dark := range []bool{false, true} {
			title := strings.Repeat("任务标题需要自然换行", 6)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(float32(width)).Children(func() {
					checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Title: "窄容器内的任务清单", Description: "说明不会覆盖任务或操作。", ShowSummary: true, ReduceMotion: true,
						Items:    []checklist.TaskChecklistItem{{ID: "long", Title: title, Detail: strings.Repeat("说明跟随任务正文换行。", 4), ActionLabel: "查看", State: statusui.StatusFailed}},
						OnAction: func(string) {},
					})
				})
			}, width, 900)
			status, ok := tt.AccessByRole(ui.RoleStatus, title+"，失败")
			action, found := tt.AccessByRole(ui.RoleButton, "查看："+title)
			if !ok || !found || status.Bounds.X < 0 || action.Bounds.X+action.Bounds.W > float32(width)+1 || status.Bounds.X+status.Bounds.W > action.Bounds.X || status.Bounds.H <= 28 {
				t.Fatalf("task/action overlap or long title does not wrap at %d: status=%v action=%v", width, status.Bounds, action.Bounds)
			}
			group, _ := tt.AccessByRole(ui.RoleGroup, "窄容器内的任务清单")
			if group.Bounds.W > float32(width)+1 || group.Bounds.Y+group.Bounds.H > 900 {
				t.Fatalf("composition exceeds parent at %d: %v", width, group.Bounds)
			}
		}
	}
}

func TestTaskChecklistMissingCapabilityAndEmptyData(t *testing.T) {
	items := []checklist.TaskChecklistItem{{ID: "first", Title: "First", ActionLabel: "View", State: statusui.StatusPending}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Items: items, ShowSummary: true, ReduceMotion: true})
			ui.Button(c, "After")
		})
	}, 390, 500)
	tt.SetLocale("en")
	button, ok := tt.AccessByRole(ui.RoleButton, "View: First")
	if !ok || !button.Disabled || !tt.HasText("This list: 0 of 1 completed") {
		t.Fatalf("missing capability or translated summary is wrong: %+v", button)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("read-only status or unavailable action added a Tab stop")
	}
	items = nil
	tt.Frame()
	if !tt.HasText("No checklist items supplied") || tt.HasText("0 of 0") {
		t.Fatal("empty supplied data fabricated progress")
	}
}
