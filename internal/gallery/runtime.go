package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type runtimeDemo struct {
	State   mila.RuntimeState
	Intents []mila.RuntimeIntent
}

func newRuntimeDemo() runtimeDemo {
	d := runtimeDemo{State: mila.RuntimeState{Ref: mila.RuntimeRef{Program: "synthetic", Window: "gallery", Source: "runtime", Version: "1"}}}
	d.sample(false)
	return d
}
func (d *runtimeDemo) sample(failed bool) {
	r := d.State.Begin("synthetic-sample")
	if failed {
		d.State.Apply(r, nil, "", "合成读取失败")
		return
	}
	d.State.Apply(r, []mila.RuntimeResource{
		{ID: "shared", Title: "共享核心", Purpose: "原生会话共用运行资源", StartedBy: "合成宿主", Users: "会话甲、会话乙", SharedScope: "同程序两会话，仅列一次", Process: "synthetic-process-1", CPU: 3.4, CPUKnown: true, CanEnd: true, Tasks: []mila.RuntimeTask{{Ref: mila.TaskRef{Task: "task-a", Input: "dispatch-a", Window: "gallery"}, Session: "session-a", Title: "核对任务归属", Status: "运行中"}}},
		{ID: "unmapped", Title: "计量未映射的任务", Purpose: "缺进程映射仍保任务归属", Tasks: []mila.RuntimeTask{{Ref: mila.TaskRef{Task: "task-b", Input: "dispatch-b", Window: "gallery"}, Session: "session-b", Title: "核对窄屏阅读", Status: "等待答复"}}},
		{ID: "worker", Title: "独立执行资源", Purpose: "仅服务当前输入", StartedBy: "会话乙", Users: "任务乙", SharedScope: "不共享", PSSBytes: 42 * 1024 * 1024, PSSKnown: true, CPU: 0, CPUKnown: true, Process: "synthetic-process-2", CanEnd: true},
	}, "合成采样 01:00:00", "")
}
func (d *runtimeDemo) View(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		mila.QueryBar(c, func() {
			action(c, "fail", "模拟采样失败", mila.ButtonStyle{}, func() { d.sample(true) })
			action(c, "empty", "模拟成功空表", mila.ButtonStyle{}, func() { r := d.State.Begin("empty"); d.State.Apply(r, nil, "合成采样 01:01:00", "") })
		})
		mila.RuntimeOverview(c, &d.State, mila.RuntimeOptions{Refresh: func() { d.sample(false) }, Intent: func(v mila.RuntimeIntent) { d.Intents = append(d.Intents, v) }}).Grow(1).MinHeight(0)
	})
}
