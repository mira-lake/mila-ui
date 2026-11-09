package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type goalsDemo struct {
	Scenario string
	State    *mila.GoalState
	Snapshot mila.GoalSnapshot
	Open     bool
	Scroll   ui.ScrollState
	Intent   mila.GoalIntent
}

func newGoalsDemo() goalsDemo {
	ref := mila.GoalRef{Program: "Codex", Session: "sample-a", Goal: "goal-1", Window: "gallery", Source: "synthetic", Version: "1"}
	return goalsDemo{State: mila.NewGoalState(ref, mila.GoalDraft{Body: "完善首页的阅读与操作，核对桌面和窄屏的使用体验。", TokenLimit: "50000"}), Snapshot: mila.GoalSnapshot{Ref: ref, Phase: mila.GoalActive, Body: "完善首页的阅读与操作，核对桌面和窄屏的使用体验。", Status: "自动续跑已开启", EditImpact: "更换正文将重置原生用量；只修改上限不会重置。", Used: mila.ValueOptions{Label: "已用 Token", Value: "18,200", Known: true}, Limit: mila.ValueOptions{Label: "任务用量上限", Value: "50,000", Known: true}, Elapsed: mila.ValueOptions{Label: "累计执行", Value: "12 分 44 秒", Known: true}, Actions: []mila.GoalAction{{ID: "pause", Label: "暂停续跑"}, {ID: "stop-round", Label: "停止当前轮"}, {ID: "cancel", Label: "取消目标及续跑"}}}}
}
func (d *goalsDemo) View(c *ui.Context) {
	if d.Scenario == "" {
		d.Scenario = "active"
	}
	ui.Select(c, &d.Scenario, []string{"active", "pausedRunning", "paused", "blocked", "complete", "unlimited", "usageLimited", "budgetLimited", "empty", "unread", "disabled", "pending", "unknown"}).Label("目标合成状态").OnChange(func() { d.samplePhase() })
	ui.Text(c, "持续目标").FontSize(mila.FontSection).FontWeight(600)
	mila.ActionGroup(c).Children(func() {
		action(c, "goals-open", "目标详情", mila.ButtonStyle{}, func() { d.Open = true })
		action(c, "goals-edit", "创建 / 编辑稿", mila.ButtonStyle{}, func() { d.State.Editing = true; d.Open = true })
	})
	mila.GoalNotice(c, d.Snapshot, func(mila.GoalRef) { d.Open = true })
	mila.Surface(c, &d.Open, mila.SurfaceOptions{Label: "持续目标"}, func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "持续目标", Close: func() { d.Open = false }})
	}, func() {
		snap := d.Snapshot
		if d.State.Editing {
			snap.Actions = []mila.GoalAction{{ID: "save", Label: "应用修改"}}
		}
		mila.GoalDetails(c, d.State, snap, func(i mila.GoalIntent) {
			if i.Action == "edit" || i.Action == "create" {
				d.State.Resolve(i, false, "")
				d.State.Editing = true
			} else {
				d.Intent = i
			}
		}, func(i mila.GoalIntent) { d.Intent = i })
		if d.Intent.Request != 0 {
			mila.ActionGroup(c).Children(func() {
				action(c, "goals-unknown", "合成：结果未知", mila.ButtonStyle{Size: mila.Small}, func() { d.State.Resolve(d.Intent, true, "") })
				action(c, "goals-fail", "合成：明确未发送", mila.ButtonStyle{Size: mila.Small}, func() { d.State.Resolve(d.Intent, false, "明确未发送，编辑稿保留") })
				action(c, "goals-ok", "合成：确认", mila.ButtonStyle{Size: mila.Small}, func() { d.State.Resolve(d.Intent, false, "") })
			})
		}
	}, nil, &d.Scroll)
}

// samplePhase changes only explicit synthetic host facts, never real execution.
func (d *goalsDemo) samplePhase() {
	d.Snapshot = newGoalsDemo().Snapshot
	p := mila.GoalPhase(d.Scenario)
	d.Snapshot.Phase = p
	d.Snapshot.Status = map[mila.GoalPhase]string{mila.GoalActive: "自动续跑已开启", mila.GoalPausedRunning: "自动续跑已暂停；当前轮仍在执行，结束后不再自动续跑", mila.GoalPaused: "人工暂停，等待你继续目标", mila.GoalBlocked: "目标遇到阻碍，请查看最近回复并补充信息", mila.GoalComplete: "目标已完成", mila.GoalUnlimited: "不设上限", mila.GoalUsageLimited: "订阅额度不足", mila.GoalBudgetLimited: "任务用量已到上限", mila.GoalEmpty: "还没有持续目标", mila.GoalUnread: "尚未读取目标", mila.GoalDisabled: "当前程序未开放目标功能", mila.GoalPending: "已请求暂停，等待确认", mila.GoalUnknown: "暂停结果未知"}[p]
	d.Snapshot.Notice = ""
	d.Snapshot.Operation = mila.GoalIntent{}
	d.Snapshot.Used.Value = "18,200"
	d.Snapshot.Limit.Value = "50,000"
	d.Snapshot.Actions = []mila.GoalAction{{ID: "edit", Label: "修改目标"}, {ID: "cancel", Label: "取消续跑"}, {ID: "stop-round", Label: "停止当前轮"}}
	switch p {
	case mila.GoalActive, mila.GoalUnlimited:
		d.Snapshot.Actions = append(d.Snapshot.Actions, mila.GoalAction{ID: "pause", Label: "暂停续跑"})
	case mila.GoalPaused, mila.GoalPausedRunning:
		d.Snapshot.Actions = append(d.Snapshot.Actions, mila.GoalAction{ID: "resume", Label: "恢复同一目标"})
	case mila.GoalComplete:
		d.Snapshot.Actions = []mila.GoalAction{{ID: "clear", Label: "清除已完成"}}
	case mila.GoalUsageLimited:
		d.Snapshot.Actions = append(d.Snapshot.Actions, mila.GoalAction{ID: "usage", Label: "查看额度"})
	case mila.GoalUnread:
		d.Snapshot.Actions = []mila.GoalAction{{ID: "read", Label: "读取目标"}}
	case mila.GoalEmpty:
		d.Snapshot.Actions = []mila.GoalAction{{ID: "create", Label: "设定目标"}}
	case mila.GoalPending, mila.GoalUnknown:
		d.Snapshot.Operation = mila.GoalIntent{Ref: d.State.Ref, Request: 99, Action: "pause"}
	}
	if p == mila.GoalUnlimited {
		d.Snapshot.Limit.Value = "不设上限"
	}
	if p == mila.GoalBudgetLimited {
		d.Snapshot.Used.Value = "50,380"
	}
	if p == mila.GoalPaused || p == mila.GoalPausedRunning || p == mila.GoalBlocked || p == mila.GoalUsageLimited || p == mila.GoalBudgetLimited || p == mila.GoalPending || p == mila.GoalUnknown {
		d.Snapshot.Notice = d.Snapshot.Status
	}
	if p == mila.GoalEmpty || p == mila.GoalUnread || p == mila.GoalDisabled {
		d.Snapshot.Body = ""
		d.Snapshot.Used = mila.ValueOptions{}
		d.Snapshot.Limit = mila.ValueOptions{}
		d.Snapshot.Elapsed = mila.ValueOptions{}
	}
}
