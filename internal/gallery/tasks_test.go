package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"slices"
	"testing"
)

func taskPage(t *testing.T) int {
	t.Helper()
	p := slices.Index(pageNames, "任务列表与四类详情")
	if p < 0 {
		t.Fatal("missing task gallery")
	}
	return p
}
func TestTasksSizesThemesDetails(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, width), func(t *testing.T) {
				s := New()
				s.Page = taskPage(t)
				s.Dark = dark
				height := 900
				if width == 390 {
					height = 844
				}
				tt := ui.NewTester(s.View, width, height)
				shot(t, tt, fmt.Sprintf("tasks-list-%v-%d", dark, width))
				for i := 0; i < 4; i++ {
					ref := s.Tasks.Rows[0][i].Inputs[0].Ref
					s.Tasks.open(ref)
					tt.Frame()
					if len(s.Tasks.Intents) != 0 {
						t.Fatal("opening executed")
					}
					shot(t, tt, fmt.Sprintf("tasks-kind%d-%v-%d", i, dark, width))
					mustClick(t, tt, "返回任务列表")
				}
				s.Tasks.Scene = "refreshFailed"
				tt.Frame()
				if !tt.HasText("保留已有内容") {
					t.Fatal("refresh lost rows")
				}
				shot(t, tt, fmt.Sprintf("tasks-failure-%v-%d", dark, width))
			})
		}
	}
}
func TestTasksRetainedWindowsAndQuestion(t *testing.T) {
	s := New()
	s.Page = taskPage(t)
	d := &s.Tasks
	tt := ui.NewTester(s.View, 1280, 900)
	original := d.Selected
	mustClick(t, tt, "查找任务")
	tt.Type("不存在")
	if !tt.HasText("没有匹配项") {
		t.Fatal("empty search")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	mustClick(t, tt, "模拟新增任务")
	if d.Selected != original || d.Open {
		t.Fatal("new task stole choice")
	}
	d.Limits = [2]int{18, 6}
	d.History = true
	tt.Frame()
	d.open(d.Rows[1][0].Inputs[1].Ref)
	tt.Frame()
	if !tt.HasText("已回传") || !tt.HasText("待验收") {
		t.Fatal("delivery/acceptance conflated")
	}
	mustClick(t, tt, "关闭面板")
	mustClick(t, tt, "重开所选详情")
	if d.Selected != d.Rows[1][0].Inputs[1].Ref || d.Limits != [2]int{18, 6} {
		t.Fatal("close reset input or windows")
	}
	d.open(d.Rows[0][2].Inputs[0].Ref)
	tt.Frame()
	if !tt.HasText("需要你的回答") || !tt.HasText("窄屏输入") {
		t.Fatal("accepted card not composed")
	}
	if len(d.Intents) != 0 {
		t.Fatal("view answered")
	}
	// Distinct same-name requests retain separate original question values.
	refs := []mila.TaskRef{d.Rows[0][2].Inputs[0].Ref, d.Rows[0][6].Inputs[0].Ref}
	d.Questions[refs[0]].Draft.Values["area"].Text = "original draft"
	if d.Questions[refs[1]].Draft.Values["area"].Text != "" {
		t.Fatal("questions share drafts")
	}
}

func TestTasksIndependentPagingAvailabilityAndUpdate(t *testing.T) {
	d := newTasks()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		ui.Column(c).Fill().Gap(8).Children(func() { d.list(c) })
	}, 700, 1100)
	mustClick(t, tt, "加载更多")
	if d.Limits != [2]int{18, 6} {
		t.Fatalf("paging crossed groups: %v", d.Limits)
	}
	mustClick(t, tt, "历史 · 16 个组织（不计入运行）")
	if !d.History || len(d.visible(1)[0].Inputs) != 2 {
		t.Fatal("history lost original inputs")
	}
	ref := d.Rows[1][0].Inputs[0].Ref
	d.open(ref)
	tt.Frame()
	original := d.Details[ref]
	for _, scene := range []string{"partial", "empty", "loading", "unavailable", "refreshFailed", "complete"} {
		d.Scene = scene
		tt.Frame()
		if (scene == "loading" || scene == "unavailable") && len(d.visible(0)) == 0 {
			t.Fatal("read state discarded retained rows")
		}
		if d.Selected != ref || d.Details[ref].Instruction != original.Instruction || d.Details[ref].Result != original.Result {
			t.Fatal("availability replaced original snapshot")
		}
	}
	if d.Limits != [2]int{18, 6} {
		t.Fatal("scene reset windows")
	}
	d.Source = "原生 agent"
	tt.Frame()
	for _, row := range d.visible(0) {
		if row.Source != "原生 agent" {
			t.Fatal("source filtering")
		}
	}
	d.Status = "已结束"
	tt.Frame()
	if len(d.visible(0)) != 0 || len(d.visible(1)) == 0 {
		t.Fatal("history mixed with running filter")
	}
}

func TestTasksAddedRowIsSearchableAndOwnsItsDetail(t *testing.T) {
	s := New()
	s.Page = taskPage(t)
	d := &s.Tasks
	tt := ui.NewTester(s.View, 1280, 900)
	original := d.Selected
	before := len(d.visible(0))
	mustClick(t, tt, "模拟新增任务")
	if d.Selected != original || d.Open {
		t.Fatal("new input stole the original selection")
	}
	if len(d.visible(0)) != before+1 {
		t.Fatal("new task has no visible input")
	}
	mustClick(t, tt, "查找任务")
	tt.Type("新增任务（不抢选择）")
	rows := d.visible(0)
	if len(rows) != 1 || len(rows[0].Inputs) != 1 {
		t.Fatalf("cannot find the added original input: %+v", rows)
	}
	added := rows[0].Inputs[0].Ref
	if added == original || added.Task != rows[0].ID {
		t.Fatal("new task reused an old identity")
	}
	shot(t, tt, "tasks-added-search")
	mustClick(t, tt, "新增任务（不抢选择） · 进行中")
	if !d.Open || d.Selected != added || d.Reading[added].Ref != added {
		t.Fatal("new input cannot open its own detail")
	}
	if d.Details[added].Source == d.Details[original].Source || d.Details[added].Result != "" || len(d.Intents) != 0 {
		t.Fatal("new task borrowed the old result or executed while opening")
	}
	shot(t, tt, "tasks-added-detail")
}
