package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type exportDemo struct {
	Open, DirectoryOpen, English                    bool
	Target, Window                                  int
	Draft                                           mila.ExportParameters
	State                                           mila.ExportState
	Sent, Previous                                  mila.ExportSnapshot
	Changes, Generates, Downloads, Checks, Rejected int
	Receipt                                         mila.ExportResult
	Scroll                                          ui.ScrollState
	Picker                                          mila.DirectoryPickerState
	PickerTarget, PickerWindow, PickerEpoch         int
	Path, Listing                                   string
}

func newExport() exportDemo {
	return exportDemo{Draft: mila.ExportParameters{Scope: [6]bool{true, true}, Attachments: 1, Filename: "synthetic-records.ndjson", Directory: "/sample/output"}, Window: 1}
}
func exportLabels(english bool) mila.ExportLabels {
	if english {
		return mila.ExportLabels{Destination: "Destination", Destinations: [2]string{"This device", "Execution machine"}, Scope: "Record scope", ScopeHelp: "Select at least one. Only caller-supplied records; no native history recovery.", Scopes: [6]string{"Conversation", "Chapter markers", "Side chats", "Native subtasks", "Operations", "Raw events"}, Attachments: "Attachments", AttachmentModes: [3]string{"None", "References and metadata", "Readable content"}, Filename: "Filename", Directory: "Machine directory", Browse: "Choose directory", Generate: "Generate", Download: "Download", Cancel: "Close", Check: "Check original operation", Invalid: "Select a scope and provide required fields.", Stale: "Parameters changed. Previous result cannot be delivered; generate again.", Waiting: "Reading · waiting for evidence", Generation: "Generation", Write: "Machine write receipt", Delivery: "Device handoff receipt"}
	}
	return mila.ExportLabels{Destination: "保存到", Destinations: [2]string{"此设备", "执行机器"}, Scope: "记录范围", ScopeHelp: "至少一类；仅导出已取得记录，不补取原生历史。", Scopes: [6]string{"主对话", "章节标记", "侧聊", "原生子任务", "操作记录", "原始事件"}, Attachments: "附件方式", AttachmentModes: [3]string{"不包含", "仅引用与信息", "包含可读取内容"}, Filename: "文件名", Directory: "执行机器目录", Browse: "选择目录", Generate: "生成记录包", Download: "下载记录包", Cancel: "关闭", Check: "核对原操作", Invalid: "至少选择一类，并填写文件名及所需目录。", Stale: "参数已改变，旧结果已失效；请重新生成。", Waiting: "读取中 · 等待完整结束证据", Generation: "生成结果", Write: "执行机写入回执", Delivery: "此设备接管回执"}
}
func (d *exportDemo) options() mila.ExportOptions {
	return mila.ExportOptions{Target: fmt.Sprint("synthetic-", d.Target), Window: fmt.Sprint(d.Window), Source: fmt.Sprintf("合成记录 · 来源 %c · 仅手动回包", 'A'+d.Target), Labels: exportLabels(d.English), Changed: func(mila.ExportParameters) { d.Changes++ }, Generate: func(s mila.ExportSnapshot) { d.Previous = d.Sent; d.Sent = s; d.Generates++ }, Download: func(s mila.ExportSnapshot) {
		d.Downloads++
		r := d.Receipt
		r.Delivery, r.DeliveryDetail = mila.Confirmed, "合成设备接管已确认；不代表已落盘"
		if d.State.Accept(s, r) {
			d.Receipt = r
		}
	}, Check: func(mila.ExportSnapshot) { d.Checks++ }, Browse: func() {
		d.DirectoryOpen = true
		d.PickerTarget, d.PickerWindow = d.Target, d.Window
		d.PickerEpoch++
		d.Picker = mila.DirectoryPickerState{Selected: -1}
		d.Path, d.Listing = d.Draft.Directory, d.Draft.Directory
	}, Cancel: func() {
		d.Open = false
		d.DirectoryOpen = false
		d.Window++
		d.State.Sync(fmt.Sprint("synthetic-", d.Target), fmt.Sprint(d.Window), d.Draft)
	}}
}
func (d *exportDemo) reply(mode string, sent mila.ExportSnapshot) {
	r := mila.ExportResult{Status: "完整", CompleteEnd: true, Deliverable: true, Source: "来源：合成记录；未读取归档或附件", Coverage: "仅覆盖本次选择的合成记录；不代表全部原生历史", Records: mila.ValueOptions{Label: "记录", Known: true, Value: "27 项"}, Bytes: mila.ValueOptions{Label: "大小", Missing: "未知"}, Write: mila.SaveUnknown, WriteDetail: "写入未确认；保留目录与文件名", Delivery: mila.Unchanged, DeliveryDetail: "尚未请求设备接管"}
	switch mode {
	case "missing":
		r.Status = "缺附件但完整"
		r.Missing = "1 个附件未读取 · 合成来源权限不足；已取得记录保留"
	case "interrupted":
		r.Status = "中断不完整"
		r.CompleteEnd = false
		r.Detail = "未确认完整 end；保留已有内容，不允许下载"
	case "failed":
		r.Status = "失败"
		r.CompleteEnd = false
		r.Detail = "合成生成失败；表单保持"
	case "unknown":
		r.Status = "未知"
		r.CompleteEnd = false
		r.Detail = "完整性未知，核对原操作"
	case "write":
		r.Write = mila.Confirmed
		r.WrittenPath = "/sample/output/synthetic-records.ndjson"
		r.WriteDetail = "合成写入成功回执"
	case "write-failed":
		r.Write = mila.SaveFailed
		r.WriteDetail = "合成重名或权限失败；未覆盖，目录与名称保留"
	}
	if !d.State.Accept(sent, r) {
		d.Rejected++
	} else {
		d.Receipt = r
	}
}
func (s *State) export(c *ui.Context) {
	d := &s.Export
	if d.DirectoryOpen && (!d.Open || d.PickerTarget != d.Target || d.PickerWindow != d.Window) {
		d.DirectoryOpen = false
	}
	action(c, "open-export", "记录导出", mila.ButtonStyle{}, func() { d.Open = true })
	o := d.options()
	w, _ := c.Size()
	o.Narrow = w < 800
	c.Key(fmt.Sprintf("export-window-%d-%d", d.Target, d.Window))
	surface := mila.Surface(c, &d.Open, mila.SurfaceOptions{Label: "记录导出"}, func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "记录导出 · Mila NDJSON", Close: o.Cancel})
	}, func() {
		mila.ExportForm(c, &d.Draft, &d.State, o)
		mila.ExportOutcome(c, &d.State, o)
		ui.Text(c, fmt.Sprintf("参数操作 %d · 生成 %d · 下载意图 %d · 核对 %d · 拒绝旧回包 %d", d.Changes, d.Generates, d.Downloads, d.Checks, d.Rejected)).FontSize(12)
		ui.Text(c, "演示控制 · 以下只发合成回包，不读写文件").FontWeight(600)
		mila.ActionGroup(c).Children(func() {
			for _, x := range []struct{ key, label string }{{"complete", "完整"}, {"missing", "缺件完整"}, {"interrupted", "中断"}, {"failed", "失败"}, {"unknown", "未知"}, {"write", "写入成功"}, {"write-failed", "写入失败"}} {
				action(c, "reply-"+x.key, "手动回包："+x.label, mila.ButtonStyle{Disabled: d.Sent.Revision == 0}, func() { d.reply(x.key, d.Sent) })
			}
			action(c, "export-old", "旧参数回包", mila.ButtonStyle{}, func() { d.reply("complete", d.Previous) })
			action(c, "export-target", "切换同名来源", mila.ButtonStyle{}, func() {
				d.Target = 1 - d.Target
				d.State.Sync(fmt.Sprint("synthetic-", d.Target), fmt.Sprint(d.Window), d.Draft)
			})
			action(c, "export-language", "English / 长中文", mila.ButtonStyle{}, func() { d.English = !d.English })
		})
	}, nil, &d.Scroll)
	if surface.Dismissed() {
		o.Cancel()
	}
	c.Key(fmt.Sprintf("export-picker-%d-%d-%d", d.PickerTarget, d.PickerWindow, d.PickerEpoch))
	target, window := d.PickerTarget, d.PickerWindow
	mila.DirectoryPicker(c, &d.DirectoryOpen, &d.Path, &d.Picker, mila.DirectoryOptions{Labels: mila.DirectoryLabels{Title: "选择导出目录", Server: "执行机器", Purpose: "用途", Path: "目录候选", Go: "浏览", Parent: "上级", Close: "关闭目录", Cancel: "取消目录", Use: "采用目录", Adopted: "参数目录", Listing: "合成列表", Position: "当前位置", Status: "仅合成目录，无文件系统访问"}, Server: "合成机器", Purpose: "只更新本次目录参数", AdoptedPath: d.Draft.Directory, ListingPath: d.Listing, Confirmed: true, CanUse: true, Entries: []mila.DirectoryEntry{{ID: "output", Name: "合成输出目录", Path: "/sample/exports"}}, Navigate: func(path string) { d.Listing = path }, Use: func(path string) {
		if d.Open && target == d.Target && window == d.Window {
			d.Draft.Directory = path
			d.State.Sync(o.Target, o.Window, d.Draft)
			d.Changes++
		}
		d.DirectoryOpen = false
	}})
}
