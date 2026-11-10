package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type notificationInboxDemo struct {
	Header  mila.PanelHeaderOptions
	State   mila.InboxState
	Samples []mila.Notification
	Intents []mila.InboxIntent
}

func newNotificationInboxDemo() notificationInboxDemo {
	d := notificationInboxDemo{State: mila.InboxState{Ref: mila.InboxRef{Program: "synthetic", Window: "gallery", Source: "notifications", Version: "1"}}}
	d.Samples = []mila.Notification{{ID: "failed", Kind: "failed", Title: "回传出口需要检查", Time: "合成 01:00", Source: "会话甲 / 原始派工", Operation: "original-operation", BusinessStatus: "任务已完成；投递部分失败", Body: "原始异常文本。查看、标读、清本机提示不会重新派工。", Exits: []mila.NotificationExit{{ID: "mail", Label: "邮件", State: "success", Detail: "仅为合成回执，不证明人已读"}, {ID: "bark", Label: "Bark", State: "failed", Detail: "合成出口失败"}, {ID: "browser", Label: "浏览器", State: "unknown", Detail: "结果未知，仅核原请求"}}}, {ID: "unknown", Kind: "unknown", Title: "原操作接管结果未知", Source: "会话乙", Operation: "operation-b", Body: "只读核对原号，不自动恢复业务。", Read: true}, {ID: "normal", Kind: "completed", Title: "正常完成不入箱"}}
	d.refresh()
	return d
}
func (d *notificationInboxDemo) refresh() {
	rows := []mila.Notification{}
	for _, n := range d.Samples {
		if n.Read != (d.State.Tab == "已读") {
			continue
		}
		if d.State.Kind != "" && d.State.Kind != "全部" && d.State.Kind != n.Kind {
			continue
		}
		if !strings.Contains(n.Title, d.State.Query) {
			continue
		}
		rows = append(rows, n)
	}
	r := d.State.BeginList("synthetic-list")
	d.State.ApplyList(r, rows, -1, "")
}
func (d *notificationInboxDemo) read(id string) {
	for _, n := range d.Samples {
		if n.ID == id {
			r := d.State.BeginDetail(id, "synthetic-detail")
			d.State.ApplyDetail(r, n, "")
		}
	}
}
func (d *notificationInboxDemo) View(c *ui.Context) {
	mila.NotificationInbox(c, &d.State, mila.InboxOptions{Header: d.Header, Refresh: d.refresh, QueryChanged: func(q, k, t string) { d.refresh() }, ReadDetail: d.read, Intent: func(v mila.InboxIntent) {
		d.Intents = append(d.Intents, v)
		if v.Action == "mark-read" {
			for i := range d.Samples {
				if d.Samples[i].ID == v.Notification {
					d.Samples[i].Read = true
				}
			}
		}
	}})
}
