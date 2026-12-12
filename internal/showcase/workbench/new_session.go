package workbench

import (
	"fmt"
	"maps"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

const (
	launchProjectActionNew = "__new_project__"

	launchNewWorktreeInputWidth float32 = 216
)

// newSessionState holds retained state for the fullscreen honeycomb New Session
// launch flow, including context pickers, inline new-worktree inputs, and the
// centered launch composer.
type newSessionState struct {
	open   bool
	active bool

	form *launchForm

	projectID          string
	nodeID             string
	worktreeTarget     string
	newWorktreeName    string
	newWorktreeAutoSeq int
	newWorktreeBase    string
	driftBaselineID    string
	launchMode         string
	cliKind            string
	launchError        string

	selectCreatedProject bool
	launchedSessionID    string

	composer composer.State
	exec     sessionExecutionState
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

func (ns *newSessionState) dismissTransient() {
	if ns == nil {
		return
	}
	ns.selectCreatedProject = false
	if ns.form != nil {
		ns.form.query.Set("")
		ns.form.mode.menuOpen.Set(false)
	}
}

func (ns *newSessionState) close() {
	if ns == nil {
		return
	}
	ns.dismissTransient()
	ns.retireForm()
	ns.composer.Close()
	ns.open = false
	ns.active = false
	ns.launchedSessionID = ""
}

func (ns *newSessionState) retireForm() {
	if ns.form != nil {
		f := ns.form
		ns.form = nil
		f.launch.Close()
	}
}

func (s *State) closeNewSession() {
	ns := &s.newSession
	if !ns.open {
		return
	}
	ns.open = false
	ns.active = false
	ns.launchedSessionID = ""
	ns.launchError = ""
	ns.dismissTransient()
	ns.retireForm()
	s.workspaceChanged()
}

// openNewSession opens the honeycomb New Session canvas pre-filled with the
// target project, node, and worktree without inserting any premature empty
// session row into the sidebar.
func (s *State) openNewSession(locale, projectID, worktreeID string) {
	if s.closed {
		return
	}
	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	s.showArchived = false
	s.leaveProjectsManager()
	s.dismissB1Transient()
	s.nav.clearCollapsedAndAttention()

	ns := &s.newSession
	ns.retireForm()
	ns.open = true
	ns.active = false
	ns.launchedSessionID = ""
	ns.selectCreatedProject = false
	ns.launchError = ""
	ns.newWorktreeName = ""
	ns.newWorktreeBase = ""
	ns.driftBaselineID = ""
	ns.composer.ClearDraft()
	ns.exec.ensureSeeded()
	ns.ensureModeDefaults()
	s.c1.init()
	ns.form = newLaunchForm(ns)
	defer s.workspaceChanged()

	resolvedProj := s.resolveInitialLaunchProject(projectID)
	if resolvedProj == nil && len(s.projectRecords) > 0 {
		resolvedProj = &s.projectRecords[0]
	}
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

func (s *State) finishNewSessionTransition() {
	if s.newSession.active {
		s.closeNewSession()
	}
}

func (s *State) commitNewSessionLaunch(locale string, ev composer.SubmitEvent) {
	ns := &s.newSession
	f := ns.form
	if f == nil || !f.editable(s) {
		return
	}
	f.mode.menuOpen.Set(false)
	projectChanged := false
	defer func() {
		if projectChanged || ns.active {
			s.workspaceChanged()
		} else if f.editable(s) {
			f.changed()
		}
	}()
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

	// Validate the branch and path before creating directories or bindings.
	if proj.Kind == projectKindGit && !projectNodeUnborn(*proj, nodeID) && ns.worktreeTarget == launchWorktreeNew {
		if _, _, errMsg := s.resolveLaunchNewWorktreeNameAndPath(*proj, nodeID, locale); errMsg != "" {
			ns.launchError = errMsg
			return
		}
	}

	// Materialize a global project on first use of the target node.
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
		projectChanged = true
		proj, _ = findProjectRecord(s.projectRecords, proj.ID)
	}

	// Resolve the worktree before inserting the session.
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
		bk.anchor.sessionView.cachePolicyMode = s.uiPrefs.defaultCachePolicy
		bk.anchor.sessionView.ensureReady(locale)
		bk.anchor.sessionView.transcript.appendSubmitEvent(ev)
		bk.anchor.sessionView.working.startTurn()
		if n := len(bk.anchor.sessionView.transcript.extraMsgs); n > 0 {
			last := bk.anchor.sessionView.transcript.extraMsgs[n-1]
			bk.anchor.sessionView.activeID = fmt.Sprintf("extra-user-%d", last.id)
		}

		ns.composer.ClearDraft()
		ns.launchedSessionID = sessID
		ns.active = true
		return
	}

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
	providers := sessionExecutionProviders()
	provider := providers[0]
	for _, candidate := range providers {
		if candidate.ID == providerID {
			provider = candidate
			break
		}
	}
	name := provider.Label + " CLI"
	switch provider.ID {
	case "claude":
		name = provider.Label + " Code"
	case "opencode":
		name = provider.Label
	}
	return name, provider.ID, provider.Icon
}
