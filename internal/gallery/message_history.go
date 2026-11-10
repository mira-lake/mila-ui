package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type messageHistoryDemo struct {
	reader  integratedReader
	State   *mila.MessageHistoryState
	Pending mila.HistoryRequest
	Last    string
	Flow    *messageFlowDemo
}

func newMessageHistory() *messageHistoryDemo {
	f := newMessageFlow()
	s := mila.NewMessageHistory(f.Flows[0].Ref, false)
	s.Window = mila.HistoryWindow{Before: "page-before", After: "page-after", StartLoaded: true, EndLoaded: true}
	return &messageHistoryDemo{State: s, Flow: f}
}
func (d *messageHistoryDemo) request(r mila.HistoryRequest) {
	d.Pending = r
	d.Last = fmt.Sprintf("原请求 %d · cursor %s · 最多轮数 %d", r.Generation, r.Cursor, r.LimitRounds)
}
func (d *messageHistoryDemo) View(c *ui.Context) {
	ui.Column(c).Fill().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
		ui.Text(c, "历史阅读与真实最新").FontSize(mila.FontSection).FontWeight(600)
		ui.Text(c, "自动主滚动路由尚未接入；按钮演示原历史状态与读取意图。").FontSize(mila.FontCaption)
		mila.ActionGroup(c).Children(func() {
			action(c, "history-up", "合成主区上翻至边界", mila.ButtonStyle{Variant: mila.Quiet}, func() {
				if r, ok := d.State.Read(-1, true, false, mila.HistoryAnchor{ID: "round-2/user", Offset: -8}); ok {
					d.request(r)
				}
			})
			action(c, "history-down", "合成主区下翻至边界", mila.ButtonStyle{Variant: mila.Quiet}, func() {
				if r, ok := d.State.Read(1, true, false, d.State.Anchor); ok {
					d.request(r)
				}
			})
			action(c, "history-ok", "原号回包", mila.ButtonStyle{Variant: mila.Quiet}, func() {
				w := d.State.Window
				if d.Pending.Kind == mila.HistoryLatest {
					w.Latest = true
					w.After = ""
				}
				d.State.Accept(d.Pending, mila.HistoryResult{Window: w, ResultAnchor: d.Pending.Anchor}, "")
			})
			action(c, "history-fail", "读取失败", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.State.Accept(d.Pending, mila.HistoryResult{}, "合成读取失败，保原正文与锚点") })
		})
		ui.Text(c, d.Last).FontSize(mila.FontCaption)
		if d.State.Failure != "" {
			ui.Text(c, d.State.Failure).TextColor(c.Theme().Danger)
		}
		mila.MessageHistoryPane(c, d.State, func() { mila.MessageFlow(c, d.Flow.Flows[0], mila.MessageFlowOptions{}) })
		ui.Row(c).FillWidth().Children(func() {
			ui.Text(c, "固定输入上方工具组").Grow(1)
			mila.LatestButton(c, d.State, nil, d.request)
		})
	})
}
