package workbench

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const (
	launchProjectActionNew = "__new_project__"
	launchWorktreeMain     = "__main__"
	launchWorktreeNew      = "__new_wt__"

	launchModeChat = "chat"
	launchModeCLI  = "cli"

	launchCLIKindAgent = "agent"
	launchCLIKindShell = "shell"

	launchNewWorktreeInputWidth float32 = 216
)

var launchAutoBranchSuffixes = []string{
	"amber-tide",
	"cobalt-moss",
	"quiet-ridge",
	"silver-pine",
	"cedar-spark",
	"mist-harbor",
	"slate-bloom",
	"frost-creek",
}

// ============================================================================
// TEMPORARY DEMO PLACEHOLDER — Simulated CLI terminal session state.
// Intentionally kept local to the showcase until a real native terminal surface
// interface is designed; exempt from public ui/* widget extraction for now.
// ============================================================================

type cliTerminalLineKind uint8

const (
	cliLineBanner cliTerminalLineKind = iota
	cliLineMeta
	cliLineCommand
	cliLineOutput
	cliLineReady
)

type cliTerminalLine struct {
	kind cliTerminalLineKind
	text string
}

// cliSessionState holds retained terminal lines, interactive command input,
// and scroll position for the temporary simulated CLI viewport.
type cliSessionState struct {
	toolID     string
	toolName   string
	toolCmd    string
	toolIcon   *ui.SVG
	modelLabel string
	node       string
	dir        string
	branch     string
	lines      []cliTerminalLine
	cmdInput   string
	scroll     ui.ScrollState
}

// === END TEMPORARY DEMO PLACEHOLDER (CLI terminal state) ====================

// newSessionState holds retained state for the fullscreen honeycomb New Session
// launch flow, including context pickers, inline new-worktree inputs, and the
// centered launch composer.
type newSessionState struct {
	open   bool
	active bool

	launch threadpanel.LaunchState

	projectID          string
	projectQuery       string
	nodeID             string
	worktreeTarget     string
	newWorktreeName    string
	newWorktreeAutoSeq int
	newWorktreeBase    string
	driftBaselineID    string
	launchMode         string
	cliKind            string
	cliMenuOpen        bool
	launchError        string

	selectCreatedProject bool
	launchedSessionID    string

	composer   composer.State
	exec       sessionExecutionState
	compLocale string
	compFiles  []string
	compItems  []composer.CompletionItem

	projOptsLocale string
	projOptsSig    string
	projOpts       []picker.SelectOption
}

func (ns *newSessionState) cachedCompletionItems(locale string, filePaths []string) []composer.CompletionItem {
	if ns.compLocale == locale && slices.Equal(ns.compFiles, filePaths) && ns.compItems != nil {
		return ns.compItems
	}
	ns.compLocale = locale
	ns.compFiles = slices.Clone(filePaths)
	ns.compItems = sessionCompletionItems(locale, filePaths)
	return ns.compItems
}

func (ns *newSessionState) isChatMode() bool {
	return ns.launchMode == "" || ns.launchMode == launchModeChat
}

func (ns *newSessionState) isPlainShellCLI() bool {
	return !ns.isChatMode() && ns.cliKind == launchCLIKindShell
}

func (ns *newSessionState) ensureModeDefaults() {
	if ns.launchMode == "" {
		ns.launchMode = launchModeChat
	}
	if ns.cliKind == "" {
		ns.cliKind = launchCLIKindAgent
	}
}

func (ns *newSessionState) bumpAutoWorktreeSuffix() {
	ns.newWorktreeAutoSeq++
}

func (ns *newSessionState) autoWorktreeBranch(proj projectRecord) string {
	prefix := normalizeProjectPrefix(proj.Prefix, proj.Name)
	idx := ns.newWorktreeAutoSeq % len(launchAutoBranchSuffixes)
	if idx < 0 {
		idx += len(launchAutoBranchSuffixes)
	}
	return prefix + "-" + launchAutoBranchSuffixes[idx]
}

func (ns *newSessionState) dismissTransient() {
	if ns == nil {
		return
	}
	ns.projectQuery = ""
	ns.cliMenuOpen = false
	ns.selectCreatedProject = false
}

func (ns *newSessionState) close() {
	if ns == nil {
		return
	}
	ns.dismissTransient()
	ns.launch.Close()
	ns.composer.Close()
	ns.open = false
	ns.active = false
	ns.launchedSessionID = ""
}

func (s *State) closeNewSession() {
	s.newSession.open = false
	s.newSession.active = false
	s.newSession.launchedSessionID = ""
	s.newSession.selectCreatedProject = false
	s.newSession.projectQuery = ""
	s.newSession.cliMenuOpen = false
	s.newSession.launchError = ""
	s.newSession.launch.Reset()
}

// openNewSession opens the honeycomb New Session canvas pre-filled with the
// target project, node, and worktree without inserting any premature empty
// session row into the sidebar.
func (s *State) openNewSession(locale, projectID, worktreeID string) {
	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	s.showArchived = false
	s.leaveProjectsManager()
	s.dismissB1Transient()
	s.nav.clearCollapsedAndAttention()

	ns := &s.newSession
	ns.launch.Reset()
	ns.open = true
	ns.active = false
	ns.launchedSessionID = ""
	ns.selectCreatedProject = false
	ns.projectQuery = ""
	ns.cliMenuOpen = false
	ns.launchError = ""
	ns.newWorktreeName = ""
	ns.newWorktreeBase = ""
	ns.driftBaselineID = ""
	ns.composer.ClearDraft()
	ns.exec.ensureSeeded()
	ns.ensureModeDefaults()

	resolvedProj := s.resolveInitialLaunchProject(projectID)
	if resolvedProj == nil {
		ns.projectID = ""
		ns.nodeID = defaultPreferredNodeID(s.nodes)
		ns.worktreeTarget = ""
		return
	}
	ns.projectID = resolvedProj.ID

	nodeID := ""
	wtIsMain := false
	wtMatched := false
	if worktreeID != "" && resolvedProj.Kind == projectKindGit {
		if nID, isMain, ok := s.lookupProjectWorktreeInfo(*resolvedProj, worktreeID); ok {
			nodeID = nID
			wtIsMain = isMain
			wtMatched = true
		}
	}
	if nodeID == "" {
		nodeID = resolvePreferredProjectNode(*resolvedProj, s.nodes)
	}
	ns.nodeID = nodeID

	if resolvedProj.Kind == projectKindFolder {
		ns.worktreeTarget = ""
	} else if projectNodeUnborn(*resolvedProj, nodeID) {
		ns.worktreeTarget = launchWorktreeMain
	} else if wtMatched && !wtIsMain {
		ns.worktreeTarget = worktreeID
	} else {
		ns.worktreeTarget = defaultLaunchWorktreeTarget(*resolvedProj, nodeID)
	}
	ns.bumpAutoWorktreeSuffix()
	s.syncLaunchBaselines(locale)
}

func (s *State) resolveInitialLaunchProject(explicitID string) *projectRecord {
	if explicitID != "" {
		if p, ok := findProjectRecord(s.projectRecords, explicitID); ok {
			return p
		}
		return nil
	}
	if activeProjID, _ := s.nav.targetProjectAndWorktree(); activeProjID != "" {
		if p, ok := findProjectRecord(s.projectRecords, activeProjID); ok {
			return p
		}
	}
	if len(s.projectRecords) > 0 {
		return &s.projectRecords[0]
	}
	return nil
}

func resolvePreferredProjectNode(proj projectRecord, nodes []nodeHostInfo) string {
	ready, onDemand := proj.availableNodes(nodes)
	if proj.Scope == projectScopeSingleNode {
		if len(ready) > 0 {
			return ready[0].ID
		}
		if proj.PinnedNodeID != "" {
			return proj.PinnedNodeID
		}
	}
	if primary, ok := proj.primaryBinding(); ok && primary.NodeID != "" {
		for _, n := range ready {
			if n.ID == primary.NodeID {
				return n.ID
			}
		}
	}
	if len(ready) > 0 {
		return ready[0].ID
	}
	if len(onDemand) > 0 {
		return onDemand[0].ID
	}
	return defaultPreferredNodeID(nodes)
}

func (s *State) lookupProjectWorktreeInfo(proj projectRecord, worktreeID string) (nodeID string, isMain bool, ok bool) {
	for _, b := range proj.Nodes {
		for _, wt := range b.Worktrees {
			if wt.ID == worktreeID {
				return b.NodeID, wt.IsMain, true
			}
		}
	}
	if navProj := s.nav.findProjectByID(proj.ID); navProj != nil {
		for _, wt := range navProj.Worktrees {
			if wt.ID == worktreeID {
				return wt.Node, wt.Primary, true
			}
		}
	}
	return "", false, false
}

func (s *State) selectNewSessionProject(rec projectRecord) {
	s.selectNewSessionProjectForLocale(rec, s.projectLocale)
}

func (s *State) selectNewSessionProjectForLocale(rec projectRecord, locale string) {
	ns := &s.newSession
	ns.projectID = rec.ID
	ns.nodeID = reconcileNodeForProject(rec, ns.nodeID, s.nodes)
	ns.worktreeTarget = defaultLaunchWorktreeTarget(rec, ns.nodeID)
	ns.newWorktreeName = ""
	ns.launchError = ""
	ns.bumpAutoWorktreeSuffix()
	ns.newWorktreeBase = ""
	ns.driftBaselineID = ""
	s.syncLaunchBaselines(locale)
}

func (s *State) reconcileNewSessionAfterProjectRemoved() {
	if len(s.projectRecords) == 0 {
		s.newSession.projectID = ""
		s.newSession.nodeID = defaultPreferredNodeID(s.nodes)
		s.newSession.worktreeTarget = ""
		s.newSession.newWorktreeName = ""
		s.newSession.newWorktreeBase = ""
		s.newSession.driftBaselineID = ""
		s.newSession.launchError = ""
		return
	}
	s.selectNewSessionProject(s.projectRecords[0])
}

func reconcileNodeForProject(proj projectRecord, currentNodeID string, nodes []nodeHostInfo) string {
	ready, onDemand := proj.availableNodes(nodes)
	if proj.Scope == projectScopeSingleNode {
		if len(ready) > 0 {
			return ready[0].ID
		}
		if proj.PinnedNodeID != "" {
			return proj.PinnedNodeID
		}
		if primary, ok := proj.primaryBinding(); ok {
			return primary.NodeID
		}
		return ""
	}
	if currentNodeID != "" {
		for _, n := range ready {
			if n.ID == currentNodeID {
				return currentNodeID
			}
		}
		for _, n := range onDemand {
			if n.ID == currentNodeID {
				return currentNodeID
			}
		}
	}
	return resolvePreferredProjectNode(proj, nodes)
}

func (s *State) syncLaunchBaselines(locale string) {
	ns := &s.newSession
	proj, ok := findProjectRecord(s.projectRecords, ns.projectID)
	if !ok || proj.Kind != projectKindGit {
		ns.driftBaselineID = ""
		ns.newWorktreeBase = ""
		return
	}
	hasDrift, sources := proj.versionDriftSummary(ns.nodeID, locale)
	s.syncLaunchBaselinesWithDrift(*proj, locale, hasDrift, sources)
}

func (s *State) syncLaunchBaselinesWithDrift(proj projectRecord, locale string, hasDrift bool, sources []projectBaselineOption) []picker.SelectOption {
	ns := &s.newSession
	if proj.Kind != projectKindGit {
		ns.driftBaselineID = ""
		ns.newWorktreeBase = ""
		return nil
	}
	if hasDrift && len(sources) > 0 {
		validDrift := false
		recommended := sources[0].ID
		for _, src := range sources {
			if src.Recommended {
				recommended = src.ID
			}
			if src.ID == ns.driftBaselineID {
				validDrift = true
			}
		}
		if !validDrift {
			ns.driftBaselineID = recommended
		}
	} else {
		ns.driftBaselineID = ""
	}

	wtOpts := s.newWorktreeBaselineOptionsWithDrift(proj, locale, hasDrift, sources)
	validWTBase := false
	for _, opt := range wtOpts {
		if opt.ID == ns.newWorktreeBase {
			validWTBase = true
			break
		}
	}
	if !validWTBase && len(wtOpts) > 0 {
		if ns.driftBaselineID != "" {
			for _, opt := range wtOpts {
				if opt.ID == ns.driftBaselineID {
					ns.newWorktreeBase = opt.ID
					validWTBase = true
					break
				}
			}
		}
		if !validWTBase {
			ns.newWorktreeBase = wtOpts[0].ID
		}
	}
	return wtOpts
}

func (s *State) onLaunchProjectChanged(locale string) {
	proj, ok := findProjectRecord(s.projectRecords, s.newSession.projectID)
	if !ok {
		return
	}
	s.selectNewSessionProjectForLocale(*proj, locale)
}

func (s *State) onLaunchNodeChanged(locale string) {
	ns := &s.newSession
	proj, ok := findProjectRecord(s.projectRecords, ns.projectID)
	if !ok {
		return
	}
	ns.worktreeTarget = defaultLaunchWorktreeTarget(*proj, ns.nodeID)
	ns.newWorktreeName = ""
	ns.launchError = ""
	ns.newWorktreeBase = ""
	ns.driftBaselineID = ""
	s.syncLaunchBaselines(locale)
}

func (s *State) onLaunchWorktreeChanged(locale string) {
	ns := &s.newSession
	ns.launchError = ""
	proj, ok := findProjectRecord(s.projectRecords, ns.projectID)
	if !ok || proj.Kind != projectKindGit {
		return
	}
	if projectNodeUnborn(*proj, ns.nodeID) {
		ns.worktreeTarget = launchWorktreeMain
		ns.newWorktreeName = ""
		return
	}
	if ns.worktreeTarget == launchWorktreeNew {
		s.syncLaunchBaselines(locale)
	}
}

func projectDefaultBranchOnNode(proj projectRecord, nodeID string) string {
	if b, ok := proj.bindingForNode(nodeID); ok && strings.TrimSpace(b.DefaultBranch) != "" {
		return b.DefaultBranch
	}
	if b, ok := proj.primaryBinding(); ok && strings.TrimSpace(b.DefaultBranch) != "" {
		return b.DefaultBranch
	}
	return proj.defaultBranchName()
}

func projectNodeMaterialized(proj projectRecord, nodeID string) bool {
	b, ok := proj.bindingForNode(nodeID)
	return ok && b.Materialized && strings.TrimSpace(b.Path) != ""
}

func projectNodeUnborn(proj projectRecord, nodeID string) bool {
	if proj.Kind != projectKindGit {
		return false
	}
	b, ok := proj.bindingForNode(nodeID)
	return ok && b.Unborn
}

func defaultLaunchWorktreeTarget(proj projectRecord, nodeID string) string {
	if proj.Kind != projectKindGit {
		return ""
	}
	if projectNodeUnborn(proj, nodeID) {
		return launchWorktreeMain
	}
	if proj.Scope == projectScopeGlobal && !projectNodeMaterialized(proj, nodeID) {
		return launchWorktreeNew
	}
	return launchWorktreeMain
}

func (s *State) existingNonMainWorktrees(proj projectRecord, nodeID string) []projectWorktreeEntry {
	var out []projectWorktreeEntry
	seen := make(map[string]bool)
	if b, ok := proj.bindingForNode(nodeID); ok {
		for _, wt := range b.Worktrees {
			if wt.IsMain || wt.ID == "" {
				continue
			}
			if !seen[wt.ID] {
				seen[wt.ID] = true
				out = append(out, wt)
			}
		}
	}
	if navProj := s.nav.findProjectByID(proj.ID); navProj != nil {
		for _, wt := range navProj.Worktrees {
			if wt.Primary || wt.Node != nodeID || wt.ID == "" || seen[wt.ID] {
				continue
			}
			seen[wt.ID] = true
			out = append(out, projectWorktreeEntry{
				ID:     wt.ID,
				Name:   wt.Branch,
				Branch: wt.Branch,
			})
		}
	}
	return out
}

func (s *State) newWorktreeBaselineOptions(proj projectRecord, locale string) []picker.SelectOption {
	hasDrift, sources := proj.versionDriftSummary(s.newSession.nodeID, locale)
	return s.newWorktreeBaselineOptionsWithDrift(proj, locale, hasDrift, sources)
}

func (s *State) newWorktreeBaselineOptionsWithDrift(proj projectRecord, locale string, hasDrift bool, sources []projectBaselineOption) []picker.SelectOption {
	defaultBranch := projectDefaultBranchOnNode(proj, s.newSession.nodeID)
	originLabel := "origin/" + defaultBranch
	if hasDrift && len(sources) > 0 {
		opts := make([]picker.SelectOption, 0, len(sources))
		for _, src := range sources {
			if src.IsRemote {
				opts = append(opts, picker.SelectOption{
					ID:    src.ID,
					Label: originLabel,
					Meta:  wbText(locale, "远端基准", "Remote"),
					Icon:  icons.Globe(),
				})
				continue
			}
			opts = append(opts, picker.SelectOption{
				ID:    src.ID,
				Label: src.Label,
				Meta:  src.Detail,
				Icon:  nodeHostIcon(src.NodeID),
			})
		}
		return opts
	}
	if strings.TrimSpace(proj.RemoteURL) == "" {
		return []picker.SelectOption{
			{
				ID:    "local:" + defaultBranch,
				Label: wbText(locale, "本地 "+defaultBranch, "Local "+defaultBranch),
				Icon:  icons.GitBranch(),
			},
		}
	}
	if !projectNodeMaterialized(proj, s.newSession.nodeID) {
		return []picker.SelectOption{
			{
				ID:    "remote",
				Label: originLabel,
				Meta:  wbText(locale, "远端", "Remote"),
				Icon:  icons.Globe(),
			},
		}
	}
	return []picker.SelectOption{
		{
			ID:    "remote",
			Label: originLabel,
			Meta:  wbText(locale, "远端", "Remote"),
			Icon:  icons.Globe(),
		},
		{
			ID:    "local:" + defaultBranch,
			Label: wbText(locale, "本地 "+defaultBranch, "Local "+defaultBranch),
			Icon:  icons.GitBranch(),
		},
	}
}

func (s *State) renderNewSessionView(c *ui.Context, locale string, canvasBg ui.Color, reduced bool) {
	ns := &s.newSession
	ns.ensureModeDefaults()
	ns.exec.ensureSeeded()

	mode := threadpanel.LaunchModeChat
	if !ns.isChatMode() {
		mode = threadpanel.LaunchModeCLI
	}

	proj, hasProj := findProjectRecord(s.projectRecords, ns.projectID)
	if !hasProj && ns.projectID == "" && len(s.projectRecords) > 0 {
		s.selectNewSessionProjectForLocale(s.projectRecords[0], locale)
		proj, hasProj = findProjectRecord(s.projectRecords, ns.projectID)
	}
	var hasDrift bool
	var driftSources []projectBaselineOption
	var wtBaseOpts []picker.SelectOption
	if hasProj && proj.Kind == projectKindGit {
		if projectNodeUnborn(*proj, ns.nodeID) {
			ns.worktreeTarget = launchWorktreeMain
		}
		hasDrift, driftSources = proj.versionDriftSummary(ns.nodeID, locale)
		wtBaseOpts = s.syncLaunchBaselinesWithDrift(*proj, locale, hasDrift, driftSources)
	}

	var noticeFn func(*ui.Context)
	if hasProj {
		noticeFn = s.buildLaunchNoticeSlotWithDrift(*proj, locale, reduced, hasDrift, driftSources)
	} else if ns.launchError != "" {
		errText := ns.launchError
		noticeFn = func(c *ui.Context) {
			c.Key("wb-launch-error-banner")
			surface.Banner(c, surface.BannerOptions{
				Tone:    surface.BannerDanger,
				Icon:    icons.TriangleAlert(),
				Message: errText,
			})
		}
	}

	ui.Column(c.Key("wb-new-session-root")).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).
		Label(wbText(locale, "新建会话", "New session")).Children(func() {
		c.Key("wb-launch-canvas")
		threadpanel.LaunchCanvas(c, &ns.launch, threadpanel.LaunchCanvasOptions{
			Label:        wbText(locale, "新建会话画布", "New session launch canvas"),
			Active:       ns.active,
			Mode:         mode,
			ExitStyle:    backdrop.HexagonExitZoomFade,
			MaxWidth:     threadpanel.LaunchCanvasDefaultMaxWidth,
			ReduceMotion: reduced,
			Header: func(c *ui.Context) {
				s.renderLaunchHeaderBar(c, locale, reduced)
			},
			Composer: func(c *ui.Context) {
				s.renderLaunchComposer(c, locale, reduced)
			},
			Notice: func(c *ui.Context) {
				s.renderLaunchContextBar(c, proj, hasProj, wtBaseOpts, locale, reduced)
			},
			Footer: noticeFn,
			SessionView: func(c *ui.Context) {
				s.renderB1WorkspaceTabs(c, locale, canvasBg, reduced)
			},
			OnTransitionEnd: func() {
				s.finishNewSessionTransition()
			},
		})
	})
}

func (s *State) renderLaunchHeaderBar(c *ui.Context, locale string, reduced bool) {
	ui.Row(c.Key("wb-launch-header-bar")).FillWidth().MinWidth(0).Height(shellHeaderHeight).Shrink(0).
		AlignItems(ui.Center).Padding(0, theme.SpaceControl).Gap(theme.SpaceTight).Children(func() {
		ui.Box(c).Grow(1).MinWidth(0)

		closeLabel := wbText(locale, "关闭", "Close")
		c.Key("wb-launch-close")
		button.IconButton(c, closeLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Tooltip(wbText(locale, "关闭新建会话", "Close new session")).OnClick(func() {
			s.closeNewSession()
		})

		s.renderExpandToolButton(c, locale, reduced)
	})
}

func (s *State) launchProjectSelectOptions(locale string) []picker.SelectOption {
	ns := &s.newSession
	var sig strings.Builder
	for _, p := range s.projectRecords {
		sig.WriteString(p.ID)
		sig.WriteByte(0)
		sig.WriteString(p.Name)
		sig.WriteByte(0)
		sig.WriteString(p.Prefix)
		sig.WriteByte(0)
		sig.WriteString(string(p.Kind))
		sig.WriteByte(1)
	}
	keySig := sig.String()
	if ns.projOptsLocale == locale && ns.projOptsSig == keySig && ns.projOpts != nil {
		return ns.projOpts
	}
	projOpts := make([]picker.SelectOption, 0, len(s.projectRecords)+1)
	grpProjects := wbText(locale, "项目", "Projects")
	for _, p := range s.projectRecords {
		icon := icons.Folder()
		if p.Kind == projectKindGit {
			icon = icons.GitBranch()
		}
		projOpts = append(projOpts, picker.SelectOption{
			ID:    p.ID,
			Label: p.Name,
			Group: grpProjects,
			Meta:  p.Prefix,
			Icon:  icon,
		})
	}
	projOpts = append(projOpts, picker.SelectOption{
		ID:    launchProjectActionNew,
		Label: wbText(locale, "+ 新增项目", "+ New project"),
		Group: wbText(locale, "操作", "Actions"),
		Icon:  icons.Plus(),
	})
	ns.projOptsLocale = locale
	ns.projOptsSig = keySig
	ns.projOpts = projOpts
	return projOpts
}

func (s *State) renderLaunchContextBar(c *ui.Context, proj *projectRecord, hasProj bool, baseOpts []picker.SelectOption, locale string, reduced bool) {
	ns := &s.newSession
	tok := theme.TokensOf(c)

	ui.Column(c.Key("wb-launch-ctx-col")).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
		ui.Row(c.Key("wb-launch-ctx-row")).FillWidth().MinWidth(0).
			AlignItems(ui.Center).Gap(theme.SpaceTight).Wrap().Children(func() {
			// Left group: Where (Project, Node, Worktree)
			ui.Row(c.Key("wb-launch-ctx-where")).MinWidth(0).
				AlignItems(ui.Center).Gap(theme.SpaceTight).Wrap().Children(func() {
				// 1. Project selector with popup search + "+ New project" action.
				projOpts := s.launchProjectSelectOptions(locale)
				prevProjectID := ns.projectID
				c.Key("wb-launch-project")
				picker.Select(c, &ns.projectID, projOpts, picker.SelectOptions{
					Variant:           picker.SelectMinimal,
					PopupSearch:       true,
					Query:             &ns.projectQuery,
					PopupWidth:        260,
					Label:             wbText(locale, "项目", "Project"),
					Placeholder:       wbText(locale, "选择项目", "Select project"),
					SearchPlaceholder: wbText(locale, "搜索项目…", "Search projects…"),
					OnChange: func() {
						if ns.projectID == launchProjectActionNew {
							ns.projectID = prevProjectID
							ns.selectCreatedProject = true
							s.openNewProjectDialog(locale)
							return
						}
						s.onLaunchProjectChanged(locale)
					},
				})

				// 2. Node selector (locked chip for single-node; grouped selector for global).
				if hasProj {
					if proj.Scope == projectScopeSingleNode {
						lockedNode := ns.nodeID
						if lockedNode == "" {
							lockedNode = proj.PinnedNodeID
						}
						lockedLabel := lockedNode + " · " + wbText(locale, "单节点", "Single-node")
						lockedTip := wbText(locale, "该项目绑定到单节点，不可跨节点切换", "Bound strictly to this single node")
						c.Key("wb-launch-node-locked")
						tag.Tag(c, lockedLabel, tag.Options{
							Tone:         tag.TagNeutral,
							Variant:      tag.TagSubtle,
							Icon:         nodeHostIcon(lockedNode),
							ReduceMotion: reduced,
						}).Tooltip(lockedTip)
					} else {
						ready, onDemand := proj.availableNodes(s.nodes)
						nodeOpts := make([]picker.SelectOption, 0, len(ready)+len(onDemand))
						grpReady := wbText(locale, "已就绪节点", "Ready nodes")
						for _, n := range ready {
							meta := ""
							if b, ok := proj.bindingForNode(n.ID); ok {
								meta = formatNodeDelta(b.AheadOfRemote, b.BehindRemote)
							}
							nodeOpts = append(nodeOpts, picker.SelectOption{
								ID:    n.ID,
								Label: n.ID,
								Group: grpReady,
								Meta:  meta,
								Icon:  nodeHostIcon(n.ID),
							})
						}
						grpOnDemand := wbText(locale, "其他在线节点 · 首次自动拉取", "Other online nodes · Auto-clone")
						for _, n := range onDemand {
							nodeOpts = append(nodeOpts, picker.SelectOption{
								ID:    n.ID,
								Label: n.ID,
								Group: grpOnDemand,
								Meta:  joinNodeWorkspacePath(n.DefaultRoot, proj.effectiveSlug()),
								Icon:  nodeHostIcon(n.ID),
							})
						}
						c.Key("wb-launch-node")
						picker.Select(c, &ns.nodeID, nodeOpts, picker.SelectOptions{
							Variant:     picker.SelectMinimal,
							PopupWidth:  280,
							Label:       wbText(locale, "服务器", "Node"),
							Placeholder: wbText(locale, "选择节点", "Select node"),
							OnChange: func() {
								s.onLaunchNodeChanged(locale)
							},
						})
					}
				}

				// 3. Worktree selector (completely hidden for plain folder projects; disabled for unborn repos).
				if hasProj && proj.Kind == projectKindGit {
					unborn := projectNodeUnborn(*proj, ns.nodeID)
					defaultBranch := projectDefaultBranchOnNode(*proj, ns.nodeID)
					mainMeta := ""
					if proj.Scope == projectScopeGlobal && !projectNodeMaterialized(*proj, ns.nodeID) {
						mainMeta = wbText(locale, "首次自动拉取", "Auto-clone")
					}
					grpExisting := wbText(locale, "当前目录与已有 Worktree", "Current & existing Worktrees")
					existingWTs := s.existingNonMainWorktrees(*proj, ns.nodeID)
					wtOpts := make([]picker.SelectOption, 0, len(existingWTs)+2)
					wtOpts = append(wtOpts, picker.SelectOption{
						ID:    launchWorktreeMain,
						Label: wbText(locale, "主目录 · "+defaultBranch, "Main directory · "+defaultBranch),
						Group: grpExisting,
						Meta:  mainMeta,
						Icon:  icons.FolderGit2(),
					})
					for _, wt := range existingWTs {
						branchLabel := wt.Branch
						if branchLabel == "" {
							branchLabel = wt.Name
						}
						wtOpts = append(wtOpts, picker.SelectOption{
							ID:    wt.ID,
							Label: branchLabel,
							Group: grpExisting,
							Icon:  icons.GitBranch(),
						})
					}
					wtOpts = append(wtOpts, picker.SelectOption{
						ID:    launchWorktreeNew,
						Label: wbText(locale, "+ 从分支新建 Worktree…", "+ New Worktree from branch…"),
						Group: wbText(locale, "新建 Worktree", "New Worktree"),
						Icon:  icons.GitBranchPlus(),
					})
					c.Key("wb-launch-worktree")
					picker.Select(c, &ns.worktreeTarget, wtOpts, picker.SelectOptions{
						Variant:     picker.SelectMinimal,
						PopupWidth:  280,
						Label:       "Worktree",
						Placeholder: "Worktree",
						Disabled:    unborn,
						OnChange: func() {
							s.onLaunchWorktreeChanged(locale)
						},
					})
				}
			})

			ui.Box(c).Grow(1).MinWidth(theme.SpaceTight)

			// Right group: unified [Chat | CLI ▾] segmented toggle with fixed-width integrated mode menu.
			ui.Row(c.Key("wb-launch-ctx-how")).MinWidth(0).Shrink(0).
				AlignItems(ui.Center).Children(func() {
				cliSegmentLabel := "CLI"
				if ns.cliKind == launchCLIKindShell {
					cliSegmentLabel = "Shell"
				}
				cliMenuLabel := wbText(locale, "CLI 运行模式", "CLI mode")
				c.Key("wb-launch-mode")
				segmented.Segmented(c, &ns.launchMode, []segmented.SegmentOption{
					{ID: launchModeChat, Label: wbText(locale, "对话", "Chat"), Width: 60},
					{
						ID:        launchModeCLI,
						Label:     cliSegmentLabel,
						Width:     60,
						MenuOpen:  &ns.cliMenuOpen,
						MenuLabel: cliMenuLabel,
						RenderMenu: func(parts ui.MenuParts) {
							isAgent := ns.cliKind == launchCLIKindAgent
							isShell := ns.cliKind == launchCLIKindShell
							menu.BuildPopup(c, parts, []menu.MenuGroup{
								{
									ID: "cli-mode",
									Items: []menu.Entry{
										{ID: launchCLIKindAgent, Label: "CLI", Icon: icons.Terminal(), Selected: &isAgent},
										{ID: launchCLIKindShell, Label: "Shell", Icon: icons.Terminal(), Selected: &isShell},
									},
								},
							}, menu.Options{
								Label:     cliMenuLabel,
								Placement: menu.MenuBelowEnd,
								Width:     132,
								OnAction: func(id string) {
									ns.launchMode = launchModeCLI
									ns.cliKind = id
									ns.cliMenuOpen = false
								},
							}, true)
						},
					},
				}, segmented.Options{
					Label:        wbText(locale, "启动方式", "Launch mode"),
					Size:         button.Compact,
					ReduceMotion: reduced,
				})
			})
		})

		// Inline new-worktree bar when "+ New Worktree from branch..." is active on a non-unborn Git repo.
		if hasProj && proj.Kind == projectKindGit && !projectNodeUnborn(*proj, ns.nodeID) && ns.worktreeTarget == launchWorktreeNew {
			prefix := normalizeProjectPrefix(proj.Prefix, proj.Name)
			autoBranch := s.uniqueAutoWorktreeBranch(*proj, ns.nodeID)
			ui.Row(c.Key("wb-launch-new-wt-bar")).FillWidth().MinWidth(0).
				AlignItems(ui.Center).Gap(theme.SpaceTight).Wrap().
				Padding(theme.SpaceTight, theme.SpaceControl).
				Radius(tok.Radius.Control).Background(tok.Surface.Raised).
				Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
				ui.Icon(c, icons.GitBranchPlus()).Size(theme.IconSmall, theme.IconSmall).
					TextColor(tok.Text.Secondary).Shrink(0).AccessHidden(true)
				tok.Typography.Apply(ui.Text(c, wbText(locale, "新建分支", "New branch")), theme.TextCaption).
					TextColor(tok.Text.Secondary).SingleLine().Shrink(0)

				ui.Box(c).Width(launchNewWorktreeInputWidth).MinWidth(160).Children(func() {
					c.Key("wb-launch-new-wt-name")
					input.AutoValue(c, &ns.newWorktreeName, input.AutoValueOptions{
						Label:        wbText(locale, "分支名", "Branch name"),
						AutoValue:    autoBranch,
						BadgeLabel:   wbText(locale, "随机", "Auto"),
						SeedText:     prefix + "-",
						Placeholder:  autoBranch,
						ResetLabel:   wbText(locale, "恢复随机分支名", "Reset to auto branch"),
						Size:         button.Compact,
						Monospace:    true,
						ReduceMotion: reduced,
						OnChange: func(string) {
							ns.launchError = ""
						},
					})
				})

				tok.Typography.Apply(ui.Text(c, wbText(locale, "基准", "Base")), theme.TextCaption).
					TextColor(tok.Text.Muted).SingleLine().Shrink(0)
				c.Key("wb-launch-new-wt-base")
				picker.Select(c, &ns.newWorktreeBase, baseOpts, picker.SelectOptions{
					Variant:    picker.SelectMinimal,
					PopupWidth: 260,
					Label:      wbText(locale, "Worktree 基准", "Worktree baseline"),
				})

				ui.Box(c).Grow(1).MinWidth(0)

				cancelLabel := wbText(locale, "取消新建 Worktree", "Cancel new Worktree")
				c.Key("wb-launch-new-wt-cancel")
				button.IconButton(c, cancelLabel, icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(cancelLabel).OnClick(func() {
					ns.worktreeTarget = launchWorktreeMain
				})
			})
		}
	})
}

func (s *State) renderLaunchComposer(c *ui.Context, locale string, reduced bool) {
	ns := &s.newSession
	opts := composer.Options{
		Label:              wbText(locale, "新会话输入框", "New session prompt"),
		SubmitShortcut:     composer.SubmitEnter,
		SendModeVisibility: composer.SendModeHidden,
		MinLines:           2,
		MaxLines:           6,
		DisableExpand:      true,
		ReduceMotion:       reduced,
		OnSubmit: func(ev composer.SubmitEvent) {
			s.commitNewSessionLaunch(c, locale, ev)
		},
	}

	applyExecution := func() {
		execOpts := ns.exec.options(locale)
		quotaProvider := ns.exec.activeModel().ProviderID
		if quotaProvider == "" {
			quotaProvider = ns.exec.provider
		}
		usageRem, usageKnown := s.providerRemaining(quotaProvider)
		opts.Toolbar.Execution = execOpts
		opts.UsageBorder = composer.UsageBorderOptions{
			Enabled:   usageKnown,
			Remaining: usageRem,
			Unknown:   !usageKnown,
		}
	}

	switch {
	case ns.isChatMode():
		s.c1.init()
		opts.AllowEmptySubmit = false
		opts.Placeholder = wbText(locale, "输入首条消息，或按 @ 引用文件、/ 调用命令…", "Type your first message, or use @ for files and / for commands…")
		opts.Dock = composer.DockOptions{
			ShowReferences: true,
		}
		opts.Attachments = composer.AttachmentOptions{
			Enabled:       true,
			InlineAnchors: true,
		}
		opts.Completion = composer.CompletionOptions{
			Items:      ns.cachedCompletionItems(locale, s.c1.filePaths()),
			Categories: sessionCompletionCategories(locale),
			OnCommand: func(item composer.CompletionItem, _ string) {
				if item.ID == "cmd-plan" {
					ns.composer.PlanMode = !ns.composer.PlanMode
				}
			},
		}
		opts.Toolbar.Actions = sessionToolbarActions(locale)
		applyExecution()
	case ns.isPlainShellCLI():
		opts.AllowEmptySubmit = true
		opts.Placeholder = wbText(locale, "输入首条终端命令，或直接按 Enter 进入 Shell…", "Enter an initial shell command, or press Enter to open shell…")
	default:
		opts.AllowEmptySubmit = true
		opts.Placeholder = wbText(locale, "输入首条指令，或直接按 Enter 启动 CLI…", "Enter an initial command, or press Enter to launch CLI…")
		applyExecution()
	}

	c.Key("wb-launch-composer")
	composer.Composer(c, &ns.composer, opts)
}

func (s *State) providerRemaining(providerID string) (float64, bool) {
	if providerID == "" {
		return 0, false
	}
	for _, pool := range s.quotaPools {
		if pool.ID == providerID {
			return pool.Primary, true
		}
	}
	return 0, false
}

func (s *State) buildLaunchNoticeSlotWithDrift(proj projectRecord, locale string, reduced bool, hasDrift bool, sources []projectBaselineOption) func(*ui.Context) {
	ns := &s.newSession
	if ns.launchError != "" {
		errText := ns.launchError
		return func(c *ui.Context) {
			c.Key("wb-launch-error-banner")
			surface.Banner(c, surface.BannerOptions{
				Tone:    surface.BannerDanger,
				Icon:    icons.TriangleAlert(),
				Message: errText,
			})
		}
	}
	if projectNodeUnborn(proj, ns.nodeID) {
		caption := wbText(locale,
			"仓库尚无提交，首次提交后可建 Worktree",
			"No commits yet; make an initial commit to use Worktrees")
		return func(c *ui.Context) {
			c.Key("wb-launch-unborn-note")
			surface.Banner(c, surface.BannerOptions{
				Tone:       surface.BannerNeutral,
				Icon:       icons.Info(),
				Message:    caption,
				Borderless: true,
			})
		}
	}

	targetMat := projectNodeMaterialized(proj, ns.nodeID)

	// Case 1: Cross-node version drift on a Global Git project.
	if proj.Kind == projectKindGit && proj.Scope == projectScopeGlobal && hasDrift {
		summary := formatProjectDriftBannerText(proj, locale)
		aheadNodes := proj.otherOnlineAheadNodes(ns.nodeID, s.nodes)
		showBaselinePicker := len(sources) > 1
		autoCloneSuffix := ""
		if !targetMat {
			if host, ok := findNodeHost(s.nodes, ns.nodeID); ok {
				destPath := joinNodeWorkspacePath(host.DefaultRoot, proj.effectiveSlug())
				autoCloneSuffix = wbText(locale,
					fmt.Sprintf(" · 首次自动拉取至 %s", destPath),
					fmt.Sprintf(" · auto-clones to %s", destPath))
			}
		}
		capturedSources := sources
		capturedAhead := aheadNodes
		return func(c *ui.Context) {
			c.Key("wb-launch-drift-banner")
			surface.Banner(c, surface.BannerOptions{
				Tone:    surface.BannerWarning,
				Message: summary + autoCloneSuffix,
				Actions: func() {
					for _, ahead := range capturedAhead {
						targetID := ahead.NodeID
						c.Key("wb-launch-drift-switch-" + targetID)
						button.Button(c, wbText(locale, "切换到 "+targetID, "Switch to "+targetID), button.Options{
							Icon: nodeHostIcon(targetID),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Compact,
								ReduceMotion: reduced,
							},
						}).OnClick(func() {
							ns.nodeID = targetID
							s.onLaunchNodeChanged(locale)
						})
					}
					if showBaselinePicker {
						baseOpts := make([]picker.SelectOption, 0, len(capturedSources))
						for _, src := range capturedSources {
							ic := icons.Globe()
							if !src.IsRemote {
								ic = nodeHostIcon(src.NodeID)
							}
							baseOpts = append(baseOpts, picker.SelectOption{
								ID:    src.ID,
								Label: src.Label,
								Meta:  src.Detail,
								Icon:  ic,
							})
						}
						c.Key("wb-launch-drift-baseline")
						picker.Select(c, &ns.driftBaselineID, baseOpts, picker.SelectOptions{
							Variant:    picker.SelectMinimal,
							Placement:  picker.SelectBelowEnd,
							PopupWidth: 260,
							Label:      wbText(locale, "拉取基准", "Launch baseline"),
							OnChange: func() {
								ns.newWorktreeBase = ns.driftBaselineID
							},
						})
					}
				},
			})
		}
	}

	// Case 2: Synced Global project on an unmaterialized online node -> quiet single-line caption only.
	if proj.Scope == projectScopeGlobal && !targetMat && ns.nodeID != "" {
		destPath := "~/workspaces/" + proj.effectiveSlug()
		if host, ok := findNodeHost(s.nodes, ns.nodeID); ok {
			destPath = joinNodeWorkspacePath(host.DefaultRoot, proj.effectiveSlug())
		}
		caption := wbText(locale,
			fmt.Sprintf("首次在 %s 启动时将自动拉取至 %s", ns.nodeID, destPath),
			fmt.Sprintf("First launch on %s will auto-clone to %s", ns.nodeID, destPath))
		return func(c *ui.Context) {
			c.Key("wb-launch-autoclone-note")
			surface.Banner(c, surface.BannerOptions{
				Tone:       surface.BannerNeutral,
				Icon:       icons.Globe(),
				Message:    caption,
				Borderless: true,
			})
		}
	}

	// Case 3: Synced materialized node or plain folder -> zero visual noise.
	return nil
}

func (s *State) finishNewSessionTransition() {
	ns := &s.newSession
	ns.open = false
	ns.active = false
	ns.cliMenuOpen = false
	ns.launchedSessionID = ""
}

func (s *State) commitNewSessionLaunch(c *ui.Context, locale string, ev composer.SubmitEvent) {
	ns := &s.newSession
	ns.cliMenuOpen = false
	ns.launchError = ""
	proj, hasProj := findProjectRecord(s.projectRecords, ns.projectID)
	if !hasProj && ns.projectID == "" && len(s.projectRecords) > 0 {
		proj = &s.projectRecords[0]
		hasProj = true
		ns.projectID = proj.ID
	}
	if !hasProj {
		ns.launchError = wbText(locale, "目标项目已不存在，请重新选择项目", "Target project no longer exists; select another project")
		return
	}

	nodeID := ns.nodeID
	if nodeID == "" {
		nodeID = resolvePreferredProjectNode(*proj, s.nodes)
		ns.nodeID = nodeID
	}

	// 1. Validate new-worktree branch & path uniqueness before mutating disk/bindings.
	if proj.Kind == projectKindGit && !projectNodeUnborn(*proj, nodeID) && ns.worktreeTarget == launchWorktreeNew {
		if _, _, errMsg := s.resolveLaunchNewWorktreeNameAndPath(*proj, nodeID, locale); errMsg != "" {
			ns.launchError = errMsg
			return
		}
	}

	// 2. Materialize Global project on target node if unmaterialized.
	if proj.Scope == projectScopeGlobal && !projectNodeMaterialized(*proj, nodeID) && nodeID != "" {
		destPath := "~/workspaces/" + proj.effectiveSlug()
		if host, ok := findNodeHost(s.nodes, nodeID); ok {
			destPath = joinNodeWorkspacePath(host.DefaultRoot, proj.effectiveSlug())
		}
		fs := s.projectMgr.ensureFS()
		insp := fs.inspectDirOnNode(nodeID, destPath)
		reuseExisting := false
		if insp.isGit() {
			wantCanon, _, okWant := parseCanonicalGitRemote(strings.TrimSpace(proj.RemoteURL))
			gotCanon, _, okGot := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL))
			if okWant && okGot && wantCanon == gotCanon {
				reuseExisting = true
				destPath = insp.effectivePath()
			}
		}
		if !reuseExisting && strings.TrimSpace(proj.RemoteURL) != "" {
			if err := fs.cloneRepoOnNode(nodeID, destPath, proj.RemoteURL, proj.defaultBranchName()); err != nil {
				ns.launchError = formatCloneFailureError(err, locale)
				return
			}
		}
		if !upsertProjectNodeBindingWithFS(&s.projectRecords, proj.ID, nodeID, destPath, s.nodes, fs) {
			ns.launchError = wbText(locale, "无法在目标节点绑定项目目录", "Could not bind project directory on target node")
			return
		}
		proj, _ = findProjectRecord(s.projectRecords, proj.ID)
	}

	// 3. Resolve target worktree, creating a new worktree or main node entry when needed.
	resolvedWTID := ""
	resolvedBranch := ""
	resolvedDir := ""
	resolvedBaseRef := ""
	if proj.Kind == projectKindGit {
		var wtErr string
		resolvedWTID, resolvedBranch, resolvedDir, resolvedBaseRef, wtErr = s.resolveOrCreateLaunchWorktree(*proj, nodeID, locale)
		if wtErr != "" {
			ns.launchError = wtErr
			return
		}
	} else if b, ok := proj.primaryBinding(); ok {
		resolvedDir = b.Path
	}

	// 3. Create the real WorkspaceSession in s.nav.
	s.nav.nextSeq++
	seq := s.nav.nextSeq
	sessID := fmt.Sprintf("wb-gen-s-%d", seq)

	if ns.isChatMode() {
		title := deriveLaunchSessionTitle(ev.Text, fmt.Sprintf("%s #%d", wbText(locale, "新会话", "New session"), seq))
		icon := ns.exec.activeModelIcon()
		if icon == nil {
			icon = brands.OpenAI()
		}
		sess := sidebar.WorkspaceSession{
			ID:           sessID,
			Title:        title,
			ProviderIcon: icon,
			Runtime:      status.RuntimeAgent,
			Status:       status.SessionStatusOptions{Tone: status.SessionRunning},
		}
		if !s.nav.insertLaunchedSession(proj.ID, resolvedWTID, sess, true) {
			return
		}
		s.nav.setSessionMeta(sessID, buildLaunchedSessionMeta(locale, ns.exec.activeModelShortLabel(), nodeID, resolvedBranch, resolvedBaseRef))

		bk := s.ensureSessionBucket(sess)
		bk.anchor.cliViewport = false
		bk.anchor.sessionView.exec = copySessionExecutionState(ns.exec)
		bk.anchor.sessionView.ensureReady(locale)
		bk.anchor.sessionView.transcript.appendSubmitEvent(ev)
		bk.anchor.sessionView.working.startTurn(c)
		if n := len(bk.anchor.sessionView.transcript.extraMsgs); n > 0 {
			last := bk.anchor.sessionView.transcript.extraMsgs[n-1]
			bk.anchor.sessionView.activeID = fmt.Sprintf("extra-user-%d", last.id)
		}

		ns.composer.ClearDraft()
		ns.launchedSessionID = sessID
		ns.active = true
		return
	}

	// CLI Mode launch.
	toolID, toolName, toolCmd, modelLabel, toolIcon := ns.resolveLaunchCLIMeta(locale)
	fallbackTitle := toolName
	if nodeID != "" {
		fallbackTitle = fmt.Sprintf("%s · %s", toolName, nodeID)
	}
	title := deriveLaunchSessionTitle(ev.Text, fallbackTitle)
	sess := sidebar.WorkspaceSession{
		ID:           sessID,
		Title:        title,
		ProviderIcon: toolIcon,
		Runtime:      status.RuntimeCLI,
		Status:       status.SessionStatusOptions{Tone: status.SessionRunning},
	}
	if !s.nav.insertLaunchedSession(proj.ID, resolvedWTID, sess, true) {
		return
	}
	programLabel := toolName
	if modelLabel != "" {
		programLabel = toolName + " · " + modelLabel
	}
	s.nav.setSessionMeta(sessID, buildLaunchedSessionMeta(locale, programLabel, nodeID, resolvedBranch, resolvedBaseRef))

	bk := s.ensureSessionBucket(sess)
	bk.anchor.cliViewport = true
	bk.anchor.cli = newCLISessionState(locale, toolID, toolName, toolCmd, toolIcon, modelLabel, nodeID, resolvedDir, resolvedBranch, strings.TrimSpace(ev.Text))

	ns.composer.ClearDraft()
	ns.launchedSessionID = sessID
	ns.active = true
}

func (s *State) launchWorktreePath(proj projectRecord, nodeID, slug string) string {
	projSlug := proj.effectiveSlug()
	nodePath := "~/workspaces/" + projSlug
	if host, ok := findNodeHost(s.nodes, nodeID); ok {
		nodePath = joinNodeWorkspacePath(host.DefaultRoot, projSlug)
	}
	if b, ok := proj.bindingForNode(nodeID); ok && strings.TrimSpace(b.Path) != "" {
		nodePath = b.Path
	}
	if hasWindowsDrivePrefix(nodePath) || strings.Contains(nodePath, `\`) || s.projectMgr.ensureFS().styleForNode(nodeID) == pathpicker.PathStyleWindows {
		return `~\worktrees\` + projSlug + `\` + slug
	}
	return "~/worktrees/" + projSlug + "/" + slug
}

func (s *State) worktreeBranchExists(proj projectRecord, nodeID, branch string) bool {
	caseInsensitive := s.projectMgr.ensureFS().styleForNode(nodeID) == pathpicker.PathStyleWindows
	match := func(existing string) bool {
		if existing == branch {
			return true
		}
		return caseInsensitive && strings.EqualFold(existing, branch)
	}
	if navProj := s.nav.findProjectByID(proj.ID); navProj != nil {
		for _, wt := range navProj.Worktrees {
			if match(wt.Branch) {
				return true
			}
		}
	}
	for _, b := range proj.Nodes {
		for _, wt := range b.Worktrees {
			if match(wt.Branch) {
				return true
			}
		}
	}
	return false
}

func (s *State) worktreePathOccupiedOnNode(nodeID, wtPath string) bool {
	fs := s.projectMgr.ensureFS()
	for _, p := range s.projectRecords {
		for _, b := range p.Nodes {
			if b.NodeID != nodeID {
				continue
			}
			if strings.TrimSpace(b.Path) != "" && fs.samePathOnNode(nodeID, b.Path, wtPath) {
				return true
			}
			for _, wt := range b.Worktrees {
				if strings.TrimSpace(wt.Path) != "" && fs.samePathOnNode(nodeID, wt.Path, wtPath) {
					return true
				}
			}
		}
	}
	for _, meta := range s.nav.worktreeMeta {
		if meta != nil && meta.node == nodeID && strings.TrimSpace(meta.path) != "" && fs.samePathOnNode(nodeID, meta.path, wtPath) {
			return true
		}
	}
	return false
}

func (s *State) uniqueAutoWorktreeBranch(proj projectRecord, nodeID string) string {
	candidate := s.newSession.autoWorktreeBranch(proj)
	name := candidate
	for n := 2; ; n++ {
		slug := sanitizeWorktreeSlug(name)
		wtPath := s.launchWorktreePath(proj, nodeID, slug)
		if !s.worktreeBranchExists(proj, nodeID, name) && !s.worktreePathOccupiedOnNode(nodeID, wtPath) {
			return name
		}
		name = fmt.Sprintf("%s-%d", candidate, n)
	}
}

func (s *State) resolveLaunchNewWorktreeNameAndPath(proj projectRecord, nodeID, locale string) (name, wtPath, errMsg string) {
	ns := &s.newSession
	prefix := normalizeProjectPrefix(proj.Prefix, proj.Name)
	raw := strings.TrimSpace(ns.newWorktreeName)
	if raw == "" || raw == prefix+"-" {
		name = s.uniqueAutoWorktreeBranch(proj, nodeID)
		slug := sanitizeWorktreeSlug(name)
		return name, s.launchWorktreePath(proj, nodeID, slug), ""
	}
	if s.worktreeBranchExists(proj, nodeID, raw) {
		return "", "", wbText(locale,
			fmt.Sprintf("分支「%s」已存在，请更换分支名", raw),
			fmt.Sprintf("Branch \"%s\" already exists; choose a different name", raw))
	}
	slug := sanitizeWorktreeSlug(raw)
	wtPath = s.launchWorktreePath(proj, nodeID, slug)
	if s.worktreePathOccupiedOnNode(nodeID, wtPath) {
		return "", "", wbText(locale,
			fmt.Sprintf("Worktree 目录「%s」已被占用，请更换分支名", wtPath),
			fmt.Sprintf("Worktree directory \"%s\" is already in use; choose a different name", wtPath))
	}
	return raw, wtPath, ""
}

func (s *State) resolveOrCreateLaunchWorktree(proj projectRecord, nodeID, locale string) (wtID, branch, dir, baseRef, errMsg string) {
	ns := &s.newSession
	navProj := s.nav.findProjectByID(proj.ID)
	if navProj == nil {
		return "", "", "", "", ""
	}
	defaultBranch := projectDefaultBranchOnNode(proj, nodeID)
	projSlug := proj.effectiveSlug()
	nodePath := "~/workspaces/" + projSlug
	if host, ok := findNodeHost(s.nodes, nodeID); ok {
		nodePath = joinNodeWorkspacePath(host.DefaultRoot, projSlug)
	}
	if b, ok := proj.bindingForNode(nodeID); ok && strings.TrimSpace(b.Path) != "" {
		nodePath = b.Path
	}

	hasRemote := strings.TrimSpace(proj.RemoteURL) != ""
	chosenDriftBase := ns.driftBaselineID

	if !projectNodeUnborn(proj, nodeID) && ns.worktreeTarget == launchWorktreeNew {
		name, wtPath, errText := s.resolveLaunchNewWorktreeNameAndPath(proj, nodeID, locale)
		if errText != "" {
			return "", "", "", "", errText
		}
		slug := sanitizeWorktreeSlug(name)
		s.nav.nextSeq++
		wtID = fmt.Sprintf("%s-wt-%d", proj.ID, s.nav.nextSeq)
		baseChoice := ns.newWorktreeBase
		if baseChoice == "" {
			baseChoice = chosenDriftBase
		}
		baseRef = resolveWorktreeBaseRef(baseChoice, defaultBranch, hasRemote)

		navProj.Worktrees = append(navProj.Worktrees, sidebar.WorkspaceWorktree{
			ID:       wtID,
			Branch:   name,
			Node:     nodeID,
			Primary:  false,
			Expanded: true,
		})
		s.nav.setWorktreeMeta(wtID, &worktreeMeta{
			baseRef:     baseRef,
			hasRemote:   hasRemote,
			hasUpstream: false,
			node:        nodeID,
			path:        wtPath,
		})
		appendProjectWorktree(&s.projectRecords, proj.ID, nodeID, projectWorktreeEntry{
			ID:     wtID,
			Name:   slug,
			Branch: name,
			Path:   wtPath,
			IsMain: false,
		})
		return wtID, name, wtPath, baseRef, ""
	}

	resolvedBase := ""
	if chosenDriftBase != "" {
		resolvedBase = resolveWorktreeBaseRef(chosenDriftBase, defaultBranch, hasRemote)
	}

	if !projectNodeUnborn(proj, nodeID) && ns.worktreeTarget != "" && ns.worktreeTarget != launchWorktreeMain {
		for _, wt := range navProj.Worktrees {
			if wt.ID == ns.worktreeTarget {
				p := nodePath
				if meta := s.nav.worktreeMeta[wt.ID]; meta != nil {
					if meta.path != "" {
						p = meta.path
					}
					if resolvedBase != "" {
						meta.baseRef = resolvedBase
					}
				}
				return wt.ID, wt.Branch, p, resolvedBase, ""
			}
		}
	}

	// Main directory on target node: reuse existing primary/main worktree on nodeID, or create one.
	for _, wt := range navProj.Worktrees {
		if wt.Node == nodeID && (wt.Primary || wt.Branch == defaultBranch) {
			p := nodePath
			if meta := s.nav.worktreeMeta[wt.ID]; meta != nil {
				if meta.path != "" {
					p = meta.path
				}
				if resolvedBase != "" {
					meta.baseRef = resolvedBase
				}
			}
			return wt.ID, wt.Branch, p, resolvedBase, ""
		}
	}

	s.nav.nextSeq++
	wtID = fmt.Sprintf("%s-wt-%s-%d", proj.ID, sanitizeWorktreeSlug(nodeID), s.nav.nextSeq)
	isFirst := len(navProj.Worktrees) == 0
	mainBaseRef := resolveWorktreeBaseRef(chosenDriftBase, defaultBranch, hasRemote)
	navProj.Worktrees = append(navProj.Worktrees, sidebar.WorkspaceWorktree{
		ID:       wtID,
		Branch:   defaultBranch,
		Node:     nodeID,
		Primary:  isFirst,
		Expanded: true,
	})
	s.nav.setWorktreeMeta(wtID, &worktreeMeta{
		baseRef:     mainBaseRef,
		hasRemote:   hasRemote,
		hasUpstream: hasRemote,
		node:        nodeID,
		path:        nodePath,
	})
	appendProjectWorktree(&s.projectRecords, proj.ID, nodeID, projectWorktreeEntry{
		ID:     wtID,
		Name:   defaultBranch,
		Branch: defaultBranch,
		Path:   nodePath,
		IsMain: true,
	})
	return wtID, defaultBranch, nodePath, mainBaseRef, ""
}

func resolveWorktreeBaseRef(baseID, defaultBranch string, hasRemote bool) string {
	if nodeID, ok := strings.CutPrefix(baseID, "node:"); ok && nodeID != "" {
		return nodeID + "/" + defaultBranch
	}
	if localBranch, ok := strings.CutPrefix(baseID, "local:"); ok && localBranch != "" {
		return localBranch
	}
	if !hasRemote && baseID != "remote" {
		return defaultBranch
	}
	return "origin/" + defaultBranch
}

func sanitizeWorktreeSlug(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return -1
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		if r == '-' || r == '_' || r == '/' || r == ' ' || r == '.' {
			return '-'
		}
		return -1
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "-")
	for strings.Contains(cleaned, "--") {
		cleaned = strings.ReplaceAll(cleaned, "--", "-")
	}
	if cleaned == "" {
		return "wt"
	}
	return cleaned
}

func deriveLaunchSessionTitle(rawText, fallback string) string {
	for _, line := range strings.Split(rawText, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		runes := []rune(trimmed)
		if len(runes) > 32 {
			return string(runes[:31]) + "…"
		}
		return trimmed
	}
	return fallback
}

func copySessionExecutionState(src sessionExecutionState) sessionExecutionState {
	src.ensureSeeded()
	cp := src
	cp.favorites = maps.Clone(src.favorites)
	return cp
}

func buildLaunchedSessionMeta(locale, program, nodeID, branch, baseRef string) *sessionMeta {
	if program == "" {
		program = "Agent"
	}
	var fields []sidebar.SessionHoverField
	if nodeID != "" {
		fields = append(fields, sidebar.SessionHoverField{Label: wbText(locale, "节点", "Node"), Value: nodeID})
	}
	if branch != "" {
		fields = append(fields, sidebar.SessionHoverField{Label: wbText(locale, "分支", "Branch"), Value: branch})
	}
	if baseRef != "" {
		fields = append(fields, sidebar.SessionHoverField{Label: wbText(locale, "基准", "Baseline"), Value: baseRef})
	}
	return &sessionMeta{
		program: program,
		fields:  fields,
	}
}

func (ns *newSessionState) resolveLaunchCLIMeta(locale string) (toolID, toolName, toolCmd, modelLabel string, icon *ui.SVG) {
	if ns.isPlainShellCLI() {
		return "cli:shell", wbText(locale, "纯终端 Shell", "Plain shell"), "zsh", "", icons.Terminal()
	}
	ns.exec.ensureSeeded()
	active := ns.exec.activeModel()
	providerID := active.ProviderID
	if providerID == "" {
		providerID = ns.exec.provider
	}
	modelLabel = ns.exec.activeModelShortLabel()
	toolName, toolCmd, icon = agentCLIProviderMeta(providerID)
	return "cli:" + providerID, toolName, toolCmd, modelLabel, icon
}

func agentCLIProviderMeta(providerID string) (toolName, toolCmd string, icon *ui.SVG) {
	switch providerID {
	case "claude":
		return "Claude Code", "claude", brands.Claude()
	case "gemini":
		return "Gemini CLI", "gemini", brands.Gemini()
	case "kimi":
		return "Kimi CLI", "kimi", brands.Kimi()
	case "opencode":
		return "OpenCode", "opencode", brands.OpenCode()
	default:
		return "Codex CLI", "codex", brands.OpenAI()
	}
}

// ============================================================================
// TEMPORARY DEMO PLACEHOLDER — Simulated CLI terminal viewport & command loop.
// Exempt from public ui/* extraction until a real native terminal surface
// interface is designed.
// ============================================================================

func newCLISessionState(locale, toolID, toolName, toolCmd string, toolIcon *ui.SVG, modelLabel, node, dir, branch, initialPrompt string) cliSessionState {
	if toolIcon == nil {
		toolIcon = icons.Terminal()
	}
	if dir == "" {
		dir = "~"
	}
	metaParts := []string{}
	if modelLabel != "" {
		metaParts = append(metaParts, "model: "+modelLabel)
	}
	if node != "" {
		metaParts = append(metaParts, "node: "+node)
	}
	metaParts = append(metaParts, "dir: "+dir)
	if branch != "" {
		metaParts = append(metaParts, "branch: "+branch)
	}
	lines := []cliTerminalLine{
		{kind: cliLineBanner, text: fmt.Sprintf("MilaCode CLI · %s (%s)", toolName, toolCmd)},
		{kind: cliLineMeta, text: strings.Join(metaParts, "  ·  ")},
	}
	if initialPrompt != "" {
		lines = append(lines,
			cliTerminalLine{kind: cliLineCommand, text: "$ " + initialPrompt},
			cliTerminalLine{kind: cliLineOutput, text: wbText(locale,
				fmt.Sprintf("[%s] 已接管首条指令并在 %s 启动会话", toolCmd, dir),
				fmt.Sprintf("[%s] Dispatched initial command in %s", toolCmd, dir))},
		)
	} else {
		lines = append(lines, cliTerminalLine{
			kind: cliLineOutput,
			text: wbText(locale,
				fmt.Sprintf("[%s] 交互式终端已就绪（直接按 Enter 进入）", toolCmd),
				fmt.Sprintf("[%s] Interactive session ready", toolCmd)),
		})
	}
	promptPrefix := node
	if promptPrefix == "" {
		promptPrefix = "local"
	}
	lines = append(lines, cliTerminalLine{
		kind: cliLineReady,
		text: fmt.Sprintf("%s:%s $", promptPrefix, dir),
	})
	return cliSessionState{
		toolID:     toolID,
		toolName:   toolName,
		toolCmd:    toolCmd,
		toolIcon:   toolIcon,
		modelLabel: modelLabel,
		node:       node,
		dir:        dir,
		branch:     branch,
		lines:      lines,
	}
}

func (st *cliSessionState) appendCommand(locale, rawCmd string) {
	cmd := strings.TrimSpace(rawCmd)
	if cmd == "" {
		return
	}
	st.lines = append(st.lines, cliTerminalLine{kind: cliLineCommand, text: "$ " + cmd})
	switch {
	case cmd == "clear":
		st.lines = nil
	case cmd == "pwd":
		st.lines = append(st.lines, cliTerminalLine{kind: cliLineOutput, text: st.dir})
	case cmd == "git status" && st.branch != "":
		st.lines = append(st.lines, cliTerminalLine{
			kind: cliLineOutput,
			text: fmt.Sprintf("On branch %s\nnothing to commit, working tree clean", st.branch),
		})
	default:
		st.lines = append(st.lines, cliTerminalLine{
			kind: cliLineOutput,
			text: wbText(locale,
				fmt.Sprintf("已执行：%s (exit 0)", cmd),
				fmt.Sprintf("Executed: %s (exit 0)", cmd)),
		})
	}
	promptPrefix := st.node
	if promptPrefix == "" {
		promptPrefix = "local"
	}
	st.lines = append(st.lines, cliTerminalLine{
		kind: cliLineReady,
		text: fmt.Sprintf("%s:%s $", promptPrefix, st.dir),
	})
}

// renderCLISessionViewport renders the full-bleed interactive CLI terminal
// viewport with no bottom chat composer.
func renderCLISessionViewport(c *ui.Context, state *cliSessionState, locale string, reduced bool) ui.Element {
	if state == nil {
		return ui.Box(c).Fill()
	}
	tok := theme.TokensOf(c)
	toolIcon := state.toolIcon
	if toolIcon == nil {
		toolIcon = icons.Terminal()
	}
	toolName := state.toolName
	if toolName == "" {
		toolName = "CLI"
	}

	root := ui.Column(c.Key("wb-cli-viewport")).Fill().MinWidth(0).MinHeight(0).
		Background(tok.Surface.Inset).Label(wbText(locale, "CLI 终端", "CLI terminal"))

	root.Children(func() {
		// Compact 36-DIP terminal header bar.
		ui.Row(c.Key("wb-cli-header")).FillWidth().MinWidth(0).Height(shellHeaderHeight).Shrink(0).
			AlignItems(ui.Center).Padding(0, theme.SpaceControl).Gap(theme.SpaceTight).
			Background(tok.Surface.Canvas).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Icon(c, toolIcon).Size(theme.IconSmall, theme.IconSmall).
				TextColor(tok.Text.Primary).Shrink(0).AccessHidden(true)
			tok.Typography.Apply(ui.Text(c, toolName), theme.TextLabel).
				FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Shrink(0)

			if state.modelLabel != "" {
				c.Key("wb-cli-model")
				tag.Tag(c, state.modelLabel, tag.Options{
					Tone:         tag.TagNeutral,
					Variant:      tag.TagSubtle,
					ReduceMotion: reduced,
				})
			}

			if state.node != "" {
				c.Key("wb-cli-node")
				tag.Tag(c, state.node, tag.Options{
					Tone:         tag.TagNeutral,
					Variant:      tag.TagSubtle,
					Icon:         nodeHostIcon(state.node),
					ReduceMotion: reduced,
				})
			}
			if state.branch != "" {
				c.Key("wb-cli-branch")
				tag.Tag(c, state.branch, tag.Options{
					Tone:         tag.TagNeutral,
					Variant:      tag.TagOutline,
					Icon:         icons.GitBranch(),
					ReduceMotion: reduced,
				})
			}
			if state.dir != "" {
				ui.Text(c, state.dir).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			} else {
				ui.Box(c).Grow(1).MinWidth(0)
			}

			c.Key("wb-cli-status")
			tag.Tag(c, wbText(locale, "运行中", "Running"), tag.Options{
				Tone:         tag.TagSuccess,
				Variant:      tag.TagSubtle,
				ReduceMotion: reduced,
			})
		})

		// Monospace terminal output viewport.
		ui.Scroll(c.Key("wb-cli-scroll")).TrackScroll(&state.scroll).
			FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).
				Padding(theme.SpaceControl, theme.SpacePanel).Gap(theme.SpaceInline).Children(func() {
				for i, line := range state.lines {
					ink := tok.Text.Primary
					weight := 400
					switch line.kind {
					case cliLineBanner:
						ink = tok.Text.Primary
						weight = 600
					case cliLineMeta:
						ink = tok.Text.Muted
					case cliLineCommand:
						ink = tok.Accent.Brand.Text
						weight = 500
					case cliLineOutput:
						ink = tok.Text.Secondary
					case cliLineReady:
						ink = tok.Status.Success.Text
					}
					c.Key(fmt.Sprintf("wb-cli-line-%d", i))
					ui.Text(c, line.text).Font(tok.Typography.MonoFont).
						FontSize(tok.Typography.Label).FontWeight(weight).
						TextColor(ink).Selectable()
				}
			})
		})

		// Lightweight inline terminal command input row (not composer.Composer).
		ui.Row(c.Key("wb-cli-input-bar")).FillWidth().MinWidth(0).Shrink(0).
			AlignItems(ui.Center).Gap(theme.SpaceTight).
			Padding(theme.SpaceTight, theme.SpaceControl).
			Background(tok.Surface.Canvas).
			BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, "$").Font(tok.Typography.MonoFont).FontSize(tok.Typography.Label).
				FontWeight(600).TextColor(tok.Accent.Brand.Text).Shrink(0).AccessHidden(true)

			runCmd := func() {
				cmd := strings.TrimSpace(state.cmdInput)
				if cmd == "" {
					return
				}
				state.appendCommand(locale, cmd)
				state.cmdInput = ""
			}

			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				c.Key("wb-cli-cmd-input")
				input.Input(c, &state.cmdInput, input.Options{
					Label:       wbText(locale, "终端指令", "Terminal command"),
					Placeholder: wbText(locale, "输入终端命令并按 Enter 执行…", "Type a shell command and press Enter…"),
					Size:        button.Small,
					Appearance:  input.InputBorderless,
				}).Font(tok.Typography.MonoFont).OnSubmit(runCmd)
			})

			c.Key("wb-cli-cmd-run")
			button.Button(c, wbText(locale, "执行", "Run"), button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
				Icon: icons.Terminal(),
			}).OnClick(runCmd)
		})
	})

	return root
}

// === END TEMPORARY DEMO PLACEHOLDER (CLI terminal viewport) =================
