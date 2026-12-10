package workbench

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/ui/working"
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

	ifaceMicroDemoDuration = 2400 * time.Millisecond
)

type ifacePresetMode string

const (
	ifacePresetFull    ifacePresetMode = "full"
	ifacePresetMinimal ifacePresetMode = "minimal"
	ifacePresetCustom  ifacePresetMode = "custom"
)

func (st *settingsInterfaceState) ensureSeeded(locale string) {
	if st.activeSubTab == "" {
		st.activeSubTab = ifaceSubSidebar
	}
	if st.sidebarTopic == "" {
		st.sidebarTopic = ifaceTopicWorktrees
	}
	if !st.sidebarPinnedInit {
		st.sidebarPinnedInit = true
		st.sidebarPinned = true
	}
	if !st.convPinnedInit {
		st.convPinnedInit = true
		st.convPinned = true
	}
	if len(st.sidebarDemoProjects) == 0 || st.sidebarDemoLocale != locale {
		st.sidebarDemoLocale = locale
		st.sidebarDemoProjects = buildSettingsSidebarDemoProjects(locale)
	}
	st.convDemoWorking.ensureSeeded(locale)
	if st.convDemoSeededLoc != locale {
		st.convDemoSeededLoc = locale
		if st.convDemoComposer.Text == "" {
			st.convDemoComposer.ReplaceDraft(wbText(
				locale,
				"核对顶部状态条、输入框与底部环境条的实时变化",
				"Verify live updates across WorkingBar, composer, and environment bar",
			))
		}
	}
}

func buildSettingsSidebarDemoProjects(locale string) []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "demo-proj-ui", Label: "studio-app", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "demo-wt-main", Branch: "main", Node: "usw1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "demo-sess-shell", Title: wbText(locale, "桌面壳层与侧栏装配", "Desktop shell and sidebar wiring"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 2,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning},
						},
						{
							ID: "demo-sess-contrast", Title: wbText(locale, "纯黑外观对比度复核", "OLED contrast check"),
							ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true},
						},
					},
				},
				{
					ID: "demo-wt-feat", Branch: "feat/settings", Node: "L-PC", Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "demo-sess-review", Title: wbText(locale, "异源审阅与回归检查", "Cross-review and regression"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent, ActiveWorkers: 1,
							Status: status.SessionStatusOptions{Tone: status.SessionWaiting},
						},
						{
							ID: "demo-sess-cli", Title: wbText(locale, "本地构建与单测终端", "Local build and test CLI"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeCLI,
							Status: status.SessionStatusOptions{Tone: status.SessionHibernated},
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
	s.nav.notifyPrefsChange()
	s.dragCollapse = false
	s.uiPrefs = wbUIPrefs{}
	s.hideSessionEnvFooter = false
	s.b2Prefs.GlobalDisabled = false
	s.b2Prefs.SetVisible(b2CardEnvID, true)
	s.b2Prefs.SetVisible(b2CardContextID, true)
	s.b2Prefs.SetVisible(b2CardCollabID, true)
	s.b2Prefs.SetVisible(b2CardPlanID, false)
	s.settings.iface.convDemoComposer.PlanMode = false
}

func (s *State) applyInterfaceMinimalPreset() {
	s.nav.prefs.HideWorktrees = true
	s.nav.prefs.HideWorktreeNodes = true
	s.nav.prefs.HideWorktreeGuides = true
	s.nav.prefs.HideWorkerBadges = true
	s.nav.prefs.HideRuntimeTag = true
	s.nav.prefs.DisableHoverCard = true
	s.nav.prefs.DisableReveal = true
	s.nav.notifyPrefsChange()
	s.uiPrefs.workingMinimal = true
	s.uiPrefs.workingHideActivity = true
	s.hideSessionEnvFooter = true
	s.uiPrefs.composerHideUsageBorder = true
	s.b2Prefs.GlobalDisabled = true
}

func (s *State) renderSettingsInterfacePage(
	c *ui.Context,
	locale string,
	hasSideStage bool,
	leftBg ui.Color,
	reduced bool,
) {
	st := &s.settings.iface
	st.ensureSeeded(locale)
	tok := theme.TokensOf(c)

	preset := s.currentInterfacePreset()
	selectedPreset := preset
	if selectedPreset == ifacePresetCustom {
		selectedPreset = ""
	}
	modCount := s.interfaceModifiedCount()

	subItems := []settings.SubNavItem{
		{
			ID:       ifaceSubSidebar,
			Label:    wbText(locale, "侧栏与 Worktree", "Sidebar & Worktree"),
			Icon:     icons.PanelLeft(),
			Modified: s.sidebarSettingsModified(),
		},
		{
			ID:       ifaceSubConversation,
			Label:    wbText(locale, "对话与输入", "Conversation & Input"),
			Icon:     icons.MessageSquare(),
			Modified: s.conversationSettingsModified(),
		},
		{
			ID:       ifaceSubCompanion,
			Label:    wbText(locale, "辅助面板", "Companion Panel"),
			Icon:     icons.Layers(),
			Modified: s.companionSettingsModified(),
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

	// Center B reading column cleanly across the middle pane (matching reading pages & B1).
	ui.Column(c.Key("settings-page-interface")).Fill().MinWidth(0).MinHeight(0).AlignItems(ui.Center).Children(func() {
		ui.Column(c.Key("settings-interface-inner")).FillWidth().MaxWidth(840).Grow(1).MinWidth(0).MinHeight(0).
			Padding(24, 32, 20, 32).Gap(16).Children(func() {
			settings.PageHeader(c.Key("iface-head"), settings.PageHeaderOptions{
				Title:       wbText(locale, "界面与交互", "Interface & Interaction"),
				Description: wbText(locale, "按工作台模块调校信息密度与交互手感；有侧边舞台时可拖拽右侧 C 区宽度。", "Tune workspace density and interactions; drag the right preview pane whenever a live stage is active."),
				ContextSlot: func() {
					c.Key("iface-preset-seg")
					segmented.Segmented(c, &selectedPreset, []segmented.SegmentOption{
						{ID: string(ifacePresetFull), Label: wbText(locale, "重装全开", "Full")},
						{ID: string(ifacePresetMinimal), Label: wbText(locale, "全局极简", "Minimal")},
					}, segmented.Options{
						Label:        wbText(locale, "界面模式预设", "Interface density preset"),
						Size:         button.Compact,
						ReduceMotion: reduced,
						OnChange: func(id string) {
							switch ifacePresetMode(id) {
							case ifacePresetFull:
								s.applyInterfaceFullPreset()
							case ifacePresetMinimal:
								s.applyInterfaceMinimalPreset()
							}
						},
					})
					if preset == ifacePresetCustom {
						c.Key("iface-custom-tag")
						tag.Tag(c, wbText(locale, "已自定义", "Customized"), tag.Options{
							Size: tag.TagMicro,
							Tone: tag.TagBrand,
							Pill: true,
						})
					}
				},
				Actions: func() {
					if modCount > 0 {
						c.Key("iface-reset-all")
						button.Button(c, wbText(locale, "恢复默认", "Reset defaults"), button.Options{
							Icon: icons.RotateCcw(),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								ReduceMotion: reduced,
							},
						}).OnClick(func() {
							s.applyInterfaceFullPreset()
						})
					}
				},
				ReduceMotion: reduced,
			}).Shrink(0)

			panelOwnsScroll := st.activeSubTab == ifaceSubConversation ||
				(st.activeSubTab == ifaceSubSidebar && !hasSideStage)
			var cardScroll *ui.ScrollState
			switch st.activeSubTab {
			case ifaceSubSidebar:
				if hasSideStage {
					cardScroll = &st.sidebarScroll
				}
			case ifaceSubCompanion:
				cardScroll = &st.companionScroll
			case ifaceSubTools, ifaceSubFiles:
				cardScroll = &st.otherScroll
			}

			c.Key("iface-subnav")
			settings.SubNavLayout(c, &st.activeSubTab, subItems, settings.SubNavOptions{
				Label:           wbText(locale, "界面与交互模块", "Interface sections"),
				Orientation:     settings.SubNavHorizontal,
				Style:           settings.SubNavStyleCard,
				FillHeight:      true,
				PanelOwnsScroll: panelOwnsScroll,
				Scroll:          cardScroll,
				ReduceMotion:    reduced,
				OnChange: func(string) {
					s.settings.dismissTransient()
				},
			}, func(activeID string) {
				switch activeID {
				case ifaceSubSidebar:
					s.renderInterfaceSidebarTab(c, locale, hasSideStage, leftBg, reduced, tok)
				case ifaceSubConversation:
					s.renderInterfaceConversationTab(c, locale, reduced, tok)
				case ifaceSubCompanion:
					s.renderInterfaceCompanionTab(c, locale, hasSideStage, reduced, tok)
				case ifaceSubTools:
					s.renderInterfaceStubTab(
						c,
						locale,
						wbText(locale, "工具卡与状态", "Tools & Status"),
						wbText(locale, "后续将在此集中配置工具调用卡片默认展开策略、Diff 行内折叠阈值与状态指示样式，并搭配同宽工具卡舞台实时验证。", "Planned controls for tool-call card expansion defaults, inline diff thresholds, and live status indicator previews."),
						[]string{
							wbText(locale, "工具卡默认折叠/展开策略", "Default tool-card disclosure"),
							wbText(locale, "命令输出行数上限", "Command output preview limit"),
							wbText(locale, "状态圆点语义与饱和度", "Status dot semantics & saturation"),
						},
					)
				case ifaceSubFiles:
					s.renderInterfaceStubTab(
						c,
						locale,
						wbText(locale, "文件与变更", "Files & Changes"),
						wbText(locale, "后续将在此集中配置右侧检查器的文件树、变更审阅视图的自动换行、行号显示与审阅完成勾选行为。", "Planned controls for inspector file viewer line wrapping, line numbers, and change review checkmarks."),
						[]string{
							wbText(locale, "文件查看器自动换行与行号", "Viewer wrap and line numbers"),
							wbText(locale, "变更审阅默认对比范围", "Default change diff scope"),
							wbText(locale, "审阅勾选自动折叠已读文件", "Auto-fold reviewed files"),
						},
					)
				}
			})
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

func (st *settingsInterfaceState) triggerSidebarDemo(c *ui.Context, topic string, reduced bool) {
	st.sidebarTopic = topic
	if topic == ifaceTopicReveal {
		st.sidebarRevealSeq++
	}
	if reduced || c.WindowHidden() {
		st.sidebarDemoUntil = time.Time{}
		return
	}
	now := c.Now()
	st.sidebarDemoStarted = now
	st.sidebarDemoUntil = now.Add(ifaceMicroDemoDuration)
	c.After(32 * time.Millisecond)
}

func (st *settingsInterfaceState) sidebarDemoProgress(c *ui.Context, reduced bool) (active bool, progress float32) {
	if reduced || c.WindowHidden() || st.sidebarDemoUntil.IsZero() {
		st.sidebarDemoUntil = time.Time{}
		return false, 0
	}
	now := c.Now()
	if !now.Before(st.sidebarDemoUntil) {
		st.sidebarDemoUntil = time.Time{}
		return false, 0
	}
	total := st.sidebarDemoUntil.Sub(st.sidebarDemoStarted)
	if total <= 0 {
		st.sidebarDemoUntil = time.Time{}
		return false, 0
	}
	elapsed := max(0, now.Sub(st.sidebarDemoStarted))
	prog := float32(elapsed) / float32(total)
	if prog > 1 {
		prog = 1
	}
	rem := st.sidebarDemoUntil.Sub(now)
	step := min(32*time.Millisecond, rem)
	if step > 0 {
		c.After(step)
	}
	return true, prog
}

func isDynamicSidebarTopic(topic string) bool {
	switch topic {
	case ifaceTopicJump, ifaceTopicWorktreePeek, ifaceTopicReveal, ifaceTopicDragCollapse:
		return true
	default:
		return false
	}
}

func (s *State) renderInterfaceSidebarTab(
	c *ui.Context,
	locale string,
	useSidePane bool,
	leftBg ui.Color,
	reduced bool,
	tok theme.Tokens,
) {
	st := &s.settings.iface

	observeTopic := func(el ui.Element, topic string) {
		if el.Hovered() || el.FocusWithin() {
			if st.sidebarLastHover != topic {
				st.sidebarLastHover = topic
				st.sidebarTopic = topic
				if isDynamicSidebarTopic(topic) {
					st.triggerSidebarDemo(c, topic, reduced)
				}
			}
		}
	}

	renderControls := func() {
		sw := &st.switches
		// Group 1: Worktree & Hierarchy
		settings.Section(c.Key("sec-sidebar-hierarchy"), settings.SectionOptions{
			Title:   wbText(locale, "Worktree 与层级", "Worktree & Hierarchy"),
			Surface: settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			sw.showWorktrees = s.nav.prefs.ShowWorktrees()
			r1 := sc.Row(c.Key("row-worktrees"), settings.RowOptions{
				Title:       wbText(locale, "显示 Worktree 层级", "Show Worktree hierarchy"),
				Description: wbText(locale, "在项目与会话之间展开 3 层 Worktree 结构；关闭后折叠为扁平 2 层列表。", "Render 3-level Git Worktree rows under projects; turn off for a flat 2-level list."),
				Modified:    s.nav.prefs.HideWorktrees,
			}, func() {
				c.Key("sw-worktrees")
				toggle.Switch(c, &sw.showWorktrees, toggle.SwitchOptions{
					Label:        wbText(locale, "显示 Worktree 层级", "Show Worktree hierarchy"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.HideWorktrees = !sw.showWorktrees
					s.nav.notifyPrefsChange()
					st.sidebarTopic = ifaceTopicWorktrees
				})
			})
			observeTopic(r1, ifaceTopicWorktrees)

			sw.showNodes = s.nav.prefs.ShowWorktreeNodes()
			r2 := sc.Row(c.Key("row-nodes"), settings.RowOptions{
				Title:       wbText(locale, "显示节点短标", "Show node short labels"),
				Description: wbText(locale, "在 Worktree 行前置固定宽度节点名（如 usw1 / L-PC），多节点并行时一眼区分落点。", "Display a fixed-width host short name before each Worktree branch."),
				Modified:    s.nav.prefs.HideWorktreeNodes,
				Disabled:    s.nav.prefs.HideWorktrees,
			}, func() {
				c.Key("sw-nodes")
				toggle.Switch(c, &sw.showNodes, toggle.SwitchOptions{
					Label:        wbText(locale, "显示节点短标", "Show node short labels"),
					Disabled:     s.nav.prefs.HideWorktrees,
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.HideWorktreeNodes = !sw.showNodes
					s.nav.notifyPrefsChange()
					st.sidebarTopic = ifaceTopicNodes
				})
			})
			observeTopic(r2, ifaceTopicNodes)

			sw.showGuides = s.nav.prefs.ShowWorktreeGuides()
			r3 := sc.Row(c.Key("row-guides"), settings.RowOptions{
				Title:       wbText(locale, "显示层级引导线", "Show hierarchy guide lines"),
				Description: wbText(locale, "在展开的 Worktree 下方绘制细竖线，明确会话归属关系。", "Draw a quiet vertical hairline linking each expanded Worktree to its sessions."),
				Modified:    s.nav.prefs.HideWorktreeGuides,
				Disabled:    s.nav.prefs.HideWorktrees,
			}, func() {
				c.Key("sw-guides")
				toggle.Switch(c, &sw.showGuides, toggle.SwitchOptions{
					Label:        wbText(locale, "显示层级引导线", "Show hierarchy guide lines"),
					Disabled:     s.nav.prefs.HideWorktrees,
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.HideWorktreeGuides = !sw.showGuides
					s.nav.notifyPrefsChange()
					st.sidebarTopic = ifaceTopicGuides
				})
			})
			observeTopic(r3, ifaceTopicGuides)
		})

		// Group 2: Row Information Density
		settings.Section(c.Key("sec-sidebar-density"), settings.SectionOptions{
			Title:   wbText(locale, "行内信息密度", "Row Information Density"),
			Surface: settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			sw.showWorkers = s.nav.prefs.ShowWorkerBadges()
			r4 := sc.Row(c.Key("row-workers"), settings.RowOptions{
				Title:       wbText(locale, "后台任务徽标", "Background worker badges"),
				Description: wbText(locale, "在会话与 Worktree 行尾显示活跃后台任务数量徽标。", "Show active background worker counts on session and Worktree rows."),
				Modified:    s.nav.prefs.HideWorkerBadges,
			}, func() {
				c.Key("sw-workers")
				toggle.Switch(c, &sw.showWorkers, toggle.SwitchOptions{
					Label:        wbText(locale, "后台任务徽标", "Background worker badges"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.HideWorkerBadges = !sw.showWorkers
					s.nav.notifyPrefsChange()
					st.sidebarTopic = ifaceTopicWorkers
				})
			})
			observeTopic(r4, ifaceTopicWorkers)

			sw.showRuntime = s.nav.prefs.ShowRuntimeTag()
			r5 := sc.Row(c.Key("row-runtime"), settings.RowOptions{
				Title:       wbText(locale, "运行形态标签", "Runtime kind tags"),
				Description: wbText(locale, "悬停会话行时显示 Agent / CLI 运行形态标签，方便区分交互模式。", "Reveal Agent or CLI runtime tags when hovering or focusing session rows."),
				Modified:    s.nav.prefs.HideRuntimeTag,
			}, func() {
				c.Key("sw-runtime")
				toggle.Switch(c, &sw.showRuntime, toggle.SwitchOptions{
					Label:        wbText(locale, "运行形态标签", "Runtime kind tags"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.HideRuntimeTag = !sw.showRuntime
					s.nav.notifyPrefsChange()
					st.sidebarTopic = ifaceTopicRuntimeTag
				})
			})
			observeTopic(r5, ifaceTopicRuntimeTag)

			sw.hoverOn = s.nav.prefs.HoverEnabled()
			r6 := sc.Row(c.Key("row-hovercard"), settings.RowOptions{
				Title:       wbText(locale, "慢速悬浮详情卡", "Slow hover detail cards"),
				Description: wbText(locale, "鼠标停留片刻后展示 Worktree 分支同步、未提交改动或会话运行摘要。", "Open rich Worktree and session summary cards after a brief hover pause."),
				Modified:    s.nav.prefs.DisableHoverCard,
			}, func() {
				c.Key("sw-hovercard")
				toggle.Switch(c, &sw.hoverOn, toggle.SwitchOptions{
					Label:        wbText(locale, "慢速悬浮详情卡", "Slow hover detail cards"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.DisableHoverCard = !sw.hoverOn
					s.nav.notifyPrefsChange()
					st.sidebarTopic = ifaceTopicHoverCard
				})
			})
			observeTopic(r6, ifaceTopicHoverCard)

			sw.revealOn = s.nav.prefs.RevealHighlight()
			r7 := sc.Row(c.Key("row-reveal"), settings.RowOptions{
				Title:       wbText(locale, "跳转定位闪光", "Reveal sweep highlight"),
				Description: wbText(locale, "从命令面板或快捷键跳转会话时，在目标行播放一次柔和定位扫光。", "Play a one-shot highlight sweep when jumping to a session from search or shortcuts."),
				Modified:    s.nav.prefs.DisableReveal,
			}, func() {
				c.Key("sw-reveal")
				toggle.Switch(c, &sw.revealOn, toggle.SwitchOptions{
					Label:        wbText(locale, "跳转定位闪光", "Reveal sweep highlight"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.nav.prefs.DisableReveal = !sw.revealOn
					s.nav.notifyPrefsChange()
					st.triggerSidebarDemo(c, ifaceTopicReveal, reduced)
				})
			})
			observeTopic(r7, ifaceTopicReveal)
		})

		// Group 3: Quick Spotlight & Gestures
		settings.Section(c.Key("sec-sidebar-gestures"), settings.SectionOptions{
			Title:   wbText(locale, "快捷透视与手势", "Spotlight & Gestures"),
			Surface: settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			sw.jumpOn = !s.uiPrefs.sidebarJumpDisabled
			r8 := sc.Row(c.Key("row-jump"), settings.RowOptions{
				Title:       wbText(locale, "按住 Alt 快速跳转 (1–9)", "Hold Alt for 1–9 quick jump"),
				Description: wbText(locale, "按住 Alt 淡化竞争徽标并在行尾浮现 1–9 键帽，直达前 9 个会话。", "Hold Alt to dim badges and reveal 1–9 keycaps for instant session switching."),
				Modified:    s.uiPrefs.sidebarJumpDisabled,
			}, func() {
				c.Key("sw-jump")
				toggle.Switch(c, &sw.jumpOn, toggle.SwitchOptions{
					Label:        wbText(locale, "按住 Alt 快速跳转", "Hold Alt quick jump"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.uiPrefs.sidebarJumpDisabled = !sw.jumpOn
					st.triggerSidebarDemo(c, ifaceTopicJump, reduced)
				})
			})
			observeTopic(r8, ifaceTopicJump)

			sw.peekOn = !s.uiPrefs.sidebarWorktreePeekDisabled
			r9 := sc.Row(c.Key("row-peek"), settings.RowOptions{
				Title:       wbText(locale, "按住 Alt+Shift 透视 Worktree", "Hold Alt+Shift for Worktree peek"),
				Description: wbText(locale, "按住组合键时在 Worktree 行聚合显示终端、任务与状态摘要，同时淡化子会话。", "Hold Alt+Shift to surface folded Worktree activity rollups while dimming sessions."),
				Modified:    s.uiPrefs.sidebarWorktreePeekDisabled,
				Disabled:    s.nav.prefs.HideWorktrees,
			}, func() {
				c.Key("sw-peek")
				toggle.Switch(c, &sw.peekOn, toggle.SwitchOptions{
					Label:        wbText(locale, "按住 Alt+Shift 透视 Worktree", "Hold Alt+Shift Worktree peek"),
					Disabled:     s.nav.prefs.HideWorktrees,
					ReduceMotion: reduced,
				}).OnChange(func() {
					s.uiPrefs.sidebarWorktreePeekDisabled = !sw.peekOn
					st.triggerSidebarDemo(c, ifaceTopicWorktreePeek, reduced)
				})
			})
			observeTopic(r9, ifaceTopicWorktreePeek)

			r10 := sc.Row(c.Key("row-drag-collapse"), settings.RowOptions{
				Title:       wbText(locale, "边缘拖拉折叠侧栏", "Drag divider past min width to collapse"),
				Description: wbText(locale, "开启后将侧栏分隔线拖窄超过最小宽度并松手即自动收起；关闭时紧贴最小宽度停止。", "Release a dragged sidebar divider past its minimum width to snap it closed."),
				Modified:    s.dragCollapse,
			}, func() {
				c.Key("sw-drag-collapse")
				toggle.Switch(c, &s.dragCollapse, toggle.SwitchOptions{
					Label:        wbText(locale, "边缘拖拉折叠侧栏", "Drag past min width to collapse"),
					ReduceMotion: reduced,
				}).OnChange(func() {
					st.triggerSidebarDemo(c, ifaceTopicDragCollapse, reduced)
				})
			})
			observeTopic(r10, ifaceTopicDragCollapse)
		})
	}

	// Wide screens host the draggable live preview stage inside the dedicated C
	// pane; SubNavStyleCard owns scrolling so the scrollbar stays flush on the
	// card edge and short viewports hug content cleanly. Narrow viewports fold
	// the preview into a top PinnedStage inside B.
	if useSidePane {
		ui.Column(c.Key("iface-sidebar-controls-col")).FillWidth().MinWidth(0).Gap(20).Children(renderControls)
		return
	}

	ui.Column(c.Key("iface-sidebar-narrow-wrap")).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Children(func() {
		settings.PinnedStage(c.Key("iface-sidebar-pinned"), &st.sidebarPinned, settings.PinnedStageOptions{
			Title:      wbText(locale, "实时演示 · 侧栏与 Worktree", "Live Preview · Sidebar & Worktree"),
			FillHeight: true,
			Scroll:     &st.sidebarScroll,
			HeaderExtra: func() {
				c.Key("narrow-replay-btn")
				button.Button(c, wbText(locale, "重播", "Replay"), button.Options{
					Icon: icons.Play(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					st.triggerSidebarDemo(c, st.sidebarTopic, reduced)
				})
			},
		}, func() {
			s.renderSidebarStageContent(c, locale, leftBg, reduced, true, tok)
		}, func() {
			ui.Column(c.Key("iface-sidebar-narrow-body")).FillWidth().MinWidth(0).Gap(20).Children(renderControls)
		})
	})
}

func sidebarTopicCopy(locale, topic string) (title, caption string) {
	switch topic {
	case ifaceTopicNodes:
		return wbText(locale, "节点短标", "Node short labels"),
			wbText(locale, "Worktree 行左侧的固定窄列标识所在主机（usw1 / L-PC）。", "Fixed-width host column before each branch identifies where the Worktree lives.")
	case ifaceTopicGuides:
		return wbText(locale, "层级引导线", "Hierarchy guides"),
			wbText(locale, "展开 Worktree 时用极细竖线串联下属会话，层级关系更稳。", "Subtle vertical hairlines connect expanded Worktrees to their child sessions.")
	case ifaceTopicWorkers:
		return wbText(locale, "后台任务徽标", "Worker badges"),
			wbText(locale, "行尾紫色计数实时反映该会话正在运行的子 Agent 数量。", "Trailing count badges surface active background workers per session.")
	case ifaceTopicRuntimeTag:
		return wbText(locale, "运行形态标签", "Runtime tags"),
			wbText(locale, "悬停或切换会话时浮现 Agent / CLI 标签；此处直接常驻展示效果。", "Shows Agent vs CLI tags on hover; previewed continuously here so you can compare.")
	case ifaceTopicHoverCard:
		return wbText(locale, "慢速悬浮详情卡", "Hover detail cards"),
			wbText(locale, "停留片刻后在右侧弹出同步状态、未提交改动与目录摘要。", "Reveals ahead/behind sync state, uncommitted changes, and path after a hover pause.")
	case ifaceTopicReveal:
		return wbText(locale, "跳转定位闪光", "Reveal sweep"),
			wbText(locale, "点击「重播」观察目标会话行的一次性柔和定位扫光。", "Click Replay to watch the one-shot highlight sweep across the targeted session row.")
	case ifaceTopicJump:
		return wbText(locale, "按住 Alt 快速跳转", "Hold Alt quick jump"),
			wbText(locale, "演示中按住 Alt：竞争徽标自动退暗，行尾浮现 1–4 数字键帽。", "Simulating held Alt: competing badges dim while 1–4 jump keycaps appear.")
	case ifaceTopicWorktreePeek:
		return wbText(locale, "按住 Alt+Shift 透视", "Hold Alt+Shift peek"),
			wbText(locale, "演示中按住 Alt+Shift：Worktree 行直接汇总终端与任务读数，子会话退暗。", "Simulating Alt+Shift: Worktree rows surface folded rollups while child rows dim.")
	case ifaceTopicDragCollapse:
		return wbText(locale, "边缘拖拉折叠", "Drag-to-collapse edge"),
			wbText(locale, "演示将左侧栏拖窄越过 220 DIP 阈值时，开启折叠与最小宽度限位的差异。", "Demonstrates snapping closed vs clamping at 220 DIP when dragging past the minimum width.")
	default:
		return wbText(locale, "Worktree 层级", "Worktree hierarchy"),
			wbText(locale, "切换左侧开关即可实时对照 3 层 Worktree 与 2 层扁平列表的密度变化。", "Toggle on the left to compare 3-level Git Worktrees vs a flat 2-level list live.")
	}
}

func (s *State) renderSidebarStageContent(
	c *ui.Context,
	locale string,
	leftBg ui.Color,
	reduced, compact bool,
	tok theme.Tokens,
) {
	st := &s.settings.iface
	playing, prog := st.sidebarDemoProgress(c, reduced)
	topicTitle, topicCaption := sidebarTopicCopy(locale, st.sidebarTopic)
	inPulseWindow := playing && prog >= 0.16 && prog <= 0.84

	showWorktrees := s.nav.prefs.ShowWorktrees()
	showNodes := s.nav.prefs.ShowWorktreeNodes()
	showGuides := s.nav.prefs.ShowWorktreeGuides()
	showWorkers := s.nav.prefs.ShowWorkerBadges()
	runtimeMode := s.nav.runtimeTagMode()
	if st.sidebarTopic == ifaceTopicRuntimeTag && s.nav.prefs.ShowRuntimeTag() {
		// Show runtime tags continuously while inspecting this specific topic so
		// the effect is immediately legible without needing to hover inside the stage.
		runtimeMode = sidebar.RuntimeTagAlways
	}
	// When the user explicitly plays a micro-demo on a static display option,
	// briefly toggle that specific visual cue during the middle pulse window so
	// the before/after delta is unmistakable, then return cleanly to live state.
	if inPulseWindow {
		switch st.sidebarTopic {
		case ifaceTopicWorktrees:
			showWorktrees = !showWorktrees
		case ifaceTopicNodes:
			if showWorktrees {
				showNodes = !showNodes
			}
		case ifaceTopicGuides:
			if showWorktrees {
				showGuides = !showGuides
			}
		case ifaceTopicWorkers:
			showWorkers = !showWorkers
		case ifaceTopicRuntimeTag:
			if runtimeMode == sidebar.RuntimeTagHidden {
				runtimeMode = sidebar.RuntimeTagAlways
			} else {
				runtimeMode = sidebar.RuntimeTagHidden
			}
		}
	}

	jumpActive := !s.uiPrefs.sidebarJumpDisabled && st.sidebarTopic == ifaceTopicJump &&
		(reduced || !playing || inPulseWindow)
	peekActive := !s.uiPrefs.sidebarWorktreePeekDisabled && showWorktrees &&
		st.sidebarTopic == ifaceTopicWorktreePeek &&
		(reduced || !playing || inPulseWindow)

	renderInner := func() {
		// Topic descriptor + status readout (Replay lives in C pane header on wide
		// screens and in PinnedStage HeaderExtra on narrow screens).
		ui.Row(c.Key("stage-topic-bar")).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("stage-topic-left")).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				c.Key("stage-topic-badge")
				tag.Tag(c, topicTitle, tag.Options{
					Size: tag.TagMicro,
					Tone: tag.TagBrand,
					Pill: true,
				})
				if playing {
					ui.Text(c, wbText(locale, "演示中", "Playing")).
						FontSize(tok.Typography.Micro).TextColor(tok.Status.Info.Text).SingleLine()
				}
			})
			if !compact {
				ui.Text(c, wbText(locale, "悬停左侧项切换演示", "Hover a row to preview")).
					FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
			}
		})

		ui.Text(c.Key("stage-topic-caption"), topicCaption).
			FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).LineHeight(1.45)

		if st.sidebarTopic == ifaceTopicDragCollapse {
			renderDragCollapseMicroDemo(c, locale, s.dragCollapse, playing, prog, reduced, tok)
			return
		}

		// Live native WorkspaceTree mirror reacting to every left-column toggle.
		treeHeight := float32(292)
		if compact {
			treeHeight = 224
		}
		frame := ui.Column(c.Key("stage-tree-frame")).FillWidth().Height(treeHeight).MinWidth(0).
			Background(leftBg).Radius(tok.Radius.Control).
			Border(theme.BorderWidthBase, tok.Border.Hairline).Clip()
		frame.Children(func() {
			c.Key("stage-live-tree")
			sidebar.WorkspaceTree(c, st.sidebarDemoProjects, sidebar.WorkspaceTreeOptions{
				Label:              wbText(locale, "侧栏实时预览", "Live sidebar preview"),
				SelectedID:         "demo-sess-shell",
				ShowWorktrees:      showWorktrees,
				RuntimeTagMode:     runtimeMode,
				HideWorkerBadges:   !showWorkers,
				HideWorktreeGuides: !showGuides,
				HideWorktreeNodes:  !showNodes,
				Jump: sidebar.WorkspaceJumpOptions{
					Enabled:     !s.uiPrefs.sidebarJumpDisabled,
					Modifier:    ui.Alt,
					ForceActive: jumpActive,
				},
				WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
					Enabled:     !s.uiPrefs.sidebarWorktreePeekDisabled,
					Modifier:    ui.Alt | ui.Shift,
					ForceActive: peekActive,
				},
				RevealID:        "demo-sess-review",
				RevealSeq:       st.sidebarRevealSeq,
				RevealHighlight: s.nav.prefs.RevealHighlight(),
				AnimateChanges:  !reduced,
				DisableReorder:  true,
				ReduceMotion:    reduced,
				Scroll:          &st.sidebarDemoScroll,
				ContentPadding:  [4]float32{6, 6, 8, 6},
			}).Fill()
		})

		// Contextual callout when inspecting HoverCard toggle so the user sees what it controls.
		if st.sidebarTopic == ifaceTopicHoverCard {
			card := ui.Column(c.Key("stage-hovercard-callout")).FillWidth().Padding(10, 12).Gap(4).
				Radius(tok.Radius.Control).Background(tok.Surface.Raised).
				Border(theme.BorderWidthBase, tok.Border.Subtle)
			card.Children(func() {
				if s.nav.prefs.HoverEnabled() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "feat/settings · L-PC").FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
						ui.Text(c, "↑2 · ↓0 · origin/main").FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).FontFeatures("tnum")
					})
					ui.Text(c, wbText(locale, "2 个会话 · 1 处运行中 · 3 处未提交改动", "2 sessions · 1 running · 3 uncommitted changes")).
						FontSize(tok.Typography.Micro).TextColor(tok.Text.Secondary)
				} else {
					ui.Text(c, wbText(locale, "悬浮详情卡已关闭：鼠标停留在行上时不再弹出额外卡片。", "Hover cards disabled: pausing on rows keeps the sidebar quiet.")).
						FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
				}
			})
		}
	}

	if compact {
		ui.Column(c.Key("stage-compact-wrap")).FillWidth().MinWidth(0).Gap(8).Children(renderInner)
		return
	}

	ui.Column(c.Key("stage-pane-body")).FillWidth().MinWidth(0).Gap(12).Children(renderInner)
}

func renderDragCollapseMicroDemo(
	c *ui.Context,
	locale string,
	dragCollapse bool,
	playing bool,
	prog float32,
	reduced bool,
	tok theme.Tokens,
) {
	// Native schematic showing the left sidebar dragged leftward past the 220 DIP threshold.
	// At rest (or ReduceMotion), displays the outcome directly; during 2.4s playback,
	// animates the divider gliding left and snapping closed or clamping cleanly.
	const fullTrackW float32 = 336
	const startW float32 = 136
	const minClampW float32 = 92

	curW := startW
	collapsed := false
	phaseText := wbText(locale, "起始宽度 280 DIP", "Resting width 280 DIP")

	switch {
	case reduced || !playing:
		if dragCollapse {
			curW = 0
			collapsed = true
			phaseText = wbText(locale, "越过 220 DIP 松手 → 自动收起侧栏", "Released past 220 DIP -> Snaps closed")
		} else {
			curW = minClampW
			phaseText = wbText(locale, "抵达 220 DIP → 停靠最小宽度不折叠", "Hits 220 DIP -> Clamps at minimum width")
		}
	case prog < 0.55:
		t := prog / 0.55
		target := minClampW - 30
		if !dragCollapse {
			target = minClampW
		}
		curW = startW + (target-startW)*t
		phaseText = wbText(locale, "正在向左拖窄分隔线…", "Dragging divider leftward…")
	default:
		if dragCollapse {
			curW = 0
			collapsed = true
			phaseText = wbText(locale, "松手 → 自动收起侧栏", "Released -> Collapsed automatically")
		} else {
			curW = minClampW
			phaseText = wbText(locale, "已限位在 220 DIP", "Clamped at 220 DIP minimum")
		}
	}

	frame := ui.Column(c.Key("drag-demo-frame")).FillWidth().Height(196).Padding(12).Gap(10).
		Radius(tok.Radius.Control).Background(tok.Surface.Canvas).
		Border(theme.BorderWidthBase, tok.Border.Hairline)
	frame.Children(func() {
		ui.Row(c.Key("drag-demo-canvas")).FillWidth().Grow(1).MinHeight(0).Gap(0).
			Radius(tok.Radius.Small).Border(theme.BorderWidthBase, tok.Border.Subtle).Clip().Children(func() {
			// Mini navigation rail
			ui.Box(c.Key("drag-mini-rail")).Width(22).FillHeight().Shrink(0).
				Background(tok.Surface.Subtle).BorderWidth(0, 1, 0, 0).BorderColor(tok.Border.Hairline)
			// Mini sidebar (animated width)
			if !collapsed && curW > 0 {
				ui.Column(c.Key("drag-mini-sidebar")).Width(curW).FillHeight().Shrink(0).Padding(8).Gap(6).
					Background(tok.Surface.Base).Children(func() {
					ui.Text(c, wbText(locale, "侧栏", "Sidebar")).FontSize(tok.Typography.Micro).FontWeight(600).TextColor(tok.Text.Secondary)
					ui.Box(c).FillWidth().Height(6).Radius(tok.Radius.Small).Background(tok.Border.Subtle)
					ui.Box(c).Width(curW * 0.65).Height(6).Radius(tok.Radius.Small).Background(tok.Border.Hairline)
					ui.Box(c).Width(curW * 0.78).Height(6).Radius(tok.Radius.Small).Background(tok.Border.Hairline)
				})
			}
			// Highlighted drag divider bar
			divColor := tok.Border.Strong
			if playing {
				divColor = tok.Action.Primary
			}
			ui.Box(c.Key("drag-mini-sep")).Width(3).FillHeight().Shrink(0).Background(divColor)
			// Mini conversation canvas
			ui.Column(c.Key("drag-mini-canvas")).Grow(1).FillHeight().MinWidth(0).Center().Gap(4).
				Background(tok.Surface.Canvas).Children(func() {
				ui.Text(c, wbText(locale, "主对话画布", "Conversation")).
					FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary)
				if collapsed {
					c.Key("drag-collapsed-pill")
					tag.Tag(c, wbText(locale, "侧栏已折叠", "Sidebar collapsed"), tag.Options{
						Size: tag.TagMicro,
						Tone: tag.TagBrand,
						Pill: true,
					})
				}
			})
		})
		_ = fullTrackW
		ui.Row(c.Key("drag-demo-status")).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, phaseText).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).SingleLine()
			if dragCollapse {
				tag.Tag(c.Key("drag-mode-tag"), wbText(locale, "允许折叠", "Collapse ON"), tag.Options{Size: tag.TagMicro, Tone: tag.TagBrand})
			} else {
				tag.Tag(c.Key("drag-mode-tag"), wbText(locale, "最小宽度限位", "Clamp at min"), tag.Options{Size: tag.TagMicro})
			}
		})
	})
}

func (s *State) renderInterfaceConversationTab(
	c *ui.Context,
	locale string,
	reduced bool,
	tok theme.Tokens,
) {
	st := &s.settings.iface

	// Finite 2.4s simulated WorkingBar pulse when the user clicks "模拟运行态".
	pulsing := false
	if !reduced && !c.WindowHidden() && !st.convDemoPulseEnd.IsZero() {
		now := c.Now()
		if now.Before(st.convDemoPulseEnd) {
			pulsing = true
			c.After(min(100*time.Millisecond, st.convDemoPulseEnd.Sub(now)))
		} else {
			st.convDemoPulseEnd = time.Time{}
		}
	}

	execState := working.ExecutionCompleted
	if pulsing {
		execState = working.ExecutionWorking
	}
	demoRef := working.MetricsRef{Session: "settings-demo", Thread: "main", Round: "2", Window: "settings-conv-stage"}
	demoSnap := st.convDemoWorking.metricsSnapshot(locale, demoRef, "Codex")
	demoSnap.Terminal = !pulsing
	if pulsing {
		demoSnap.Outcome = ""
	}

	stageStatus := wbText(locale, "完整状态条", "Standard bar")
	if s.uiPrefs.workingMinimal {
		stageStatus = wbText(locale, "极简纯文本", "Minimal bar")
	}
	if s.hideSessionEnvFooter {
		stageStatus += " · " + wbText(locale, "环境条隐藏", "Env bar hidden")
	}

	// Shape-adaptive Top Stage: wide horizontal WorkingBar + Composer + EnvFooter
	// span the full reading column instead of being cramped into a narrow right pane.
	ui.Column(c.Key("iface-conv-wrap")).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Children(func() {
		settings.PinnedStage(c.Key("iface-conv-pinned"), &st.convPinned, settings.PinnedStageOptions{
			Title:      wbText(locale, "实时演示 · 顶部宽舞台（WorkingBar + 输入框 + 环境条）", "Live Preview · Wide Top Stage (WorkingBar + Composer + Env Bar)"),
			Status:     stageStatus,
			FillHeight: true,
			Scroll:     &st.convScroll,
			HeaderExtra: func() {
				c.Key("conv-demo-cache-ctrl")
				threadpanel.CachePolicyControl(c, &st.convDemoCacheUI, threadpanel.CachePolicyOptions{
					Mode:         s.uiPrefs.defaultCachePolicy,
					Labels:       sessionCachePolicyLabels(locale),
					ReduceMotion: reduced,
					OnChange: func(next threadpanel.CachePolicyMode) {
						s.uiPrefs.defaultCachePolicy = next
					},
				})
				c.Key("conv-demo-pulse-btn")
				button.Button(c, wbText(locale, "模拟运行态", "Simulate run"), button.Options{
					Icon: icons.Play(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					if !reduced && !c.WindowHidden() {
						st.convDemoPulseEnd = c.Now().Add(ifaceMicroDemoDuration)
						c.After(32 * time.Millisecond)
					}
				})
			},
		}, func() {
			ui.Column(c.Key("conv-stage-inner")).FillWidth().MinWidth(0).Gap(6).Children(func() {
				var planTint theme.Tint
				if s.uiPrefs.composerPlanTint {
					planTint = theme.TintPercent(60)
				}
				c.Key("conv-stage-composer")
				composer.Composer(c, &st.convDemoComposer, composer.Options{
					Label:              wbText(locale, "设置页演示输入框", "Settings demo composer"),
					Placeholder:        wbText(locale, "在此预览输入框、Plan 染色与顶部 WorkingBar…", "Preview composer, Plan tint, and docked WorkingBar…"),
					MinLines:           1,
					MaxLines:           2,
					DisableExpand:      true,
					SendModeVisibility: composer.SendModeHidden,
					ReduceMotion:       reduced,
					PlanTint:           planTint,
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   !s.uiPrefs.composerHideUsageBorder,
						Remaining: 74,
					},
					TopTray: func() {
						c.Key("conv-stage-working-bar")
						working.WorkingBar(c, working.BarOptions{
							Visible:         true,
							Docked:          true,
							ShoulderInset:   true,
							Minimal:         s.uiPrefs.workingMinimal,
							HideActivity:    s.uiPrefs.workingHideActivity,
							Execution:       execState,
							Activity:        working.ActivityCodex,
							AnimateActivity: pulsing,
							ReduceMotion:    reduced,
							MetricsOptions: working.MetricsOptions{
								Snapshot: demoSnap,
								Slot:     demoRef,
								IDs: []string{
									working.MetricIDElapsed,
									working.MetricIDTotal,
									working.MetricIDSpeed,
								},
							},
						})
					},
				})
				if !s.hideSessionEnvFooter {
					c.Key("conv-stage-env-footer")
					threadpanel.SessionEnvFooter(c, threadpanel.SessionEnvFooterOptions{
						Label:        wbText(locale, "演示底部环境条", "Demo environment bar"),
						Node:         "usw1",
						NodeIcon:     nodeHostIcon("usw1"),
						Project:      "studio-app · " + wbText(locale, "主 Worktree", "main Worktree"),
						ProjectIcon:  icons.FolderGit2(),
						Branch:       "main",
						HideLabel:    wbText(locale, "隐藏底部环境条", "Hide environment bar"),
						ReduceMotion: reduced,
						OnHide: func() {
							s.hideSessionEnvFooter = true
						},
					})
				}
			})
		}, func() {
			// Section 1: WorkingBar
			sw := &st.switches
			settings.Section(c.Key("sec-conv-workingbar"), settings.SectionOptions{
				Title:   wbText(locale, "顶部状态条 (WorkingBar)", "Top Status Bar (WorkingBar)"),
				Surface: settings.SurfaceFlat,
			}, func(sc *settings.Scope) {
				sc.Row(c.Key("row-wb-minimal"), settings.RowOptions{
					Title:       wbText(locale, "极简纯文本模式", "Minimal status bar"),
					Description: wbText(locale, "去除顶肩卡片外框、耗时/速度读数与右侧小控件，仅保留单行状态文本。", "Replace the docked shoulder tray and inline metrics with a single frameless status line."),
					Modified:    s.uiPrefs.workingMinimal,
				}, func() {
					c.Key("sw-wb-minimal")
					toggle.Switch(c, &s.uiPrefs.workingMinimal, toggle.SwitchOptions{
						Label:        wbText(locale, "极简纯文本模式", "Minimal status bar"),
						ReduceMotion: reduced,
					})
				})

				sc.Row(c.Key("row-wb-hide-act"), settings.RowOptions{
					Title:       wbText(locale, "隐藏左侧活动标记", "Hide leading activity mark"),
					Description: wbText(locale, "省略状态条最左侧的动画圆点或星环，呈现纯文字执行状态。", "Omit the leading decorative activity glyph for plain-text execution status."),
					Modified:    s.uiPrefs.workingHideActivity,
				}, func() {
					c.Key("sw-wb-hide-act")
					toggle.Switch(c, &s.uiPrefs.workingHideActivity, toggle.SwitchOptions{
						Label:        wbText(locale, "隐藏左侧活动标记", "Hide leading activity mark"),
						ReduceMotion: reduced,
					})
				})
			})

			// Section 2: Composer & Env Footer
			settings.Section(c.Key("sec-conv-composer"), settings.SectionOptions{
				Title:   wbText(locale, "输入框与底部环境条", "Composer & Environment Bar"),
				Surface: settings.SurfaceFlat,
			}, func(sc *settings.Scope) {
				sw.showEnvFooter = !s.hideSessionEnvFooter
				sc.Row(c.Key("row-env-footer"), settings.RowOptions{
					Title:       wbText(locale, "显示底部环境状态栏", "Show bottom environment bar"),
					Description: wbText(locale, "在输入框下方显示当前节点、项目与 Git 分支信息，避免跨节点操作误判。", "Display active host node, project, and Git branch directly beneath the composer."),
					Modified:    s.hideSessionEnvFooter,
				}, func() {
					c.Key("sw-env-footer")
					toggle.Switch(c, &sw.showEnvFooter, toggle.SwitchOptions{
						Label:        wbText(locale, "显示底部环境状态栏", "Show bottom environment bar"),
						ReduceMotion: reduced,
					}).OnChange(func() {
						s.hideSessionEnvFooter = !sw.showEnvFooter
					})
				})

				sc.Row(c.Key("row-plan-tint"), settings.RowOptions{
					Title:       wbText(locale, "Plan 模式输入框染色", "Tint composer in Plan mode"),
					Description: wbText(locale, "进入 Plan 模式时为输入框叠加柔和绿意边框与底色，开启后上方舞台会切入 Plan 态演示。", "Apply a subtle green surface wash and border while Plan mode is active."),
					Modified:    s.uiPrefs.composerPlanTint,
				}, func() {
					c.Key("sw-plan-tint")
					toggle.Switch(c, &s.uiPrefs.composerPlanTint, toggle.SwitchOptions{
						Label:        wbText(locale, "Plan 模式输入框染色", "Tint composer in Plan mode"),
						ReduceMotion: reduced,
					}).OnChange(func() {
						st.convDemoComposer.PlanMode = s.uiPrefs.composerPlanTint
					})
				})

				sw.usageBorder = !s.uiPrefs.composerHideUsageBorder
				sc.Row(c.Key("row-usage-border"), settings.RowOptions{
					Title:       wbText(locale, "输入框额度进度外框", "Ambient quota usage border"),
					Description: wbText(locale, "沿输入框外框低干扰描绘当前模型供应商的 5 小时剩余额度。", "Trace remaining 5-hour provider quota subtly along the composer card perimeter."),
					Modified:    s.uiPrefs.composerHideUsageBorder,
				}, func() {
					c.Key("sw-usage-border")
					toggle.Switch(c, &sw.usageBorder, toggle.SwitchOptions{
						Label:        wbText(locale, "输入框额度进度外框", "Ambient quota usage border"),
						ReduceMotion: reduced,
					}).OnChange(func() {
						s.uiPrefs.composerHideUsageBorder = !sw.usageBorder
					})
				})
			})

			// Section 3: Default Session Automation
			settings.Section(c.Key("sec-conv-cache"), settings.SectionOptions{
				Title:   wbText(locale, "会话默认自动化", "Default Session Automation"),
				Surface: settings.SurfaceFlat,
			}, func(sc *settings.Scope) {
				policyVal := string(s.uiPrefs.defaultCachePolicy)
				if policyVal == "" {
					policyVal = "off"
				}
				sc.Row(c.Key("row-default-cache"), settings.RowOptions{
					Title:       wbText(locale, "新会话默认缓存策略", "Default session cache policy"),
					Description: wbText(locale, "控制右上角缓存策略控件的初始状态；单个会话仍可随时单独切换。", "Sets the initial cache policy for new sessions; individual sessions can override it anytime."),
					Modified:    s.uiPrefs.defaultCachePolicy != threadpanel.CachePolicyOff,
				}, func() {
					c.Key("seg-default-cache")
					segmented.Segmented(c, &policyVal, []segmented.SegmentOption{
						{ID: "off", Label: wbText(locale, "关闭", "Off")},
						{ID: string(threadpanel.CachePolicyAutoCompact), Label: wbText(locale, "自动压缩", "Auto compact")},
						{ID: string(threadpanel.CachePolicyKeepWarm), Label: wbText(locale, "定时保活", "Keep warm")},
					}, segmented.Options{
						Label:        wbText(locale, "新会话默认缓存策略", "Default session cache policy"),
						Size:         button.Compact,
						ReduceMotion: reduced,
						OnChange: func(id string) {
							switch id {
							case string(threadpanel.CachePolicyAutoCompact):
								s.uiPrefs.defaultCachePolicy = threadpanel.CachePolicyAutoCompact
							case string(threadpanel.CachePolicyKeepWarm):
								s.uiPrefs.defaultCachePolicy = threadpanel.CachePolicyKeepWarm
							default:
								s.uiPrefs.defaultCachePolicy = threadpanel.CachePolicyOff
							}
						},
					})
				})
			})
		})
	})
}

type companionCardMeta struct {
	id    string
	title string
	desc  string
	icon  *ui.SVG
}

func companionCardEntries(locale string) []companionCardMeta {
	return []companionCardMeta{
		{id: b2CardEnvID, title: wbText(locale, "执行环境", "Environment"), desc: wbText(locale, "节点、目录与当前 Git 分支信息。", "Host node, working directory, and active Git branch."), icon: icons.Monitor()},
		{id: b2CardContextID, title: wbText(locale, "上下文占用", "Context Capacity"), desc: wbText(locale, "分类展示系统提示、历史对话与工具上下文占用。", "Category breakdown of system, history, and tool tokens."), icon: icons.Sparkles()},
		{id: b2CardCollabID, title: wbText(locale, "协作与子 Agent", "Collaboration"), desc: wbText(locale, "实时追踪当前会话派出的后台任务与订阅状态。", "Live tracker for child sessions and subagent delivery."), icon: icons.Layers()},
		{id: b2CardPlanID, title: wbText(locale, "执行计划", "Execution Plan"), desc: wbText(locale, "在右侧常驻展示步骤进度清单。", "Keep step-by-step plan progress docked alongside the thread."), icon: icons.Check()},
	}
}

func (s *State) renderCompanionStageContent(c *ui.Context, locale string, tok theme.Tokens) {
	cards := companionCardEntries(locale)
	visibleCount := 0
	for _, item := range cards {
		if s.b2Prefs.IsVisible(item.id) {
			visibleCount++
		}
	}
	ui.Column(c.Key("b2-stage-body")).FillWidth().MinWidth(0).Gap(10).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, wbText(locale, "辅助面板状态", "Companion Stack")).
				FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary)
			if s.b2Prefs.GlobalDisabled {
				tag.Tag(c.Key("b2-mode-pill"), wbText(locale, "浮层胶囊模式", "Popover only"), tag.Options{Size: tag.TagMicro})
			} else {
				tag.Tag(c.Key("b2-mode-pill"), wbText(locale, "宽屏常驻停靠", "Docked on wide"), tag.Options{Size: tag.TagMicro, Tone: tag.TagBrand})
			}
		})
		ui.Column(c.Key("b2-stage-mock")).FillWidth().Padding(12).Gap(8).
			Radius(tok.Radius.Control).Background(tok.Surface.Subtle).
			Border(theme.BorderWidthBase, tok.Border.Hairline).Children(func() {
			if s.b2Prefs.GlobalDisabled {
				ui.Text(c, wbText(locale, "宽屏与窄屏统一收进右上角胶囊入口，对话区获得完整居中阅读宽度。", "Stays tucked into the top-right capsule so the transcript keeps full centered measure.")).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).LineHeight(1.48)
			}
			if visibleCount == 0 {
				ui.Text(c, wbText(locale, "当前已隐藏全部 4 张卡片。", "All 4 companion cards are currently hidden.")).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			} else {
				for _, item := range cards {
					if !s.b2Prefs.IsVisible(item.id) {
						continue
					}
					ui.Row(c.Key("b2-preview-item-"+item.id)).FillWidth().Padding(8, 10).Gap(8).
						AlignItems(ui.Center).Radius(tok.Radius.Small).
						Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Hairline).Children(func() {
						ui.Icon(c, item.icon).Size(14, 14).TextColor(tok.Text.Secondary).Shrink(0)
						ui.Text(c, item.title).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Primary).Grow(1)
						ui.Text(c, wbText(locale, "显示", "Shown")).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
					})
				}
			}
			ui.Text(c, fmt.Sprintf(wbText(locale, "已启用 %d / %d 张卡片", "%d / %d cards visible"), visibleCount, len(cards))).
				FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).FontFeatures("tnum")
		})
	})
}

func (s *State) renderInterfaceCompanionTab(
	c *ui.Context,
	locale string,
	useSidePane bool,
	reduced bool,
	tok theme.Tokens,
) {
	cards := companionCardEntries(locale)

	renderControls := func() {
		sw := &s.settings.iface.switches
		settings.Section(c.Key("sec-b2-mode"), settings.SectionOptions{
			Title:   wbText(locale, "停靠与展示模式", "Docking Behavior"),
			Surface: settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			sc.Row(c.Key("row-b2-global-off"), settings.RowOptions{
				Title:       wbText(locale, "全局关闭右侧常驻停靠", "Disable docked companion globally"),
				Description: wbText(locale, "开启后即使宽屏也不再常驻展开辅助卡片，仅保留右上角轻量图标入口按需浮层查看。", "Keep companion cards folded into the top-right capsule even on wide viewports."),
				Modified:    s.b2Prefs.GlobalDisabled,
			}, func() {
				c.Key("sw-b2-global-off")
				toggle.Switch(c, &s.b2Prefs.GlobalDisabled, toggle.SwitchOptions{
					Label:        wbText(locale, "全局关闭右侧常驻停靠", "Disable docked companion globally"),
					ReduceMotion: reduced,
				})
			})
		})

		settings.Section(c.Key("sec-b2-cards"), settings.SectionOptions{
			Title:       wbText(locale, "默认显示卡片", "Visible Companion Cards"),
			Description: wbText(locale, "与会话右上角齿轮菜单双向实时同步。", "Synced live with the companion gear popover inside every session."),
			Surface:     settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			for i, item := range cards {
				idx := i
				captured := item
				defaultVis := captured.id != b2CardPlanID
				sw.companionCardVis[idx] = s.b2Prefs.IsVisible(captured.id)
				sc.Row(c.Key("row-b2-card-"+captured.id), settings.RowOptions{
					Title:       captured.title,
					Description: captured.desc,
					Modified:    sw.companionCardVis[idx] != defaultVis,
					Leading: func() {
						ui.Icon(c, captured.icon).Size(15, 15).TextColor(tok.Text.Secondary)
					},
				}, func() {
					c.Key("sw-b2-card-" + captured.id)
					toggle.Switch(c, &sw.companionCardVis[idx], toggle.SwitchOptions{
						Label:        captured.title,
						ReduceMotion: reduced,
					}).OnChange(func() {
						s.b2Prefs.SetVisible(captured.id, sw.companionCardVis[idx])
					})
				})
			}
		})
	}

	if useSidePane {
		ui.Column(c.Key("iface-b2-col")).FillWidth().MinWidth(0).Gap(20).Children(renderControls)
		return
	}

	ui.Column(c.Key("iface-b2-narrow-col")).FillWidth().MinWidth(0).Gap(20).Children(func() {
		card := ui.Column(c.Key("b2-stage-card")).FillWidth().Padding(14, 16, 16).Gap(10)
		tok.ApplyPanel(card)
		card.Children(func() {
			s.renderCompanionStageContent(c, locale, tok)
		})
		renderControls()
	})
}

func (s *State) renderInterfaceStubTab(c *ui.Context, locale, title, summary string, planned []string) {
	tok := theme.TokensOf(c)
	settings.Section(c.Key("iface-stub-sec"), settings.SectionOptions{
		Title:       title,
		Description: summary,
		Surface:     settings.SurfaceFlat,
	}, func(sc *settings.Scope) {
		sc.Block(c.Key("iface-stub-block"), settings.BlockOptions{}, func() {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				ui.Text(c, wbText(locale, "计划纳入本页的真实配置项：", "Planned controls for this sub-page:")).
					FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Secondary)
				ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
					for i, item := range planned {
						c.Key(fmt.Sprintf("stub-chip-%d", i))
						tag.Tag(c, item, tag.Options{Size: tag.TagMedium})
					}
				})
			})
		})
	})
}
