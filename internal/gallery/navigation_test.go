package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
	"time"
)

func mustClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}
func TestNavigationSizesThemes(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			for page := 5; page <= 8; page++ {
				t.Run(fmt.Sprintf("%v-%d-%d", dark, w, page), func(t *testing.T) {
					s := New()
					s.Dark = dark
					s.Page = page
					h := 900
					if w == 390 {
						h = 844
					}
					tt := ui.NewTester(s.View, w, h)
					name := fmt.Sprintf("nav%d-dark%v-%d", page, dark, w)
					shot(t, tt, name)
					switch page {
					case 5:
						mustClick(t, tt, "搜索候选")
						tt.Type("找不到")
						shot(t, tt, name+"-empty")
						tt.Key(ui.Cmd, ui.KeyA)
						tt.Type("Beta")
						shot(t, tt, name+"-long")
						if s.Navigation.Selected != "item-a" {
							t.Fatal("query committed")
						}
						tt.Key(0, ui.KeyEscape)
						mustClick(t, tt, "清空搜索")
						if s.Navigation.Query != "" || s.Navigation.Selected != "item-a" {
							t.Fatal("clear query changed current value")
						}
						for _, label := range []string{"读取中（合成状态）", "目录读取失败（合成状态）"} {
							mustClick(t, tt, label)
							mustClick(t, tt, "搜索候选")
							if label == "读取中（合成状态）" && !tt.HasText("正在读取目录…") {
								t.Fatal("missing loading status")
							}
							if label == "目录读取失败（合成状态）" && !tt.HasText("目录读取失败：本地合成错误；可关闭失败状态重试") {
								t.Fatal("missing error status")
							}
							tt.Key(0, ui.KeyEnter)
							if s.Navigation.Selected != "item-a" || s.Navigation.Confirmations != 0 {
								t.Fatal("status committed")
							}
							tt.Key(0, ui.KeyEscape)
							mustClick(t, tt, label)
						}
					case 6:
						mustClick(t, tt, "列表")
						tt.Key(0, ui.KeyRight)
						if s.Navigation.Segment != 1 {
							t.Fatal("segment arrow")
						}
						tt.Key(0, ui.KeyRight)
						if s.Navigation.Segment == 2 {
							t.Fatal("disabled segment selected")
						}
						mustClick(t, tt, "仅已收藏")
						tt.Key(0, ui.KeySpace)
						if s.Navigation.Filters[0] {
							t.Fatal("toggle keyboard")
						}
						mustClick(t, tt, "仅已收藏")
						mustClick(t, tt, "仅本地可用")
						if !s.Navigation.Filters[0] || !s.Navigation.Filters[1] {
							t.Fatal("filters exclusive")
						}
					case 7:
						mustClick(t, tt, "本页输入")
						tt.Type("第一页现场")
						r, _ := tt.Find("本地页0 · 记录 03")
						tt.Scroll(r.X+20, r.Y+5, 0, 250)
						tt.Frame()
						old := s.Navigation.Position[0]
						if old.Y <= 0 {
							t.Fatal("tab scroll did not move")
						}
						mustClick(t, tt, "概览")
						tt.Key(0, ui.KeyRight)
						if s.Navigation.Tab != 1 {
							t.Fatal("tab arrow")
						}
						mustClick(t, tt, "本页输入")
						tt.Type("第二页现场")
						mustClick(t, tt, "较长名称的本地记录页")
						tt.Key(0, ui.KeyEnd)
						if s.Navigation.Tab != 1 {
							t.Fatal("disabled tab selected")
						}
						tt.Key(0, ui.KeyHome)
						if s.Navigation.Draft[0] != "第一页现场" || s.Navigation.Draft[1] != "第二页现场" || s.Navigation.Position[0].Y != old.Y {
							t.Fatal("tab local state lost")
						}
					case 8:
						mustClick(t, tt, "动作 object-a")
						shot(t, tt, name+"-menu")
						tt.Key(0, ui.KeyHome)
						tt.Key(0, ui.KeyDown)
						tt.Key(0, ui.KeyDown)
						tt.Key(0, ui.KeyRight)
						if !tt.HasText("记录复制意图") {
							t.Fatal("submenu keyboard")
						}
						tt.Key(0, ui.KeyDown)
						tt.Key(0, ui.KeyRight)
						if !tt.HasText("合成目标A") {
							t.Fatal("nested submenu")
						}
						shot(t, tt, name+"-submenu")
						tt.Key(0, ui.KeyEscape)
						if tt.HasText("合成目标A") || !tt.HasText("记录复制意图") {
							t.Fatalf("escape did not close one level: %v", tt.Texts())
						}
						tt.Key(0, ui.KeyEscape)
						if tt.HasText("记录复制意图") || !tt.HasText("记录打开意图") {
							t.Fatal("escape did not close second level")
						}
						tt.Key(0, ui.KeyEscape)
						if !tt.Focused("动作 object-a") {
							t.Fatal("menu focus not returned")
						}
						mustClick(t, tt, "动作 object-a")
						// A different object/title order arriving while the menu is open must not retarget it.
						s.Navigation.Objects[0], s.Navigation.Objects[1] = s.Navigation.Objects[1], s.Navigation.Objects[0]
						tt.Frame()
						if err := tt.Click("记录打开意图"); err != nil {
							t.Fatal(err)
						}
						if s.Navigation.Intent != "open:object-a" {
							t.Fatalf("wrong object %s", s.Navigation.Intent)
						}
						mustClick(t, tt, "动作 object-b")
						tt.ClickAt(4, 4)
						if tt.HasText("记录打开意图") {
							t.Fatal("outside press did not close")
						}
						if err := tt.RightClick("对象 object-b"); err != nil {
							t.Fatal(err)
						}
						mustClick(t, tt, "更多动作")
						if err := tt.Click("记录复制意图"); err != nil {
							t.Fatal(err)
						}
						if s.Navigation.Intent != "copy:object-b" {
							t.Fatal("context object identity")
						}
						tt.Key(ui.Shift, ui.KeyF10)
						if !tt.HasText("记录打开意图") {
							t.Fatal("keyboard context menu did not open")
						}
						tt.Key(0, ui.KeyHome)
						tt.Key(0, ui.KeyEnter)
						if s.Navigation.Intent != "open:object-b" {
							t.Fatal("keyboard context targeted wrong object")
						}

						mustClick(t, tt, "展开长菜单样例")
						mustClick(t, tt, "动作 object-b")
						tt.Key(0, ui.KeyEnd)
						tt.Advance(time.Second)
						shot(t, tt, name+"-long-menu")
						tt.Key(0, ui.KeyEnter)
						if s.Navigation.Intent != "long29:object-b" {
							t.Fatal("long menu end not reachable")
						}
					}
					shot(t, tt, name+"-after")
					if page == 6 {
						s.Page = 5
						tt.Frame()
						s.Page = 6
						tt.Frame()
						if !s.Navigation.Filters[0] || !s.Navigation.Filters[1] {
							t.Fatal("filters lost across navigation")
						}
					}

				})
			}
		}
	}
}

func TestMenuEdgeAndShortViewport(t *testing.T) {
	s := New()
	n := &s.Navigation
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Column(c).Fill().Justify(ui.End).AlignItems(ui.End).Padding(12).Children(func() {
			m := ui.MenuBase(c, &n.Menus["object-a"].Button)
			mila.StyleButton(c, m.Trigger, mila.ButtonStyle{}).Label("边缘菜单").Children(func() { ui.Text(c, "边缘菜单") })
			n.objectMenu(c, m, "object-a")
		})
	}, 390, 260)
	mustClick(t, tt, "边缘菜单")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	for _, label := range []string{"更多动作", "选择目标", "合成目标A", "合成目标B"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 390 || r.Y+r.H > 260 {
			t.Fatalf("edge clipped %s %+v", label, r)
		}
	}
	shot(t, tt, "menu-edge-short")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("边缘菜单") {
		t.Fatal("edge menu lost focus")
	}
}
