package iconpicker

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// State retains presentation for one keyed instance and window. Query and
// Category may be set by the host; neither changes the authoritative value.
// Keep it outside the view. Zero value is ready to use.
type State struct {
	Open                   bool
	Query, Category        string
	grid                   ui.GridState
	trigger, search, panel ui.Handle
	cursor                 int
	active                 string
	reveal                 int
	results                []int
	catalog                *Catalog
	query, category        string
	shown, hadFocus        bool
}

func (s *State) reconcile(cat *Catalog) {
	if s.catalog == cat && s.query == s.Query && s.category == s.Category {
		return
	}
	s.catalog = cat
	s.query = s.Query
	s.category = s.Category
	s.results = s.results[:0]
	words := strings.Fields(strings.ToLower(s.Query))
	for i, e := range cat.entries {
		if s.Category != "" && !slices.Contains(e.Categories, s.Category) {
			continue
		}
		hay := cat.search[i]
		matched := true
		for _, word := range words {
			if !strings.Contains(hay, word) {
				matched = false
				break
			}
		}
		if matched {
			s.results = append(s.results, i)
		}
	}
	s.cursor = -1
	for j, i := range s.results {
		if cat.entries[i].Name == s.active {
			s.cursor = j
			break
		}
	}
	s.grid.ScrollTo(0, ui.Start)
}
