package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type archiveView struct {
	Query                          string
	Page, Limit                    int
	More, Failed, Loading, Unknown bool
	List                           ui.ListState
	Selected                       ui.Selection[string]
	Rows                           []mila.ArchiveEntry
}
type archiveDemo struct {
	Tab                                 int
	Views                               [2]archiveView
	Menus                               map[string]*mila.ObjectMenuState
	Intent, Snapshot, Target, Operation string
	Parts                               []mila.LifecyclePart
	Calls                               map[string]int
	ResultOpen                          bool
	ResultScroll                        ui.ScrollState
}

func newArchive() archiveDemo {
	d := archiveDemo{Menus: map[string]*mila.ObjectMenuState{}, Calls: map[string]int{}}
	for tab := range d.Views {
		v := &d.Views[tab]
		v.Page = 1
		v.Limit = 2
		for i := 0; i < 7; i++ {
			id := fmt.Sprintf("archive-%d-%d", tab, i)
			source := "纯列表 · 合成程序乙"
			if i%2 == 0 {
				source = "原生归档 · 合成程序甲"
			}
			detail := fmt.Sprintf("项目 %c · %s", 'A'+i, source)
			if tab == 1 {
				detail = fmt.Sprintf("项目 · 保留会话与工作文件 · 组 %c", 'A'+i)
			}
			date := fmt.Sprintf("2026-10-%02d 09:00 UTC+08:00", 29-i)
			if i == 6 {
				date = "归档时间未知 · 调用方排在已知时间之后"
			}
			if tab == 1 {
				date = "组内最近归档 · " + date
			}
			name := "合成研究"
			if i == 2 {
				name = "用于验证长中文名称及 English archive metadata wrapping 的合成归档资料"
			}
			retention := "只读 · 仅保留对话；工具过程已清，原生来源尚未读取"
			if i == 5 {
				retention = "只读 · 正文已清空；保留恢复来源与必要控制元数据"
			}
			v.Rows = append(v.Rows, mila.ArchiveEntry{ID: id, Name: name, Detail: detail, Time: date, Retention: retention})
			d.Menus[id] = &mila.ObjectMenuState{}
		}
	}
	return d
}
func (d *archiveDemo) begin(id, name, op string) {
	d.Menus[id].Open, d.Menus[id].ContextOpen = false, false
	d.Target, d.Operation = id, op
	d.Intent = op + ":" + id
	d.Snapshot = name + " · " + id + "\n本次：" + op + " · 原对象；保留对话，不重建历史，不接回执行"
	d.Parts = []mila.LifecyclePart{{ID: "primary", Name: op, State: mila.LifecycleRunning, Status: "运行中", Detail: "合成请求已发出；等待手动回包"}}
	d.Calls[op+":"+id]++
	d.ResultOpen = true
}
func (d *archiveDemo) receipt(mode string) {
	if len(d.Parts) == 0 {
		return
	}
	primary := mila.LifecyclePart{ID: "primary", Name: d.Operation, State: mila.LifecycleSucceeded, Status: "成功", Detail: "原对象主操作已确认；辅助结果另列"}
	local := mila.LifecyclePart{ID: "local", Name: "列表／本地记录", State: mila.LifecycleSucceeded, Status: "成功", Detail: "只结算本地标记；不代表附件已清"}
	tail := mila.LifecyclePart{ID: "resources", Name: "附件／资源收尾", State: mila.LifecycleSucceeded, Status: "成功", Detail: "合成负责段已确认"}
	if mode == "partial" {
		local.State, local.Status, local.Detail = mila.LifecycleFailed, "失败", "本地写入失败；主操作仍成功，保留原结果"
		target := d.Target
		local.RetryLabel = "仅补本地记录"
		local.Retry = func() {
			d.Calls["local:"+target]++
			d.Parts[1].State = mila.LifecycleRunning
			d.Parts[1].Status = "运行中"
			d.Parts[1].Detail = "正在补原目标本地记录；主操作不重发"
		}
		tail.State, tail.Status, tail.Detail = mila.LifecycleRunning, "运行中", "合成负责段等待回包；不改变主操作已成功结果"
	}
	if mode == "unknown" {
		primary.State, primary.Status, primary.Detail = mila.LifecycleUnknown, "未知", "回包缺失；本家结果未确认，不先改列表标记"
		target := d.Target
		primary.CheckLabel = "核对原操作"
		primary.Check = func() { d.Intent = "check:" + target; d.Calls["check:"+target]++ }
		local.State, local.Status, local.Detail = mila.LifecycleUnknown, "未知", "等待本家结果；保留列表原标记"
	}
	d.Parts = []mila.LifecyclePart{primary, local, tail}
	if strings.Contains(d.Operation, "原生归档") {
		d.Parts = append(d.Parts, mila.LifecyclePart{ID: "children", Name: "子会话", State: mila.LifecycleUnknown, Status: "未知", Detail: "范围：合成子会话一；不冒用主操作成功"})
	}
}
func (s *State) archive(c *ui.Context) {
	d := &s.Archive
	v := &d.Views[d.Tab]
	ui.Text(c, "归档列表与分项结果").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "合成归档 · 阅读只读，恢复记录与接回执行分开。列表按调用方归档时间顺序显示。").TextColor(c.Theme().TextMuted)
	c.Key("archive-tabs")
	ui.Tabs(c, &d.Tab, "会话归档", "项目归档")
	// Each tab owns the query, selection, pagination and native scroll state.
	c.Key(fmt.Sprint("archive-view-", d.Tab))
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		mila.QueryBar(c, func() {
			c.Key("archive-query")
			mila.StyleInput(c, ui.SearchField(c, &v.Query)).Label("搜索归档").Placeholder("名称、项目或来源").Width(240).MaxWidthPercent(100).OnChange(func() { v.Page = 1; v.Limit = 2 })
			action(c, "archive-fail", "模拟读取失败", mila.ButtonStyle{}, func() { v.Failed = true })
			action(c, "archive-reload", "重读合成列表", mila.ButtonStyle{}, func() { v.Failed = false })
		})
		rows := []mila.ArchiveEntry{}
		for _, r := range v.Rows {
			if strings.Contains(strings.ToLower(r.Name+r.Detail), strings.ToLower(v.Query)) {
				rows = append(rows, r)
			}
		}
		total := len(rows)
		start := min((v.Page-1)*2, total)
		end := min(start+2, total)
		if v.More {
			start = 0
			end = min(v.Limit, total)
		}
		err := ""
		if v.Failed {
			err = "合成来源暂不可达"
		}
		mila.CollectionNotice(c, mila.CollectionStatus{Count: len(rows), Error: err, Loading: v.Loading, Unknown: v.Unknown})
		v.List.Selection = &v.Selected
		c.Key("archive-list")
		mila.ArchiveList(c, &v.List, mila.ArchiveListOptions{Label: "归档条目", Rows: rows[start:end], Height: 300, Menus: func(c *ui.Context, r mila.ArchiveEntry, target ui.Element) {
			actions := []mila.ObjectAction{}
			add := func(id, label, reason, confirm string, disabled bool) {
				actions = append(actions, mila.ObjectAction{ID: id, Label: label, Reason: reason, Section: 2, ConfirmLabel: confirm, Disabled: disabled || (label != "只读阅读" && label != "导出原对象" && d.Calls[label+":"+r.ID] > 0), Invoke: func(id string) {
					if label == "只读阅读" || label == "导出原对象" {
						d.Intent = label + ":" + id
						return
					}
					d.begin(id, r.Name, label)
				}})
			}
			add("read", "只读阅读", "只发原对象入口；不恢复，不执行", "", false)
			add("export", "导出原对象", "只记录导出意图；未生成文件", "", false)
			restoreReason := "纯列表：只清列表标记"
			if strings.Contains(r.Detail, "原生归档") {
				restoreReason = "先恢复本家，确认后再清列表标记"
			}
			add("restore", "恢复记录", restoreReason+"；不发送、不重放队列", "", false)
			add("release", "释放原生资源", "合成来源未提供独立资源释放能力", "", true)
			if d.Tab == 1 {
				add("list", "项目列表归档", "仅收纳；不停执行、不递归原生归档", "确认仅收纳项目", false)
				add("delete", "删除项目关联", "保留会话、运行、目录及工作文件", "确认解除项目关联", false)
			} else {
				add("list", "列表归档", "只收纳，不停执行或清理", "确认仅列表归档", false)
				add("native", "原生归档", "仅合成程序甲提供；主、子、收尾分别结算", "确认原生归档", !strings.Contains(r.Detail, "原生归档"))
				add("delete", "删除会话", "本批无删除能力；原生删除与两端清理分别负责", "确认删除会话", true)
			}
			c.Key("archive-menu-" + r.ID)
			mila.ObjectMenu(c, d.Menus[r.ID], mila.ObjectMenuOptions{ObjectID: r.ID, Title: r.Name, Detail: r.Detail, TriggerLabel: "归档操作 " + r.ID, CancelLabel: "取消确认", Actions: actions}, target)
		}})
		count := total
		if v.Unknown {
			count = -1
		}
		mila.Pagination(c, mila.PageOptions{Page: v.Page, PageSize: 2, Loaded: end - start, Total: count, HasMore: end < total, More: v.More, Previous: func() { v.Page-- }, Next: func() {
			if v.More {
				v.Limit += 2
			} else {
				v.Page++
			}
		}})
		mila.ActionGroup(c).Children(func() {
			ui.Checkbox(c, &v.More, "加载更多模式").OnChange(func() { v.Page = 1; v.Limit = 2 })
			ui.Checkbox(c, &v.Unknown, "数量未知")
			ui.Checkbox(c, &v.Loading, "读取中")
		})
	})
	ui.Text(c, "最近入口："+d.Intent).Selectable()
	action(c, "archive-result", "查看原操作结果", mila.ButtonStyle{}, func() { d.ResultOpen = true })
	ui.Text(c, "用法：docs/archive.md · ArchiveList + QueryBar / Pagination / ObjectMenu；LifecycleResults 仅显示调用方分项回执。").FontSize(12)
	c.Key("archive-result-surface")
	mila.Surface(c, &d.ResultOpen, mila.SurfaceOptions{Label: "原操作分项结果", Drawer: true}, func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "原操作分项结果", Close: func() { d.ResultOpen = false }})
	}, func() {
		if len(d.Parts) == 0 {
			ui.Text(c, "尚无操作；从原对象菜单发起合成意图")
			return
		}
		mila.LifecycleResults(c, d.Snapshot, d.Parts)
		mila.ActionGroup(c).Children(func() {
			action(c, "receipt-partial", "手动回包：部分", mila.ButtonStyle{}, func() { d.receipt("partial") })
			action(c, "receipt-unknown", "手动回包：未知", mila.ButtonStyle{}, func() { d.receipt("unknown") })
			action(c, "receipt-success", "手动回包：成功", mila.ButtonStyle{}, func() { d.receipt("success") })
		})
		ui.Text(c, "回包仅修改合成模型；不读取历史或运行真实生命周期。成功段不重发，未知只核原操作。").FontSize(12)
	}, nil, &d.ResultScroll)
}
