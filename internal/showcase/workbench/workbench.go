package workbench

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// Host supplies optional host-window controls (return to gallery, theme mode,
// locale, and zoom) so the workbench stays fully decoupled from any gallery
// internals while sharing the active window appearance.
type Host struct {
	OnExit         func()
	AppearanceMode func() theme.AppearanceMode
	OnAppearance   func(theme.AppearanceMode)
	SetLocale      func(string)
	OnResetZoom    func()
	CodeStyle      func() codeblock.CodeStyle
}

// State owns all retained UI and workspace state for one mounted fullscreen
// ADE workbench instance. Always call Close when discarding State.
type State struct {
	closed bool

	// Shell layout & pane visibility.
	navWidth         float32
	toolWidth        float32
	navClosed        bool
	toolClosed       bool
	cardsClosed      bool
	activeInspector  inspectorPane
	narrowPane       split.WorkbenchPane
	showWorktrees    bool
	hideWorktreeNode bool
	hideWorkerBadges bool

	// Workspace tree & metadata.
	projects          []sidebar.WorkspaceProject
	worktrees         map[string]*worktreeMeta
	sessions          map[string]*sessionMeta
	sidebarFilter     string
	sidebarScroll     ui.ScrollState
	treeVersion       uint64
	cachedFilterQuery string
	cachedFilterVer   uint64
	cachedFiltered    []sidebar.WorkspaceProject
	viewMenuOpen      bool
	worktreeMenus     map[string]*menu.ActionMenuState
	worktreeNote      string
	hoverScope        *hovercard.Scope
	nextSessionSeq    int
	nextTurnSeq       int

	// Center tabs (sessions + opened code files).
	tabs          []*centerTab
	activeTabID   string
	lastSessionID string

	// Composer & execution settings.
	providers        []composer.ExecutionProvider
	models           []composer.ExecutionModel
	permissions      []composer.ExecutionPermission
	fastEnabled      bool
	permissionID     string
	focusComposer    bool
	compacting       bool
	cachedCompLocale string
	cachedCompItems  []composer.CompletionItem

	// Right inspector panes.
	infoOverviewOpen bool
	infoChangesOpen  bool
	infoWorkersOpen  bool
	infoScroll       ui.ScrollState
	infoChangesList  list.State
	infoWorkersList  list.State
	fileTreeState    filetree.State
	fileDocs         map[string]workspaceFileDoc
	filePaths        []string
	diffFiles        []*diffFileEntry
	diffByPath       map[string]*diffFileEntry
	activeDiffID     string
	nextAnnSeq       int

	// Rail & top bar widgets.
	headerToolbar    toolbar.State
	notifState       notificationcenter.State
	notifItems       []notificationcenter.Item
	notifLocale      string
	notifInitialized bool
	notifDismissed   map[string]bool
	quotaRailState   quotapool.RailState
	quotaMode        quotapool.DisplayMode
	cachedQuotaLoc   string
	cachedQuotaPools []quotapool.Pool
	quotaSyncSeq     int
	palette          commandpalette.State
	paletteMounted   bool

	// Clock anchor for deterministic relative times.
	anchorTime time.Time
}

// New creates a ready-to-render black-box ADE workbench state.
func New() *State {
	diffs := buildInitialDiffFiles()
	docs := buildWorkspaceFileDocs(diffs)
	projects, worktrees, sessions := buildInitialWorkspace()
	providers, models, perms := buildExecutionCatalog()

	wtMenus := make(map[string]*menu.ActionMenuState, len(worktrees))
	for id := range worktrees {
		wtMenus[id] = &menu.ActionMenuState{}
	}
	filePaths := make([]string, 0, len(docs))
	for p := range docs {
		filePaths = append(filePaths, p)
	}
	slices.Sort(filePaths)
	diffByPath := make(map[string]*diffFileEntry, len(diffs))
	for _, df := range diffs {
		diffByPath[df.Path] = df
	}

	s := &State{
		navWidth:         272,
		toolWidth:        396,
		cardsClosed:      true,
		activeInspector:  inspectorDiff,
		narrowPane:       split.WorkbenchConversation,
		showWorktrees:    true,
		projects:         projects,
		worktrees:        worktrees,
		sessions:         sessions,
		worktreeMenus:    wtMenus,
		hoverScope:       &hovercard.Scope{},
		nextSessionSeq:   1,
		nextTurnSeq:      10,
		lastSessionID:    "sess-stream-sse",
		providers:        providers,
		models:           models,
		permissions:      perms,
		permissionID:     "review",
		infoOverviewOpen: true,
		infoChangesOpen:  true,
		infoWorkersOpen:  true,
		fileDocs:         docs,
		filePaths:        filePaths,
		diffFiles:        diffs,
		diffByPath:       diffByPath,
		activeDiffID:     diffs[0].ID,
		nextAnnSeq:       2,
		notifDismissed:   make(map[string]bool),
		anchorTime:       time.Now(),
	}
	s.fileTreeState.Ref = filetree.FileRef{Source: "atlas-engine", Path: "."}
	s.fileTreeState.CWD = "atlas-engine/main"
	s.fileTreeState.Replace(buildFileTreeNodes())

	s.tabs = []*centerTab{
		{ID: "tab:sess-stream-sse", Kind: tabSession, SessionID: "sess-stream-sse", Title: "SSE 多行帧解析与上限保护"},
		{ID: "tab:sess-bench-approval", Kind: tabSession, SessionID: "sess-bench-approval", Title: "高并发帧解码基准压测"},
	}
	s.activeTabID = s.tabs[0].ID
	for _, df := range s.diffFiles {
		s.syncFileAnnotations(df)
	}
	return s
}

// Leave dismisses transient overlays and popups when navigating away from the
// workbench while retaining workspace session data for subsequent re-entry.
func (s *State) Leave() {
	if s == nil || s.closed {
		return
	}
	s.palette.Open = false
	s.notifState.Open = false
	s.viewMenuOpen = false
	s.focusComposer = false
	s.quotaRailState.Dismiss()
	if s.hoverScope != nil {
		s.hoverScope.Close()
	}
	for _, sess := range s.sessions {
		sess.ExecutionUI.Open = false
		if sess.ContextCap != nil {
			sess.ContextCap.Close()
		}
	}
}

// Close releases all retained component states owned by this workbench.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	if s.hoverScope != nil {
		s.hoverScope.Close()
	}
	s.quotaRailState.Close()
	s.headerToolbar.Close()
	for _, sess := range s.sessions {
		if sess.Composer != nil {
			sess.Composer.Close()
		}
		sess.ExecutionUI.Close()
		if sess.ContextCap != nil {
			sess.ContextCap.Close()
		}
		for _, turn := range sess.Turns {
			if turn.ToolGroupState != nil {
				turn.ToolGroupState.Close()
			}
		}
	}
}

func (s *State) ensureNotifications(locale string) {
	if s.notifInitialized && s.notifLocale == locale {
		return
	}
	prevRead := make(map[string]bool, len(s.notifItems))
	for _, it := range s.notifItems {
		prevRead[it.ID] = it.Read
	}
	base := buildNotifications(locale)
	items := make([]notificationcenter.Item, 0, len(base))
	for _, it := range base {
		if s.notifDismissed[it.ID] {
			continue
		}
		if r, ok := prevRead[it.ID]; ok {
			it.Read = r
		}
		items = append(items, it)
	}
	s.notifItems = items
	s.notifLocale = locale
	s.notifInitialized = true
	_ = s.notifState.SetItems(items)
}

func registerModShortcut(c *ui.Context, key ui.Key, fn func()) {
	c.OnWindowShortcut(ui.Cmd, key, fn)
	if ui.Ctrl != ui.Cmd {
		c.OnWindowShortcut(ui.Ctrl, key, fn)
	}
}

// View renders the complete full-viewport ADE workbench.
func (s *State) View(c *ui.Context, host Host) {
	if s.closed {
		return
	}
	locale := c.Locale()
	s.ensureNotifications(locale)
	tok := theme.TokensOf(c)
	w, h := c.Size()
	reduced := motion.Reduced(c, false)

	// Workbench-owned window shortcuts (isolated from Gallery chrome).
	registerModShortcut(c, ui.KeyK, func() {
		s.palette.Query = ""
		s.palette.Open = true
	})
	registerModShortcut(c, ui.KeyB, func() {
		s.navClosed = !s.navClosed
	})
	registerModShortcut(c, ui.KeyJ, func() {
		s.toolClosed = !s.toolClosed
	})

	ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
		s.renderTopBar(c, host, locale, w, reduced)

		shellH := max(float32(0), h-topBarHeight)
		compact := w < 860
		pane := split.WorkbenchAll
		if compact {
			pane = s.narrowPane
			if pane == split.WorkbenchAll {
				pane = split.WorkbenchConversation
			}
		}
		c.Key("workbench-shell")
		ui.Column(c).FillWidth().Height(shellH).MinHeight(0).Clip().Children(func() {
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:            w,
				NavigationWidth:  &s.navWidth,
				ToolWidth:        &s.toolWidth,
				NavigationClosed: s.navClosed,
				ToolClosed:       s.toolClosed,
				CardsClosed:      s.cardsClosed,
				Pane:             pane,
			}, split.ShellLayoutSlots{
				NavigationRail: func() { s.renderRail(c, locale, compact, reduced) },
				Navigation:     func() { s.renderWorkspaceSidebar(c, locale, reduced) },
				Conversation:   func() { s.renderConversationPane(c, host, locale, reduced) },
				Cards:          func() { s.renderWorkerChainCard(c, locale, reduced) },
				Tool:           func() { s.renderInspectorBody(c, host, locale, reduced) },
				ToolSwitch:     func() { s.renderInspectorSwitch(c, locale, compact) },
			}).FillHeight()
		})

		s.renderCommandPalette(c, host, locale)
	})
}
