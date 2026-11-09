package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type sidechatDemo struct {
	States  [2]*mila.SidechatState
	Current int
	Sent    mila.SidechatSend
	Closed  bool
	Invalid bool
}

func newSidechatDemo() sidechatDemo {
	d := sidechatDemo{}
	for i := range 2 {
		d.States[i] = mila.NewSidechatState(mila.SidechatRef{Program: []string{"Codex", "Kimi"}[i], Session: "main-a", Sidechat: []string{"side-a", "side-b"}[i], Window: "gallery", Source: "synthetic", Version: "1"})
	}
	return d
}
func (d *sidechatDemo) View(c *ui.Context) {
	mila.ActionGroup(c).Children(func() {
		action(c, "side-switch", "普通 / Kimi", mila.ButtonStyle{Size: mila.Small}, func() { d.Current = 1 - d.Current; d.Closed = false })
		action(c, "side-reopen", "打开侧聊", mila.ButtonStyle{Size: mila.Small}, func() { d.Closed = false })
		action(c, "side-invalid", "合成：上下文失效", mila.ButtonStyle{Size: mila.Small}, func() { d.Invalid = true })
		if d.Sent.Request != 0 {
			action(c, "side-failed", "合成：明确失败回填", mila.ButtonStyle{Size: mila.Small}, func() {
				for _, s := range d.States {
					if s.Ref == d.Sent.Ref {
						s.Resolve(d.Sent, false, "明确未发送")
					}
				}
			})
		}
	})
	if d.Closed {
		return
	}
	s := d.States[d.Current]
	lifecycle := "可继续 · 已存记录"
	if d.Invalid {
		lifecycle = "原生上下文已失效；保留旧文及未确认输入，请新开侧聊"
	}
	panel := ui.Column(c).FillWidth()
	if s.Expanded {
		panel.Grow(1).MinHeight(0)
	} else {
		panel.Height(600).Shrink(1).MinHeight(0)
	}
	panel.Children(func() {
		mila.SidechatPanel(c, s, mila.SidechatOptions{Ref: s.Ref, Title: "侧聊 · 首页设计", Variant: []string{"普通", "Kimi"}[d.Current], SourceSnapshot: "创建时主线快照 · 第 2 轮；后续主线内容未加入", Lifecycle: lifecycle, CanSend: !d.Invalid, CanAttach: !d.Invalid,
			Messages: []mila.SidechatMessage{{ID: "q1", Role: "你", Body: "未提交的变更，就是这一轮模型改的吗？"}, {ID: "a1", Role: "助手", Body: "不一定。这里比较整个工作目录与 Git 基线，也可能包含之前的改动、人工修改或其它会话的工作。"}},
			Send:     func(i mila.SidechatSend) { d.Sent = i }, Check: func(i mila.SidechatSend) { d.Sent = i },
			Attach: func(mila.SidechatRef) {
				s.Draft.Attachments = append(s.Draft.Attachments, mila.SidechatAttachment{ID: "synthetic-a", Name: "说明.txt", Status: "合成引用"})
			},
			Close: func(mila.SidechatRef) { d.Closed = true }, New: func(mila.SidechatRef) { s.Feedback = "新开侧聊意图；等待宿主提供新的原生身份" },
			Disconnect: func(mila.SidechatRef) { s.Feedback = "已断开观察；执行状态未改变" }, End: func(mila.SidechatRef) { s.Feedback = "结束侧聊执行意图，等待宿主确认" },
		})
	})
}
