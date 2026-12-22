package sendbutton

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A dispatch has its own short timeline. The host can skip Submitting, change
// phase during the lift or keep the same draft and action throughout.
type sendMotion struct {
	offset, progress *ui.Animated
	started          time.Time
	fromY            float32
}

var sendTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.DurationFast},
	Colors:    true,
	Pose:      true,
}

func bindSendMotion(c *ui.Context, b ui.Element, revision func() uint64, ready, enabled func() bool) *sendMotion {
	m := &sendMotion{
		offset:   ui.NewAnimated(0, ui.Animation{Duration: theme.DurationFast}),
		progress: ui.NewAnimated(1, ui.Animation{Duration: theme.DurationNormal, Ease: ui.Linear}),
	}
	hover := ui.NewSignal(false)
	b.OnHover(hover.Set).Style(s.Dynamic(func() s.Attr {
		if enabled() {
			return ui.Animate(sendTransition)
		}
		return s.Attr{}
	}))
	// The first revision belongs to the mount, even for a restored editor.
	mounted := false
	readers.WatchUint64(revision, func(_, _ uint64) {
		if mounted && enabled() {
			m.started, m.fromY = c.Now(), m.offset.Peek()
			m.progress.Jump(0)
			m.progress.Set(1)
		}
		mounted = true
	})
	const (
		inactive = iota
		rest
		armed
		raised
	)
	readers.WatchInt(func() int {
		switch {
		case !enabled():
			return inactive
		case !ready():
			return rest
		case hover.Get():
			return raised
		default:
			return armed
		}
	}, func(next, prev int) {
		if next == inactive {
			m.progress.Jump(1)
			m.offset.Jump(0)
			m.started = time.Time{}
			return
		}
		if prev == rest && next >= armed {
			m.offset.Jump(1.25)
		}
		if next == raised {
			m.offset.Set(-1)
		} else {
			m.offset.Set(0)
		}
	})
	return m
}

// The real status layers keep following host updates behind the departing
// arrow. Reveal whichever glyph is current at the handoff.
func (m *sendMotion) reveal() float32 { return ramp(m.progress.Get(), .49, .96) }

func ramp(t, start, end float32) float32 {
	u := min(max((t-start)/(end-start), 0), 1)
	return u * u * (3 - 2*u)
}

// At this fraction of the dispatch the tip reaches twelve o'clock.
const arcStart = .40

func (m *sendMotion) arcHead(now time.Time) float64 {
	if m.started.IsZero() {
		return spinnerpaint.ArcHead(now, false)
	}
	// Ease out the initial impulse into the regular spinner speed.
	t := float64(now.Sub(m.started)) / float64(theme.DurationNormal)
	arc := max(0, t-arcStart)
	impulse := ui.EaseOut(min(1, float32(arc/(1-arcStart))))
	turns := arc * float64(theme.DurationNormal) / float64(spinnerpaint.ArcPeriod)
	return -math.Pi/2 + math.Pi/3*float64(impulse) + 2*math.Pi*turns
}

func (m *sendMotion) paint(box ui.Element, readInk func(*ui.Painter) s.Color) {
	readers.WatchFloat32(m.progress.Get, func(_, _ float32) { box.Repaint() })
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := m.progress.Peek()
		if t >= 1 || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		// Disabled can reach paint one frame before the status layers
		// take over. Keep the glyph visible in the disabled ink until then.
		ink := readInk(p)
		d := min(r.W, r.H)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		width, radius := spinnerpaint.ArcGeometry(d)
		// Match the resting 24-unit arrow at takeoff. Retract the shaft
		// from its lower end as the tip meets the top of the arc.
		if t < .54 {
			unit := d / 24
			load, lift := ramp(t, 0, .14), ramp(t, .14, arcStart)
			tip := cy + (m.fromY*(1-load)+unit*(-7+1.55*load))*(1-lift) - radius*lift
			wing := 7 * unit * (1 - ramp(t, .29, .49))
			end := tip + 14*unit*(1-ramp(t, .21, .51))
			trail := ramp(t, .16, .34) * (1 - ramp(t, .37, .54))
			p.StrokePolyline([][2]float32{{cx, end}, {cx, cy + unit*(7-7*lift)}}, unit, ink.Alpha(.22*trail))
			stroke := ink.Alpha(1 - ramp(t, .41, .54))
			p.StrokePolyline([][2]float32{{cx - wing, tip + wing}, {cx, tip}, {cx + wing, tip + wing}}, 2*unit, stroke)
			p.StrokePolyline([][2]float32{{cx, end}, {cx, tip}}, 2*unit, stroke)
		}
		if t <= arcStart {
			return
		}
		// The tip and the submitting spinner share a clock and heading.
		head := m.arcHead(p.Now())
		sweep := (head + math.Pi/2) * float64(1-ramp(t, .60, 1))
		alpha := ramp(t, arcStart, .49) * (1 - ramp(t, .55, .94))
		var points [13][2]float32
		for i := range points {
			a := head - sweep*(1-float64(i)/float64(len(points)-1))
			points[i] = [2]float32{cx + radius*float32(math.Cos(a)), cy + radius*float32(math.Sin(a))}
		}
		p.StrokePolyline(points[:], width, ink.Alpha(alpha))
	})
}
