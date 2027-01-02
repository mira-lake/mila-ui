package spinnerpaint

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	return -math.Pi/2 + paintutil.CyclePhase(at, period)*2*math.Pi
}

// ArcGeometry returns the stroke width and centerline radius of a spinner.
func ArcGeometry(diameter float32) (stroke, radius float32) {
	if !finite(diameter) || diameter <= 0 {
		return 0, 0
	}
	stroke = max(1.1, diameter*.075)
	return stroke, (diameter - stroke*3.4) / 2
}

// PaintArc draws a fading core arc at head (radians), adding glow layers on
// dark surfaces. Callers own frame pacing.
func PaintArc(p *ui.Painter, r ui.Rect, ink, track s.Color, head float64) {
	paintArc(p, r, ink, track, head, false)
}

// PaintArcWithInsetTrack uses an inset from the arc box for track placement.
// This retains the original pixel snapping of Send at fractional DIP scales.
func PaintArcWithInsetTrack(p *ui.Painter, r ui.Rect, ink, track s.Color, head float64) {
	paintArc(p, r, ink, track, head, true)
}

func paintArc(p *ui.Painter, r ui.Rect, ink, track s.Color, head float64, insetTrack bool) {
	if p == nil {
		return
	}
	diameter := min(r.W, r.H)
	if diameter <= 0 || !finite(r.W) || !finite(r.H) ||
		!finite(r.X) || !finite(r.Y) || !finite(r.X+r.W) || !finite(r.Y+r.H) ||
		math.IsNaN(head) || math.IsInf(head, 0) {
		return
	}
	stroke, centerline := ArcGeometry(diameter)
	radius := float64(centerline)
	inset := stroke * 1.2
	trackSize := diameter - 2*inset
	if radius <= 0 || trackSize <= 0 {
		return
	}
	cx, cy := float64(r.X+r.W/2), float64(r.Y+r.H/2)
	if track.A != 0 {
		circle := ui.Rect{
			X: float32(cx - float64(trackSize)/2),
			Y: float32(cy - float64(trackSize)/2),
			W: trackSize,
			H: trackSize,
		}
		if insetTrack {
			circle.X = float32(cx) - diameter/2 + inset
			circle.Y = float32(cy) - diameter/2 + inset
		}
		p.Border(circle, track, stroke, circle.W/2)
	}
	if ink.A == 0 {
		return
	}
	coreWidth, outerWidth := stroke, stroke*3.4
	if diameter == 12 {
		// Give the smallest arc a clearer core without enlarging its halo.
		coreWidth, outerWidth = 1.3, 3.5
	}
	// Short straight segments retain native round caps and support a smoothly
	// fading tail without shader, bitmap or per-frame resource creation.
	// Smaller circles need fewer segments for the same chord error.
	pieces := int(min(32, max(12, diameter)))
	const sweep = 1.35 * math.Pi
	var points [2][2]float32
	layers := [...]struct {
		width, alpha float32
		lag          float64
	}{
		{outerWidth, .045, .18},
		{stroke * 2, .15, .09},
		{coreWidth, 1, 0},
	}
	visible := layers[:]
	if t := p.Theme(); t == nil || !t.Dark {
		visible = layers[2:]
	}
	for _, layer := range visible {
		sin, cos := math.Sincos(head - layer.lag - sweep)
		points[0] = [2]float32{float32(cx + radius*cos), float32(cy + radius*sin)}
		for i := range pieces {
			t := float64(i+1) / float64(pieces)
			sin, cos := math.Sincos(head - layer.lag - sweep*(1-t))
			points[1] = [2]float32{float32(cx + radius*cos), float32(cy + radius*sin)}
			p.StrokePolyline(points[:], layer.width, ink.Alpha(layer.alpha*float32(t*t)))
			points[0] = points[1]
		}
	}
}

func finite(value float32) bool {
	return value >= -math.MaxFloat32 && value <= math.MaxFloat32
}
