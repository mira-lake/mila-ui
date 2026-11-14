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
	list                 ui.ListState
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
	var ids []string
	at := -1
	for _, r := range rows {
		if r.heading != "" || r.item.Disabled {
			continue
		}
		if r.item.ID == s.active {
			at = len(ids)
		}
		ids = append(ids, r.item.ID)
	}
	if len(ids) == 0 {
		return
	}
	s.active = ids[(at+delta+len(ids))%len(ids)]
}
