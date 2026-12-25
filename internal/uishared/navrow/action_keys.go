package navrow

import (
	"cmp"
	"runtime"
	"slices"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// A focus group normally consumes a single Tab stop. Inside it the row
// needs one handler, even when its trailing content is mounted repeatedly.
// Only the native row retains that handler. The index must neither retain
// a window nor keep a detached row alive.
type actionWindow struct {
	context weak.Pointer[ui.Context]
	mu      sync.Mutex
	rows    map[uint64]weak.Pointer[rowActions]
}

// The UI thread looks up the current window while mounting an action.
var actionWindows []weak.Pointer[actionWindow]

func currentActionWindow() *actionWindow {
	c := weak.Make(ui.Current())
	n := 0
	for _, ref := range actionWindows {
		if ref.Value() != nil {
			actionWindows[n] = ref
			n++
		}
	}
	clear(actionWindows[n:])
	actionWindows = actionWindows[:n]
	for _, ref := range actionWindows {
		if w := ref.Value(); w != nil && w.context == c {
			return w
		}
	}
	w := &actionWindow{context: c, rows: make(map[uint64]weak.Pointer[rowActions])}
	actionWindows = append(actionWindows, weak.Make(w))
	return w
}

func (w *actionWindow) forget(id uint64) {
	w.mu.Lock()
	delete(w.rows, id)
	w.mu.Unlock()
}

type rowActions struct {
	row   ui.Element
	items []*rowAction
}

type rowAction struct {
	el               ui.Element
	disabled         ui.Reader[bool]
	input, returning *ui.Signal[bool]
}

func bindActionKeys(row ui.Element, a *rowAction) *rowActions {
	w, id := currentActionWindow(), row.ID()
	w.mu.Lock()
	group := w.rows[id].Value()
	first := group == nil
	if first {
		group = &rowActions{row: row}
		w.rows[id] = weak.Make(group)
		runtime.AddCleanup(group, func(rowID uint64) { w.forget(rowID) }, id)
	}
	w.mu.Unlock()
	if first {
		row.OnKey(func(k ui.KeyEvent) bool { return group.key(k) })
	}
	group.items = append(group.items, a)
	ui.OnCleanup(func() {
		n := 0
		for _, x := range group.items {
			if x != a {
				group.items[n] = x
				n++
			}
		}
		clear(group.items[n:])
		group.items = group.items[:n]
	})
	return group
}

// A native focus group falls back to the row when its remembered stop
// disappears. Finish the reverse traversal for that row only.
func (g *rowActions) resumeReverse() {
	if !g.row.Valid() || !g.row.Focused() || !g.row.FocusVisible() || ui.Current().Modifiers() != ui.Shift {
		return
	}
	g.sortItems()
	for i := len(g.items) - 1; i >= 0; i-- {
		if g.items[i].focus() || !g.row.Focused() {
			return
		}
	}
}

func (g *rowActions) sortItems() {
	if len(g.items) > 1 {
		rtl := mount.Direction(ui.Current(), g.row) == ui.RightToLeft
		slices.SortStableFunc(g.items, func(a, b *rowAction) int {
			d := cmp.Compare(a.el.LayoutBounds().X, b.el.LayoutBounds().X)
			if rtl {
				return -d
			}
			return d
		})
	}
}

// Follow displayed reading order, including an action remounted before a
// surviving sibling. Focus itself checks hidden and disabled ancestors in
// the current input turn, before the next paint.
func (g *rowActions) key(k ui.KeyEvent) bool {
	if k.Key != ui.KeyTab || k.Mods&^ui.Shift != 0 || !g.row.Valid() || len(g.items) == 0 {
		return false
	}
	g.sortItems()
	origin := g.row
	index := -1
	if !ui.Untrack(g.row.Focused) {
		index = slices.IndexFunc(g.items, func(a *rowAction) bool { return ui.Untrack(a.el.Focused) })
		if index < 0 {
			return false
		}
		origin = g.items[index].el
	}
	step := 1
	if k.Mods == ui.Shift {
		step = -1
	}
	for i := index + step; i >= 0 && i < len(g.items); i += step {
		if g.items[i].focus() || !ui.Untrack(origin.Focused) {
			return true
		}
	}
	if index < 0 {
		return false
	}
	if step < 0 {
		g.row.Focus()
		return ui.Untrack(g.row.Focused)
	}
	// The last action can disappear while focus is outside the row.
	// Let native reverse traversal pick the last available sibling.
	// Concealed actions still pass pointer events through to the row.
	for _, item := range g.items {
		item.returning.Set(true)
	}
	return false
}

func (a *rowAction) focus() bool {
	if !a.el.Valid() || a.disabled != nil && a.disabled.Peek() {
		return false
	}
	a.el.IgnoreInput(false)
	a.el.Focus()
	if ui.Untrack(a.el.Focused) {
		a.input.Set(true)
		a.returning.Set(false)
		return true
	}
	a.el.IgnoreInput(!a.input.Peek() && !a.returning.Peek())
	return false
}
