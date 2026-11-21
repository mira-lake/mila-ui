package commandpalette

import "github.com/egoist/mygo/ui"

// State retains one palette's current query, selection and scroll per window.
// Query survives dismissal. Clear it explicitly when a new opening should start
// blank. Keep State on the host model; do not share it between windows.
type State struct {
	Open                 bool
	Query                string
	active, query, shown string
	wasOpen              bool
	compositionEnter     bool
	list                 ui.ListState
	seen                 map[string]struct{}
}

func (s *State) dismiss() {
	s.Open = false
	s.wasOpen = false
	s.active, s.query, s.shown = "", "", ""
	s.compositionEnter = false
	s.list = ui.ListState{}
	s.seen = nil
}

type row struct {
	item    Item
	heading string
}

func (s *State) reconcile(rows []row, changed bool) {
	if !changed {
		for _, r := range rows {
			if r.heading == "" && r.item.ID == s.active && !r.item.Disabled {
				return
			}
		}
	}
	s.active = ""
	for _, r := range rows {
		if r.heading == "" && !r.item.Disabled {
			s.active = r.item.ID
			return
		}
	}
}

func (s *State) move(rows []row, delta int) {
	first, last := "", ""
	found := false
	for _, r := range rows {
		if r.heading != "" || r.item.Disabled {
			continue
		}
		id := r.item.ID
		if found && delta > 0 {
			s.active = id
			return
		}
		if id == s.active {
			if delta < 0 && last != "" {
				s.active = last
				return
			}
			found = true
		}
		if first == "" {
			first = id
		}
		last = id
	}
	if delta < 0 {
		s.active = last
	} else {
		s.active = first
	}
}
