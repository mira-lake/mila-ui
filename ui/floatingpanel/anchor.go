package floatingpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type panelLayoutKey uint64

type anchorLayout struct {
	bounds           ui.Rect
	windowW, windowH float32
}

// readAnchor reads the committed anchor and reports whether the session can
// remain open. A handle with no previously visible box can open a centered panel.
func (s *State) readAnchor(c *ui.Context) (anchorLayout, bool) {
	target := c.Resolve(*s.activeAnchor)
	if !target.Valid() {
		return anchorLayout{}, s.lastAnchor == (anchorLayout{})
	}
	return readLayout(c, target, s.lastAnchor)
}

func readLayout(c *ui.Context, target ui.Element, last anchorLayout) (anchorLayout, bool) {
	if target.IsDisabled() {
		return anchorLayout{}, false
	}
	w, h := c.Size()
	r := target.Bounds()
	now := anchorLayout{bounds: r, windowW: w, windowH: h}
	if target.InView() {
		return now, true
	}
	// A smaller viewport can crop a position or reflow it past the right
	// or bottom edge. Its top-left origin stays fixed, including on scroll.
	shrank := w < last.windowW || h < last.windowH
	if last == (anchorLayout{}) || r.W <= 0 || r.H <= 0 || (!shrank && r != last.bounds) {
		return now, false
	}
	outside := r.X >= w || r.Y >= h
	return now, outside && target.InViewMargin(0, max(0, r.X+r.W-w), max(0, r.Y+r.H-h), 0)
}

func watchPanelLayout(c *ui.Context, probe, owner ui.Element, s *State, height float32, anchor ui.Rect) {
	gen := s.openGeneration
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if s.openGeneration != gen || s.anchorLost {
			return
		}
		route, available := readLayout(c, owner, s.lastOwner)
		if !available {
			s.Close()
			suspendPanel(c, s)
			services.Invalidate()
			return
		}
		s.lastOwner = route
		layout, available := s.readAnchor(c)
		if !available {
			s.Close()
			s.anchorLost = true
			s.closingUntil = time.Time{}
			services.Invalidate()
			return
		}
		s.lastAnchor = layout
		if s.open && (s.panelHandle.Bounds(c).H != height || s.activeAnchor.Bounds(c) != anchor) {
			services.Invalidate()
		}
	})
}
