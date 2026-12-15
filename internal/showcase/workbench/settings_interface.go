package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const (
	ifaceSubSidebar      = "sidebar"
	ifaceSubConversation = "conversation"
	ifaceSubCompanion    = "companion"
	ifaceSubTools        = "tools"
	ifaceSubFiles        = "files"

	ifaceTopicWorktrees    = "worktrees"
	ifaceTopicNodes        = "nodes"
	ifaceTopicGuides       = "guides"
	ifaceTopicWorkers      = "workers"
	ifaceTopicRuntimeTag   = "runtime"
	ifaceTopicHoverCard    = "hovercard"
	ifaceTopicReveal       = "reveal"
	ifaceTopicJump         = "jump"
	ifaceTopicWorktreePeek = "peek"
	ifaceTopicDragCollapse = "drag_collapse"
)

type ifacePresetMode string

const (
	ifacePresetFull    ifacePresetMode = "full"
	ifacePresetMinimal ifacePresetMode = "minimal"
	ifacePresetCustom  ifacePresetMode = "custom"
)

func (st *settingsInterfaceState) ensureSeeded(locale string) {
	if st.activeSubTab == nil {
		st.activeSubTab = ui.NewSignal(ifaceSubSidebar)
		st.cardScroll = ui.NewScrollState()
		st.cardOffsets = make(map[string]float32)
		st.sidebarPinned = ui.NewSignal(true)
		st.sidebarTopic = ui.NewSignal(ifaceTopicWorktrees)
		st.sidebarRevealSeq = ui.NewSignal(uint64(0))
		st.sidebarDemoScroll = ui.NewScrollState()
		st.convPinned = ui.NewSignal(true)
		st.convScroll = ui.NewScrollState()
		st.sidebarDemo.init()
		st.convDemo.init()
	}
	if len(st.sidebarDemoProjects) == 0 || st.sidebarDemoLocale != locale {
		st.sidebarDemoLocale = locale
		st.sidebarDemoProjects = buildSettingsSidebarDemoProjects(locale)
	}
	if st.convDemoSeededLoc != locale {
		st.convDemoSeededLoc = locale
		if st.convDemoComposer.Text == "" {
			st.convDemoComposer.Text = wbText(
				locale,
				"核对顶部状态条、输入框与底部环境条的实时变化",
				"Verify live updates across WorkingBar, composer, and environment bar",
			)
		}
	}
}

func buildSettingsSidebarDemoProjects(locale string) []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "demo-proj-ui", Label: "studio-app", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "demo-wt-main", Branch: "main", Node: "node-west", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "demo-sess-shell", Title: wbText(locale, "桌面壳层与侧栏装配", "Desktop shell and sidebar wiring"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: status.SessionRunning},
						},
						{
							ID: "demo-sess-contrast", Title: wbText(locale, "纯黑外观对比度复核", "OLED contrast check"),
							ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: status.SessionIdle, Unread: true},
						},
					},
				},
				{
					ID: "demo-wt-feat", Branch: "feat/settings", Node: "workstation-a", Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "demo-sess-review", Title: wbText(locale, "异源审阅与回归检查", "Cross-review and regression"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent, ActiveWorkers: 1,
							Status: sidebar.SessionStatus{Tone: status.SessionWaiting},
						},
						{
							ID: "demo-sess-cli", Title: wbText(locale, "本地构建与单测终端", "Local build and test CLI"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeCLI,
							Status: sidebar.SessionStatus{Tone: status.SessionHibernated},
						},
					},
				},
			},
		},
	}
}

func (s *State) currentInterfacePreset() ifacePresetMode {
	if s.isInterfaceFullDefault() {
		return ifacePresetFull
	}
	if s.isInterfaceMinimalPreset() {
		return ifacePresetMinimal
	}
	return ifacePresetCustom
}

func (s *State) companionCardDiffCount() int {
	n := 0
	if !s.b2Prefs.IsVisible(b2CardEnvID) {
		n++
	}
	if !s.b2Prefs.IsVisible(b2CardContextID) {
		n++
	}
	if !s.b2Prefs.IsVisible(b2CardCollabID) {
		n++
	}
	if s.b2Prefs.IsVisible(b2CardPlanID) {
		n++
	}
	return n
}

func (s *State) isInterfaceFullDefault() bool {
	return s.interfaceModifiedCount() == 0
}

func (s *State) isInterfaceMinimalPreset() bool {
	p := s.nav.prefs
	return p.HideWorktrees &&
		p.HideWorktreeNodes &&
		p.HideWorktreeGuides &&
		p.HideWorkerBadges &&
		p.HideRuntimeTag &&
		p.DisableHoverCard &&
		p.DisableReveal &&
		s.uiPrefs.workingMinimal &&
		s.uiPrefs.workingHideActivity &&
		s.hideSessionEnvFooter &&
		s.uiPrefs.composerHideUsageBorder &&
		s.b2Prefs.GlobalDisabled
}

func (s *State) interfaceModifiedCount() int {
	n := s.companionCardDiffCount()
	p := s.nav.prefs
	for _, diff := range []bool{
		p.HideWorktrees,
		p.HideWorktreeNodes,
		p.HideWorktreeGuides,
		p.HideWorkerBadges,
		p.HideRuntimeTag,
		p.DisableHoverCard,
		p.DisableReveal,
		s.uiPrefs.sidebarJumpDisabled,
		s.uiPrefs.sidebarWorktreePeekDisabled,
		s.dragCollapse,
		s.uiPrefs.workingMinimal,
		s.uiPrefs.workingHideActivity,
		s.hideSessionEnvFooter,
		s.uiPrefs.composerPlanTint,
		s.uiPrefs.composerHideUsageBorder,
		s.uiPrefs.defaultCachePolicy != threadpanel.CachePolicyOff,
		s.b2Prefs.GlobalDisabled,
	} {
		if diff {
			n++
		}
	}
	return n
}

func (s *State) applyInterfaceFullPreset() {
	s.nav.prefs.HideWorktrees = false
	s.nav.prefs.HideWorktreeNodes = false
	s.nav.prefs.HideWorktreeGuides = false
	s.nav.prefs.HideWorkerBadges = false
	s.nav.prefs.HideRuntimeTag = false
	s.nav.prefs.DisableHoverCard = false
	s.nav.prefs.DisableReveal = false
	s.dragCollapse = false
	s.uiPrefs = wbUIPrefs{}
	s.hideSessionEnvFooter = false
	s.b2Prefs.GlobalDisabled = false
	s.b2Prefs.SetVisible(b2CardEnvID, true)
	s.b2Prefs.SetVisible(b2CardContextID, true)
	s.b2Prefs.SetVisible(b2CardCollabID, true)
	s.b2Prefs.SetVisible(b2CardPlanID, false)
	s.settings.iface.convDemoComposer.PlanMode = false
	s.settings.iface.convDemoComposer.Refresh()
	s.workspaceChanged()
	s.nav.notifyPrefsChange()
}

func (s *State) applyInterfaceMinimalPreset() {
	s.nav.prefs.HideWorktrees = true
	s.nav.prefs.HideWorktreeNodes = true
	s.nav.prefs.HideWorktreeGuides = true
	s.nav.prefs.HideWorkerBadges = true
	s.nav.prefs.HideRuntimeTag = true
	s.nav.prefs.DisableHoverCard = true
	s.nav.prefs.DisableReveal = true
	s.uiPrefs.workingMinimal = true
	s.uiPrefs.workingHideActivity = true
	s.hideSessionEnvFooter = true
	s.uiPrefs.composerHideUsageBorder = true
	s.b2Prefs.GlobalDisabled = true
	s.workspaceChanged()
	s.nav.notifyPrefsChange()
}

func (s *State) renderSettingsInterfacePage(
	locale string,
	hasSideStage bool,
	leftBg style.Color,
	reduced bool,
) {
	st := &s.settings.iface
	st.ensureSeeded(locale)

	side := s.settingsSideStage(hasSideStage)
	st.sidebarDemo.bind(reduced, true)
	st.convDemo.bind(reduced, false)
	preset := ui.NewMemo(func() string {
		s.observeWorkspace()
		return string(s.currentInterfacePreset())
	})
	selectedPreset := settingsControl(func() string {
		if preset.Get() == string(ifacePresetCustom) {
			return ""
		}
		return preset.Get()
	})
	modified := ui.NewMemoFunc(func() *[3]bool {
		s.observeWorkspace()
		return &[3]bool{s.sidebarSettingsModified(), s.conversationSettingsModified(), s.companionSettingsModified()}
	}, func(a, b *[3]bool) bool { return *a == *b })
	subItems := func() []settings.SubNavItem {
		flags := modified.Get()
		return []settings.SubNavItem{
			{
				ID:       ifaceSubSidebar,
				Label:    wbText(locale, "侧栏与 Worktree", "Sidebar & Worktree"),
				Icon:     icons.PanelLeft(),
				Modified: flags[0],
			},
			{
				ID:       ifaceSubConversation,
				Label:    wbText(locale, "对话与输入", "Conversation & Input"),
				Icon:     icons.MessageSquare(),
				Modified: flags[1],
			},
			{
				ID:       ifaceSubCompanion,
				Label:    wbText(locale, "辅助面板", "Companion Panel"),
				Icon:     icons.Layers(),
				Modified: flags[2],
			},
			{
				ID:    ifaceSubTools,
				Label: wbText(locale, "工具卡与状态", "Tools & Status"),
				Icon:  icons.Wrench(),
			},
			{
				ID:    ifaceSubFiles,
				Label: wbText(locale, "文件与变更", "Files & Changes"),
				Icon:  icons.FileDiff(),
			},
		}
	}
	ui.Column().Key("settings-page-interface").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Align(style.Center)).Children(func() {
		ui.Column().Key("settings-interface-inner").Style(style.Width(style.Fill), style.MaxWidth(840), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Padding(24, 32, 20, 32), style.Gap(16)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Title:       wbProp(locale, "界面与交互", "Interface & Interaction"),
				Description: wbProp(locale, "按工作台模块调校信息密度与交互手感；有侧边舞台时可拖拽右侧 C 区宽度。", "Tune workspace density and interactions; drag the right preview pane whenever a live stage is active."),
				ContextSlot: func() {
					wbWithReduced(reduced, func() {
						segmented.Segmented(selectedPreset, []segmented.SegmentOption{
							{ID: string(ifacePresetFull), Label: wbText(locale, "重装全开", "Full")},
							{ID: string(ifacePresetMinimal), Label: wbText(locale, "全局极简", "Minimal")},
						}, segmented.Options{
							Label: wbProp(locale, "界面模式预设", "Interface density preset"),
							Size:  button.Compact,
							OnChange: func(id string) {
								switch ifacePresetMode(id) {
								case ifacePresetFull:
									s.applyInterfaceFullPreset()
								case ifacePresetMinimal:
									s.applyInterfaceMinimalPreset()
								}
							},
						}).Key("iface-preset-seg")
					}, style.NoShrink(true))
					ui.Show(func() bool { return preset.Get() == string(ifacePresetCustom) }, func() {
						tag.Tag(wbText(locale, "已自定义", "Customized"), tag.Options{
							Size: tag.TagMicro,
							Tone: func() tag.Tone { return tag.TagBrand },
							Pill: true,
						}).Key("iface-custom-tag")
					})
				},
				Actions: func() {
					ui.Show(func() bool { return preset.Get() != string(ifacePresetFull) }, func() {
						button.Button(wbText(locale, "恢复默认", "Reset defaults"), button.Options{
							Icon: icons.RotateCcw,
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Small,
							},
						}).Key("iface-reset-all").OnClick(s.applyInterfaceFullPreset)
					})
				},
			}).Key("iface-head").Style(style.NoShrink(true))

			previous := st.activeSubTab.Peek()
			scrollTab := func(build func()) {
				ui.ScrollView().TrackScroll(st.cardScroll).Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.MinHeight(0),
					style.Shrink(1),
					style.Height(style.Auto),
				).Children(func() {
					ui.Column().Style(
						style.Width(style.Fill),
						style.MinWidth(0),
						style.Padding(0, 20, 20, 20),
						style.Gap(22),
					).Children(build)
				})
			}
			wbWithReduced(reduced, func() {
				settings.SubNavLayout(st.activeSubTab, subItems, settings.SubNavOptions{
					Label:           wbProp(locale, "界面与交互模块", "Interface sections"),
					Orientation:     settings.SubNavHorizontal,
					Style:           settings.SubNavStyleCard,
					FillHeight:      true,
					PanelOwnsScroll: true,
					Scroll:          st.cardScroll,
					OnChange: func(next string) {
						// SubNavLayout owns one scroll state. Preserve each tab's
						// position while the conversation stage owns its own scroll.
						if previous != ifaceSubConversation {
							st.cardOffsets[previous] = st.cardScroll.Y()
						}
						if next != ifaceSubConversation {
							st.cardScroll.ScrollTo(0, st.cardOffsets[next])
						}
						previous = next
						s.settings.dismissTransient()
						s.workspaceChanged()
					},
				}, func(activeID string) {
					switch activeID {
					case ifaceSubSidebar:
						ui.DynamicOn(side.Get, func(useSide bool) {
							if !useSide {
								s.renderInterfaceSidebarTab(locale, false, leftBg, reduced)
								return
							}
							scrollTab(func() { s.renderInterfaceSidebarTab(locale, true, leftBg, reduced) })
						})
					case ifaceSubConversation:
						s.renderInterfaceConversationTab(locale, reduced)
					case ifaceSubCompanion:
						scrollTab(func() {
							ui.DynamicOn(side.Get, func(side bool) { s.renderInterfaceCompanionTab(locale, side, reduced) })
						})
					case ifaceSubTools:
						scrollTab(func() {
							s.renderInterfaceStubTab(
								locale,
								wbText(locale, "工具卡与状态", "Tools & Status"),
								wbText(locale, "后续将在此集中配置工具调用卡片默认展开策略、Diff 行内折叠阈值与状态指示样式，并搭配同宽工具卡舞台实时验证。", "Planned controls for tool-call card expansion defaults, inline diff thresholds, and live status indicator previews."),
								[]string{
									wbText(locale, "工具卡默认折叠/展开策略", "Default tool-card disclosure"),
									wbText(locale, "命令输出行数上限", "Command output preview limit"),
									wbText(locale, "状态圆点语义与饱和度", "Status dot semantics & saturation"),
								},
							)
						})
					case ifaceSubFiles:
						scrollTab(func() {
							s.renderInterfaceStubTab(
								locale,
								wbText(locale, "文件与变更", "Files & Changes"),
								wbText(locale, "后续将在此集中配置右侧检查器的文件树、变更审阅视图的自动换行、行号显示与审阅完成勾选行为。", "Planned controls for inspector file viewer line wrapping, line numbers, and change review checkmarks."),
								[]string{
									wbText(locale, "文件查看器自动换行与行号", "Viewer wrap and line numbers"),
									wbText(locale, "变更审阅默认对比范围", "Default change diff scope"),
									wbText(locale, "审阅勾选自动折叠已读文件", "Auto-fold reviewed files"),
								},
							)
						})
					}
				}).Key("iface-subnav")
			}, style.Width(style.Fill), style.MinWidth(0), style.Grow(1), style.MinHeight(0))
		})
	})
}

func (s *State) sidebarSettingsModified() bool {
	p := s.nav.prefs
	return p.HideWorktrees || p.HideWorktreeNodes || p.HideWorktreeGuides ||
		p.HideWorkerBadges || p.HideRuntimeTag || p.DisableHoverCard || p.DisableReveal ||
		s.uiPrefs.sidebarJumpDisabled || s.uiPrefs.sidebarWorktreePeekDisabled || s.dragCollapse
}

func (s *State) conversationSettingsModified() bool {
	return s.uiPrefs.workingMinimal || s.uiPrefs.workingHideActivity ||
		s.hideSessionEnvFooter || s.uiPrefs.composerPlanTint ||
		s.uiPrefs.composerHideUsageBorder || s.uiPrefs.defaultCachePolicy != threadpanel.CachePolicyOff
}

func (s *State) companionSettingsModified() bool {
	return s.b2Prefs.GlobalDisabled || s.companionCardDiffCount() > 0
}

func (s *State) preferenceSwitch(sc *settings.Scope, reduced bool, sw settingsSwitch) ui.Element {
	read, change := sw.read, sw.change
	sw.read = func() bool {
		s.observeWorkspace()
		return read()
	}
	sw.change = func(on bool) {
		change(on)
		s.workspaceChanged()
	}
	return sw.mount(sc, reduced)
}
