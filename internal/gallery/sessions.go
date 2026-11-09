package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"slices"
	"strings"
)

type sessionDemo struct {
	Outcomes                   map[string]string
	Groups                     [2]mila.ProjectNavigationState
	Search                     mila.NavigationSearchState
	Rows                       []mila.SessionRow
	Menus                      map[string]*mila.ObjectMenuState
	Current, Scope, Intent     string
	Tree                       bool
	Mode, Filter, Limit, Calls int
}

func newSessions() sessionDemo {
	return sessionDemo{Current: "child", Scope: "设计样本", Limit: 3, Outcomes: map[string]string{}, Menus: map[string]*mila.ObjectMenuState{}, Rows: []mila.SessionRow{
		{ID: "a", Title: "导航行与精确对象归属", Detail: "合成目录 /示例/界面", Status: "运行", Summary: "待答 1", Program: mila.ProgramIdentity{Name: "示例程序 A", Icon: func(c *ui.Context) { ui.Text(c, "◇").Size(16, 16) }}},
		{ID: "b", Title: "同名会话", Detail: "合成目录 /示例/研究", Status: "失败", Unread: "未读", Program: mila.ProgramIdentity{Name: "示例程序 B"}},
		{ID: "c", Title: "同名会话", Detail: "合成目录 /示例/复核", Status: "未知", Program: mila.ProgramIdentity{Name: "示例程序 B"}},
		{ID: "child", ParentID: "a", Title: "用于验证当前占位与父来源可达的较长中文子会话名称", Detail: "合成目录 /示例/界面/长中文目录", Source: "来自：导航行与精确对象归属", Status: "待答", Unread: "未读", Program: mila.ProgramIdentity{Name: "示例程序 A"}},
		{ID: "fork", Title: "普通分叉保留平铺", Detail: "合成目录 /示例/分叉", Source: "分叉来源：同名会话", Status: "已结束", Program: mila.ProgramIdentity{Name: "示例程序 B"}},
	}}
}
func (d *sessionDemo) actions(project bool) []mila.ObjectAction {
	intent := func(action string) func(string) {
		return func(id string) {
			d.Calls++
			d.Intent = action + ":" + id
			if action == "archive" || action == "delete" {
				d.Outcomes[id] = "合成失败：未执行；对象与现场保留"
			}
		}
	}
	actions := []mila.ObjectAction{
		{ID: "pin", Label: "置顶", Section: 0, Invoke: intent("pin")},
		{ID: "move", Label: "移到项目", Section: 0, Children: []mila.ObjectAction{{ID: "target", Label: "合成目标", Invoke: intent("move")}}},
		{ID: "export", Label: "原生 Markdown 导出", Command: "/export", Section: 1, Invoke: intent("export")},
		{ID: "tool", Label: "附加目录", Command: "--add-dir", Section: 1, Disabled: true, Reason: "合成示例未提供此能力"},
		{ID: "resume", Label: "接回会话", Command: "/resume", Section: 2, Invoke: intent("resume")},
		{ID: "release", Label: "释放运行资源", Command: "/quit", Section: 2, Invoke: intent("release")},
		{ID: "archive", Label: "原生归档", Command: "/archive", ConfirmLabel: "确认原生归档", Section: 2, Invoke: intent("archive")},
		{ID: "delete", Label: "删除会话", Command: "/delete", ConfirmLabel: "确认删除会话", Section: 2, Danger: true, Invoke: intent("delete")},
		{ID: "details", Label: "会话详情 · Mila记录导出在详情中", Section: 3, Invoke: intent("details")},
	}
	if project {
		actions = []mila.ObjectAction{
			{ID: "all", Label: "全部会话", Invoke: intent("all")}, {ID: "pin", Label: "置顶项目", Invoke: intent("pin")},
			{ID: "archive", Label: "归档项目列表", ConfirmLabel: "确认归档项目列表", Section: 2, Invoke: intent("archive")},
			{ID: "delete", Label: "删除项目关联", ConfirmLabel: "确认删除项目关联", Section: 2, Danger: true, Invoke: intent("delete")},
			{ID: "detail", Label: "项目详情", Section: 3, Invoke: intent("details")},
		}
	}
	return actions
}
func (d *sessionDemo) menu(c *ui.Context, id string, row ui.Element, project bool) {
	if d.Menus[id] == nil {
		d.Menus[id] = &mila.ObjectMenuState{}
	}
	title := "合成项目"
	detail := "/示例/项目 · 删除仅解除关联"
	if !project {
		for _, r := range d.Rows {
			if r.ID == id {
				title = r.Title
				detail = r.Program.Name + " · " + r.Detail
			}
		}
	}
	c.Key("menu-" + id)
	mila.ObjectMenu(c, d.Menus[id], mila.ObjectMenuOptions{ObjectID: id, Title: title, Detail: detail, TriggerLabel: "行菜单 " + id, CancelLabel: "取消确认", Outcome: d.Outcomes[id], Actions: d.actions(project)}, row)
}
func (s *State) sessions(c *ui.Context) {
	d := &s.Sessions
	ui.Text(c, pageNames[s.Page]).FontSize(mila.FontTitle).FontWeight(600)
	text(c, "合成项目与会话 · 程序符号为示意素材 · 所有动作只记录意图。", 14, c.Theme().TextMuted)
	if s.Page == 30 {
		for _, id := range []string{"a", "b", "project"} {
			c.Key(id)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, map[string]string{"a": "当前选择甲", "b": "操作乙（同名也按ID）", "project": "项目对象"}[id]).Grow(1).MinWidth(0)
				d.menu(c, id, ui.Element{}, id == "project")
			})
		}
		text(c, fmt.Sprintf("回调 %d 次 · %s\n%s", d.Calls, d.Intent, d.Outcomes["b"]), 14, c.Theme().Text)
		action(c, "unknown-result", "注入未知回执", mila.ButtonStyle{}, func() { d.Outcomes["b"] = "合成未知：等待核对原操作；不会自动重发" })
		return
	}
	mila.QueryBar(c, func() {
		modes := []string{"仅图标", "图标和名称", "仅名称", "隐藏"}
		label := modes[d.Mode]
		ui.Select(c, &label, modes).Label("程序标识").OnChange(func() { d.Mode = slices.Index(modes, label) })
		ui.Checkbox(c, &d.Tree, "显示子会话树")
		ui.Select(c, &d.Scope, []string{"设计样本", "独立样本"}).Label("项目范围")
		seg := ui.SegmentedBase(c, &d.Filter, 3)
		seg.Track.Wrap().Children(func() {
			for i, label := range []string{"全部", "有动态", "未读"} {
				mila.StyleChoice(c, seg.Segment(i), d.Filter == i).Label(label).Children(func() { ui.Text(c, label) })
			}
		})
		action(c, "reorder", "反转调用方顺序", mila.ButtonStyle{}, func() { slices.Reverse(d.Rows) })
		action(c, "late", "注入晚到状态", mila.ButtonStyle{}, func() {
			for i := range d.Rows {
				if d.Rows[i].ID == "b" {
					d.Rows[i].Status = "未知"
				}
			}
		})
	})
	rows := []mila.SessionRow{}
	for _, r := range d.Rows {
		matches := strings.Contains(strings.ToLower(r.Title+" "+r.Program.Name+" "+r.Detail), strings.ToLower(d.Search.Query))
		if d.Filter == 1 {
			matches = matches && (r.Status == "运行" || r.Status == "待答")
		}
		if d.Filter == 2 {
			matches = matches && r.Unread != ""
		}
		if matches || r.ID == d.Current {
			rows = append(rows, r)
		}
	}
	group := 0
	if d.Scope == "独立样本" {
		group = 1
	}
	if group == 1 {
		rows = []mila.SessionRow{{ID: "outside", Title: "独立范围 · 总数未知", Status: "未知", Program: mila.ProgramIdentity{Name: "无图标程序"}}}
	}
	shown := mila.SessionWindow(rows, d.Current, d.Limit)
	c.Key(d.Scope)
	mila.ProjectNavigation(c, &d.Groups[group], mila.ProjectNavigationOptions{ProjectActions: func(c *ui.Context, row ui.Element) { d.menu(c, "project:"+d.Scope, row, true) }, DetailLabel: "项目完整说明", ID: d.Scope, Name: d.Scope, Directory: "/示例/用于全文查看的长中文项目目录/项目", Prefix: "示例 · ", Count: fmt.Sprintf("可用 %d · 总数未知", len(rows)), CollapsedLabel: "折叠数量由调用方提供", MoreLabel: fmt.Sprintf("全部列表 / 更多 · 本地可用 %d", len(rows)), Rows: shown, FlatResults: d.Search.Query != "" || (!d.Tree && d.Limit <= 0), Selected: true, Current: d.Current, Children: d.Tree, Display: mila.ProgramDisplay(d.Mode), Select: func(id string) { d.Current = id }, SelectProject: func() { d.Intent = "scope:" + d.Scope }, More: func() { d.Limit = 0 }, Menus: func(c *ui.Context, id string, row ui.Element) { d.menu(c, id, row, false) }})
	mila.ActionGroup(c).Children(func() {
		action(c, "new-session", "新建会话", mila.ButtonStyle{}, func() { d.Intent = "new-session:" + d.Scope })
		action(c, "projects", "项目库", mila.ButtonStyle{}, func() { d.Intent = "projects" })
		action(c, "add-project", "添加项目", mila.ButtonStyle{}, func() { d.Intent = "add-project" })
	})
	mila.NavigationSearch(c, &d.Search, "打开搜索", "关闭搜索", "搜索会话、程序或目录", "清除查询")
	action(c, "archives", "归档库 · 数量未知", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.Intent = "archives" })
	text(c, fmt.Sprintf("当前选择保持 · 回调 %d 次 · %s\n%s", d.Calls, d.Intent, d.Outcomes["b"]), 12, c.Theme().TextMuted)
}
