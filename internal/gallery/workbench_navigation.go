package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

func (d *WorkbenchScenesDemo) navigation(c *ui.Context) {
	mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "Mila · 项目", Close: func() { d.NavigationClosed = true; d.Pane = mila.WorkbenchConversation }})
	ui.Scroll(c).TrackScroll(&d.NavigationScroll).FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).Padding(mila.SpaceControl).Gap(mila.SpaceControl).Children(func() {
			var rows []mila.SessionRow
			for i, s := range d.Sessions {
				if strings.Contains(s.Title, d.Search.Query) || i == d.Current {
					rows = append(rows, mila.SessionRow{ID: s.ID, Title: s.Title, Program: mila.ProgramIdentity{Name: "合成 CLI"}, Unread: []string{"", "未读"}[i], Status: []string{"运行中", "待核对"}[i]})
				}
			}
			mila.ProjectNavigation(c, &d.Navigation, mila.ProjectNavigationOptions{ID: "workbench-project", Name: "界面研究", Prefix: "松 · ", Directory: "/sample/workbench", DetailLabel: "项目说明", Count: "2 个合成会话", Rows: rows, Current: d.Sessions[d.Current].ID, Selected: true, Select: func(id string) {
				for i, s := range d.Sessions {
					if s.ID == id {
						d.selectSession(i)
					}
				}
			}, Menus: func(c *ui.Context, id string, row ui.Element) {
				for i, s := range d.Sessions {
					if s.ID != id {
						continue
					}
					mila.ObjectMenu(c, &d.Menus[i], mila.ObjectMenuOptions{ObjectID: id, Title: s.Title, TriggerLabel: "会话菜单 " + id, CancelLabel: "取消", Actions: []mila.ObjectAction{{ID: "rename", Label: "名称、前缀与表情", Invoke: func(original string) { d.selectSession(i); d.openTool("name") }}, {ID: "export", Label: "记录导出", Invoke: func(original string) { d.selectSession(i); d.openTool("export") }}, {ID: "archive", Label: "归档", ConfirmLabel: "确认归档", Invoke: func(original string) { d.Last = "归档意图：" + original + "；未执行" }}}}, row)
				}
			}})
			action(c, "wb-archive", "归档库", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.openTool("archive") })
			mila.NavigationSearch(c, &d.Search, "搜索", "收起搜索", "搜索会话", "清除")
			ui.Text(c, d.Last).FontSize(mila.FontCaption).Selectable()
		})
	})
}
