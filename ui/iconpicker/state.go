package iconpicker

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// State retains presentation for one keyed instance and window. Query and the
// optional host-controlled Category filter never change the authoritative value.
// Empty Category browses all groups. Keep State outside the view.
// The zero value is ready to use.
type State struct {
	Open                   bool
	Query, Category        string
	trigger, search, panel ui.Handle
	active, displayValue   string
	shown, hadFocus        bool
	catalogGrid
}

type catalogGrid struct {
	catalog         *Catalog
	query, category string
	results         []int
	groups          []groupRange
	rows            []iconRow
	itemRows        []int
	columns, cursor int
	reveal          bool
	list            ui.ListState
}

type groupRange struct{ group, from, to int }
type iconRow struct {
	group, from, to int
	header          bool
}
type rowKey struct {
	group, first string
	header       bool
}

func (s *State) dismiss() {
	s.Open, s.shown, s.hadFocus = false, false, false
}

// displayName keeps text handed to the native field independent of host storage.
func (s *State) displayName(value string) string {
	if s.displayValue != value {
		s.displayValue = canonicalName(value)
		if s.displayValue == "" {
			s.displayValue = strings.Clone(value)
		}
	}
	return s.displayValue
}

func (s *State) reconcile(cat *Catalog) {
	if s.catalog == cat && s.query == s.Query && s.category == s.Category {
		return
	}
	s.catalog = cat
	s.query = s.Query
	s.category = s.Category
	s.results = s.results[:0]
	s.groups = s.groups[:0]
	words := strings.Fields(strings.ToLower(s.Query))
	for group, members := range cat.members {
		from := len(s.results)
		for _, i := range members {
			e := cat.entries[i]
			if s.Category != "" && !slices.Contains(e.Categories, s.Category) &&
				!(s.Category == otherCategoryID && len(e.Categories) == 0) {
				continue
			}
			matched := true
			for _, word := range words {
				if !strings.Contains(cat.search[i], word) {
					matched = false
					break
				}
			}
			if matched {
				s.results = append(s.results, i)
			}
		}
		if len(s.results) > from {
			s.groups = append(s.groups, groupRange{group, from, len(s.results)})
		}
	}
	s.cursor = -1
	for j, i := range s.results {
		if cat.entries[i].Name == s.active {
			s.cursor = j
			break
		}
	}
	s.columns = 0 // Rebuild only the current query's row projection.
	s.list.ScrollTo(0, ui.Start)
}

func (s *State) layout(columns int) {
	if s.columns == columns {
		return
	}
	s.columns = columns
	s.rows = s.rows[:0]
	s.itemRows = slices.Grow(s.itemRows[:0], len(s.results))[:len(s.results)]
	for _, g := range s.groups {
		s.rows = append(s.rows, iconRow{group: g.group, header: true})
		for from := g.from; from < g.to; from += columns {
			to := min(from+columns, g.to)
			for i := from; i < to; i++ {
				s.itemRows[i] = len(s.rows)
			}
			s.rows = append(s.rows, iconRow{group: g.group, from: from, to: to})
		}
	}
	if s.cursor >= 0 {
		s.reveal = true
	}
}

func (s *State) highlight(c *ui.Context, at int) {
	if len(s.results) == 0 {
		return
	}
	s.cursor = max(0, min(at, len(s.results)-1))
	s.active = s.catalog.entries[s.results[s.cursor]].Name
	s.list.ScrollIntoView(s.itemRows[s.cursor])
	s.list.Focus(c)
}

func (s *State) vertical(delta int) int {
	if s.cursor < 0 {
		return 0
	}
	row := s.itemRows[s.cursor]
	column := s.cursor - s.rows[row].from
	for r := row + delta; r >= 0 && r < len(s.rows); r += delta {
		if !s.rows[r].header {
			return min(s.rows[r].from+column, s.rows[r].to-1)
		}
	}
	return s.cursor
}
