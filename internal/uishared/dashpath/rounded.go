// Package dashpath builds native path geometry for dashed outlines.
package dashpath

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// RoundedRect resets path to the rounded perimeter of r and returns the
// fitted half-period for equal dash and gap lengths. Zero means no perimeter.
func RoundedRect(path *ui.Path, r ui.Rect, rad float32, period float64, cap ui.LineCap) float32 {
	w, h := r.W, r.H
	rad = max(0, min(rad, min(w, h)/2))
	perim := float64(2*(w+h)-8*rad) + 2*math.Pi*float64(rad)
	if perim <= 0 {
		return 0
	}
	periods := math.Max(8, math.Round(perim/period))
	seg := float32(perim / (2.0 * periods))

	path.Reset().Cap(cap).Join(ui.RoundJoin)
	x, y := r.X, r.Y
	k := rad * 0.55228475
	path.MoveTo(x+rad, y)
	path.LineTo(x+w-rad, y)
	if rad > 0 {
		path.CubeTo(x+w-rad+k, y, x+w, y+rad-k, x+w, y+rad)
	}
	path.LineTo(x+w, y+h-rad)
	if rad > 0 {
		path.CubeTo(x+w, y+h-rad+k, x+w-rad+k, y+h, x+w-rad, y+h)
	}
	path.LineTo(x+rad, y+h)
	if rad > 0 {
		path.CubeTo(x+rad-k, y+h, x, y+h-rad+k, x, y+h-rad)
	}
	path.LineTo(x, y+rad)
	if rad > 0 {
		path.CubeTo(x, y+rad-k, x+rad-k, y, x+rad, y)
	}
	path.Close()

	return seg
}
