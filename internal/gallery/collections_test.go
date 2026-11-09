package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestCollectionEvents(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, page := range []int{13, 14} {
			t.Run(fmt.Sprintf("%v-%d", dark, page), func(t *testing.T) {
				s := New()
				s.Page = page
				s.Dark = dark
				d := &s.Collections[page-13]
				focused := false
				tt := ui.NewTester(func(c *ui.Context) { s.View(c); focused = d.List.Handle.Focused(c) }, 1280, 900)
				// Choose by the native list's actual keyboard model, not assigning selection.
				for i := 0; i < len(pageNames)+16 && !focused; i++ {
					tt.Key(0, ui.KeyTab)
				}
				if !focused {
					t.Fatal("list unreachable via Tab")
				}
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyDown)
				if !d.Selected.Has("item-01") {
					t.Fatalf("keyboard choice: %v", d.Selected)
				}
				if page == 14 {
					mustClick(t, tt, "字节数")
					mustClick(t, tt, "字节数")
					if !d.Sort.Descending || !d.Selected.Has("item-01") {
						t.Fatal("sort lost identity")
					}
					// Restore ascending so the chosen duplicate is visible again.
					mustClick(t, tt, "字节数")
				}
				mustClick(t, tt, "下一页")
				if d.Page != 2 || !d.Selected.Has("item-01") {
					t.Fatal("page lost choice")
				}
				mustClick(t, tt, "上一页")
				mustClick(t, tt, "仅文件")
				if !d.Selected.Has("item-01") {
					t.Fatal("filtered-out choice lost")
				}
				mustClick(t, tt, "仅文件")
				if page == 14 {
					r, _ := tt.Find("合成数据表")
					tt.Scroll(r.X+100, r.Y+100, 1300, 0)
					tt.Frame()
				}
				mustClick(t, tt, "操作 item-01")
				shot(t, tt, fmt.Sprintf("collections-%v-%d-menu-open", dark, page))
				mustClick(t, tt, "查看全文 item-01")
				if !strings.HasPrefix(d.Intent, "item-01 · /合成资料/团队-01/") {
					t.Fatal("menu retargeted")
				}
				tt.Key(0, ui.KeyEscape)
				mustClick(t, tt, "模拟刷新失败")
				if !d.Failed || d.Page != 1 || !d.Selected.Has("item-01") || len(d.filtered()) != 12 {
					t.Fatal("failure cleared existing")
				}
				shot(t, tt, fmt.Sprintf("collections-%v-%d-wide-failure", dark, page))
				mustClick(t, tt, "重读本地样本")
				mustClick(t, tt, "总量未知")
				found := false
				for _, x := range tt.Texts() {
					if strings.Contains(x, "已载入 3 · 总量未知") {
						found = true
					}
				}
				if !found {
					t.Fatal("unknown positive loaded total rendered as zero")
				}
				mustClick(t, tt, "更多模式")
				mustClick(t, tt, "加载更多")
				if d.Limit != 6 || !d.Selected.Has("item-01") {
					t.Fatal("append lost selection")
				}
				mustClick(t, tt, "切换每页 3 / 5")
				if d.PageSize != 5 || d.Page != 1 || !d.Selected.Has("item-01") {
					t.Fatal("page size lost state")
				}
				mustClick(t, tt, "搜索集合")
				tt.Type("不存在")
				if d.Query != "不存在" || len(d.filtered()) != 0 {
					t.Fatal("query edit not adopted")
				}
				empty := false
				for _, x := range tt.Texts() {
					if x == "没有匹配项" {
						empty = true
					}
				}
				if !empty {
					t.Fatal("empty not represented")
				}
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Key(0, ui.KeyBackspace)
				tt.SetSize(390, 844)
				tt.Frame()
				shot(t, tt, fmt.Sprintf("collections-%v-%d-narrow", dark, page))
				if page == 14 {
					r, _ := tt.Find("合成数据表")
					tt.Scroll(r.X+50, r.Y+100, 1600, 0)
					tt.Frame()
					r, ok := tt.Find("操作 item-00")
					if !ok || r.X < 0 || r.X+r.W > 390 {
						t.Fatalf("last column not accessible: %+v", r)
					}
					mustClick(t, tt, "操作 item-00")
					mustClick(t, tt, "查看全文 item-00")
					shot(t, tt, fmt.Sprintf("collections-%v-table-narrow-right", dark))
				}
			})
		}
	}
}

func TestTreeKeyboardAndLocalUpdate(t *testing.T) {
	for _, dark := range []bool{true, false} {
		s := New()
		s.Page = 15
		s.Dark = dark
		tt := ui.NewTester(s.View, 1280, 900)
		mustClick(t, tt, "资料 · 目录")
		tt.Key(0, ui.KeyRight)
		if !s.Tree.Roots[0].Open {
			t.Fatal("Right did not expand")
		}
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		if s.Tree.Selected != "docs/readme" {
			t.Fatalf("child selection: %s", s.Tree.Selected)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		if s.Tree.Selected != "src/readme" || !s.Tree.Roots[1].Open {
			t.Fatalf("same-name tree identity %s", s.Tree.Selected)
		}
		mustClick(t, tt, "局部更新资料")
		if !s.Tree.Roots[0].Open || !s.Tree.Roots[1].Open || s.Tree.Selected != "src/readme" {
			t.Fatal("update reset other state")
		}
		mustClick(t, tt, "模拟子树失败")
		mustClick(t, tt, "模拟子树未知")
		if s.Tree.Roots[1].Children[0].ID != "src/readme" {
			t.Fatal("failure removed child")
		}
		shot(t, tt, fmt.Sprintf("tree-%v-wide-error", dark))
		tt.SetSize(390, 844)
		tt.Frame()
		shot(t, tt, fmt.Sprintf("tree-%v-narrow-error", dark))
		mustClick(t, tt, "说明.md · Markdown · 未知")
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyLeft)
		if s.Tree.Roots[1].Open || !s.Tree.Roots[0].Open {
			t.Fatal("Left did not locally collapse")
		}
	}
}

func TestCollectionScrollAndScope(t *testing.T) {
	s := New()
	s.Page = 13
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "更多模式")
	mustClick(t, tt, "加载更多")
	mustClick(t, tt, "加载更多")
	r, _ := tt.Find("合成普通列表")
	tt.Scroll(r.X+40, r.Y+180, 0, 410)
	tt.Frame()
	d := &s.Collections[0]
	first, last := d.List.Visible()
	if first == 0 {
		t.Fatal("real wheel did not leave first row")
	}
	mustClick(t, tt, "模拟刷新失败")
	f, l := d.List.Visible()
	if f != first || l != last {
		t.Fatalf("failure lost viewport: %d,%d -> %d,%d", first, last, f, l)
	}
	s.Page = 14
	tt.Frame()
	mustClick(t, tt, "搜索集合")
	tt.Type("item-08")
	s.Page = 13
	tt.Frame()
	f, l = d.List.Visible()
	if f != first || l != last || d.Query != "" || !d.Failed {
		t.Fatal("other page changed list scope")
	}
	if s.Collections[1].Query != "item-08" {
		t.Fatal("independent query lost")
	}
}
