package spinnerpaint

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	// ArcPeriod is the full-revolution period for a regular-motion Arc spinner.
	ArcPeriod = 1200 * time.Millisecond
	// ArcReducedPeriod is the slowed revolution period under reduced motion.
	ArcReducedPeriod = 6 * time.Second
	// ArcReducedStep is the discrete frame quantization step under reduced motion.
	ArcReducedStep = 100 * time.Millisecond
)

// ArcHead returns the Arc leading angle in radians at timestamp at.
func ArcHead(at time.Time, reduced bool) float64 {
	period := ArcPeriod
	if reduced {
		period = ArcReducedPeriod
		at = at.Truncate(ArcReducedStep)
	}
	return -math.Pi/2 + float64(at.UnixNano()%int64(period))/float64(period)*2*math.Pi
}

// PaintArc draws the 32-segment, three-layer glow Arc indicator at the given
// head angle (radians) without scheduling any frames. Callers own frame pacing.
func PaintArc(p *ui.Painter, r ui.Rect, ink, track ui.Color, head float64) {
	diameter := min(r.W, r.H)
	if diameter <= 0 {
		return
	}
	stroke := max(1.1, diameter*.075)
	radius := float64((diameter - stroke*3.4) / 2)
	cx, cy := float64(r.X+r.W/2), float64(r.Y+r.H/2)
	if track.A != 0 {
		inset := stroke * 1.2
		circle := ui.Rect{
			X: float32(cx) - diameter/2 + inset,
			Y: float32(cy) - diameter/2 + inset,
			W: diameter - 2*inset,
			H: diameter - 2*inset,
		}
		p.Stroke(circle, track, circle.W/2, stroke)
	}
	coreWidth, outerWidth := stroke, stroke*3.4
	if diameter == 12 {
		// Give the smallest arc a clearer core without enlarging its halo.
		coreWidth, outerWidth = 1.3, 3.5
	}
	// Short straight segments retain native round caps and support a smoothly
	// fading tail without shader, bitmap or per-frame resource creation.
	const pieces = 32
	const sweep = 1.35 * math.Pi
	for _, layer := range [...]struct {
		width, alpha float32
		lag          float64
	}{
		{outerWidth, .045, .18},
		{stroke * 2, .15, .09},
		{coreWidth, 1, 0},
	} {
		for i := range pieces {
			t := float64(i+1) / pieces
			a := head - layer.lag - sweep*(1-float64(i)/pieces)
			b := head - layer.lag - sweep*(1-t)
			points := [2][2]float32{
				{float32(cx + radius*math.Cos(a)), float32(cy + radius*math.Sin(a))},
				{float32(cx + radius*math.Cos(b)), float32(cy + radius*math.Sin(b))},
			}
			p.StrokePolyline(points[:], layer.width, ink.Alpha(layer.alpha*float32(t*t)))
		}
	}
}
