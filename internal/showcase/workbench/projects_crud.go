package workbench

import (
	"fmt"
	"strings"
)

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
		if reason := s.projectChangeBlock(*existing, rec); reason != "" {
			s.setDraftError("node", reason)
			return projectRecord{}, false
		}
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

func (s *projectManagerState) detachReason(projectID, nodeID string) string {
	if s.checkDetach == nil {
		return ""
	}
	return s.checkDetach(projectID, nodeID)
}

func (s *projectManagerState) projectChangeBlock(prev, next projectRecord) string {
	if prev.Kind != next.Kind {
		return s.detachReason(prev.ID, "")
	}
	for _, b := range prev.Nodes {
		if target, ok := next.bindingForNode(b.NodeID); ok && target.Materialized && strings.TrimSpace(target.Path) != "" {
			continue
		}
		if reason := s.detachReason(prev.ID, b.NodeID); reason != "" {
			return reason
		}
	}
	return ""
}

func (s *projectManagerState) unbindProjectNode(projects *[]projectRecord, projectID, nodeID string) bool {
	if projects == nil || projectID == "" || nodeID == "" {
		return false
	}
	if s.detachReason(projectID, nodeID) != "" {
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
