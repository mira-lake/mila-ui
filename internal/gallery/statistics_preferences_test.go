package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestStatisticsPreferencesGalleryInteraction(t *testing.T) {
	s := New()
	s.Page = 42
	tt := ui.NewTester(s.View, 1280, 1700)
	before := s.Preferences.Working
	clickPreference := func(label string) {
		t.Helper()
		control, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok {
			t.Fatalf("missing preference checkbox %s", label)
		}
		tt.ClickAt(control.Bounds.X+control.Bounds.W/2, control.Bounds.Y+control.Bounds.H/2)
	}
	clickPreference("耗时")
	if slices.Contains(s.Preferences.Profiles[0].IDs(), "elapsed") || len(s.Preferences.Events) != 1 {
		t.Fatal("native toggle not adopted")
	}
	if tt.HasText("耗时 3分6秒") {
		t.Fatal("actual working preview did not update")
	}
	// Ordinary measurement updates leave selection and event count intact.
	s.Preferences.Working.Metrics = slices.Clone(s.Preferences.Working.Metrics)
	s.Preferences.Working.Metrics[4].Value = "1000"
	tt.Frame()
	if len(s.Preferences.Events) != 1 {
		t.Fatal("numeric update dispatched")
	}
	s.Preferences.Working = before
	mustClick(t, tt, "轮尾结算")
	if len(s.Preferences.Profiles[1].IDs()) != 6 {
		t.Fatal("profile crossed")
	}
	mustClick(t, tt, "工作中")
	if slices.Contains(s.Preferences.Profiles[0].IDs(), "elapsed") {
		t.Fatal("tab reset selection")
	}
	clickPreference("总计")
	old := s.Preferences.Events[0]
	p := s.Preferences.Profiles[0]
	if p.Receive(old, mila.Confirmed, "old") {
		t.Fatal("old receipt confirmed new selection")
	}
	for _, item := range p.Snapshot().Items {
		p.SetEnabled(item.ID, false)
	}
	tt.Frame()
	if tt.HasText("总计 92.6k Token") || len(p.IDs()) != 0 {
		t.Fatal("all off preview")
	}
	mustClick(t, tt, "详情")
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("来源") && !tt.HasText("合成原生快照") {
		t.Fatal("actual details missing")
	}
	mustClick(t, tt, "显示项目")
	if s.Preferences.Origin == "" || s.Preferences.Profiles[0].Snapshot().Target != "shared-display-preferences" {
		t.Fatal("entry session became preference target")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "返回预览")
	mustClick(t, tt, "恢复此处默认")
	if !reflect.DeepEqual(before, s.Preferences.Working) {
		t.Fatal("preferences mutated measurement")
	}
}
func TestStatisticsPreferencesGalleryEvidence(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, width), func(t *testing.T) {
				s := New()
				s.Page = 42
				s.Dark = dark
				height := 900
				if width == 390 {
					height = 844
				}
				tt := ui.NewTester(s.View, width, height)
				for tab := range 3 {
					s.Preferences.Tab = tab
					s.Scroll[42].Y = 0
					tt.Frame()
					shot(t, tt, fmt.Sprintf("preferences-%d-%v-%d-head", tab, dark, width))
					s.Scroll[42].Y = 500
					tt.Frame()
					shot(t, tt, fmt.Sprintf("preferences-%d-%v-%d-tail", tab, dark, width))
				}
			})
		}
	}
}
