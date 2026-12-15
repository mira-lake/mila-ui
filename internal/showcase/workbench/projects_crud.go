package workbench

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func cloneNodeBindings(src []projectNodeBinding) []projectNodeBinding {
	if len(src) == 0 {
		return nil
	}
	out := make([]projectNodeBinding, len(src))
	for i, b := range src {
		b.Worktrees = append([]projectWorktreeEntry(nil), b.Worktrees...)
		out[i] = b
	}
	return out
}

func (s *projectManagerState) openNewDialog(nodes []nodeHostInfo) {
	s.clearRelink()
	nodeID := defaultPreferredNodeID(nodes)
	s.DialogScroll = ui.NewScrollState()
	s.DialogOpen = true
	s.Draft = projectEditorDraft{
		AddMode:           projectAddModeExisting,
		Kind:              projectKindGit,
		Scope:             projectScopeGlobal,
		NodeID:            nodeID,
		NewSymlinkExclude: true,
	}
	s.resetPathPickerForNode(nodeID)
	s.dialogChanged()
}

func (s *projectManagerState) openEditDialog(proj projectRecord, nodes []nodeHostInfo) {
	s.clearRelink()
	primary, hasPrimary := proj.primaryBinding()
	nodeID := primary.NodeID
	if nodeID == "" {
		nodeID = proj.PinnedNodeID
	}
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
	}
	pendingBindings := cloneNodeBindings(proj.Nodes)
	keepNodeID := nodeID
	if !primary.Materialized || strings.TrimSpace(primary.Path) == "" {
		for _, b := range pendingBindings {
			if b.Materialized && strings.TrimSpace(b.Path) != "" {
				keepNodeID = b.NodeID
				break
			}
		}
	}
	var insp nodeDirInspection
	detectedGit := proj.Kind == projectKindGit
	if hasPrimary && strings.TrimSpace(primary.Path) != "" {
		insp = s.ensureFS().inspectDirOnNode(nodeID, primary.Path)
		if proj.Kind == projectKindFolder {
			detectedGit = insp.isGit()
		}
	}
	defaultBranch := strings.TrimSpace(proj.DefaultBaseBranch)
	if defaultBranch == "" && proj.Kind == projectKindGit {
		defaultBranch = primary.DefaultBranch
	}
	automation := proj.Automation.clone()
	if automation.Hooks.TeardownTimeoutSec <= 0 {
		automation.Hooks.TeardownTimeoutSec = defaultTeardownTimeout
	}
	var nodeOverrides map[string]*projectAutomationConfig
	if len(proj.NodeOverrides) > 0 {
		nodeOverrides = make(map[string]*projectAutomationConfig, len(proj.NodeOverrides))
		for k, v := range proj.NodeOverrides {
			cp := v.clone()
			cp.Hooks.SetupPolicy = cp.Hooks.effectiveSetupPolicy()
			cp.Hooks.TeardownPolicy = cp.Hooks.effectiveTeardownPolicy()
			if cp.Hooks.TeardownTimeoutSec <= 0 {
				cp.Hooks.TeardownTimeoutSec = automation.Hooks.effectiveTeardownTimeout()
			}
			nodeOverrides[k] = &cp
		}
	}
	s.DialogScroll = ui.NewScrollState()
	s.DialogOpen = true
	s.Draft = projectEditorDraft{
		EditingID:         proj.ID,
		AddMode:           projectAddModeExisting,
		Name:              proj.Name,
		NameEdited:        strings.TrimSpace(proj.Name) != "",
		Prefix:            proj.Prefix,
		PrefixEdited:      strings.TrimSpace(proj.Prefix) != "",
		Kind:              proj.Kind,
		Scope:             proj.Scope,
		ScopeEdited:       true,
		NodeID:            nodeID,
		KeepNodeID:        keepNodeID,
		Path:              primary.Path,
		Inspection:        insp,
		DetectedGit:       detectedGit,
		InitGit:           false,
		RemoteURL:         proj.RemoteURL,
		RemoteEdited:      strings.TrimSpace(proj.RemoteURL) != "",
		DefaultBaseBranch: defaultBranch,
		PendingBindings:   pendingBindings,
		ConfigTab:         projectConfigTabGeneral,
		ConfigNodeScope:   projectConfigScopeShared,
		Automation:        automation,
		NodeOverrides:     nodeOverrides,
		NewSymlinkExclude: true,
		itemSeq:           maxAutomationItemSeq(automation, nodeOverrides),
	}
	s.resetPathPickerForNode(nodeID)
	s.dialogChanged()
}

func (s *projectManagerState) closeDialog() {
	wasOpen := s.DialogOpen
	if s.relinkOpen && s.relinkProjectID == s.Draft.EditingID {
		s.clearRelink()
		wasOpen = true
	}
	s.DialogOpen = false
	s.DialogScroll = nil
	s.Draft = projectEditorDraft{NewSymlinkExclude: true}
	s.closePathPicker()
	if wasOpen {
		s.dialogChanged()
	}
}

func (s *projectManagerState) openRelinkDialog(proj projectRecord, nodeID, currentPath string, allowNodePick bool, nodes []nodeHostInfo) {
	inDraft := s.DialogOpen && s.Draft.EditingID != "" && s.Draft.EditingID == proj.ID
	hasBinding := func(nID string) (projectNodeBinding, bool) {
		if inDraft {
			return s.Draft.pendingBindingForNode(nID)
		}
		return proj.bindingForNode(nID)
	}

	targetNode := strings.TrimSpace(nodeID)
	if targetNode == "" {
		for _, n := range nodes {
			if !n.Online {
				continue
			}
			if _, exists := hasBinding(n.ID); !exists {
				targetNode = n.ID
				break
			}
		}
	}
	if targetNode == "" {
		targetNode = defaultPreferredNodeID(nodes)
	}
	path := strings.TrimSpace(currentPath)
	if path == "" {
		if b, ok := hasBinding(targetNode); ok && strings.TrimSpace(b.Path) != "" {
			path = b.Path
		}
	}
	s.relinkScroll = ui.NewScrollState()
	s.relinkOpen = true
	s.relinkProjectID = proj.ID
	s.relinkNodeID = targetNode
	s.relinkPath = path
	s.relinkError = ""
	s.relinkAllowNodePick = allowNodePick
	s.resetRelinkPickerForNode(targetNode)
	s.dialogChanged()
}

func (s *projectManagerState) closeRelink() {
	wasOpen := s.relinkOpen
	s.clearRelink()
	if wasOpen {
		s.dialogChanged()
	}
}

func (s *projectManagerState) clearRelink() {
	s.relinkScroll = nil
	s.relinkOpen = false
	s.relinkProjectID = ""
	s.relinkNodeID = ""
	s.relinkPath = ""
	s.relinkError = ""
	s.relinkAllowNodePick = false
	s.closeRelinkPicker()
}

func validateRelinkTarget(
	projects []projectRecord,
	targetID string,
	kind projectKind,
	scope projectScope,
	remoteURL string,
	nodeID string,
	rawPath string,
	fs *workbenchNodeFS,
	locale string,
) (string, nodeDirInspection, string) {
	insp := fs.inspectDirOnNode(nodeID, rawPath)
	if !insp.isSelectable() {
		return "", insp, insp.errorMessage(locale)
	}
	dirPath := insp.effectivePath()
	if kind == projectKindGit {
		if !insp.isGit() {
			return "", insp, wbText(locale,
				"Git 项目只能绑定到有效的 Git 仓库目录",
				"Git projects can only bind to a valid Git repository directory")
		}
		if scope == projectScopeGlobal && strings.TrimSpace(remoteURL) != "" {
			wantCanon, _, okWant := parseCanonicalGitRemote(strings.TrimSpace(remoteURL))
			gotCanon, _, okGot := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL))
			if okWant && (!okGot || gotCanon != wantCanon) {
				return "", insp, wbText(locale,
					fmt.Sprintf("该目录指向其他仓库，需与当前项目远端（%s）一致", wantCanon),
					fmt.Sprintf("Directory belongs to a different repository; expected remote %s", wantCanon))
			}
		}
	}
	for _, p := range projects {
		if p.ID == targetID {
			continue
		}
		for _, b := range p.Nodes {
			if b.NodeID == nodeID && b.Materialized && strings.TrimSpace(b.Path) != "" &&
				fs.samePathOnNode(nodeID, b.Path, dirPath) {
				return "", insp, formatDuplicateBindingError(p.Name, locale)
			}
		}
	}
	return dirPath, insp, ""
}

func applyNodeBindingUpdate(
	bindings *[]projectNodeBinding,
	kind projectKind,
	slug string,
	defaultBaseBranch string,
	nodeID string,
	dirPath string,
	insp nodeDirInspection,
	nodes []nodeHostInfo,
	fs *workbenchNodeFS,
) {
	defaultPath := ""
	if host, ok := findNodeHost(nodes, nodeID); ok {
		defaultPath = joinNodeWorkspacePath(host.DefaultRoot, slug)
	}
	sameDefault := defaultPath != "" && dirPath == defaultPath
	if fs != nil && defaultPath != "" {
		sameDefault = fs.samePathOnNode(nodeID, dirPath, defaultPath)
	}
	custom := !sameDefault

	branch := strings.TrimSpace(defaultBaseBranch)
	if branch == "" {
		branch = "main"
	}
	unborn := false
	if insp.isGit() {
		if strings.TrimSpace(insp.GitBranch) != "" {
			branch = strings.TrimSpace(insp.GitBranch)
		}
		unborn = insp.Unborn
	}

	for i := range *bindings {
		if (*bindings)[i].NodeID != nodeID {
			continue
		}
		b := &(*bindings)[i]
		b.Path = dirPath
		b.CustomPath = custom
		b.Materialized = true
		if kind == projectKindGit {
			if insp.isGit() {
				if strings.TrimSpace(insp.GitBranch) != "" {
					b.DefaultBranch = strings.TrimSpace(insp.GitBranch)
				}
				b.Unborn = insp.Unborn
			} else if b.DefaultBranch == "" {
				b.DefaultBranch = branch
			}
			activeBranch := b.DefaultBranch
			if activeBranch == "" {
				activeBranch = branch
			}
			for wi := range b.Worktrees {
				if b.Worktrees[wi].IsMain {
					b.Worktrees[wi].Path = dirPath
					b.Worktrees[wi].Branch = activeBranch
					b.Worktrees[wi].Name = activeBranch
				}
			}
		} else {
			b.Unborn = false
		}
		return
	}

	nb := projectNodeBinding{
		NodeID:       nodeID,
		Path:         dirPath,
		CustomPath:   custom,
		Materialized: true,
	}
	if kind == projectKindGit {
		nb.DefaultBranch = branch
		nb.Unborn = unborn
	}
	*bindings = append(*bindings, nb)
}

func (s *projectManagerState) saveRelink(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool, bool) {
	nodeID := strings.TrimSpace(s.relinkNodeID)
	dirPath := strings.TrimSpace(s.relinkPath)
	if nodeID == "" || dirPath == "" {
		s.relinkError = wbText(locale, "请选择节点并填写目录路径", "Select a node and enter a directory path")
		return projectRecord{}, false, false
	}

	var curList []projectRecord
	if projects != nil {
		curList = *projects
	}
	inDraft := s.DialogOpen && s.Draft.EditingID != "" && s.Draft.EditingID == s.relinkProjectID

	kind := projectKindGit
	scope := projectScopeGlobal
	remoteURL := ""
	slug := ""
	defaultBaseBranch := "main"
	if inDraft {
		kind = s.Draft.Kind
		scope = s.Draft.Scope
		remoteURL = s.Draft.RemoteURL
		slug = sanitizeProjectSlug(s.Draft.Name)
		defaultBaseBranch = s.Draft.DefaultBaseBranch
		if p, ok := findProjectRecord(curList, s.relinkProjectID); ok {
			slug = p.effectiveSlug()
		}
	} else if p, ok := findProjectRecord(curList, s.relinkProjectID); ok {
		kind = p.Kind
		scope = p.Scope
		remoteURL = p.RemoteURL
		slug = p.effectiveSlug()
		defaultBaseBranch = p.defaultBranchName()
	} else {
		s.relinkError = wbText(locale, "未找到目标项目", "Target project not found")
		return projectRecord{}, false, false
	}

	fs := s.ensureFS()
	effectivePath, insp, errMsg := validateRelinkTarget(curList, s.relinkProjectID, kind, scope, remoteURL, nodeID, dirPath, fs, locale)
	if errMsg != "" {
		s.relinkError = errMsg
		return projectRecord{}, false, false
	}

	// When opened from inside Edit Config, stage changes in Draft.PendingBindings
	// so Cancel never leaves mutated state in *projects and Save never clobbers them.
	if inDraft {
		applyNodeBindingUpdate(&s.Draft.PendingBindings, kind, slug, defaultBaseBranch, nodeID, effectivePath, insp, nodes, fs)
		if s.Draft.NodeID == nodeID {
			s.Draft.Path = effectivePath
		}
		if s.Draft.KeepNodeID == "" {
			s.Draft.KeepNodeID = nodeID
		}
		s.closeRelink()
		return projectRecord{}, false, true
	}

	if !upsertProjectNodeBindingWithFS(projects, s.relinkProjectID, nodeID, effectivePath, nodes, fs) {
		s.relinkError = wbText(locale, "未能更新节点路径", "Could not update node path")
		return projectRecord{}, false, false
	}
	var updated projectRecord
	if projects != nil {
		if p, ok := findProjectRecord(*projects, s.relinkProjectID); ok {
			updated = p.clone()
		}
	}
	s.closeRelink()
	return updated, true, true
}

func (s *projectManagerState) dismissTransient() {
	if s == nil {
		return
	}
	s.closeDialog()
	s.closeRelink()
	s.resetActiveHideUndos()
}

// close releases retained TreeTable, PathPicker, and UndoButton resources when
// the workbench state is permanently retired.
func (s *projectManagerState) close() {
	if s == nil {
		return
	}
	s.dismissTransient()
	if s.tree != nil {
		s.tree.Close()
		s.tree = nil
	}
	for _, st := range s.HideUndos {
		if st != nil {
			st.Close()
		}
	}
	clear(s.HideUndos)
	clear(s.HideUndoTarget)
	s.rows = nil
	s.cachedProjects = nil
	s.cachedQuery = ""
	s.cachedScope = ""
	s.cachedLocale = ""
	s.cachedKeepUndo = nil
	clear(s.autoExpanded)
	clear(s.removedSnapshots)
}

func (s *projectManagerState) rememberRemovedProject(rec projectRecord) {
	if s == nil || rec.ID == "" {
		return
	}
	if s.removedSnapshots == nil {
		s.removedSnapshots = make(map[string]projectRecord)
	}
	s.removedSnapshots[rec.ID] = rec.clone()
}

func (s *projectManagerState) takeRemovedProject(projectID string) (projectRecord, bool) {
	if s == nil || projectID == "" || len(s.removedSnapshots) == 0 {
		return projectRecord{}, false
	}
	rec, ok := s.removedSnapshots[projectID]
	if !ok {
		return projectRecord{}, false
	}
	delete(s.removedSnapshots, projectID)
	return rec.clone(), true
}

func (s *projectManagerState) syncDraftNameChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	s.Draft.NameEdited = strings.TrimSpace(s.Draft.Name) != ""
	if !s.Draft.PrefixEdited {
		s.Draft.Prefix = suggestProjectPrefix(s.Draft.Name)
	}
}

func (s *projectManagerState) syncDraftPrefixChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	s.Draft.PrefixEdited = strings.TrimSpace(s.Draft.Prefix) != ""
}

func (s *projectManagerState) syncDraftRemoteChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	s.Draft.RemoteEdited = strings.TrimSpace(s.Draft.RemoteURL) != ""
}

func (s *projectManagerState) syncDraftAddModeChange(mode projectAddMode) {
	if mode != projectAddModeClone {
		mode = projectAddModeExisting
	}
	s.Draft.AddMode = mode
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	fs := s.ensureFS()
	if mode == projectAddModeClone {
		if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.CloneURL)); ok {
			if !s.Draft.PathEdited || strings.TrimSpace(s.Draft.Path) == "" {
				s.Draft.Path = joinNodeStylePath(fs.defaultStartPath(s.Draft.NodeID), repoSlug, fs.styleForNode(s.Draft.NodeID))
				s.Draft.PathEdited = false
			}
			if !s.Draft.NameEdited {
				s.Draft.Name = repoSlug
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = suggestProjectPrefix(repoSlug)
				}
			}
		} else {
			if !s.Draft.PathEdited {
				s.Draft.Path = ""
			}
			if !s.Draft.NameEdited {
				s.Draft.Name = ""
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = ""
				}
			}
		}
		if !s.Draft.ScopeEdited {
			s.Draft.Scope = projectScopeGlobal
		}
		return
	}

	// Returning to Existing folder mode: clear auto-filled nonexistent clone path.
	if !s.Draft.PathEdited && strings.TrimSpace(s.Draft.Path) != "" {
		if insp := fs.inspectDirOnNode(s.Draft.NodeID, s.Draft.Path); insp.Kind == dirInspectNotFound {
			s.Draft.Path = ""
			if !s.Draft.NameEdited {
				s.Draft.Name = ""
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = ""
				}
			}
		}
	}
	s.syncDraftPathChange(false)
}

func (s *projectManagerState) syncDraftCloneURLChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	trimmed := strings.TrimSpace(s.Draft.CloneURL)
	if trimmed == "" {
		if !s.Draft.PathEdited {
			s.Draft.Path = ""
		}
		if !s.Draft.NameEdited {
			s.Draft.Name = ""
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = ""
			}
		}
		return
	}
	if _, repoSlug, ok := parseCanonicalGitRemote(trimmed); ok {
		if !s.Draft.NameEdited {
			s.Draft.Name = repoSlug
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = suggestProjectPrefix(repoSlug)
			}
		}
		if !s.Draft.PathEdited {
			fs := s.ensureFS()
			s.Draft.Path = joinNodeStylePath(fs.defaultStartPath(s.Draft.NodeID), repoSlug, fs.styleForNode(s.Draft.NodeID))
		}
	}
}

func (s *projectManagerState) syncDraftNodeChange() {
	prevNode := s.pathPickerNode
	fs := s.ensureFS()
	s.Draft.Error = ""
	s.Draft.ErrorField = ""

	if s.Draft.EditingID == "" && s.Draft.effectiveAddMode() == projectAddModeClone {
		styleChanged := prevNode != "" && fs.styleForNode(prevNode) != fs.styleForNode(s.Draft.NodeID)
		if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.CloneURL)); ok {
			if !s.Draft.PathEdited || styleChanged {
				s.Draft.Path = joinNodeStylePath(fs.defaultStartPath(s.Draft.NodeID), repoSlug, fs.styleForNode(s.Draft.NodeID))
				s.Draft.PathEdited = false
			}
		} else if styleChanged || !s.Draft.PathEdited {
			s.Draft.Path = ""
			s.Draft.PathEdited = false
		}
		s.resetPathPickerForNode(s.Draft.NodeID)
		return
	}

	// Existing folder mode: whenever switching from any node A to any node B,
	// clear Draft.Path (and unedited Name/Prefix/Remote) if the path does not
	// exist on node B or crosses OS path styles so stale badges never linger.
	if prevNode != "" && prevNode != s.Draft.NodeID {
		styleChanged := fs.styleForNode(prevNode) != fs.styleForNode(s.Draft.NodeID)
		insp := fs.inspectDirOnNode(s.Draft.NodeID, s.Draft.Path)
		if styleChanged || insp.Kind == dirInspectNotFound || insp.Kind == dirInspectEmpty {
			s.Draft.Path = ""
			s.Draft.PathEdited = false
			s.Draft.Inspection = nodeDirInspection{Kind: dirInspectEmpty, NodeID: s.Draft.NodeID}
			s.Draft.DetectedGit = false
			s.Draft.InitGit = false
			if !s.Draft.NameEdited {
				s.Draft.Name = ""
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = ""
				}
			}
			if !s.Draft.RemoteEdited {
				s.Draft.RemoteURL = ""
			}
		}
	}
	s.resetPathPickerForNode(s.Draft.NodeID)
	if strings.TrimSpace(s.Draft.Path) != "" {
		s.syncDraftPathChange(false)
	}
}

func (s *projectManagerState) syncDraftPathChange(confirmed bool) {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""

	if s.Draft.EditingID == "" && s.Draft.effectiveAddMode() == projectAddModeClone {
		s.Draft.PathEdited = strings.TrimSpace(s.Draft.Path) != ""
		if confirmed {
			if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.CloneURL)); ok {
				s.Draft.Path = s.ensureFS().resolveCloneDestination(s.Draft.NodeID, s.Draft.Path, repoSlug)
			}
		}
		return
	}

	trimmed := strings.TrimSpace(s.Draft.Path)
	if trimmed == "" {
		s.Draft.Inspection = nodeDirInspection{Kind: dirInspectEmpty, NodeID: s.Draft.NodeID}
		s.Draft.DetectedGit = false
		s.Draft.InitGit = false
		s.Draft.RemoteURL = ""
		if !s.Draft.NameEdited {
			s.Draft.Name = ""
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = ""
			}
		}
		return
	}

	fs := s.ensureFS()
	insp := fs.inspectDirOnNode(s.Draft.NodeID, trimmed)
	s.Draft.Inspection = insp
	s.Draft.DetectedGit = insp.isGit()

	style := fs.styleForNode(s.Draft.NodeID)
	if insp.isSelectable() {
		effPath := insp.effectivePath()
		base := nodePathBaseName(effPath, style)
		if base != "" && !isNodePathRoot(effPath, style) && !s.Draft.NameEdited {
			s.Draft.Name = base
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = suggestProjectPrefix(base)
			}
		}
	}

	if insp.isGit() {
		s.Draft.Kind = projectKindGit
		s.Draft.InitGit = false
		s.Draft.RemoteURL = insp.RemoteURL
		branch := strings.TrimSpace(insp.GitBranch)
		if branch == "" {
			branch = "main"
		}
		s.Draft.DefaultBaseBranch = branch
		if _, _, validRemote := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL)); validRemote {
			if !s.Draft.ScopeEdited {
				s.Draft.Scope = projectScopeGlobal
			}
		} else {
			s.Draft.Scope = projectScopeSingleNode
		}
		return
	}

	if insp.Kind == dirInspectPlainFolder {
		s.Draft.Kind = projectKindFolder
		s.Draft.Scope = projectScopeSingleNode
		s.Draft.RemoteURL = ""
		s.Draft.DefaultBaseBranch = ""
		return
	}

	// Empty/NotFound/Unsafe/BareRepo: never falsely report .git or remote.
	s.Draft.DetectedGit = false
	s.Draft.InitGit = false
	s.Draft.RemoteURL = ""
}

func (s *projectManagerState) syncDraftScopeChange(scope projectScope) {
	if s.Draft.Kind == projectKindFolder && scope == projectScopeGlobal {
		s.Draft.Scope = projectScopeSingleNode
		s.Draft.ConfigNodeScope = projectConfigScopeShared
		return
	}
	if s.Draft.EditingID != "" && scope == projectScopeGlobal {
		if _, _, validRemote := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.RemoteURL)); !validRemote {
			s.Draft.Scope = projectScopeSingleNode
			s.Draft.ConfigNodeScope = projectConfigScopeShared
			return
		}
	}
	s.Draft.Scope = scope
	s.Draft.ScopeEdited = true
	if scope == projectScopeSingleNode {
		s.Draft.ConfigNodeScope = projectConfigScopeShared
		if s.Draft.KeepNodeID == "" {
			s.Draft.KeepNodeID = s.Draft.NodeID
		}
	}
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
}

func (s *projectManagerState) upgradeDraftPlainFolderToGit(projects *[]projectRecord, locale string) bool {
	if s.Draft.Kind != projectKindFolder {
		return false
	}
	nodeID := strings.TrimSpace(s.Draft.NodeID)
	dirPath := strings.TrimSpace(s.Draft.Path)
	if len(s.Draft.PendingBindings) > 0 {
		for _, b := range s.Draft.PendingBindings {
			if b.NodeID == nodeID && strings.TrimSpace(b.Path) != "" {
				dirPath = b.Path
				break
			}
		}
		if nodeID == "" || dirPath == "" {
			nodeID = s.Draft.PendingBindings[0].NodeID
			dirPath = s.Draft.PendingBindings[0].Path
		}
	}
	fs := s.ensureFS()
	insp := fs.inspectDirOnNode(nodeID, dirPath)
	if !insp.isGit() {
		if err := fs.initGitOnNode(nodeID, dirPath); err != nil {
			s.setDraftError("path", wbText(locale,
				"无法在目标目录初始化 Git 仓库",
				"Could not initialize a Git repository in the target directory"))
			return false
		}
		insp = fs.inspectDirOnNode(nodeID, dirPath)
	}
	branch := strings.TrimSpace(insp.GitBranch)
	if branch == "" {
		branch = "main"
	}

	s.Draft.Kind = projectKindGit
	s.Draft.DetectedGit = true
	s.Draft.Inspection = insp
	s.Draft.DefaultBaseBranch = branch
	s.Draft.Error = ""
	s.Draft.ErrorField = ""

	recID := s.Draft.EditingID
	for i := range s.Draft.PendingBindings {
		if s.Draft.PendingBindings[i].NodeID == nodeID {
			s.Draft.PendingBindings[i].DefaultBranch = branch
			s.Draft.PendingBindings[i].Unborn = insp.Unborn
			if len(s.Draft.PendingBindings[i].Worktrees) == 0 {
				s.Draft.PendingBindings[i].Worktrees = []projectWorktreeEntry{
					{ID: recID + "-wt-main", Name: branch, Branch: branch, Path: s.Draft.PendingBindings[i].Path, IsMain: true},
				}
			}
			break
		}
	}

	// Keep the project record consistent with the real .git initialization on fs.
	if projects != nil && recID != "" {
		if p, ok := findProjectRecord(*projects, recID); ok {
			p.Kind = projectKindGit
			p.DefaultBaseBranch = branch
			for i := range p.Nodes {
				if p.Nodes[i].NodeID == nodeID {
					p.Nodes[i].DefaultBranch = branch
					p.Nodes[i].Unborn = insp.Unborn
					if len(p.Nodes[i].Worktrees) == 0 {
						p.Nodes[i].Worktrees = []projectWorktreeEntry{
							{ID: recID + "-wt-main", Name: branch, Branch: branch, Path: p.Nodes[i].Path, IsMain: true},
						}
					}
					break
				}
			}
		}
	}
	return true
}

func (s *projectManagerState) evaluateAddDedup(projects []projectRecord, nodeID, effectivePath, remoteURL string) projectDedupResult {
	fs := s.ensureFS()
	if nodeID != "" && strings.TrimSpace(effectivePath) != "" {
		for _, p := range projects {
			for _, b := range p.Nodes {
				if b.NodeID == nodeID && b.Materialized && strings.TrimSpace(b.Path) != "" &&
					fs.samePathOnNode(nodeID, b.Path, effectivePath) {
					return projectDedupResult{
						Kind:        projectDedupExactBinding,
						ProjectID:   p.ID,
						ProjectName: p.Name,
					}
				}
			}
		}
	}
	if canonID, _, ok := parseCanonicalGitRemote(strings.TrimSpace(remoteURL)); ok {
		for _, p := range projects {
			if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
				continue
			}
			if existCanon, _, okExist := parseCanonicalGitRemote(strings.TrimSpace(p.RemoteURL)); okExist && existCanon == canonID {
				if existing, hasNode := p.bindingForNode(nodeID); hasNode && existing.Materialized && strings.TrimSpace(existing.Path) != "" {
					return projectDedupResult{
						Kind:         projectDedupNodeAlreadyBound,
						ProjectID:    p.ID,
						ProjectName:  p.Name,
						ExistingPath: existing.Path,
						CanonicalID:  canonID,
					}
				}
				return projectDedupResult{
					Kind:        projectDedupBindGlobal,
					ProjectID:   p.ID,
					ProjectName: p.Name,
					CanonicalID: canonID,
				}
			}
		}
	}
	return projectDedupResult{Kind: projectDedupNone}
}

func (s *projectManagerState) evaluateCloneDedup(projects []projectRecord, nodeID, path, remote string) projectDedupResult {
	remote = strings.TrimSpace(remote)
	_, slug, ok := parseCanonicalGitRemote(remote)
	if !ok {
		return projectDedupResult{}
	}
	target := s.ensureFS().resolveCloneDestination(nodeID, path, slug)
	return s.evaluateAddDedup(projects, nodeID, target, remote)
}

func (s *projectManagerState) currentAddDedupWithInspection(projects []projectRecord) (projectDedupResult, nodeDirInspection) {
	nodeID := strings.TrimSpace(s.Draft.NodeID)
	emptyInsp := nodeDirInspection{Kind: dirInspectEmpty, NodeID: nodeID}
	if s.Draft.EditingID != "" {
		return projectDedupResult{Kind: projectDedupNone}, emptyInsp
	}
	if s.Draft.effectiveAddMode() == projectAddModeClone {
		return s.evaluateCloneDedup(projects, nodeID, s.Draft.Path, s.Draft.CloneURL), emptyInsp
	}
	dirPath := strings.TrimSpace(s.Draft.Path)
	if dirPath == "" {
		return projectDedupResult{Kind: projectDedupNone}, emptyInsp
	}
	insp := s.ensureFS().inspectDirOnNode(nodeID, dirPath)
	if !insp.isSelectable() {
		return projectDedupResult{Kind: projectDedupNone}, insp
	}
	return s.evaluateAddDedup(projects, nodeID, insp.effectivePath(), insp.RemoteURL), insp
}

func (s *projectManagerState) currentAddDedup(projects []projectRecord) projectDedupResult {
	dedup, _ := s.currentAddDedupWithInspection(projects)
	return dedup
}

func findNodeHost(nodes []nodeHostInfo, id string) (nodeHostInfo, bool) {
	for _, n := range nodes {
		if n.ID == id {
			return n, true
		}
	}
	return nodeHostInfo{}, false
}

func (s *projectManagerState) nextProjectID(projects []projectRecord) string {
	used := make(map[string]bool, len(projects))
	for _, p := range projects {
		used[p.ID] = true
	}
	for {
		s.nextSeq++
		candidate := fmt.Sprintf("wb-proj-custom-%d", s.nextSeq)
		if !used[candidate] {
			return candidate
		}
	}
}

func formatDuplicateBindingError(projectName, locale string) string {
	return wbText(locale,
		fmt.Sprintf("该节点路径已注册为项目「%s」", projectName),
		fmt.Sprintf("This node path is already registered as \"%s\"", projectName))
}

func formatNodeAlreadyBoundError(projectName, existingPath, nodeID, locale string) string {
	return wbText(locale,
		fmt.Sprintf("节点 %s 已绑定项目「%s」（%s）；如需切换目录，请到项目管理中使用「修改目录」", nodeID, projectName, existingPath),
		fmt.Sprintf("Node %s is already bound to \"%s\" (%s); use Change directory in Projects to relink", nodeID, projectName, existingPath))
}

func formatCloneFailureError(err error, locale string) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "already exists"):
		return wbText(locale, "目标目录已存在且非空，请更换保存目录", "Target directory already exists and is not empty")
	case strings.Contains(msg, "existing git repository"):
		return wbText(locale, "不能克隆到已有 Git 仓库内部", "Cannot clone inside an existing Git repository")
	case strings.Contains(msg, "unsafe"):
		return wbText(locale, "目标目录位于系统或受限路径，请更换保存目录", "Target path is in a restricted or system directory")
	default:
		return wbText(locale, "克隆目标目录路径无效，请检查路径", "Invalid clone destination directory path")
	}
}

func (s *projectManagerState) bindNodeToExistingGlobal(
	projects *[]projectRecord,
	projectID, nodeID, dirPath, branch string,
	unborn bool,
	nodes []nodeHostInfo,
) (projectRecord, bool) {
	if projects == nil {
		return projectRecord{}, false
	}
	fs := s.ensureFS()
	if !upsertProjectNodeBindingWithFS(projects, projectID, nodeID, dirPath, nodes, fs) {
		return projectRecord{}, false
	}
	p, ok := findProjectRecord(*projects, projectID)
	if !ok {
		return projectRecord{}, false
	}
	for i := range p.Nodes {
		if p.Nodes[i].NodeID == nodeID {
			if strings.TrimSpace(branch) != "" {
				p.Nodes[i].DefaultBranch = strings.TrimSpace(branch)
			}
			p.Nodes[i].Unborn = unborn
			break
		}
	}
	s.SelectedID = p.ID
	s.closeDialog()
	return p.clone(), true
}

func (s *projectManagerState) buildProjectRecordFromDraft(
	id, name, slug string,
	kind projectKind,
	scope projectScope,
	remoteURL, pinnedNodeID, defaultBranch string,
	nodes []projectNodeBinding,
	hidden bool,
) projectRecord {
	prefix := normalizeProjectPrefix(s.Draft.Prefix, name)
	automation, nodeOverrides := s.Draft.finalizeAutomation(kind, scope, nodes)
	rec := projectRecord{
		ID:                id,
		Name:              name,
		Slug:              slug,
		Prefix:            prefix,
		Kind:              kind,
		Scope:             scope,
		RemoteURL:         remoteURL,
		PinnedNodeID:      pinnedNodeID,
		DefaultBaseBranch: defaultBranch,
		Automation:        automation,
		NodeOverrides:     nodeOverrides,
		Nodes:             nodes,
		Hidden:            hidden,
	}
	if scope == projectScopeSingleNode && rec.PinnedNodeID == "" && len(nodes) > 0 {
		rec.PinnedNodeID = nodes[0].NodeID
	}
	return rec
}

func (s *projectManagerState) finishNewProjectRecord(
	projects *[]projectRecord,
	allNodes []nodeHostInfo,
	fs *workbenchNodeFS,
	curList []projectRecord,
	nodeID, targetPath, name, slug string,
	kind projectKind,
	scope projectScope,
	remoteURL, branch string,
	unborn bool,
) (projectRecord, bool) {
	defaultPath := ""
	if host, ok := findNodeHost(allNodes, nodeID); ok {
		defaultPath = joinNodeWorkspacePath(host.DefaultRoot, slug)
	}
	isCustomPath := defaultPath == "" || !fs.samePathOnNode(nodeID, targetPath, defaultPath)
	recID := s.nextProjectID(curList)
	primaryBinding := projectNodeBinding{
		NodeID:       nodeID,
		Path:         targetPath,
		CustomPath:   isCustomPath,
		Materialized: true,
		Unborn:       unborn,
	}
	if kind == projectKindGit {
		primaryBinding.DefaultBranch = branch
		primaryBinding.Worktrees = []projectWorktreeEntry{
			{ID: recID + "-wt-main", Name: branch, Branch: branch, Path: targetPath, IsMain: true},
		}
	}
	rec := s.buildProjectRecordFromDraft(recID, name, slug, kind, scope, remoteURL, "", branch, []projectNodeBinding{primaryBinding}, false)
	if projects != nil {
		*projects = append(*projects, rec)
	}
	s.SelectedID = rec.ID
	s.closeDialog()
	return rec.clone(), true
}

func (s *projectManagerState) saveDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	if s.Draft.EditingID != "" {
		return s.saveEditDraft(projects, nodes, locale)
	}
	if s.Draft.effectiveAddMode() == projectAddModeClone {
		return s.saveCloneDraft(projects, nodes, locale)
	}
	return s.saveExistingDraft(projects, nodes, locale)
}

func (s *projectManagerState) saveEditDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	name := strings.TrimSpace(s.Draft.Name)
	if name == "" {
		s.setDraftError("name", wbText(locale, "请输入项目名称", "Enter a project name"))
		return projectRecord{}, false
	}

	kind := s.Draft.Kind
	if kind == "" {
		kind = projectKindGit
	}
	scope := s.Draft.Scope
	if kind == projectKindFolder {
		scope = projectScopeSingleNode
	} else if scope == "" {
		scope = projectScopeGlobal
	}

	remoteURL := strings.TrimSpace(s.Draft.RemoteURL)
	if kind == projectKindFolder {
		remoteURL = ""
	}
	if kind == projectKindGit {
		if remoteURL != "" {
			if _, _, ok := parseCanonicalGitRemote(remoteURL); !ok {
				s.setDraftError("remote", wbText(locale,
					"请输入合法的 Git 远端地址（支持 HTTPS 或 SSH）",
					"Enter a valid Git remote URL (HTTPS or SSH)"))
				return projectRecord{}, false
			}
		} else if scope == projectScopeGlobal {
			s.setDraftError("remote", wbText(locale,
				"全局节点项目需要填写合法的 Git 远端地址",
				"Global projects require a valid Git remote URL"))
			return projectRecord{}, false
		}
	}

	var existing *projectRecord
	existingIdx := -1
	if projects != nil {
		for i := range *projects {
			if (*projects)[i].ID == s.Draft.EditingID {
				existing = &(*projects)[i]
				existingIdx = i
				break
			}
		}
	}

	pending := cloneNodeBindings(s.Draft.PendingBindings)
	if len(pending) == 0 && existing != nil {
		pending = cloneNodeBindings(existing.Nodes)
	}
	if len(pending) == 0 {
		nodeID := strings.TrimSpace(s.Draft.NodeID)
		if nodeID == "" {
			nodeID = defaultPreferredNodeID(nodes)
		}
		dirPath := strings.TrimSpace(s.Draft.Path)
		if nodeID == "" || dirPath == "" {
			s.setDraftError("path", wbText(locale, "请输入项目目录路径", "Enter a directory path"))
			return projectRecord{}, false
		}
		pending = []projectNodeBinding{{
			NodeID:       nodeID,
			Path:         dirPath,
			Materialized: true,
		}}
	}

	defaultBranch := strings.TrimSpace(s.Draft.DefaultBaseBranch)
	if kind == projectKindFolder {
		defaultBranch = ""
	}

	var nextNodes []projectNodeBinding
	pinnedNodeID := ""
	if scope == projectScopeSingleNode {
		keepID := strings.TrimSpace(s.Draft.KeepNodeID)
		if keepID == "" {
			keepID = strings.TrimSpace(s.Draft.NodeID)
		}
		var chosen projectNodeBinding
		found := false
		for _, b := range pending {
			if b.NodeID == keepID {
				chosen = b
				found = true
				break
			}
		}
		if !found {
			chosen = pending[0]
		}
		if kind == projectKindGit {
			if defaultBranch != "" {
				chosen.DefaultBranch = defaultBranch
			} else if chosen.DefaultBranch == "" {
				chosen.DefaultBranch = "main"
			}
			if len(chosen.Worktrees) == 0 {
				chosen.Worktrees = []projectWorktreeEntry{
					{ID: s.Draft.EditingID + "-wt-main", Name: chosen.DefaultBranch, Branch: chosen.DefaultBranch, Path: chosen.Path, IsMain: true},
				}
			}
		} else {
			chosen.DefaultBranch = ""
			chosen.Worktrees = nil
			chosen.Unborn = false
		}
		nextNodes = []projectNodeBinding{chosen}
		pinnedNodeID = chosen.NodeID
	} else {
		nextNodes = pending
		for i := range nextNodes {
			if kind == projectKindGit && nextNodes[i].DefaultBranch == "" {
				if defaultBranch != "" {
					nextNodes[i].DefaultBranch = defaultBranch
				} else {
					nextNodes[i].DefaultBranch = "main"
				}
			}
		}
	}

	slug := ""
	if existing != nil {
		slug = existing.Slug
	}
	if slug == "" {
		if _, repoSlug, ok := parseCanonicalGitRemote(remoteURL); ok {
			slug = sanitizeProjectSlug(repoSlug)
		}
	}
	if slug == "" {
		slug = sanitizeProjectSlug(name)
	}
	hidden := existing != nil && existing.Hidden
	rec := s.buildProjectRecordFromDraft(s.Draft.EditingID, name, slug, kind, scope, remoteURL, pinnedNodeID, defaultBranch, nextNodes, hidden)

	if projects != nil && existingIdx >= 0 {
		(*projects)[existingIdx] = rec
	}
	s.SelectedID = rec.ID
	s.closeDialog()
	return rec.clone(), true
}

func (s *projectManagerState) saveCloneDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	cloneURL := strings.TrimSpace(s.Draft.CloneURL)
	_, repoSlug, okRemote := parseCanonicalGitRemote(cloneURL)
	if !okRemote {
		s.setDraftError("remote", wbText(locale,
			"请输入合法的 Git 仓库地址（支持 HTTPS 或 SSH）",
			"Enter a valid Git repository URL (HTTPS or SSH)"))
		return projectRecord{}, false
	}

	nodeID := strings.TrimSpace(s.Draft.NodeID)
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
	}
	if nodeID == "" {
		s.setDraftError("node", wbText(locale, "请选择落地节点", "Select a target node"))
		return projectRecord{}, false
	}

	fs := s.ensureFS()
	targetPath := fs.resolveCloneDestination(nodeID, s.Draft.Path, repoSlug)
	if targetPath == "" {
		s.setDraftError("path", wbText(locale, "请输入保存目录路径", "Enter a destination directory path"))
		return projectRecord{}, false
	}

	var curList []projectRecord
	if projects != nil {
		curList = *projects
	}
	dedup := s.evaluateAddDedup(curList, nodeID, targetPath, cloneURL)
	if dedup.Kind == projectDedupExactBinding {
		s.setDraftError("path", formatDuplicateBindingError(dedup.ProjectName, locale))
		return projectRecord{}, false
	}
	if dedup.Kind == projectDedupNodeAlreadyBound {
		s.setDraftError("path", formatNodeAlreadyBoundError(dedup.ProjectName, dedup.ExistingPath, nodeID, locale))
		return projectRecord{}, false
	}

	name := strings.TrimSpace(s.Draft.Name)
	if dedup.Kind != projectDedupBindGlobal && name == "" {
		name = repoSlug
	}
	if dedup.Kind != projectDedupBindGlobal && name == "" {
		s.setDraftError("name", wbText(locale, "请输入项目名称", "Enter a project name"))
		return projectRecord{}, false
	}

	if err := fs.cloneRepoOnNode(nodeID, targetPath, cloneURL, "main"); err != nil {
		s.setDraftError("path", formatCloneFailureError(err, locale))
		return projectRecord{}, false
	}

	if dedup.Kind == projectDedupBindGlobal {
		return s.bindNodeToExistingGlobal(projects, dedup.ProjectID, nodeID, targetPath, "main", false, nodes)
	}

	scope := s.Draft.Scope
	if scope == "" {
		scope = projectScopeGlobal
	}
	slug := sanitizeProjectSlug(repoSlug)
	if slug == "" {
		slug = sanitizeProjectSlug(name)
	}
	return s.finishNewProjectRecord(projects, nodes, fs, curList, nodeID, targetPath, name, slug, projectKindGit, scope, cloneURL, "main", false)
}

func (s *projectManagerState) saveExistingDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	nodeID := strings.TrimSpace(s.Draft.NodeID)
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
	}
	if nodeID == "" {
		s.setDraftError("node", wbText(locale, "请选择所在节点", "Select a node"))
		return projectRecord{}, false
	}

	rawPath := strings.TrimSpace(s.Draft.Path)
	if rawPath == "" {
		s.setDraftError("path", wbText(locale, "请输入项目目录路径", "Enter a directory path"))
		return projectRecord{}, false
	}

	fs := s.ensureFS()
	insp := fs.inspectDirOnNode(nodeID, rawPath)
	s.Draft.Inspection = insp
	if !insp.isSelectable() {
		s.setDraftError("path", insp.errorMessage(locale))
		return projectRecord{}, false
	}

	effectivePath := insp.effectivePath()
	remoteURL := strings.TrimSpace(insp.RemoteURL)

	var curList []projectRecord
	if projects != nil {
		curList = *projects
	}
	dedup := s.evaluateAddDedup(curList, nodeID, effectivePath, remoteURL)
	if dedup.Kind == projectDedupExactBinding {
		s.setDraftError("path", formatDuplicateBindingError(dedup.ProjectName, locale))
		return projectRecord{}, false
	}
	if dedup.Kind == projectDedupNodeAlreadyBound {
		s.setDraftError("path", formatNodeAlreadyBoundError(dedup.ProjectName, dedup.ExistingPath, nodeID, locale))
		return projectRecord{}, false
	}
	if dedup.Kind == projectDedupBindGlobal {
		branch := strings.TrimSpace(insp.GitBranch)
		if branch == "" {
			branch = "main"
		}
		return s.bindNodeToExistingGlobal(projects, dedup.ProjectID, nodeID, effectivePath, branch, insp.Unborn, nodes)
	}

	name := strings.TrimSpace(s.Draft.Name)
	if name == "" {
		s.setDraftError("name", wbText(locale, "请输入项目名称", "Enter a project name"))
		return projectRecord{}, false
	}

	var kind projectKind
	var scope projectScope
	var branch string
	var unborn bool
	var slug string

	switch {
	case insp.Kind == dirInspectPlainFolder:
		if s.Draft.InitGit {
			if err := fs.initGitOnNode(nodeID, effectivePath); err != nil {
				s.setDraftError("path", wbText(locale, "初始化 Git 仓库失败", "Failed to initialize Git repository"))
				return projectRecord{}, false
			}
			kind = projectKindGit
			scope = projectScopeSingleNode
			branch = "main"
			unborn = false
			remoteURL = ""
		} else {
			kind = projectKindFolder
			scope = projectScopeSingleNode
			branch = ""
			unborn = false
			remoteURL = ""
		}
	case insp.isGit():
		kind = projectKindGit
		branch = strings.TrimSpace(insp.GitBranch)
		if branch == "" {
			branch = "main"
		}
		unborn = insp.Unborn
		if _, repoSlug, okRemote := parseCanonicalGitRemote(remoteURL); okRemote {
			slug = sanitizeProjectSlug(repoSlug)
			scope = s.Draft.Scope
			if scope == "" {
				scope = projectScopeGlobal
			}
		} else {
			remoteURL = ""
			scope = projectScopeSingleNode
		}
	}

	if slug == "" {
		slug = sanitizeProjectSlug(nodePathBaseName(effectivePath, fs.styleForNode(nodeID)))
	}
	if slug == "" {
		slug = sanitizeProjectSlug(name)
	}
	if slug == "" {
		slug = "project"
	}

	return s.finishNewProjectRecord(projects, nodes, fs, curList, nodeID, effectivePath, name, slug, kind, scope, remoteURL, branch, unborn)
}

func setProjectHiddenByID(projects *[]projectRecord, id string, hidden bool) bool {
	if projects == nil || id == "" {
		return false
	}
	for i := range *projects {
		if (*projects)[i].ID == id {
			(*projects)[i].Hidden = hidden
			return true
		}
	}
	return false
}

func unbindProjectNode(projects *[]projectRecord, projectID, nodeID string) bool {
	if projects == nil || projectID == "" || nodeID == "" {
		return false
	}
	for i := range *projects {
		p := &(*projects)[i]
		if p.ID != projectID {
			continue
		}
		if len(p.materializedBindings()) <= 1 {
			return false
		}
		before := len(p.Nodes)
		n := 0
		for _, b := range p.Nodes {
			if b.NodeID != nodeID {
				p.Nodes[n] = b
				n++
			}
		}
		clear(p.Nodes[n:])
		p.Nodes = p.Nodes[:n]
		if len(p.Nodes) == before {
			return false
		}
		delete(p.NodeOverrides, nodeID)
		if p.PinnedNodeID == nodeID {
			if primary, ok := p.primaryBinding(); ok {
				p.PinnedNodeID = primary.NodeID
			} else {
				p.PinnedNodeID = ""
			}
		}
		return true
	}
	return false
}

func removeProjectByID(projects *[]projectRecord, id string) bool {
	if projects == nil || id == "" {
		return false
	}
	before := len(*projects)
	list := *projects
	n := 0
	for _, p := range list {
		if p.ID != id {
			list[n] = p
			n++
		}
	}
	clear(list[n:])
	*projects = list[:n]
	return len(*projects) != before
}

func upsertProjectNodeBindingWithFS(projects *[]projectRecord, projectID, nodeID, rawPath string, nodes []nodeHostInfo, fs *workbenchNodeFS) bool {
	if projects == nil || projectID == "" || nodeID == "" {
		return false
	}
	dirPath := strings.TrimSpace(rawPath)
	if dirPath == "" {
		return false
	}
	var insp nodeDirInspection
	if fs != nil {
		insp = fs.inspectDirOnNode(nodeID, dirPath)
		if insp.Kind == dirInspectUnsafe || insp.Kind == dirInspectBareRepo {
			return false
		}
		if insp.isSelectable() {
			dirPath = insp.effectivePath()
		}
	}
	for i := range *projects {
		p := &(*projects)[i]
		if p.ID != projectID {
			continue
		}
		applyNodeBindingUpdate(&p.Nodes, p.Kind, p.effectiveSlug(), p.defaultBranchName(), nodeID, dirPath, insp, nodes, fs)
		return true
	}
	return false
}

func findProjectRecord(projects []projectRecord, id string) (*projectRecord, bool) {
	for i := range projects {
		if projects[i].ID == id {
			return &projects[i], true
		}
	}
	return nil, false
}

func appendProjectWorktree(projects *[]projectRecord, projectID, nodeID string, entry projectWorktreeEntry) {
	if projects == nil || projectID == "" || nodeID == "" || entry.ID == "" {
		return
	}
	for i := range *projects {
		p := &(*projects)[i]
		if p.ID != projectID {
			continue
		}
		for j := range p.Nodes {
			if p.Nodes[j].NodeID != nodeID {
				continue
			}
			for k := range p.Nodes[j].Worktrees {
				if p.Nodes[j].Worktrees[k].ID == entry.ID {
					p.Nodes[j].Worktrees[k] = entry
					return
				}
			}
			p.Nodes[j].Worktrees = append(p.Nodes[j].Worktrees, entry)
			return
		}
		return
	}
}

func removeProjectWorktreeByID(projects *[]projectRecord, projectID, wtID string) {
	if projects == nil || wtID == "" {
		return
	}
	for i := range *projects {
		p := &(*projects)[i]
		if projectID != "" && p.ID != projectID {
			continue
		}
		for j := range p.Nodes {
			wts := p.Nodes[j].Worktrees
			n := 0
			for _, wt := range wts {
				if wt.ID != wtID {
					wts[n] = wt
					n++
				}
			}
			clear(wts[n:])
			p.Nodes[j].Worktrees = wts[:n]
		}
	}
}
