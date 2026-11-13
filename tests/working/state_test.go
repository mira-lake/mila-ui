package working_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestWorkingExplicitStatesAndIndependentConnection(t *testing.T) {
	ref := workingcore.MetricsRef{Round: "4", Window: "state"}
	o := workingcore.WorkingBarOptions{Visible: true, AnimateActivity: true, Activity: workingcore.WorkingParticles, Execution: workingcore.ExecutionWorking,
		MetricsOptions: workingcore.MetricsOptions{Slot: ref, Snapshot: workingcore.MetricsSnapshot{Ref: ref, Metrics: []workingcore.Metric{{ID: "total", Label: "总计", Value: "42", Known: true}}}},
	}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)); workingcore.WorkingBar(c, o) }, 640, 160)
	for _, item := range []struct {
		state workingcore.ExecutionState
		label string
	}{{workingcore.ExecutionThinking, "Thinking"}, {workingcore.ExecutionWaiting, "等待回复"}, {workingcore.ExecutionPaused, "已暂停"}, {workingcore.ExecutionReady, "待机"}, {workingcore.ExecutionCompleted, "已完成"}, {workingcore.ExecutionStopped, "已停止"}, {workingcore.ExecutionFailed, "失败"}} {
		o.Execution = item.state
		tt.Frame()
		if !tt.HasText(item.label) {
			t.Fatalf("missing observed state %s", item.label)
		}
		tt.Advance(400 * time.Millisecond)
		if item.state != workingcore.ExecutionThinking && tt.FramePending() {
			t.Fatalf("quiet state %s kept animating", item.label)
		}
		if o.Snapshot.Terminal || o.Snapshot.Ref != ref {
			t.Fatal("presentation manufactured an ending or changed identity")
		}
	}
	o.Snapshot.Terminal, o.Snapshot.Outcome = true, "失败"
	o.Disconnected = true
	tt.Frame()
	if !tt.HasText("连接中断") || !o.Snapshot.Terminal || o.Execution != workingcore.ExecutionFailed {
		t.Fatal("connection interruption replaced the task result")
	}
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("第 4 轮 · 失败") || !tt.HasText("42") {
		t.Fatal("connection interruption lost the last round's result or details")
	}
	tt.Key(0, ui.KeyEscape)
	o.Disconnected = false
	tt.Frame()
	if !tt.HasText("失败") || tt.HasText("连接中断") {
		t.Fatal("reconnection did not restore the authoritative task result")
	}
}

func TestWorkingValuesKeepTheirAnchorsAcrossDigitChanges(t *testing.T) {
	for _, width := range []int{390, 780} {
		ref := workingcore.MetricsRef{Round: "4", Window: "width"}
		metrics := []workingcore.Metric{{ID: "elapsed", Label: "耗时", Value: "9m 59s", Known: true}, {ID: "total", Label: "总计", Value: "9.9k", Unit: "Token", Known: true}, {ID: "speed", Label: "速度", Value: "≈ 9.9", Unit: "Token/s", Known: true}}
		o := workingcore.WorkingBarOptions{Visible: true, AnimateActivity: true, ReduceMotion: true, Execution: workingcore.ExecutionWorking, MetricsOptions: workingcore.MetricsOptions{Slot: ref, Snapshot: workingcore.MetricsSnapshot{Ref: ref, Metrics: metrics}}}
		tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)); workingcore.WorkingBar(c, o) }, width, 80)
		detail, _ := tt.AccessByRole(ui.RoleButton, "详情")
		before := make([]ui.Rect, 0, 3)
		for _, label := range []string{"耗时", "总计", "速度"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatal("missing reading label")
			}
			before = append(before, r)
		}
		metrics[0].Value, metrics[1].Value, metrics[2].Value = "10m 00s", "10.0k", "≈ 10.0"
		tt.Frame()
		for i, label := range []string{"耗时", "总计", "速度"} {
			r, _ := tt.Find(label)
			if r != before[i] {
				t.Fatalf("%s moved at width %d: %v -> %v", label, width, before[i], r)
			}
		}
		after, _ := tt.AccessByRole(ui.RoleButton, "详情")
		if detail.Bounds != after.Bounds || after.Bounds.X < 0 || after.Bounds.X+after.Bounds.W > float32(width) {
			t.Fatal("digit growth displaced the fixed detail action")
		}
	}
}
