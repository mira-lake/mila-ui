package workbench

import (
	"strings"

	"github.com/mira-lake/mila-ui/x/sidebar"
)

func (s *State) ensureProjectsInit(locale string) {
	if len(s.nodes) == 0 {
		s.nodes = defaultWorkbenchNodes()
	}
	if !s.projectsInitialized {
		s.projectsInitialized = true
		s.projectMgr.checkDetach = s.projectDetachReason
		s.projectMgr.onGitInitialized = s.syncSavedProject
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
	defer s.workspaceChanged()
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
	defer s.workspaceChanged()
	s.nav.init(locale)
	s.ensureProjectsInit(locale)
	s.projectMgr.closeRelink()
	s.projectMgr.openNewDialog(s.nodes)
}

func (s *State) syncSavedProject(locale string, rec projectRecord) {
	s.nav.init(locale)
	s.ensureProjectsInit(locale)

	existing := s.nav.findProjectByID(rec.ID)
	hasRemote := strings.TrimSpace(rec.RemoteURL) != ""
	primary, hasPrimary := rec.primaryBinding()
	primaryBranch := primary.DefaultBranch
	if primaryBranch == "" {
		primaryBranch = rec.defaultBranchName()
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
						s.nav.setWorktreeMeta(navParentKey{rec.ID, wt.ID}, &worktreeMeta{
							baseRef:     resolveWorktreeBaseRef("", primaryBranch, hasRemote),
							hasRemote:   hasRemote,
							hasUpstream: hasRemote,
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
					s.nav.setWorktreeMeta(navParentKey{rec.ID, wtID}, &worktreeMeta{
						baseRef:     resolveWorktreeBaseRef("", primaryBranch, hasRemote),
						hasRemote:   hasRemote,
						hasUpstream: hasRemote,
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
					Sessions: append([]sidebar.WorkspaceSession(nil), existing.Sessions...),
				}
				existing.Worktrees = []sidebar.WorkspaceWorktree{wt}
				existing.Sessions = nil
				key := navParentKey{rec.ID, wtID}
				s.nav.setWorktreeMeta(key, &worktreeMeta{
					baseRef:     resolveWorktreeBaseRef("", primaryBranch, hasRemote),
					hasRemote:   hasRemote,
					hasUpstream: hasRemote,
					node:        primary.NodeID,
					path:        wtPath,
				})
				s.attachFolderGit(key, primaryBranch)
			} else if hasPrimary {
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
						if s.nav.selectedWorktree(existing.ID, wt.ID) {
							selDropped = true
						}
						for _, sess := range wt.Sessions {
							if s.nav.selectedID == sess.ID {
								selDropped = true
							}
							s.nav.disposeSessionState(sess.ID)
							s.retireB1Session(sess.ID)
						}
						s.retireWorktree(navParentKey{existing.ID, wt.ID})
						continue
					}
					if wt.Primary {
						wasPrimaryByID[wt.ID] = true
					}
					meta := s.nav.ensureWorktreeMeta(rec.ID, wt)
					meta.node = nodeID
					meta.hasRemote = hasRemote
					if !hasRemote {
						meta.hasUpstream = false
						meta.baseRef = strings.TrimPrefix(meta.baseRef, "origin/")
					}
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
					meta := s.nav.ensureWorktreeMeta(rec.ID, kept[primaryIdx])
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
					s.nav.setWorktreeMeta(navParentKey{rec.ID, mainID}, &worktreeMeta{
						baseRef:     resolveWorktreeBaseRef("", mainBranch, hasRemote),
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
				s.retireWorktree(navParentKey{existing.ID, wt.ID})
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
	for key := range s.checkouts {
		if key.projectID == projectID {
			s.retirePanels(key)
		}
	}
	for _, wtID := range removedWTs {
		s.retireB1Worktree(navParentKey{projectID, wtID})
	}
	for _, sessID := range removedSessions {
		s.retireB1Session(sessID)
	}
	s.syncHiddenProjects()
	if s.newSession.projectID == projectID {
		s.reconcileNewSessionAfterProjectRemoved()
	}
}

// Only visited checkouts can hold edits. An empty node means the entire
// project will be detached, including any retained tabs on other nodes.
func (s *State) projectDetachReason(projectID, nodeID string) string {
	// Choose a stable worktree without sorting or visiting unopened checkouts.
	var first, blocked string
	for key, p := range s.checkouts {
		if key.projectID != projectID || nodeID != "" && p.location.node != nodeID {
			continue
		}
		if reason := p.detachReason(s.nav.locale); reason != "" && (blocked == "" || key.worktreeID < first) {
			first, blocked = key.worktreeID, reason
			if p.location.branch != "" {
				blocked = p.location.branch + " · " + reason
			}
		}
	}
	return blocked
}

// Sessions may be moved to another parent. The caller retires only those
// sessions that are actually being removed.
func (s *State) retireWorktree(key navParentKey) {
	s.nav.worktreeMenus[key].Dismiss()
	delete(s.nav.worktreeMeta, key)
	s.retireB1Worktree(key)
	s.retirePanels(key)
}

func (s *State) syncRemovedWorktree(projectID, wtID string) {
	defer s.workspaceChanged()
	removeProjectWorktreeByID(&s.projectRecords, projectID, wtID)
	if s.newSession.projectID == projectID && s.newSession.worktreeTarget == wtID {
		s.newSession.worktreeTarget = launchWorktreeMain
	}
}

func (s *State) restoreArchivedSessions(locale string, ids []string) {
	defer s.workspaceChanged()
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
			s.nav.setWorktreeMeta(navParentKey{navProj.ID, wt.ID}, &worktreeMeta{
				baseRef:     resolveWorktreeBaseRef("", baseBranch, hasRemote),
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
		meta := s.nav.ensureWorktreeMeta(navProj.ID, wt)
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
		meta := s.nav.ensureWorktreeMeta(navProj.ID, *wt)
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
