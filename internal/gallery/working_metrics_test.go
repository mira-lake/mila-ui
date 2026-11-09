package gallery

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestWorkingMetricsFixtureAndHistory(t *testing.T) {
	s := New()
	s.Page = 18
	tt := ui.NewTester(s.View, 390, 844)
	fixture := metricsFixture("4", true)
	if len(fixture.Metrics) != 13 {
		t.Fatal("incomplete metric catalog")
	}
	// Verify every full value is represented by the detail, not just summary.
	s.WorkingMetrics.Off = true
	tt.Frame()
	// The first detail is Working; its unknown end-only field stays explicit.
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	for _, m := range metricsFixture("4", false).Metrics {
		if _, ok := tt.Find(m.Label); !ok {
			t.Fatalf("missing detail %s", m.ID)
		}
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "下一次模型预选")
	if s.WorkingMetrics.Next != "Synthetic Next" {
		t.Fatal("preselection missing")
	}
	if fixture.Metrics[1].Value != "Synthetic Sol Original" {
		t.Fatal("preselection overwrote original")
	}
	mustClick(t, tt, "切换当前轮")
	if s.WorkingMetrics.Current != 1 {
		t.Fatal("target action failed")
	}
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("未知"); !ok {
		t.Fatal("new round inherited previous values")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "停止Working")
	if _, ok := tt.Find("步骤"); !ok {
		t.Fatal("stopping removed host action")
	}
	if !strings.Contains(metricsFixture("4", true).SpeedBasis, "缺测2") {
		t.Fatal("missing speed coverage")
	}
}
