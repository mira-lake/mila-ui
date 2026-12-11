package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

type uiPathSink struct {
	p *ui.Path
}

// MoveTo moves the current subpath position to (x, y).
func (s uiPathSink) MoveTo(x, y float32) {
	if s.p == nil {
		return
	}
	s.p.MoveTo(x, y)
}

// LineTo appends a straight line segment to (x, y).
func (s uiPathSink) LineTo(x, y float32) {
	if s.p == nil {
		return
	}
	s.p.LineTo(x, y)
}

// CubeTo appends a cubic Bezier curve to (x, y) with controls (cx1, cy1) and (cx2, cy2).
func (s uiPathSink) CubeTo(cx1, cy1, cx2, cy2, x, y float32) {
	if s.p == nil {
		return
	}
	s.p.CubeTo(cx1, cy1, cx2, cy2, x, y)
}

// Close closes the current subpath.
func (s uiPathSink) Close() {
	if s.p == nil {
		return
	}
	s.p.Close()
}

func clipLinePaths(path *ui.Path, r chartcore.Rect, v *chartcore.TrendMotionSeries, curve chartcore.Curve, scale float32) {
	chartcore.ClipLinePath(uiPathSink{path}, r, v.Xs, v.Ys, v.Wide, curve, scale)
}
