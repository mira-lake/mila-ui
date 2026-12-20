package workbench

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// The checkout's base may be a branch on another node. Keep it available
// alongside the project's local default and its optional remote counterpart.
type comparisonBases struct {
	local, target string
	remote        bool
}

func (b comparisonBases) choices() []string {
	refs := make([]string, 1, 3)
	refs[0] = b.local
	if b.remote {
		refs = append(refs, "origin/"+b.local)
	}
	if b.target != "" && !slices.Contains(refs, b.target) {
		refs = append(refs, b.target)
	}
	return refs
}

func (s *State) panelSelection() *ui.Signal[*c1PanelsState] {
	if s.activePanels == nil {
		s.activePanels = ui.NewSignal[*c1PanelsState](nil)
	}
	return s.activePanels
}

func (s *State) panels() *c1PanelsState {
	if s.activePanels == nil {
		return nil
	}
	return s.activePanels.Peek()
}

// Only selecting a checkout creates its editor and inspector. A worktree
// outside the visible sidebar may not have had its metadata requested yet.
func (s *State) selectPanels(ctx b1ViewContext) {
	key := ctx.parentKey()
	meta := s.nav.worktreeMeta[key]
	if meta == nil && key.worktreeID != "" {
		if wt := s.nav.findWorktree(key); wt != nil {
			meta = s.nav.ensureWorktreeMeta(key.projectID, *wt)
		}
	}
	loc := s.workspaceLocation(ctx)
	var bases comparisonBases
	if meta != nil {
		bases = comparisonBases{local: "main", target: meta.baseRef, remote: meta.hasRemote}
		if project, ok := findProjectRecord(s.projectRecords, ctx.projectID); ok {
			bases.local = projectDefaultBranchOnNode(*project, loc.node)
		}
	}
	if p := s.checkouts[key]; p != nil {
		p.updateLocation(loc, bases)
		s.panelSelection().Set(p)
		return
	}

	p := newPanelState(&s.panelPrefs)
	p.location = loc
	if ctx.projectID != "" {
		p.worktree = meta
		p.setBases(bases)
		p.loadSampleWorkspace()
		// Follow the same relative file on the first visit to a sibling
		// worktree, using only the destination's document and revision.
		if current := s.panels(); current != nil && current.location.parent.projectID == ctx.projectID {
			p.openFile(current.activeFilePath)
		}
	}
	if s.checkouts == nil {
		s.checkouts = make(map[navParentKey]*c1PanelsState)
	}
	s.checkouts[key] = p
	s.panelSelection().Set(p)
}

func (p *c1PanelsState) setBases(bases comparisonBases) {
	p.bases = bases
	p.overview.Base = bases.target
	if p.overview.Base == "" {
		p.overview.Base = bases.local
	}
}

// A rename or relink changes the labels and root path, not the open documents.
func (p *c1PanelsState) updateLocation(loc workspaceLocation, bases comparisonBases) {
	if p.location == loc && p.bases == bases {
		return
	}
	prev := p.location
	p.location = loc
	if p.bases != bases {
		p.setBases(bases)
	}
	if loc.directory != prev.directory {
		p.filesChanged()
	}
	p.changesChanged()
	p.gitChanged()
}

func (s *State) isActivePanels(p *c1PanelsState) bool {
	return !s.closed && p != nil && s.panels() == p
}

// A clean Git status can still hide edits in a retained tab, an inspector
// draft or a stash. Unvisited checkouts cannot hold any of these.
func (p *c1PanelsState) detachReason(locale string) string {
	if p == nil {
		return ""
	}
	p.gitRev.Get()
	for _, path := range p.filePaths() {
		if reason := p.draftBlockReason(locale, path); reason != "" {
			return reason
		}
	}
	if p.worktree != nil && len(p.worktree.stashes) != 0 {
		return wbText(locale, "请先恢复收起的改动", "Restore stashed changes first")
	}
	return ""
}

// Initializing Git keeps the folder's saved files and open documents. Move
// the same checkout to its primary worktree instead of seeding a new one.
func (s *State) attachFolderGit(key navParentKey, branch string) {
	folder := navParentKey{projectID: key.projectID}
	if p := s.checkouts[folder]; p != nil {
		delete(s.checkouts, folder)
		p.location.parent, p.location.branch = key, branch
		p.worktree = s.nav.worktreeMeta[key]
		p.selectHead()
		s.checkouts[key] = p
	}
}

func (s *State) retirePanels(key navParentKey) {
	if p := s.checkouts[key]; p != nil {
		delete(s.checkouts, key)
		if s.panels() == p {
			s.activePanels.Set(nil)
		}
		p.close()
	}
}

func (s *State) closePanels() {
	// Retire transient input trees before a pending press can be released.
	if s.activePanels != nil {
		s.activePanels.Set(nil)
		s.activePanels = nil
	}
	for _, p := range s.checkouts {
		p.close()
	}
	s.checkouts = nil
}
