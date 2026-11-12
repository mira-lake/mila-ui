package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type workingMetricsDemo struct {
	Reduced                                  bool
	Current                                  int
	Stopped, Disconnected, All, Off, Updated bool
	Next                                     string
	Scroll                                   [2]ui.ScrollState
	Last                                     string
}

func metricsFixture(round string, terminal bool) mila.MetricsSnapshot {
	s := mila.MetricsSnapshot{Ref: mila.MetricsRef{Session: "sample-session", Thread: "sample-thread", Round: round, Window: "gallery-window"}, Terminal: terminal, Outcome: "轮尾结算", Source: "合成原生快照", Observed: "2026-11-09T12:00:00Z", Coverage: "本轮可见请求 · 部分计时", RequestCount: "9（有效计时7，缺测2）", SpeedBasis: "同范围输出 6,200 Token ÷ 有效请求区间 146.919 秒；有效7，缺测2；已排除工具等待39.281秒。≈ 区间估算，非纯解码，非Fast倍数。"}
	for _, x := range []struct{ id, label, value, compact, unit string }{
		{"round", "轮次", round, "", ""}, {"model", "模型", "Synthetic Sol Original", "Sol", ""}, {"thinking", "思考", "high", "", ""}, {"elapsed", "耗时", "186.200 秒", "3分6秒", ""}, {"total", "总计", "92,600", "92.6k", "Token"}, {"speed", "输出速度", "≈ 42.200", "≈ 42.2", "Token/秒"}, {"hit", "缓存命中", "85.7638888889", "85.8", "%"}, {"first", "首Token等待", "0.000", "", "秒"}, {"input", "总输入", "86,400", "86.4k", "Token"}, {"read", "缓存读", "74,100", "74.1k", "Token"}, {"write", "缓存写", "0", "", "Token"}, {"output", "输出", "6,200", "6.2k", "Token"}, {"reasoning", "推理", "2,400", "2.4k", "Token"},
	} {
		s.Metrics = append(s.Metrics, mila.Metric{ID: x.id, Label: x.label, Value: x.value, Compact: x.compact, Unit: x.unit, Known: true, Source: s.Source, Observed: s.Observed, Coverage: "原轮 " + round})
	}
	s.Metrics[5].Quality = "估算 · 部分"
	s.Metrics[10].Known = false
	s.Metrics[10].Missing = "未提供"
	s.Metrics[12].Detail = "输出子集，不重复相加"
	if !terminal {
		s.Outcome = "工作中"
		s.Metrics[6].Known = false
		s.Metrics[6].Missing = "轮末才返回"
	}
	return s
}
func (s *State) workingMetrics(c *ui.Context) {
	d := &s.WorkingMetrics
	ui.Text(c, "Working与原轮结算").FontSize(mila.FontTitle).FontWeight(600)
	mila.QueryBar(c, func() {
		action(c, "metrics-target", "切换当前轮", mila.ButtonStyle{Size: mila.Small}, func() { d.Current = 1 - d.Current })
		action(c, "metrics-update", "999 → 1000", mila.ButtonStyle{Size: mila.Small}, func() { d.Updated = !d.Updated })
		action(c, "metrics-next", "下一次模型预选", mila.ButtonStyle{Size: mila.Small}, func() { d.Next = "Synthetic Next" })
	})
	mila.QueryBar(c, func() {
		ui.Checkbox(c, &d.Stopped, "停止Working")
		ui.Checkbox(c, &d.Disconnected, "断线末次")
		ui.Checkbox(c, &d.All, "显示13项")
		ui.Checkbox(c, &d.Off, "全部关闭")
		ui.Checkbox(c, &d.Reduced, "减少动画")
	})
	var ids []string
	if d.All {
		for _, m := range metricsFixture("4", true).Metrics {
			ids = append(ids, m.ID)
		}
	}
	if d.Off {
		ids = []string{}
	}
	settings := func(ref mila.MetricsRef, location string) {
		d.Last = "显示项目意图 · 原轮 " + ref.Round + " · " + location
	}
	current := metricsFixture("4", false)
	if d.Current == 1 {
		current = metricsFixture("5", false)
		for i := range current.Metrics {
			current.Metrics[i].Known = false
			current.Metrics[i].Missing = "未知"
			current.Metrics[i].Quality = ""
		}
	}
	if d.Current == 0 {
		current.Metrics[4].Value = "999"
		current.Metrics[4].Compact = "999"
		if d.Updated {
			current.Metrics[4].Value = "1000"
			current.Metrics[4].Compact = "1000"
		}
	}
	status := "Working"
	if d.Disconnected {
		status = "断线 · 末次"
		for i := range current.Metrics {
			current.Metrics[i].Quality = "末次"
		}
	}
	ui.Text(c, "当前轮 "+current.Ref.Round+" · 下次预选 "+d.Next).FontSize(mila.FontCaption)
	c.Key("current-working")
	mila.WorkingBar(c, mila.WorkingBarOptions{MetricsOptions: mila.MetricsOptions{Snapshot: current, Slot: current.Ref, IDs: ids, Scroll: &d.Scroll[d.Current], Settings: settings}, Visible: !d.Stopped, Status: status, AnimateActivity: !d.Stopped && !d.Disconnected, ReduceMotion: d.Reduced})
	mila.ActionGroup(c).Children(func() {
		for _, label := range []string{"步骤", "目标", "侧聊"} {
			action(c, "metrics-host-"+label, label, mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet}, func() { d.Last = "调用方入口 · " + label })
		}
	})
	ui.Text(c, "原轮 4 · 已收录的回复").FontWeight(600)
	original := metricsFixture("4", true)
	c.Key("round-4-footer")
	mila.RoundMetrics(c, mila.MetricsOptions{Snapshot: original, Slot: original.Ref, IDs: ids, Settings: settings, Actions: func() {
		action(c, "metrics-copy", "复制", mila.ButtonStyle{Size: mila.Small, Variant: mila.Quiet}, func() { d.Last = "原轮4复制意图" })
	}})
	ui.Text(c, "原轮 5 · 中间回复／待审计划").FontWeight(600)
	later := metricsFixture("5", d.Stopped)
	later.Outcome = "中断 · 部分"
	for i := range later.Metrics {
		later.Metrics[i].Quality = "部分"
	}
	c.Key("round-5-footer")
	mila.RoundMetrics(c, mila.MetricsOptions{Snapshot: later, Slot: later.Ref, IDs: ids, Settings: settings})
	ui.Text(c, fmt.Sprintf("%s\n合成事件；详情始终使用原轮快照。原生确认中断后才显示第二条footer。", d.Last)).FontSize(mila.FontCaption).Role(ui.RoleStatus)
}
