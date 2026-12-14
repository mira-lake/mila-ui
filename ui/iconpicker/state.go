package iconpicker

import (
	"slices"
	"strconv"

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
	active   string
}

// NewState returns a closed picker state with initialized signals.
func NewState() *State {
	st := &State{}
	st.init()
	return st
}

func (st *State) init() {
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

// Dismiss closes the picker popover and clears transient highlight tracking.
func (st *State) Dismiss() {
	if st == nil {
		return
	}
	st.active = ""
	st.dismiss()
}

// Close closes the picker popover and releases transient presentation state.
func (st *State) Close() {
	st.Dismiss()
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

func (r iconRow) signature() string {
	if r == (iconRow{}) {
		return ""
	}
	if r.header() {
		otherFlag := "0"
		if r.other {
			otherFlag = "1"
		}
		return keyutil.HashKey("icon-hdr-", strconv.Itoa(r.group), otherFlag, r.heading)
	}
	parts := make([]string, 0, r.columns+2)
	parts = append(parts, "icon-cells-", strconv.Itoa(r.columns))
	for _, name := range r.names[:r.columns] {
		parts = append(parts, name)
	}
	return keyutil.HashKey("icon-sig-", parts...)
}

type gridData struct {
	catalog   *Catalog
	positions []int // One-based filtered positions by catalog index. Zero means absent.
	rows      []iconRow
	rowKeys   []string
	byKey     map[string]int
	names     []string
	itemRows  []int
	rowStart  []int
}

func (g *gridData) index(name string) int {
	i, ok := g.catalog.index[name]
	if !ok {
		return -1
	}
	return g.positions[i] - 1
}

func project(cat *Catalog, query, category string, columns int) *gridData {
	g := &gridData{catalog: cat, positions: make([]int, len(cat.entries))}
	q := searchmatch.Compile(query, searchmatch.ModeTokens)
	for group, members := range cat.members {
		count := 0
		for _, i := range members {
			e := cat.entries[i]
			if category != "" && !slices.Contains(e.Categories, category) &&
				!(category == otherCategoryID && len(e.Categories) == 0) {
				continue
			}
			if !q.Empty() && !q.MatchAll(cat.search[i]) {
				continue
			}
			if count == 0 {
				h := cat.categories[group]
				g.rows = append(g.rows, iconRow{group: group, heading: h.Label, other: cat.derivedOther && h.ID == otherCategoryID})
				g.rowStart = append(g.rowStart, len(g.names))
			}
			if count%columns == 0 {
				g.rows = append(g.rows, iconRow{columns: columns})
				g.rowStart = append(g.rowStart, len(g.names))
			}
			row := len(g.rows) - 1
			g.rows[row].names[count%columns] = e.Name
			g.names = append(g.names, e.Name)
			g.positions[i] = len(g.names)
			g.itemRows = append(g.itemRows, row)
			count++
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
