package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSessionGallerySizesThemes(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			for _, page := range []int{29, 30} {
				t.Run(fmt.Sprintf("%v-%d-%d", dark, w, page), func(t *testing.T) {
					s := New()
					s.Dark = dark
					s.Page = page
					h := 900
					if w == 390 {
						h = 844
					}
					tt := ui.NewTester(s.View, w, h)
					name := fmt.Sprintf("sessions-%d-%v-%d", page, dark, w)
					shot(t, tt, name)
					if page == 30 {
						mustClick(t, tt, "行菜单 b")
						shot(t, tt, name+"-menu")
						tt.Key(0, ui.KeyEnd)
						tt.Key(0, ui.KeyUp)
						tt.Key(0, ui.KeyEnter)
						if s.Sessions.Calls != 0 {
							t.Fatal("first confirm fired")
						}
						shot(t, tt, name+"-armed")
						tt.Key(0, ui.KeyEscape)
					} else {
						old := s.Sessions.Current
						mustClick(t, tt, "反转调用方顺序")
						mustClick(t, tt, "注入晚到状态")
						if s.Sessions.Current != old {
							t.Fatal("update stole selection")
						}
						mustClick(t, tt, "显示子会话树")
						shot(t, tt, name+"-tree")
					}
				})
			}
		}
	}
}

func TestSessionFilteringScopeAndUnknownReceipt(t *testing.T) {
	s := New()
	s.Page = 29
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "全部列表 / 更多 · 本地可用 5")
	if s.Sessions.Limit != 0 {
		t.Fatal("more did not reveal local full list")
	}
	mustClick(t, tt, "未读")
	if !tt.HasText("同名会话") || tt.HasText("普通分叉保留平铺") {
		t.Fatal("caller unread filtering incorrect")
	}
	old := s.Sessions.Current
	mustClick(t, tt, "打开搜索")
	tt.Type("不存在的标题")
	if !tt.HasText("用于验证当前占位与父来源可达的较长中文子会话名称") || s.Sessions.Current != old {
		t.Fatal("query displaced current")
	}
	mustClick(t, tt, "关闭搜索")
	mustClick(t, tt, "打开搜索")
	if s.Sessions.Search.Query != "不存在的标题" {
		t.Fatal("query lost")
	}
	s.Page = 30
	tt.Frame()
	mustClick(t, tt, "注入未知回执")
	mustClick(t, tt, "行菜单 b")
	if s.Sessions.Calls != 0 || !tt.HasText("合成未知：等待核对原操作；不会自动重发") {
		t.Fatal("unknown retried or vanished")
	}
	tt.SetSize(390, 260)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if s.Sessions.Intent != "details:b" {
		t.Fatalf("short menu last action unreachable: %s", s.Sessions.Intent)
	}
}
