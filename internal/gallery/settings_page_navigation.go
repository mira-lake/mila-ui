package gallery

import (
	"fmt"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type settingsPageSpec struct{ ID, Label, Group string }

var settingsPageSpecs = []settingsPageSpec{
	{"N01", "常规", "界面与操作"}, {"N02", "外观与字体", "界面与操作"}, {"N03", "对话与输入", "界面与操作"}, {"N04", "快捷键", "界面与操作"}, {"N05", "通知", "界面与操作"},
	{"N06", "会话与项目", "工作与阅读"}, {"N07", "文件与阅读", "工作与阅读"}, {"N08", "Git", "工作与阅读"},
	{"N09", "Agent", "Agent与资源"}, {"N10", "资源库", "Agent与资源"},
	{"N11", "额度与用量", "用量"},
	{"N12", "工作区", "数据与环境"}, {"N13", "存储", "数据与环境"}, {"N14", "数据与访问", "数据与环境"}, {"N15", "远程管理", "数据与环境"}, {"N16", "运行与关于", "数据与环境"},
	{"N17", "程序总览", "程序与插件"}, {"N18", "Codex", "程序与插件"}, {"N19", "工作台插件", "程序与插件"}, {"N20", "记忆同步", "程序与插件"},
}

var settingsSectionIDs = map[string]string{"界面与操作": "interface", "工作与阅读": "work", "Agent与资源": "resources", "用量": "usage", "数据与环境": "environment", "程序与插件": "programs"}

func settingsPagesSections() []mila.SettingsSection {
	var out []mila.SettingsSection
	for _, p := range settingsPageSpecs {
		if len(out) == 0 || out[len(out)-1].Label != p.Group {
			out = append(out, mila.SettingsSection{ID: settingsSectionIDs[p.Group], Label: p.Group})
		}
		g := &out[len(out)-1]
		g.Entries = append(g.Entries, mila.SettingsEntry{ID: p.ID, Label: p.Label, Target: mila.SettingsTarget{Page: p.ID}})
	}
	return out
}

type settingsSearchSpec struct{ Page, Label, Group, Field string }

var settingsSearchSpecs = []settingsSearchSpec{
	{"N01", "界面语言", "", "d.Model.Language"},
	{"N01", "时间格式", "", "d.Model.Time"},
	{"N01", "默认首页", "", "d.Model.Home"},
	{"N01", "默认执行程序", "", "d.Model.Program"},
	{"N01", "默认Agent", "", "d.Model.Agent"},
	{"N01", "服务地址", "", "d.Model.Address"},
	{"N01", "模型", "", "d.Model.Model"},
	{"N01", "独立密钥", "", "d.Model.Key"},
	{"N01", "命名提示词", "", "d.Model.Prompt"},
	{"N01", "基本设置", "general/basic", ""},
	{"N01", "新会话默认", "general/new-session", ""},
	{"N01", "辅助命名", "general/naming", ""},
	{"N01", "本机界面默认", "general/local-defaults", ""},
	{"N02", "主题", "", "d.Model.Theme"},
	{"N02", "跟随系统主题", "", "d.Model.FollowSystem"},
	{"N02", "界面对比度", "", "d.Model.Contrast"},
	{"N02", "菜单与弹层不透明度 · %", "", "d.Model.Transparency"},
	{"N02", "差异颜色", "", "d.Model.DiffColors"},
	{"N02", "会话列表标识", "", "d.Model.Labels"},
	{"N02", "子会话未读提示", "", "d.Model.ChildUnread"},
	{"N02", "对话宽度", "", "d.Model.Width"},
	{"N02", "面板动效时长 · ms", "", "d.Model.Duration"},
	{"N02", "界面外观", "appearance/interface", ""},
	{"N02", "列表与阅读", "appearance/reading", ""},
	{"N02", "字体", "appearance/fonts", ""},
	{"N02", "动效", "appearance/motion", ""},
	{"N03", "默认阅读方式", "", "d.Model.Reading"},
	{"N03", "自动收起执行过程", "", "d.Model.Collapse"},
	{"N03", "流式显示", "", "d.Model.Streaming"},
	{"N03", "进入会话自动跟随", "", "d.Model.Follow"},
	{"N03", "Markdown格式", "", "d.Model.Markdown"},
	{"N03", "阅读时收起输入框", "", "d.Model.Shrink"},
	{"N03", "/菜单显示技能与应用", "", "d.Model.Skills"},
	{"N03", "显示分支目录", "", "d.Model.Workspace"},
	{"N03", "默认发送方式", "", "d.Model.Send"},
	{"N03", "普通消息追加", "", "d.Model.Append"},
	{"N03", "阅读", "chat/reading", ""},
	{"N03", "统计显示", "chat/statistics", ""},
	{"N03", "输入偏好", "chat/input", ""},
	{"N03", "发送编排", "chat/sending", ""},
	{"N05", "系统通知", "", "d.Model.System"},
	{"N05", "完成提示音", "", "d.Model.Sound"},
	{"N05", "允许模型使用通知工具", "", "d.Model.Tool"},
	{"N05", "收件箱保留数量", "", "d.Model.Retention"},
	{"N05", "本机通知", "notifications/local", ""},
	{"N05", "事件来源与出口", "notifications/routes", ""},
	{"N05", "工具与记录", "notifications/tools", ""},
	{"N06", "项目排序", "", "d.Sessions.ProjectOrder"},
	{"N06", "会话排序", "", "d.Sessions.SessionOrder"},
	{"N06", "每项目默认显示条数", "", "d.Sessions.Count"},
	{"N06", "在侧栏显示子代理树", "", "d.Sessions.Tree"},
	{"N06", "添加项目时的起始目录", "", "d.Sessions.Start"},
	{"N06", "列表组织", "sessions/list", ""},
	{"N06", "收妥与归档", "sessions/archive", ""},
	{"N06", "项目入口", "sessions/project", ""},
	{"N07", "文件默认布局", "", "d.Files.Layout"},
	{"N07", "打开文件时收起会话栏", "", "d.Files.Collapse"},
	{"N07", "代码折行", "", "d.Files.Code"},
	{"N07", "表格折行", "", "d.Files.Table"},
	{"N07", "终端视觉折行", "", "d.Files.Terminal"},
	{"N07", "打开与阅读", "files/open", ""},
	{"N07", "视觉折行", "files/wrapping", ""},
	{"N07", "材料与打开方式", "files/materials", ""},
	{"N08", "文件列表", "", "d.Git.List"},
	{"N08", "差异布局", "", "d.Git.Layout"},
	{"N08", "差异折行", "", "d.Git.Wrap"},
	{"N08", "文件差异默认状态", "", "d.Git.Expanded"},
	{"N08", "说明格式", "", "d.Git.Style"},
	{"N08", "说明语言", "", "d.Git.Language"},
	{"N08", "补充要求", "", "d.Git.Instructions"},
	{"N08", "新分支名称前缀", "", "d.Git.Prefix"},
	{"N08", "差异阅读", "git/diff", ""},
	{"N08", "AI提交说明", "git/message", ""},
	{"N08", "分支与工作树", "git/branches", ""},
	{"N12", "新会话工作区", "", "workspace-default"},
	{"N12", "基线", "", "workspace-baseline"},
	{"N12", "子模块", "", "workspace-submodules"},
	{"N12", "新工作树位置", "", "workspace-location"},
	{"N12", "新会话工作区", "workspace/default", ""},
	{"N12", "当前执行位置", "workspace/current", ""},
	{"N12", "工作树", "workspace/worktrees", ""},
	{"N13", "归档后清理", "", "archive-clean"},
	{"N13", "保留内容", "", "archive-retention"},
	{"N13", "清理被弃内容的独占附件", "", "archive-exclusive"},
	{"N13", "恢复归档时重建历史", "", "archive-rebuild"},
	{"N13", "工作台存储", "storage/observation", ""},
	{"N13", "归档保留", "storage/retention", ""},
	{"N13", "立即清理", "storage/cleanup", ""},
	{"N14", "材料与记录", "access/materials", ""},
	{"N14", "工作台访问", "access/login", ""},
	{"N14", "消息渠道", "access/channels", ""},
	{"N19", "启用记忆同步插件", "", "sync-plugin"},
	{"N19", "工作台插件", "plugins/overview", ""},
	{"N20", "自动选择新会话", "", "sync-auto-new"},
	{"N20", "记忆同步规则", "sync/rules", ""},
	{"N02", "界面字体", "", "d.Model.Interface.Mode"},
	{"N02", "自定义字体族 · 界面字体", "", "d.Model.Interface.Custom"},
	{"N02", "字号 · 界面字体", "", "d.Model.Interface.Size"},
	{"N02", "等宽字体", "", "d.Model.Mono.Mode"},
	{"N02", "自定义字体族 · 等宽字体", "", "d.Model.Mono.Custom"},
	{"N02", "字号 · 等宽字体", "", "d.Model.Mono.Size"},
	{"N02", "输入区", "", "d.Model.Input.Mode"},
	{"N02", "自定义字体族 · 输入区", "", "d.Model.Input.Custom"},
	{"N02", "字号 · 输入区", "", "d.Model.Input.Size"},
	{"N02", "代码与差异", "", "d.Model.Code.Mode"},
	{"N02", "自定义字体族 · 代码与差异", "", "d.Model.Code.Custom"},
	{"N02", "字号 · 代码与差异", "", "d.Model.Code.Size"},
	{"N02", "终端", "", "d.Model.Terminal.Mode"},
	{"N02", "自定义字体族 · 终端", "", "d.Model.Terminal.Custom"},
	{"N02", "字号 · 终端", "", "d.Model.Terminal.Size"},
	{"N18", "默认模型", "", "default-model"},
	{"N18", "默认思考力度", "", "default-effort"},
	{"N18", "默认工作模式", "", "default-mode"},
	{"N18", "默认权限", "", "default-permission"},
	{"N18", "默认Fast · 当前目录未提供候选", "native/defaults", ""},
	{"N18", "容量不足自动续聊", "", "capacity-auto"},
	{"N18", "原生队列", "", "native-queue"},
	{"N18", "会话原生偏好", "", "native-session"},
	{"N18", "CLI 闲置自动回收", "", "native-idle"},
	{"N18", "全局新会话默认", "native/defaults", ""},
	{"N18", "容量不足自动续聊", "native/continuation", ""},
	{"N18", "模型目录管理", "native/models", ""},
	{"N18", "原生记忆正文", "native/memory", ""},
	{"N18", "CLI 原生直通", "native/direct", ""},
	{"N16", "功能检测", "about/detection", ""},
	{"N16", "版本与诊断", "about/diagnostics", ""},
	{"N16", "运行总览", "about/runtime", ""},
	{"N16", "帮助与许可", "about/licenses", ""},
	{"N18", "模型与回答", "native/model", ""},
	{"N18", "权限与命令执行", "native/permissions", ""},
	{"N18", "上下文与原生记忆", "native/context", ""},
	{"N18", "隐私与程序行为", "native/privacy", ""},
	{"N05", "Bark", "notifications/bark", ""},
	{"N05", "邮件", "notifications/mail", ""},
	{"N18", "原生型号", "", "model"},
	{"N18", "思考力度", "", "effort"},
	{"N18", "计划力度", "", "plan_effort"},
	{"N18", "服务档", "", "service_tier"},
	{"N18", "回答详略", "", "verbosity"},
	{"N18", "思考摘要", "", "summary"},
	{"N18", "命名权限方案", "", "profile"},
	{"N18", "审批策略", "", "approval"},
	{"N18", "文件访问范围", "", "sandbox"},
	{"N18", "网络搜索", "", "search"},
	{"N18", "登录式命令行", "", "login_shell-flag"},
	{"N18", "工具路径", "", "tool_path"},
	{"N18", "沙箱越界审批", "", "approval_sandbox-flag"},
	{"N18", "规则命中审批", "", "approval_rules-flag"},
	{"N18", "MCP审批", "", "approval_mcp-flag"},
	{"N18", "请求权限审批", "", "approval_request-flag"},
	{"N18", "执行策略审批", "", "approval_exec-flag"},
	{"N18", "上下文窗口 Token", "", "context_window"},
	{"N18", "压缩阈值 Token", "", "compact_threshold"},
	{"N18", "原生记忆总开关", "", "memory-flag"},
	{"N18", "生成原生记忆", "", "memory_generate-flag"},
	{"N18", "使用原生记忆", "", "memory_use-flag"},
	{"N18", "统计收集", "", "analytics-flag"},
	{"N18", "反馈", "", "feedback-flag"},
	{"N18", "启动检查更新", "", "check_update-flag"},
	{"N05", "启用事件 · 本轮完成", "", "source-0-enabled"},
	{"N05", "本轮完成 · 收件箱", "", "source-0-outlet-0"},
	{"N05", "本轮完成 · 系统通知", "", "source-0-outlet-1"},
	{"N05", "本轮完成 · 响铃", "", "source-0-outlet-2"},
	{"N05", "本轮完成 · Bark", "", "source-0-outlet-3"},
	{"N05", "本轮完成 · 邮件", "", "source-0-outlet-4"},
	{"N05", "启用事件 · 需要回答", "", "source-1-enabled"},
	{"N05", "需要回答 · 收件箱", "", "source-1-outlet-0"},
	{"N05", "需要回答 · 系统通知", "", "source-1-outlet-1"},
	{"N05", "需要回答 · 响铃", "", "source-1-outlet-2"},
	{"N05", "需要回答 · Bark", "", "source-1-outlet-3"},
	{"N05", "需要回答 · 邮件", "", "source-1-outlet-4"},
	{"N05", "启用事件 · 执行异常", "", "source-2-enabled"},
	{"N05", "执行异常 · 收件箱", "", "source-2-outlet-0"},
	{"N05", "执行异常 · 系统通知", "", "source-2-outlet-1"},
	{"N05", "执行异常 · 响铃", "", "source-2-outlet-2"},
	{"N05", "执行异常 · Bark", "", "source-2-outlet-3"},
	{"N05", "执行异常 · 邮件", "", "source-2-outlet-4"},
	{"N05", "启用事件 · 插件异常", "", "source-3-enabled"},
	{"N05", "插件异常 · 收件箱", "", "source-3-outlet-0"},
	{"N05", "插件异常 · 系统通知", "", "source-3-outlet-1"},
	{"N05", "插件异常 · 响铃", "", "source-3-outlet-2"},
	{"N05", "插件异常 · Bark", "", "source-3-outlet-3"},
	{"N05", "插件异常 · 邮件", "", "source-3-outlet-4"},
	{"N05", "启用事件 · 同步异常", "", "source-4-enabled"},
	{"N05", "同步异常 · 收件箱", "", "source-4-outlet-0"},
	{"N05", "同步异常 · 系统通知", "", "source-4-outlet-1"},
	{"N05", "同步异常 · 响铃", "", "source-4-outlet-2"},
	{"N05", "同步异常 · Bark", "", "source-4-outlet-3"},
	{"N05", "同步异常 · 邮件", "", "source-4-outlet-4"},
	{"N05", "启用事件 · 结果回传异常", "", "source-5-enabled"},
	{"N05", "结果回传异常 · 收件箱", "", "source-5-outlet-0"},
	{"N05", "结果回传异常 · 系统通知", "", "source-5-outlet-1"},
	{"N05", "结果回传异常 · 响铃", "", "source-5-outlet-2"},
	{"N05", "结果回传异常 · Bark", "", "source-5-outlet-3"},
	{"N05", "结果回传异常 · 邮件", "", "source-5-outlet-4"},
	{"N05", "启用事件 · 管理操作异常", "", "source-6-enabled"},
	{"N05", "管理操作异常 · 收件箱", "", "source-6-outlet-0"},
	{"N05", "管理操作异常 · 系统通知", "", "source-6-outlet-1"},
	{"N05", "管理操作异常 · 响铃", "", "source-6-outlet-2"},
	{"N05", "管理操作异常 · Bark", "", "source-6-outlet-3"},
	{"N05", "管理操作异常 · 邮件", "", "source-6-outlet-4"},
	{"N05", "启用事件 · 页面操作异常", "", "source-7-enabled"},
	{"N05", "页面操作异常 · 收件箱", "", "source-7-outlet-0"},
	{"N05", "页面操作异常 · 系统通知", "", "source-7-outlet-1"},
	{"N05", "页面操作异常 · 响铃", "", "source-7-outlet-2"},
	{"N05", "页面操作异常 · Bark", "", "source-7-outlet-3"},
	{"N05", "页面操作异常 · 邮件", "", "source-7-outlet-4"},
	{"N05", "启用", "", "d.Model.Bark.Enabled"},
	{"N05", "Bark服务地址", "", "d.Model.Bark.URL"},
	{"N05", "Bark只写凭据", "", "d.Model.Bark.Secret"},
	{"N05", "最大重试次数 · Bark", "", "d.Model.Bark.Retries"},
	{"N05", "重试间隔 · Bark", "", "d.Model.Bark.Delay"},
	{"N05", "超时时限 · Bark", "", "d.Model.Bark.Timeout"},
	{"N05", "启用邮件", "", "d.Model.Mail.Enabled"},
	{"N05", "邮件接法", "", "d.Model.Mail.Mode"},
	{"N05", "Gmail用户", "", "d.Model.Mail.User"},
	{"N05", "应用专用密码", "", "d.Model.Mail.Secret"},
	{"N05", "收件人", "", "d.Model.Mail.To"},
	{"N05", "可执行命令", "", "d.Model.Mail.Command"},
	{"N05", "notice账号", "", "d.Model.Mail.Account"},
	{"N05", "参数数组", "", "d.Model.Mail.Args"},
	{"N05", "只写环境变量", "", "d.Model.Mail.Environment"},
	{"N05", "最大重试次数 · 邮件", "", "d.Model.Mail.Retries"},
	{"N05", "重试间隔 · 邮件", "", "d.Model.Mail.Delay"},
	{"N05", "超时时限 · 邮件", "", "d.Model.Mail.Timeout"},
	{"N18", "显示别名 · 账号A", "", "account-A-alias"},
	{"N18", "显示别名 · 账号B", "", "account-B-alias"},
}

func settingsPagesMatches(query string) []mila.SettingsEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	var hits []mila.SettingsEntry
	if q == "" {
		return hits
	}
	for _, p := range settingsPageSpecs {
		if strings.Contains(strings.ToLower(p.Label+" "+p.Group+" "+p.ID), q) {
			hits = append(hits, mila.SettingsEntry{ID: p.ID, Label: p.Label, Detail: p.Group, Target: mila.SettingsTarget{Page: p.ID}})
		}
	}
	for i, p := range settingsSearchSpecs {
		if strings.Contains(strings.ToLower(p.Label), q) {
			hits = append(hits, mila.SettingsEntry{ID: fmt.Sprint("target-", i), Label: p.Label, Detail: settingsPagesLabel(p.Page), Target: mila.SettingsTarget{Page: p.Page, Group: p.Group, Field: p.Field}})
		}
	}
	return hits
}
func settingsPagesLabel(id string) string {
	for _, p := range settingsPageSpecs {
		if p.ID == id {
			return p.Label
		}
	}
	return id
}
func settingsPagesKnownTarget(t mila.SettingsTarget) bool {
	for _, p := range settingsSearchSpecs {
		if p.Page == t.Page && p.Group == t.Group && p.Field == t.Field {
			return true
		}
	}
	return false
}
