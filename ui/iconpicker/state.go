package iconpicker

import (
	"slices"
	"strconv"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

// State retains presentation for one picker in one window. Query and Category
// filter the candidates independently of the selected icon. An empty Category
// includes every group. Picker initializes nil signals on mount. Keep their
// identities stable for the lifetime of the state.
type State struct {
	// Open controls whether the picker popover is open.
	Open *ui.Signal[bool]
	// Query holds the live search text filtering the candidate grid.
	Query *ui.Signal[string]
	// Category holds the optional stable category ID filter (empty shows all).
	Category *ui.Signal[string]
	owner    weak.Pointer[ui.Signal[string]]
	active   string
	reset    *ui.Signal[uint64]
}

// NewState returns a closed picker state with initialized signals.
func NewState() *State {
	st := &State{}
	st.bind(nil)
	return st
}

func (st *State) bind(value *ui.Signal[string]) {
	// Retain browsing position across remounts without retaining the field.
	if owner := weak.Make(value); st.owner != owner {
		st.owner = owner
		st.active = ""
	}

	if st.reset == nil {
		st.reset = ui.NewSignal(uint64(0))
	}
	if st.Open == nil {
		st.Open = ui.NewSignal(false)
	}
	if st.Query == nil {
		st.Query = ui.NewSignal("")
	}
	if st.Category == nil {
		st.Category = ui.NewSignal("")
	}
}

func (st *State) dismiss() {
	if st != nil && st.Open != nil {
		st.Open.Set(false)
	}
}

// Dismiss closes the picker popover and clears transient highlight tracking
// while keeping the picker state reusable. Safe on a nil receiver and
// idempotent.
func (st *State) Dismiss() {
	if st == nil {
		return
	}
	st.active = ""
	st.dismiss()
	if st.reset != nil {
		st.reset.Set(st.reset.Peek() + 1)
	}
}

// Rows contain just the display data needed by mounted cells. Keeping them
// comparable lets the list reuse unchanged rows even across catalog swaps.
type iconRow struct {
	names   [maxColumns]string
	columns int
	group   int
	heading string
	other   bool
}

func (r iconRow) header() bool { return r.heading != "" }

func (r iconRow) key() string {
	return keyutil.HashKey("icon-row-", strconv.Itoa(r.group), r.names[0])
}

type iconGroup struct {
	index, start, end int
}

type candidates struct {
	catalog   *Catalog
	positions []int // One-based filtered positions by catalog index. Zero means absent.
	names     []string
	groups    []iconGroup
}

type gridData struct {
	*candidates
	rows     []iconRow
	rowKeys  []string
	byKey    map[string]int
	itemRows []int
	rowStart []int
}

func (g *gridData) index(name string) int {
	i, ok := g.catalog.index[name]
	if !ok {
		return -1
	}
	return g.positions[i] - 1
}

func filterIcons(cat *Catalog, q searchmatch.Query, category string) *candidates {
	g := &candidates{catalog: cat, positions: make([]int, len(cat.entries))}
	if category == "" && q.Empty() {
		g.names = make([]string, 0, len(cat.entries))
	}
	for group, members := range cat.members {
		start := len(g.names)
		for _, i := range members {
			e := cat.entries[i]
			if category != "" && !slices.Contains(e.Categories, category) &&
				!(category == otherCategoryID && len(e.Categories) == 0) {
				continue
			}
			if !q.Empty() && !q.MatchAll(cat.search[i]) {
				continue
			}
			g.names = append(g.names, e.Name)
			g.positions[i] = len(g.names)
		}
		if len(g.names) > start {
			g.groups = append(g.groups, iconGroup{group, start, len(g.names)})
		}
	}
	return g
}

func (c *candidates) layout(columns int) *gridData {
	n := len(c.groups)
	for _, group := range c.groups {
		n += (group.end - group.start + columns - 1) / columns
	}
	g := &gridData{
		candidates: c,
		rows:       make([]iconRow, 0, n),
		rowStart:   make([]int, 0, n),
		itemRows:   make([]int, len(c.names)),
	}
	for _, group := range c.groups {
		h := c.catalog.categories[group.index]
		g.rows = append(g.rows, iconRow{group: group.index, heading: h.Label, other: c.catalog.derivedOther && h.ID == otherCategoryID})
		g.rowStart = append(g.rowStart, group.start)
		for start := group.start; start < group.end; start += columns {
			row := iconRow{columns: columns}
			for i := start; i < min(start+columns, group.end); i++ {
				row.names[i-start] = c.names[i]
				g.itemRows[i] = len(g.rows)
			}
			g.rows = append(g.rows, row)
			g.rowStart = append(g.rowStart, start)
		}
	}
	g.rowKeys = make([]string, len(g.rows))
	g.byKey = make(map[string]int, len(g.rows))
	for i, row := range g.rows {
		k := row.key()
		g.rowKeys[i], g.byKey[k] = k, i
	}
	return g
}

func (g *gridData) vertical(at, delta int) int {
	if at < 0 {
		return 0
	}
	row := g.itemRows[at]
	column := at - g.rowStart[row]
	for r := row + delta; r >= 0 && r < len(g.rows); r += delta {
		if !g.rows[r].header() {
			end := len(g.names)
			if r+1 < len(g.rows) {
				end = g.rowStart[r+1]
			}
			return min(g.rowStart[r]+column, end-1)
		}
	}
	return at
}
