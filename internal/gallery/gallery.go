// Package gallery is the interactive consumer used by the gallery command.
package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// State holds only this window's local demonstration state.
type State struct {
	CommandOutput            *CommandOutputDemo
	Terminal                 *TerminalSessionDemo
	SettingsPrograms         *SettingsProgramsDemo
	SettingsAccounts         *SettingsAccountsDemo
	SettingsNativeConfig     *SettingsNativeConfigDemo
	SettingsNativeResources  *SettingsNativeResourcesDemo
	SettingsPluginsSync      *SettingsPluginsSyncDemo
	SettingsWorkspace        *settingsWorkspaceDemo
	SettingsStorage          *settingsStorageDemo
	SettingsAccess           *settingsAccessDemo
	SettingsAbout            *settingsAboutDemo
	Usage                    *UsageReportDemo
	ManagedAgents            *ManagedAgentDemo
	ManagedResources         *ManagedResourceDemo
	Appearance               *mila.Appearance
	GitPanel                 *gitPanelDemo
	GitDiff                  *gitDiffDemo
	GitHistory               *gitHistoryDemo
	SettingsGeneral          *settingsGeneralDemo
	SettingsAppearance       *settingsAppearanceDemo
	SettingsChat             *settingsChatDemo
	SettingsShortcuts        *settingsShortcutsDemo
	SettingsNotifications    *settingsNotificationsDemo
	SettingsSessionsFilesGit *settingsSessionsFilesGitDemo
	Files                    *filesDemo
	TaskPanel                taskPanelDemo
	Runtime                  runtimeDemo
	Notifications            notificationInboxDemo
	OperationFeedback        operationFeedbackDemo
	MessageFlow              *messageFlowDemo
	MessageHistory           *messageHistoryDemo
	Chapters                 *chaptersDemo
	Compression              *compressionDemo
	PendingQueue             pendingQueueDemo
	NativeQueue              nativeQueueDemo
	RequestReader            requestReaderDemo
	Goals                    goalsDemo
	Recaps                   recapsDemo
	Sidechat                 sidechatDemo
	Environment              environmentDemo
	ContextReader            contextReaderDemo
	Proposal                 *proposalDemo
	ContextCapacity          contextDemo
	Preferences              statisticsPreferencesDemo
	SessionStatistics        sessionStatisticsDemo
	WorkingMetrics           workingMetricsDemo
	Elicitation              elicitationDemo
	Approvals                approvalDemo
	RoundError               roundErrorDemo
	Activity                 activityDemo
	Tasks                    taskDemo
	Questions                questionDemo
	Media                    mediaDemo
	Export                   exportDemo
	Archive                  archiveDemo
	Preparation              preparationDemo
	Directory                directoryDemo
	Names                    nameDemo
	Sessions                 sessionDemo
	Dark                     bool
	Page                     int
	Size                     mila.Size
	Disabled, Busy, Reduced  bool
	Count                    int
	Last                     string
	Scroll                   []ui.ScrollState
	Fields                   fieldState
	Navigation               navigationState
	Overlays                 overlayState
	Split                    splitState
	NavScroll                ui.ScrollState
	Collections              [2]collectionDemo
	Tree                     treeDemo
	Status                   statusDemo
	Reading                  *readingDemo
	Dates                    dateDemo
	Settings                 [2]*settingsDemo
}

// New returns the initial gallery model.
func New() *State {
	s := &State{CommandOutput: NewCommandOutputDemo(nil), Terminal: NewTerminalSessionDemo(nil, nil), SettingsPrograms: NewSettingsProgramsDemo(), SettingsAccounts: NewSettingsAccountsDemo(), SettingsNativeConfig: NewSettingsNativeConfigDemo(), SettingsNativeResources: NewSettingsNativeResourcesDemo(), SettingsPluginsSync: NewSettingsPluginsSyncDemo(), SettingsWorkspace: newSettingsWorkspaceDemo(), SettingsStorage: newSettingsStorageDemo(), SettingsAccess: newSettingsAccessDemo(), SettingsAbout: newSettingsAboutDemo(), Usage: NewUsageReportDemo(), ManagedAgents: NewManagedAgentDemo(), ManagedResources: NewManagedResourceDemo(), Appearance: mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceDark}), GitPanel: newGitPanelDemo(), GitDiff: newGitDiffDemo(), GitHistory: newGitHistoryDemo(), SettingsGeneral: newSettingsGeneralDemo(), SettingsAppearance: newSettingsAppearanceDemo(), SettingsChat: newSettingsChatDemo(), SettingsShortcuts: newSettingsShortcutsDemo(), SettingsNotifications: newSettingsNotificationsDemo(), SettingsSessionsFilesGit: newSettingsSessionsFilesGitDemo(), Files: newFilesDemo(), TaskPanel: newTaskPanelDemo(), Runtime: newRuntimeDemo(), Notifications: newNotificationInboxDemo(), OperationFeedback: newOperationFeedbackDemo(), MessageFlow: newMessageFlow(), MessageHistory: newMessageHistory(), Chapters: newChapters(), Compression: newCompression(), PendingQueue: newPendingQueueDemo(), NativeQueue: newNativeQueueDemo(), RequestReader: newRequestReaderDemo(), Goals: newGoalsDemo(), Recaps: newRecapsDemo(), Sidechat: newSidechatDemo(), Environment: newEnvironmentDemo(), ContextReader: newContextReaderDemo(), Proposal: newProposalDemo(), Scroll: make([]ui.ScrollState, PageCount()), ContextCapacity: newContextDemo(), Preferences: newStatisticsPreferences(), SessionStatistics: newSessionStatistics(), Elicitation: newElicitation(), Approvals: newApprovals(), RoundError: newRoundError(), Activity: newActivity(), Tasks: newTasks(), Questions: newQuestions(), Media: newMedia(), Export: newExport(), Archive: newArchive(), Preparation: newPreparation(), Directory: newDirectoryDemo(), Names: newNameDemo(), Sessions: newSessions(), Dates: newDates(), Settings: [2]*settingsDemo{newSettings(), newSettings()}, Dark: true, Reading: newReading(), Last: "尚未触发示例动作", Fields: newFields(), Navigation: newNavigation(), Split: splitState{Width: 360}, Collections: [2]collectionDemo{newCollection(), newCollection()}, Tree: newTree(), Status: newStatus()}
	s.bindTerminalAppearance()
	return s
}

var pageNames = []string{"主题与尺度", "按钮与动作组", "文本与正文", "数字与只写密钥", "选择与保存", "搜索选择", "分段与过滤", "页签导航", "菜单与子菜单", "提示与交互浮层", "弹窗与侧抽屉", "独立披露与面板头部", "分栏与恢复", "列表与查询分页", "数据表与完整字段", "层级树与文件行", "徽标与绑定键", "度量组成与进度", "Working与原轮结算", "加载空错与局部反馈", "Markdown与源码阅读", "代码与独立复制", "JSON与精确原文", "媒体与正文可用性", "设置目录与定位", "条件与高级设置", "日期与可取消过滤", "明确时间范围", "普通报告周期", "项目与会话导航", "行对象菜单与确认", "名称前缀与表情", "服务器目录与位置", "程序与准备选择", "归档、导出与分项结果", "附件与图片预览", "问题待答卡", "任务列表与四类详情", "工具与公开思考详情", "原生终轮错误", "命令、文件与权限审批", "表单、链接与不支持请求", "统计显示偏好", "上下文容量与分类", "计划阅读与提案审阅", "完整上下文阅读器", "持续目标与等待提示", "原轮即时回顾", "独立侧聊与来源", "执行环境", "消息、过程与原轮末", "历史阅读与真实最新", "轮次与章节目录", "每次独立原位压缩", "待发队列与整组操作", "原生队列与会话偏好", "一般请求与完成态阅读", "文件树与版本化正文", "完整任务面板", "运行总览与资源归属", "异常收件箱与出口结果", "后台操作与本窗反馈", "Git仓库与改动", "Git连续差异阅读", "Git提交记录", "常规设置 N01", "外观与字体 N02", "对话与输入 N03", "快捷键 N04", "通知 N05", "会话文件Git N06—08", "Token报告与年度活动", "Agent与共享资源", "受管资源库", "工作区 N12", "存储 N13", "数据访问与远程 N14—15", "检测与关于 N16", "程序与共享图标", "原生账号与登录阶段", "原生固定配置与稳定默认", "CLI原生五类资源与直通", "工作台插件与记忆同步", "命令结果与独立原文", "同会话CLI与独立Shell"}

// PageCount reports the available entries for command-line navigation.
func PageCount() int { return len(pageNames) }

var plus = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>`))

func action(c *ui.Context, key, label string, o mila.ButtonStyle, fn func()) {
	c.Key(key)
	mila.StyleButton(c, ui.Button(c, label), o).OnClick(fn)
}

func text(c *ui.Context, s string, size float32, color ui.Color) {
	ui.Text(c, s).FontSize(size).TextColor(color).LineHeight(1.55)
}
func section(c *ui.Context, title, description string, body func()) {
	ui.Column(c).Gap(12).Children(func() {
		ui.Text(c, title).FontSize(mila.FontSection).FontWeight(600)
		text(c, description, mila.FontBody, mila.Colors(c.Theme().Dark).Secondary)
		ui.Column(c).Padding(20).Gap(16).Radius(mila.RadiusPanel).Background(c.Theme().Surface).Children(body)
	})
}
func code(c *ui.Context, s string) {
	ui.Text(c, s).Font("monospace").FontSize(12).LineHeight(1.6).Padding(16).
		Background(mila.Colors(c.Theme().Dark).Inset).Radius(6).Selectable()
}

// View builds the same public library on desktop, in tests and on Wasm.
func (s *State) View(c *ui.Context) {
	if s.SettingsAppearance.Adopted && s.SettingsAppearance.Style != nil {
		s.Appearance = s.SettingsAppearance.Style
		s.Dark = s.Appearance.Theme.Dark
	}
	if s.Appearance == nil || s.Appearance.Theme.Dark != s.Dark {
		mode := mila.AppearanceLight
		if s.Dark {
			mode = mila.AppearanceDark
		}
		s.Appearance = mila.NewAppearance(mila.AppearanceOptions{Mode: mode})
	}
	s.SettingsAppearance.PreviewAppearance = s.Appearance
	c.SetTheme(s.Appearance.Theme)
	t := c.Theme()
	p := mila.Colors(s.Dark)
	width, _ := c.Size()
	narrow := width < 720
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		ui.Row(c).Padding(16, 24).Gap(12).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.5)).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, "mila / ui").FontSize(20).FontWeight(600).TextColor(p.Brand)
				text(c, "组件展厅 · 基础操作", 12, p.Tertiary)
			})
			label := "浅色主题"
			if !s.Dark {
				label = "深色主题"
			}
			action(c, "theme", label, mila.ButtonStyle{}, func() {
				s.Dark = !s.Dark
				s.SettingsAppearance.Adopted = false
				mode := mila.AppearanceLight
				if s.Dark {
					mode = mila.AppearanceDark
				}
				s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mode}))
			})
		})
		layout := ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
		if narrow {
			layout.Column()
		}
		layout.Children(func() {
			nav := ui.Scroll(c).TrackScroll(&s.NavScroll).Padding(24, 20).Gap(12)
			if narrow {
				nav.Row().Wrap().Padding(12, 20)
			} else {
				nav.Width(208).HeightPercent(100).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(.5))
			}
			nav.Children(func() {
				if narrow {
					label := pageNames[s.Page]
					ui.Select(c, &label, pageNames).Label("组件目录").FillWidth().OnChange(func() {
						for i, n := range pageNames {
							if n == label {
								s.Page = i
							}
						}
					})
					return
				}
				if !narrow {
					text(c, "组件目录", 12, p.Tertiary)
				}
				for i, name := range pageNames {
					v := mila.Quiet
					if i == s.Page {
						v = mila.Neutral
					}
					action(c, fmt.Sprint("nav", i), name, mila.ButtonStyle{Variant: v}, func() { s.Page = i })
				}
				if !narrow {
					text(c, "基础 / 字段 / 设置", 12, p.Tertiary)
				}
			})
			pad := float32(32)
			if narrow {
				pad = 20
			}
			c.Key(fmt.Sprint("page", s.Page))
			var container ui.Element
			if (s.Page < 24 || s.Page >= 26) && s.Page != 44 && s.Page != 45 && s.Page != 48 && s.Page != 51 && s.Page != 52 && (s.Page < 58 || (s.Page >= 62 && s.Page <= 64)) {
				container = ui.Scroll(c).TrackScroll(&s.Scroll[s.Page]).Grow(1).MinWidth(0).Padding(pad).Gap(28)
			} else {
				container = ui.Column(c).Grow(1).MinWidth(0).MinHeight(0)
			}
			container.Children(func() {
				if (s.Page >= 58 && s.Page <= 61) || s.Page >= 65 {
					available := width - 208 - 2*pad
					if narrow {
						available = width - 2*pad
					}
					ui.Column(c).Fill().Padding(pad).Children(func() {
						switch s.Page {
						case 58:
							s.TaskPanel.view(c, available)
						case 59:
							s.Runtime.View(c)
						case 60:
							s.Notifications.View(c)
						case 61:
							s.OperationFeedback.View(c)
						case 65:
							s.SettingsGeneral.Host.Width = available - 40
							s.SettingsGeneral.View(c)
						case 66:
							s.SettingsAppearance.Host.Width = available - 40
							s.SettingsAppearance.View(c)
						case 67:
							s.SettingsChat.Host.Width = available - 40
							s.SettingsChat.View(c)
						case 68:
							s.SettingsShortcuts.Width = available - 40
							s.SettingsShortcuts.View(c)
						case 69:
							s.SettingsNotifications.Host.Width = available - 40
							s.SettingsNotifications.View(c)
						case 70:
							s.SettingsSessionsFilesGit.Host.Width = available - 40
							s.SettingsSessionsFilesGit.View(c)
						case 71:
							s.Usage.Appearance = s.Appearance
							s.Usage.View(c)
						case 72:
							s.ManagedAgents.Appearance = s.Appearance
							s.ManagedAgents.View(c)
						case 73:
							s.ManagedResources.View(c)
						case 74:
							s.SettingsWorkspace.Host.Width = available - 40
							s.SettingsWorkspace.View(c)
						case 75:
							s.SettingsStorage.Host.Width = available - 40
							s.SettingsStorage.View(c)
						case 76:
							s.SettingsAccess.Host.Width = available - 40
							s.SettingsAccess.View(c)
						case 77:
							s.SettingsAbout.Host.Width = available - 40
							s.SettingsAbout.Appearance = s.Appearance
							s.SettingsAbout.View(c)
						case 78:
							s.SettingsPrograms.Host.Width = available - 40
							s.SettingsPrograms.View(c)
						case 79:
							s.SettingsAccounts.Host.Width = available - 40
							s.SettingsAccounts.View(c)
						case 80:
							s.SettingsNativeConfig.Host.Width = available - 40
							s.SettingsNativeConfig.View(c)
						case 81:
							s.SettingsNativeResources.Host.Width = available - 40
							s.SettingsNativeResources.View(c)
						case 82:
							s.SettingsPluginsSync.Host.Width = available - 40
							s.SettingsPluginsSync.View(c)
						case 83:
							ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().TrackScroll(&s.Scroll[83]).Children(func() { s.CommandOutput.View(c) })
						case 84:
							s.Terminal.View(c)
						}
					})
					return
				}
				if s.Page == 51 || s.Page == 52 {
					ui.Column(c).Fill().Padding(pad).Children(func() {
						if s.Page == 51 {
							s.MessageHistory.View(c)
						} else {
							s.Chapters.View(c)
						}
					})
					return
				}
				if s.Page == 48 {
					ui.Column(c).Fill().Padding(pad).Children(func() { s.Sidechat.View(c) })
					return
				}
				if s.Page == 45 {
					ui.Column(c).Fill().Padding(pad).Children(func() { s.ContextReader.View(c) })
					return
				}
				if s.Page == 44 {
					ui.Column(c).Fill().Padding(pad).Children(func() { s.Proposal.View(c) })
					return
				}
				if s.Page >= 24 && s.Page <= 25 {
					available := width - 208
					if narrow {
						available = width
					}
					s.settings(c, available, narrow)
					return
				}
				if s.Page == 62 {
					s.GitPanel.View(c)
				} else if s.Page == 63 {
					s.GitDiff.Appearance = s.Appearance
					s.GitDiff.View(c)
				} else if s.Page == 64 {
					s.GitHistory.Appearance = s.Appearance
					s.GitHistory.View(c)
				} else if s.Page == 57 {
					s.Files.View(c)
				} else if s.Page == 50 {
					s.MessageFlow.View(c)
				} else if s.Page == 53 {
					s.Compression.View(c)
				} else if s.Page == 54 {
					s.PendingQueue.View(c)
				} else if s.Page == 55 {
					s.NativeQueue.View(c)
				} else if s.Page == 56 {
					s.RequestReader.View(c)
				} else if s.Page == 46 {
					s.Goals.View(c)
				} else if s.Page == 47 {
					s.Recaps.View(c)
				} else if s.Page == 49 {
					s.Environment.View(c)
				} else if s.Page == 43 {
					s.contextCapacity(c)
				} else if s.Page == 42 {
					s.statisticsPreferences(c)
				} else if s.Page == 41 {
					s.elicitation(c)
				} else if s.Page == 40 {
					s.approvals(c)
				} else if s.Page == 39 {
					s.roundError(c)
				} else if s.Page == 38 {
					s.activity(c)
				} else if s.Page == 37 {
					s.tasks(c)
				} else if s.Page == 36 {
					s.questions(c)
				} else if s.Page == 35 {
					s.media(c)
				} else if s.Page == 34 {
					s.archive(c)
					s.export(c)
				} else if s.Page == 33 {
					s.preparation(c, width < 1000)
				} else if s.Page == 32 {
					s.directory(c)
				} else if s.Page == 31 {
					s.nameEditing(c)
				} else if s.Page >= 29 {
					s.sessions(c)
				} else if s.Page >= 26 {
					s.dates(c)
				} else if s.Page == 0 {
					s.foundation(c)
				} else if s.Page == 1 {
					s.buttons(c)
				} else if s.Page < 5 {
					s.fields(c, narrow)
				} else if s.Page < 9 {
					s.navigation(c)
				} else if s.Page >= 20 {
					s.reading(c)
				} else if s.Page >= 16 {
					if s.Page == 18 {
						s.workingMetrics(c)
						s.status(c)
						s.sessionStatistics(c)
					} else {
						s.status(c)
					}
				} else if s.Page == 15 {
					s.fileTree(c)
				} else if s.Page >= 13 {
					s.collections(c)
				} else if s.Page == 12 {
					s.splits(c)
				} else {
					s.overlays(c)
				}
				text(c, "mila-ui · MyGo 0.8.3 · 本地组件示例", 12, p.Tertiary)
			})
		})
	})
}
func (s *State) foundation(c *ui.Context) {
	t := c.Theme()
	p := mila.Colors(s.Dark)
	ui.Column(c).Gap(8).Children(func() {
		text(c, "FOUNDATION / 01", 12, p.Brand)
		ui.Text(c, "安静的底色，清楚的操作。").FontSize(mila.FontTitle).FontWeight(600)
		text(c, "共用主题与尺度，让下一块配件自然接上。", 14, p.Secondary)
	})
	section(c, "颜色有各自的职责", "暖中性色组织内容；clay承载品牌，blue标记交互。", func() {
		mila.ActionGroup(c).Gap(20).Children(func() {
			for _, x := range []struct {
				name string
				col  ui.Color
			}{{"品牌 · clay", p.Brand}, {"交互 · blue", t.Accent}, {"危险", t.Danger}, {"成功", t.Success}, {"提示", t.Warning}} {
				ui.Column(c).Gap(8).Children(func() { ui.Box(c).Size(44, 24).Radius(6).Background(x.col); text(c, x.name, 12, p.Secondary) })
			}
		})
	})
	section(c, "文字与空间", "采用系统字体与CJK回退；数值均为MyGo DIP。", func() {
		ui.Text(c, "标题 / 清楚表达当前任务").FontSize(mila.FontTitle).FontWeight(600)
		ui.Text(c, "区块 / 让相关内容靠近").FontSize(mila.FontSection).FontWeight(600)
		text(c, "正文 14 · 主要说明与长中文内容", 14, t.Text)
		text(c, "辅助 · 标签、说明与次要信息", 14, p.Secondary)
		text(c, "元信息 12 · 来源与版本", 12, p.Tertiary)
		text(c, "不可用文字 · 与控件禁用状态配合", 12, p.Muted)
		text(c, "间距 4 / 6 / 12 / 24 / 32     圆角 6 / 12", 12, p.Secondary)
	})
	section(c, "实际控件尺度", "紧凑用于密集指针界面，标准用于普通操作，触屏选择44。", func() {
		mila.ActionGroup(c).Children(func() {
			for _, x := range []struct {
				size mila.Size
				name string
			}{{mila.Small, "紧凑 · 28"}, {mila.Medium, "标准 · 36"}, {mila.Large, "触屏 · 44"}} {
				action(c, x.name, x.name, mila.ButtonStyle{Size: x.size}, func() { s.Last = x.name })
			}
		})
		text(c, "本地示例："+s.Last, 12, p.Tertiary)
		code(c, "c.SetTheme(mila.Theme(dark))\n// c.Theme().Space(3) = 12 DIP\n// mila.FontBody / mila.IconDefault")
	})
}
func (s *State) buttons(c *ui.Context) {
	p := mila.Colors(s.Dark)
	ui.Column(c).Gap(8).Children(func() {
		text(c, "COMPONENT / 02", 12, p.Brand)
		ui.Text(c, "按钮与动作组").FontSize(mila.FontTitle).FontWeight(600)
		text(c, "按动作的重要程度选用；行为始终来自原生按钮。", 14, p.Secondary)
	})
	section(c, "试一试", "这些动作只更新下方的本地示例记录。", func() {
		mila.ActionGroup(c).Children(func() {
			for _, v := range []struct {
				v     mila.Variant
				label string
			}{{mila.Primary, "主要动作"}, {mila.Neutral, "普通动作"}, {mila.Quiet, "弱操作"}, {mila.Danger, "移除示例"}} {
				action(c, v.label, v.label, mila.ButtonStyle{Variant: v.v, Size: s.Size, Disabled: s.Disabled, Busy: s.Busy, ReduceMotion: s.Reduced}, func() { s.Count++; s.Last = v.label })
			}
		})
		ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("icon-action")
			b := mila.StyleButton(c, ui.Button(c, ""), mila.ButtonStyle{Size: s.Size, IconOnly: true, Disabled: s.Disabled, Busy: s.Busy, ReduceMotion: s.Reduced}).Label("增加示例计数").Tooltip("增加示例计数")
			b.Children(func() { ui.Icon(c, plus).Size(s.Size.IconSize(), s.Size.IconSize()) }).OnClick(func() { s.Count++; s.Last = "图标动作" })
			c.Key("long-action")
			b = mila.StyleButton(c, ui.Button(c, ""), mila.ButtonStyle{Size: s.Size, Disabled: s.Disabled, Busy: s.Busy, ReduceMotion: s.Reduced}).Label("添加一项中文示例")
			b.Children(func() {
				ui.Icon(c, plus).Size(s.Size.IconSize(), s.Size.IconSize())
				ui.Text(c, "添加一项中文示例").SingleLine()
			}).OnClick(func() { s.Count++; s.Last = "添加一项中文示例" })
		})
		ui.Text(c, fmt.Sprintf("本地示例计数：%03d", s.Count)).FontFeatures("tnum").FontWeight(600)
		status := "可操作"
		if s.Disabled {
			status = "已禁用"
		}
		if s.Busy {
			status = "处理中 · 仅演示状态，不运行任务"
		}
		text(c, status+"\n最近动作："+s.Last, 12, p.Secondary)
	})
	section(c, "状态与尺寸", "可用Tab / Shift+Tab移动，Enter / Space激活；禁用与处理中不接收动作。", func() {
		mila.ActionGroup(c).Children(func() {
			for _, x := range []struct {
				size  mila.Size
				label string
			}{{mila.Small, "紧凑 28"}, {mila.Medium, "标准 36"}, {mila.Large, "触屏 44"}} {
				v := mila.Quiet
				if s.Size == x.size {
					v = mila.Neutral
				}
				action(c, x.label, x.label, mila.ButtonStyle{Variant: v}, func() { s.Size = x.size })
			}
		})
		ui.Checkbox(c, &s.Disabled, "禁用示例按钮")
		ui.Checkbox(c, &s.Busy, "处理中（手动切换）")
		ui.Checkbox(c, &s.Reduced, "减少按压动效")
		text(c, "处理中保留文字与占位。真实任务的开始、结束和错误由调用方管理。", 12, p.Secondary)
	})
	section(c, "使用同一份库", "主操作每区一个；删除等危险动作使用明确动词。图标动作需提供名称和提示。", func() {
		code(c, "c.Key(\"confirm\")\nb := ui.Button(c, \"确认\")\nstyle := mila.ButtonStyle{\n    Variant: mila.Primary,\n    Busy: state.Working,\n}\nmila.StyleButton(c, b, style).\n    OnClick(confirm)")
		text(c, "组合：mila.ActionGroup(c).Children(...)\n完整用法：docs/buttons.md\n源码：button.go / theme.go", 12, p.Secondary)
	})
}
