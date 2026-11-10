package mila

import "github.com/egoist/mygo/ui"

// NotificationRouteSettings retains saved routes independently of effective
// source/plugin/device availability. Normal completion and answer never inbox.
type NotificationRouteSettings struct {
	ID, Label string
	Normal    bool
	Enabled   PreferenceField[bool]
	Outlets   [5]PreferenceField[bool]
}

// NotificationConnectionSettings holds only new write-only credential drafts.
// Test receipts do not confirm saved configuration or actual device delivery.
type NotificationConnectionSettings struct {
	ID                                          string
	Enabled                                     PreferenceField[bool]
	Mode, URL, User, To, Command, Account, Args PreferenceField[string]
	Secret, Environment                         PreferenceField[SecretEdit]
	Retries, Delay, Timeout                     PreferenceField[string]
	Open, Advanced                              bool
	Configured, Available                       bool
	ConfigState                                 SaveState
	ConfigDetail                                string
	Delivery                                    ValueOptions
	TestState                                   SaveState
	TestDetail                                  string
	request                                     uint64
	pending                                     SettingsConnectionChange
}

// NotificationsSettingsState carries permission and sound facts verbatim.
type NotificationsSettingsState struct {
	System, Sound, Tool   PreferenceField[bool]
	Retention             PreferenceField[string]
	Permission, SoundFact string
	Routes                []NotificationRouteSettings
	Bark, Mail            NotificationConnectionSettings
	MatrixScroll          ui.ScrollState
}

// NotificationsSettings presents forty cells when supplied the eight-source
// catalog. Outlets stay individually labelled and horizontally reachable.
func NotificationsSettings(c *ui.Context, s *NotificationsSettingsState, o PreferencePageOptions) {
	settingsPreferenceGroup(c, o, "notifications/local", "本机通知", "偏好、系统权限、音频解锁与送达结果分别确认。", func() {
		settingsCoreAction(c, "重新读取通知设置", settingsCoreIntent(o, "reload-notifications"))
		settingsCoreBool(c, "系统通知", &s.System, o)
		ui.Text(c, "本机权限："+s.Permission)
		settingsCoreBool(c, "完成提示音", &s.Sound, o)
		ui.Text(c, "声音："+s.SoundFact)
		settingsCoreAction(c, "明确试听意图", settingsCoreIntent(o, "preview-sound"))
	})
	settingsPreferenceGroup(c, o, "notifications/routes", "事件来源与出口", "关闭来源保留已选出口；正常完成与待答不进入异常箱。横向滚动可达全部出口。", func() {
		ui.ScrollHorizontal(c).TrackScroll(&s.MatrixScroll).FillWidth().Children(func() {
			ui.Column(c).Width(920).Gap(SpaceControl).Children(func() {
				ui.Row(c).Gap(SpaceControl).Children(func() {
					ui.Text(c, "事件来源").Width(180)
					for _, label := range []string{"收件箱", "系统通知", "响铃", "Bark", "邮件"} {
						ui.Text(c, label).Width(132)
					}
				})
				for i := range s.Routes {
					r := &s.Routes[i]
					c.Key(r.ID)
					ui.Column(c).Gap(SpaceInline).Children(func() {
						ui.Row(c).Gap(SpaceControl).Children(func() {
							ui.Column(c).Width(180).Children(func() {
								if r.Enabled.Known {
									settingsPreferenceAnchor(o, SettingsTarget{Field: r.Enabled.ID}, ui.Switch(c, &r.Enabled.Value).Label(r.Label).Disabled(r.Enabled.ReadOnly).OnChange(func() { r.Enabled.Edit(r.Enabled.Value); settingsCoreSend(&r.Enabled, o) }))
								} else {
									ui.Text(c, "来源状态未知").Role(ui.RoleStatus)
								}
								ui.Text(c, r.Label)
							})
							for j := range r.Outlets {
								f := &r.Outlets[j]
								label := []string{"收件箱", "系统通知", "响铃", "Bark", "邮件"}[j]
								c.Key(j)
								ui.Column(c).Width(132).Children(func() {
									blocked := j == 0 && r.Normal
									if !f.Known {
										unknown := ui.CheckMixed
										settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, ui.CheckboxState(c, &unknown, r.Label+" · "+label).Disabled(true))
									} else {
										settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, ui.Checkbox(c, &f.Value, r.Label+" · "+label).Disabled(blocked || !r.Enabled.Known || !r.Enabled.Value || f.ReadOnly).OnChange(func() { f.Edit(f.Value); settingsCoreSend(f, o) }))
									}
									if blocked {
										ui.Text(c, "正常不收录").FontSize(FontCaption)
									}
									if !f.Known {
										ui.Text(c, "未知").FontSize(FontCaption)
									}
									if j == 3 && !s.Bark.Available || j == 4 && !s.Mail.Available {
										ui.Text(c, "已选≠有效 · 出口未就绪").FontSize(FontCaption)
									}
								})
							}
						})
						settingsCoreFeedback(c, &r.Enabled, o)
						for j := range r.Outlets {
							if r.Outlets[j].State != Unchanged {
								settingsCoreFeedback(c, &r.Outlets[j], o)
							}
						}
					})
				}
			})
		})
	})
	settingsPreferenceGroup(c, o, "notifications/tools", "工具与记录", "保留数只影响以后发布，不回收正常通知历史。", func() {
		settingsCoreBool(c, "允许模型使用通知工具", &s.Tool, o)
		settingsCoreText(c, "收件箱保留数量", &s.Retention, o, settingsAppearanceNumber(1, 100000), false)
	})
	settingsNotificationsConnection(c, &s.Bark, o, false)
	settingsNotificationsConnection(c, &s.Mail, o, true)
}
func settingsNotificationsConnection(c *ui.Context, s *NotificationConnectionSettings, o PreferencePageOptions, email bool) {
	label := "Bark"
	if email {
		label = "邮件"
	}
	if s.ID != "" {
		c.Key(s.ID)
	} else {
		c.Key(label)
	}
	group := "notifications/bark"
	if email {
		group = "notifications/mail"
	}
	settingsPreferenceGroup(c, o, group, label, "保存、测试接管、实际发送分别反馈；本组件只表达意图。", func() {
		settingsCoreBool(c, "启用 · "+label, &s.Enabled, o)
		AdvancedSettings(c, "配置连接 · "+label, &s.Open, func() {
			ConditionalSettings(c, ConditionalOptions{Known: s.Enabled.Known, Enabled: s.Enabled.Value, Available: true, Visible: true, ReadOnly: s.Enabled.ReadOnly, Reason: "停用时保留所有子字段"}, func() {
				draft := o
				draft.Change = nil
				if email {
					settingsCoreSelect(c, "邮件接法", &s.Mode, []string{"Gmail", "命令", "notice"}, draft)
				}
				if !email {
					settingsCoreText(c, "Bark服务地址", &s.URL, draft, nil, false)
					settingsNotificationsSecret(c, "Bark只写凭据", &s.Secret, draft)
				} else {
					c.Key("gmail-fields")
					ui.Column(c).Hidden(s.Mode.Value != "Gmail").Gap(SpaceControl).Children(func() {
						settingsCoreText(c, "Gmail用户", &s.User, draft, nil, false)
						settingsNotificationsSecret(c, "应用专用密码", &s.Secret, draft)
						settingsCoreText(c, "收件人", &s.To, draft, nil, false)
					})
					// command and notice share these same native editors and undo.
					c.Key("command-fields")
					ui.Column(c).Hidden(s.Mode.Value == "Gmail").Gap(SpaceControl).Children(func() {
						settingsCoreText(c, "可执行命令", &s.Command, draft, nil, false)
						c.Key("notice-account")
						ui.Column(c).Hidden(s.Mode.Value != "notice").Children(func() { settingsCoreText(c, "notice账号", &s.Account, draft, nil, false) })
						settingsCoreText(c, "参数数组", &s.Args, draft, nil, true)
						settingsNotificationsSecret(c, "只写环境变量", &s.Environment, draft)
					})
				}
				ActionGroup(c).Disabled(s.pending.Request != 0).Children(func() {
					settingsCoreAction(c, "保存连接 · "+label, func() {
						if o.Connection != nil {
							o.Connection(s.Begin("save"))
						}
					})
					settingsCoreAction(c, "清除连接 · "+label, func() {
						if o.Connection != nil {
							o.Connection(s.Begin("clear"))
						}
					})
					settingsCoreAction(c, "明确测试已存连接 · "+label, func() {
						if o.Connection != nil {
							o.Connection(s.Begin("test"))
						}
					})
				})
				if s.ConfigState == SaveUnknown || s.TestState == SaveUnknown {
					var check func()
					if o.CheckConnection != nil {
						check = func() { o.CheckConnection(s.pending) }
					}
					settingsCoreAction(c, "核对原连接请求 · "+label, check)
				}
				SaveFeedback(c, s.ConfigState, "连接保存："+s.ConfigDetail)
				SaveFeedback(c, s.TestState, "测试接管："+s.TestDetail)
				delivery := s.Delivery
				if delivery.Label == "" {
					delivery.Label = "实际投递"
					delivery.Missing = "尚无投递结果"
				}
				StableValue(c, delivery)
				AdvancedSettings(c, "高级出口参数 · "+label, &s.Advanced, func() {
					settingsCoreText(c, "最大重试次数", &s.Retries, o, settingsAppearanceNumber(0, 100), false)
					settingsCoreText(c, "重试间隔 · ms", &s.Delay, o, settingsAppearanceNumber(1, 86400000), false)
					settingsCoreText(c, "超时时限 · ms", &s.Timeout, o, settingsAppearanceNumber(1, 86400000), false)
				})
			})
		})
	})
}

// SettingsConnectionDraft contains only new credentials. Never populate them
// with saved secrets, log this value, or include it in UI snapshot evidence.
type SettingsConnectionDraft struct {
	Mode, URL, User, To, Command, Account, Args string
	Secret, Environment                         SecretEdit
}

// SettingsConnectionChange is a captured connection operation. Testing uses the
// saved connection; a dirty draft is not implicitly saved or sent by a test.
type SettingsConnectionChange struct {
	Ref              PreferenceRef
	ID, Operation    string
	Request, Version uint64
	Draft            SettingsConnectionDraft
}

func (s *NotificationConnectionSettings) draft() SettingsConnectionDraft {
	return SettingsConnectionDraft{s.Mode.Value, s.URL.Value, s.User.Value, s.To.Value, s.Command.Value, s.Account.Value, s.Args.Value, s.Secret.Value, s.Environment.Value}
}
func (s *NotificationConnectionSettings) version() uint64 {
	return s.Mode.Version + s.URL.Version + s.User.Version + s.To.Version + s.Command.Version + s.Account.Version + s.Args.Version + s.Secret.Version + s.Environment.Version
}

// Begin is an explicit user action; host validates availability and request kind.
func (s *NotificationConnectionSettings) Begin(op string) SettingsConnectionChange {
	if s.pending.Request != 0 || (op != "save" && op != "clear" && op != "test") {
		return SettingsConnectionChange{}
	}
	s.request++
	x := SettingsConnectionChange{s.Enabled.Ref, s.ID, op, s.request, s.version(), s.draft()}
	if op == "test" || op == "clear" {
		x.Draft = SettingsConnectionDraft{}
	}
	s.pending = x
	if op == "test" {
		s.TestState = Saving
	} else {
		s.ConfigState = Saving
	}
	return x
}

// Receive keeps connection saving, test acceptance and delivery evidence apart.
// A test receipt may report acceptance/unknown; it cannot mark a draft saved.
func (s *NotificationConnectionSettings) Receive(x SettingsConnectionChange, state SaveState, detail string) bool {
	if x != s.pending || x.Request == 0 || x.Ref != s.Enabled.Ref {
		return false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return false
	}
	current := x.Version == s.version()
	if x.Operation == "test" {
		s.TestState = state
		s.TestDetail = detail
	} else {
		s.ConfigState = state
		s.ConfigDetail = x.Operation + " · " + detail
		if !current && state != SaveUnknown {
			s.ConfigState = Unsaved
			s.ConfigDetail = "原版本回执已核对；当前连接稿未保存 · " + detail
		}
	}
	if state == Confirmed && x.Operation == "save" && current {
		s.Secret.Value = SecretEdit{}
		s.Secret.secretEpoch++
		s.Environment.Value = SecretEdit{}
		s.Environment.secretEpoch++
	}
	if state == Confirmed || state == SaveFailed {
		s.pending = SettingsConnectionChange{}
	}
	return current || x.Operation == "test"
}

// PendingRequest is the original operation for read-only reconciliation.
// It never creates a resend or substitutes the currently edited draft.
func (s *NotificationConnectionSettings) PendingRequest() (SettingsConnectionChange, bool) {
	return s.pending, s.pending.Request != 0
}

func settingsNotificationsSecret(c *ui.Context, label string, f *PreferenceField[SecretEdit], o PreferencePageOptions) {
	if f.ID != "" {
		c.Key(f.ID)
	} else {
		c.Key(label)
	}
	SettingRow(c, FieldOptions{Label: label, Help: "只写新值；留空保留，清除连接另行操作。", Stacked: o.Width < 640}, func() ui.Element {
		c.Key(f.secretEpoch)
		input := StyleInput(c, ui.TextInput(c, &f.Value.NewValue)).Password().Disabled(!f.Known || f.ReadOnly).OnChange(func() { f.Edit(f.Value) })
		return settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, input)
	})
}
