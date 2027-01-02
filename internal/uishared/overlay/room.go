package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// VerticalPreference selects which side of an anchor a floating panel prefers
// before falling back to the roomier side.
type VerticalPreference uint8

const (
	// PreferRoomier chooses whichever side of the anchor has more vertical room.
	PreferRoomier VerticalPreference = iota
	// PreferBelow stays below the anchor when at least 80 DIP fit, otherwise
	// flips to the roomier side.
	PreferBelow
	// PreferAbove stays above the anchor when at least 80 DIP fit, otherwise
	// flips to the roomier side.
	PreferAbove
)

const verticalFlipThreshold float32 = 80

// VerticalRoom reports the nonnegative space above and below the visual anchor
// after reserving a viewport edge inset and an anchor gap on each side. Callers
// choose a side and apply their height limit or first-layout fallback.
func VerticalRoom(viewportHeight float32, anchor ui.Rect, edge, gap float32) (above, below float32) {
	viewportHeight = kernelbase.PosFiniteOrDefault32(viewportHeight, 0)
	edge = kernelbase.PosFiniteOrDefault32(edge, 0)
	gap = kernelbase.PosFiniteOrDefault32(gap, 0)
	above = kernelbase.PosFiniteOrDefault32(anchor.Y-edge-gap, 0)
	below = kernelbase.PosFiniteOrDefault32(viewportHeight-anchor.Y-anchor.H-edge-gap, 0)
	return above, below
}

// AnchoredVerticalRoom computes the outer height budget available for a
// vertically anchored overlay inside a viewport of height viewportHeight. It
// clamps to edge insets, an optional positive maxHeight, and the preferred side
// of anchor, flipping to the roomier side when the preferred side has fewer
// than 80 DIP. Callers keep their own zero-height fallbacks and subtract their
// own borders or padding.
func AnchoredVerticalRoom(viewportHeight float32, anchor ui.Rect, pref VerticalPreference, maxHeight, edge, gap float32) float32 {
	viewportHeight = kernelbase.PosFiniteOrDefault32(viewportHeight, 0)
	edge = kernelbase.PosFiniteOrDefault32(edge, 0)
	maxHeight = kernelbase.PosFiniteOrDefault32(maxHeight, 0)
	limit := max(float32(0), viewportHeight-2*edge)
	if maxHeight > 0 {
		limit = min(limit, maxHeight)
	}
	if anchor.W <= 0 && anchor.H <= 0 {
		return limit
	}
	up, down := VerticalRoom(viewportHeight, anchor, edge, gap)
	room := max(up, down)
	switch pref {
	case PreferAbove:
		if up >= verticalFlipThreshold {
			room = up
		}
	case PreferBelow:
		if down >= verticalFlipThreshold {
			room = down
		}
	}
	return min(limit, room)
}

// SideClampShift returns the horizontal shift after choosing the roomier side of a submenu.
func SideClampShift(vw, margin, gap, w float32, anchor ui.Rect, side ui.Side) float32 {
	if (side != ui.SideRight && side != ui.SideLeft) || vw <= 0 || w <= 0 || anchor.W <= 0 {
		return 0
	}
	if margin <= 0 {
		margin = 12
	}
	right := vw - margin - (anchor.X + anchor.W + gap)
	left := anchor.X - gap - margin
	if side == ui.SideRight && w > right && left > right {
		side = ui.SideLeft
	} else if side == ui.SideLeft && w > left && right > left {
		side = ui.SideRight
	}
	x := anchor.X + anchor.W + gap
	if side == ui.SideLeft {
		x = anchor.X - gap - w
	}
	effMargin := margin
	if 2*effMargin+w > vw {
		effMargin = max(float32(0), (vw-w)/2)
	}
	var dx float32
	if x+w > vw-effMargin {
		dx = (vw - effMargin) - (x + w)
	}
	if x+dx < effMargin {
		dx = effMargin - x
	}
	return dx
}
