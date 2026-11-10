package mila

import (
	"github.com/egoist/mygo/ui"
)

// GeneralSettingsState contains no inferred program/Agent defaults or secret readback.
type GeneralSettingsState struct {
	Language, Time, Home, Program, Agent PreferenceField[string]
	Address, Model, Prompt               PreferenceField[string]
	Key                                  PreferenceField[SecretEdit]
	NamingOpen                           bool
}

// GeneralSettings renders SET01–02; reset and default-home changes never navigate.
func GeneralSettings(c *ui.Context, s *GeneralSettingsState, o PreferencePageOptions, programs, agents []string) {
	settingsPreferenceGroup(c, o, "general/basic", "基本设置", "语言由宿主翻译；选择英语不代表整库已翻译。", func() {
		settingsCoreSelect(c, "界面语言", &s.Language, []string{"简体中文", "English"}, o)
		settingsCoreSelect(c, "时间格式", &s.Time, []string{"跟随系统", "12小时", "24小时"}, o)
		settingsCoreSelect(c, "默认首页", &s.Home, []string{"欢迎页", "新建会话"}, o)
	})
	settingsPreferenceGroup(c, o, "general/new-session", "新会话默认", "仅预填以后新建，不改变旧会话或当前页面。", func() {
		settingsCoreSelect(c, "默认执行程序", &s.Program, programs, o)
		settingsCoreSelect(c, "默认Agent", &s.Agent, agents, o)
	})
	settingsPreferenceGroup(c, o, "general/naming", "辅助命名", "只保存配置，不请求模型，不自动改名。", func() {
		AdvancedSettings(c, "接口与提示词", &s.NamingOpen, func() {
			settingsCoreText(c, "服务地址", &s.Address, o, nil, false)
			settingsCoreText(c, "模型", &s.Model, o, nil, false)
			settingsGeneralSecret(c, "独立密钥", &s.Key, o)
			settingsCoreText(c, "命名提示词", &s.Prompt, o, nil, true)
			settingsCoreAction(c, "恢复默认提示词", settingsCoreIntent(o, "restore-naming-prompt"))
			settingsCoreAction(c, "读取当前设置", settingsCoreIntent(o, "reload-naming"))
		})
	})
	settingsPreferenceGroup(c, o, "general/local-defaults", "本机界面默认", "只恢复本机界面偏好，保留当前页面与草稿。", func() { settingsCoreAction(c, "恢复界面默认", settingsCoreIntent(o, "restore-interface")) })
}

func settingsGeneralSecret(c *ui.Context, label string, f *PreferenceField[SecretEdit], o PreferencePageOptions) {
	if f.ID != "" {
		c.Key(f.ID)
	} else {
		c.Key(label)
	}
	ui.Column(c).Gap(SpaceInline).Children(func() {
		SettingRow(c, FieldOptions{Label: label, Help: "只写新密钥；留空保留已有密钥。", Stacked: o.Width < 640}, func() ui.Element {
			c.Key(f.secretEpoch)
			input := StyleInput(c, ui.TextInput(c, &f.Value.NewValue)).Password().Disabled(!f.Known || f.ReadOnly).OnChange(func() { f.Edit(f.Value) })
			return settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, input)
		})
		ActionGroup(c).Disabled(f.State == SaveUnknown).Children(func() {
			settingsCoreAction(c, "保存 · "+label, func() { settingsCoreSend(f, o) })
			settingsCoreAction(c, "清除 · "+label, func() {
				if f.Known && !f.ReadOnly {
					f.Edit(SecretEdit{Clear: true})
					settingsCoreSend(f, o)
				}
			})
		})
		settingsCoreFeedback(c, f, o)
	})
}
