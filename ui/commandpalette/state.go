package commandpalette

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

// State holds one palette's presentation. Query and Scope survive dismissal.
// The zero value initializes on mount. Do not share a State between windows.
type State struct {
	// Open tracks whether the command palette modal is open; initialized lazily on mount if nil.
	Open *ui.Signal[bool]
	// Query holds the current search text and persists across dismissals; initialized lazily if nil.
	Query *ui.Signal[string]
	// Scope holds the active Scope.ID and persists across dismissals; initialized lazily if nil.
	Scope *ui.Signal[string]
}

// NewState initializes the signals for use before mount.
func NewState() *State {
	p := &State{}
	p.init()
	return p
}

func (p *State) init() {
	if p.Open == nil {
		p.Open = ui.NewSignal(false)
	}
	if p.Query == nil {
		p.Query = ui.NewSignal("")
	}
	if p.Scope == nil {
		p.Scope = ui.NewSignal("")
	}
}

type row struct {
	id, heading string
	item        int
}

type projection struct {
	query, scope string
	items        []Item
	rows         []row
	rowKeys      []string
	byKey        map[string]int
	byID         map[string]int
	match        searchmatch.Query
	hasIcons     bool
}

// String returns the compact key shown in the automation tree.
func (r row) String() string {
	return keyutil.HashKey("palette-row-", r.id, r.heading)
}

func project(items []Item, query, scope string, prepared bool) *projection {
	p := &projection{query: query, scope: scope}
	p.match = searchmatch.Compile(query, searchmatch.ModeTokens)
	if len(items) == 0 {
		return p
	}
	direct := prepared || scope == "" && p.match.Empty()
	var seen map[string]struct{}
	if direct {
		p.items = items
		p.byID = make(map[string]int, len(items))
		p.rows = make([]row, 0, len(items))
	} else {
		seen = make(map[string]struct{}, len(items))
	}
	group := ""
	for i := range items {
		item := &items[i]
		id := item.ID
		if id == "" {
			continue
		}
		if direct {
			if _, dup := p.byID[id]; dup {
				continue
			}
		} else {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}

			if scope != "" && item.Scope != scope {
				continue
			}
			if !p.match.Empty() && !p.match.MatchAllFields(item.Label, id, item.Detail, item.Keywords, item.Meta) {
				continue
			}
		}
		if item.Group != group {
			group = item.Group
			if group != "" {
				p.rows = append(p.rows, row{id: id, heading: group})
			}
		}
		if p.byID == nil {
			p.byID = make(map[string]int)
		}
		itemIdx := i
		if !direct {
			itemIdx = len(p.items)
			p.items = append(p.items, *item)
		}
		p.byID[id] = len(p.rows)
		p.rows = append(p.rows, row{id: id, item: itemIdx})
		p.hasIcons = p.hasIcons || item.Icon != nil
	}
	if len(p.rows) == 0 {
		return p
	}
	p.rowKeys = make([]string, len(p.rows))
	p.byKey = make(map[string]int, len(p.rows))
	for i, r := range p.rows {
		key := r.String()
		p.rowKeys[i], p.byKey[key] = key, i
	}
	return p
}

func (p *projection) selectable(id string) bool {
	i, ok := p.byID[id]
	return ok && !p.items[p.rows[i].item].Disabled
}

func (p *projection) item(id string) Item {
	if i, ok := p.byID[id]; ok {
		return p.items[p.rows[i].item]
	}
	return Item{Disabled: true}
}

func (p *projection) next(id string, delta int) string {
	i, ok := p.byID[id]
	if !ok {
		i = -1
		if delta < 0 {
			i = 0
		}
	}
	for range p.rows {
		i = (i + delta + len(p.rows)) % len(p.rows)
		r := p.rows[i]
		if r.heading == "" && !p.items[r.item].Disabled {
			return r.id
		}
	}
	return ""
}
