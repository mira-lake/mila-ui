// Package gallery is the interactive consumer used by the gallery command.
package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// State holds only this window's local demonstration state.
type State struct {
	// ComponentsOnly omits the archived full-page assemblies from public previews.
	locale          string
	setLocale       func(string)
	Browser         browserState
	ComponentsOnly  bool
	PreviewVersion  string
	PreviewCommit   string
	FullSettings    *SettingsPagesDemo
	Workbench       *WorkbenchScenesDemo
	Mode            string
	Query, Category string
	closed          bool
	update          func(func())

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
	Sidebar                  sidebarDemo
	ButtonFamily             buttonFamilyDemo
	InputFamily              inputFamilyDemo
	StatusIndicator          statusIndicatorDemo
	TaskChecklist            taskChecklistFamily
	Steppers                 stepperFamily
	Tabs                     tabsFamily
	Breadcrumbs              breadcrumbFamily
	Tags                     tagFamily
	Badges                   badgeFamily
	NoticeFamily             notificationFamily
	PieCharts                pieChartFamily
	BarCharts                barChartFamily
	AreaCharts               areaChartFamily
	LineCharts               lineChartFamily
	WorkingBars              workingBarFamily
	Links                    linkFamily
	Menus                    menuFamily
	HoldMenus                holdMenuFamily
	Sliders                  sliderFamily
	Selects                  selectFamily
	Switches                 switchFamily
	Checkboxes               checkboxFamily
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
	s := &State{Sidebar: newSidebarDemo(), Steppers: newStepperFamily(), Tabs: newTabsFamily(), Tags: newTagFamily(), Badges: newBadgeFamily(), Links: newLinkFamily(), Menus: newMenuFamily(), HoldMenus: newHoldMenuFamily(), Sliders: newSliderFamily(), Selects: newSelectFamily(), Switches: newSwitchFamily(), Checkboxes: newCheckboxFamily(), TaskChecklist: newTaskChecklists(), CommandOutput: NewCommandOutputDemo(nil), Terminal: NewTerminalSessionDemo(nil, nil), SettingsPrograms: NewSettingsProgramsDemo(), SettingsAccounts: NewSettingsAccountsDemo(), SettingsNativeConfig: NewSettingsNativeConfigDemo(), SettingsNativeResources: NewSettingsNativeResourcesDemo(), SettingsPluginsSync: NewSettingsPluginsSyncDemo(), SettingsWorkspace: newSettingsWorkspaceDemo(), SettingsStorage: newSettingsStorageDemo(), SettingsAccess: newSettingsAccessDemo(), SettingsAbout: newSettingsAboutDemo(), Usage: NewUsageReportDemo(), ManagedAgents: NewManagedAgentDemo(), ManagedResources: NewManagedResourceDemo(), Appearance: mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceDark}), GitPanel: newGitPanelDemo(), GitDiff: newGitDiffDemo(), GitHistory: newGitHistoryDemo(), SettingsGeneral: newSettingsGeneralDemo(), SettingsAppearance: newSettingsAppearanceDemo(), SettingsChat: newSettingsChatDemo(), SettingsShortcuts: newSettingsShortcutsDemo(), SettingsNotifications: newSettingsNotificationsDemo(), SettingsSessionsFilesGit: newSettingsSessionsFilesGitDemo(), Files: newFilesDemo(), TaskPanel: newTaskPanelDemo(), Runtime: newRuntimeDemo(), Notifications: newNotificationInboxDemo(), OperationFeedback: newOperationFeedbackDemo(), Chapters: newChapters(), Compression: newCompression(), PendingQueue: newPendingQueueDemo(), NativeQueue: newNativeQueueDemo(), RequestReader: newRequestReaderDemo(), Goals: newGoalsDemo(), Recaps: newRecapsDemo(), Sidechat: newSidechatDemo(), Environment: newEnvironmentDemo(), ContextReader: newContextReaderDemo(), Proposal: newProposalDemo(), Scroll: make([]ui.ScrollState, PageCount()), ContextCapacity: newContextDemo(), Preferences: newStatisticsPreferences(), SessionStatistics: newSessionStatistics(), Elicitation: newElicitation(), Approvals: newApprovals(), RoundError: newRoundError(), Activity: newActivity(), Tasks: newTasks(), Questions: newQuestions(), Media: newMedia(), Export: newExport(), Archive: newArchive(), Preparation: newPreparation(), Directory: newDirectoryDemo(), Names: newNameDemo(), Sessions: newSessions(), Dates: newDates(), Settings: [2]*settingsDemo{newSettings(), newSettings()}, Dark: true, Reading: newReading(), Last: "尚未触发示例动作", Fields: newFields(), Navigation: newNavigation(), Split: splitState{Width: 360}, Collections: [2]collectionDemo{newCollection(), newCollection()}, Tree: newTree(), Status: newStatus()}
	s.WorkingBars = newWorkingBarFamily()
	s.LineCharts = newLineChartFamily()
	s.bindTerminalAppearance()
	return s
}

func (s *State) ensureMessageFlow() *messageFlowDemo {
	if s.MessageFlow == nil {
		d := newMessageFlow()
		if s.closed {
			for _, r := range d.Flows {
				r.Close()
			}
		}
		s.MessageFlow = d
	}
	return s.MessageFlow
}

func (s *State) ensureMessageHistory() *messageHistoryDemo {
	if s.MessageHistory == nil {
		d := newMessageHistory()
		if s.closed {
			d.State.CloseRequests()
			for _, r := range d.Flow.Flows {
				r.Close()
			}
		}
		s.MessageHistory = d
	}
	return s.MessageHistory
}

func (s *State) ensureFullSettings() *SettingsPagesDemo {
	if s.FullSettings == nil {
		d := NewSettingsPagesDemo()
		d.OnReturn = func() { s.Mode = "workbench" }
		d.AdoptAppearance = func(a *mila.Appearance) {
			s.SettingsAppearance.Adopted = false
			s.AdoptAppearance(a)
			if s.Workbench != nil {
				s.Workbench.SetAppearance(a)
			}
		}
		if s.update != nil {
			d.Update = s.publish
		}
		if s.closed {
			d.Close()
		}
		s.FullSettings = d
	}
	return s.FullSettings
}

// pageNames is a derived compatibility view for the original demo bodies.
var pageNames []string

func init() { pageNames = legacyPageNames() }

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
func (s *State) componentView(c *ui.Context) {
	t := c.Theme()
	p := mila.Colors(s.Dark)
	width, _ := c.Size()
	narrow := width < 720
	ui.Column(c).Fill().Background(t.Background).Children(func() {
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
					labels := make([]string, PageCount())
					for _, entry := range Catalog() {
						labels[entry.Index] = catalogLabel(entry, entry.Name)
					}
					label := labels[s.Page]
					ui.Select(c, &label, labels).Label("组件目录").FillWidth().OnChange(func() {
						for i, n := range labels {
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
				mila.StyleInput(c, ui.TextInput(c, &s.Query)).Label("搜索名称或用途").FillWidth()
				categories := append([]string{"全部分类"}, catalogCategories...)
				if s.Category == "" {
					s.Category = "全部分类"
				}
				ui.Select(c, &s.Category, categories).Label("分类").FillWidth()
				for _, entry := range SearchCatalog(s.Query, s.Category) {
					i := entry.Index
					v := mila.Quiet
					if i == s.Page {
						v = mila.Neutral
					}
					c.Key(fmt.Sprint("nav", i))
					mila.StyleButton(c, ui.Button(c, catalogLabel(entry, entry.Name)), mila.ButtonStyle{Variant: v}).
						FillWidth().Justify(ui.Start).OnClick(func() { s.Page = i })
				}

				if !narrow {
					text(c, "基础 / 字段 / 设置", 12, p.Tertiary)
				}
			})
			pad := float32(32)
			if narrow {
				pad = 20
			}
			viewportWidth := width
			if !narrow {
				viewportWidth -= 208
			}
			viewportWidth = componentViewportWidth(s.Page, viewportWidth, pad)
			s.componentBody(c, viewportWidth, pad, narrow)
		})
	})
}

// componentBody retains the original interactive example under the showcase shell.
func (s *State) componentBody(c *ui.Context, viewportWidth, pad float32, narrow bool) {
	entry := catalogEntry(s.Page)
	size := demoSize{viewportWidth, max(float32(0), viewportWidth-2*pad), pad, narrow}
	c.Key(fmt.Sprint("page", s.Page))
	var container ui.Element
	if entry.frame == scrollFrame {
		container = ui.Scroll(c).TrackScroll(&s.Scroll[s.Page]).Grow(1).MinWidth(0).Padding(pad).Gap(28)
	} else {
		container = ui.Column(c).Grow(1).MinWidth(0).MinHeight(0)
	}
	container.MaxWidth(viewportWidth).Children(func() {
		if entry.frame == insetFrame {
			ui.Column(c).Fill().Padding(pad).Children(func() { entry.render(s, c, size) })
			return
		}
		entry.render(s, c, size)
		if entry.frame == scrollFrame {
			text(c, "mila-ui · MyGo 0.8.3 · 本地组件示例", 12, mila.Colors(s.Dark).Tertiary)
		}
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
