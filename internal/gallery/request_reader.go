package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type requestReaderDemo struct {
	Reader    *mila.RequestReaderState
	Question  mila.QuestionState
	Draft     mila.QuestionDraft
	Questions []mila.Question
	Reads     []mila.RequestRead
	Last      string
}

func newRequestReaderDemo() requestReaderDemo {
	ref := mila.RequestRef{Program: "synthetic", Session: "session-A", Thread: "thread-original", Request: "request-original", Version: "1", Window: "window-1", Source: "saved-original"}
	qr := mila.QuestionRef{Session: ref.Session, Request: ref.Request, Version: ref.Version, Window: ref.Window}
	q := []mila.Question{{ID: "area", Title: "先检查哪个区域？", Options: []mila.QuestionOption{{ID: "wide", Label: "宽屏阅读"}, {ID: "narrow", Label: "窄屏队列"}}, AllowText: true}}
	s := mila.NewRequestReader(ref, []mila.RequestField{{ID: "raw", Title: "原请求JSON", Text: mila.ActivityText{Label: "原请求JSON", Text: `{"n":9007199254740993,"n":0}`, Language: "json", Coverage: mila.ActivityPartial, Range: "第1段 · 尚未读完"}}, {ID: "answer", Title: "实际答案原始记录", Text: mila.ActivityText{Label: "实际答案原始记录", Coverage: mila.ActivityMissing}}})
	for _, f := range s.Fields {
		f.Reading.Open = true
	}
	return requestReaderDemo{Reader: s, Question: mila.QuestionState{Ref: qr, Result: mila.QuestionResult{Status: mila.QuestionResolved, Answers: map[string]mila.QuestionValue{"area": {Selected: []string{"narrow"}}}}}, Draft: mila.NewQuestionDraft(qr, q), Questions: q}
}
func (d *requestReaderDemo) reply(fail bool) {
	if len(d.Reads) == 0 {
		return
	}
	r := d.Reads[0]
	d.Reads = d.Reads[1:]
	text := mila.ActivityText{Label: "原请求JSON", Text: `{"n":9007199254740993,"n":0}`, Language: "json", Coverage: mila.ActivityComplete}
	if r.Field == "answer" {
		text = mila.ActivityText{Label: "实际答案原始记录", Text: "narrow", Coverage: mila.ActivityComplete}
	}
	failure := ""
	if fail {
		failure = "合成读取中断 · 保留上次原文"
	}
	if d.Reader.Apply(r, text, failure) {
		d.Last = "原请求读取回包已核收"
	} else {
		d.Last = "拒绝过期或已关闭读取"
	}
}
func (d *requestReaderDemo) View(c *ui.Context) {
	mila.ActionGroup(c).Children(func() {
		mila.StyleButton(c, ui.Button(c, "回传完整读取"), mila.ButtonStyle{Variant: mila.Quiet}).OnClick(func() { d.reply(false) })
		mila.StyleButton(c, ui.Button(c, "回传读取失败"), mila.ButtonStyle{Variant: mila.Quiet}).OnClick(func() { d.reply(true) })
		mila.StyleButton(c, ui.Button(c, "关闭再打开阅读"), mila.ButtonStyle{Variant: mila.Quiet}).OnClick(func() { d.Reader.Close(); d.Reader.Reopen() })
	})
	mila.RequestReader(c, d.Reader, mila.RequestReaderOptions{Ref: d.Reader.Ref, Title: "一般请求与完成态阅读", Scope: "线程级请求 · 无原生轮次", Status: "已完成（合成宿主）", Delivery: "实际答案已提供 · 字段正文可独立补读", Read: func(r mila.RequestRead) { d.Reads = append(d.Reads, r) }, Card: func() {
		mila.QuestionCard(c, &d.Draft, &d.Question, mila.QuestionCardOptions{Ref: d.Question.Ref, Title: "原位置的同一问题卡", Questions: d.Questions})
	}})
	ui.Text(c, d.Last).Selectable()
}
