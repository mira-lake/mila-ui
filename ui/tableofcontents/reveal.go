package tableofcontents

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type activeRow struct {
	handle      *ui.Handle
	top, height float32
}

func (r activeRow) moved(previous activeRow) bool {
	// Subtracting scrolled window coordinates may introduce subpixel drift.
	return r.handle != previous.handle || math.Abs(float64(r.top-previous.top)) > .25 || math.Abs(float64(r.height-previous.height)) > .25
}

func (s *State) revealActive(c *ui.Context, handle *ui.Handle, origin ui.Rect, reduced bool) activeRow {
	if handle == nil || origin.H <= 0 {
		if s.scroll.Scrolling() && s.scrollingTo == s.lastActive.handle {
			s.jumpTo(s.scroll.Y)
		}
		s.lastActive = activeRow{}
		return activeRow{}
	}
	row := handle.Bounds(c)
	if row.H <= 0 {
		return activeRow{}
	}
	current := activeRow{handle: handle, top: row.Y - origin.Y, height: row.H}
	if current.moved(s.lastActive) || s.revealPending {
		if c.Now().Before(s.manualUntil) {
			s.lastActive = current
		} else if s.revealRow(c, handle, origin, reduced) {
			s.lastActive = current
			s.revealPending = false
		}
	}
	return current
}

// revealRow reports whether committed directory geometry is available.
func (s *State) revealRow(c *ui.Context, handle *ui.Handle, origin ui.Rect, reduced bool) bool {
	row := handle.Bounds(c)
	viewport := s.scroll.Bounds(c)
	const inset = float32(6)
	if row.H <= 0 || origin.H <= 0 || viewport.H <= 0 {
		return false
	}
	// TrackScroll can already be advancing the next frame's offset.
	// Derive the target entirely from one committed layout.
	y := viewport.Y - origin.Y
	if row.Y < viewport.Y+inset || row.H > viewport.H-2*inset {
		y = row.Y - origin.Y - inset
	} else if row.Y+row.H > viewport.Y+viewport.H-inset {
		y = row.Y - origin.Y + row.H - viewport.H + inset
	} else if !s.scroll.Scrolling() {
		return true
	}
	// If the row is visible during an older glide, keep it visible as that glide ends.
	if reduced {
		s.jumpTo(y)
	} else {
		s.scrollingTo = handle
		s.scroll.ScrollTo(0, y, ui.Smooth)
	}
	return true
}

// A keyboard reveal may be heading to a different row than the reading marker.
func (s *State) settleReveal(c *ui.Context, origin ui.Rect, reduced bool) {
	target := s.scrollingTo
	switch {
	case !s.scroll.Scrolling():
		s.scrollingTo = nil
	case target == nil || *target == (ui.Handle{}):
		s.jumpTo(s.scroll.Y)
	case reduced:
		if !s.revealRow(c, target, origin, true) {
			s.jumpTo(s.scroll.Y)
		}
	}
}

func (s *State) jumpTo(y float32) {
	// TrackScroll adopts the offset directly. Replacing the private state
	// also discards a glide that would otherwise overwrite it.
	s.scrollingTo = nil
	s.scroll = ui.ScrollState{Handle: s.scroll.Handle, Y: y, MaxX: s.scroll.MaxX, MaxY: s.scroll.MaxY}
}
