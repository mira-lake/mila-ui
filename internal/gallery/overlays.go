package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type overlayState struct {
	Pop, Dialog, Drawer, Nested, Expanded bool
	Draft, PopDraft, Intent               string
	Body                                  ui.ScrollState
	Cards                                 [2]bool
	CardDraft                             [2]string
	Loading, Failed                       [2]bool
}

func (s *State) overlays(c *ui.Context) {
	n := &s.Overlays
	p := mila.Colors(s.Dark)
	w, _ := c.Size()
	narrow := w < 720
	ui.Text(c, pageNames[s.Page]).FontSize(mila.FontTitle).FontWeight(600)
	switch s.Page {
	case 9:
		section(c, "提示不替代说明", "必要说明直接可读；短提示不放操作。点击或键盘打开交互浮层。", func() {
			c.Key("tip")
			mila.StyleButton(c, ui.Button(c, "短提示示例"), mila.ButtonStyle{}).Tooltip("只说明这个控件；没有隐藏的必填要求")
			c.Key("popover-trigger")
			b := mila.StyleButton(c, ui.Button(c, "打开交互浮层"), mila.ButtonStyle{}).OnClick(func() { n.Pop = !n.Pop })
			mila.Popover(c, b, &n.Pop, func() {
				ui.Text(c, "本地显示备注").FontWeight(600)
				ui.Column(c).Gap(12).Children(func() {
					c.Key("popover-draft")
					mila.StyleInput(c, ui.TextInput(c, &n.PopDraft)).Label("浮层备注").Placeholder("关闭后仍保留本地稿")
					text(c, "Esc或外点只收起浮层。这里的文字不提交到任何服务。", 14, p.Secondary)
					action(c, "popover-intent", "记录备注意图", mila.ButtonStyle{Variant: mila.Primary}, func() { n.Intent = "备注意图：" + n.PopDraft })
				})
				action(c, "popover-close", "收起浮层", mila.ButtonStyle{}, func() { n.Pop = false })
			})
			text(c, n.Intent, 12, p.Secondary)
		})
		code(c, "mila.Popover(c, anchor, &open, func() {\n    // fields and actions; state belongs to the window\n})")
	case 10:
		section(c, "同一份本地稿", "正文独立滚动，底部动作固定可达。关闭仅改变呈现；打开后可继续编辑。", func() {
			mila.ActionGroup(c).Children(func() {
				action(c, "dialog-trigger", "打开对话框", mila.ButtonStyle{}, func() { n.Dialog = true })
				action(c, "drawer-trigger", "打开侧抽屉", mila.ButtonStyle{}, func() { n.Drawer = true })
			})
			text(c, "当前本地稿："+n.Draft, 14, p.Secondary)
			text(c, n.Intent, 12, p.Secondary)
		})
		c.Key("demo-dialog")
		s.surface(c, &n.Dialog, false, narrow)
		c.Key("demo-drawer")
		s.surface(c, &n.Drawer, true, narrow)
	case 11:
		section(c, "各卡保有自己的展开值", "展开、加载状态与内容是不同的信息；切页、重挂和宽窄变化不重置。", func() {
			for i, title := range []string{"配置来源与读取版本", "本地说明与较长中文信息卡标题"} {
				c.Key(fmt.Sprintf("card-%d", i))
				mila.InfoCard(c).Children(func() {
					mila.PanelHeader(c, mila.PanelHeaderOptions{Title: title, Narrow: narrow, Status: "本地样例"})
					c.Key("disclosure")
					ui.Collapsible(c, fmt.Sprintf("展开说明 %d", i+1), &n.Cards[i], func() {
						if n.Loading[i] {
							ui.Text(c, "正在读取（合成状态）").Role(ui.RoleStatus)
						}
						if n.Failed[i] {
							ui.Text(c, "读取失败（合成状态）；保留下方本地内容").TextColor(c.Theme().Danger)
						}
						c.Key("card-draft")
						mila.StyleInput(c, ui.TextInput(c, &n.CardDraft[i])).Label(fmt.Sprintf("卡片备注 %d", i+1))
						text(c, "卡片正文保留，收起不会取消任何工作。", 14, p.Secondary)
					})
				})
			}
			text(c, "下方模拟状态只影响第二张卡。", 12, p.Secondary)
			ui.Checkbox(c, &n.Loading[1], "显示局部读取中")
			ui.Checkbox(c, &n.Failed[1], "显示局部读取失败")
		})
	}
}
func (s *State) surface(c *ui.Context, open *bool, drawer, narrow bool) {
	n := &s.Overlays
	title := "本地备注 · 普通对话框"
	if drawer {
		title = "本地说明与长中文标题的侧抽屉面板"
	}
	mila.Surface(c, open, mila.SurfaceOptions{Label: title, Drawer: drawer, Expanded: n.Expanded}, func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: title, Status: "未提交", Narrow: narrow, Expanded: n.Expanded, Expand: func() { n.Expanded = !n.Expanded }, Close: func() { *open = false }})
	}, func() {
		c.Key("surface-draft")
		mila.StyleInput(c, ui.TextInput(c, &n.Draft)).Label("面板本地稿").Placeholder("宽窄切换和关闭后继续")
		c.Key("nested-trigger")
		b := mila.StyleButton(c, ui.Button(c, "打开嵌套说明"), mila.ButtonStyle{}).OnClick(func() { n.Nested = !n.Nested })
		mila.Popover(c, b, &n.Nested, func() {
			ui.Text(c, "内层只解释本地示例；Esc先关闭此层。")
			action(c, "nested-close", "收起嵌套说明", mila.ButtonStyle{}, func() { n.Nested = false })
		})
		for i := range 30 {
			text(c, fmt.Sprintf("%02d · 本地合成正文，用于验证长内容滚动。关闭呈现不代表取消工作，也不会提交当前稿。", i+1), 14, mila.Colors(s.Dark).Secondary)
		}
	}, func() {
		mila.ActionGroup(c).Justify(ui.End).Children(func() {
			action(c, "surface-dismiss", "收起", mila.ButtonStyle{}, func() { *open = false })
			action(c, "surface-intent", "记录本地意图", mila.ButtonStyle{Variant: mila.Primary}, func() { n.Intent = "本地意图：" + n.Draft })
		})
	}, &n.Body)
}
