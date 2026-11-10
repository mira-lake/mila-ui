package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type statisticsPreferencesDemo struct {
	Tab            int
	Profiles       [3]*mila.StatisticsPreferencesState
	Events         []mila.StatisticsPreferenceChange
	Working, Round mila.MetricsSnapshot
	Session        mila.SessionStatisticsSnapshot
	SessionState   *mila.SessionStatisticsState
	Scroll         ui.ScrollState
	Origin         string
}

func newStatisticsPreferences() statisticsPreferencesDemo {
	d := statisticsPreferencesDemo{Working: metricsFixture("4", false), Round: metricsFixture("4", true)}
	for i, location := range []string{"working", "round", "session"} {
		d.Profiles[i] = mila.NewStatisticsPreferences("shared-display-preferences", location, 0, nil)
	}
	ref := mila.SessionStatisticsRef{Session: "preview-session", Window: "preferences-window", Scope: "main", Source: "synthetic-aggregate"}
	d.Session = sessionStatisticsFixture(ref, 0, 0)
	d.SessionState = mila.NewSessionStatisticsState(ref)
	d.SessionState.Expanded = false
	return d
}
func (s *State) statisticsPreferences(c *ui.Context) {
	d := &s.Preferences
	ui.Text(c, "统计显示偏好").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "选择显示项目与顺序，修改即时用于本窗预览。").TextColor(c.Theme().TextMuted)
	seg := ui.SegmentedBase(c, &d.Tab, 3)
	seg.Track.Wrap().Gap(mila.SpaceMicro).Label("统计显示位置").Children(func() {
		for i, label := range []string{"工作中", "轮尾结算", "会话统计"} {
			mila.StyleChoice(c, seg.Segment(i), d.Tab == i).Label(label).Children(func() { ui.Text(c, label) })
		}
	})
	mila.SettingsGroup(c, "显示预览", "合成快照 · 原轮4 / 独立主会话", func() {
		settings := func(ref mila.MetricsRef, location string) {
			d.Origin = "原轮 " + ref.Round + " · " + ref.Session
			if location == "working" {
				d.Tab = 0
			} else {
				d.Tab = 1
			}
		}
		c.Key("preferences-working")
		ui.Column(c).FillWidth().Hidden(d.Tab != 0).Children(func() {
			mila.WorkingBar(c, mila.WorkingBarOptions{MetricsOptions: mila.MetricsOptions{Snapshot: d.Working, Slot: d.Working.Ref, IDs: d.Profiles[0].IDs(), Scroll: &d.Scroll, Settings: settings}, Visible: true, Status: "Working", AnimateActivity: d.Tab == 0})
		})
		c.Key("preferences-round")
		ui.Column(c).FillWidth().Hidden(d.Tab != 1).Children(func() {
			mila.RoundMetrics(c, mila.MetricsOptions{Snapshot: d.Round, Slot: d.Round.Ref, IDs: d.Profiles[1].IDs(), Settings: settings})
		})
		c.Key("preferences-session")
		ui.Column(c).FillWidth().Hidden(d.Tab != 2).Children(func() {
			mila.SessionStatistics(c, mila.SessionStatisticsOptions{Slot: d.Session.Ref, Snapshot: d.Session, State: d.SessionState, IDs: d.Profiles[2].IDs(), Settings: func(ref mila.SessionStatisticsRef, location string) {
				d.Origin = "会话 " + ref.Session + " · " + ref.Scope
				d.Tab = 2
			}})
		})
	})
	if d.Origin != "" {
		ui.Text(c, "设置入口："+d.Origin).FontSize(mila.FontCaption)
		action(c, "preferences-return", "返回预览", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.Origin = "" })
	}
	c.Key([]string{"working", "round", "session"}[d.Tab])
	mila.SettingsGroup(c, "显示项目与顺序", "", func() {
		mila.StatisticsPreferences(c, d.Profiles[d.Tab], mila.StatisticsPreferencesOptions{OnChange: func(change mila.StatisticsPreferenceChange) { d.Events = append(d.Events, change) }, Check: func(change mila.StatisticsPreferenceChange) {
			d.Profiles[d.Tab].Receive(change, mila.Confirmed, "合成核对回执")
		}})
	})
	mila.SettingsGroup(c, "合成宿主回执", "回执只确认原偏好位置及版本。", func() {
		for _, x := range []struct {
			label string
			state mila.SaveState
		}{{"确认当前版本", mila.Confirmed}, {"模拟保存失败", mila.SaveFailed}, {"模拟结果未知", mila.SaveUnknown}} {
			action(c, x.label, x.label, mila.ButtonStyle{Size: mila.Small}, func() { p := d.Profiles[d.Tab]; p.Receive(p.Snapshot(), x.state, "本地合成回执") })
		}
		action(c, "preferences-stale", "注入最早回执", mila.ButtonStyle{Size: mila.Small}, func() {
			if len(d.Events) > 0 {
				d.Profiles[d.Tab].Receive(d.Events[0], mila.Confirmed, "旧回执")
			}
		})
		ui.Text(c, fmt.Sprintf("即时修改事件 %d · 目标 shared-display-preferences", len(d.Events))).FontSize(mila.FontCaption)
	})
}
