package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
)

// DetectionDraft records this proposed run, never a previous report's success.
type DetectionDraft struct{ Agent, Environment, Model, Thinking, Permission, Scope string }
type DetectionIntent struct {
	Token PreferenceRequest
	Draft DetectionDraft
}
type DetectionItem struct{ ID, Name, State, Evidence, Reason string }
type DetectionReport struct {
	ID, At, Source, Scope, Status, Body string
	Items                               []DetectionItem
}
type AboutFact struct{ ID, Label, Value, Source string }
type AboutLicense struct{ ID, Title, Source, Text string }
type AboutSettingsState struct {
	closed                                                     bool
	Ref                                                        PreferenceRef
	Draft                                                      DetectionDraft
	AgentQuery, EnvironmentQuery                               string
	Pending                                                    DetectionIntent
	State                                                      SaveState
	Progress, StartBlocked                                     string
	Reports                                                    []DetectionReport
	Facts, Paths                                               []AboutFact
	Licenses                                                   []AboutLicense
	ScopeOpen, HistoryOpen, PathsOpen, MoreOpen, CancelPending bool
	LicenseOpen                                                map[string]bool
	LicenseScroll                                              map[string]*ui.ScrollState
	ReportScroll                                               map[string]*ui.ScrollState
	serial                                                     uint64
}

func (s *AboutSettingsState) Begin() (DetectionIntent, bool) {
	if s.closed || s.State == Saving || s.State == SaveUnknown || s.StartBlocked != "" {
		return DetectionIntent{}, false
	}
	s.serial++
	s.Pending = DetectionIntent{PreferenceRequest{Ref: s.Ref, Field: "detection", Operation: "start", Request: s.serial}, s.Draft}
	s.State = Saving
	s.CancelPending = false
	s.Progress = "已请求开始，尚无通过证据"
	return s.Pending, true
}
func (s *AboutSettingsState) Receive(token PreferenceRequest, state SaveState, progress string, report *DetectionReport) bool {
	if s.closed || token != s.Pending.Token || token.Ref != s.Ref || token.Request == 0 || (s.State != Saving && s.State != SaveUnknown) {
		return false
	}
	if state != Saving && state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return false
	}
	s.State, s.Progress = state, progress
	if state == Confirmed || state == SaveFailed {
		s.CancelPending = false
	}
	if report != nil {
		r := *report
		r.Items = slices.Clone(r.Items)
		s.Reports = append([]DetectionReport{r}, s.Reports...)
	}
	return true
}
func (s *AboutSettingsState) Close() { s.closed = true; s.Ref.Window = "" }

type AboutSettingsOptions struct {
	PreferencePageOptions
	Appearance         *Appearance
	Permissions        []string
	Agent, Environment PreparationChoiceOptions
	Start              func(DetectionIntent)
	Cancel, Check      func(DetectionIntent)
	More               func(DetectionIntent)
	ReadReport         func(string)
	Runtime            func(*ui.Context)
	HelpURL            string
	OpenHelp           func(string)
	ReadLog            func(string)
}

func AboutSettings(c *ui.Context, s *AboutSettingsState, o AboutSettingsOptions) {
	settingsPreferenceGroup(c, o.PreferencePageOptions, "about/detection", "功能检测", "开页不运行检测。开始不等于通过；历史报告只说明原版本、原范围。", func() {
		c.Key("detection-agent")
		PreparationChoice(c, &s.AgentQuery, o.Agent)
		c.Key("detection-environment")
		PreparationChoice(c, &s.EnvironmentQuery, o.Environment)
		ui.Text(c, "本次模型 · "+s.Draft.Model+"；思考 · "+s.Draft.Thinking).Selectable()
		SettingRow(c, FieldOptions{Label: "本次权限", Stacked: o.Width < 640}, func() ui.Element { return StyleInput(c, ui.Select(c, &s.Draft.Permission, o.Permissions)) })
		AdvancedSettings(c, "查看检测范围", &s.ScopeOpen, func() {
			ui.Text(c, s.Draft.Scope).Selectable()
			ui.Text(c, "一级基本聊天与施工不代表二级完整能力通过。未接入、禁用和未验逐项保留；临时任务应隔离业务资料与主体记忆并收尾资源。")
		})
		if s.StartBlocked != "" {
			ui.Text(c, s.StartBlocked).Role(ui.RoleStatus)
		}
		ActionGroup(c).Children(func() {
			StyleButton(c, ui.Button(c, "开始检测"), ButtonStyle{Disabled: o.Start == nil || s.StartBlocked != "" || s.State == Saving || s.State == SaveUnknown}).OnClick(func() {
				if x, ok := s.Begin(); ok {
					o.Start(x)
				}
			})
			StyleButton(c, ui.Button(c, "取消本次检测"), ButtonStyle{Variant: Quiet, Disabled: o.Cancel == nil || s.State != Saving || s.CancelPending}).OnClick(func() { s.CancelPending = true; o.Cancel(s.Pending) })
			settingsCoreAction(c, "重新读取", settingsCoreIntent(o.PreferencePageOptions, "reload-detection"))
			menu := ui.MenuBase(c, &s.MoreOpen)
			StyleButton(c, menu.Trigger, ButtonStyle{Variant: Quiet}).Label("更多操作").Children(func() { ui.Text(c, "更多操作") })
			menu.Popup(func(panel ui.Element) {
				StyleMenuPanel(c, panel, o.Appearance)
				item := StyleMenuItem(c, menu.Item()).Label("查看原检测操作").Disabled(o.More == nil)
				item.Children(func() { ui.Text(c, "查看原检测操作") })
				item.OnClick(func() {
					if o.More != nil {
						o.More(s.Pending)
					}
				})
			})
		})
		ui.Text(c, s.Progress).Role(ui.RoleStatus)
		if s.Pending.Token.Request > 0 {
			ui.Text(c, "本次原范围 · "+s.Pending.Draft.Scope+" · "+s.Pending.Draft.Environment).Selectable()
		}
		if s.State == SaveUnknown {
			settingsCoreAction(c, "核对原检测请求", settingsWorkspaceCallback(o.Check, s.Pending))
		}
		AdvancedSettings(c, "历史报告", &s.HistoryOpen, func() {
			if len(s.Reports) == 0 {
				ui.Text(c, "尚无已读取报告，不等于检测通过")
			}
			for _, r := range s.Reports {
				c.Key(r.ID)
				InfoCard(c).FillWidth().Children(func() {
					ui.Text(c, r.At+" · "+r.Status).FontWeight(600)
					ui.Text(c, r.Source+" · "+r.Scope).Selectable()
					for _, item := range r.Items {
						c.Key(item.ID)
						ui.Text(c, item.Name+" · "+item.State).FontWeight(500)
						ui.Text(c, item.Evidence+" "+item.Reason).Selectable()
					}
					if s.ReportScroll == nil {
						s.ReportScroll = map[string]*ui.ScrollState{}
					}
					if s.ReportScroll[r.ID] == nil {
						s.ReportScroll[r.ID] = &ui.ScrollState{}
					}
					RawBlock(c, r.Body, s.ReportScroll[r.ID], 180)
					settingsCoreAction(c, "重读此原报告", settingsWorkspaceCallback(o.ReadReport, r.ID))
				})
			}
		})
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "about/diagnostics", "版本与诊断", "版本文字、连接、路径与程序检查是独立来源事实。", func() {
		for _, f := range s.Facts {
			c.Key(f.ID)
			ui.Text(c, f.Label+" · "+f.Value).Selectable()
			ui.Text(c, f.Source).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		ActionGroup(c).Children(func() {
			for _, a := range []struct{ id, label string }{{"check-services", "检查服务连接"}, {"refresh-directory", "刷新目录"}, {"check-program", "检查执行程序"}} {
				settingsCoreAction(c, a.label, settingsCoreIntent(o.PreferencePageOptions, a.id))
			}
		})
		AdvancedSettings(c, "数据与日志位置", &s.PathsOpen, func() {
			for _, p := range s.Paths {
				c.Key(p.ID)
				ui.Text(c, p.Label+" · "+p.Value).Selectable()
				ui.Text(c, p.Source).FontSize(FontCaption)
				settingsCoreAction(c, "读取此日志", settingsWorkspaceCallback(o.ReadLog, p.ID))
			}
		})
	})
	if o.Runtime != nil {
		settingsPreferenceGroup(c, o.PreferencePageOptions, "about/runtime", "运行总览", "使用同一 RuntimeOverview；采样由宿主提供。", func() { ui.Column(c).Height(400).Children(func() { o.Runtime(c) }) })
	}
	settingsPreferenceGroup(c, o.PreferencePageOptions, "about/licenses", "帮助与许可", "许可按原文阅读；打开帮助只交给宿主明确URL意图。", func() {
		settingsCoreAction(c, "打开工作台帮助", settingsWorkspaceCallback(o.OpenHelp, o.HelpURL))
		if s.LicenseOpen == nil {
			s.LicenseOpen = map[string]bool{}
		}
		if s.LicenseScroll == nil {
			s.LicenseScroll = map[string]*ui.ScrollState{}
		}
		for _, l := range s.Licenses {
			c.Key(l.ID)
			open := s.LicenseOpen[l.ID]
			AdvancedSettings(c, l.Title, &open, func() {
				ui.Text(c, l.Source).Selectable()
				if s.LicenseScroll[l.ID] == nil {
					s.LicenseScroll[l.ID] = &ui.ScrollState{}
				}
				RawBlock(c, l.Text, s.LicenseScroll[l.ID], 320)
			})
			s.LicenseOpen[l.ID] = open
		}
	})
}
