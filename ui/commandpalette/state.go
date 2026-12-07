package commandpalette

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

var nextPaletteKeyToken atomic.Uint64

// State retains one palette's current query, selected scope, highlight, and
// scroll per window. Query and Scope survive dismissal; clear them explicitly
// when a new opening should start from defaults. Keep State on the host model;
// do not share it between windows.
type State struct {
	Open  bool
	Query string
	// Scope holds the active [Scope.ID] when [Options.Scopes] is configured.
	// The empty string selects the "All" scope.
	Scope string

	active, query, scope, shown string
	wasOpen                     bool
	list                        ui.ListState
	filter                      filterCache
	keyToken                    uint64
}

func (s *State) dialogKey() string {
	if s.keyToken == 0 {
		s.keyToken = nextPaletteKeyToken.Add(1)
	}
	return "palette-dialog-" + strconv.FormatUint(s.keyToken, 10)
}

func (s *State) dismiss() {
	s.Open = false
	s.wasOpen = false
	s.active, s.query, s.scope, s.shown = "", "", "", ""
	s.list = ui.ListState{}
	s.filter = filterCache{}
}

type row struct {
	index   int
	heading string
}

func (r row) choice(items []Item) string {
	if r.heading != "" || items[r.index].Disabled {
		return ""
	}
	return items[r.index].ID
}

// The cache holds filter inputs and row positions. Rendering, navigation and
// activation read the host's items for this build.
type filterCache struct {
	query    string
	scope    string
	compiled searchmatch.Query
	inputs   []filterInput
	result   projection
}

type filterInput struct {
	filterKey
	searchText string
}

type filterKey struct {
	id, group, scope, label, detail, keywords, meta string
}

type projection struct {
	rows     []row
	byID     map[string]int // Row index, or -1 if the first item with this ID was filtered out.
	hasIcons bool
}

func (f *filterCache) updateInputs(items []Item, query, scope string) bool {
	changed := f.query != query || f.scope != scope
	f.query = query
	f.scope = scope
	if len(f.inputs) != len(items) {
		f.inputs = make([]filterInput, len(items))
		changed = true
	}
	for i := range items {
		item := &items[i]
		key := filterKey{id: item.ID, group: item.Group}
		if scope != "" {
			key.scope = item.Scope
		}
		if query != "" {
			key.label, key.detail = item.Label, item.Detail
			key.keywords, key.meta = item.Keywords, item.Meta
		}
		if key != f.inputs[i].filterKey {
			f.inputs[i] = filterInput{filterKey: key}
			changed = true
		}
	}
	return changed
}

func (s *State) project(items []Item, prepared bool, scope string) projection {
	query := s.Query
	if prepared {
		query = ""
		scope = ""
	}
	if !s.filter.updateInputs(items, query, scope) {
		return s.filter.result
	}
	compiled := searchmatch.Compile(query, searchmatch.ModeTokens)
	s.filter.compiled = compiled
	p := projection{byID: make(map[string]int, len(items))}
	group := ""
	for i := range s.filter.inputs {
		input := &s.filter.inputs[i]
		if input.id == "" {
			continue
		}
		if _, seen := p.byID[input.id]; seen {
			continue
		}
		if scope != "" && input.scope != scope {
			p.byID[input.id] = -1
			continue
		}
		if !compiled.Empty() && !input.matches(compiled) {
			p.byID[input.id] = -1
			continue
		}
		if input.group != group {
			group = input.group
			if group != "" {
				p.rows = append(p.rows, row{heading: group})
			}
		}
		p.byID[input.id] = len(p.rows)
		p.rows = append(p.rows, row{index: i})
		if items[i].Icon != nil {
			p.hasIcons = true
		}
	}
	s.filter.result = p
	return p
}

func (input *filterInput) matches(q searchmatch.Query) bool {
	if input.searchText == "" {
		input.searchText = input.label + " " + input.id + " " + input.detail + " " + input.keywords + " " + input.meta
	}
	return q.MatchAll(input.searchText)
}

func (p projection) selectableRow(items []Item, id string) int {
	if i, ok := p.byID[id]; ok && i >= 0 && p.rows[i].choice(items) == id {
		return i
	}
	return -1
}

func (s *State) reconcile(items []Item, p projection, changed bool) int {
	if !changed {
		if i := p.selectableRow(items, s.active); i >= 0 {
			return i
		}
	}
	for i, r := range p.rows {
		if id := r.choice(items); id != "" {
			s.active = id
			return i
		}
	}
	s.active = ""
	return -1
}

func (s *State) move(items []Item, p projection, delta int) {
	i, ok := p.byID[s.active]
	if !ok || i < 0 {
		return
	}
	for range p.rows {
		i = (i + delta + len(p.rows)) % len(p.rows)
		if id := p.rows[i].choice(items); id != "" {
			s.active = id
			return
		}
	}
	s.active = ""
}
