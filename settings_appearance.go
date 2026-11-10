package mila

import (
	"github.com/egoist/mygo/ui"
	"strconv"
)

// AppearanceSettingsState retains all basic and advanced font drafts. Font
// candidates come from the host; no installed-family list is inferred.
type AppearanceSettingsState struct {
	Theme, Contrast, Transparency, DiffColors, Labels, Width, Duration PreferenceField[string]
	FollowSystem, ChildUnread                                          PreferenceField[bool]
	Interface, Mono, Input, Code, Terminal                             SettingsFontPreference
	Advanced                                                           bool
}

// SettingsFontPreference separates family selection, custom draft and size.
// Empty host family may mean inheritance; Mode makes that choice explicit.
type SettingsFontPreference struct{ Mode, Custom, Size PreferenceField[string] }

func settingsAppearanceNumber(lo, hi int) func(string) string {
	return func(v string) string {
		n, e := strconv.Atoi(v)
		if e != nil || n < lo || (hi >= lo && n > hi) {
			return "请输入有效范围内的整数"
		}
		return ""
	}
}
func settingsAppearanceFont(c *ui.Context, label string, f *SettingsFontPreference, o PreferencePageOptions, advanced bool, catalog []string) {
	c.Key(label)
	ui.Column(c).Gap(SpaceControl).Children(func() {
		choices := append([]string{}, catalog...)
		if advanced {
			choices = append([]string{"继承基础字体"}, choices...)
		}
		choices = append(choices, "自定义")
		settingsCoreSelect(c, label, &f.Mode, choices, o)
		ConditionalSettings(c, ConditionalOptions{Known: f.Mode.Known, Enabled: f.Mode.Value == "自定义", Available: true, Visible: true, ReadOnly: f.Mode.ReadOnly}, func() { settingsCoreText(c, "自定义字体族", &f.Custom, o, nil, false) })
		settingsCoreText(c, "字号 · "+label, &f.Size, o, settingsAppearanceNumber(func() int {
			if label == "界面字体" {
				return 12
			}
			return 10
		}(), 22), false)
	})
}

// AppearanceSettings supplies preference controls and native text previews only.
// Host adoption uses NewAppearance with resolved system facts and stored values.
func AppearanceSettings(c *ui.Context, s *AppearanceSettingsState, o PreferencePageOptions, fontCatalog []string) {
	settingsPreferenceGroup(c, o, "appearance/interface", "界面外观", "已存偏好、当前预览与全局实际采用分别由宿主确认。", func() {
		settingsCoreSelect(c, "主题", &s.Theme, []string{"浅色", "深色", "纯黑"}, o)
		settingsCoreBool(c, "跟随系统主题", &s.FollowSystem, o)
		settingsCoreSelect(c, "界面对比度", &s.Contrast, []string{"标准", "高"}, o)
		settingsCoreText(c, "菜单与弹层不透明度 · %", &s.Transparency, o, settingsAppearanceNumber(50, 100), false)
		settingsCoreSelect(c, "差异颜色", &s.DiffColors, []string{"标准", "高"}, o)
	})
	settingsPreferenceGroup(c, o, "appearance/reading", "列表与阅读", "标识不删除程序身份、状态或未读事实。", func() {
		settingsCoreSelect(c, "会话列表标识", &s.Labels, []string{"图标和名称", "仅图标", "仅名称", "隐藏"}, o)
		settingsCoreBool(c, "子会话未读提示", &s.ChildUnread, o)
		settingsCoreSelect(c, "对话宽度", &s.Width, []string{"标准", "加宽", "铺满"}, o)
	})
	settingsPreferenceGroup(c, o, "appearance/fonts", "字体", "字体目录由宿主提供；未知平台字体不冒充已安装。", func() {
		settingsAppearanceFont(c, "界面字体", &s.Interface, o, false, fontCatalog)
		settingsAppearanceFont(c, "等宽字体", &s.Mono, o, false, fontCatalog)
		AdvancedSettings(c, "高级字体", &s.Advanced, func() {
			settingsAppearanceFont(c, "输入区", &s.Input, o, true, fontCatalog)
			settingsAppearanceFont(c, "代码与差异", &s.Code, o, true, fontCatalog)
			settingsAppearanceFont(c, "终端", &s.Terminal, o, true, fontCatalog)
		})
		ui.Text(c, "正文预览 · 山河与夜色，The quick brown fox.").Font(settingsAppearanceFamily(s.Interface, c.Theme().Font)).FontSize(settingsAppearanceSize(s.Interface, 14)).LineHeight(1.5)
		ui.Text(c, "0123456789 · 1,234.56 · 0 / unknown").Font(settingsAppearanceFamily(s.Mono, "monospace")).FontSize(settingsAppearanceSize(s.Mono, 13))
		ui.Text(c, "func greet() string { return \"你好，Mila\" }").Font(settingsAppearanceFamily(s.Mono, "monospace")).FontSize(settingsAppearanceSize(s.Mono, 13)).Selectable()
		ui.Text(c, "输入区预览 · 正在编辑中文与 English").Font(settingsAppearanceInherited(s.Input, s.Interface, c.Theme().Font)).FontSize(settingsAppearanceSize(s.Input, 14))
		ui.Text(c, "代码与差异 · + added / − removed").Font(settingsAppearanceInherited(s.Code, s.Mono, "monospace")).FontSize(settingsAppearanceSize(s.Code, 13)).Selectable()
		ui.Text(c, "终端预览 · $ echo hello\nhello").Font(settingsAppearanceInherited(s.Terminal, s.Mono, "monospace")).FontSize(settingsAppearanceSize(s.Terminal, 13)).Selectable()
	})
	settingsPreferenceGroup(c, o, "appearance/motion", "动效", "减少动态沿系统偏好，保存时长不证明所有面板已采用。", func() {
		settingsCoreText(c, "面板动效时长 · ms", &s.Duration, o, settingsAppearanceNumber(0, 500), false)
	})
}
func settingsAppearanceFamily(f SettingsFontPreference, fallback string) string {
	if f.Mode.Value == "自定义" && f.Custom.Value != "" {
		return f.Custom.Value
	}
	if f.Mode.Known {
		switch f.Mode.Value {
		case "Mila默认", "系统字体", "浏览器字体", "继承基础字体", "自定义", "":
		default:
			return f.Mode.Value
		}
	}
	return fallback
}
func settingsAppearanceSize(f SettingsFontPreference, fallback float32) float32 {
	n, e := strconv.Atoi(f.Size.Value)
	if e != nil || n < 10 || n > 22 {
		return fallback
	}
	return float32(n)
}

func settingsAppearanceInherited(f, base SettingsFontPreference, fallback string) string {
	if f.Mode.Value == "继承基础字体" {
		return settingsAppearanceFamily(base, fallback)
	}
	return settingsAppearanceFamily(f, fallback)
}
