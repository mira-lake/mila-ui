package mila

import "github.com/egoist/mygo/ui"

// SessionsSettingsState contains only stable list and future-project preferences.
type SessionsSettingsState struct {
	ProjectOrder, SessionOrder, Count, Start PreferenceField[string]
	Tree                                     PreferenceField[bool]
	ArchiveCount                             ValueOptions
}

// SessionsSettings retains original directory/archive Scope in caller callbacks.
func SessionsSettings(c *ui.Context, s *SessionsSettingsState, o PreferencePageOptions) {
	settingsPreferenceGroup(c, o, "sessions/list", "列表组织", "排序只改变本端显示；当前会话占一个名额。", func() {
		settingsCoreSelect(c, "项目排序", &s.ProjectOrder, []string{"最近活动", "名称"}, o)
		settingsCoreSelect(c, "会话排序", &s.SessionOrder, []string{"最近活动", "创建时间", "名称"}, o)
		settingsCoreText(c, "每项目默认显示条数", &s.Count, o, settingsAppearanceNumber(1, 0), false)
		settingsCoreBool(c, "在侧栏显示子代理树", &s.Tree, o)
		ui.Text(c, "待实现 · 工作中分组、额度受限暂歇与恢复、重启后继续、闲置自动收妥").TextColor(c.Theme().TextMuted).LineHeight(1.5)
	})
	settingsPreferenceGroup(c, o, "sessions/archive", "收妥与归档", "管理打开同一归档库；关闭返回原设置现场。", func() {
		StableValue(c, s.ArchiveCount)
		settingsCoreAction(c, "管理归档", settingsCoreIntent(o, "archive"))
	})
	settingsPreferenceGroup(c, o, "sessions/project", "项目入口", "只预填以后添加项目，不修改已有cwd。", func() {
		settingsCoreText(c, "添加项目时的起始目录", &s.Start, o, nil, false)
		settingsCoreAction(c, "选择服务器目录", settingsCoreIntent(o, "directory"))
	})
}

// FilesSettingsState separates each content class's visual wrapping.
type FilesSettingsState struct {
	Layout, Code, Table, Terminal PreferenceField[string]
	Collapse                      PreferenceField[bool]
}

// FilesSettings changes future defaults without disturbing open readers.
func FilesSettings(c *ui.Context, s *FilesSettingsState, o PreferencePageOptions) {
	settingsPreferenceGroup(c, o, "files/open", "打开与阅读", "下次按默认打开采用；不调整当前阅读稿、宽度或布局。", func() {
		settingsCoreSelect(c, "文件默认布局", &s.Layout, []string{"分栏", "整页"}, o)
		settingsCoreBool(c, "打开文件时收起会话栏", &s.Collapse, o)
	})
	settingsPreferenceGroup(c, o, "files/wrapping", "视觉折行", "只改变视觉排版，不改变原始字节。", func() {
		choices := []string{"视觉折行", "横向滚动"}
		settingsCoreSelect(c, "代码折行", &s.Code, choices, o)
		settingsCoreSelect(c, "表格折行", &s.Table, choices, o)
		settingsCoreSelect(c, "终端视觉折行", &s.Terminal, choices, o)
	})
	settingsPreferenceGroup(c, o, "files/materials", "材料与打开方式", "待实现 · 主动显示相关材料、外部编辑器与系统打开。", func() {})
}

// GitSettingsState does not read a repository or invoke a model.
type GitSettingsState struct{ List, Layout, Wrap, Expanded, Style, Language, Instructions, Prefix PreferenceField[string] }

// GitSettings renders SET11, independently of actual Git operation controls.
func GitSettings(c *ui.Context, s *GitSettingsState, o PreferencePageOptions) {
	settingsPreferenceGroup(c, o, "git/diff", "差异阅读", "忽略仅空白变化 · 待实现", func() {
		settingsCoreSelect(c, "文件列表", &s.List, []string{"目录树", "平铺列表"}, o)
		settingsCoreSelect(c, "差异布局", &s.Layout, []string{"统一", "并排"}, o)
		settingsCoreSelect(c, "差异折行", &s.Wrap, []string{"视觉折行", "横向滚动"}, o)
		settingsCoreSelect(c, "文件差异默认状态", &s.Expanded, []string{"展开", "收起"}, o)
	})
	settingsPreferenceGroup(c, o, "git/message", "AI提交说明", "只存以后请求的偏好；不读取真实提示词、不生成或提交。", func() {
		settingsCoreSelect(c, "说明格式", &s.Style, []string{"遵循仓库习惯", "类型前缀 feat / fix / docs"}, o)
		settingsCoreSelect(c, "说明语言", &s.Language, []string{"遵循仓库习惯", "简体中文", "English"}, o)
		settingsCoreText(c, "补充要求", &s.Instructions, o, nil, true)
	})
	settingsPreferenceGroup(c, o, "git/branches", "分支与工作树", "前缀只预填未来分支。", func() {
		settingsCoreText(c, "新分支名称前缀", &s.Prefix, o, nil, false)
		settingsCoreAction(c, "工作树创建与位置", settingsCoreIntent(o, "storage:workspaceDefault"))
	})
}
