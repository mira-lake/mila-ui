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
	if s.activeAnchor == nil {
		return anchorLayout{}, s.lastAnchor == (anchorLayout{})
	}
	target := c.Resolve(*s.activeAnchor)
	if !target.Valid() {
		return anchorLayout{}, s.lastAnchor == (anchorLayout{})
	}
	return readLayout(c, target, s.lastAnchor)
}

func readLayout(c *ui.Context, target ui.Element, last anchorLayout) (anchorLayout, bool) {
	if !target.Valid() || target.IsDisabled() {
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

func watchPanelLayout(c *ui.Context, probe ui.Element, ownerHandle *ui.Handle, s *State, height float32, anchor ui.Rect) {
	gen := s.openGeneration
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if s.openGeneration != gen || s.anchorLost {
			return
		}
		var ownerTarget ui.Element
		if ownerHandle != nil {
			ownerTarget = c.Resolve(*ownerHandle)
		}
		route, available := readLayout(c, ownerTarget, s.lastOwner)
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

type panelLayout struct {
	panelX     float32
	topGap     float32
	bottomGap  float32
	estY       float32
	placeAbove bool
	hasAnchor  bool
}

func resolvePanelLayout(winW, winH, edgeMarginX, edgeMarginY, panelW, estH float32, anchor ui.Rect, placement Placement, rtl bool) panelLayout {
	maxAvailH := max(float32(0), winH-2*edgeMarginY)
	if anchor.W <= 0 || anchor.H <= 0 {
		x := clampAxis((winW-panelW)*0.5, edgeMarginX, winW-edgeMarginX-panelW)
		estY := clampAxis(edgeMarginY+(maxAvailH-estH)*0.36, edgeMarginY, winH-edgeMarginY-estH)
		return panelLayout{
			panelX:    x,
			estY:      estY,
			hasAnchor: false,
		}
	}

	x := anchor.X
	if rtl {
		x += anchor.W - panelW
	}
	var placeAbove bool
	var desiredTop float32

	switch placement {
	case PlacementEnd:
		rightX := anchor.X + anchor.W + panelAnchorGap
		leftX := anchor.X - panelAnchorGap - panelW
		fitsRight, fitsLeft := rightX+panelW <= winW-edgeMarginX, leftX >= edgeMarginX
		if fitsRight && (!rtl || !fitsLeft) {
			x = rightX
			desiredTop = anchor.Y - 4
		} else if fitsLeft {
			x = leftX
			desiredTop = anchor.Y - 4
		} else {
			placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, anchor, false)
		}
	case PlacementAbove:
		placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, anchor, true)
	default:
		placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, anchor, false)
	}

	x = clampAxis(x, edgeMarginX, winW-edgeMarginX-panelW)
	if placeAbove {
		bottomGap := clampAxis((winH-edgeMarginY)-(anchor.Y-panelAnchorGap), 0, maxAvailH)
		estY := clampAxis(anchor.Y-panelAnchorGap-estH, edgeMarginY, winH-edgeMarginY-estH)
		return panelLayout{
			panelX:     x,
			bottomGap:  bottomGap,
			estY:       estY,
			placeAbove: true,
			hasAnchor:  true,
		}
	}
	topGap := clampAxis(desiredTop-edgeMarginY, 0, maxAvailH)
	estY := clampAxis(edgeMarginY+topGap, edgeMarginY, winH-edgeMarginY-estH)
	return panelLayout{
		panelX:    x,
		topGap:    topGap,
		estY:      estY,
		hasAnchor: true,
	}
}

func verticalAnchorPlacement(winH, edgeMarginY, estH float32, anchor ui.Rect, preferAbove bool) (placeAbove bool, desiredTop float32) {
	belowY := anchor.Y + anchor.H + panelAnchorGap
	belowRoom := winH - edgeMarginY - belowY
	aboveRoom := anchor.Y - panelAnchorGap - edgeMarginY
	if preferAbove {
		if aboveRoom >= estH || aboveRoom >= belowRoom {
			return true, 0
		}
		return false, belowY
	}
	if belowRoom >= estH || belowRoom >= aboveRoom {
		return false, belowY
	}
	return true, 0
}

func morphStartOffset(panelX, panelY, panelW, panelH float32, anchor ui.Rect, hasAnchor bool) (tx, ty float32) {
	if !hasAnchor {
		return 0, 8
	}
	acx := anchor.X + anchor.W*0.5
	acy := anchor.Y + anchor.H*0.5
	pcx := panelX + panelW*0.5
	pcy := panelY + panelH*0.5
	dx := clampFloat((acx-pcx)*0.12, -maxMorphShiftX, maxMorphShiftX)
	dy := clampFloat((acy-pcy)*0.12, -maxMorphShiftY, maxMorphShiftY)
	return dx, dy
}

func clampAxis(v, lo, hi float32) float32 {
	if hi < lo {
		return lo
	}
	return clampFloat(v, lo, hi)
}

func clampFloat(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
