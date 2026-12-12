package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// observe follows dialog routing. Text edits stay with the mounted form.
func (s *projectManagerState) observe() {
	if s.dialogs == nil {
		s.dialogs = ui.NewSignal(struct{}{})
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
	if s.dialogs != nil {
		s.dialogs.Notify()
	}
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
		s.records = ui.NewSignal(struct{}{})
	}
	s.records.Get()
}

func (s *projectManagerState) recordsChanged() {
	if s.records != nil {
		s.records.Notify()
	}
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

// A second button can move capture to a sibling. Only a primary release
// matching this control's press may activate it. Keyboard and accessibility
// actions do not require pointer input.
func onProjectClick(control ui.Element, action func()) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var probe ui.Element
	control.Children(func() {
		// A disabled ancestor makes this transform singular synchronously.
		probe = ui.Box().Style(style.Position(style.Absolute), style.Size(0),
			style.Disabled(style.Pose(style.Transform{SkewX: 45, SkewY: 45}))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	var primary, focused, reject bool
	control.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			reject = false
			primary = ev.Button == 0
			focused = primary && ui.Untrack(control.Focused)
		case ui.PointerCancel:
			primary, reject = false, false
		case ui.PointerRelease:
			if ev.Button == 0 {
				reject = !primary || focused && !ui.Untrack(control.Focused)
				if reject {
					// A release outside the control will not send a click.
					c.Post(func() { reject = false })
				}
			}
			primary = false
		}
	})
	control.OnClick(func() {
		if reject {
			reject = false
			return
		}
		ui.Flush()
		if !control.Valid() || !probe.Valid() || hidden.Peek() {
			return
		}
		if _, _, ok := probe.WindowToLocal(0, 0); ok {
			action()
		}
	})
}
