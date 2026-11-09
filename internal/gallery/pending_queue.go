package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type pendingQueueDemo struct {
	State   mila.PendingQueueState
	Options mila.PendingQueueOptions
	Last    string
}

func newPendingQueueDemo() pendingQueueDemo {
	d := pendingQueueDemo{State: mila.PendingQueueState{Open: true}}
	entry := func(id, text string) mila.PendingEntry {
		return mila.PendingEntry{ID: id, Submission: "submission-" + id, Presentation: "presentation-" + id, Choice: "model-original · medium · plan · native-permission", Parts: []mila.PendingPart{{Text: text}, {Text: "重复引用的附件.png", Attachment: "original-" + id}, {Text: "附件之后的原文"}}}
	}
	d.Options = mila.PendingQueueOptions{Ref: mila.PendingRef{Program: "synthetic", Session: "session-A", Window: "window-1", Source: "mila", Version: "1"}, Status: "已暂停 · 合成数据", CanResume: true, Groups: []mila.PendingGroup{
		{ID: "group-1", Title: "普通组 · 原顺序两条", Status: "确认未发", Phase: mila.PendingUnsent, CanSendNow: true, CanWithdraw: true, CanSplit: true, Entries: []mila.PendingEntry{entry("one", "先检查宽屏原文与附件顺序。"), entry("two", "再检查窄屏，不合并正文。")}},
		{ID: "compress", Title: "独立动作", Action: "手动压缩上下文", Phase: mila.PendingUnsent, Status: "等待真实完成再推进"},
		{ID: "unknown", Title: "曾尝试 · 结果未知", Phase: mila.PendingUnknown, Status: "原号核对前不重投", CanCheck: true, Entries: []mila.PendingEntry{entry("unknown", "重启仍须核原提交。")}},
		{ID: "direct", Title: "普通直发失败", Direct: true, Phase: mila.PendingNotSent, Failure: "原生核查失败 · 确认未送入", CanWithdraw: true, CanRetry: true, CanResend: true, Entries: []mila.PendingEntry{entry("direct", "保留失败原文，不能冒后续待执行轮。")}},
	}}
	return d
}
func (d *pendingQueueDemo) View(c *ui.Context) {
	o := d.Options
	o.Intent = func(i mila.PendingIntent) {
		d.Last = fmt.Sprintf("合成意图：%d · %s · %s · %s（尚无执行回执）", i.Action, i.Ref.Session, i.Group.ID, i.Entry)
	}
	mila.PendingQueue(c, &d.State, o)
	ui.Text(c, d.Last).Selectable()
}
