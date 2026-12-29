package commandpalette

import (
	"strings"
	"unicode"
	"unicode/utf8"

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
	layoutHash  uint64
}

// itemLayoutHash fingerprints fields that can change row height when Detail
// wraps, without retaining pointers into caller slices or aliasing in-place edits.
func itemLayoutHash(it *Item) uint64 {
	if it.Detail == "" {
		return 0
	}
	const offset, prime uint64 = 14695981039346656037, 1099511628211
	h := offset
	mix := func(s string) {
		for i := range len(s) {
			h ^= uint64(s[i])
			h *= prime
		}
		h ^= 0xff
		h *= prime
	}
	mix(it.Detail)
	mix(it.Label)
	mix(it.Meta)
	for _, k := range it.Shortcut {
		mix(k)
	}
	if h == 0 {
		return 1
	}
	return h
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
	partial      map[string][]searchmatch.SpanRange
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
	appendItem := func(i int) {
		item := &items[i]
		if item.Group != group {
			group = item.Group
			if group != "" {
				p.rows = append(p.rows, row{id: item.ID, heading: group})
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
		p.byID[item.ID] = len(p.rows)
		p.rows = append(p.rows, row{id: item.ID, item: itemIdx, layoutHash: itemLayoutHash(item)})
		p.hasIcons = p.hasIcons || item.Icon != nil
	}
	var partial []int
	han := strings.TrimSpace(query)
	if direct || !hanQuery(han) {
		han = ""
	}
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
				ranges := hanGap(item.Label, han)
				if ranges == nil {
					continue
				}
				if p.partial == nil {
					p.partial = make(map[string][]searchmatch.SpanRange)
				}
				p.partial[id] = ranges
				partial = append(partial, i)
				continue
			}
		}
		appendItem(i)
	}
	// Preserve host order within each tier and keep literal hits first.
	for _, i := range partial {
		appendItem(i)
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

// Only a single Han token can omit a short modifier in the label.
// Two-character searches would otherwise match unrelated compounds.
func hanQuery(q string) bool {
	n := 0
	for _, r := range q {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
		n++
	}
	return n >= 3
}

func hanGap(label, query string) []searchmatch.SpanRange {
	if query == "" || len(label) <= len(query) {
		return nil
	}
	first, _ := utf8.DecodeRuneInString(query)
	for start, r := range label {
		if r != first {
			continue
		}
		// A gap inside a repeated run can always be shifted to the first mismatch.
		split := 0
		for split < len(query) && start+split < len(label) {
			a, n := utf8.DecodeRuneInString(query[split:])
			b, _ := utf8.DecodeRuneInString(label[start+split:])
			if a != b {
				break
			}
			split += n
		}
		if split == len(query) {
			continue
		}
		end := start + split
		tail := end
		for range 2 {
			ch, n := utf8.DecodeRuneInString(label[tail:])
			if !unicode.Is(unicode.Han, ch) {
				break
			}
			tail += n
			if strings.HasPrefix(label[tail:], query[split:]) {
				return []searchmatch.SpanRange{{Start: start, End: end}, {Start: tail, End: tail + len(query) - split}}
			}
		}
	}
	return nil
}
