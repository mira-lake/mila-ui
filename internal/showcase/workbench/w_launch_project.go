package workbench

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

func (s *State) syncLaunchBaselines(locale string) {
	ns := &s.newSession
	proj, ok := findProjectRecord(s.projectRecords, ns.projectID)
	if !ok || proj.Kind != projectKindGit {
		ns.driftBaselineID = ""
		ns.newWorktreeBase = ""
		return
	}
	ns.driftBaselineID, ns.newWorktreeBase = launchBaselineIDs(*proj, ns.nodeID, locale, ns.driftBaselineID, ns.newWorktreeBase)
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
