package workbench

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) openCollabMemberInB1Tab(locale, memberID string) {
	if memberID == "" {
		return
	}
	defer s.workspaceChanged()
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	projected, ctx, _ := s.syncB1View(locale)

	// In Worktree union view, activating a live sibling session selects its anchor tab
	// without tearing down the union view.
	sessTabID := "sess:" + memberID
	if ctx.isWorktree {
		if _, idx := findProjectedTab(projected, sessTabID); idx >= 0 {
			s.setViewActiveTab(ctx.key, sessTabID)
			s.b1.wtLastOwner[ctx.worktreeID] = memberID
			s.nav.markSessionRead(memberID)
			s.nav.reveal(memberID)
			return
		}
	} else if s.isLiveSession(memberID) {
		if memberID == ctx.sessionID {
			s.setViewActiveTab(ctx.key, sessTabID)
			return
		}
		s.nav.selectID(memberID)
		s.nav.markSessionRead(memberID)
		return
	}

	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	tabID := "collab:" + bk.sessionID + ":" + memberID
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	label := memberID
	for _, m := range s.collaborationDataForOwner(locale, ctx, bk.sessionID).Members {
		if m.ID == memberID && m.Title != "" {
			label = m.Title
			break
		}
	}
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabSession,
		label:          label,
		closable:       true,
		ownerSessionID: bk.sessionID,
		collabMemberID: memberID,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) openFileInB1Tab(locale, filePath string) {
	if filePath == "" {
		return
	}
	defer s.workspaceChanged()
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	tabID := "file:" + bk.sessionID + ":" + filePath
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	base := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabFile,
		label:          base,
		closable:       true,
		ownerSessionID: bk.sessionID,
		filePath:       filePath,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) openDiffInB1Tab(locale, filePath string) {
	if filePath == "" {
		return
	}
	defer s.workspaceChanged()
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	scope := s.c1.changesScope
	if scope == "" {
		scope = threadpanel.ChangeScopeUncommitted
	}
	sha := ""
	base := path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	label := base + " · Diff"
	if scope == threadpanel.ChangeScopeCommit {
		sha = s.c1.resolvedCommitSHA(locale, "")
		if sha != "" {
			short := sha
			if len(short) > 7 {
				short = short[:7]
			}
			label = base + " · Diff (" + short + ")"
		}
	}
	tabID := "diff:" + bk.sessionID + ":" + string(scope) + ":" + sha + ":" + filePath
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabDiff,
		label:          label,
		closable:       true,
		ownerSessionID: bk.sessionID,
		filePath:       filePath,
		diffScope:      scope,
		diffSHA:        sha,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) openArtifactInB1Tab(locale, artifactID, filePath string) {
	if artifactID == "" {
		return
	}
	defer s.workspaceChanged()
	s.c1.init()
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
	bk, ctx, _ := s.resolveOwnerBucket(locale)
	if bk == nil {
		return
	}
	tabID := "artifact:" + bk.sessionID + ":" + artifactID
	bk.removeClosed(tabID)
	if _, idx := bk.findTab(tabID); idx >= 0 {
		s.setViewActiveTab(ctx.key, tabID)
		return
	}
	label := artifactID
	if art, ok := s.c1.findArtifact(locale, artifactID); ok && art.Title != "" {
		label = art.Title
	} else if filePath != "" {
		label = path.Base(strings.ReplaceAll(filePath, `\`, "/"))
	}
	bk.children = append(bk.children, &b1Tab{
		id:             tabID,
		kind:           b1TabArtifact,
		label:          label,
		closable:       true,
		ownerSessionID: bk.sessionID,
		filePath:       filePath,
		artifactID:     artifactID,
	})
	s.setViewActiveTab(ctx.key, tabID)
}

func (s *State) addB1Tab(locale string, ctx b1ViewContext) {
	s.showArchived = false
	ownerID := s.resolveEffectiveOwner(ctx)
	if ownerID == "" {
		if ctx.isWorktree && ctx.worktreeID != "" {
			if newSessID := s.nav.createSessionInWorktree(locale, ctx.projectID, ctx.worktreeID, false); newSessID != "" {
				s.b1.ensureInit()
				s.b1.wtLastOwner[ctx.worktreeID] = newSessID
				s.setViewActiveTab(ctx.key, "sess:"+newSessID)
			}
		}
		return
	}
	bk := s.b1.sessions[ownerID]
	if bk == nil {
		return
	}
	bk.nextSeq++
	id := fmt.Sprintf("local:%s:%d", ownerID, bk.nextSeq)
	tab := &b1Tab{
		id:             id,
		kind:           b1TabNew,
		label:          fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), bk.nextSeq),
		closable:       true,
		ownerSessionID: ownerID,
		localSeq:       bk.nextSeq,
	}
	bk.children = append(bk.children, tab)
	if ctx.isWorktree && ctx.worktreeID != "" {
		s.b1.wtLastOwner[ctx.worktreeID] = ownerID
	}
	s.setViewActiveTab(ctx.key, id)
}

func (s *State) closeB1Tab(ctx b1ViewContext, projected []*b1Tab, id string) {
	tab, projIdx := findProjectedTab(projected, id)
	if projIdx < 0 || !tab.closable || tab.sessionID != "" {
		return
	}
	bk := s.b1.sessions[tab.ownerSessionID]
	if bk == nil {
		return
	}
	childIdx := slices.Index(bk.children, tab)
	if childIdx < 0 {
		return
	}
	if tab.kind == b1TabShell && tab.shellWorktreeID != "" {
		s.adjustWorktreeActiveShells(tab.shellWorktreeID, -1)
	}
	if tab.kind != b1TabNew {
		s.b1.closedSeq++
		bk.recordClosed(b1ClosedTab{
			id:              tab.id,
			kind:            tab.kind,
			label:           tab.label,
			ownerSessionID:  tab.ownerSessionID,
			collabMemberID:  tab.collabMemberID,
			localSeq:        tab.localSeq,
			filePath:        tab.filePath,
			diffScope:       tab.diffScope,
			diffSHA:         tab.diffSHA,
			artifactID:      tab.artifactID,
			shellWorktreeID: tab.shellWorktreeID,
			shellNode:       tab.shellNode,
			shellDir:        tab.shellDir,
			shellBranch:     tab.shellBranch,
			closedSeq:       s.b1.closedSeq,
		})
	}
	tab.close()
	bk.children = slices.Delete(bk.children, childIdx, childIdx+1)

	// Reconcile the current view's active tab to an adjacent remaining tab.
	if s.b1.viewActiveTab[ctx.key] == id {
		nextID := ""
		if projIdx+1 < len(projected) {
			nextID = projected[projIdx+1].id
		} else if projIdx-1 >= 0 {
			nextID = projected[projIdx-1].id
		}
		s.b1.viewActiveTab[ctx.key] = nextID
		if ctx.isWorktree && ctx.worktreeID != "" {
			if nt, nidx := findProjectedTab(projected, nextID); nidx >= 0 && hasLiveSessionID(ctx.sessions, nt.ownerSessionID) {
				s.b1.wtLastOwner[ctx.worktreeID] = nt.ownerSessionID
			}
		}
	}
	// If closed while in Worktree union view and the owner's single-session view pointed at it, fall back to anchor.
	ownerViewKey := "session:" + bk.sessionID
	if ownerViewKey != ctx.key && s.b1.viewActiveTab[ownerViewKey] == id && bk.anchor != nil {
		s.b1.viewActiveTab[ownerViewKey] = bk.anchor.id
	}
}

func (s *State) moveB1SessionTab(bk *b1SessionBucket, id string, toIndex int) {
	if bk == nil || len(bk.children) < 2 {
		return
	}
	// Anchor tab stays permanently pinned at slot 0.
	if bk.anchor != nil && bk.anchor.id == id {
		return
	}
	_, from := bk.findTab(id)
	if from <= 0 {
		return
	}
	clampedTo := max(1, min(toIndex, len(bk.children)))
	if from == clampedTo {
		return
	}
	fromChild := from - 1
	toChild := clampedTo - 1
	moved := bk.children[fromChild]
	bk.children = slices.Delete(bk.children, fromChild, fromChild+1)
	bk.children = slices.Insert(bk.children, toChild, moved)
}

func (s *State) restoreClosedB1Tab(locale string, ctx b1ViewContext, closedID string) {
	if closedID == "" {
		return
	}
	var targetBucket *b1SessionBucket
	var rec b1ClosedTab
	found := false
	for _, sess := range ctx.sessions {
		bk := s.b1.sessions[sess.ID]
		if bk == nil {
			continue
		}
		if r, ok := bk.removeClosed(closedID); ok {
			targetBucket = bk
			rec = r
			found = true
			break
		}
	}
	if !found || targetBucket == nil {
		return
	}
	if !s.isLiveSession(rec.ownerSessionID) {
		return
	}
	s.showArchived = false
	if existing, idx := targetBucket.findTab(rec.id); idx >= 0 {
		s.setViewActiveTab(ctx.key, existing.id)
		if ctx.isWorktree && ctx.worktreeID != "" {
			s.b1.wtLastOwner[ctx.worktreeID] = rec.ownerSessionID
			s.nav.reveal(rec.ownerSessionID)
		}
		if existing.kind == b1TabFile {
			s.syncC1FileReveal(existing.filePath)
		}
		return
	}
	label := rec.label
	if (rec.kind == b1TabNew || rec.kind == b1TabSession) && rec.localSeq > 0 {
		label = fmt.Sprintf(wbText(locale, "新标签 %d", "New tab %d"), rec.localSeq)
	} else if rec.kind == b1TabShell {
		label = formatB1ShellTabLabel(rec.shellBranch, rec.localSeq)
	} else if rec.kind == b1TabArtifact {
		if art, ok := s.c1.findArtifact(locale, rec.artifactID); ok && art.Title != "" {
			label = art.Title
		}
	} else if rec.collabMemberID != "" {
		for _, m := range s.collaborationDataForOwner(locale, ctx, rec.ownerSessionID).Members {
			if m.ID == rec.collabMemberID && m.Title != "" {
				label = m.Title
				break
			}
		}
	}
	restored := &b1Tab{
		id:              rec.id,
		kind:            rec.kind,
		label:           label,
		closable:        true,
		ownerSessionID:  rec.ownerSessionID,
		collabMemberID:  rec.collabMemberID,
		localSeq:        rec.localSeq,
		filePath:        rec.filePath,
		diffScope:       rec.diffScope,
		diffSHA:         rec.diffSHA,
		artifactID:      rec.artifactID,
		shellWorktreeID: rec.shellWorktreeID,
		shellNode:       rec.shellNode,
		shellDir:        rec.shellDir,
		shellBranch:     rec.shellBranch,
	}
	if restored.kind == b1TabShell {
		restored.cli = newCLISessionState(locale, "shell", "Shell", "zsh", icons.Terminal(), "", rec.shellNode, rec.shellDir, rec.shellBranch, "")
		s.adjustWorktreeActiveShells(rec.shellWorktreeID, +1)
	}
	targetBucket.children = append(targetBucket.children, restored)
	s.setViewActiveTab(ctx.key, restored.id)
	if ctx.isWorktree && ctx.worktreeID != "" {
		s.b1.wtLastOwner[ctx.worktreeID] = rec.ownerSessionID
		s.nav.reveal(rec.ownerSessionID)
	}
	if restored.kind == b1TabFile {
		s.syncC1FileReveal(restored.filePath)
	}
}
