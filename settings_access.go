package mila

import "github.com/egoist/mygo/ui"

// AccessCredentials is a local write-only draft; never log or load old secrets.
type AccessCredentials struct {
	Username string
	Password SecretEdit
}
type AccessIntent struct {
	Token       PreferenceRequest
	Credentials AccessCredentials
}
type AccessSettingsState struct {
	closed                          bool
	Ref                             PreferenceRef
	Login                           PreferenceField[bool]
	Draft                           AccessCredentials
	Version                         uint64
	State                           SaveState
	Detail, Applied, Authentication string
	Configured, Known, ReadOnly     bool
	Pending                         AccessIntent
	serial, secretEpoch             uint64
}

func (s *AccessSettingsState) Edit() {
	s.Version++
	if s.State != SaveUnknown && s.State != Saving {
		s.State = Unsaved
	}
}

// canApplyCredentials keeps credential changes separate from an outstanding
// login-preference operation. Removal requires authoritative login-off evidence.
func (s *AccessSettingsState) canApplyCredentials() bool {
	if s.closed || !s.Known || s.ReadOnly || s.State == Saving || s.State == SaveUnknown || s.Draft.Username == "" || s.Login.State == Saving || s.Login.State == SaveUnknown {
		return false
	}
	intent := s.Draft.Password.Intent()
	loginOn := s.Login.Value || (s.Login.StoredKnown && s.Login.Stored)
	if intent == RemoveSecret && (!s.Login.StoredKnown || loginOn) {
		return false
	}
	return !loginOn || s.Configured || intent == ReplaceSecret
}
func (s *AccessSettingsState) Begin() (AccessIntent, bool) {
	if !s.canApplyCredentials() {
		return AccessIntent{}, false
	}
	s.Detail = ""
	s.serial++
	s.Pending = AccessIntent{PreferenceRequest{Ref: s.Ref, Field: "credentials", Operation: "apply", Version: s.Version, Request: s.serial}, s.Draft}
	s.State = Saving
	return s.Pending, true
}

// Receive distinguishes credential application from login preference and actual
// authentication. Newer edits remain unsaved, including a native undo to old text.
func (s *AccessSettingsState) Receive(token PreferenceRequest, state SaveState, detail, applied, authentication string) bool {
	if s.closed || token != s.Pending.Token || token.Ref != s.Ref || token.Request == 0 || (s.State != Saving && s.State != SaveUnknown) {
		return false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return false
	}
	s.State, s.Detail, s.Applied, s.Authentication = state, detail, applied, authentication
	current := token.Version == s.Version
	if state == Confirmed {
		if s.Pending.Credentials.Password.Intent() == ReplaceSecret {
			s.Configured = true
		}
		if s.Pending.Credentials.Password.Intent() == RemoveSecret {
			s.Configured = false
		}
		if current {
			s.Draft.Password = SecretEdit{}
			s.secretEpoch++
		}
	}
	if state != SaveUnknown {
		s.Pending = AccessIntent{}
		if !current {
			s.State = Unsaved
			s.Detail = "原稿回执已核对；较新稿未应用 · " + detail
		}
	}
	return true
}
func (s *AccessSettingsState) Close() {
	s.Login.Close()
	s.closed = true
	s.Ref.Window = ""
	s.Pending = AccessIntent{}
	s.Draft.Password = SecretEdit{}
	s.secretEpoch++
}

type AccessSettingsOptions struct {
	PreferencePageOptions
	Apply        func(AccessIntent)
	Check        func(PreferenceRequest)
	ExportReason string
}

func AccessSettings(c *ui.Context, s *AccessSettingsState, o AccessSettingsOptions) {
	settingsPreferenceGroup(c, o.PreferencePageOptions, "access/materials", "材料与记录", "入口只表达导航意图，不导入文件或接回执行。", func() {
		ActionGroup(c).Children(func() {
			for _, x := range []struct{ id, label string }{{"import-resources", "导入管理资源"}, {"archive", "查找归档"}, {"storage", "工作区存储"}, {"codex-config", "打开Codex配置"}, {"export-records", "导出记录"}, {"memory-sync", "打开记忆同步插件"}} {
				if x.id == "export-records" && o.ExportReason != "" {
					StyleButton(c, ui.Button(c, x.label), ButtonStyle{Disabled: true})
					ui.Text(c, o.ExportReason)
				} else {
					settingsCoreAction(c, x.label, settingsCoreIntent(o.PreferencePageOptions, x.id))
				}
			}
		})
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "access/login", "工作台访问", "单账号访问。开关保存、凭据应用和实际认证是三个独立事实；新密码留空保留，移除必须明确选择。", func() {
		c.Key("access-login")
		SettingRow(c, FieldOptions{Label: "启用登录", Stacked: o.Width < 640}, func() ui.Element {
			return ui.Switch(c, &s.Login.Value).Disabled(s.State == Saving || s.State == SaveUnknown || !s.Login.Known || s.Login.ReadOnly || s.Login.State == SaveUnknown || s.Login.State == Saving || (!s.Login.Value && (!s.Configured || s.Draft.Username == ""))).OnChange(func() { s.Login.Edit(s.Login.Value); settingsCoreSend(&s.Login, o.PreferencePageOptions) })
		})
		settingsCoreFeedback(c, &s.Login, o.PreferencePageOptions)
		SettingRow(c, FieldOptions{Label: "用户名", Stacked: o.Width < 640}, func() ui.Element {
			c.Key("access-user")
			return StyleInput(c, ui.TextInput(c, &s.Draft.Username)).Disabled(!s.Known || s.ReadOnly).OnChange(s.Edit)
		})
		SettingRow(c, FieldOptions{Label: "新密码", Help: "只写新密码；不会读取已保存密码。", Stacked: o.Width < 640}, func() ui.Element {
			c.Key(s.secretEpoch)
			return StyleInput(c, ui.TextInput(c, &s.Draft.Password.NewValue)).Password().Disabled(!s.Known || s.ReadOnly).OnChange(s.Edit)
		})
		ui.Checkbox(c, &s.Draft.Password.Clear, "明确移除已有密码").Disabled(!s.Known || s.ReadOnly).OnChange(s.Edit)
		if s.Login.Value && (!s.Configured && s.Draft.Password.Intent() != ReplaceSecret || s.Draft.Password.Intent() == RemoveSecret) {
			ui.Text(c, "开启前需要完整用户名与密码；当前凭据不足").Role(ui.RoleStatus)
		}
		if s.Draft.Password.Intent() == RemoveSecret && (!s.Login.StoredKnown || s.Login.Stored || s.Login.Value) {
			ui.Text(c, "请先确认登录已关闭，再移除密码。").Role(ui.RoleStatus)
		}
		ActionGroup(c).Children(func() {
			StyleButton(c, ui.Button(c, "应用凭据"), ButtonStyle{Disabled: o.Apply == nil || !s.canApplyCredentials()}).OnClick(func() {
				if x, ok := s.Begin(); ok {
					o.Apply(x)
				}
			})
			settingsCoreAction(c, "重新读取当前状态", settingsCoreIntent(o.PreferencePageOptions, "reload-access"))
		})
		if s.State != Unchanged || s.Detail != "" {
			SaveFeedback(c, s.State, s.Detail)
		}
		ui.Text(c, "凭据应用 · "+s.Applied).Selectable()
		ui.Text(c, "实际认证 · "+s.Authentication).Selectable()
		if s.State == SaveUnknown {
			settingsCoreAction(c, "核对原凭据请求", settingsWorkspaceCallback(o.Check, s.Pending.Token))
		}
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "access/channels", "消息渠道", "", func() { ui.Text(c, "待实现 · 消息渠道的配置与投递尚未接入。") })
}

// RemoteSettings preserves three pending groups without inventing connection forms.
func RemoteSettings(c *ui.Context) {
	for _, g := range []struct{ title, body string }{{"我的设备", "待实现 · 设备控制与状态管理。"}, {"SSH远程主机", "待实现 · 主机密钥管理；执行位置与目录管理。"}, {"多机工作与同步", "待实现 · Agent资源换机与工作接续。"}} {
		SettingsGroup(c, g.title, "", func() { ui.Text(c, g.body) })
	}
}
