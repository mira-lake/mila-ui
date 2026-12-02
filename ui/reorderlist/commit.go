package reorderlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type movePhase uint8
type gestureObserverKey uint64

const (
	waitForLayout movePhase = iota
	moveReady
	moveDelivered
)

type moveCommit struct {
	move     Move
	phase    movePhase
	snapshot []string
	keyboard bool
	slots    []rowSlot
	visualYs map[string]float32
	visualY  float32
	velocity float32
}

func (p *moveCommit) validFor(items []Item, cfg listConfig) bool {
	if p.move.From >= len(items) || p.move.To >= len(items) {
		return false
	}
	if item := items[p.move.From]; item.ID != p.move.ID || item.Disabled || !cfg.movableAt(p.move.From) {
		return false
	}
	// The host may edit its backing slice after List or Groups returns.
	if cfg.grouped {
		return groupsMatchSnapshot(cfg.sourceGroups, p.snapshot)
	}
	return equalIDs(p.snapshot, items)
}

func (s *State) reconcileMove(c *ui.Context, items []Item, o Options, cfg listConfig, canReorder, reduced bool) {
	d := &s.drag
	d.skipNeighborPose = false
	p := d.commit
	if p == nil {
		return
	}
	if p.phase != moveDelivered {
		if !canReorder || !p.validFor(items, cfg) {
			d.commit = nil
		}
		return
	}
	d.commit = nil
	s.clearIdleGeometry()
	id := p.move.ID
	movedTo := itemIndexByID(items, id)
	if movedTo < 0 || len(p.slots) != len(items) {
		return
	}
	if p.keyboard && canReorder && !items[movedTo].Disabled && cfg.movableAt(movedTo) {
		s.pendingFocusID = id
		if movedTo != p.move.From {
			s.revealID = id
		}
	}
	if movedTo == p.move.From {
		// A declined pointer drop springs back to the original slot.
		if !p.keyboard && !reduced {
			clear(d.settles)
			d.settleDeclined = true
			if offset := p.visualY - p.slots[movedTo].y; abs32(offset) > .5 {
				d.setSettle(id, settlePose{residual: offset, primary: true, declined: true})
			}
		}
		return
	}
	position, total := movedTo+1, len(items)
	if cfg.position != nil {
		position, total = cfg.position(movedTo)
	}
	title := items[movedTo].Title
	if title == "" {
		title = i18n.Text(c, "reorderListUntitled", map[string]any{"position": position})
	}
	c.Announce(i18n.Text(c, "reorderListMoved", map[string]any{
		"title": title, "position": position, "total": total,
	}))
	clear(d.settles)
	d.settleDeclined = false
	if !reduced {
		d.dropGlowID, d.dropGlowUntil = id, c.Now().Add(dropGlowHold)
		d.skipNeighborPose = true
		p.settleRows(d, items, o, cfg)
	}
}

func (p *moveCommit) settleRows(d *dragState, items []Item, o Options, cfg listConfig) {
	previous := make(map[string]rowSlot, len(p.slots))
	for _, slot := range p.slots {
		previous[slot.id] = slot
	}
	y, gap := surfaceMetrics(o.Surface)
	for i, item := range items {
		slot := previous[item.ID]
		oldY, measured := p.visualYs[item.ID]
		pose := settlePose{primary: item.ID == p.move.ID, needBreak: true}
		if p.keyboard && slot.ordinal > 0 {
			pose.fromOrd = slot.ordinal
		}
		if pose.primary && !p.keyboard {
			oldY, measured = p.visualY, true
			pose.velocity, pose.needBreak = p.velocity, false
		} else if p.keyboard && !measured {
			oldY, measured = slot.y, slot.h > 0
		}
		if pose.residual = oldY - y; measured && abs32(pose.residual) > .5 {
			d.setSettle(item.ID, pose)
		}
		h := slot.h
		if h <= 0 {
			h = fallbackRowHeight(o.Compact, cfg.grouped && cfg.headers[i] != nil)
		}
		y += h + gap
	}
}

func (s *State) observeGesture(c *ui.Context, root ui.Element, items []Item, o Options, cfg listConfig) {
	p := s.drag.commit
	if p == nil && s.ActiveID() == "" {
		return
	}
	// The window layer observes the committed layout even if an ancestor
	// hides, clips or disables this list after its children are built.
	ref := handlepool.Local(c, root, "gesture-root")
	root.Bind(ref)
	observer := overlay.Owner(c, gestureObserverKey(root.ID())).AccessHidden(true)
	ready := p != nil && p.phase == moveReady
	observer.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		target := c.Resolve(*ref)
		if !target.Valid() || target.IsDisabled() || c.WindowHidden() || !target.InView() {
			s.Cancel()
			c.Invalidate()
			return
		}
		if p == nil || s.drag.commit != p || p.phase == moveDelivered {
			return
		}
		if !ready {
			// A paint can repeat. Only a new build may deliver this input.
			p.phase = moveReady
			c.Invalidate()
			return
		}
		// Groups checks its translated intent at delivery. A flat list can
		// pass the validated row move directly to its policy and callback.
		if !p.validFor(items, cfg) || o.CanMove != nil && !o.CanMove(p.move) {
			s.drag.commit = nil
		} else if s.drag.commit == p {
			p.phase = moveDelivered
			o.OnReorder(p.move)
		}
		c.Invalidate()
	})
}

func (s *State) deliverGroupMove(slots *groupMoveSlots, m Move, onMove func(GroupMove)) {
	p := s.drag.commit
	intent, ok := slots.intent(m.From, m.To)
	if s.drag.commit != p {
		return // The host policy canceled the move.
	}
	if !ok {
		s.drag.commit = nil
		return
	}
	onMove(intent)
}
