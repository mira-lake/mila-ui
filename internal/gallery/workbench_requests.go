package gallery

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type workbenchRequests struct {
	QuestionReader *mila.RequestReaderState
	RawScroll      [3]ui.ScrollState
	Question       questionDemoModel
	Approvals      [3]*mila.ApprovalState
	Forms          [3]*mila.ElicitationState
	Answer         mila.QuestionSnapshot
	Decisions      [3]mila.ApprovalSnapshot
	Responses      [3]mila.ElicitationSnapshot
	Details        [3]mila.ApprovalDetails
	Selected       int
}

func newWorkbenchRequests(session string) *workbenchRequests {
	d := &workbenchRequests{}
	qr := mila.QuestionRef{Session: session, Window: "workbench-window", Request: "question", Version: "1"}
	d.Question = questionDemoModel{Draft: mila.NewQuestionDraft(qr, questionItems()), State: mila.QuestionState{Ref: qr}}
	body, _ := json.MarshalIndent(questionItems(), "", "  ")
	d.QuestionReader = mila.NewRequestReader(mila.RequestRef{Session: session, Window: qr.Window, Request: qr.Request, Version: qr.Version, Source: "synthetic-saved"}, []mila.RequestField{{ID: "definition", Title: "合成原问题定义", Text: mila.ActivityText{Text: string(body), Language: "json", Coverage: mila.ActivityComplete}}})
	a := newApprovals()
	e := newElicitation()
	for i := range 3 {
		a.Kind = i
		r := a.model().Card.Request()
		r.Ref.Session = session
		d.Approvals[i] = mila.NewApprovalState(r)
		d.Details[i] = mila.ApprovalDetails{Ref: r.Ref, Source: "saved", Raw: r.Raw, Coverage: r.Coverage}
		form := e.Models[i][0].Request()
		form.Ref.Session = session
		d.Forms[i] = mila.NewElicitationState(form)
	}
	return d
}
func (d *workbenchRequests) cards(c *ui.Context) {
	c.Key("question")
	mila.QuestionCard(c, &d.Question.Draft, &d.Question.State, mila.QuestionCardOptions{Ref: d.Question.State.Ref, Title: "需要你的回答", Questions: questionItems(), CanAnswer: true, Answer: func(q mila.QuestionSnapshot) { d.Answer = q }})
	for i, a := range d.Approvals {
		c.Key(fmt.Sprint("approval-", i))
		mila.ApprovalCard(c, a, mila.ApprovalOptions{Ref: a.Request().Ref, CanSubmit: true, Submit: func(q mila.ApprovalSnapshot) { d.Decisions[i] = q }, Check: func(mila.ApprovalRef, mila.ApprovalSnapshot) {}})
	}
	for i, f := range d.Forms {
		c.Key(fmt.Sprint("form-", i))
		mila.ElicitationCard(c, f, mila.ElicitationOptions{Ref: f.Request().Ref, CanSubmit: true, Submit: func(q mila.ElicitationSnapshot) { d.Responses[i] = q }, Check: func(mila.ElicitationRef, mila.ElicitationSnapshot) {}})
	}
}
func (d *workbenchRequests) close() {
	d.QuestionReader.Close()
	for _, a := range d.Approvals {
		a.Close()
	}
	for _, f := range d.Forms {
		f.Close()
	}
	for i := range d.Details {
		d.Details[i].Close()
	}
}

func (d *workbenchRequests) details(c *ui.Context) {
	labels := []string{"问题", "命令审批", "文件审批", "权限审批", "表单", "链接", "不支持请求"}
	label := labels[d.Selected]
	ui.Select(c, &label, labels).Label("原待答类型").OnChange(func() {
		for i, v := range labels {
			if v == label {
				d.Selected = i
			}
		}
	})
	if d.Selected >= 1 && d.Selected <= 3 {
		i := d.Selected - 1
		mila.ApprovalRequestDetails(c, &d.Details[i], d.Approvals[i].Request(), d.Approvals[i].Request().Ref, nil)
	} else if d.Selected >= 4 {
		mila.RawBlock(c, d.Forms[d.Selected-4].Request().Raw, &d.RawScroll[d.Selected-4], 320)
	} else {
		mila.RequestReader(c, d.QuestionReader, mila.RequestReaderOptions{Ref: d.QuestionReader.Ref, Title: "原问题详情", Scope: "原回答卡保留在消息位置"})
	}
}
