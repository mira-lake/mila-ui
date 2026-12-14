package working_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingExplicitStatesAndIndependentConnection(t *testing.T) {
	ref := working.MetricsRef{Round: "4", Window: "state"}
	d := working.BarData{
		Visible: true, AnimateActivity: true, Execution: working.ExecutionWorking,
		Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "总计", Value: "42", Known: true}}},
	}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.WorkingBar(data.Get, working.BarOptions{Activity: working.ActivityParticles})
	}, 640, 160)
	for _, item := range []struct {
		state working.ExecutionState
		label string
	}{{working.ExecutionThinking, "Thinking"}, {working.ExecutionWaiting, "等待回复"}, {working.ExecutionPaused, "已暂停"}, {working.ExecutionReady, "待机"}, {working.ExecutionCompleted, "已完成"}, {working.ExecutionStopped, "已停止"}, {working.ExecutionFailed, "失败"}} {
		d.Execution = item.state
		data.Set(d)
		tt.Frame()
		if !tt.HasText(item.label) {
			t.Fatalf("missing observed state %s", item.label)
		}
		tt.Advance(400*time.Millisecond - refresh)
		if item.state != working.ExecutionThinking && pending(tt) {
			t.Fatalf("quiet state %s kept animating", item.label)
		}
		if d.Snapshot.Terminal || d.Snapshot.Ref != ref {
			t.Fatal("presentation manufactured an ending or changed identity")
		}
	}
	d.Snapshot.Terminal, d.Snapshot.Outcome = true, "失败"
	d.Disconnected = true
	data.Set(d)
	tt.Frame()
	if !tt.HasText("连接中断") || !d.Snapshot.Terminal || d.Execution != working.ExecutionFailed {
		t.Fatal("connection interruption replaced the task result")
	}
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("第 4 轮 · 失败") || !tt.HasText("42") {
		t.Fatal("connection interruption lost the last round's result or details")
	}
	tt.Key(0, ui.KeyEscape)
	d.Disconnected = false
	data.Set(d)
	tt.Frame()
	if !tt.HasText("失败") || tt.HasText("连接中断") {
		t.Fatal("reconnection did not restore the authoritative task result")
	}
}

func TestWorkingValuesKeepTheirAnchorsAcrossDigitChanges(t *testing.T) {
	for _, width := range []int{390, 780} {
		ref := working.MetricsRef{Round: "4", Window: "width"}
		metrics := []working.Metric{{ID: "elapsed", Label: "耗时", Value: "9m 59s", Known: true}, {ID: "total", Label: "总计", Value: "9.9k", Unit: "Token", Known: true}, {ID: "speed", Label: "速度", Value: "≈ 9.9", Unit: "Token/s", Known: true}}
		d := working.BarData{Visible: true, AnimateActivity: true, Execution: working.ExecutionWorking, Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: metrics}}
		data := ui.NewSignalFunc(d, nil)
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			working.WorkingBar(data.Get, working.BarOptions{})
		}, width, 80, testkit.WithReduceMotion(true))
		detail, _ := tt.AccessByRole(ui.RoleButton, "详情")
		expected := []string{"耗时", "总计", "速度"}
		if width < 520 {
			// Narrower widths hide trailing groups whole while keeping leading groups anchored.
			expected = []string{"耗时"}
		}
		before := make([]ui.Rect, 0, len(expected))
		for _, label := range expected {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing reading label %s at width %d", label, width)
			}
			before = append(before, r)
		}
		metrics[0].Value, metrics[1].Value, metrics[2].Value = "10m 00s", "10.0k", "≈ 10"
		data.Set(d)
		tt.Frame()
		for i, label := range expected {
			r, ok := tt.Find(label)
			if !ok || r != before[i] {
				t.Fatalf("%s moved at width %d: %v -> %v (ok=%v)", label, width, before[i], r, ok)
			}
		}
		after, _ := tt.AccessByRole(ui.RoleButton, "详情")
		if detail.Bounds != after.Bounds || after.Bounds.X < 0 || after.Bounds.X+after.Bounds.W > float32(width) {
			t.Fatal("digit growth displaced the fixed detail action")
		}
	}
}

func TestWorkingBarsKeepCallerKeysAcrossRemount(t *testing.T) {
	visible := true
	observe := func() working.BarData {
		return working.BarData{Visible: visible, Status: "First task", Execution: working.ExecutionReady}
	}
	data := ui.NewSignalFunc(observe(), nil)
	tt := newWindow(t, func() {
		working.WorkingBar(data.Get, working.BarOptions{}).Key("first")

		working.WorkingBar(barData(working.BarData{Visible: true, Status: "Second task", Execution: working.ExecutionReady}), working.BarOptions{}).Key("second")
	}, 320, 100)
	if !tt.HasText("First task") || !tt.HasText("Second task") {
		t.Fatal("caller-keyed status bars did not mount independently")
	}
	visible = false
	data.Set(observe())
	tt.Frame()
	tt.Advance(time.Second - refresh)
	if tt.HasText("First task") || !tt.HasText("Second task") || pending(tt) {
		t.Fatal("hidden slot retained content or disturbed the idle sibling")
	}
	visible = true
	data.Set(observe())
	tt.Frame()
	if !tt.HasText("First task") || !tt.HasText("Second task") || pending(tt) {
		t.Fatal("remounted slot did not display its own idle status")
	}
}

func TestWorkingDetailsCloseWhenReadingsAreRemoved(t *testing.T) {
	ref := working.MetricsRef{Round: "4"}
	readings := []working.Metric{{ID: "total", Label: "Total", Value: "42", Known: true}}
	d := working.BarData{Visible: true, Execution: working.ExecutionReady,
		Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: readings},
	}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() { working.WorkingBar(data.Get, working.BarOptions{}) }, 400, 300)
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("第 4 轮") {
		t.Fatal("detail did not open")
	}
	d.Snapshot.Metrics = nil
	data.Set(d)
	tt.Frame()
	if tt.HasText("详情") || tt.HasText("第 4 轮") || !tt.HasText("待机") {
		t.Fatal("status-only observation retained a detail target or lost its status")
	}
	d.Snapshot.Metrics = readings
	data.Set(d)
	tt.Frame()
	if !tt.HasText("详情") || tt.HasText("第 4 轮") {
		t.Fatal("restoring readings reopened a dismissed detail")
	}
}
