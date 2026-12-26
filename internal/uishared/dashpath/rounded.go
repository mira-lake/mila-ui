// Package dashpath builds native path geometry for dashed outlines.
package dashpath

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type roundedGeom struct {
	x, y, right, bottom float32
	x0, x1, y0, y1      float32
	cx0, cx1, cy0, cy1  float32
	rad                 float32
	seg                 float32
}

func roundedGeometry(r ui.Rect, rad float32, period float64) (roundedGeom, bool) {
	x, y := r.X, r.Y
	right, bottom := x+r.W, y+r.H
	// A positive span can still collapse or overflow at its path coordinates.
	if !(right > x && bottom > y) || !finite(right) || !finite(bottom) ||
		!finite(rad) || !(period > 0 && period <= math.MaxFloat64) {
		return roundedGeom{}, false
	}
	rad = max(0, min(rad, min(r.W, r.H)/2))
	x0, x1 := x+rad, right-rad
	y0, y1 := y+rad, bottom-rad
	distorted := false
	if x0 > x1 {
		mid := float32(0.5 * (float64(x) + float64(right)))
		x0, x1 = mid, mid
		distorted = true
	}
	if y0 > y1 {
		mid := float32(0.5 * (float64(y) + float64(bottom)))
		y0, y1 = mid, mid
		distorted = true
	}
	var perim float64
	if distorted {
		effW := float64(right) - float64(x)
		effH := float64(bottom) - float64(y)
		effRad := min(float64(rad), min(effW, effH)/2)
		perim = 2*(effW+effH-4*effRad) + 2*math.Pi*effRad
	} else {
		// Fit to the native float32 spans so half-period ties keep their dash
		// count. Larger rectangles may need a wider sum for the straight edges.
		straight := float64(2*(r.W+r.H) - 8*rad)
		if !(straight >= 0 && straight <= math.MaxFloat32) {
			straight = 2 * (float64(r.W) + float64(r.H) - 4*float64(rad))
		}
		perim = straight + 2*math.Pi*float64(rad)
	}
	periods := math.Max(8, math.Round(perim/period))
	seg := float32(perim / (2 * periods))
	if seg == 0 {
		return roundedGeom{}, false
	}
	k := rad * 0.55228475
	return roundedGeom{
		x: x, y: y, right: right, bottom: bottom,
		x0: x0, x1: x1, y0: y0, y1: y1,
		cx0: max(x, x0-k), cx1: min(right, x1+k),
		cy0: max(y, y0-k), cy1: min(bottom, y1+k),
		rad: rad, seg: seg,
	}, true
}

// RoundedRect resets path to the rounded perimeter of r and returns the
// fitted half-period for equal dash and gap lengths. A nil path, unusable
// geometry or period, or an unrepresentable half-period returns zero and
// leaves any supplied path empty.
func RoundedRect(path *ui.Path, r ui.Rect, rad float32, period float64, cap ui.LineCap) float32 {
	if path == nil {
		return 0
	}
	path.Reset()
	g, ok := roundedGeometry(r, rad, period)
	if !ok {
		return 0
	}

	path.Cap(cap).Join(ui.RoundJoin)
	path.MoveTo(g.x0, g.y)
	path.LineTo(g.x1, g.y)
	if g.rad > 0 {
		path.CubeTo(g.cx1, g.y, g.right, g.cy0, g.right, g.y0)
	}
	path.LineTo(g.right, g.y1)
	if g.rad > 0 {
		path.CubeTo(g.right, g.cy1, g.cx1, g.bottom, g.x1, g.bottom)
	}
	path.LineTo(g.x0, g.bottom)
	if g.rad > 0 {
		path.CubeTo(g.cx0, g.bottom, g.x, g.cy1, g.x, g.y1)
	}
	path.LineTo(g.x, g.y0)
	if g.rad > 0 {
		path.CubeTo(g.x, g.cy0, g.cx0, g.y, g.x0, g.y)
	}
	path.Close()

	return g.seg
}

func finite(value float32) bool {
	return value >= -math.MaxFloat32 && value <= math.MaxFloat32
}
