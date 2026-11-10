package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type operationFeedbackDemo struct {
	Header  mila.PanelHeaderOptions
	State   mila.OperationFeedbackState
	Samples []mila.OperationFeedback
	Intents []mila.OperationIntent
}

func newOperationFeedbackDemo() operationFeedbackDemo {
	ref := mila.OperationRef{Program: "synthetic", Session: "session-a", Window: "gallery", Source: "operations", Version: "1"}
	d := operationFeedbackDemo{State: mila.OperationFeedbackState{Ref: ref, ClearTotal: 2, ClearComplete: true, ClearScope: "会话甲全部历史页"}}
	for _, id := range []string{"a", "b"} {
		r := ref
		r.Operation = id
		d.Samples = append(d.Samples, mila.OperationFeedback{Ref: r, Title: "原入口本窗提示 " + id, State: "unknown", Stage: "异常提交未确认", Reason: "合成连接不可达；未知不重发", Body: "保留原操作号及原始事实。清提示不改业务或正式消息。", Local: true, CanClear: true})
		d.State.ClearCandidates = append(d.State.ClearCandidates, r)
	}
	d.refresh()
	return d
}
func (d *operationFeedbackDemo) refresh() {
	r := d.State.Begin("synthetic-list")
	d.State.Apply(r, d.Samples, "")
}
func (d *operationFeedbackDemo) View(c *ui.Context) {
	mila.OperationFeedbackPanel(c, &d.State, mila.OperationFeedbackOptions{Header: d.Header, Refresh: d.refresh, ReadDetail: func(ref mila.OperationRef) {
		for _, v := range d.Samples {
			if v.Ref == ref {
				r := d.State.BeginDetail(ref, "synthetic-detail")
				d.State.ApplyDetail(r, v, "")
			}
		}
	}, Intent: func(v mila.OperationIntent) {
		d.Intents = append(d.Intents, v)
		if v.Action == "clear-local-batch" {
			cleared := v.Targets[:0]
			if len(v.Targets) > 1 {
				cleared = v.Targets[:1]
			}
			d.State.FinishClear(v, cleared, "合成部分失败；剩余项保留")
		} else {
			d.State.BusyAction = ""
		}
	}})
}
