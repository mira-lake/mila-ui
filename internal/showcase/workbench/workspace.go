package workbench

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/split"
)

// Cross-pane actions can change several parts of the navigation model together.
// Read their revision in a binding for the specific value a pane displays.
func (s *State) observeWorkspace() {
	if s.workspaceRevision == nil {
		s.workspaceRevision = ui.NewSignal(uint64(0))
	}
	s.workspaceRevision.Get()
}

func (s *State) workspaceChanged() {
	if r := s.workspaceRevision; r != nil && !s.closed {
		r.Set(r.Peek() + 1)
	}
}

func (s *State) publishLayout() {
	if s.panePrefs != nil {
		s.panePrefs.Set(s.layoutPrefs)
	}
	s.workspaceChanged()
}

func (s *State) commitLayout(next split.ShellLayoutPrefs) {
	if next != s.layoutPrefs {
		s.layoutPrefs = next
		s.workspaceChanged()
	}
}

func (s *State) inSettings() bool {
	s.observeWorkspace()
	return s.activeRailID == railIDSettings
}

func (s *State) updateWorkspace() {
	s.syncHiddenProjects()
	s.projectMgr.pruneHideUndos(s.projectRecords)
	if s.prevRailID == railIDSettings && s.activeRailID != railIDSettings {
		s.settings.dismissTransient()
	}
	s.prevRailID = s.activeRailID
	if s.showArchived {
		if s.showProjects || s.projectMgr.DialogOpen && s.projectMgr.Draft.EditingID != "" || s.projectMgr.relinkOpen {
			s.leaveProjectsManager()
		}
		if s.newSession.open {
			s.closeNewSession()
		}
	}
}
