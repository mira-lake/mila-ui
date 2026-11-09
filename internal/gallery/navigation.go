package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type navigationState struct {
	Menus                     map[string]*menuOpen
	Query, Selected           string
	Confirmations             int
	Loading, Failed, Disabled bool
	Segment                   int
	Filters                   [3]bool
	Tab                       int
	Draft                     [3]string
	Position                  [3]ui.ScrollState
	Objects                   []demoObject
	Intent                    string
	LongMenu                  bool
}
type menuOpen struct{ Button, Context bool }
type demoObject struct {
	ID, Title string
	Pinned    bool
}

func newNavigation() navigationState {
	return navigationState{Menus: map[string]*menuOpen{"object-a": {}, "object-b": {}}, Selected: "item-a", Objects: []demoObject{{"object-a", "文档草案", true}, {"object-b", "文档草案", false}}}
}

var searchItems = []mila.SearchOption{{ID: "item-a", Label: "本地示例 Alpha", Group: "本地"}, {ID: "item-b", Label: "用于验证超长中文名称换行与确认身份的本地选项 Beta", Group: "本地"}, {ID: "item-c", Label: "Example with a long resource name Gamma", Group: "合成目录"}, {ID: "item-d", Label: "本地示例 Alpha", Group: "合成目录"}}

func (s *State) navigation(c *ui.Context) {
	n := &s.Navigation
	p := mila.Colors(s.Dark)
	ui.Column(c).Gap(8).Children(func() {
		text(c, fmt.Sprintf("COMPONENT / %02d", s.Page+1), 12, p.Brand)
		ui.Text(c, pageNames[s.Page]).FontSize(mila.FontTitle).FontWeight(600)
	})
	switch s.Page {
	case 5:
		section(c, "搜索并明确选择", "查询与当前值分开。方向键浏览，Enter确认；Esc取消保留当前值。", func() {
			label := "目录外合法值"
			for _, o := range searchItems {
				if o.ID == n.Selected {
					label = o.Label
				}
			}
			text(c, "当前值："+label+" · "+n.Selected, 14, c.Theme().Text)
			errText := ""
			if n.Failed {
				errText = "本地合成错误；可关闭失败状态重试"
			}
			c.Key("resource-search")
			_, id, ok := mila.SearchSelect(c, &n.Query, n.Selected, searchItems, mila.SearchOptions{Label: "搜索候选", Loading: n.Loading, Disabled: n.Disabled, Error: errText})
			if ok {
				n.Selected = id
				n.Confirmations++
			}
			mila.ActionGroup(c).Children(func() {
				action(c, "clear-query", "清空搜索", mila.ButtonStyle{}, func() { n.Query = "" })
				action(c, "outside", "目录外当前值", mila.ButtonStyle{}, func() { n.Selected = "outside" })
			})
			text(c, fmt.Sprintf("确认事件：%d · 查询：%s", n.Confirmations, n.Query), 12, p.Secondary)
			ui.Checkbox(c, &n.Disabled, "禁用搜索")
			ui.Checkbox(c, &n.Loading, "读取中（合成状态）")
			ui.Checkbox(c, &n.Failed, "目录读取失败（合成状态）")
		})
		code(c, "_, id, chosen := mila.SearchSelect(c, &query, currentID, options, opts)\nif chosen { currentID = id }")
	case 6:
		section(c, "单选式分段", "同一组只选一个显示方式；原生radio组，方向键切换。长标签在窄容器换行。", func() {
			c.Key("display-mode")
			seg := ui.SegmentedBase(c, &n.Segment, 3)
			seg.Track.Wrap().Gap(4).Label("显示方式").Children(func() {
				for i, label := range []string{"列表", "详细信息与较长标签", "不可用"} {
					mila.StyleChoice(c, seg.Segment(i), n.Segment == i).Disabled(i == 2).Label(label).Children(func() { ui.Text(c, label) })
				}
			})
			text(c, fmt.Sprintf("显示方式：%d", n.Segment), 12, p.Secondary)
		})
		section(c, "独立过滤", "每个pressed按钮独立开关，可同时选中；Tab逐个移动，Space切换。", func() {
			mila.ActionGroup(c).Children(func() {
				for i, label := range []string{"仅已收藏", "仅本地可用", "不可用过滤"} {
					c.Key(label)
					ui.Toggle(c, &n.Filters[i], label).Disabled(i == 2)
				}
			})
			text(c, fmt.Sprintf("过滤状态：%v", n.Filters), 12, p.Secondary)
		})
	case 7:
		section(c, "本地页签", "箭头、Home、End导航，跳过禁用项。每页有独立输入和滚动位置。", func() {
			c.Key("local-tabs")
			tabs := ui.TabsBase(c, &n.Tab, 3)
			tabs.List.Wrap().Gap(4).Label("本地内容页").Children(func() {
				for i, label := range []string{"概览", "较长名称的本地记录页", "禁用页"} {
					mila.StyleChoice(c, tabs.Tab(i), n.Tab == i).Disabled(i == 2).Label(label).Children(func() { ui.Text(c, label) })
				}
			})
			c.Key(fmt.Sprintf("tab-panel-%d", n.Tab))
			ui.Column(c).Role(ui.RoleRegion).Label(fmt.Sprintf("内容页%d", n.Tab)).Gap(12).Children(func() {
				c.Key("page-draft")
				mila.StyleInput(c, ui.TextInput(c, &n.Draft[n.Tab])).Label("本页输入").Placeholder("输入后切页再回来")
				ui.Scroll(c).Height(190).TrackScroll(&n.Position[n.Tab]).Children(func() {
					for i := range 25 {
						ui.Text(c, fmt.Sprintf("本地页%d · 记录 %02d", n.Tab, i+1)).Padding(8)
					}
				})
			})
		})
	case 8:
		section(c, "对象上的动作", "右键或Shift+F10打开上下文菜单；也可用动作按钮。仅记录稳定ID的意图。", func() {
			for _, obj := range n.Objects {
				c.Key(obj.ID)
				ui.Column(c).Gap(8).Padding(12).Border(1, c.Theme().Border).Radius(6).Children(func() {
					row := ui.Row(c).Focusable().Label("对象 " + obj.ID).Gap(12).AlignItems(ui.Center)
					row.Children(func() {
						ui.Text(c, obj.Title+" · "+obj.ID).Grow(1).MinWidth(0)
						c.Key("object-menu-" + obj.ID)
						menu := ui.MenuBase(c, &n.Menus[obj.ID].Button)
						mila.StyleButton(c, menu.Trigger, mila.ButtonStyle{}).Label("动作 " + obj.ID).Children(func() { ui.Text(c, "动作 "+obj.ID) })
						n.objectMenu(c, menu, obj.ID)
					})
					n.objectMenu(c, ui.ContextMenuBase(c, row, &n.Menus[obj.ID].Context), obj.ID)
				})
			}
			ui.Checkbox(c, &n.LongMenu, "展开长菜单样例")
			text(c, "动作意图："+n.Intent, 14, p.Secondary)
		})
		code(c, "menu := ui.MenuBase(c, &open)\nmila.StyleButton(c, menu.Trigger, style)\nmenu.Popup(func(panel ui.Element) {\n    mila.StyleMenuPanel(c, panel)\n    // native items → originalObjectID\n})")
	}
}
func (n *navigationState) objectMenu(c *ui.Context, m ui.MenuParts, id string) {
	idx := -1
	for i := range n.Objects {
		if n.Objects[i].ID == id {
			idx = i
		}
	}
	if idx < 0 {
		return
	}
	item := func(label string, disabled, danger bool) ui.Element {
		x := mila.StyleMenuItem(c, m.Item()).Label(label).Disabled(disabled)
		if danger && !x.Highlighted() {
			x.TextColor(c.Theme().Danger)
		}
		x.Children(func() { ui.Text(c, label).MinWidth(0).Grow(1).SingleLine() })
		return x
	}
	m.Popup(func(panel ui.Element) {
		mila.StyleMenuPanel(c, panel)
		if item("记录打开意图", false, false).Clicked() {
			n.Intent = "open:" + id
		}
		pin := mila.StyleMenuItem(c, m.CheckItem(n.Objects[idx].Pinned)).Label("收藏此对象")
		pin.Children(func() {
			label := "收藏此对象"
			if n.Objects[idx].Pinned {
				label = "✓ " + label
			}
			ui.Text(c, label).SingleLine()
		})
		if pin.Clicked() {
			n.Objects[idx].Pinned = !n.Objects[idx].Pinned
			n.Intent = "pin:" + id
		}
		more := mila.StyleMenuItem(c, m.SubmenuItem()).Label("更多动作").Children(func() { ui.Text(c, "更多动作 ›").SingleLine() })
		m.Submenu(more, func(panel ui.Element) {
			mila.StyleMenuPanel(c, panel)
			if item("记录复制意图", false, false).Clicked() {
				n.Intent = "copy:" + id
			}
			target := mila.StyleMenuItem(c, m.SubmenuItem()).Label("选择目标").Children(func() { ui.Text(c, "选择目标 ›").SingleLine() })
			m.Submenu(target, func(panel ui.Element) {
				mila.StyleMenuPanel(c, panel)
				for _, target := range []string{"合成目标A", "合成目标B"} {
					if item(target, false, false).Clicked() {
						n.Intent = "target:" + id + ":" + target
					}
				}
			})
		})
		ui.Box(c).Height(1).Margin(4).Background(c.Theme().Border)
		item("不可用动作", true, false)
		ui.Text(c, "未提供执行器").FontSize(11).Padding(0, 10).TextColor(c.Theme().TextMuted)
		if item("移除示例对象（仅记录）", false, true).Clicked() {
			n.Intent = "remove:" + id
		}
		if n.LongMenu {
			for i := range 30 {
				if item(fmt.Sprintf("长菜单记录 %02d · 用于验证边界与滚动", i+1), false, false).Clicked() {
					n.Intent = fmt.Sprintf("long%d:%s", i, id)
				}
			}
		}
	})
}
