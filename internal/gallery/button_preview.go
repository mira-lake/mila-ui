package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

// Directory instances keep their own state; trying a card never changes the
// document's example or navigates away. Only explicit usage links navigate.
func (s *State) buttonFamilyPreview(c *ui.Context, id string) {
	d := buttonExampleState(&s.ButtonFamily.Previews, id)
	mila.ActionGroup(c).Gap(12).Children(func() {
		switch id {
		case "button":
			mila.Button(c, "保存", mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Primary}})
			mila.Button(c, "取消", mila.ButtonOptions{})
		case "button-icon-text":
			mila.Button(c, "添加项目", mila.ButtonOptions{Icon: icons.Plus()})
		case "button-icon":
			mila.IconButton(c, "复制示例", icons.Copy(), mila.ButtonStyle{Variant: mila.Quiet})
			mila.IconButton(c, "刷新示例", icons.RefreshCw(), mila.ButtonStyle{Variant: mila.Quiet})
		case "button-toggle":
			mila.ToggleButton(c, &d.On, "Fast", mila.ButtonOptions{Icon: icons.Zap()})
		case "button-mode":
			mila.ModeButton(c, &d.Build, mila.ButtonMode{Label: "Plan", Icon: icons.Lightbulb()}, mila.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: mila.Primary}, mila.ButtonStyle{})
		case "button-menu":
			s.buttonMenu(c, mila.MenuButton(c, &d.Open, "操作", mila.ButtonOptions{}), d)
		case "button-split":
			action, menu := mila.SplitButton(c, &d.Open, "导出", "其他导出选项", mila.ButtonOptions{})
			action.OnClick(func() { d.Last = "已触发默认导出示例；未写入真实文件。" })
			s.buttonMenu(c, menu, d)
		case "button-loading":
			mila.LoadingButton(c, "处理中", mila.ButtonOptions{Style: mila.ButtonStyle{Busy: true, Variant: mila.Primary}, Icon: icons.Download()})
		case "button-motion":
			mila.Button(c, "转动图标", mila.ButtonOptions{Icon: icons.RefreshCw(), IconAngle: d.Angle}).OnClick(func() { d.Angle += 360 })
		}
	})
}
