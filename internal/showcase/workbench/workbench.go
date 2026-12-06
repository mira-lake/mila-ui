package workbench

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	shellTitleBarHeight   float32 = 34
	shellRailWidth        float32 = 52
	shellHeaderHeight     float32 = 36
	shellFooterHeight     float32 = 44
	shellNavDefaultWidth  float32 = 260
	shellNavMinWidth      float32 = 220
	shellNavMaxWidth      float32 = 420
	shellNavMaxRatio      float32 = 0.35
	shellToolDefaultWidth float32 = 340
	shellToolMinWidth     float32 = 280
	shellConversationMin  float32 = 320
	shellFilesTwoColMin   float32 = 520
	shellFilesTreeWidth   float32 = 220
)

// ChromeStyle selects which platform window chrome the workbench renders.
type ChromeStyle uint8

const (
	// ChromeAuto selects macOS on darwin, Web on js/wasip1, and Windows/Linux elsewhere.
	ChromeAuto ChromeStyle = iota
	// ChromeWindows renders a 34-DIP TitleBar with right-aligned desktop caption buttons.
	ChromeWindows
	// ChromeMac renders a 34-DIP TitleBar respecting c.TitleBar().Left with no Windows caption buttons.
	ChromeMac
	// ChromeWeb omits the desktop TitleBar and places the sidebar toggle inside A1.
	ChromeWeb
)

func resolveChromeStyle(style ChromeStyle) ChromeStyle {
	if style != ChromeAuto {
		return style
	}
	switch runtime.GOOS {
	case "darwin":
		return ChromeMac
	case "js", "wasip1":
		return ChromeWeb
	default:
		return ChromeWindows
	}
}

// Host supplies optional native window controls and platform chrome hints so
// the workbench shell remains decoupled from host internals while reflecting
// real window state. Unavailable callbacks (nil) disable the corresponding
// window button.
type Host struct {
	Chrome           ChromeStyle
	OnExit           func()
	OnMinimize       func()
	OnToggleMaximize func()
	IsMaximized      func() bool
}

// State owns retained layout, rail, and sidebar navigation state for one
// mounted fullscreen workbench. Call Close when discarding State.
type State struct {
	closed bool

	navWidth     float32
	toolWidth    float32
	navClosed    bool
	toolClosed   bool
	cardsClosed  bool
	dragCollapse bool

	activeRailID     string
	quotaRail        quotapool.RailState
	quotaDisplayMode quotapool.DisplayMode
	quotaRefresh     quotaRefreshState
	quotaPools       []quotapool.Pool
	quotaLocale      string

	nav          navState
	palette      commandpalette.State
	showArchived bool
	archivedView sidebar.ArchivedSessionsState
	c1Panel      c1Panel
	c1           c1PanelsState
}

// New creates a fullscreen workbench state with the standard desktop shell
// proportions (rail=52, navigation=260 [220..420], workspace>=420,
// tool=340 [280..800]).
func New() *State {
	return &State{
		navWidth:     shellNavDefaultWidth,
		toolWidth:    shellToolDefaultWidth,
		cardsClosed:  true,
		activeRailID: railIDWorkspace,
	}
}

// DragCollapse reports whether dragging the navigation or tool pane past its
// minimum width collapses the pane on release. Defaults to false (clamp at
// minimum).
func (s *State) DragCollapse() bool {
	if s == nil {
		return false
	}
	return s.dragCollapse
}

// SetDragCollapse configures whether dragging the navigation or tool pane past
// its minimum width collapses the pane on release.
func (s *State) SetDragCollapse(enabled bool) {
	if s == nil {
		return
	}
	s.dragCollapse = enabled
}

// Leave resets transient popovers and menus when navigating away while keeping
// pane widths, open/closed preferences, and session tree state intact.
func (s *State) Leave() {
	if s == nil || s.closed {
		return
	}
	s.quotaRail.Dismiss()
	s.nav.dismissTransient()
	s.archivedView.DismissTransient()
	s.palette.Open = false
}

// Close releases retained resources owned by this workbench.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.quotaRail.Close()
	s.quotaRefresh.reset()
	s.nav.close()
	s.archivedView.Close()
	s.palette.Open = false
}

func isEnglish(locale string) bool {
	return strings.HasPrefix(strings.ToLower(locale), "en")
}

func wbText(locale, zh, en string) string {
	if isEnglish(locale) {
		return en
	}
	return zh
}

func registerModShortcut(c *ui.Context, key ui.Key, fn func()) {
	c.OnWindowShortcut(ui.Cmd, key, fn)
	if ui.Ctrl != ui.Cmd {
		c.OnWindowShortcut(ui.Ctrl, key, fn)
	}
}

func leftWingSurface(tok theme.Tokens) ui.Color {
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Surface.Canvas
	case theme.AppearanceDark:
		return tok.Surface.Inset
	default:
		return tok.Surface.Subtle
	}
}

// View renders the fullscreen workbench across the entire window.
func (s *State) View(c *ui.Context, host Host) {
	if s == nil || s.closed {
		return
	}
	locale := c.Locale()
	tok := theme.TokensOf(c)
	w, _ := c.Size()
	reduced := motion.Reduced(c, false)
	leftBg := leftWingSurface(tok)
	canvasBg := tok.Surface.Canvas

	s.nav.init(locale)
	s.nav.pruneSettledArchives(locale)
	s.ensureQuotaPools(locale)

	registerModShortcut(c, ui.KeyB, func() {
		s.navClosed = !s.navClosed
	})
	registerModShortcut(c, ui.KeyJ, func() {
		s.toolClosed = !s.toolClosed
	})
	registerModShortcut(c, ui.KeyN, func() {
		s.navClosed = false
		s.showArchived = false
		s.nav.createSessionInActiveTarget(locale)
	})
	registerModShortcut(c, ui.KeyK, func() {
		s.openCommandPalette()
	})

	chrome := resolveChromeStyle(host.Chrome)
	var titleBarSlot func()
	if chrome != ChromeWeb {
		titleBarSlot = func() {
			s.renderTitleBar(c, locale, chrome, leftBg, reduced, host)
		}
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).Children(func() {
		c.Key("workbench-shell")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:                w,
			TitleBarHeight:       shellTitleBarHeight,
			CardsTopInset:        shellHeaderHeight + 16,
			NavigationWidth:      &s.navWidth,
			ToolWidth:            &s.toolWidth,
			NavigationReset:      shellNavDefaultWidth,
			ToolReset:            shellToolDefaultWidth,
			NavigationMin:        shellNavMinWidth,
			NavigationMax:        shellNavMaxWidth,
			NavigationMaxRatio:   shellNavMaxRatio,
			ToolMin:              shellToolMinWidth,
			ConversationMin:      shellConversationMin,
			DragCollapse:         s.dragCollapse,
			OnNavigationCollapse: func() { s.navClosed = true },
			OnToolCollapse:       func() { s.toolClosed = true },
			NavigationClosed:     s.navClosed,
			ToolClosed:           s.toolClosed,
			CardsClosed:          s.cardsClosed,
			Pane:                 split.WorkbenchAll,
			ReduceMotion:         reduced,
		}, split.ShellLayoutSlots{
			TitleBar: titleBarSlot,
			NavigationRail: func() {
				s.renderNavRail(c, locale, chrome, leftBg, reduced)
			},
			Navigation: func() {
				s.renderNavSidebar(c, locale, leftBg, reduced)
			},
			Conversation: func() {
				ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
					Label(wbText(locale, "主工作区", "Main Workspace")).Children(func() {
					showWebExit := chrome == ChromeWeb && host.OnExit != nil
					if showWebExit || s.toolClosed {
						ui.Row(c).FillWidth().Height(shellHeaderHeight).Shrink(0).
							Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
							ui.Box(c).Grow(1).MinWidth(0)
							if showWebExit {
								exitLabel := wbText(locale, "返回展厅", "Back to gallery")
								c.Key("wb-exit-showcase")
								button.Button(c, exitLabel, button.Options{
									Icon: icons.ArrowLeft(),
									Style: button.Style{
										Variant:      button.Quiet,
										Size:         button.Compact,
										ReduceMotion: reduced,
									},
								}).OnClick(host.OnExit)
							}
							if s.toolClosed {
								openLabel := wbText(locale, "展开右侧面板", "Expand tool panel")
								c.Key("wb-open-tool")
								button.IconButton(c, openLabel, icons.PanelRight(), button.Style{
									Variant:      button.Quiet,
									Size:         button.Compact,
									ReduceMotion: reduced,
								}).Tooltip(openLabel).OnClick(func() {
									s.toolClosed = false
								})
							}
						})
					}
					if s.showArchived {
						c.Key("wb-workspace-archived")
						sidebar.ArchivedSessionsView(c, &s.archivedView, s.nav.archivedEntries(), sidebar.ArchivedSessionsOptions{
							ReduceMotion: reduced,
							OnRestore: func(ids []string) {
								s.nav.restoreArchivedSessions(ids)
							},
							OnDelete: func(ids []string) {
								s.nav.deleteArchivedSessions(ids)
							},
							OnClose: func() {
								s.showArchived = false
							},
						}).Grow(1).MinHeight(0)
						return
					}
					ui.Box(c).FillWidth().Grow(1).MinHeight(0)
				})
			},
			Tool: func() {
				s.renderC1Pane(c, locale, w, canvasBg, reduced)
			},
		}).Grow(1).MinHeight(0)
		s.renderCommandPalette(c, locale)
	})
}

func (s *State) renderSidebarToggleButton(c *ui.Context, locale string, size button.Size, reduced bool) {
	toggleLabel := wbText(locale, "收起侧边栏", "Collapse sidebar")
	if s.navClosed {
		toggleLabel = wbText(locale, "展开侧边栏", "Expand sidebar")
	}
	c.Key("wb-rail-toggle-nav")
	button.IconButton(c, toggleLabel, icons.PanelLeft(), button.Style{
		Variant:      button.Quiet,
		Size:         size,
		ReduceMotion: reduced,
	}).Tooltip(toggleLabel).OnClick(func() {
		s.navClosed = !s.navClosed
	})
}

func (s *State) renderTitleBar(c *ui.Context, locale string, chrome ChromeStyle, bg ui.Color, reduced bool, host Host) {
	bar := c.TitleBar()
	ui.Row(c).Fill().MinWidth(0).Background(bg).AlignItems(ui.Center).Children(func() {
		if chrome == ChromeMac && bar.Left > 0 {
			ui.Box(c).Width(bar.Left).Shrink(0)
			ui.Box(c).Padding(0, theme.SpaceTight, 0, theme.SpaceTight).Shrink(0).Center().Children(func() {
				s.renderSidebarToggleButton(c, locale, button.Compact, reduced)
			})
		} else {
			// Center the sidebar toggle straight above the 52-DIP A1 rail icons.
			ui.Box(c).Width(shellRailWidth).Shrink(0).Center().Children(func() {
				s.renderSidebarToggleButton(c, locale, button.Compact, reduced)
			})
		}

		// Open full-width titlebar drag area.
		ui.Box(c).Grow(1).MinWidth(0).FillHeight().DragWindow()

		if chrome == ChromeWindows {
			maximized := host.OnToggleMaximize != nil && host.IsMaximized != nil && host.IsMaximized()
			c.Key("wb-win-controls")
			split.WindowControls(c, split.WindowControlsOptions{
				Maximized:        maximized,
				OnMinimize:       host.OnMinimize,
				OnToggleMaximize: host.OnToggleMaximize,
				OnClose:          host.OnExit,
			})
		} else if host.OnExit != nil {
			exitLabel := wbText(locale, "返回展厅", "Back to gallery")
			ui.Box(c).Padding(0, theme.SpaceTight, 0, 0).Shrink(0).Center().Children(func() {
				c.Key("wb-exit-showcase")
				button.Button(c, exitLabel, button.Options{
					Icon: icons.ArrowLeft(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
				}).OnClick(host.OnExit)
			})
		}
	})
}

func wbSeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func (s *State) renderC1Pane(c *ui.Context, locale string, totalW float32, canvasBg ui.Color, reduced bool) {
	tok := theme.TokensOf(c)
	seam := wbSeamColor(tok)
	effectiveW := s.c1EffectiveWidth(totalW)

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "右侧面板", "Tool Panel")).Children(func() {
		// 36-DIP C1 header: active tab shows icon + label; unselected tabs reveal their label on hover/focus.
		ui.Row(c).FillWidth().Height(shellHeaderHeight).Shrink(0).
			Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceMicro).
			BorderWidth(0, 0, 1, 0).BorderColor(seam).Children(func() {
			ui.Row(c.Key("wb-c1-tabs")).Grow(1).MinWidth(0).ClipX().AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				s.renderC1SwitchButton(c, "wb-c1-thread", c1PanelThreadInfo, wbText(locale, "会话信息", "Overview"), icons.Info(), reduced)
				s.renderC1SwitchButton(c, "wb-c1-git", c1PanelGit, "Git", icons.GitBranch(), reduced)
				s.renderC1SwitchButton(c, "wb-c1-changes", c1PanelChanges, wbText(locale, "变更", "Changes"), icons.FileDiff(), reduced)
				s.renderC1SwitchButton(c, "wb-c1-artifacts", c1PanelArtifacts, wbText(locale, "产物", "Artifacts"), icons.Layers(), reduced)
				s.renderC1SwitchButton(c, "wb-c1-files", c1PanelFiles, wbText(locale, "文件", "Files"), icons.FolderOpen(), reduced)
			})

			collapseLabel := wbText(locale, "收起右侧面板", "Collapse tool panel")
			c.Key("wb-c1-collapse")
			button.IconButton(c, collapseLabel, icons.PanelRight(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     true,
				ReduceMotion: reduced,
			}).Tooltip(collapseLabel).OnClick(func() {
				s.toolClosed = true
			})
		})

		// Body below the 36-DIP header.
		ui.Column(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			if s.c1Panel == c1PanelFiles {
				s.renderC1FilesShell(c, locale, effectiveW, tok, seam)
				return
			}
			s.renderC1Body(c, locale, effectiveW, reduced)
		})
	})
}

func (s *State) renderC1SwitchButton(c *ui.Context, key string, target c1Panel, label string, icon *ui.SVG, reduced bool) {
	selected := s.c1Panel == target
	c.Key(key)
	if selected {
		button.Button(c, label, button.Options{
			Icon: icon,
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     true,
				ReduceMotion: reduced,
			},
		}).OnClick(func() {
			s.c1Panel = target
		})
		return
	}
	button.ExpandingIconButton(c, label, icon, button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		ReduceMotion: reduced,
	}).AlignSelf(ui.Center).Shrink(0).OnClick(func() {
		s.c1Panel = target
	})
}

func (s *State) renderC1FilesShell(c *ui.Context, locale string, effectiveW float32, tok theme.Tokens, seam ui.Color) {
	if effectiveW >= shellFilesTwoColMin {
		ui.Row(c).Fill().MinWidth(0).MinHeight(0).Children(func() {
			// Left: file reader/editor placeholder area.
			ui.Column(c).Grow(1).MinWidth(0).FillHeight().Center().Gap(theme.SpaceMicro).
				Padding(theme.SpaceSection).BorderWidth(0, 1, 0, 0).BorderColor(seam).Children(func() {
				ui.Icon(c, icons.FolderOpen()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, wbText(locale, "文件正文区（空壳）", "File viewer (placeholder)")).
					FontSize(tok.Typography.Body).FontWeight(500).TextColor(tok.Text.Secondary)
				ui.Text(c, wbText(locale, "可在左侧 B1 聊天的同时拉宽此处阅读文档", "Drag wider to read documents alongside B1 chat")).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
			// Right: collapsible directory tree placeholder area.
			ui.Column(c).Width(shellFilesTreeWidth).Shrink(0).FillHeight().
				Padding(theme.SpaceGroup).Gap(theme.SpaceMicro).Children(func() {
				ui.Text(c, wbText(locale, "目录树（空壳）", "File tree (placeholder)")).
					FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted)
			})
		})
		return
	}

	ui.Column(c).Fill().Center().Gap(theme.SpaceMicro).Padding(theme.SpaceSection).Children(func() {
		ui.Icon(c, icons.FolderOpen()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, wbText(locale, "文件（空壳）", "Files (placeholder)")).
			FontSize(tok.Typography.Body).FontWeight(500).TextColor(tok.Text.Secondary)
		ui.Text(c, wbText(locale, "向左拖宽 C1 可体验左正文 + 右目录树双栏", "Drag C1 wider to preview reader + tree split")).
			FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
	})
}
