package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestNameReceiptDoesNotConfirmNewerDraft(t *testing.T) {
	s := New()
	s.Page = 31
	tt := ui.NewTester(s.View, 390, 844)
	tt.Click("编辑名称")
	tt.Click("名称稿")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("已发出的名称")
	tt.Click("保存")
	tt.Click("名称稿")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("等待期间继续编辑的新稿")
	tt.Click("确认保存")
	v := s.Names.value()
	if v.Saved != "已发出的名称" || v.Draft != "等待期间继续编辑的新稿" || v.State != mila.Unsaved {
		t.Fatalf("old receipt must not confirm newer draft: %+v", v)
	}
	shot(t, tt, "name-newer-draft-after-receipt")
}

func TestNameDemoTargetAndWindowIsolation(t *testing.T) {
	s := New()
	s.Page = 31
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Click("编辑名称")
	tt.Click("辅助生成")
	tt.Click("生成结果")
	if s.Names.Proposal == "" || s.Names.value().Saved != "方案讨论" {
		t.Fatal("generation not proposal-only")
	}
	tt.Click("采用到名称稿")
	tt.Click("保存")
	tt.Click("保存失败")
	if s.Names.value().Draft == "方案讨论" || s.Names.value().Saved != "方案讨论" {
		t.Fatal("failure lost draft or changed confirmed name")
	}
	tt.Click("取消编辑")
	tt.Click("sample-b · 方案讨论")
	tt.Click("注入旧生成回包")
	tt.Click("编辑名称")
	tt.Click("生成结果")
	if s.Names.Proposal != "" || s.Names.value().Draft != "方案讨论" {
		t.Fatal("late result crossed target")
	}
	tt.Click("辅助生成")
	tt.Click("取消编辑")
	tt.Click("编辑名称")
	tt.Click("生成结果")
	if s.Names.Proposal != "" {
		t.Fatal("late result crossed window epoch")
	}
}
func TestNameDemoRepresentativeLayouts(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprint(dark, width), func(t *testing.T) {
				s := New()
				s.Page = 31
				s.Dark = dark
				h := 900
				if width == 390 {
					h = 844
				}
				tt := ui.NewTester(s.View, width, h)
				tt.Click("编辑名称")
				tt.Click("名称稿")
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Type("长中文名称稿用于确认窄屏输入与完整表情 👩🏽‍💻")
				tt.Click("保存")
				tt.Click("保存失败")
				shot(t, tt, fmt.Sprintf("name-failure-%v-%d", dark, width))
				tt.Click("辅助生成")
				tt.Click("生成结果")
				shot(t, tt, fmt.Sprintf("name-proposal-%v-%d", dark, width))
				if s.Names.value().Saved != "方案讨论" {
					t.Fatal("layout demo saved without receipt")
				}
			})
		}
	}
}

func TestIndependentPrefixAndConfirmedReceipt(t *testing.T) {
	s := New()
	s.Page = 31
	tt := ui.NewTester(s.View, 390, 844)
	tt.Click("编辑项目前缀")
	tt.Click("独立项目前缀")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("长中文前缀 / ")
	epoch := s.Names.Epoch
	s.Names.open("prefix")
	if s.Names.Epoch != epoch || s.Names.value().Draft != "长中文前缀 / " {
		t.Fatal("repeat open replaced editor")
	}
	tt.Click("保存")
	tt.Click("结果未知")
	tt.Click("请求核对原操作")
	if s.Names.value().Saved != "松" || s.Names.Message == "" {
		t.Fatal("unknown changed saved prefix or failed to expose check")
	}
	tt.Click("确认保存")
	if s.Names.Objects[0].Prefix.Saved != "长中文前缀 / " || s.Names.Objects[1].Prefix.Saved != "竹 / " || s.Names.Objects[0].Name.Saved != "方案讨论" {
		t.Fatal("prefix confirmation leaked")
	}
	tt.Click("取消编辑")
	tt.Click("编辑项目前缀")
	tt.Click("独立项目前缀")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Click("取消编辑")
	tt.Click("编辑项目前缀")
	if s.Names.value().Draft != "长中文前缀 / " {
		t.Fatal("cancel saved empty prefix")
	}
	shot(t, tt, "prefix-narrow")
	tt.Click("取消编辑")
	tt.Click("编辑表情")
	shot(t, tt, "emoji-narrow")
}
