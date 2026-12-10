package workbench

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type settingsPageID string

const (
	settingsPageGeneral     settingsPageID = "general"
	settingsPageAppearance  settingsPageID = "appearance"
	settingsPageInterface   settingsPageID = "interface"
	settingsPageKeybindings settingsPageID = "keybindings"
	settingsPageRuntimes    settingsPageID = "runtimes"
	settingsPageNodes       settingsPageID = "nodes"
	settingsPageSecurity    settingsPageID = "security"
	settingsPageStorage     settingsPageID = "storage"

	settingsNavWidth          float32 = 224
	settingsNavMinWidth       float32 = 200
	settingsNavMaxWidth       float32 = 320
	settingsStageDefaultWidth float32 = 420
	settingsStageMinWidth     float32 = 320
	settingsStageMaxWidth     float32 = 720
	settingsSideStageMinW     float32 = 1040
)

// wbSettingsState owns retained state for the full-canvas Workbench Settings
// shell and each modular settings page. Call close when retiring Workbench.
type wbSettingsState struct {
	initialized  bool
	activePage   settingsPageID
	navWidth     float32
	navCollapsed bool
	stageWidth   float32
	stageClosed  bool
	searchQuery  string
	navScroll    ui.ScrollState
	stageScroll  ui.ScrollState

	// Per-page scroll and widget states.
	generalScroll     ui.ScrollState
	appearanceScroll  ui.ScrollState
	keybindingsScroll ui.ScrollState
	placeholderScroll ui.ScrollState

	// Fallback Appearance settings state used when Host.RenderAppearance is nil.
	localAppearanceState appearance.SettingsState
	localAppearanceVal   appearance.SettingsValue

	// Keybindings page state.
	kbState  keybindings.State
	kbItems  []keybindings.Item
	kbLocale string

	// Interface & Interaction page state (Level-2 tabs + adaptive live stages).
	iface settingsInterfaceState
}

type ifaceSwitchSlots struct {
	showWorktrees    bool
	showNodes        bool
	showGuides       bool
	showWorkers      bool
	showRuntime      bool
	hoverOn          bool
	revealOn         bool
	jumpOn           bool
	peekOn           bool
	showEnvFooter    bool
	usageBorder      bool
	companionCardVis [4]bool
}

type settingsInterfaceState struct {
	activeSubTab string
	switches     ifaceSwitchSlots

	// Sidebar & Worktree sub-tab (StageSide on wide viewports, StageTop on narrow).
	sidebarScroll       ui.ScrollState
	sidebarPinned       bool
	sidebarPinnedInit   bool
	sidebarTopic        string
	sidebarLastHover    string
	sidebarDemoUntil    time.Time
	sidebarDemoStarted  time.Time
	sidebarDemoProjects []sidebar.WorkspaceProject
	sidebarDemoLocale   string
	sidebarDemoScroll   ui.ScrollState
	sidebarRevealSeq    uint64

	// Conversation & Input sub-tab (StageTop via PinnedStage).
	convScroll        ui.ScrollState
	convPinned        bool
	convPinnedInit    bool
	convDemoComposer  composer.State
	convDemoWorking   sessionWorkingState
	convDemoCacheUI   threadpanel.CachePolicyState
	convDemoPulseEnd  time.Time
	convDemoSeededLoc string

	// Companion panel sub-tab.
	companionScroll ui.ScrollState

	// Placeholder sub-tabs scroll state.
	otherScroll ui.ScrollState
}

func (st *wbSettingsState) ensureInit(locale string) {
	if !st.initialized {
		st.initialized = true
		st.activePage = settingsPageInterface
		st.navWidth = settingsNavWidth
		st.stageWidth = settingsStageDefaultWidth
		st.localAppearanceState = appearance.NewSettingsState()
		st.localAppearanceVal = appearance.SettingsValue{
			Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
		}
	}
	st.ensureKeybindingsSeeded(locale)
	st.iface.ensureSeeded(locale)
}

func (st *wbSettingsState) dismissTransient() {
	if st == nil {
		return
	}
	st.kbState.CancelAll()
	st.kbState.AddOpen = false
	st.kbState.JSONOpen = false
	st.iface.sidebarDemoUntil = time.Time{}
	st.iface.convDemoPulseEnd = time.Time{}
	st.iface.convDemoCacheUI.DismissTransient()
	st.iface.convDemoWorking.dismissTransient()
}

func (st *wbSettingsState) close() {
	if st == nil {
		return
	}
	st.dismissTransient()
	st.kbState.Close()
	st.iface.convDemoComposer.Close()
	st.iface.convDemoWorking.close()
	st.kbItems = nil
	st.iface.sidebarDemoProjects = nil
}

type settingsNavEntry struct {
	id       settingsPageID
	groupID  string
	label    string
	icon     *ui.SVG
	keywords string
	modified bool
}

type settingsNavGroup struct {
	id    string
	title string
}

func (s *State) settingsNavGroups(locale string) []settingsNavGroup {
	return []settingsNavGroup{
		{id: "grp-habits", title: wbText(locale, "界面与习惯", "Interface & Habits")},
		{id: "grp-runtime", title: wbText(locale, "执行程序与节点", "Runtimes & Nodes")},
		{id: "grp-system", title: wbText(locale, "安全与存储", "Security & Storage")},
	}
}

func (s *State) settingsNavEntries(locale string) []settingsNavEntry {
	ifaceModified := s.interfaceModifiedCount() > 0
	kbModified := keybindings.ModifiedCount(s.settings.kbItems) > 0
	return []settingsNavEntry{
		{
			id: settingsPageGeneral, groupID: "grp-habits",
			label: wbText(locale, "常规", "General"), icon: icons.SlidersHorizontal(),
			keywords: "general language locale notification update sync 常规 语言 通知 同步",
		},
		{
			id: settingsPageAppearance, groupID: "grp-habits",
			label: wbText(locale, "外观与显示", "Appearance & Display"), icon: icons.Palette(),
			keywords: "appearance theme dark light oled color accent tint font zoom motion 外观 主题 深色 浅色 纯黑 字体 缩放 动效",
		},
		{
			id: settingsPageInterface, groupID: "grp-habits",
			label: wbText(locale, "界面与交互", "Interface & Interaction"), icon: icons.LayoutGrid(),
			keywords: "interface sidebar worktree workingbar composer companion minimal preset 界面 交互 侧栏 极简 辅助面板 输入框 缓存策略",
			modified: ifaceModified,
		},
		{
			id: settingsPageKeybindings, groupID: "grp-habits",
			label: wbText(locale, "快捷键", "Keybindings"), icon: icons.Keyboard(),
			keywords: "keybindings shortcut hotkey chord bind 快捷键 按键 绑定",
			modified: kbModified,
		},
		{
			id: settingsPageRuntimes, groupID: "grp-runtime",
			label: wbText(locale, "执行程序与模型", "Runtimes & Models"), icon: icons.Cpu(),
			keywords: "runtime provider model quota cache cli agent 执行程序 模型 额度 订阅 账号",
		},
		{
			id: settingsPageNodes, groupID: "grp-runtime",
			label: wbText(locale, "节点与项目", "Nodes & Projects"), icon: icons.Server(),
			keywords: "node server host path worktree git project 节点 服务器 主机 目录 项目",
		},
		{
			id: settingsPageSecurity, groupID: "grp-system",
			label: wbText(locale, "安全与权限", "Security & Permissions"), icon: icons.ShieldCheck(),
			keywords: "security permission approval sandbox command policy 安全 权限 审批 沙箱 命令策略",
		},
		{
			id: settingsPageStorage, groupID: "grp-system",
			label: wbText(locale, "存储与系统", "Storage & System"), icon: icons.HardDrive(),
			keywords: "storage disk cleanup archive backup logs data about 存储 硬盘 清理 归档 备份 日志 关于",
		},
	}
}

func matchesSettingsEntry(e settingsNavEntry, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(e.label), q) {
		return true
	}
	return strings.Contains(strings.ToLower(e.keywords), q)
}

func (s *State) settingsCanMountStagePane(windowW float32) bool {
	return windowW >= settingsSideStageMinW
}

func (s *State) settingsActiveHasStageContent() bool {
	if s.settings.activePage != settingsPageInterface {
		return false
	}
	sub := s.settings.iface.activeSubTab
	return sub == "" || sub == ifaceSubSidebar || sub == ifaceSubCompanion
}

func (s *State) settingsCenterAvailWidth(windowW float32, canMountStage bool) float32 {
	rem := windowW - shellRailWidth
	if !s.settings.navCollapsed {
		navW := s.settings.navWidth
		if navW <= 0 {
			navW = settingsNavWidth
		}
		rem -= navW
	}
	if canMountStage && !s.settings.stageClosed {
		stageW := s.settings.stageWidth
		if stageW <= 0 {
			stageW = settingsStageDefaultWidth
		}
		rem -= stageW
	}
	return max(0, rem)
}

func (s *State) renderSettingsCenterCanvas(
	c *ui.Context,
	locale string,
	windowW float32,
	canMountStage bool,
	leftBg, canvasBg ui.Color,
	reduced bool,
	host Host,
) {
	s.settings.ensureInit(locale)
	contentW := s.settingsCenterAvailWidth(windowW, canMountStage)

	ui.Column(c.Key("wb-settings-canvas")).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "设置中心", "Settings")).Children(func() {
		switch s.settings.activePage {
		case settingsPageAppearance:
			s.renderSettingsAppearancePage(c, locale, contentW, reduced, host)
		case settingsPageInterface:
			s.renderSettingsInterfacePage(c, locale, canMountStage, leftBg, reduced)
		case settingsPageKeybindings:
			s.renderSettingsKeybindingsPage(c, locale, contentW, reduced)
		case settingsPageGeneral:
			s.renderSettingsGeneralPage(c, locale, reduced)
		default:
			s.renderSettingsPlaceholderPage(c, locale, s.settings.activePage, reduced)
		}
		if canMountStage && s.settings.stageClosed {
			openLabel := wbText(locale, "展开右侧面板", "Expand preview panel")
			ui.Box(c.Key("wb-settings-expand-stage-anchor")).Absolute().Top(6).Right(10).ZIndex(2).Children(func() {
				c.Key("settings-stage-expand")
				button.IconButton(c, openLabel, icons.PanelRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(openLabel).OnClick(func() {
					s.settings.stageClosed = false
				})
			})
		}
	})
}

func (s *State) renderSettingsStagePane(
	c *ui.Context,
	locale string,
	mounted bool,
	hasContent bool,
	leftBg, canvasBg ui.Color,
	reduced bool,
) {
	if !mounted {
		ui.Box(c.Key("wb-settings-stage-empty")).Fill()
		return
	}
	tok := theme.TokensOf(c)
	st := &s.settings.iface
	if hasContent {
		st.ensureSeeded(locale)
	}

	ui.Column(c.Key("wb-settings-stage-pane")).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "实时演示面板", "Live Preview Panel")).Children(func() {
		// 36-DIP header aligned with Settings Nav and main Workbench inspector header.
		// Stays present even when the active page has no stage content so the center column never jumps.
		ui.Row(c.Key("settings-stage-head")).FillWidth().Height(shellHeaderHeight).Shrink(0).
			Padding(0, 8, 0, 14).Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			if hasContent {
				ui.Text(c, wbText(locale, "实时演示", "Live Preview")).
					FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			} else {
				ui.Box(c.Key("settings-stage-head-spacer")).Grow(1)
			}
			ui.Row(c.Key("settings-stage-head-actions")).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
				if hasContent && (st.activeSubTab == "" || st.activeSubTab == ifaceSubSidebar) {
					c.Key("stage-pane-replay")
					button.Button(c, wbText(locale, "重播演示", "Replay"), button.Options{
						Icon: icons.Play(),
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Mini,
							ReduceMotion: reduced,
						},
					}).OnClick(func() {
						st.triggerSidebarDemo(c, st.sidebarTopic, reduced)
					})
				}
				collapseLabel := wbText(locale, "收起右侧面板", "Collapse preview panel")
				c.Key("settings-stage-collapse")
				button.IconButton(c, collapseLabel, icons.PanelRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(collapseLabel).OnClick(func() {
					s.settings.stageClosed = true
				})
			})
		})

		if !hasContent {
			ui.Box(c.Key("settings-stage-blank")).FillWidth().Grow(1).MinWidth(0).MinHeight(0)
			return
		}

		ui.Scroll(c.Key("settings-stage-scroll")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).
			Padding(18, 20, 24, 20).TrackScroll(&s.settings.stageScroll).Children(func() {
			switch st.activeSubTab {
			case ifaceSubCompanion:
				s.renderCompanionStageContent(c, locale, tok)
			default:
				s.renderSidebarStageContent(c, locale, leftBg, reduced, false, tok)
			}
		})
	})
}

func (s *State) renderSettingsNavSidebar(c *ui.Context, locale string, bg ui.Color, reduced bool) {
	tok := theme.TokensOf(c)
	groups := s.settingsNavGroups(locale)
	entries := s.settingsNavEntries(locale)

	var nodes []sidebar.SidebarNode
	matchCount := 0
	for _, grp := range groups {
		var groupLeaves []sidebar.SidebarNode
		for _, entry := range entries {
			if entry.groupID != grp.id || !matchesSettingsEntry(entry, s.settings.searchQuery) {
				continue
			}
			var trailBadge *badge.Options
			if entry.modified {
				trailBadge = &badge.Options{Dot: true, Tone: badge.BadgeAccent}
			}
			groupLeaves = append(groupLeaves, sidebar.SidebarNode{
				ID:            string(entry.id),
				Label:         entry.label,
				Icon:          entry.icon,
				TrailingBadge: trailBadge,
			})
			matchCount++
		}
		if len(groupLeaves) == 0 {
			continue
		}
		nodes = append(nodes, sidebar.SidebarNode{
			ID:      grp.id,
			Label:   grp.title,
			Heading: true,
		})
		nodes = append(nodes, groupLeaves...)
	}

	ui.Column(c.Key("wb-settings-nav")).Fill().MinWidth(0).MinHeight(0).
		Background(bg).
		Label(wbText(locale, "设置导航", "Settings Navigation")).Children(func() {
		c.Key("wb-settings-sidebar")
		sidebar.Sidebar(c, nodes, sidebar.Options{
			Label:          wbText(locale, "设置分类", "Settings categories"),
			SelectedID:     string(s.settings.activePage),
			SelectOnFocus:  true,
			RevealSelected: true,
			ReduceMotion:   reduced,
			Scroll:         &s.settings.navScroll,
			ContentPadding: [4]float32{4, 8, 12, 8},
			Header: func() {
				// 36-DIP header aligned with the rest of the workbench chrome.
				ui.Row(c.Key("settings-nav-head")).FillWidth().Height(shellHeaderHeight).Shrink(0).
					Padding(0, 8, 0, 12).Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).
					BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
					ui.Text(c, wbText(locale, "设置", "Settings")).
						FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).
						SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					backLabel := wbText(locale, "返回工作台", "Back to workbench")
					c.Key("settings-back-home")
					button.IconButton(c, backLabel, icons.ArrowLeft(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					}).Tooltip(backLabel).OnClick(func() {
						s.returnToWorkspaceHome()
					})
				})
				ui.Box(c.Key("settings-nav-search")).FillWidth().Padding(8, 8, 4, 8).Children(func() {
					c.Key("settings-search-input")
					input.SearchInput(c, &s.settings.searchQuery, input.SearchOptions{
						Label:        wbText(locale, "搜索设置", "Search settings"),
						Placeholder:  wbText(locale, "搜索设置项…", "Search settings…"),
						Size:         button.Small,
						ReduceMotion: reduced,
					})
				})
				if matchCount == 0 && strings.TrimSpace(s.settings.searchQuery) != "" {
					ui.Column(c.Key("settings-search-empty")).FillWidth().Padding(14, 12).Gap(4).Children(func() {
						ui.Text(c, wbText(locale, "未找到匹配分类", "No matching section")).
							FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Secondary)
						ui.Text(c, wbText(locale, "试试搜索「Worktree」「外观」「快捷键」或「WorkingBar」。", "Try Worktree, appearance, keybindings, or WorkingBar.")).
							FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).LineHeight(1.45)
					})
				}
			},
			Footer: func() {
				ui.Row(c.Key("settings-nav-footer")).FillWidth().Height(shellFooterHeight).Shrink(0).
					Padding(0, 12).Gap(6).AlignItems(ui.Center).
					BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
					ui.Icon(c, icons.Cloud()).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, wbText(locale, "桌面形态 · 主节点同步", "Desktop · Primary node sync")).
						FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).
						SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				})
			},
			OnSelect: func(id string) {
				next := settingsPageID(id)
				if s.settings.activePage != next {
					s.settings.dismissTransient()
					s.settings.activePage = next
				}
			},
		}).FillWidth().Grow(1).MinHeight(0)
	})
}
