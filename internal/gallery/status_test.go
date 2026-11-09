package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestStatusBindingEvents(t *testing.T) {
	s := New()
	s.Page = 16
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Key(0, ui.KeyF6)
	if s.Status.Hits != 1 {
		t.Fatal("F6 did not invoke local action")
	}
	mustClick(t, tt, "换绑 F6 / F7")
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "F7") {
		t.Fatal("visible binding did not follow rebind")
	}
	tt.Key(0, ui.KeyF6)
	tt.Key(0, ui.KeyF7)
	if s.Status.Hits != 2 {
		t.Fatal("old binding active or new binding failed")
	}
	mustClick(t, tt, "取消分配")
	tt.Key(0, ui.KeyF7)
	if s.Status.Hits != 2 || !strings.Contains(strings.Join(tt.Texts(), "\n"), "未分配") {
		t.Fatal("unassigned binding still active")
	}
	mustClick(t, tt, "本地计数动作")
	if s.Status.Hits != 3 {
		t.Fatal("button and key do not share action")
	}
	s.Page = 17
	tt.Frame()
	tt.Key(0, ui.KeyF6)
	if s.Status.Hits != 3 {
		t.Fatal("hidden page retained shortcut")
	}
}

func TestCapacityTaskEvents(t *testing.T) {
	s := New()
	s.Page = 17
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "占用设为0")
	if _, ok := tt.Find("占用 0 / 100 MiB · 剩余 100 MiB"); !ok {
		t.Fatal("known zero disappeared")
	}
	mustClick(t, tt, "总量已知 / 未知 / 0")
	mustClick(t, tt, "占用增加10")
	if s.Status.Amount != 0 {
		t.Fatal("unknown denominator corrupted known occupancy")
	}
	if _, ok := tt.Find("占用 0 MiB · 总量未知"); !ok {
		t.Fatal("unknown replaced by zero")
	}
	if _, ok := tt.Find("容量占用"); ok {
		t.Fatal("unknown denominator rendered as meter")
	}
	mustClick(t, tt, "总量已知 / 未知 / 0")
	if _, ok := tt.Find("占用 0 MiB · 总量0 MiB，比例不适用"); !ok {
		t.Fatal("zero denominator fabricated ratio")
	}
	mustClick(t, tt, "暂停")
	mustClick(t, tt, "完成10项")
	if s.Status.Task != 25 {
		t.Fatal("paused task advanced")
	}
	mustClick(t, tt, "暂停")
	mustClick(t, tt, "中断")
	mustClick(t, tt, "完成10项")
	if s.Status.Task != 25 {
		t.Fatal("interrupted task advanced")
	}
	mustClick(t, tt, "中断")
	mustClick(t, tt, "完成10项")
	if s.Status.Task != 35 {
		t.Fatal("local task action failed")
	}
	mustClick(t, tt, "减少活动动画")
	mustClick(t, tt, "执行总量未知")
	if _, ok := tt.Find("合成任务完成量"); ok {
		t.Fatal("unknown rendered as completed ratio")
	}
	if _, ok := tt.Find("执行总量未知 · 不表示已完成"); !ok {
		t.Fatal("missing unknown task explanation")
	}
}

func TestStableValueUpdateAndProvenance(t *testing.T) {
	s := New()
	s.Page = 18
	tt := ui.NewTester(s.View, 1280, 900)
	before, ok := tt.Find("时长")
	if !ok {
		t.Fatal("duration missing")
	}
	mustClick(t, tt, "更新合成值")
	after, _ := tt.Find("时长")
	if before.X != after.X || before.Y != after.Y {
		t.Fatalf("neighbor shifted on digit growth: %v -> %v", before, after)
	}
	if _, ok := tt.Find("1000"); !ok {
		t.Fatal("value action not rendered")
	}
	mustClick(t, tt, "值缺失")
	if _, ok := tt.Find("未提供"); !ok {
		t.Fatal("missing value fabricated")
	}
	mustClick(t, tt, "样本过期")
	if _, ok := tt.Find("过期 · 最后合成快照"); !ok {
		t.Fatal("stale provenance missing")
	}
}

func TestLocalFailureKeepsDraftAndTarget(t *testing.T) {
	s := New()
	s.Page = 19
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "相邻当前输入")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("仍在编辑的中文")
	mustClick(t, tt, "请求重读")
	if _, ok := tt.Find("甲对象的合成旧内容"); !ok {
		t.Fatal("refresh removed retained content")
	}
	mustClick(t, tt, "注入读取失败")
	if _, ok := tt.Find("甲对象的合成旧内容"); !ok {
		t.Fatal("failure removed retained content")
	}
	mustClick(t, tt, "请求保存")
	if s.Status.Receipt != mila.Saving {
		t.Fatal("save intent implied result")
	}
	mustClick(t, tt, "注入保存失败")
	mustClick(t, tt, "请求核对")
	if s.Status.Receipt != mila.SaveFailed || s.Status.Intent != "已请求核对 · 尚无结果" {
		t.Fatal("recovery implied success")
	}
	mustClick(t, tt, "隐藏短提示")
	if s.Status.Receipt != mila.SaveFailed || s.Status.Draft != "仍在编辑的中文" {
		t.Fatal("local feedback changed terminal receipt or input")
	}
	mustClick(t, tt, "切换甲 / 乙")
	if _, ok := tt.Find("甲对象的合成旧内容"); ok {
		t.Fatal("old target flashed under new identity")
	}
	if _, ok := tt.Find("内容尚未读取；数量未知"); !ok {
		t.Fatal("unread rendered as empty")
	}
	mustClick(t, tt, "注入已知空")
	if _, ok := tt.Find("没有匹配项"); !ok {
		t.Fatal("known empty not displayed")
	}
	mustClick(t, tt, "切换甲 / 乙")
	if _, ok := tt.Find("甲对象的合成旧内容"); !ok {
		t.Fatal("target switching lost cache")
	}
}

func TestStatusGallerySizes(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			for page := 16; page < 20; page++ {
				t.Run(fmt.Sprintf("%t-%d-%d", dark, width, page), func(t *testing.T) {
					s := New()
					s.Dark = dark
					s.Page = page
					h := 900
					if width == 390 {
						h = 844
					}
					tt := ui.NewTester(s.View, width, h)
					shot(t, tt, fmt.Sprintf("status-%d-%d-dark%t", page, width, dark))
					if page == 18 {
						tt.Scroll(float32(width-20), 700, 0, 340)
						tt.Frame()
						shot(t, tt, fmt.Sprintf("status-long-%d-dark%t", width, dark))
					}
				})
			}
		}
	}
}
