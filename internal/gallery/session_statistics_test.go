package gallery

import (
	"github.com/egoist/mygo/ui"
	"reflect"
	"testing"
)

func TestSessionStatisticsHostIndependence(t *testing.T) {
	s := New()
	s.Page = 18
	before := s.SessionStatistics.Snapshots
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, "下一次模型预选")
	mustClick(t, tt, "停止Working")
	mustClick(t, tt, "切换当前轮")
	if !reflect.DeepEqual(before, s.SessionStatistics.Snapshots) {
		t.Fatal("working mutated session totals")
	}
	// Exercise the primary consumer in its native tree without the preceding demos.
	d := &s.SessionStatistics
	tt = ui.NewTester(s.sessionStatistics, 390, 844)
	mustClick(t, tt, "会话统计")
	mustClick(t, tt, "切换会话甲 / 乙")
	if !d.States[1][0].Expanded {
		t.Fatal("new session inherited fold")
	}
	mustClick(t, tt, "切换会话甲 / 乙")
	if d.States[0][0].Expanded {
		t.Fatal("return lost fold")
	}
	mustClick(t, tt, "默认 / 全十项 / 全关")
	mustClick(t, tt, "默认 / 全十项 / 全关")
	mustClick(t, tt, "显示项目")
	if d.Intent != "显示项目意图 · sample-a · main · session" {
		t.Fatal(d.Intent)
	}
	beforeHistory := d.Snapshots
	mustClick(t, tt, "切换可见历史页")
	if !reflect.DeepEqual(beforeHistory, d.Snapshots) {
		t.Fatal("history page mutated aggregate")
	}
	mustClick(t, tt, "主 / 子会话范围")
	if d.Snapshots[0][1].Metrics[0].Value != "0" {
		t.Fatal("child sample missing zero")
	}
}
