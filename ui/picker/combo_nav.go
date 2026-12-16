package picker

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	ptrGate      overlay.PointerMotionGate
	vscroll      *multiVirtualScroll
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

func (n *comboNav) cleanup() {
	n.alive = false
	n.panel = ui.Element{}
	n.rowEls = nil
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
	n.openSig.Set(false)
	n.filterActive.Set(false)
	n.activeID.Set("")
	n.vscroll.reset()
	return wasOpen
}

func (n *comboNav) pinActive(id string) {
	n.ptrGate.Reset()
	n.activeID.Set(id)
}

func (n *comboNav) initialHighlight(filtering bool, dir int) string {
	if n.filtered == nil || dir == 0 {
		return ""
	}
	enabled := n.filtered.Peek().enabledIDs
	if len(enabled) == 0 {
		return ""
	}
	if dir < 0 {
		return enabled[len(enabled)-1]
	}
	if !filtering && n.readSelected != nil {
		cur := ui.Untrack(n.readSelected)
		if cur != "" && slices.Contains(enabled, cur) {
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
	n.ptrGate.Reset()
	n.openSig.Set(true)
	id := n.initialHighlight(filtering, dir)
	n.activeID.Set(id)
	n.vscroll.request(id)
}

func (n *comboNav) step(dir int) {
	if !n.openSig.Peek() {
		n.open(false, dir)
		return
	}
	if !n.alive || n.filtered == nil {
		return
	}
	enabled := n.filtered.Peek().enabledIDs
	if len(enabled) == 0 {
		n.activeID.Set("")
		return
	}
	at := slices.Index(enabled, n.activeID.Peek())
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
	n.vscroll.scrollRow(id, n.rowEls)
}

// watchEnabled reconciles the active highlight whenever the filtered enabled
// IDs change while the popup is open.
func (n *comboNav) watchEnabled() {
	readers.WatchFunc(func() []string {
		if !n.alive || !n.openSig.Get() || n.filtered == nil {
			return nil
		}
		return n.filtered.Get().enabledIDs
	}, func(enabled, _ []string) {
		if !n.alive || !n.openSig.Peek() {
			return
		}
		cur := n.activeID.Peek()
		if len(enabled) == 0 {
			if cur != "" {
				n.activeID.Set("")
			}
			return
		}
		if n.filterActive.Peek() {
			n.activeID.Set(enabled[0])
			n.vscroll.request(enabled[0])
		} else if cur != "" && !slices.Contains(enabled, cur) {
			n.activeID.Set("")
		}
	}, slices.Equal)
}

func (n *comboNav) bindKeys(onEscape func(), onConfirm func(string)) {
	n.in.Element.OnKey(func(k ui.KeyEvent) bool {
		if !n.alive || !n.writable || n.dis == nil || n.dis.Peek() {
			return false
		}
		composing := n.composing()
		switch k.Key {
		case ui.KeyDown, ui.KeyUp:
			if k.Mods != 0 || composing {
				return false
			}
			if k.Key == ui.KeyDown {
				n.step(1)
			} else {
				n.step(-1)
			}
			return true
		case ui.KeyEscape:
			if k.Mods != 0 || composing {
				return false
			}
			if n.openSig.Peek() {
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
			if id == "" && n.filterActive.Peek() && n.filtered != nil {
				if enabled := n.filtered.Peek().enabledIDs; len(enabled) > 0 {
					id = enabled[0]
				}
			}
			if id != "" {
				onConfirm(id)
			}
			return true
		}
		return false
	})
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

func (n *comboNav) bindPanel(panel ui.Element) {
	n.panel = panel
	n.rowEls = make(map[string]ui.Element)
	if n.in != nil && n.in.Valid() {
		n.in.Controls(panel)
	}
	panel.OnPointerMove(func(x, y float32) {
		n.ptrGate.MoveWithin(x, y, 0)
	})
	ui.OnCleanup(func() {
		if n.panel == panel {
			n.panel = ui.Element{}
			n.rowEls = nil
			if n.in != nil && n.in.Valid() {
				n.in.ActiveDescendant(ui.Element{})
			}
		}
	})
}

func (n *comboNav) bindRow(id string, item ui.Element) {
	if n.rowEls != nil {
		n.rowEls[id] = item
	}
	if n.openSig.Peek() && n.activeID.Peek() == id && n.in != nil && n.in.Valid() {
		n.in.ActiveDescendant(item)
	}
	ui.OnCleanup(func() {
		if n.rowEls != nil && n.rowEls[id] == item {
			delete(n.rowEls, id)
		}
	})
}

func (n *comboNav) canHover() bool {
	return n.alive && n.ptrGate.Moved()
}
