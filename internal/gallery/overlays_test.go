package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestOverlayFlow(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, width), func(t *testing.T) {
				s := New()
				s.Dark = dark
				s.Page = 10
				height := 900
				if width == 390 {
					height = 844
				}
				tt := ui.NewTester(s.View, width, height)
				for _, trigger := range []string{"打开对话框", "打开侧抽屉"} {
					mustClick(t, tt, trigger)
					x := float32(width) / 2
					if trigger == "打开侧抽屉" {
						x = float32(width) - 180
					}
					tt.Scroll(x, 400, 0, -10000)
					tt.Frame()
					mustClick(t, tt, "面板本地稿")
					tt.Type("保留的本地稿")
					mustClick(t, tt, "打开嵌套说明")
					shot(t, tt, fmt.Sprintf("overlay-%v-%d-%s", dark, width, trigger))
					tt.Key(0, ui.KeyTab)
					if tt.Focused(trigger) {
						t.Fatal("focus escaped modal")
					}
					tt.Key(0, ui.KeyEscape)
					if s.Overlays.Nested || (!s.Overlays.Dialog && !s.Overlays.Drawer) {
						t.Fatal("Esc did not dismiss only top layer")
					}
					if !tt.Focused("打开嵌套说明") {
						t.Fatal("nested focus not restored")
					}
					mustClick(t, tt, "面板本地稿")
					tt.Scroll(x, 400, 0, 380)
					tt.Frame()
					old := s.Overlays.Body.Y
					if old <= 0 {
						t.Fatal("body did not scroll")
					}
					tt.SetSize(390, 844)
					tt.Frame()
					tt.SetSize(1280, 900)
					tt.Frame()
					if s.Overlays.Body.Y != old || s.Overlays.Draft == "" {
						t.Fatalf("resize lost local state: %f -> %f", old, s.Overlays.Body.Y)
					}
					tt.SetSize(width, height)
					tt.Frame()
					r, ok := tt.Find("记录本地意图")
					if !ok || r.Y < 0 || r.Y+r.H > float32(height) || r.X+r.W > float32(width) {
						t.Fatalf("footer outside viewport: %+v", r)
					}
					shot(t, tt, fmt.Sprintf("footer-%v-%d-%s", dark, width, trigger))
					mustClick(t, tt, "记录本地意图")
					mustClick(t, tt, "放大面板")
					mustClick(t, tt, "恢复面板")
					tt.Key(0, ui.KeyEscape)
					if !tt.Focused(trigger) {
						t.Fatal("outer focus not restored")
					}
					draft := s.Overlays.Draft
					mustClick(t, tt, trigger)
					if s.Overlays.Draft != draft {
						t.Fatal("dismiss lost draft")
					}
					tt.Key(0, ui.KeyEscape)
				}
				s.Page = 9
				tt.Frame()
				mustClick(t, tt, "打开交互浮层")
				mustClick(t, tt, "浮层备注")
				tt.Type("备注")
				mustClick(t, tt, "记录备注意图")
				tt.Key(0, ui.KeyEscape)
				if s.Overlays.Pop || !tt.Focused("打开交互浮层") {
					t.Fatal("popover Esc/focus")
				}
				mustClick(t, tt, "打开交互浮层")
				tt.ClickAt(3, 3)
				if s.Overlays.Pop || s.Overlays.PopDraft != "备注" {
					t.Fatal("outside dismissal/data")
				}
				s.Page = 11
				tt.Frame()
				mustClick(t, tt, "展开说明 1")
				tt.Advance(time.Second)
				mustClick(t, tt, "卡片备注 1")
				tt.Type("卡片稿")
				mustClick(t, tt, "展开说明 2")
				tt.Advance(time.Second)
				if !s.Overlays.Cards[0] || !s.Overlays.Cards[1] {
					t.Fatal("cards not independent")
				}
				mustClick(t, tt, "展开说明 1")
				tt.Advance(time.Second)
				if tt.Focused("卡片备注 1") {
					t.Fatal("hidden content holds focus")
				}
				for range 6 {
					mustClick(t, tt, "展开说明 1")
				}
				tt.Advance(time.Second)
				s.Page = 0
				tt.Frame()
				s.Page = 11
				tt.Frame()
				tt.SetSize(390, 844)
				tt.Frame()
				if s.Overlays.Cards[0] || !s.Overlays.Cards[1] || s.Overlays.CardDraft[0] != "卡片稿" {
					t.Fatal("disclosure remount lost meaning")
				}
			})
		}
	}
}

func TestDisclosureStatusBelongsToItsCard(t *testing.T) {
	s := New()
	s.Page = 11
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "展开说明 1")
	mustClick(t, tt, "展开说明 2")
	tt.Advance(time.Second)
	mustClick(t, tt, "卡片备注 1")
	tt.Type("第一卡仍可编辑")
	mustClick(t, tt, "显示局部读取失败")
	mustClick(t, tt, "显示局部读取中")
	errorCount, loadingCount := 0, 0
	for _, text := range tt.Texts() {
		if text == "读取失败（合成状态）；保留下方本地内容" {
			errorCount++
		}
		if text == "正在读取（合成状态）" {
			loadingCount++
		}
	}
	if errorCount != 1 || loadingCount != 1 {
		t.Fatalf("one card's status leaked: errors=%d loading=%d", errorCount, loadingCount)
	}
	if s.Overlays.CardDraft[0] != "第一卡仍可编辑" || !s.Overlays.Cards[0] || !s.Overlays.Cards[1] {
		t.Fatal("second-card status changed the first card's content or expansion")
	}
	shot(t, tt, "independent-card-status")
}
