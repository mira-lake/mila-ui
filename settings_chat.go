package mila

import "github.com/egoist/mygo/ui"

// ChatSettingsState excludes the paused main-composer model/effort design.
type ChatSettingsState struct {
	Reading, Collapse, Streaming, Send                  PreferenceField[string]
	Follow, Markdown, Shrink, Skills, Workspace, Append PreferenceField[bool]
	Statistics                                          [3]*StatisticsPreferencesState
	StatisticsTab                                       int
	StatisticsOrigin                                    string
}

// ChatSettingsOptions uses the existing three statistics renderers, with original
// snapshots supplied by the host. Preferences never rewrite metric values.
type ChatSettingsOptions struct {
	PreferencePageOptions
	Working, Round   MetricsSnapshot
	Session          SessionStatisticsSnapshot
	SessionState     *SessionStatisticsState
	MetricsScroll    *ui.ScrollState
	StatisticsChange func(StatisticsPreferenceChange)
	StatisticsCheck  func(StatisticsPreferenceChange)
	SendKeyHint      string
}

// ChatSettings renders SET05 and directly consumes the existing CMP22 editor.
func ChatSettings(c *ui.Context, s *ChatSettingsState, o ChatSettingsOptions) {
	p := o.PreferencePageOptions
	settingsPreferenceGroup(c, o.PreferencePageOptions, "chat/reading", "阅读", "三档、自动收起与流式各自独立；不修改原记录。", func() {
		settingsCoreSelect(c, "默认阅读方式", &s.Reading, []string{"普通", "思考", "详细"}, p)
		settingsCoreSelect(c, "自动收起执行过程", &s.Collapse, []string{"不自动收起", "每项执行结束时", "下一段文字出现时"}, p)
		settingsCoreSelect(c, "流式显示", &s.Streaming, []string{"逐步显示", "完整段落与代码块"}, p)
		settingsCoreBool(c, "进入会话自动跟随", &s.Follow, p)
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "chat/statistics", "统计显示", "工作中、轮尾、会话三份独立偏好。", func() {
		seg := ui.SegmentedBase(c, &s.StatisticsTab, 3)
		seg.Track.Wrap().Gap(SpaceMicro).Label("统计显示位置").Children(func() {
			for i, label := range []string{"工作中", "轮尾结算", "会话统计"} {
				StyleChoice(c, seg.Segment(i), s.StatisticsTab == i).Label(label).Children(func() { ui.Text(c, label) })
			}
		})
		metricSettings := func(ref MetricsRef, location string) {
			s.StatisticsOrigin = ref.Session + " / " + ref.Round + " / " + location
			if location == "working" {
				s.StatisticsTab = 0
			} else {
				s.StatisticsTab = 1
			}
		}
		if s.StatisticsOrigin != "" {
			ui.Text(c, "原统计入口："+s.StatisticsOrigin)
			settingsCoreAction(c, "返回统计预览", func() { s.StatisticsOrigin = "" })
		}
		for i, profile := range s.Statistics {
			if profile == nil {
				continue
			}
			c.Key(i)
			ui.Column(c).Hidden(s.StatisticsTab != i).Gap(SpaceControl).Children(func() {
				switch i {
				case 0:
					WorkingBar(c, WorkingBarOptions{MetricsOptions: MetricsOptions{Snapshot: o.Working, Slot: o.Working.Ref, IDs: profile.IDs(), Scroll: o.MetricsScroll, Settings: metricSettings}, Visible: true, Status: "统计预览"})
				case 1:
					RoundMetrics(c, MetricsOptions{Snapshot: o.Round, Slot: o.Round.Ref, IDs: profile.IDs(), Settings: metricSettings})
				case 2:
					if o.SessionState != nil {
						SessionStatistics(c, SessionStatisticsOptions{Slot: o.Session.Ref, Snapshot: o.Session, State: o.SessionState, IDs: profile.IDs(), Settings: func(ref SessionStatisticsRef, location string) {
							s.StatisticsTab = 2
							s.StatisticsOrigin = ref.Session + " / " + ref.Scope + " / " + location
						}})
					}
				}
				StatisticsPreferences(c, profile, StatisticsPreferencesOptions{OnChange: o.StatisticsChange, Check: o.StatisticsCheck})
			})
		}
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "chat/input", "输入偏好", "语音输入待实现；不代表微信输入法已验证。", func() {
		settingsCoreBool(c, "Markdown格式", &s.Markdown, p)
		settingsCoreBool(c, "阅读时收起输入框", &s.Shrink, p)
		settingsCoreBool(c, "/菜单显示技能与应用", &s.Skills, p)
		settingsCoreBool(c, "显示分支目录", &s.Workspace, p)
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "chat/sending", "发送编排", "只影响以后的明确发送，不发送、不改已接管队列。", func() {
		settingsCoreSelect(c, "默认发送方式", &s.Send, []string{"排队", "补充", "打断"}, p)
		settingsCoreBool(c, "普通消息追加", &s.Append, p)
		Kbd(c, o.SendKeyHint)
		settingsCoreAction(c, "设置发送快捷键", settingsCoreIntent(p, "shortcuts:send"))
	})
}
