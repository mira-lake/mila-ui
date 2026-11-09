package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type contextDemo struct {
	Objects  [2]*mila.ContextCapacityState
	Selected int
	Scenario string
	ReadOpen bool
	Read     mila.ContextRead
	Events   []mila.ContextRead
	Scroll   ui.ScrollState
	Last     string
}

var contextScenarios = []string{"46.4% 原生与估算", "明确零", "未知占用", "未知窗口", "总量无分类", "只统计无正文", "最近请求／部分／旧源", "无阅读能力", "真实超窗"}

func newContextDemo() contextDemo {
	d := contextDemo{Scenario: contextScenarios[0], Last: "尚无阅读意图"}
	for i := range d.Objects {
		v := contextSample(i, d.Scenario)

		d.Objects[i] = mila.NewContextCapacityState(v)
	}
	return d
}
func contextSample(object int, scenario string) mila.ContextSnapshot {
	session := "会话 A"
	if object == 1 {
		session = "会话 B"
	}
	v := mila.ContextSnapshot{
		Ref:   mila.ContextRef{Program: "synthetic", Session: session, Window: "gallery-window", Snapshot: scenario, Source: "synthetic-native"},
		Scope: "合成程序 · " + session, Basis: "最近确认快照", At: "2026-11-10 14:30 +08:00", Body: "正文可读 · 本地固定原文", Percent: "46.4%",
		Used:                 mila.ContextAmount{Known: true, Amount: 185600, Text: "185.6k Token", Quality: "原生"},
		Window:               mila.ContextAmount{Known: true, Amount: 400000, Text: "400k Token"},
		Remaining:            mila.ContextAmount{Known: true, Amount: 214400, Text: "214.4k Token"},
		CategoriesComparable: true, Readable: true, SourceLabel: "原生合成快照",
		Detail: "分类为同快照非重叠估算，与原生占用分别呈现。",
		Categories: []mila.ContextCategory{
			{ID: "messages", Name: "消息与工具返回", Percent: "25%", Value: mila.ContextAmount{Known: true, Amount: 100000, Text: "≈100k", Quality: "估算"}, Readable: true},
			{ID: "tools", Name: "工具定义", Percent: "5%", Value: mila.ContextAmount{Known: true, Amount: 20000, Text: "≈20k", Quality: "估算"}, Readable: true},
			{ID: "instructions", Name: "基础指令与已装入技能", Percent: "2%", Value: mila.ContextAmount{Known: true, Amount: 8000, Text: "≈8k", Quality: "估算"}},
		},
	}
	if object == 1 {
		v.Used.Amount = 80000
		v.Used.Text = "80k Token"
		v.Percent = "20%"
		v.Remaining.Text = "320k Token"
		v.Remaining.Amount = 320000
		v.Categories = nil
	}
	switch scenario {
	case "明确零":
		v.Used.Amount = 0
		v.Used.Text = "0 Token"
		v.Percent = "0%"
		v.Remaining.Amount = 400000
		v.Remaining.Text = "400k Token"
		v.Categories = nil
	case "未知占用":
		v.Used.Known = false
		v.Remaining.Known = false
		v.Percent = ""
		v.Detail = "总量未知；分类估算仍独立可读。"
	case "未知窗口":
		v.Window.Known = false
		v.Remaining.Known = false
		v.Percent = ""
	case "总量无分类":
		v.Categories = nil
	case "只统计无正文":
		v.Body = "原生仅提供统计，无正文"
		v.Readable = false
		for i := range v.Categories {
			v.Categories[i].Readable = false
		}
	case "最近请求／部分／旧源":
		v.Ref.Request = "request-7"
		v.Ref.Source = "synthetic-last-request"
		v.SourceLabel = "合成最近请求记录"
		v.Basis = "最近一次请求"
		v.At = "2026-11-09 09:10 +08:00"
		v.Detail = "部分／旧快照 · 不包含之后未发送的变化。"
		v.Body = "部分正文可读 · 媒体与不透明压缩块未提供正文"
	case "无阅读能力":
		v.Body = "未提供阅读能力；统计独立可用"
	case "真实超窗":
		v.Used.Amount = 440000
		v.Used.Text = "440k Token"
		v.Percent = "110%"
		v.Remaining.Amount = -40000
		v.Remaining.Text = "−40k Token"
		v.Categories = nil
	}
	return v
}
func (s *State) contextCapacity(c *ui.Context) {
	d := &s.ContextCapacity
	ui.Text(c, "上下文容量与分类").FontSize(mila.FontTitle).FontWeight(600)
	text(c, "打开容量摘要，按需展开分类或直接查看原快照。", mila.FontBody, c.Theme().TextMuted)
	section(c, "当前上下文", "合成数据 · 分类按最大窗口占比，未凑齐原生总量。", func() {
		state := d.Objects[d.Selected]
		var read func(mila.ContextRead)
		if d.Scenario != "只统计无正文" && d.Scenario != "无阅读能力" {
			read = func(intent mila.ContextRead) {
				d.Read = intent
				d.Events = append(d.Events, intent)
				d.ReadOpen = true
				d.Last = "阅读意图：" + intent.Ref.Session + " · " + intent.Ref.Snapshot + " · " + intent.Category
			}
		}
		// Snapshot colors are caller data, keyed to the shared semantic palette.
		c.Key(d.Selected)
		mila.ContextCapacity(c, state, read)
	})
	section(c, "合成条件测试区", "这里的切换不读取真实上下文；两个对象各自保留分类展开。", func() {
		mila.ActionGroup(c).Children(func() {
			for i, label := range []string{"会话 A", "会话 B"} {
				action(c, label, label, mila.ButtonStyle{}, func() { d.Objects[d.Selected].Close(); d.Selected = i })
			}
		})

		ui.Select(c, &d.Scenario, contextScenarios).Label("上下文合成条件").FillWidth().OnChange(func() {
			for i, state := range d.Objects {
				v := contextSample(i, d.Scenario)

				state.Update(state.Snapshot().Ref, v)
			}
		})
		action(c, "context-update", "更新同一快照数值", mila.ButtonStyle{}, func() {
			state := d.Objects[d.Selected]
			v := state.Snapshot()
			v.Used.Text = "185,600 Token"
			state.Update(v.Ref, v)
		})
		action(c, "old-context-intent", "核对上次阅读归属", mila.ButtonStyle{}, func() {
			if d.Read.Ref != d.Objects[d.Selected].Snapshot().Ref {
				d.Last = "拒绝把旧阅读意图投给当前对象"
			} else {
				d.Last = "仍属于原快照；不重新执行阅读"
			}
		})
		text(c, d.Last, mila.FontCaption, c.Theme().TextMuted)
	})
	c.Key("context-intent-surface")
	mila.Surface(c, &d.ReadOpen, mila.SurfaceOptions{Label: "上下文阅读意图接缝"}, func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "原快照阅读接缝", Close: func() { d.ReadOpen = false }})
	}, func() {
		ui.Text(c, "仅验证原快照／分类定位，不是完整阅读器").FontWeight(600)
		ui.Text(c, d.Read.Ref.Session+" · "+d.Read.Ref.Snapshot+" · "+d.Read.Ref.Source).Selectable()
		category := d.Read.Category
		if category == "" {
			category = "全部内容"
		}
		ui.Text(c, "定位："+category).Selectable()
		ui.Text(c, "合成固定原文：请保留实际输入顺序；工具定义和工具返回分别归类。此内容不会发送，也不会压缩会话。").Selectable()
	}, nil, &d.Scroll)
}
