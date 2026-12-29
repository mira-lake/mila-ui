package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

const (
	actionPlaceNone = iota
	actionPlaceBelow
	actionPlaceAfterLTR
	actionPlaceAfterRTL
)

func actionPlacementFor(kind int) ui.Placement {
	switch kind {
	case actionPlaceAfterLTR:
		return toUIPlacement(After, false, 4, 12)
	case actionPlaceAfterRTL:
		return toUIPlacement(After, true, 4, 12)
	default:
		return toUIPlacement(BelowStart, false, 4, 12)
	}
}

type actionPlacement struct {
	panel      ui.Element
	submenu    ui.Element
	submenuRev *ui.Signal[uint64]
	current    int
	next       ui.Reader[int]
	focused    rowSlot
	restore    ui.Element
}

func (p *actionPlacement) setSubmenu(el ui.Element) {
	if p.submenu == el {
		return
	}
	p.submenu = el
	p.submenuRev.Set(p.submenuRev.Peek() + 1)
}

func (p *actionPlacement) track(item ui.Element, key rowSlot) {
	if p.focused == key {
		p.restore = item
	}
	ui.OnCleanup(func() {
		// Retain the focused row only across a side change. Removing a
		// row from the source must not focus a later reuse of its key.
		if item.Focused() && p.next.Peek() != p.current {
			p.focused = key
		}
	})
}

func (p *actionPlacement) trackSubmenu(panel ui.Element) {
	p.setSubmenu(panel)
	ui.OnCleanup(func() {
		if p.submenu == panel {
			p.setSubmenu(ui.Element{})
		}
	})
}

// MenuParts takes a fixed placement. Follow the room at the anchor only
// while open and rebind the popup only when its preferred side changes.
func watchActionPlacement(
	trigger ui.Element,
	viewport ui.Reader[ui.Size],
	dir ui.Reader[ui.Direction],
	maxHeight float32,
	estimate ui.Reader[float32],
	mount func(ui.Placement, *actionPlacement),
) {
	below := toUIPlacement(BelowStart, false, 4, 12)
	// Bounds is a snapshot. Moving or scrolling by whole pixels can also
	// reuse the trigger's paint. A zero-width attachment as tall as the
	// window tracks the larger vertical gap after native clipping and
	// flipping, even when the trigger's own size and visibility stay fixed.
	ui.AttachTo(trigger, below, func(probe ui.Element) {
		probe.IgnoreInput(true).AccessHidden(true).Style(
			s.Width(0), s.Height(func() float32 { return viewport.Get().Height }),
		)
		room := probe.Size()
		size := trigger.Size()
		p := &actionPlacement{submenuRev: ui.NewSignal[uint64](0).OwnedWrite()}
		p.next = ui.NewMemo(func() int {
			// Remounting pushes a new layer and takes focus. Wait for
			// submenus to close and any covering dialog to return focus.
			p.submenuRev.Get()
			if p.submenu.Valid() || p.panel.Valid() && !p.panel.FocusWithin() {
				return p.current
			}
			_ = room.Get()
			_ = size.Get()
			r := trigger.Bounds()
			if r.W <= 0 || r.H <= 0 {
				return actionPlaceNone
			}
			if menucore.ShouldAttachActionMenuAfter(viewport.Get().Height, toCoreRect(r), maxHeight, estimate.Get()) {
				if dir.Get() == ui.RightToLeft {
					return actionPlaceAfterRTL
				}
				return actionPlaceAfterLTR
			}
			return actionPlaceBelow
		})
		readers.WatchInt(p.next.Get, func(kind, _ int) {
			p.current = kind
			if kind == actionPlaceNone {
				return
			}
			mount(actionPlacementFor(kind), p)
			if p.restore.Valid() && p.panel.FocusWithin() {
				p.restore.Focus()
			}
			p.focused, p.restore = rowSlot{}, ui.Element{}
		})
	})
}
