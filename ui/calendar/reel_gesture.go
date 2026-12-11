package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var reelSnapSpring = ui.Animation{
	Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0,
		Precision: 0.001,
	},
}

type reelDragSample struct {
	at time.Time
	y  float32
}

// reelDragTracker tracks pointer samples over a short trailing window so fling
// release velocity matches native drag trackers without heap allocations.
type reelDragTracker struct {
	samples [8]reelDragSample
	count   int
	head    int
	lastY   float32
}

func (t *reelDragTracker) reset(at time.Time, y float32) {
	t.samples[0] = reelDragSample{at: at, y: y}
	t.count = 1
	t.head = 1
	t.lastY = y
}

func (t *reelDragTracker) push(at time.Time, y float32) float32 {
	dy := y - t.lastY
	t.lastY = y
	t.samples[t.head] = reelDragSample{at: at, y: y}
	t.head = (t.head + 1) % len(t.samples)
	if t.count < len(t.samples) {
		t.count++
	}
	return dy
}

func (t *reelDragTracker) velocity(now time.Time) (vy float32, ok bool) {
	if t.count < 2 {
		return 0, false
	}
	latestIdx := (t.head - 1 + len(t.samples)) % len(t.samples)
	latest := t.samples[latestIdx]
	const window = 100 * time.Millisecond
	if now.Sub(latest.at) > window {
		return 0, false
	}
	oldest := latest
	for i := 1; i < t.count; i++ {
		idx := (latestIdx - i + len(t.samples)) % len(t.samples)
		s := t.samples[idx]
		if latest.at.Sub(s.at) > window {
			break
		}
		oldest = s
	}
	dt := latest.at.Sub(oldest.at).Seconds()
	if dt <= 1e-4 {
		return 0, false
	}
	v := float32(float64(latest.y-oldest.y) / dt)
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0, false
	}
	return v, true
}

// reelColumnMotion owns one mounted column's paint-time Animated position and
// mirrors its Settled state through a signal so Draw never calls Settled().
type reelColumnMotion struct {
	anim       *ui.Animated
	settledSig *ui.Signal[bool]
	lastTarget float32
	hasTarget  bool
}

func newReelColumnMotion(initial float32, onSettle func(*reelColumnMotion)) *reelColumnMotion {
	anim := ui.NewAnimated(initial, reelSnapSpring)
	settledSig := ui.NewSignal(true).OwnedWrite()
	m := &reelColumnMotion{
		anim:       anim,
		settledSig: settledSig,
		lastTarget: initial,
		hasTarget:  true,
	}
	initialized := false
	ui.Watch(anim.Settled, func(settled, _ bool) {
		settledSig.Set(settled)
		if initialized && settled && onSettle != nil {
			onSettle(m)
		}
		initialized = true
	})
	return m
}

func (m *reelColumnMotion) jumpAtRest(v float32) {
	m.lastTarget = v
	m.hasTarget = true
	m.anim.Jump(v)
	m.anim.Stop()
}

func (m *reelColumnMotion) sync(col *calendarcore.ReelColumnState, domain calendarcore.ReelDomain, spec calendarcore.ReelColSpec, draft time.Time, reduced, unavailable bool) {
	if col == nil {
		return
	}
	still := reduced || unavailable
	switch {
	case col.Dragging && col.DragMoved && !col.ForceJump && !unavailable:
		vis := col.DragRaw
		if reduced {
			vis = float32(calendarcore.NearestReelSlot(vis, domain.IndexFor(draft, spec.Kind), spec))
		} else if !spec.Cyclic {
			_, hi := calendarcore.ColumnBoundsRange(spec, draft)
			vis = ui.Rubberband(vis, 0, float32(hi), 2.1)
		}
		col.Shown = vis
		m.jumpAtRest(vis)
	case still || col.ForceJump:
		col.ForceJump = false
		col.UseFlingVel = false
		col.Shown = col.Target
		if !m.hasTarget || m.lastTarget != col.Target || !m.settledSig.Peek() || m.anim.Peek() != col.Target {
			m.jumpAtRest(col.Target)
		}
	default:
		if !m.hasTarget || m.lastTarget != col.Target || col.UseFlingVel {
			anim := reelSnapSpring
			useFling := col.UseFlingVel
			if useFling {
				anim.Spring.Velocity = col.FlingVel
				col.UseFlingVel = false
			}
			m.lastTarget = col.Target
			m.hasTarget = true
			if m.anim.Peek() != col.Target || useFling {
				m.settledSig.Set(false)
			}
			m.anim.Animate(col.Target, anim)
		}
		col.Shown = m.anim.Peek()
	}
}
