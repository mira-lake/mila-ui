package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type sidebarDemo struct {
	Selected       string
	Basic, Reading bool
	Changes        int
}

func (s *State) sidebar(c *ui.Context, width float32) {
	d := &s.Sidebar
	if d.Selected == "" {
		d.Selected, d.Basic, d.Reading = "buttons", true, true
	}
	ui.Text(c, "分组侧栏").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "分组负责展开，条目负责导航；键盘与焦点沿用 MyGo。")
	mila.Sidebar(c, &d.Selected, mila.SidebarOptions{
		Label: "侧栏示例",
		Items: []mila.SidebarEntry{{ID: "overview", Label: "全部组件"}},
		Groups: []mila.SidebarGroup{
			{ID: "basic", Label: "基础控件", Open: &d.Basic, Entries: []mila.SidebarEntry{{ID: "buttons", Label: "按钮与动作"}, {ID: "fields", Label: "文本输入"}}},
			{ID: "reading", Label: "专业组件", Open: &d.Reading, Entries: []mila.SidebarEntry{{ID: "markdown", Label: "Markdown 阅读器"}, {ID: "code", Label: "代码展示"}}},
		},
		Select: func(string) { d.Changes++ },
	}).Width(min(float32(280), width)).Height(360).Border(1, c.Theme().Border).Radius(c.Theme().Radius)
	ui.Text(c, fmt.Sprintf("已切换 %d 次", d.Changes)).FontSize(mila.FontBody).TextColor(c.Theme().TextMuted)
}
