package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type questionDemo struct {
	Target, Window                               int
	Async, Collapsed                             bool
	Models                                       map[mila.QuestionRef]*questionDemoModel
	Sent, Previous                               mila.QuestionSnapshot
	Answers, Laters, Checks, Locations, Rejected int
}
type questionDemoModel struct {
	Draft mila.QuestionDraft
	State mila.QuestionState
}

func newQuestions() questionDemo {
	d := questionDemo{Async: true, Models: make(map[mila.QuestionRef]*questionDemoModel)}
	for target := 0; target < 2; target++ {
		for window := 0; window < 2; window++ {
			d.Target, d.Window = target, window
			ref := d.ref()
			d.Models[ref] = &questionDemoModel{Draft: mila.NewQuestionDraft(ref, questionItems()), State: mila.QuestionState{Ref: ref}}
		}
	}
	d.Target, d.Window = 0, 0
	return d
}
func questionItems() []mila.Question {
	return []mila.Question{
		{ID: "position", Title: "运行统计放在哪里更合适？", Description: "长题目 · Working 中的速度与轮次，以及 conversation context 的累计数据应各有清楚的归属。", Options: []mila.QuestionOption{{ID: "card", Label: "会话信息卡", Detail: "默认收起，展开查看累计数据。"}, {ID: "near", Label: "输入框附近", Detail: "保持可见，方便随时查看。"}}, AllowText: true},
		{ID: "keep", Title: "还要保留哪些内容？（多选）", Multiple: true, Options: []mila.QuestionOption{{ID: "card", Label: "会话信息卡"}, {ID: "speed", Label: "速度与累计数据，长中文选项完整保留以便阅读与选择"}}, AllowText: true},
	}
}
func (d *questionDemo) ref() mila.QuestionRef {
	return mila.QuestionRef{Session: fmt.Sprint("合成会话-", d.Target), Request: "同名问题", Version: "1", Window: fmt.Sprint(d.Window)}
}
func (d *questionDemo) model() *questionDemoModel { return d.Models[d.ref()] }
func (d *questionDemo) reply(status mila.QuestionStatus, failed, missing bool, snap mila.QuestionSnapshot) {
	r := mila.QuestionResult{Status: status, Detail: "手动合成回包 · 仅本地演示", Failed: failed, Retryable: failed}
	if failed {
		r.Detail = "合成失败：原请求暂不可用。答稿保留；重试沿原意图和值快照。"
	}
	if status == mila.QuestionResolved && !missing {
		r.Answers = snap.Values
	}
	if !d.model().State.Accept(snap, r) {
		d.Rejected++
	}
}
func (s *State) questions(c *ui.Context) {
	d := &s.Questions
	ui.Text(c, "问题待答卡").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "合成同步／异步问题 · 选择不提交；以下动作只记本地意图。")
	mila.ActionGroup(c).Children(func() {
		action(c, "question-target", "切同名问题", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target })
		action(c, "question-window", "切窗口", mila.ButtonStyle{}, func() { d.Window = 1 - d.Window })
		action(c, "question-mode", "同步 / 异步", mila.ButtonStyle{}, func() { d.Async = !d.Async })
		action(c, "question-collapse", "折叠 / 展开", mila.ButtonStyle{}, func() { d.Collapsed = !d.Collapsed })
	})
	// Hidden(true) retains the keyed native editors, their undo and draft.
	for target := 0; target < 2; target++ {
		for window := 0; window < 2; window++ {
			ref := mila.QuestionRef{Session: fmt.Sprint("合成会话-", target), Request: "同名问题", Version: "1", Window: fmt.Sprint(window)}
			m := d.Models[ref]
			c.Key(ref)
			ui.Column(c).Hidden(d.Collapsed || ref != d.ref()).Children(func() {
				mila.QuestionCard(c, &m.Draft, &m.State, mila.QuestionCardOptions{Ref: ref, Title: "需要你的回答", Source: ref.String(), Async: d.Async, Questions: questionItems(), CanAnswer: true, CanLater: true,
					Answer: func(snap mila.QuestionSnapshot) { d.Previous = d.Sent; d.Sent = snap; d.Answers++ },
					Later:  func(snap mila.QuestionSnapshot) { d.Previous = d.Sent; d.Sent = snap; d.Laters++ },
					Check:  func(mila.QuestionRef, mila.QuestionSnapshot) { d.Checks++ }, Locate: func(mila.QuestionRef) { d.Locations++ },
				})
			})
		}
	}
	ui.Text(c, fmt.Sprintf("回答 %d · 稍后 %d · 核对 %d · 定位 %d · 拒绝旧回包 %d", d.Answers, d.Laters, d.Checks, d.Locations, d.Rejected)).FontSize(mila.FontCaption)
	ui.Text(c, "手动回包 · 不执行真实回答投递").FontWeight(500)
	mila.ActionGroup(c).Children(func() {
		for _, x := range []struct {
			key, label      string
			status          mila.QuestionStatus
			failed, missing bool
		}{
			{"failed", "失败", mila.QuestionWaiting, true, false}, {"unknown", "未知", mila.QuestionUnknown, false, false}, {"complete", "完成", mila.QuestionResolved, false, false}, {"missing", "完成但缺答案", mila.QuestionResolved, false, true}, {"invalid", "失效", mila.QuestionInvalid, false, false},
		} {
			action(c, "question-reply-"+x.key, "回包："+x.label, mila.ButtonStyle{Disabled: d.Sent.Action == 0}, func() { d.reply(x.status, x.failed, x.missing, d.Sent) })
		}
		action(c, "question-old", "旧问题 / 窗口回包", mila.ButtonStyle{}, func() { d.reply(mila.QuestionResolved, false, false, d.Sent) })
	})
}
