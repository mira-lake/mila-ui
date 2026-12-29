package picker

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// comboNav owns the shared popup open/filter/highlight state, keyboard
// navigation, pointer-motion hover gate, and ActiveDescendant row table for
// inline combobox pickers backed by a popupSnapshot memo.
type comboNav struct {
	c            *ui.Context
	alive        bool
	writable     bool
	openSig      *ui.Signal[bool]
	filterActive *ui.Signal[bool]
	activeID     *ui.Signal[string]
	dis          *pickerDisabled
	in           *ui.TextInputElement
	preedit      *overlay.PreeditTracker
	filtered     *ui.Memo[*popupSnapshot]
	readSelected func() string
	panel        ui.Element
	rowEls       map[string]ui.Element
	hoveredID    string
	skipNextMove bool
	vscroll      *popupScroll
	cancelScroll func()
}

func newComboNav(c *ui.Context, writable bool, readSelected func() string) *comboNav {
	return &comboNav{
		c:            c,
		alive:        true,
		writable:     writable,
		openSig:      ui.NewSignal(false).OwnedWrite(),
		filterActive: ui.NewSignal(false).OwnedWrite(),
		activeID:     ui.NewSignal("").OwnedWrite(),
		readSelected: readSelected,
	}
}

func (n *comboNav) keepOpenOnBlur(frame, panel ui.Element, keepFrame bool) bool {
	if !n.alive || !n.openSig.Peek() {
		return true
	}
	if panel.Valid() && n.panel != panel {
		return true
	}
	if n.in != nil && n.in.Valid() && ui.Untrack(n.in.Element.Focused) {
		return true
	}
	if keepFrame && frame.Valid() && ui.Untrack(frame.FocusWithin) {
		return true
	}
	return n.panel.Valid() && ui.Untrack(n.panel.FocusWithin)
}

func (n *comboNav) cleanup() {
	n.alive = false
	stopCancel(&n.cancelScroll)
	n.panel = ui.Element{}
	n.rowEls = nil
	n.hoveredID = ""
	n.in = nil
	n.preedit = nil
	n.filtered = nil
	n.dis = nil
	n.readSelected = nil
	n.vscroll = nil
}

func (n *comboNav) composing() bool {
	return (n.preedit != nil && n.preedit.Marked()) || (n.in != nil && n.in.Valid() && ui.Untrack(n.in.Composing))
}

func (n *comboNav) close() bool {
	wasOpen := n.openSig.Peek()
	stopCancel(&n.cancelScroll)
	n.openSig.Set(false)
	n.filterActive.Set(false)
	n.activeID.Set("")
	n.vscroll.reset()
	return wasOpen
}

func (n *comboNav) pinActive(id string) {
	// Let the first sample after keyboard navigation establish a new origin.
	// Keep the last known point in case the user confirms before moving.
	n.skipNextMove = true
	n.activeID.Set(id)
}

func (n *comboNav) initialHighlight(filtering bool, dir int) string {
	if n.filtered == nil || dir == 0 {
		return ""
	}
	snap := n.filtered.Peek()
	enabled := snap.enabledIDs
	if len(enabled) == 0 {
		return ""
	}
	if dir < 0 {
		return enabled[len(enabled)-1]
	}
	if !filtering && n.readSelected != nil {
		cur := ui.Untrack(n.readSelected)
		if cur != "" && snap.enabledIndex(cur) >= 0 {
			return cur
		}
	}
	return enabled[0]
}

func (n *comboNav) open(filtering bool, dir int) {
	if !n.alive || !n.writable || n.dis == nil || n.dis.Peek() || n.c.WindowHidden().Peek() {
		return
	}
	n.filterActive.Set(filtering)
	n.openSig.Set(true)
	id := n.initialHighlight(filtering, dir)
	n.pinActive(id)
	n.requestScroll(id)
}

func (n *comboNav) step(dir int) {
	if !n.openSig.Peek() {
		n.open(false, dir)
		return
	}
	if !n.alive || n.filtered == nil {
		return
	}
	snap := n.filtered.Peek()
	enabled := snap.enabledIDs
	if len(enabled) == 0 {
		n.activeID.Set("")
		return
	}
	at := snap.enabledIndex(n.activeID.Peek())
	var next int
	switch {
	case at < 0 && dir > 0:
		next = 0
	case at < 0:
		next = len(enabled) - 1
	default:
		next = min(max(at+dir, 0), len(enabled)-1)
	}
	id := enabled[next]
	n.pinActive(id)
	if !n.rowEls[id].Valid() {
		n.requestScroll(id)
	} else {
		n.vscroll.scrollRow(id, n.rowEls)
	}
}

// watchEnabled reconciles the active highlight whenever the filtered enabled
// IDs change while the popup is open.
func (n *comboNav) watchEnabled() {
	var (
		shownQuery       pickercore.Query
		suspendedID      string
		suspendedVisible bool
		pendingReveal    string
	)
	ui.AfterFrame(func() {
		if n.cancelScroll == nil {
			pendingReveal = ""
		}
	})
	ui.Watch(n.filtered.Get, func(next, prev *popupSnapshot) {
		if !n.alive || !n.openSig.Peek() {
			shownQuery = pickercore.Query{}
			suspendedID = ""
			suspendedVisible = false
			pendingReveal = ""
			return
		}
		enabled := next.enabledIDs
		cur := n.activeID.Peek()
		if next.suppressed {
			// Suspend the highlight while candidates are hidden so Enter cannot
			// confirm a stale option before filtered results recover.
			if cur != "" {
				suspendedID = cur
				el := n.rowEls[cur]
				suspendedVisible = pendingReveal == cur || (el.Valid() && !el.Shown().Empty())
				n.activeID.Set("")
			}
			return
		}
		restoring := prev != nil && prev.suppressed
		wasVisible := false
		if restoring && cur == "" && suspendedID != "" {
			cur, wasVisible = suspendedID, suspendedVisible
		}
		suspendedID, suspendedVisible = "", false
		// Status changes can hide several edits before results return.
		changed := prev == nil || !next.query.Equal(shownQuery)
		shownQuery = next.query
		if len(enabled) == 0 {
			n.activeID.Set("")
			return
		}
		valid := next.enabledIndex(cur) >= 0
		// A host query can update before the input edit callback runs.
		editing := n.filterActive.Peek() || (prev != nil && len(prev.enabledIDs) > 0 && changed && !next.query.Empty())
		resultsChanged := prev == nil || !slices.Equal(enabled, prev.enabledIDs)
		if editing && resultsChanged && (!valid || changed) {
			n.activeID.Set(enabled[0])
			if restoring && n.vscroll != nil {
				n.vscroll.force = true
			}
			pendingReveal = enabled[0]
			n.requestScroll(enabled[0])
		} else if !valid {
			n.activeID.Set("")
		} else if restoring {
			n.activeID.Set(cur)
			if wasVisible {
				if n.vscroll != nil {
					n.vscroll.force = true
				}
				pendingReveal = cur
				n.requestScroll(cur)
			}
		} else if prev != nil {
			before, _ := prev.rowIndex(cur)
			after, _ := next.rowIndex(cur)
			if el := n.rowEls[cur]; before != after && el.Valid() && !el.Shown().Empty() {
				pendingReveal = cur
				n.requestScroll(cur)
			}
		}
	})
}

func (n *comboNav) bindKeys(onEscape func(), onConfirm func(string)) {
	var escape mount.EscapePress
	n.in.Element.OnKey(func(k ui.KeyEvent) bool {
		if !n.alive || !n.writable || n.dis == nil || n.dis.Peek() {
			return false
		}
		composing := n.composing()
		switch k.Key {
		case ui.KeyDown, ui.KeyUp:
			if k.Mods != 0 {
				return false
			}
			if composing {
				return true
			}
			if k.Key == ui.KeyDown {
				n.step(1)
			} else {
				n.step(-1)
			}
			return true
		case ui.KeyEscape:
			if k.Mods != 0 {
				return false
			}
			if composing {
				return true
			}
			if n.openSig.Peek() {
				escape.Take()
				onEscape()
				return true
			}
			return false
		case ui.KeyEnter:
			if k.Mods&^ui.Shift != 0 {
				return false
			}
			if composing {
				return true
			}
			if !n.openSig.Peek() {
				return false
			}
			id := n.activeID.Peek()
			var snap *popupSnapshot
			if n.filtered != nil {
				snap = n.filtered.Peek()
			}
			if id == "" && n.filterActive.Peek() && snap != nil && !snap.suppressed && len(snap.enabledIDs) > 0 {
				id = snap.enabledIDs[0]
			}
			if id != "" && (snap == nil || !snap.suppressed && snap.enabledIndex(id) >= 0) {
				onConfirm(id)
			}
			return true
		}
		return false
	})
	escape.Bind(n.in.Element)
}

func (n *comboNav) bindActiveDescendant() {
	ui.Effect(func() {
		id := n.activeID.Get()
		open := n.openSig.Get()
		if !n.alive || n.in == nil || !n.in.Valid() {
			return
		}
		if open && id != "" {
			if row, ok := n.rowEls[id]; ok && row.Valid() {
				n.in.ActiveDescendant(row)
				return
			}
		}
		n.in.ActiveDescendant(ui.Element{})
	})
}

func (n *comboNav) bindPanel(panel ui.Element, enabled func(string) bool) {
	n.panel = panel
	n.hoveredID = ""
	n.rowEls = make(map[string]ui.Element)
	if n.in != nil && n.in.Valid() {
		n.in.Controls(panel)
	}
	var last ui.Point
	var hasLast bool
	current := func() bool { return n.alive && n.panel == panel && n.openSig.Peek() }
	panel.OnHover(func(in bool) {
		if !in && n.panel == panel {
			// The next enter may come from layout under a stationary pointer.
			hasLast = false
			n.hoveredID = ""
		}
	})
	// Pressed moves go to the captured row. Any release over the panel,
	// including cancellation, updates only the reference for the next move.
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && current() {
			last.X, last.Y = panel.LocalToWindow(ev.X, ev.Y)
			hasLast = true
		}
	})
	panel.OnPointerMove(func(x, y float32) {
		if !current() {
			return
		}
		// Row enter precedes this callback. Modifiers also replay the point,
		// with possible rounding error after a fractional panel shift.
		x, y = panel.LocalToWindow(x, y)
		moved := hasLast && !n.skipNextMove && overlay.PointerMoved(x, y, last.X, last.Y, 0.001)
		last, hasLast = ui.Point{X: x, Y: y}, true
		n.skipNextMove = false
		id := n.hoveredID
		if moved && id != "" && id != n.activeID.Peek() && (enabled == nil || enabled(id)) {
			n.activeID.Set(id)
		}
	})
	ui.OnCleanup(func() {
		if n.panel == panel {
			n.panel = ui.Element{}
			n.rowEls = nil
			n.hoveredID = ""
			if n.in != nil && n.in.Valid() {
				n.in.ActiveDescendant(ui.Element{})
			}
		}
	})
}

func (n *comboNav) bindRow(id string, item ui.Element) {
	item.OnHover(func(in bool) {
		if n.rowEls[id] != item {
			return
		}
		if in {
			n.hoveredID = id
		} else if n.hoveredID == id {
			n.hoveredID = ""
		}
	})
	if n.rowEls != nil {
		n.rowEls[id] = item
	}
	if n.openSig.Peek() && n.activeID.Peek() == id && n.in != nil && n.in.Valid() {
		n.in.ActiveDescendant(item)
	}
	ui.OnCleanup(func() {
		if n.rowEls != nil && n.rowEls[id] == item {
			delete(n.rowEls, id)
			if n.hoveredID == id {
				n.hoveredID = ""
			}
		}
	})
}

// requestScroll also handles opening before the eager rows have mounted.
func (n *comboNav) requestScroll(id string) {
	if id == "" {
		return
	}
	stopCancel(&n.cancelScroll)
	n.vscroll.request(id)
	if n.vscroll != nil && n.vscroll.active {
		return
	}
	n.cancelScroll = mount.AfterFirstLayout(func() {
		n.cancelScroll = nil
		if !n.alive || !n.openSig.Peek() || n.activeID.Peek() != id || (n.vscroll != nil && n.vscroll.active) {
			return
		}
		n.vscroll.scrollRow(id, n.rowEls)
	})
}

// A modifier change can replay the pointer over a newly opened popup.
// That first sample only establishes a baseline. A real move still takes
// effect on entry, even when the previous pointer was outside the panel.
func bindPopupPointer(c *ui.Context, panel ui.Element, move func()) {
	mods := ui.Untrack(c.Modifiers)
	var last ui.Point
	var sampled bool
	panel.OnPointerMove(func(x, y float32) {
		x, y = panel.LocalToWindow(x, y)
		moved := !sampled && c.Modifiers() == mods || sampled && overlay.PointerMoved(x, y, last.X, last.Y, 0.001)
		last, sampled = ui.Point{X: x, Y: y}, true
		if moved {
			move()
		}
	})
}
