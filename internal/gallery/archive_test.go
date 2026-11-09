package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestArchiveRowActionAlignment(t *testing.T) {
	for _, width := range []int{1280, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			s.Page = 34
			s.Dark = width == 1280
			height := 900
			if width == 390 {
				height = 844
			}
			tt := ui.NewTester(s.View, width, height)
			rowTitle, titleOK := tt.Find("合成研究")
			menu, menuOK := tt.Find("归档操作 archive-0-0")
			list, listOK := tt.Find("归档条目")
			if !titleOK || !menuOK || !listOK || menu.Y > rowTitle.Y+rowTitle.H || menu.X < list.X+list.W/2 {
				t.Fatalf("row action must sit at the right of its title: title=%+v menu=%+v list=%+v", rowTitle, menu, list)
			}
			shot(t, tt, fmt.Sprintf("archive-row-actions-%d", width))
		})
	}
}

func TestArchiveOriginalTargetAndResults(t *testing.T) {
	s := New()
	s.Page = 34
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "合成研究 · 项目 A · 原生归档 · 合成程序甲")
	mustClick(t, tt, "归档操作 archive-0-1")
	mustClick(t, tt, "只读阅读")
	if !s.Archive.Views[0].Selected.Has("archive-0-0") {
		t.Fatal("row menu changed independent selection")
	}
	if s.Archive.Intent != "只读阅读:archive-0-1" || len(s.Archive.Parts) != 0 {
		t.Fatal("reading executed lifecycle or wrong target")
	}
	mustClick(t, tt, "归档操作 archive-0-0")
	mustClick(t, tt, "原生归档")
	if len(s.Archive.Parts) != 0 {
		t.Fatal("first activation dispatched")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "归档操作 archive-0-0")
	mustClick(t, tt, "原生归档")
	mustClick(t, tt, "确认原生归档")
	if s.Archive.Calls["原生归档:archive-0-0"] != 1 {
		t.Fatal("original native intent missing")
	}
	mustClick(t, tt, "手动回包：部分")
	if s.Archive.Parts[0].State != mila.LifecycleSucceeded || s.Archive.Parts[1].State != mila.LifecycleFailed {
		t.Fatal("partial lost original success")
	}
	mustClick(t, tt, "仅补本地记录")
	if s.Archive.Calls["local:archive-0-0"] != 1 || s.Archive.Calls["原生归档:archive-0-0"] != 1 {
		t.Fatal("retry repeated primary")
	}
	snapshot := s.Archive.Snapshot
	mustClick(t, tt, "关闭面板")
	mustClick(t, tt, "搜索归档")
	tt.Type("不存在")
	if !tt.HasText("没有匹配项") {
		t.Fatal("query did not filter")
	}
	mustClick(t, tt, "项目归档")
	if s.Archive.Views[0].Query != "不存在" || s.Archive.Views[1].Query != "" {
		t.Fatal("queries leaked across tabs")
	}
	mustClick(t, tt, "归档操作 archive-1-1")
	mustClick(t, tt, "只读阅读")
	if s.Archive.Intent != "只读阅读:archive-1-1" || s.Archive.Snapshot != snapshot {
		t.Fatal("browse relabeled result")
	}
	mustClick(t, tt, "查看原操作结果")
	mustClick(t, tt, "手动回包：未知")
	mustClick(t, tt, "核对原操作")
	if s.Archive.Intent != "check:archive-0-0" || s.Archive.Calls["原生归档:archive-0-0"] != 1 {
		t.Fatal("unknown repeated native or checked current browse target")
	}
	mustClick(t, tt, "关闭面板")
	mustClick(t, tt, "会话归档")
	if s.Archive.Views[0].Query != "不存在" {
		t.Fatal("query lost on return")
	}
	mustClick(t, tt, "搜索归档")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	mustClick(t, tt, "模拟读取失败")
	if !tt.HasText("保留已有内容") || !tt.HasText("合成研究") {
		t.Fatal("failure cleared old rows")
	}
	mustClick(t, tt, "归档操作 archive-0-0")
	before := s.Archive.Calls["原生归档:archive-0-0"]
	tt.Click("原生归档")
	tt.Key(0, ui.KeyEnter)
	if s.Archive.Calls["原生归档:archive-0-0"] != before {
		t.Fatal("unknown allowed duplicate original intent")
	}
}

func TestArchivePagingAndIndependentScroll(t *testing.T) {
	s := New()
	s.Page = 34
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "下一页")
	if s.Archive.Views[0].Page != 2 || !tt.HasText("用于验证长中文名称") {
		t.Fatal("page did not adopt next local rows")
	}
	mustClick(t, tt, "上一页")
	mustClick(t, tt, "加载更多模式")
	mustClick(t, tt, "加载更多")
	mustClick(t, tt, "加载更多")
	if s.Archive.Views[0].Limit != 6 {
		t.Fatal("more did not append local rows")
	}
	tt.Scroll(900, 490, 0, 360)
	tt.Frame()
	top, _ := s.Archive.Views[0].List.Visible()
	if top == 0 {
		t.Fatal("scroll did not move beyond first row")
	}
	mustClick(t, tt, "项目归档")
	mustClick(t, tt, "下一页")
	mustClick(t, tt, "会话归档")
	got, _ := s.Archive.Views[0].List.Visible()
	if got != top || s.Archive.Views[0].Limit != 6 {
		t.Fatalf("list position changed: %d -> %d", top, got)
	}
}

func TestArchiveRestoreAndProjectUnlinkIntents(t *testing.T) {
	s := New()
	s.Page = 34
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "归档操作 archive-0-1")
	mustClick(t, tt, "恢复记录")
	if s.Archive.Target != "archive-0-1" || s.Archive.Calls["恢复记录:archive-0-1"] != 1 {
		t.Fatal("pure list restore changed target")
	}
	mustClick(t, tt, "手动回包：未知")
	if len(s.Archive.Views[0].Rows) != 7 {
		t.Fatal("unknown prematurely cleared archive mark")
	}
	mustClick(t, tt, "关闭面板")
	mustClick(t, tt, "项目归档")
	mustClick(t, tt, "归档操作 archive-1-1")
	mustClick(t, tt, "删除项目关联")
	if s.Archive.Target != "archive-0-1" {
		t.Fatal("first unlink activation dispatched")
	}
	mustClick(t, tt, "确认解除项目关联")
	if s.Archive.Target != "archive-1-1" || len(s.Archive.Views[0].Rows) != 7 {
		t.Fatal("project unlink affected sessions")
	}
}
