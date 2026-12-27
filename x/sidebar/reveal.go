package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	revealEdgeGuard     float32 = 8
	revealComfortMargin float32 = 56
)

var revealScrollAnimation = ui.Animation{
	Duration: theme.DurationNormal,
	Ease:     ui.EaseOut,
}

// Wait for committed row geometry. A wheel gesture after a request supersedes
// it, even if the destination was previously in a collapsed branch.
func (v *navView) bindReveal(scroller ui.Element, scroll *ui.ScrollState) {
	type request struct {
		id        string
		cmdSeq    uint64
		expandSeq uint64
		visible   bool
	}
	// At most one request owns a delayed disclosure, posted measurement
	// or glide. Use its identity to reject work after cancellation.
	type reveal struct {
		selected, parent string
		instant          bool
		startY, target   float32
		pending, gliding bool
	}
	var active *reveal
	var cancelWait func()
	c := ui.Current()
	cancel := func(stop bool) {
		r := active
		active = nil
		if r == nil {
			return
		}
		if cancelWait != nil {
			cancelWait()
			cancelWait = nil
		}
		if stop && r.gliding {
			scroll.ScrollTo(scroll.X(), scroll.Y())
		}
	}
	ui.OnCleanup(func() { cancel(true) })
	scroller.OnScroll(func(ui.ScrollEvent) bool { cancel(false); return false })
	readers.WatchBool(scroll.Scrolling, func(running, wasRunning bool) {
		if wasRunning && !running && active != nil && active.gliding {
			active = nil
		}
	})
	ready := func(r *reveal) {
		if active == r && scroller.Valid() {
			cancelWait = nil
			r.pending = true
			scroller.Repaint()
		}
	}
	readers.WatchBool(v.reduced.Get, func(reduced, _ bool) {
		r := active
		if !reduced || r == nil {
			return
		}
		if r.gliding {
			scroll.ScrollTo(scroll.X(), r.target)
			active = nil
		} else if cancelWait != nil {
			cancelWait()
			ready(r)
		}
	})
	viewport := scroller.Size()
	readers.WatchFloat32(func() float32 { return viewport.Get().Height }, func(h, prev float32) {
		if r := active; r != nil && r.gliding && prev > 0 && h > 0 {
			ready(r)
		}
	})

	resolve := func(r *reveal) string {
		p := v.model.Peek()
		if r.parent != "" {
			return firstVisibleChildID(p, r.parent)
		}
		if p.selectedID == r.selected && p.items[r.selected].selected {
			return r.selected
		}
		return ""
	}
	scroller.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		r := active
		if !scroller.Valid() || r == nil || !r.pending {
			return
		}
		r.pending = false
		id := resolve(r)
		row := v.rows[id]
		if id == "" || row == nil || !row.el.Valid() {
			c.Post(func() {
				if active == r {
					cancel(true)
				}
			})
			return
		}
		// Strictly visible rows need no follow-up frame.
		vp, bounds := scroller.LayoutBounds(), row.el.LayoutBounds()
		if !r.gliding && bounds.H > 0 && bounds.Y >= vp.Y+revealEdgeGuard && bounds.Y+bounds.H <= vp.Y+vp.H-revealEdgeGuard {
			active = nil
			return
		}
		c.Post(func() {
			if active != r || !scroller.Valid() {
				return
			}
			if current := resolve(r); current != id {
				if current == "" {
					cancel(true)
				} else {
					ready(r)
				}
				return
			}
			if row != v.rows[id] || !row.el.Valid() {
				ready(r)
				return
			}
			y := scroll.Y()
			if !r.gliding && !r.instant && y != r.startY && y < scroll.MaxY() {
				cancel(false)
				return
			}
			vp := scroller.LayoutBounds()
			next, move := revealTargetY(vp, row.el.LayoutBounds(), y, scroll.MaxY())
			if r.parent != "" && move && next > y {
				if pr := v.rows[r.parent]; pr != nil && pr.el.Valid() {
					limit := y + pr.el.LayoutBounds().Y - (vp.Y + revealEdgeGuard)
					next = min(next, max(y, limit))
					move = next-y >= 0.5
				}
			}
			if !move {
				cancel(true)
				return
			}
			if r.instant || v.reduced.Peek() {
				scroll.ScrollTo(scroll.X(), next)
				active = nil
				return
			}
			r.target = next
			r.gliding = true
			scroll.ScrollTo(scroll.X(), next, revealScrollAnimation)
		})
	})
	first := true
	cmdSig := v.state.ensureSig()
	var current, previous request
	readers.Watch(func() bool {
		p := v.model.Get()
		current = request{id: p.selectedID, cmdSeq: cmdSig.Get(), expandSeq: v.expandSeq.Get(), visible: p.items[p.selectedID].selected}
		return current == previous
	}, func() {
		cur, prev := current, previous
		previous = current
		initial := first
		first = false
		explicit := v.state.revealSeq > v.state.consumedSeq
		if explicit {
			v.state.consumedSeq = v.state.revealSeq
		}
		if active != nil && active.selected != "" && (!cur.visible || active.selected != cur.id) {
			cancel(true)
		}
		parent := ""
		if !initial && cur.expandSeq != prev.expandSeq && !(cur.visible && explicit) {
			cancel(true)
			if firstVisibleChildID(v.model.Peek(), v.expandParentID) != "" {
				parent = v.expandParentID
			}
		}
		auto := v.o.RevealSelected && (initial || cur.id != prev.id || !prev.visible)
		if parent == "" && (!cur.visible || !explicit && !auto) {
			return
		}
		cancel(true)
		r := &reveal{parent: parent, startY: scroll.Y(), instant: initial}
		active = r
		if parent == "" {
			r.selected = cur.id
		}
		if parent != "" && v.o.Accordion && v.o.AnimateChanges && !v.reduced.Peek() {
			cancelWait = c.After(motion.DisclosureReveal().Duration, func() { ready(r) })
			return
		}
		ready(r)
	})
}

func firstVisibleChildID(p *navProjection, parentID string) string {
	if p == nil || parentID == "" {
		return ""
	}
	par, ok := p.items[parentID]
	if !ok || !par.open {
		return ""
	}
	children := par.node().Children
	for i := range children {
		if children[i].Heading {
			continue
		}
		if _, visible := p.items[children[i].ID]; visible {
			return children[i].ID
		}
	}
	return ""
}

// revealTargetY computes a vertical scroll offset that brings row comfortably
// into viewport while leaving already-visible rows untouched.
func revealTargetY(viewport, row ui.Rect, scrollY, maxY float32) (float32, bool) {
	return sidebarcore.RevealTargetY(
		sidebarRect(viewport), sidebarRect(row), scrollY, maxY,
		revealEdgeGuard, revealComfortMargin,
	)
}
