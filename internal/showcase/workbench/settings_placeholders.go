package workbench

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) renderSettingsGeneralPage(locale string, reduced bool) {
	langLabel := wbText(locale, "简体中文 (zh-Hans)", "English ("+locale+")")

	ui.ScrollView().Key("settings-page-general").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		TrackScroll(s.settings.generalScroll).Children(func() {
		ui.Column().Key("settings-general-center").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(24, 32, 36, 32)).Children(func() {
			settings.Page(settings.PageOptions{MaxWidth: 780}, func() {
				settings.PageHeader(settings.PageHeaderOptions{
					Title:        wbText(locale, "常规", "General"),
					Context:      wbText(locale, "桌面形态 · 主节点同步", "Desktop · Primary node sync"),
					Description:  wbText(locale, "基础语言、同步形态与工作台启动偏好。所有桌面设备通过主节点共享同一份默认配置。", "Language, sync profile, and desktop startup defaults shared via the primary node."),
					ReduceMotion: reduced,
				}).Key("general-head")

				settings.Section(settings.SectionOptions{
					Title: wbText(locale, "当前运行状态", "Current Profile"),
				}, func(sc *settings.Scope) {
					sc.Row(settings.RowOptions{
						Title:       wbText(locale, "界面语言", "Interface language"),
						Description: wbText(locale, "当前工作台跟随宿主语言环境渲染。", "Follows the active host locale."),
					}, func() {
						tag.Tag(langLabel, tag.Options{Size: tag.TagMedium}).Key("gen-lang-tag")
					}).Key("row-gen-lang")
					sc.Row(settings.RowOptions{
						Title:       wbText(locale, "设备形态分组", "Device form factor"),
						Description: wbText(locale, "跨 PC / macOS 桌面端统一同步布局与外观；移动端形态独立维护。", "Desktop layouts sync across Windows, macOS, and Linux; mobile profiles stay separate."),
					}, func() {
						tag.Tag(wbText(locale, "桌面工作台", "Desktop Workbench"), tag.Options{Size: tag.TagMedium, Tone: tag.TagBrand}).Key("gen-ff-tag")
					}).Key("row-gen-formfactor")
				}).Key("general-profile-sec")

				settings.Section(settings.SectionOptions{
					Title:       wbText(locale, "待逐页细化项", "Planned General Controls"),
					Description: wbText(locale, "骨架结构确认后再逐项接入真实行为与后端存储。", "To be wired once the overall settings layout is finalized."),
				}, func(sc *settings.Scope) {
					sc.Block(settings.BlockOptions{}, func() {
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
							for i, label := range []string{
								wbText(locale, "通知与提示音", "Notifications & sounds"),
								wbText(locale, "启动恢复上次会话", "Restore last session on launch"),
								wbText(locale, "更新通道与检查", "Release channel & updates"),
								wbText(locale, "配置导入 / 导出", "Import / Export preferences"),
							} {
								tag.Tag(label, tag.Options{Size: tag.TagMedium}).Key(fmt.Sprintf("gen-chip-%d", i))
							}
						})
					}).Key("general-roadmap-block")
				}).Key("general-roadmap-sec")
			}).Key("settings-general-col")
		})
	})
}

type settingsPlaceholderSpec struct {
	title       string
	description string
	subPages    []string
	detail      string
	actionLabel string
	onAction    func()
}

func (s *State) renderSettingsPlaceholderPage(locale string, page settingsPageID, reduced bool) {
	var spec settingsPlaceholderSpec
	switch page {
	case settingsPageRuntimes:
		spec = settingsPlaceholderSpec{
			title:       wbText(locale, "执行程序与模型", "Runtimes & Models"),
			description: wbText(locale, "集中管理各供应商连接状态、默认模型与思考档位、额度窗口与缓存自动化策略。", "Manage provider status, default models and reasoning tiers, quota windows, and cache policies."),
			subPages: []string{
				wbText(locale, "程序目录与默认模型", "Runtimes & default models"),
				wbText(locale, "模型路由与思考档", "Model routing & reasoning"),
				wbText(locale, "额度池与缓存策略", "Quota pools & cache policy"),
				wbText(locale, "Skill / MCP / 扩展", "Skills, MCP & extensions"),
			},
			detail: wbText(locale, "本页将以二级子页承载各执行程序的专属配置，避免把所有供应商选项塞进一张长表。", "This page will split provider-specific runtime controls into dedicated Level-2 tabs."),
		}
	case settingsPageNodes:
		spec = settingsPlaceholderSpec{
			title:       wbText(locale, "节点与项目", "Nodes & Projects"),
			description: wbText(locale, "物理主机连接、默认项目根目录、Worktree 存放策略与远端连接都在这里集中收口。", "Physical machine links, default workspace roots, and Worktree paths live exclusively here."),
			subPages: []string{
				wbText(locale, "主机节点与连通性", "Host nodes & connectivity"),
				wbText(locale, "默认目录与 Worktree 根路径", "Default roots & Worktree paths"),
				wbText(locale, "环境脚本与终端配置", "Shell & environment setup"),
			},
			detail:      wbText(locale, "多节点项目绑定与路径管理已接入「项目管理」页，可直接前往查看或编辑。", "Multi-node project bindings and directory mappings are already live in Project Management."),
			actionLabel: wbText(locale, "打开项目管理", "Open Project Management"),
			onAction: func() {
				s.activeRailID = railIDWorkspace
				s.openProjectsManager(locale)
				s.workspaceChanged()
			},
		}
	case settingsPageSecurity:
		spec = settingsPlaceholderSpec{
			title:       wbText(locale, "安全与权限", "Security & Permissions"),
			description: wbText(locale, "按全局默认规则统一管理执行审批档位、沙箱边界与高风险命令拦截。", "Configure global approval tiers, sandbox boundaries, and guarded command rules."),
			subPages: []string{
				wbText(locale, "全局权限档位", "Global permission tiers"),
				wbText(locale, "命令黑白名单", "Command allow / deny lists"),
				wbText(locale, "Workspace 文件边界", "Workspace file boundaries"),
			},
			detail: wbText(locale, "破坏性操作统一采用可撤销倒计时或长按确认，不再维护双套弹窗确认分支。", "Destructive actions uniformly use undo countdowns or hold-to-confirm without duplicate alert flows."),
		}
	default: // settingsPageStorage
		spec = settingsPlaceholderSpec{
			title:       wbText(locale, "存储与系统", "Storage & System"),
			description: wbText(locale, "可视化掌控会话历史、附件与 Worktree 磁盘占用，并提供可预期的一键归档与清理。", "Inspect session, attachment, and Worktree disk footprint with predictable cleanup and archiving."),
			subPages: []string{
				wbText(locale, "磁盘占用与清理", "Disk usage & cleanup"),
				wbText(locale, "会话归档与保留期", "Session archiving & retention"),
				wbText(locale, "日志、诊断与关于", "Logs, diagnostics & about"),
			},
			detail:      wbText(locale, "本页将重点补齐会话历史与 Worktree 磁盘可视化管理能力。", "This page will provide dedicated disk usage breakdowns for sessions, caches, and Worktrees."),
			actionLabel: wbText(locale, "查看已归档会话", "View archived sessions"),
			onAction: func() {
				s.activeRailID = railIDWorkspace
				s.leaveProjectsManager()
				s.closeNewSession()
				s.showArchived = true
				s.workspaceChanged()
			},
		}
	}

	ui.ScrollView().Key("settings-page-placeholder-"+string(page)).Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		TrackScroll(s.settings.placeholderScroll).Children(func() {
		ui.Column().Key("settings-placeholder-center").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(24, 32, 36, 32)).Children(func() {
			settings.Page(settings.PageOptions{MaxWidth: 780}, func() {
				settings.PageHeader(settings.PageHeaderOptions{
					Title:        spec.title,
					Description:  spec.description,
					ReduceMotion: reduced,
				}).Key("placeholder-head")

				settings.Section(settings.SectionOptions{
					Title: wbText(locale, "规划二级分区", "Planned Level-2 Sub-pages"),
				}, func(sc *settings.Scope) {
					sc.Block(settings.BlockOptions{}, func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
							ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
								for i, sub := range spec.subPages {
									tag.Tag(sub, tag.Options{Size: tag.TagMedium}).Key(fmt.Sprintf("ph-chip-%d", i))
								}
							})
							ui.Text(spec.detail).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Tertiary), style.LineHeight(1.5))
							}))
							if spec.actionLabel != "" && spec.onAction != nil {
								ui.Row().Children(func() {
									button.Button(spec.actionLabel, button.Options{
										Icon: icons.ArrowLeft(),
										Style: button.Style{
											Size:         button.Small,
											ReduceMotion: reduced,
										},
									}).Key("placeholder-action").OnClick(spec.onAction)
								})
							}
						})
					}).Key("placeholder-chips")
				}).Key("placeholder-roadmap")
			}).Key("settings-placeholder-col")
		})
	})
}
