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
	WithIcons      bool
}

// All glyphs share a 24-unit grid and one quiet line treatment.
var sidebarIcons = func() []*ui.SVG {
	paths := []string{
		`<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>`,
		`<rect x="3" y="6" width="18" height="12" rx="3"/><path d="m10 10 4 2-4 2z"/>`,
		`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10h10M7 14h5"/>`,
		`<path d="M12 5c-3-2-6-2-9-1v15c3-1 6-1 9 1 3-2 6-2 9-1V4c-3-1-6-1-9 1Z M12 5v15"/>`,
		`<path d="m8 7-5 5 5 5m8-10 5 5-5 5m-3-14-2 18"/>`,
	}
	icons := make([]*ui.SVG, len(paths))
	for i, path := range paths {
		icons[i] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
	}
	return icons
}()

func (s *State) sidebar(c *ui.Context, width float32) {
	d := &s.Sidebar
	if d.Selected == "" {
		d.Selected, d.Basic, d.Reading, d.WithIcons = "buttons", true, true, true
	}
	ui.Text(c, "分组侧栏").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "分组负责展开，条目负责导航；键盘与焦点沿用 MyGo。")
	ui.Checkbox(c, &d.WithIcons, "显示图标")
	icon := func(i int) *ui.SVG {
		if d.WithIcons {
			return sidebarIcons[i]
		}
		return nil
	}
	mila.Sidebar(c, &d.Selected, mila.SidebarOptions{
		Label: "侧栏示例",
		Items: []mila.SidebarEntry{{ID: "overview", Label: "全部组件", Icon: icon(0)}},
		Groups: []mila.SidebarGroup{
			{ID: "basic", Label: "基础控件", Open: &d.Basic, Entries: []mila.SidebarEntry{{ID: "buttons", Label: "按钮与动作", Icon: icon(1)}, {ID: "fields", Label: "文本输入", Icon: icon(2)}}},
			{ID: "reading", Label: "专业组件", Open: &d.Reading, Entries: []mila.SidebarEntry{{ID: "markdown", Label: "Markdown 阅读器", Icon: icon(3)}, {ID: "code", Label: "代码展示", Icon: icon(4)}}},
		},
		Select: func(string) { d.Changes++ },
	}).Width(min(float32(280), width)).Height(420).Border(1, c.Theme().Border).Radius(c.Theme().Radius)
	ui.Text(c, fmt.Sprintf("已切换 %d 次", d.Changes)).FontSize(mila.FontBody).TextColor(c.Theme().TextMuted)
}
