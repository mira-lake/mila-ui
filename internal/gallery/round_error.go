package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type roundErrorDemo struct {
	Card                                     *mila.RoundErrorState
	Unknown                                  *mila.RoundErrorState
	Pending                                  []mila.RoundErrorRead
	Loaded, Terminated, Long, Later, Grouped bool
	Mode                                     string
	Notifications                            int
	Revision                                 int
	Last                                     string
}

func newRoundError() roundErrorDemo {
	ref := mila.RoundErrorRef{Session: "synthetic-session", Thread: "thread-A", Round: "round-4", Error: "native-error-4", Window: "gallery-window-1"}
	other := ref
	other.Round = "round-6"
	other.Error = "native-error-6"
	return roundErrorDemo{Card: &mila.RoundErrorState{Ref: ref, Source: "synthetic-native-record"}, Unknown: &mila.RoundErrorState{Ref: other, Source: "synthetic-native-record", Detail: mila.RoundErrorDetail{Coverage: mila.RoundErrorEmpty}}, Loaded: true, Terminated: true, Mode: "标准", Notifications: 1, Last: "合成轮次；读取不会执行或重启"}
}
func (d *roundErrorDemo) read(r mila.RoundErrorRead) {
	d.Pending = append(d.Pending, r)
	d.Last = "读取原轮 " + r.Ref.Round + " · 原错误 " + r.Ref.Error
}
func (d *roundErrorDemo) reply(kind string) {
	if len(d.Pending) == 0 {
		d.Last = "没有待读请求"
		return
	}
	r := d.Pending[0]
	d.Pending = d.Pending[1:]
	detail := mila.RoundErrorDetail{Code: "SYNTHETIC_NATIVE_ERROR", Explanation: "合成原生说明；此来源判断保持原文。", Raw: `{"error":"synthetic","same":1,"same":2,"n":123456789012345678901234567890}`, JSON: true, Coverage: mila.RoundErrorComplete}
	failure := ""
	switch kind {
	case "partial":
		detail.Coverage = mila.RoundErrorPartial
		detail.JSON = false
		detail.Raw = strings.Repeat("原始错误行 **not Markdown**\r\n", 32)
		detail.Range = "1–32行 · 总量未知"
	case "failure":
		failure = "合成读取中断，已有内容保留"
	case "empty":
		detail = mila.RoundErrorDetail{Coverage: mila.RoundErrorEmpty}
	case "wrong":
		r.Ref.Window = "wrong-window"
	}
	d.Last = fmt.Sprintf("%s回包 · 接收 %v", kind, d.Card.Apply(r, detail, failure))
}
func (s *State) roundError(c *ui.Context) {
	d := &s.RoundError
	ui.Text(c, "原生终轮错误").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "合成原轮结束槽 · 只读取错误详情").TextColor(c.Theme().TextMuted)
	mila.QueryBar(c, func() {
		action(c, "round-later", "切换当前轮", mila.ButtonStyle{Size: mila.Small}, func() { d.Later = !d.Later })
		action(c, "round-duplicate", "重复终止通知", mila.ButtonStyle{Size: mila.Small}, func() { d.Notifications++; d.Last = "重复入口仍指向 native-error-4，不新建卡" })
		action(c, "round-revision", "同错误新版正文", mila.ButtonStyle{Size: mila.Small}, func() {
			d.Revision++
			d.Card.Revise(fmt.Sprint(d.Revision))
			d.Last = "原实例保留，新版等待显式读取"
		})
	})
	mila.QueryBar(c, func() {
		ui.Checkbox(c, &d.Loaded, "原结束位置已加载")
		ui.Checkbox(c, &d.Terminated, "原生已确认终止")
		ui.Checkbox(c, &d.Long, "长中英摘要")
		ui.Checkbox(c, &d.Grouped, "折叠过程组")
		ui.Select(c, &d.Mode, []string{"简洁", "标准", "完整"}).Label("局部阅读档")
	})
	current := "round-4"
	if d.Later {
		current = "round-5"
	}
	ui.Text(c, fmt.Sprintf("当前轮 %s · 终止入口 %d 次 · %s", current, d.Notifications, d.Last)).Role(ui.RoleStatus)
	ui.Text(c, "原轮 round-4 的合成正文").FontWeight(600)
	if !d.Grouped && d.Mode != "简洁" {
		ui.Text(c, "局部过程组：普通工具失败不等于终轮错误。")
	}
	summary := "原生明确终止本轮。此摘要来自合成原始记录。"
	if d.Long {
		summary = strings.Repeat("原生摘要保留原意，长中文与 English explanation wrap naturally without losing the original ending slot. ", 5)
	}
	c.Key(d.Card.Ref)
	mila.RoundErrorCard(c, d.Card, mila.RoundErrorOptions{Ref: d.Card.Ref, Slot: d.Card.Ref, Source: d.Card.Source, Terminated: d.Terminated, SlotLoaded: d.Loaded, Summary: summary, Read: d.read})
	ui.Text(c, "后轮 round-5 的合成正文 · 旧卡始终在上方原结束槽").FontWeight(600)
	c.Key(d.Unknown.Ref)
	mila.RoundErrorCard(c, d.Unknown, mila.RoundErrorOptions{Ref: d.Unknown.Ref, Slot: d.Unknown.Ref, Source: d.Unknown.Source, Terminated: true, SlotLoaded: true})
	mila.QueryBar(c, func() {
		for _, x := range []struct{ id, label string }{{"partial", "部分回包"}, {"complete", "完整回包"}, {"failure", "读取失败回包"}, {"empty", "明确无详情"}, {"wrong", "错窗回包"}} {
			action(c, "round-reply-"+x.id, x.label, mila.ButtonStyle{Size: mila.Small}, func() { d.reply(x.id) })
		}
	})
	ui.Text(c, "用法：docs/round-error.md · 新版保实例；关闭只结束本地阅读。没有执行重试动作。").FontSize(mila.FontCaption)
}
