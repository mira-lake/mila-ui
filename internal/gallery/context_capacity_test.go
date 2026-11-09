package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestContextGalleryEvidence(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, width), func(t *testing.T) {
				s := New()
				s.Page = 43
				s.Dark = dark
				h := 900
				if width == 390 {
					h = 844
				}
				tt := ui.NewTester(s.View, width, h)
				mustClick(t, tt, "上下文容量 46.4%")
				tt.Advance(time.Second)
				shot(t, tt, fmt.Sprintf("context-%v-%d-summary", dark, width))
				mustClick(t, tt, "分类明细")
				tt.Advance(time.Second)
				shot(t, tt, fmt.Sprintf("context-%v-%d-categories", dark, width))
				mustClick(t, tt, "消息与工具返回 · ≈100k · 估算 · 占窗 25%")
				tt.Advance(time.Second)
				shot(t, tt, fmt.Sprintf("context-%v-%d-intent", dark, width))
				if s.ContextCapacity.Read.Category != "messages" {
					t.Fatal("category target lost")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Advance(time.Second)
				tt.Key(0, ui.KeyEscape)
			})
		}
	}
}
func TestContextGalleryConditions(t *testing.T) {
	s := New()
	s.Page = 43
	tt := ui.NewTester(s.View, 1280, 900)
	for _, scenario := range contextScenarios {
		d := &s.ContextCapacity
		state := d.Objects[0]
		v := contextSample(0, scenario)
		state.Update(state.Snapshot().Ref, v)
		d.Scenario = scenario
		tt.Frame()
		label := "上下文容量 " + v.Percent
		if v.Percent == "" {
			label = "上下文容量 未知"
		}
		mustClick(t, tt, label)
		tt.Advance(time.Second)
		if !tt.HasText(v.Body) {
			t.Fatalf("body availability missing: %s", scenario)
		}
		if scenario == "最近请求／部分／旧源" && !tt.HasText(v.Detail) {
			t.Fatal("request scope missing")
		}
		before := len(d.Events)
		_ = tt.Click("查看完整上下文")
		if scenario == "只统计无正文" || scenario == "无阅读能力" {
			if len(d.Events) != before {
				t.Fatal("nil read emitted")
			}
		} else {
			tt.Key(0, ui.KeyEscape)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
	}
	mustClick(t, tt, "会话 B")
	if s.ContextCapacity.Selected != 1 {
		t.Fatal("object not switched")
	}
	mustClick(t, tt, "核对上次阅读归属")
	if s.ContextCapacity.Last != "拒绝把旧阅读意图投给当前对象" {
		t.Fatal("old intent rebound")
	}
	if len(pageNames) < 44 || pageNames[43] != "上下文容量与分类" {
		t.Fatal("lost previous gallery entries")
	}
}
