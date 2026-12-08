package workbench

import (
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
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const (
	shellTitleBarHeight   float32 = 34
	shellRailWidth        float32 = 44
	shellHeaderHeight     float32 = 36
	shellFooterHeight     float32 = 36
	shellNavDefaultWidth  float32 = 260
	shellNavMinWidth      float32 = 220
	shellNavMaxWidth      float32 = 420
	shellNavMaxRatio      float32 = 0.35
	shellToolDefaultWidth float32 = 340
	shellToolMinWidth     float32 = 280
	shellConversationMin  float32 = 320
)

// ChromeStyle selects which platform window chrome the workbench renders.
type ChromeStyle = split.ChromeStyle

const (
	// ChromeAuto selects macOS on darwin, Web on js/wasip1, and Windows/Linux elsewhere.
	ChromeAuto ChromeStyle = split.ChromeAuto
	// ChromeWindows renders a 34-DIP TitleBar with right-aligned desktop caption buttons.
	ChromeWindows ChromeStyle = split.ChromeWindows
	// ChromeMac renders a 34-DIP TitleBar respecting c.TitleBar().Left with no Windows caption buttons.
	ChromeMac ChromeStyle = split.ChromeMac
	// ChromeWeb omits the desktop TitleBar and places the sidebar toggle inside A1.
	ChromeWeb ChromeStyle = split.ChromeWeb
)

func resolveChromeStyle(style ChromeStyle) ChromeStyle {
	return split.ResolveChromeStyle(style)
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

	layoutPrefs  split.ShellLayoutPrefs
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
	b1           b1TabsState
	b2Prefs      threadpanel.CompanionPrefs
	c1Panel      c1Panel
	c1           c1PanelsState
}

// New creates a fullscreen workbench state with the standard desktop shell
// proportions (rail=44, navigation=260 [220..420], workspace>=320,
// tool=340 [280..]).
func New() *State {
	return &State{
		layoutPrefs: split.ShellLayoutPrefs{
			NavigationWidth: shellNavDefaultWidth,
			ToolWidth:       shellToolDefaultWidth,
		},
		cardsClosed:  true,
		activeRailID: railIDWorkspace,
	}
}

func (s *State) effectiveNavWidth() float32 {
	if s.layoutPrefs.NavigationWidth > 0 {
		return s.layoutPrefs.NavigationWidth
	}
	return shellNavDefaultWidth
}

func (s *State) effectiveToolWidth() float32 {
	if s.layoutPrefs.ToolWidth > 0 {
		return s.layoutPrefs.ToolWidth
	}
	return shellToolDefaultWidth
}

func (s *State) setNavClosed(closed bool) {
	s.layoutPrefs.NavigationClosed = closed
}

func (s *State) setToolClosed(closed bool) {
	s.layoutPrefs.ToolClosed = closed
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
	s.dismissB1Transient()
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
	s.b1.close()
	s.c1.close()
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
		s.setNavClosed(!s.layoutPrefs.NavigationClosed)
	})
	registerModShortcut(c, ui.KeyJ, func() {
		s.setToolClosed(!s.layoutPrefs.ToolClosed)
	})
	registerModShortcut(c, ui.KeyN, func() {
		s.setNavClosed(false)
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
			Width:              w,
			TitleBarHeight:     shellTitleBarHeight,
			RailWidth:          shellRailWidth,
			CardsTopInset:      shellHeaderHeight + 16,
			Prefs:              &s.layoutPrefs,
			NavigationReset:    shellNavDefaultWidth,
			ToolReset:          shellToolDefaultWidth,
			NavigationMin:      shellNavMinWidth,
			NavigationMax:      shellNavMaxWidth,
			NavigationMaxRatio: shellNavMaxRatio,
			ToolMin:            shellToolMinWidth,
			ConversationMin:    shellConversationMin,
			DragCollapse:       s.dragCollapse,
			CardsClosed:        s.cardsClosed,
			Pane:               split.WorkbenchAll,
			ReduceMotion:       reduced,
		}, split.ShellLayoutSlots{
			TitleBar: titleBarSlot,
			NavigationRail: func() {
				s.renderNavRail(c, locale, chrome, leftBg, reduced)
			},
			Navigation: func() {
				s.renderNavSidebar(c, locale, leftBg, reduced, host)
			},
			Conversation: func() {
				s.renderB1Workspace(c, locale, canvasBg, reduced)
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
	if s.layoutPrefs.NavigationClosed {
		toggleLabel = wbText(locale, "展开侧边栏", "Expand sidebar")
	}
	c.Key("wb-rail-toggle-nav")
	button.IconButton(c, toggleLabel, icons.PanelLeft(), button.Style{
		Variant:      button.Quiet,
		Size:         size,
		ReduceMotion: reduced,
	}).Tooltip(toggleLabel).OnClick(func() {
		s.setNavClosed(!s.layoutPrefs.NavigationClosed)
	})
}

func (s *State) renderTitleBar(c *ui.Context, locale string, chrome ChromeStyle, bg ui.Color, reduced bool, host Host) {
	var winCtrls *split.WindowControlsOptions
	if chrome == ChromeWindows {
		maximized := host.OnToggleMaximize != nil && host.IsMaximized != nil && host.IsMaximized()
		winCtrls = &split.WindowControlsOptions{
			Maximized:        maximized,
			OnMinimize:       host.OnMinimize,
			OnToggleMaximize: host.OnToggleMaximize,
			OnClose:          host.OnExit,
		}
	}
	c.Key("wb-titlebar")
	split.TitleBar(c, split.TitleBarOptions{
		Chrome:         chrome,
		Height:         shellTitleBarHeight,
		RailWidth:      shellRailWidth,
		Background:     bg,
		WindowControls: winCtrls,
		Leading: func(c *ui.Context) {
			s.renderSidebarToggleButton(c, locale, button.Compact, reduced)
		},
	})
}

func wbSeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func (s *State) renderC1Pane(c *ui.Context, locale string, totalW float32, canvasBg ui.Color, reduced bool) {
	s.c1.init()
	effectiveW := s.c1EffectiveWidth(totalW)
	order := s.c1.panelOrder
	if len(order) == 0 {
		order = defaultC1PanelOrder()
	}

	panelTabs := make([]threadpanel.PanelTab, 0, len(order))
	panelByID := make(map[string]c1Panel, len(order))
	activeKey, _, _ := c1PanelMeta(s.c1Panel, locale)
	for _, panel := range order {
		key, label, icon := c1PanelMeta(panel, locale)
		panelByID[key] = panel
		panelTabs = append(panelTabs, threadpanel.PanelTab{
			ID:    key,
			Key:   key,
			Label: label,
			Icon:  icon,
		})
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "右侧面板", "Tool Panel")).Children(func() {
		c.Key("wb-c1-header")
		threadpanel.PanelHeader(c, activeKey, panelTabs, threadpanel.PanelHeaderOptions{
			ReduceMotion:  reduced,
			CollapseKey:   "wb-c1-collapse",
			CollapseLabel: wbText(locale, "收起右侧面板", "Collapse tool panel"),
			OnSelect: func(id string) {
				if target, ok := panelByID[id]; ok {
					s.c1Panel = target
				}
			},
			OnCollapse: func() {
				s.setToolClosed(true)
			},
		})

		// Body below the 36-DIP header.
		ui.Column(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			s.renderC1Body(c, locale, effectiveW, reduced)
		})
	})
}
