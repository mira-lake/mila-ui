// Package dashpath builds native path geometry for dashed outlines.
package dashpath

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// RoundedRect resets path to the rounded perimeter of r and returns the
// fitted half-period for equal dash and gap lengths. A nil path, unusable
// geometry or period, or an unrepresentable half-period returns zero and
// leaves any supplied path empty.
func RoundedRect(path *ui.Path, r ui.Rect, rad float32, period float64, cap ui.LineCap) float32 {
	if path == nil {
		return 0
	}
	path.Reset()
	x, y := r.X, r.Y
	right, bottom := x+r.W, y+r.H
	// A positive span can still collapse or overflow at its path coordinates.
	if !(right > x && bottom > y) || !finite(right) || !finite(bottom) ||
		!finite(rad) || !(period > 0 && period <= math.MaxFloat64) {
		return 0
	}
	rad = max(0, min(rad, min(r.W, r.H)/2))
	// Fit to the native float32 spans so half-period ties keep their dash
	// count. Larger rectangles may need a wider sum for the straight edges.
	straight := float64(2*(r.W+r.H) - 8*rad)
	if !(straight >= 0 && straight <= math.MaxFloat32) {
		straight = 2 * (float64(r.W) + float64(r.H) - 4*float64(rad))
	}
	perim := straight + 2*math.Pi*float64(rad)
	periods := math.Max(8, math.Round(perim/period))
	seg := float32(perim / (2 * periods))
	if seg == 0 {
		return 0
	}

	path.Cap(cap).Join(ui.RoundJoin)
	k := rad * 0.55228475
	path.MoveTo(x+rad, y)
	path.LineTo(right-rad, y)
	if rad > 0 {
		path.CubeTo(right-rad+k, y, right, y+rad-k, right, y+rad)
	}
	path.LineTo(right, bottom-rad)
	if rad > 0 {
		path.CubeTo(right, bottom-rad+k, right-rad+k, bottom, right-rad, bottom)
	}
	path.LineTo(x+rad, bottom)
	if rad > 0 {
		path.CubeTo(x+rad-k, bottom, x, bottom-rad+k, x, bottom-rad)
	}
	path.LineTo(x, y+rad)
	if rad > 0 {
		path.CubeTo(x, y+rad-k, x+rad-k, y, x+rad, y)
	}
	path.Close()

	return seg
}

func finite(value float32) bool {
	return value >= -math.MaxFloat32 && value <= math.MaxFloat32
}
