package workbench

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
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
	navWidth     *ui.Signal[float32]
	navCollapsed bool
	stageWidth   *ui.Signal[float32]
	stageClosed  bool
	searchQuery  *ui.Signal[string]
	navScroll    *ui.ScrollState
	stageScroll  *ui.ScrollState

	// Per-page scroll and widget states.
	generalScroll     *ui.ScrollState
	appearanceScroll  *ui.ScrollState
	keybindingsScroll *ui.ScrollState
	placeholderScroll *ui.ScrollState

	// Fallback Appearance settings state used when Host.RenderAppearance is nil.
	localAppearanceState appearance.SettingsState
	localAppearanceVal   *ui.Signal[*appearance.SettingsValue]

	// Keybindings page state.
	kbState keybindings.State
	kbItems *ui.Signal[*[]keybindings.Item]

	// Interface & Interaction page state (Level-2 tabs + adaptive live stages).
	iface settingsInterfaceState
}

type settingsInterfaceState struct {
	activeSubTab *ui.Signal[string]
	cardScroll   *ui.ScrollState
	cardOffsets  map[string]float32

	sidebarPinned       *ui.Signal[bool]
	sidebarTopic        *ui.Signal[string]
	sidebarDemo         settingsDemo
	sidebarDemoProjects []sidebar.WorkspaceProject
	sidebarDemoLocale   string
	sidebarDemoScroll   *ui.ScrollState
	sidebarRevealSeq    *ui.Signal[uint64]

	convScroll        *ui.ScrollState
	convPinned        *ui.Signal[bool]
	convDemoComposer  composer.State
	convDemoCacheUI   threadpanel.CachePolicyState
	convDemo          settingsDemo
	convDemoSeededLoc string
}

func (st *wbSettingsState) ensureInit(locale string) {
	if !st.initialized {
		st.initialized = true
		st.activePage = settingsPageInterface
		st.navWidth = ui.NewSignal(settingsNavWidth)
		st.stageWidth = ui.NewSignal(settingsStageDefaultWidth)
		st.searchQuery = ui.NewSignal("")
		st.navScroll = ui.NewScrollState()
		st.stageScroll = ui.NewScrollState()
		st.generalScroll = ui.NewScrollState()
		st.appearanceScroll = ui.NewScrollState()
		st.keybindingsScroll = ui.NewScrollState()
		st.placeholderScroll = ui.NewScrollState()
		st.localAppearanceState = appearance.NewSettingsState()
		st.localAppearanceVal = ui.NewSignalFunc(new(defaultSettingsAppearance()), func(a, b *appearance.SettingsValue) bool { return *a == *b })
	}
	st.ensureKeybindingsSeeded(locale)
	st.iface.ensureSeeded(locale)
}

func (st *wbSettingsState) dismissTransient() {
	if st == nil {
		return
	}
	st.kbState.CancelAll()
	st.kbState.SetAddOpen(false)
	st.kbState.SetJSONOpen(false)
	st.iface.sidebarDemo.stop()
	st.iface.convDemo.stop()
	st.iface.convDemoCacheUI.DismissTransient()
}

func (st *wbSettingsState) close() {
	if st == nil {
		return
	}
	st.dismissTransient()
	st.kbState.Close()
	st.iface.convDemoComposer.Close()
	if st.kbItems != nil {
		st.kbItems.Set(new([]keybindings.Item))
	}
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

func (s *State) settingsNavEntries(locale string, modified settingsNavChanges) []settingsNavEntry {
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
			modified: modified.iface,
		},
		{
			id: settingsPageKeybindings, groupID: "grp-habits",
			label: wbText(locale, "快捷键", "Keybindings"), icon: icons.Keyboard(),
			keywords: "keybindings shortcut hotkey chord bind 快捷键 按键 绑定",
			modified: modified.shortcuts,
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

func (s *State) settingsSideStage(fallback bool) ui.Reader[bool] {
	size := ui.Current().Size()
	return ui.NewMemo(func() bool {
		if w := size.Get().Width; w > 0 {
			return s.settingsCanMountStagePane(w)
		}
		return fallback
	})
}

func (s *State) settingsActiveHasStageContent() bool {
	if s.settings.activePage != settingsPageInterface {
		return false
	}
	if s.settings.iface.activeSubTab == nil {
		return true
	}
	sub := s.settings.iface.activeSubTab.Peek()
	return sub == "" || sub == ifaceSubSidebar || sub == ifaceSubCompanion
}

func (s *State) settingsCenterAvailWidth(windowW float32, canMountStage bool) float32 {
	rem := windowW - shellRailWidth
	if !s.settings.navCollapsed {
		navW := s.settings.navWidth.Peek()
		if navW <= 0 {
			navW = settingsNavWidth
		}
		rem -= navW
	}
	if canMountStage && !s.settings.stageClosed {
		stageW := s.settings.stageWidth.Peek()
		if stageW <= 0 {
			stageW = settingsStageDefaultWidth
		}
		rem -= stageW
	}
	return max(0, rem)
}

// Concrete shell colors are samples taken before the settings page mounts.
// Read the live surface for nested previews opened after a theme change.
func settingsBackground(bg style.Color, chrome bool) style.Attr {
	if bg.Themed() {
		return style.Background(bg)
	}
	return style.Background(theme.Color(func(t *theme.Tokens) style.Color {
		if chrome {
			return split.ChromeSurface(*t)
		}
		return t.Surface.Canvas
	}))
}

func (s *State) renderSettingsCenterCanvas(
	locale string,
	windowW float32,
	canMountStage bool,
	leftBg, canvasBg style.Color,
	reduced bool,
	host Host,
) {
	s.settings.ensureInit(locale)
	size := ui.Current().Size()
	side := s.settingsSideStage(canMountStage)
	ui.Column().Key("wb-settings-canvas").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), settingsBackground(canvasBg, false)).
		Label(wbText(locale, "设置中心", "Settings")).Children(func() {
		ui.DynamicOn(func() settingsPageID {
			s.observeWorkspace()
			return s.settings.activePage
		}, func(page settingsPageID) {
			width := size.Peek().Width
			if width <= 0 {
				width = windowW
			}
			contentW := s.settingsCenterAvailWidth(width, side.Peek())
			switch page {
			case settingsPageAppearance:
				s.renderSettingsAppearancePage(locale, contentW, reduced, host)
			case settingsPageInterface:
				s.renderSettingsInterfacePage(locale, side.Peek(), leftBg, reduced)
			case settingsPageKeybindings:
				s.renderSettingsKeybindingsPage(locale, contentW, reduced)
			case settingsPageGeneral:
				s.renderSettingsGeneralPage(locale, reduced)
			default:
				s.renderSettingsPlaceholderPage(locale, page, reduced)
			}
		})
		ui.Show(func() bool {
			s.observeWorkspace()
			return side.Get() && s.settings.stageClosed
		}, func() {
			openLabel := wbText(locale, "展开右侧面板", "Expand preview panel")
			ui.Box().Key("wb-settings-expand-stage-anchor").Style(style.Position(style.Absolute), style.Top(6), style.Right(10), style.ZIndex(2)).Children(func() {
				button.IconButton(openLabel, icons.PanelRight(), button.Style{
					Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced,
				}).Key("settings-stage-expand").Tooltip(openLabel).OnClick(func() {
					s.settings.stageClosed = false
					s.workspaceChanged()
				})
			})
		})
	})
}

func (s *State) renderSettingsStagePane(
	locale string,
	mounted bool,
	hasContent bool,
	leftBg, canvasBg style.Color,
	reduced bool,
) {
	size := ui.Current().Size()
	ui.Show(func() bool {
		s.observeWorkspace()
		if w := size.Get().Width; w > 0 {
			return s.settingsCanMountStagePane(w) && !s.settings.stageClosed
		}
		return mounted
	}, func() {
		st := &s.settings.iface
		section := ui.NewMemo(func() string {
			s.observeWorkspace()
			if st.activeSubTab == nil {
				if hasContent {
					return ifaceSubSidebar
				}
				return ""
			}
			sub := st.activeSubTab.Get()
			if !s.settingsActiveHasStageContent() {
				return ""
			}
			return sub
		})
		visible := func() bool { return section.Get() != "" }
		ui.Column().Key("wb-settings-stage-pane").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), settingsBackground(canvasBg, false)).
			Label(wbText(locale, "实时演示面板", "Live Preview Panel")).Children(func() {
			// Keep the header and collapse action mounted on pages without a preview.
			ui.Row().Key("settings-stage-head").Style(settingsHeader(14)).Children(func() {
				ui.Show(visible, func() {
					ui.Text(wbText(locale, "实时演示", "Live Preview")).Style(settingsHeading())
				}, func() { ui.Box().Key("settings-stage-head-spacer").Style(style.Grow(1)) })
				ui.Row().Key("settings-stage-head-actions").Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(func() {
					ui.Show(func() bool { return section.Get() == ifaceSubSidebar }, func() {
						button.Button(wbText(locale, "重播演示", "Replay"), button.Options{
							Icon:  icons.Play(),
							Style: button.Style{Variant: button.Quiet, Size: button.Mini, ReduceMotion: reduced},
						}).Key("stage-pane-replay").OnClick(func() { st.triggerSidebarDemo(st.sidebarTopic.Peek(), reduced) })
					})
					collapseLabel := wbText(locale, "收起右侧面板", "Collapse preview panel")
					button.IconButton(collapseLabel, icons.PanelRight(), button.Style{
						Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced,
					}).Key("settings-stage-collapse").Tooltip(collapseLabel).OnClick(func() {
						s.settings.stageClosed = true
						s.workspaceChanged()
					})
				})
			})
			ui.Show(visible, func() {
				ui.ScrollView().Key("settings-stage-scroll").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Padding(18, 20, 24, 20)).
					TrackScroll(s.settings.stageScroll).Children(func() {
					ui.DynamicOn(section.Get, func(sub string) {
						if sub == ifaceSubCompanion {
							s.renderCompanionStageContent(locale)
						} else {
							s.renderSidebarStageContent(locale, leftBg, reduced, false)
						}
					})
				})
			}, func() {
				ui.Box().Key("settings-stage-blank").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0))
			})
		})
	}, func() {
		ui.Box().Key("wb-settings-stage-empty").Style(style.Width(style.Fill), style.Height(style.Fill))
	})
}

func settingsHeader(inset float32) style.Attr {
	return style.Of(style.Width(style.Fill), style.Height(shellHeaderHeight), style.NoShrink(true), style.Padding(0, 8, 0, inset),
		style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderWidth(0, 0, 1, 0),
		style.BorderColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Border.Hairline })))
}

func settingsHeading() style.Attr {
	return theme.Style(func(tok *theme.Tokens) style.Attr {
		return style.Of(style.FontSize(tok.Typography.Body), style.FontWeight(600), style.TextColor(tok.Text.Primary),
			style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
	})
}

type settingsNavChanges struct{ iface, shortcuts bool }

func (s *State) settingsNavNodes(locale, query string, modified settingsNavChanges) []sidebar.SidebarNode {
	groups := s.settingsNavGroups(locale)
	entries := s.settingsNavEntries(locale, modified)

	var nodes []sidebar.SidebarNode

	for _, grp := range groups {
		var groupLeaves []sidebar.SidebarNode
		for _, entry := range entries {
			if entry.groupID != grp.id || !matchesSettingsEntry(entry, query) {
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

	return nodes
}

func (s *State) renderSettingsNavSidebar(locale string, bg style.Color, reduced bool) {
	query := s.settings.searchQuery
	selected := ui.NewMemo(func() string {
		s.observeWorkspace()
		return string(s.settings.activePage)
	})
	modified := ui.NewMemoFunc(func() *settingsNavChanges {
		s.observeWorkspace()
		return &settingsNavChanges{s.interfaceModifiedCount() > 0, keybindings.ModifiedCount(*s.settings.kbItems.Get()) > 0}
	}, func(a, b *settingsNavChanges) bool { return *a == *b })
	nodes := ui.NewMemo(func() *[]sidebar.SidebarNode {
		return new(s.settingsNavNodes(locale, query.Get(), *modified.Get()))
	})
	ui.Column().Key("wb-settings-nav").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), settingsBackground(bg, true)).
		Label(wbText(locale, "设置导航", "Settings Navigation")).Children(func() {
		sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {
			return *nodes.Get(), sidebar.Options{
				Label:          wbText(locale, "设置分类", "Settings categories"),
				SelectedID:     selected.Get(),
				SelectOnFocus:  true,
				RevealSelected: true,
				ReduceMotion:   reduced,
				Scroll:         s.settings.navScroll,
				ContentPadding: [4]float32{4, 8, 12, 8},
				Header: func() {
					// 36-DIP header aligned with the rest of the workbench chrome.
					ui.Row().Key("settings-nav-head").Style(settingsHeader(12)).Children(func() {
						ui.Text(wbText(locale, "设置", "Settings")).
							Style(settingsHeading())
						backLabel := wbText(locale, "返回工作台", "Back to workbench")

						button.IconButton(backLabel, icons.ArrowLeft(), button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							ReduceMotion: reduced,
						}).Key("settings-back-home").Tooltip(backLabel).OnClick(func() {
							s.returnToWorkspaceHome()
							s.workspaceChanged()
						})
					})
					ui.Box().Key("settings-nav-search").Style(style.Width(style.Fill), style.Padding(8, 8, 4, 8)).Children(func() {
						input.SearchInput(query, input.SearchOptions{
							Label:        wbText(locale, "搜索设置", "Search settings"),
							Placeholder:  wbText(locale, "搜索设置项…", "Search settings…"),
							Size:         button.Small,
							ReduceMotion: reduced,
						}).Element.Key("settings-search-input")
					})
					ui.Show(func() bool { return len(*nodes.Get()) == 0 && strings.TrimSpace(query.Get()) != "" }, func() {
						ui.Column().Key("settings-search-empty").Style(style.Width(style.Fill), style.Padding(14, 12), style.Gap(4)).Children(func() {
							ui.Text(wbText(locale, "未找到匹配分类", "No matching section")).
								Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(500), style.TextColor(tok.Text.Secondary))
								}))
							ui.Text(wbText(locale, "试试搜索「Worktree」「外观」「快捷键」或「WorkingBar」。", "Try Worktree, appearance, keybindings, or WorkingBar.")).
								Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted), style.LineHeight(1.45))
								}))
						})
					})
				},
				Footer: func() {
					ui.Row().Key("settings-nav-footer").Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.Width(style.Fill), style.Height(shellFooterHeight), style.NoShrink(true), style.Padding(0, 12), style.Gap(6), style.Align(style.Center), style.BorderColor(tok.Border.Hairline), style.BorderWidth(1, 0, 0, 0))
					})).Children(func() {
						ui.Icon(icons.Cloud()).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.Width(13), style.Height(13), style.TextColor(tok.Text.Muted), style.NoShrink(true))
						})).AccessHidden(true)
						ui.Text(wbText(locale, "桌面形态 · 主节点同步", "Desktop · Primary node sync")).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
							}))
					})
				},
				OnSelect: func(id string) {
					next := settingsPageID(id)
					if s.settings.activePage != next {
						s.settings.dismissTransient()
						s.settings.activePage = next
						s.workspaceChanged()
					}
				},
			}
		}).Key("wb-settings-sidebar").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	})
}
