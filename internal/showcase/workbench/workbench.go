package workbench

import (
	"slices"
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
	// edits update the surrounding application immediately.
	RenderAppearance func(c *ui.Context, maxWidth float32)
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
	closed bool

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
	c1                   c1PanelsState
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
	s.projectMgr.dismissTransient()
	s.newSession.dismissTransient()
	s.archivedView.DismissTransient()
	s.dismissB1Transient()
	s.settings.dismissTransient()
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
	s.projectMgr.close()
	s.newSession.close()
	s.archivedView.Close()
	s.b1.close()
	s.c1.close()
	s.settings.close()
	s.palette.Open = false
}

func (s *State) returnToWorkspaceHome() {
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

// View renders the fullscreen workbench across the entire window.
func (s *State) View(c *ui.Context, host Host) {
	if s == nil || s.closed {
		return
	}
	locale := c.Locale()
	tok := theme.TokensOf(c)
	w, _ := c.Size()
	reduced := motion.Reduced(c, false)
	leftBg := split.ChromeSurface(tok)
	canvasBg := tok.Surface.Canvas

	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	s.syncHiddenProjects()
	s.projectMgr.pruneHideUndos(s.projectRecords)
	s.nav.pruneSettledArchives(locale)
	s.ensureQuotaPools(locale)
	if s.prevRailID == railIDSettings && s.activeRailID != railIDSettings {
		s.settings.dismissTransient()
	}
	s.prevRailID = s.activeRailID
	if s.showArchived {
		if s.showProjects || (s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != "") || s.projectMgr.relinkOpen {
			s.leaveProjectsManager()
		}
		if s.newSession.open {
			s.closeNewSession()
		}
	}

	s.registerWorkbenchShortcuts(c, locale, w)

	chrome := resolveChromeStyle(host.Chrome)
	var titleBarSlot func()
	if chrome != ChromeWeb {
		titleBarSlot = func() {
			s.renderTitleBar(c, locale, chrome, leftBg, reduced, host)
		}
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).Children(func() {
		if s.activeRailID == railIDSettings {
			s.settings.ensureInit(locale)
			canMountStage := s.settingsCanMountStagePane(w)
			stageClosed := !canMountStage || s.settings.stageClosed
			hasStageContent := s.settingsActiveHasStageContent()
			c.Key("workbench-settings-shell")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:              w,
				TitleBarHeight:     shellTitleBarHeight,
				RailWidth:          shellRailWidth,
				NavigationWidth:    &s.settings.navWidth,
				ToolWidth:          &s.settings.stageWidth,
				NavigationReset:    settingsNavWidth,
				ToolReset:          settingsStageDefaultWidth,
				NavigationMin:      settingsNavMinWidth,
				NavigationMax:      settingsNavMaxWidth,
				NavigationMaxRatio: 0.28,
				ToolMin:            settingsStageMinWidth,
				ToolMax:            settingsStageMaxWidth,
				ToolMaxRatio:       0.48,
				ConversationMin:    440,
				NavigationClosed:   s.settings.navCollapsed,
				ToolClosed:         stageClosed,
				DragCollapse:       s.dragCollapse,
				OnNavigationCollapse: func() {
					s.settings.navCollapsed = true
				},
				OnToolCollapse: func() {
					if canMountStage {
						s.settings.stageClosed = true
					}
				},
				CardsClosed:  true,
				Pane:         split.WorkbenchAll,
				ReduceMotion: reduced,
			}, split.ShellLayoutSlots{
				TitleBar: titleBarSlot,
				NavigationRail: func() {
					s.renderNavRail(c, locale, chrome, leftBg, reduced)
				},
				Navigation: func() {
					s.renderSettingsNavSidebar(c, locale, leftBg, reduced)
				},
				Conversation: func() {
					s.renderSettingsCenterCanvas(c, locale, w, canMountStage, leftBg, canvasBg, reduced, host)
				},
				Tool: func() {
					s.renderSettingsStagePane(c, locale, !stageClosed, hasStageContent, leftBg, canvasBg, reduced)
				},
			}).Grow(1).MinHeight(0)
		} else {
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
		}
		s.renderCommandPalette(c, locale)
		if s.showProjects && s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != "" {
			renderProjectRelinkDialog(c, &s.projectMgr, &s.projectRecords, s.nodes, locale, reduced, func(rec projectRecord) {
				s.syncSavedProject(locale, rec)
			})
		} else {
			if !s.showProjects && s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != "" {
				s.projectMgr.closeDialog()
			}
			renderProjectFormDialog(c, &s.projectMgr, &s.projectRecords, s.nodes, locale, reduced, func(rec projectRecord) {
				s.syncSavedProject(locale, rec)
			}, func(projectID string) {
				s.syncRemovedProject(projectID)
			})
		}
		if !s.projectMgr.DialogOpen {
			s.newSession.selectCreatedProject = false
		}
	})
}

func (s *State) ensureProjectsInit(locale string) {
	if len(s.nodes) == 0 {
		s.nodes = defaultWorkbenchNodes()
	}
	if !s.projectsInitialized {
		s.projectsInitialized = true
		s.projectRecords = defaultWorkbenchProjects(locale)
		s.projectLocale = locale
		return
	}
	if s.projectLocale != locale {
		prevNotes := wbText(s.projectLocale, "日常笔记", "Daily notes")
		nextNotes := wbText(locale, "日常笔记", "Daily notes")
		prevDev := wbText(s.projectLocale, "开发服", "Dev server")
		nextDev := wbText(locale, "开发服", "Dev server")
		prevTest := wbText(s.projectLocale, "快检测试", "Quick test")
		nextTest := wbText(locale, "快检测试", "Quick test")
		migrateQA := func(actions []projectQuickAction) {
			for j := range actions {
				qa := &actions[j]
				if qa.ID == "qa-dev" && qa.Name == prevDev {
					qa.Name = nextDev
				}
				if qa.ID == "qa-test" && qa.Name == prevTest {
					qa.Name = nextTest
				}
			}
		}
		for i := range s.projectRecords {
			if s.projectRecords[i].ID == "wb-proj-notes" && s.projectRecords[i].Name == prevNotes {
				s.projectRecords[i].Name = nextNotes
			}
			if s.projectRecords[i].ID == "wb-proj-ui" {
				migrateQA(s.projectRecords[i].Automation.QuickActions)
				for _, ov := range s.projectRecords[i].NodeOverrides {
					migrateQA(ov.QuickActions)
				}
			}
		}
		if s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != "" {
			if s.projectMgr.Draft.EditingID == "wb-proj-notes" && s.projectMgr.Draft.Name == prevNotes {
				s.projectMgr.Draft.Name = nextNotes
			}
			if s.projectMgr.Draft.EditingID == "wb-proj-ui" {
				migrateQA(s.projectMgr.Draft.Automation.QuickActions)
				for _, ov := range s.projectMgr.Draft.NodeOverrides {
					if ov != nil {
						migrateQA(ov.QuickActions)
					}
				}
				for _, sc := range s.projectMgr.Draft.NodeScratch {
					if sc != nil {
						migrateQA(sc.QuickActions)
					}
				}
			}
		}
		s.projectMgr.Draft.Error = ""
		s.projectMgr.Draft.ErrorField = ""
		s.projectMgr.relinkError = ""
		s.newSession.launchError = ""
		s.projectLocale = locale
	}
}

func (s *State) syncHiddenProjects() {
	s.nav.setHiddenProjects(s.projectRecords)
}

func (s *State) openProjectsManager(locale string) {
	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	s.showProjects = true
	s.showArchived = false
	s.closeNewSession()
	s.dismissB1Transient()
}

func (s *State) leaveProjectsManager() {
	s.showProjects = false
	if s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != "" {
		s.projectMgr.closeDialog()
	}
	if s.projectMgr.relinkOpen {
		s.projectMgr.closeRelink()
	}
	s.projectMgr.resetActiveHideUndos()
}

func (s *State) openNewProjectDialog(locale string) {
	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	s.projectMgr.closeRelink()
	s.projectMgr.openNewDialog(s.nodes)
}

func (s *State) renderExpandToolButton(c *ui.Context, locale string, reduced bool) {
	if !s.layoutPrefs.ToolClosed {
		return
	}
	openLabel := wbText(locale, "展开右侧面板", "Expand tool panel")
	c.Key("wb-open-tool")
	button.IconButton(c, openLabel, icons.PanelRight(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		ReduceMotion: reduced,
	}).Tooltip(openLabel).OnClick(func() {
		s.setToolClosed(false)
	})
}

func (s *State) renderRestoreEnvFooterButton(c *ui.Context, locale string, reduced bool) {
	if !s.hideSessionEnvFooter {
		return
	}
	c.Key("wb-show-env-footer")
	threadpanel.SessionEnvRestoreButton(c, threadpanel.SessionEnvRestoreOptions{
		Label:        wbText(locale, "显示底部环境条", "Show environment bar"),
		ReduceMotion: reduced,
		OnRestore: func() {
			s.hideSessionEnvFooter = false
		},
	})
}

func (s *State) syncSavedProject(locale string, rec projectRecord) {
	s.nav.init(locale)
	s.ensureProjectsInit(locale)

	existing := s.nav.findProjectByID(rec.ID)
	primary, hasPrimary := rec.primaryBinding()
	primaryBranch := primary.DefaultBranch
	if primaryBranch == "" {
		primaryBranch = "main"
	}

	if existing == nil {
		s.nav.clearCollapsedAndAttention()
		wsProj := sidebar.WorkspaceProject{
			ID:       rec.ID,
			Label:    rec.Name,
			Expanded: true,
		}
		if rec.Kind == projectKindGit {
			if hasPrimary {
				if len(primary.Worktrees) > 0 {
					for _, wt := range primary.Worktrees {
						branch := wt.Branch
						if branch == "" {
							branch = primaryBranch
						}
						wsProj.Worktrees = append(wsProj.Worktrees, sidebar.WorkspaceWorktree{
							ID:       wt.ID,
							Branch:   branch,
							Node:     primary.NodeID,
							Primary:  wt.IsMain,
							Expanded: true,
						})
						s.nav.setWorktreeMeta(wt.ID, &worktreeMeta{
							baseRef:     "origin/" + primaryBranch,
							hasRemote:   strings.TrimSpace(rec.RemoteURL) != "",
							hasUpstream: strings.TrimSpace(rec.RemoteURL) != "",
							node:        primary.NodeID,
							path:        wt.Path,
						})
					}
				} else {
					wtID := rec.ID + "-wt-main"
					wsProj.Worktrees = append(wsProj.Worktrees, sidebar.WorkspaceWorktree{
						ID:       wtID,
						Branch:   primaryBranch,
						Node:     primary.NodeID,
						Primary:  true,
						Expanded: true,
					})
					s.nav.setWorktreeMeta(wtID, &worktreeMeta{
						baseRef:     "origin/" + primaryBranch,
						hasRemote:   strings.TrimSpace(rec.RemoteURL) != "",
						hasUpstream: strings.TrimSpace(rec.RemoteURL) != "",
						node:        primary.NodeID,
						path:        primary.Path,
					})
				}
			}
		}
		s.nav.projects = append(s.nav.projects, wsProj)
	} else {
		existing.Label = rec.Name
		if rec.Kind == projectKindGit {
			if len(existing.Worktrees) == 0 {
				wtID := rec.ID + "-wt-main"
				wtPath := primary.Path
				if len(primary.Worktrees) > 0 {
					wtID = primary.Worktrees[0].ID
					if primary.Worktrees[0].Branch != "" {
						primaryBranch = primary.Worktrees[0].Branch
					}
					if primary.Worktrees[0].Path != "" {
						wtPath = primary.Worktrees[0].Path
					}
				}
				wt := sidebar.WorkspaceWorktree{
					ID:       wtID,
					Branch:   primaryBranch,
					Node:     primary.NodeID,
					Primary:  true,
					Expanded: true,
					Sessions: slices.Clone(existing.Sessions),
				}
				existing.Worktrees = []sidebar.WorkspaceWorktree{wt}
				existing.Sessions = nil
				s.nav.setWorktreeMeta(wtID, &worktreeMeta{
					baseRef:     "origin/" + primaryBranch,
					hasRemote:   strings.TrimSpace(rec.RemoteURL) != "",
					hasUpstream: strings.TrimSpace(rec.RemoteURL) != "",
					node:        primary.NodeID,
					path:        wtPath,
				})
			} else if hasPrimary {
				hasRemote := strings.TrimSpace(rec.RemoteURL) != ""
				boundByNode := make(map[string]projectNodeBinding, len(rec.Nodes))
				recWTByID := make(map[string]projectWorktreeEntry)
				for _, b := range rec.Nodes {
					if !b.Materialized || strings.TrimSpace(b.Path) == "" {
						continue
					}
					boundByNode[b.NodeID] = b
					for _, rw := range b.Worktrees {
						if rw.ID != "" {
							recWTByID[rw.ID] = rw
						}
					}
				}

				kept := make([]sidebar.WorkspaceWorktree, 0, len(existing.Worktrees))
				wasPrimaryByID := make(map[string]bool, len(existing.Worktrees))
				selDropped := false
				for _, wt := range existing.Worktrees {
					nodeID := wt.Node
					if nodeID == "" {
						nodeID = primary.NodeID
						wt.Node = nodeID
					}
					binding, ok := boundByNode[nodeID]
					if !ok {
						if s.nav.selectedID == wt.ID {
							selDropped = true
						}
						for _, sess := range wt.Sessions {
							if s.nav.selectedID == sess.ID {
								selDropped = true
							}
							s.nav.disposeSessionState(sess.ID)
							s.retireB1Session(sess.ID)
						}
						delete(s.nav.worktreeMenus, wt.ID)
						delete(s.nav.worktreeMeta, wt.ID)
						s.retireB1Worktree(wt.ID, nil)
						continue
					}
					if wt.Primary {
						wasPrimaryByID[wt.ID] = true
					}
					meta := s.nav.ensureWorktreeMeta(wt)
					meta.node = nodeID
					meta.hasRemote = hasRemote
					if rw, hasRecWT := recWTByID[wt.ID]; hasRecWT {
						if strings.TrimSpace(rw.Path) != "" {
							meta.path = rw.Path
						}
						if strings.TrimSpace(rw.Branch) != "" {
							wt.Branch = rw.Branch
						}
					} else if wt.Primary && strings.TrimSpace(binding.Path) != "" {
						meta.path = binding.Path
						if wt.Branch == "" && binding.DefaultBranch != "" {
							wt.Branch = binding.DefaultBranch
						}
					}
					wt.Primary = false
					kept = append(kept, wt)
				}

				// Select or synthesize the single primary worktree on primary.NodeID without
				// re-homing sessions from dropped nodes.
				primaryIdx := -1
				for i := range kept {
					if kept[i].Node == primary.NodeID && recWTByID[kept[i].ID].IsMain {
						primaryIdx = i
						break
					}
				}
				if primaryIdx < 0 {
					for i := range kept {
						if kept[i].Node == primary.NodeID && wasPrimaryByID[kept[i].ID] {
							primaryIdx = i
							break
						}
					}
				}
				if primaryIdx >= 0 {
					kept[primaryIdx].Primary = true
					meta := s.nav.ensureWorktreeMeta(kept[primaryIdx])
					if strings.TrimSpace(primary.Path) != "" {
						meta.path = primary.Path
					}
				} else {
					mainID := rec.ID + "-wt-main"
					mainBranch := primaryBranch
					mainPath := primary.Path
					for _, rw := range primary.Worktrees {
						if rw.IsMain {
							if rw.ID != "" {
								mainID = rw.ID
							}
							if strings.TrimSpace(rw.Branch) != "" {
								mainBranch = strings.TrimSpace(rw.Branch)
							}
							if strings.TrimSpace(rw.Path) != "" {
								mainPath = strings.TrimSpace(rw.Path)
							}
							break
						}
					}
					for _, kw := range kept {
						if kw.ID == mainID {
							mainID = rec.ID + "-wt-main-" + sanitizeProjectSlug(primary.NodeID)
							break
						}
					}
					mainWT := sidebar.WorkspaceWorktree{
						ID:       mainID,
						Branch:   mainBranch,
						Node:     primary.NodeID,
						Primary:  true,
						Expanded: true,
					}
					kept = append([]sidebar.WorkspaceWorktree{mainWT}, kept...)
					s.nav.setWorktreeMeta(mainID, &worktreeMeta{
						baseRef:     "origin/" + mainBranch,
						hasRemote:   hasRemote,
						hasUpstream: hasRemote,
						node:        primary.NodeID,
						path:        mainPath,
					})
				}
				existing.Worktrees = kept
				if selDropped {
					s.nav.selectFallback()
				}
			}
		} else if len(existing.Worktrees) > 0 {
			for _, wt := range existing.Worktrees {
				existing.Sessions = append(existing.Sessions, wt.Sessions...)
				delete(s.nav.worktreeMenus, wt.ID)
				delete(s.nav.worktreeMeta, wt.ID)
				s.retireB1Worktree(wt.ID, nil)
			}
			existing.Worktrees = nil
		}
	}

	s.syncHiddenProjects()
	if s.newSession.open || s.newSession.selectCreatedProject {
		if existing == nil || s.newSession.selectCreatedProject || s.newSession.projectID == rec.ID {
			s.selectNewSessionProject(rec)
		}
		s.newSession.selectCreatedProject = false
	}
}

func (s *State) syncRemovedProject(projectID string) {
	if projectID == "" {
		return
	}
	removedWTs, removedSessions := s.nav.removeProjectByID(projectID)
	for _, wtID := range removedWTs {
		s.retireB1Worktree(wtID, nil)
	}
	for _, sessID := range removedSessions {
		s.retireB1Session(sessID)
	}
	s.syncHiddenProjects()
	if s.newSession.projectID == projectID {
		s.reconcileNewSessionAfterProjectRemoved()
	}
}

func (s *State) syncRemovedWorktree(projectID, wtID string) {
	removeProjectWorktreeByID(&s.projectRecords, projectID, wtID)
	if s.newSession.worktreeTarget == wtID {
		s.newSession.worktreeTarget = launchWorktreeMain
	}
}

func (s *State) restoreArchivedSessions(locale string, ids []string) {
	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	restoredProjIDs := s.nav.restoreArchivedSessions(ids)
	if len(restoredProjIDs) == 0 {
		return
	}
	for _, pid := range restoredProjIDs {
		navProj := s.nav.findProjectByID(pid)
		if navProj == nil {
			continue
		}
		if existingRec, ok := findProjectRecord(s.projectRecords, pid); ok {
			if existingRec.Kind == projectKindGit {
				s.reconcileRestoredWorktreesIntoRecord(existingRec, navProj)
			}
			continue
		}
		if snap, ok := s.projectMgr.takeRemovedProject(pid); ok {
			snap.Hidden = false
			s.reconcileRestoredNavWithSnapshot(navProj, &snap)
			s.projectRecords = append(s.projectRecords, snap)
			continue
		}
		synthesized := s.synthesizeRestoredProjectRecord(navProj)
		s.projectRecords = append(s.projectRecords, synthesized)
	}
	s.syncHiddenProjects()
}

func (s *State) reconcileRestoredNavWithSnapshot(navProj *sidebar.WorkspaceProject, snap *projectRecord) {
	if navProj == nil || snap == nil || snap.Kind != projectKindGit {
		return
	}
	hasRemote := strings.TrimSpace(snap.RemoteURL) != ""
	snapWTByID := make(map[string]struct {
		nodeID string
		branch string
		wt     projectWorktreeEntry
	})
	for _, b := range snap.Nodes {
		for _, rw := range b.Worktrees {
			if rw.ID != "" {
				snapWTByID[rw.ID] = struct {
					nodeID string
					branch string
					wt     projectWorktreeEntry
				}{nodeID: b.NodeID, branch: b.DefaultBranch, wt: rw}
			}
		}
	}
	for wi := range navProj.Worktrees {
		wt := &navProj.Worktrees[wi]
		if info, ok := snapWTByID[wt.ID]; ok {
			if wt.Node == "" {
				wt.Node = info.nodeID
			}
			wt.Primary = info.wt.IsMain
			baseBranch := info.branch
			if baseBranch == "" {
				baseBranch = snap.defaultBranchName()
			}
			s.nav.setWorktreeMeta(wt.ID, &worktreeMeta{
				baseRef:     "origin/" + baseBranch,
				hasRemote:   hasRemote,
				hasUpstream: hasRemote,
				node:        wt.Node,
				path:        info.wt.Path,
			})
		} else if len(navProj.Worktrees) == 1 {
			wt.Primary = true
		}
	}
	s.reconcileRestoredWorktreesIntoRecord(snap, navProj)
}

func (s *State) reconcileRestoredWorktreesIntoRecord(rec *projectRecord, navProj *sidebar.WorkspaceProject) {
	if rec == nil || navProj == nil || rec.Kind != projectKindGit {
		return
	}
	for _, wt := range navProj.Worktrees {
		nodeID := wt.Node
		if nodeID == "" {
			if primary, ok := rec.primaryBinding(); ok {
				nodeID = primary.NodeID
			} else {
				nodeID = defaultPreferredNodeID(s.nodes)
			}
		}
		meta := s.nav.ensureWorktreeMeta(wt)
		if _, hasBinding := rec.bindingForNode(nodeID); !hasBinding {
			rec.Nodes = append(rec.Nodes, projectNodeBinding{
				NodeID:        nodeID,
				Path:          meta.path,
				Materialized:  true,
				DefaultBranch: rec.defaultBranchName(),
			})
		}
		found := false
		for bi := range rec.Nodes {
			if rec.Nodes[bi].NodeID != nodeID {
				continue
			}
			for _, rw := range rec.Nodes[bi].Worktrees {
				if rw.ID == wt.ID {
					found = true
					break
				}
			}
			if !found {
				rec.Nodes[bi].Worktrees = append(rec.Nodes[bi].Worktrees, projectWorktreeEntry{
					ID:     wt.ID,
					Name:   wt.Branch,
					Branch: wt.Branch,
					Path:   meta.path,
					IsMain: wt.Primary,
				})
			}
			break
		}
	}
}

func (s *State) synthesizeRestoredProjectRecord(navProj *sidebar.WorkspaceProject) projectRecord {
	label := strings.TrimSpace(navProj.Label)
	if label == "" {
		label = navProj.ID
	}
	slug := sanitizeProjectSlug(label)
	prefix := normalizeProjectPrefix("", label)
	defaultNode := defaultPreferredNodeID(s.nodes)
	if len(navProj.Worktrees) == 0 {
		dirPath := "~/workspaces/" + slug
		if host, ok := findNodeHost(s.nodes, defaultNode); ok {
			dirPath = joinNodeWorkspacePath(host.DefaultRoot, slug)
		}
		return projectRecord{
			ID:           navProj.ID,
			Name:         label,
			Slug:         slug,
			Prefix:       prefix,
			Kind:         projectKindFolder,
			Scope:        projectScopeSingleNode,
			PinnedNodeID: defaultNode,
			Nodes: []projectNodeBinding{
				{
					NodeID:       defaultNode,
					Path:         dirPath,
					Materialized: true,
				},
			},
		}
	}
	byNode := make(map[string]int)
	var bindings []projectNodeBinding
	hasPrimary := false
	for wi := range navProj.Worktrees {
		wt := &navProj.Worktrees[wi]
		if wt.Primary {
			hasPrimary = true
		}
		nodeID := wt.Node
		if nodeID == "" {
			nodeID = defaultNode
			wt.Node = nodeID
		}
		meta := s.nav.ensureWorktreeMeta(*wt)
		branch := wt.Branch
		if branch == "" {
			branch = "main"
		}
		idx, ok := byNode[nodeID]
		if !ok {
			idx = len(bindings)
			byNode[nodeID] = idx
			bindings = append(bindings, projectNodeBinding{
				NodeID:        nodeID,
				Path:          meta.path,
				Materialized:  true,
				DefaultBranch: branch,
			})
		}
		bindings[idx].Worktrees = append(bindings[idx].Worktrees, projectWorktreeEntry{
			ID:     wt.ID,
			Name:   branch,
			Branch: branch,
			Path:   meta.path,
			IsMain: wt.Primary,
		})
	}
	if !hasPrimary && len(navProj.Worktrees) > 0 {
		navProj.Worktrees[0].Primary = true
		if len(bindings) > 0 && len(bindings[0].Worktrees) > 0 {
			bindings[0].Worktrees[0].IsMain = true
		}
	}
	scope := projectScopeSingleNode
	pinned := ""
	if len(bindings) > 1 {
		scope = projectScopeGlobal
	} else if len(bindings) == 1 {
		pinned = bindings[0].NodeID
	}
	return projectRecord{
		ID:                navProj.ID,
		Name:              label,
		Slug:              slug,
		Prefix:            prefix,
		Kind:              projectKindGit,
		Scope:             scope,
		PinnedNodeID:      pinned,
		DefaultBaseBranch: "main",
		Nodes:             bindings,
	}
}

func (s *State) renderSidebarToggleButton(c *ui.Context, locale string, size button.Size, reduced bool) {
	if s.activeRailID == railIDSettings {
		toggleLabel := wbText(locale, "收起设置导航", "Collapse settings navigation")
		if s.settings.navCollapsed {
			toggleLabel = wbText(locale, "展开设置导航", "Expand settings navigation")
		}
		c.Key("wb-rail-toggle-settings-nav")
		button.IconButton(c, toggleLabel, icons.PanelLeft(), button.Style{
			Variant:      button.Quiet,
			Size:         size,
			ReduceMotion: reduced,
		}).Tooltip(toggleLabel).OnClick(func() {
			s.settings.navCollapsed = !s.settings.navCollapsed
		})
		return
	}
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
		Leading: func() {
			s.renderSidebarToggleButton(c, locale, button.Compact, reduced)
		},
	})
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

func (s *State) renderC1Pane(c *ui.Context, locale string, totalW float32, canvasBg ui.Color, reduced bool) {
	s.c1.init()
	hasSessionContext := s.activeSurface() == wbSurfaceSession

	var panelTabs []threadpanel.PanelTab
	var panelByID map[string]c1Panel
	activeKey := ""
	if hasSessionContext {
		order := s.c1.panelOrder
		if len(order) == 0 {
			order = defaultC1PanelOrder()
		}
		panelTabs = make([]threadpanel.PanelTab, 0, len(order))
		panelByID = make(map[string]c1Panel, len(order))
		activeKey, _, _ = c1PanelMeta(s.c1Panel, locale)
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
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "右侧面板", "Tool Panel")).Children(func() {
		c.Key("wb-c1-header")
		headerOpts := threadpanel.PanelHeaderOptions{
			ReduceMotion:  reduced,
			CollapseKey:   "wb-c1-collapse",
			CollapseLabel: wbText(locale, "收起右侧面板", "Collapse tool panel"),
			OnCollapse: func() {
				s.setToolClosed(true)
			},
		}
		if hasSessionContext {
			headerOpts.OnSelect = func(id string) {
				if target, ok := panelByID[id]; ok {
					s.c1Panel = target
				}
			}
		}
		threadpanel.PanelHeader(c, activeKey, panelTabs, headerOpts)

		// Body below the 36-DIP header: completely empty when no session is bound.
		ui.Column(c.Key("wb-c1-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			if !hasSessionContext {
				ui.Box(c.Key("wb-c1-empty")).Fill()
				return
			}
			effectiveW := s.c1EffectiveWidth(totalW)
			s.renderC1Body(c, locale, effectiveW, reduced)
		})
	})
}
