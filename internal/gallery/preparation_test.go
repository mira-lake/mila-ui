package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestPreparationReadableContext(t *testing.T) {
	for _, width := range []int{1280, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			s.Page = 33
			s.Dark = width == 1280
			height := 900
			if width == 390 {
				height = 844
			}
			tt := ui.NewTester(s.View, width, height)
			if !tt.HasText("Studio 家族") || !tt.HasText("Guide · Research 家族") || tt.HasText("guide-a") || tt.HasText("account-a") {
				t.Fatal("expected readable context without mandatory internal IDs")
			}
			shot(t, tt, fmt.Sprintf("preparation-readable-%d", width))
		})
	}
}

func TestPreparationGalleryManualTargetReplies(t *testing.T) {
	s := New()
	s.Page = 33
	n := &s.Preparation
	tt := ui.NewTester(s.View, 1280, 900)
	if n.Current[0].ID != "orbit" {
		t.Fatal("known default not immediate")
	}
	if err := tt.Click("刷新程序"); err != nil {
		t.Fatal(err)
	}
	if !n.Loading || !n.Pending {
		t.Fatal("refresh not requested")
	}
	// Scroll the real gallery to its caller's manual reply controls.
	tt.Scroll(1200, 750, 0, 1600)
	tt.Frame()
	if err := tt.Click("未来默认改为 prism"); err != nil {
		t.Fatal(err)
	}
	if n.Current[0].ID != "orbit" || n.Default != "prism" {
		t.Fatal("future default replaced current")
	}
	if err := tt.Click("显选非常用程序"); err != nil {
		t.Fatal(err)
	}
	if n.Current[0].ID != "prism" || n.Confirmations != 1 {
		t.Fatal("explicit noncommon selection failed")
	}
	if err := tt.Click("切换合成目标"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("送达手动回包"); err != nil {
		t.Fatal(err)
	}
	if n.Intent != "忽略旧目标回包" || n.Current[0].ID != "prism" {
		t.Fatal("late reply crossed target")
	}
	tt.Click("移除非常用候选，保留当前值")
	tt.Click("模拟读取失败")
	if n.Current[0].ID != "prism" {
		t.Fatal("failure removed current")
	}
}
