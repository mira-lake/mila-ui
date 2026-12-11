package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
)

type actionFocus struct {
	section int
	slot    actionRowSlot
}

type actionPlacement struct {
	submenu *ui.Signal[ui.Element]
	current ui.Placement
	next    ui.Reader[ui.Placement]
	focused actionFocus
	restore ui.Element
}

func (p *actionPlacement) track(item ui.Element, key actionFocus) {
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
	p.submenu.Set(panel)
	ui.OnCleanup(func() {
		if p.submenu.Peek() == panel {
			p.submenu.Set(ui.Element{})
		}
	})
}

// MenuParts takes a fixed placement. Follow the room at the anchor only
// while open and rebind the popup only when its preferred side changes.
func watchActionPlacement(
	trigger ui.Element,
	viewport ui.Reader[ui.Size],
	dir ui.Reader[ui.Direction],
	maxHeight func() float32,
	estimate ui.Reader[float32],
	mount func(ui.Placement, *actionPlacement),
) {
	below := toUIPlacement(MenuBelowStart, false, 4, 12)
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
		p := &actionPlacement{submenu: ui.NewSignal(ui.Element{}).OwnedWrite()}
		p.next = ui.NewMemo(func() ui.Placement {
			// Replacing the root while a submenu owns focus would tear down
			// its native keyboard path. Apply the latest side on return.
			if p.submenu.Get().Valid() {
				return p.current
			}
			_ = room.Get()
			_ = size.Get()
			r := trigger.Bounds()
			if r.W <= 0 || r.H <= 0 {
				return ui.Placement{}
			}
			if menucore.ShouldAttachActionMenuAfter(viewport.Get().Height, toCoreRect(r), maxHeight(), estimate.Get()) {
				return toUIPlacement(MenuAfter, dir.Get() == ui.RightToLeft, 4, 12)
			}
			return below
		})
		ui.Watch(p.next.Get, func(pl, _ ui.Placement) {
			p.current = pl
			if pl.Side == 0 {
				return
			}
			mount(pl, p)
			if p.restore.Valid() {
				p.restore.Focus()
			}
			p.focused, p.restore = actionFocus{}, ui.Element{}
		})
	})
}
