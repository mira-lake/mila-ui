package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsAboutDemo struct {
	Appearance *mila.Appearance
	Host       settingsGeneralHost
	Model      mila.AboutSettingsState
	Runtime    mila.RuntimeState
	Last       mila.DetectionIntent
}

func newSettingsAboutDemo() *settingsAboutDemo {
	d := &settingsAboutDemo{}
	d.Model.Ref = mila.PreferenceRef{Target: "about", Window: "g12-window", Source: "synthetic", Scope: "current-program"}
	d.Model.Draft = mila.DetectionDraft{Agent: "synthetic-agent", Environment: "synthetic-node", Model: "示例模型（未调用）", Thinking: "宿主提供的实际档位", Permission: "只读", Scope: "一级 · 基本聊天与施工；二级 · 未验/暂缓项逐项说明"}
	d.Model.Progress = "未开始 · 历史通过不作为本次证据"
	d.Model.Facts = []mila.AboutFact{{ID: "web", Label: "网页版本", Value: "合成 build-demo", Source: "合成网页元数据"}, {ID: "center", Label: "中心版本", Value: "合成 center-demo", Source: "合成中心快照"}, {ID: "node", Label: "节点版本 / 连接", Value: "未知 · 离线", Source: "合成旧观察；不是当前验证"}, {ID: "program", Label: "程序诊断", Value: "未检查", Source: "开页不运行程序"}}
	d.Model.Paths = []mila.AboutFact{{ID: "data", Label: "数据", Value: "/synthetic/data", Source: "合成位置"}, {ID: "log", Label: "日志", Value: "/synthetic/log/workbench.log", Source: "合成位置；未读取系统日志"}}
	d.Model.Reports = []mila.DetectionReport{{ID: "historical", At: "旧合成报告", Source: "合成旧版本 · 原节点", Scope: "一级基本聊天", Status: "部分完成；非本次结果", Body: "旧原文报告\n此处仅为阅读演示，不导为新验证。", Items: []mila.DetectionItem{{ID: "chat", Name: "基本聊天", State: "旧版通过", Evidence: "旧合成证据"}, {ID: "second", Name: "二级能力", State: "未验", Reason: "明确暂缓"}, {ID: "disabled", Name: "未接入程序", State: "禁用", Reason: "无宿主执行能力"}}}}
	d.Model.Licenses = []mila.AboutLicense{{ID: "synthetic-notice", Title: "合成第三方许可示例", Source: "合成只读示例 · 非真实依赖声明", Text: "合成许可文本占位，仅用于关于页只读展示演示。\n"}}
	d.Runtime = mila.RuntimeState{Ref: mila.RuntimeRef{Program: "synthetic", Window: "g12-window", Source: "synthetic", Version: "1"}, Loaded: true, SampledAt: "合成旧采样", Rows: []mila.RuntimeResource{{ID: "ui", Title: "合成UI资源", Process: "synthetic-1", Purpose: "只读演示", PSSKnown: true, PSSBytes: 1048576, CPUKnown: false}}}
	return d
}
func (d *settingsAboutDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsAboutDemo) content(c *ui.Context) {

	choice := func(label, id string, set func(string)) mila.PreparationChoiceOptions {
		return mila.PreparationChoiceOptions{Field: mila.FieldOptions{Label: label, Stacked: d.Host.options(c).Width < 640}, Current: mila.SearchOption{ID: id, Label: id}, Candidates: []mila.SearchOption{{ID: id, Label: id}}, Select: set, Search: mila.SearchOptions{Appearance: d.Appearance, Label: label}}
	}
	o := mila.AboutSettingsOptions{Appearance: d.Appearance, PreferencePageOptions: d.Host.options(c), Permissions: []string{"只读", "宿主提供的受限权限"}, Agent: choice("Agent", d.Model.Draft.Agent, func(id string) { d.Model.Draft.Agent = id }), Environment: choice("执行环境", d.Model.Draft.Environment, func(id string) { d.Model.Draft.Environment = id }), Start: func(x mila.DetectionIntent) { d.Last = x }, Cancel: func(x mila.DetectionIntent) { d.Host.LastAction = "取消原检测请求；等待收尾回执" }, Check: func(x mila.DetectionIntent) { d.Host.LastAction = "核对原检测号" }, More: func(x mila.DetectionIntent) { d.Host.LastAction = "查看原操作" }, ReadReport: func(id string) { d.Host.LastAction = "重读原报告 " + id }, ReadLog: func(id string) { d.Host.LastAction = "读日志意图 " + id }, HelpURL: "https://example.invalid/help", OpenHelp: func(url string) { d.Host.LastAction = "帮助URL意图（未打开）" }, Runtime: func(c *ui.Context) { mila.RuntimeOverview(c, &d.Runtime, mila.RuntimeOptions{}) }}
	mila.AboutSettings(c, &d.Model, o)
	d.Host.test(c, func() {
		mila.ActionGroup(c).Children(func() {
			action(c, "detection-progress", "合成逐项进度", mila.ButtonStyle{}, func() {
				d.Model.Receive(d.Last.Token, mila.Saving, "原范围第1项运行中；未验项目仍未验", nil)
			})
			action(c, "detection-unknown", "合成检测未知", mila.ButtonStyle{}, func() { d.Model.Receive(d.Last.Token, mila.SaveUnknown, "回包缺失；核对原号", nil) })
			action(c, "detection-cancelled", "合成取消完成", mila.ButtonStyle{}, func() {
				d.Model.Receive(d.Last.Token, mila.Confirmed, "已取消并收尾（合成）；未验不是通过", &mila.DetectionReport{ID: "cancelled", At: "本次合成时点", Source: "原窗口原请求", Scope: d.Last.Draft.Scope, Status: "取消完成", Items: []mila.DetectionItem{{ID: "one", Name: "基本聊天", State: "未验", Reason: "取消，未调用模型"}}, Body: "合成取消与资源收尾报告；没有真实检测执行。"})
			})
		})
		d.Host.receipts(c)
	})
}
