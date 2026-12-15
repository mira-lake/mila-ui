package workbench

import "github.com/egoist/mygo/ui"

// observe follows dialog routing. Text edits stay with the mounted form.
func (s *projectManagerState) observe() {
	if s.dialogs == nil {
		s.dialogs = ui.NewSignal[uint64](0)
	}
	s.dialogs.Get()
}

func (s *projectManagerState) editOwner() *ui.ScrollState {
	s.observe()
	if s.DialogOpen && s.Draft.EditingID != "" {
		return s.DialogScroll
	}
	return nil
}

func (s *projectManagerState) dialogChanged() {
	bumpRev(s.dialogs)
}

func (s *projectManagerState) observeRecords() {
	if s.observeWorkspace != nil {
		s.observeWorkspace()
		if s.workspaceChanged != nil {
			return
		}
	}
	// A standalone project manager owns its record notifications.
	if s.records == nil {
		s.records = ui.NewSignal[uint64](0)
	}
	s.records.Get()
}

func (s *projectManagerState) recordsChanged() {
	bumpRev(s.records)
	if s.workspaceChanged != nil {
		s.workspaceChanged()
	}
}

func projectList(projects *[]projectRecord) []projectRecord {
	if projects == nil {
		return nil
	}
	return *projects
}

func onProjectClick(control ui.Element, action func()) {
	wbGuardedClick(control, action)
}
