package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type sessionStatisticsDemo struct {
	HistoryPage int
	Current     int
	States      [2][2]*mila.SessionStatisticsState
	Snapshots   [2][2]mila.SessionStatisticsSnapshot
	Scope       int
	Mode        int
	NilSettings bool
	Intent      string
}

func newSessionStatistics() sessionStatisticsDemo {
	d := sessionStatisticsDemo{}
	for i := range 2 {
		for scope := range 2 {
			ref := mila.SessionStatisticsRef{Session: []string{"sample-a", "sample-b"}[i], Window: "gallery-window", Scope: []string{"main", "child"}[scope], Source: "synthetic-aggregate"}
			d.States[i][scope] = mila.NewSessionStatisticsState(ref)
			d.Snapshots[i][scope] = sessionStatisticsFixture(ref, i, scope)
		}
	}
	return d
}
func sessionStatisticsFixture(ref mila.SessionStatisticsRef, session, scope int) mila.SessionStatisticsSnapshot {
	s := mila.SessionStatisticsSnapshot{Ref: ref, Coverage: []string{"主会话 · 不含子会话与辅助任务", "子会话 · 独立范围，不并入主会话"}[scope], Source: "本地合成汇总 · 非真实账本", Observed: "2026-11-10T09:00:00+08:00"}
	labels := []string{"累计轮次", "累计Token", "总输入", "总输出", "缓存命中率", "缓存读取", "推理", "缓存写入", "请求次数", "费用"}
	values := []string{"12", "128000", "100000", "28000", "72%", "72000", "8000", "0", "19", "USD 0.42"}
	for n, id := range []string{"round", "total", "input", "output", "hit", "read", "reasoning", "write", "requests", "cost"} {
		m := mila.Metric{ID: id, Label: labels[n], Known: session == 0, Value: values[n], Missing: "未知", Source: "合成汇总提供方", Observed: s.Observed}
		if scope == 1 {
			m.Value = "0"
			if id == "hit" {
				m.Known = false
				m.Missing = "未提供 · 输入为0"
			}
			s.Quality = "部分覆盖 · 末次快照"
		}
		if id == "cost" {
			m.Quality = "估算"
			m.Detail = "合成价格快照 · 仅覆盖有价请求；非账单"
		}
		if id == "reasoning" {
			m.Detail = "输出子集，不额外加总"
		}
		if id == "read" {
			m.Detail = "总输入子集；命中率由汇总源提供"
		}
		s.Metrics = append(s.Metrics, m)
	}
	return s
}
func (s *State) sessionStatistics(c *ui.Context) {
	d := &s.SessionStatistics
	ui.Text(c, "会话累计").FontSize(mila.FontSection).FontWeight(600)
	ui.Text(c, "本地合成汇总，独立于Working、模型预选及可见历史页。").FontSize(mila.FontCaption)
	mila.ActionGroup(c).Children(func() {
		action(c, "stats-session", "切换会话甲 / 乙", mila.ButtonStyle{}, func() { d.Current = 1 - d.Current })
		action(c, "stats-scope", "主 / 子会话范围", mila.ButtonStyle{}, func() { d.Scope = 1 - d.Scope })
		action(c, "stats-mode", "默认 / 全十项 / 全关", mila.ButtonStyle{}, func() { d.Mode = (d.Mode + 1) % 3 })
		action(c, "stats-update", "注入该范围汇总", mila.ButtonStyle{}, func() {
			snapshot := &d.Snapshots[d.Current][d.Scope]
			snapshot.Metrics[1].Known = true
			snapshot.Metrics[1].Value = "129000"
			snapshot.Observed = "2026-11-10T09:01:00+08:00"
		})
		action(c, "stats-history", "切换可见历史页", mila.ButtonStyle{}, func() { d.HistoryPage++ })
		ui.Checkbox(c, &d.NilSettings, "无设置能力")
	})
	ui.Text(c, fmt.Sprintf("可见历史页 %d · 会话%s · %s", d.HistoryPage, []string{"甲", "乙"}[d.Current], []string{"主范围", "子范围"}[d.Scope])).FontWeight(600)
	var ids []string
	if d.Mode == 1 {
		ids = []string{"round", "total", "input", "output", "hit", "read", "reasoning", "write", "requests", "cost"}
	}
	if d.Mode == 2 {
		ids = []string{}
	}
	var settings func(mila.SessionStatisticsRef, string)
	if !d.NilSettings {
		settings = func(ref mila.SessionStatisticsRef, location string) {
			d.Intent = "显示项目意图 · " + ref.Session + " · " + ref.Scope + " · " + location
		}
	}
	st := d.States[d.Current][d.Scope]
	mila.SessionStatistics(c, mila.SessionStatisticsOptions{Slot: st.Ref, Snapshot: d.Snapshots[d.Current][d.Scope], State: st, IDs: ids, Settings: settings})
	if d.Intent != "" {
		ui.Text(c, d.Intent).FontSize(mila.FontCaption).Selectable()
	}
}
