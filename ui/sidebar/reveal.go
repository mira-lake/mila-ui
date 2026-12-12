package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
		id      string
		epoch   uint64
		visible bool
	}
	var seq uint64
	var gliding bool
	var target float32
	stop := func() {
		if gliding && scroll.Scrolling() {
			scroll.ScrollTo(scroll.X(), scroll.Y())
		}
		gliding = false
	}
	ui.OnCleanup(func() { seq++; stop() })
	scroller.OnScroll(func(ui.ScrollEvent) bool { seq++; gliding = false; return false })
	ui.Watch(v.reduced.Get, func(reduced, _ bool) {
		if reduced && gliding && scroll.Scrolling() {
			scroll.ScrollTo(scroll.X(), target)
			gliding = false
		}
	})
	c := ui.Current()
	first := true
	var pending func()
	var pendingID string
	scroller.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if pending != nil {
			apply := pending
			pending = nil
			// A row strictly inside the safe area needs no follow-up. Scroll
			// limits and deferred rows only become reliable after this paint.
			if row := v.rows[pendingID]; !gliding && row != nil && row.el.Valid() && scroller.Valid() {
				vp, bounds := scroller.LayoutBounds(), row.el.LayoutBounds()
				if bounds.H > 0 && bounds.Y >= vp.Y+revealEdgeGuard &&
					bounds.Y+bounds.H <= vp.Y+vp.H-revealEdgeGuard {
					return
				}
			}
			c.Post(apply)
		}
	})
	readers.WatchSnapshot(func() request {
		p := v.model.Get()
		if !p.o.RevealSelected {
			return request{}
		}
		it, ok := p.items[p.o.SelectedID]
		return request{p.o.SelectedID, p.o.RevealEpoch, ok && it.selected}
	}, func(req, _ request) {
		seq++
		pending = nil
		pendingID = req.id
		ticket := seq
		instant := first
		first = false
		if !req.visible {
			stop()
			return
		}
		y := scroll.Y()
		pending = func() {
			if ticket != seq || !scroller.Valid() {
				return
			}
			r := v.rows[req.id]
			if r == nil || !r.el.Valid() {
				return
			}
			if !gliding && !instant && y != scroll.Y() && scroll.Y() < scroll.MaxY() {
				return
			}
			next, move := revealTargetY(scroller.LayoutBounds(), r.el.LayoutBounds(), scroll.Y(), scroll.MaxY())
			if !move {
				stop()
				return
			}
			target = next
			gliding = !instant && !v.reduced.Peek()
			if gliding {
				scroll.ScrollTo(scroll.X(), next, revealScrollAnimation)
			} else {
				scroll.ScrollTo(scroll.X(), next)
			}
		}
		scroller.Repaint()
	})
}

// revealTargetY computes a vertical scroll offset that brings row comfortably
// into viewport while leaving already-visible rows untouched.
func revealTargetY(viewport, row ui.Rect, scrollY, maxY float32) (float32, bool) {
	return sidebarcore.RevealTargetY(
		sidebarRect(viewport), sidebarRect(row), scrollY, maxY,
		revealEdgeGuard, revealComfortMargin,
	)
}
