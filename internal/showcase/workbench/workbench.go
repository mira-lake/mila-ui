package workbench

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

const (
	shellTitleBarHeight   float32 = 34
	shellRailWidth        float32 = 44
	shellHeaderHeight     float32 = 36
	shellFooterHeight     float32 = 36
	shellNavDefaultWidth  float32 = 280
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
	// RenderAppearance optionally mounts the host's live Appearance & Display
	// settings panel inside the Settings view so theme, tint, zoom, and motion
	// edits update the surrounding application immediately. The width reader
	// tracks the center column after padding and pane resizing.
	RenderAppearance func(availableWidth func() float32)
}

type wbUIPrefs struct {
	sidebarJumpDisabled         bool
	sidebarWorktreePeekDisabled bool
	workingMinimal              bool
	workingHideActivity         bool
	composerPlanTint            bool
	composerHideUsageBorder     bool
	defaultCachePolicy          threadpanel.CachePolicyMode
}

// State owns retained layout, rail, and sidebar navigation state for one
// mounted fullscreen workbench. Call Close when discarding State.
type State struct {
	closed            bool
	workspaceRevision *ui.Signal[uint64]
	panePrefs         *ui.Signal[split.ShellLayoutPrefs]

	layoutPrefs  split.ShellLayoutPrefs
	cardsClosed  bool
	dragCollapse bool

	activeRailID     string
	prevRailID       string
	quotaRail        quotapool.RailState
	quotaDisplayMode quotapool.DisplayMode
	quotaRefresh     quotaRefreshState
	quotaPools       []quotapool.Pool
	quotaLocale      string

	nav                  navState
	pendingExample       string
	nodes                []nodeHostInfo
	projectRecords       []projectRecord
	projectLocale        string
	projectsInitialized  bool
	projectMgr           projectManagerState
	showProjects         bool
	newSession           newSessionState
	palette              commandpalette.State
	showArchived         bool
	archivedView         sidebar.ArchivedSessionsState
	b1                   b1TabsState
	b2Prefs              threadpanel.CompanionPrefs
	uiPrefs              wbUIPrefs
	hideSessionEnvFooter bool
	c1Panel              c1Panel
	panelPrefs           panelPreferences
	activePanels         *ui.Signal[*c1PanelsState]
	checkouts            map[navParentKey]*c1PanelsState
	settings             wbSettingsState
}

// New creates a fullscreen workbench state with the standard desktop shell
// proportions (rail=44, navigation=280 [220..420], workspace>=320,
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
	s.publishLayout()
}

func (s *State) setToolClosed(closed bool) {
	s.layoutPrefs.ToolClosed = closed
	s.publishLayout()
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
	if s.dragCollapse != enabled {
		s.dragCollapse = enabled
		s.workspaceChanged()
	}
}

// Leave resets transient popovers and menus when navigating away while keeping
// pane widths, open/closed preferences, and session tree state intact.
func (s *State) Leave() {
	if s == nil || s.closed {
		return
	}
	s.quotaRail.Dismiss()
	s.nav.dismissTransient()
	s.projectMgr.dismissTransient()
	s.newSession.dismissTransient()
	s.archivedView.DismissTransient()
	s.dismissB1Transient()
	s.settings.dismissTransient()
	s.dismissCommandPalette()
}

// Close releases retained resources owned by this workbench.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.quotaRail.Reset()
	s.quotaRefresh.reset()
	s.nav.close()
	s.projectMgr.close()
	s.newSession.close()
	s.archivedView.Close()
	s.b1.close()
	s.closePanels()
	s.settings.close()
	s.dismissCommandPalette()
}

func (s *State) returnToWorkspaceHome() {
	defer s.workspaceChanged()
	s.activeRailID = railIDWorkspace
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	s.dismissB1Transient()
	s.settings.dismissTransient()
	if s.layoutPrefs.NavigationClosed {
		s.setNavClosed(false)
	}
}

func (s *State) openSettings() {
	s.Leave()
	s.activeRailID = railIDSettings
	s.workspaceChanged()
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

func wbProp(locale, zh, en string) prop.Text {
	return prop.Str(wbText(locale, zh, en))
}

func wbWithReduced(reduced bool, build func(), attrs ...style.Attr) {
	if !reduced {
		build()
		return
	}
	el := theme.WithReducedMotion(ui.NewSignal(true), build)
	if len(attrs) > 0 {
		el.Style(attrs...)
	}
}

func wbWithReducedOverlay(reduced bool, build func()) {
	if !reduced {
		build()
		return
	}
	theme.WithReducedMotion(ui.NewSignal(true), build).
		Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Size(1)).
		PassThrough(true).IgnoreInput(true).AccessHidden(true)
}

func wbBannerTone(t surface.BannerTone) func() surface.BannerTone {
	return func() surface.BannerTone { return t }
}

// wbWorkspaceSurface identifies the authoritative top-level B1 surface,
// driving both B1 rendering and whether C1 binds to an active session or
// renders an empty pane without closing the user's panel.
type wbWorkspaceSurface uint8

const (
	wbSurfaceSession wbWorkspaceSurface = iota
	wbSurfaceNewSession
	wbSurfaceProjects
	wbSurfaceArchived
)

func (s *State) activeSurface() wbWorkspaceSurface {
	switch {
	case s.showProjects:
		return wbSurfaceProjects
	case s.showArchived:
		return wbSurfaceArchived
	case s.newSession.open:
		return wbSurfaceNewSession
	default:
		return wbSurfaceSession
	}
}
