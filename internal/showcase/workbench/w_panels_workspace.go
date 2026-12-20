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

// The launcher can ask for file names before the first session is mounted.
func (s *State) panels() *c1PanelsState {
	if s.activePanels == nil {
		s.activePanels = ui.NewSignal(new(c1PanelsState))
	}
	p := s.activePanels.Peek()
	p.init()
	return p
}

// Keep buffers, revisions, reviews and Git actions with their checkout.
// Sessions in one checkout share the inspector. Preferences follow the user.
func (s *State) checkoutPanels(ctx b1ViewContext) *c1PanelsState {
	current := s.panels()
	loc := s.workspaceLocation(ctx)
	if s.checkouts == nil {
		s.checkouts = make(map[navParentKey]*c1PanelsState)
	}
	next := s.checkouts[loc.parent]
	if next == nil {
		next = current
		if s.checkouts[current.location.parent] == current {
			next = &c1PanelsState{panelPreferences: current.panelPreferences}
			next.init()
			// Follow the same relative file on the first visit to a sibling
			// worktree, using only the destination's document and revision.
			if current.location.parent.projectID == ctx.projectID {
				next.openFile(current.activeFilePath)
			}
		}
		s.checkouts[loc.parent] = next
	}
	meta := s.nav.worktreeMeta[ctx.worktreeID]
	var bases comparisonBases
	if meta != nil {
		bases = comparisonBases{local: "main", target: meta.baseRef, remote: meta.hasRemote}
		if project, ok := findProjectRecord(s.projectRecords, ctx.projectID); ok {
			bases.local = projectDefaultBranchOnNode(*project, loc.node)
		}
	}
	next.setLocation(loc, meta, bases)
	return next
}

func (s *State) selectPanels(ctx b1ViewContext) {
	if next := s.checkoutPanels(ctx); next != s.activePanels.Peek() {
		s.activePanels.Set(next)
	}
}

func (s *State) isActivePanels(p *c1PanelsState) bool {
	return !s.closed && s.activePanels != nil && s.activePanels.Peek() == p
}

func (s *State) retirePanels(key navParentKey) {
	if p := s.checkouts[key]; p != nil {
		delete(s.checkouts, key)
		if s.activePanels.Peek() == p {
			// Removal can happen in the project manager, before any
			// replacement session has been selected.
			s.activePanels.Set(&c1PanelsState{panelPreferences: p.panelPreferences})
		}
		p.close()
	}
}

func (s *State) closePanels() {
	if s.activePanels == nil {
		return
	}
	current := s.activePanels.Peek()
	// The shell can still receive the release of a pressed button after
	// Close. Retire the entire panel and its transient input trees together.
	s.activePanels.Set(nil)
	current.close()
	for _, p := range s.checkouts {
		if p != current {
			p.close()
		}
	}
	s.checkouts = nil
	s.activePanels = nil
}
