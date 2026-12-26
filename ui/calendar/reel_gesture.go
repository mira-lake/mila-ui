package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var reelSnapSpring = ui.Animation{
	Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0,
		Precision: 0.001,
	},
}

type reelDragTracker struct {
	samples motion.DragSamples
}

func (t *reelDragTracker) reset(at time.Time, y float32) {
	t.samples = motion.DragSamples{}
	t.samples.Push(at, y)
}

func (t *reelDragTracker) push(at time.Time, y float32) float32 {
	return t.samples.Push(at, y)
}

func (t *reelDragTracker) velocity(now time.Time) (float32, bool) {
	dy, dt := t.samples.Travel(now)
	if dt <= 1e-4 {
		return 0, false
	}
	v := float32(float64(dy) / dt)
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
}

func newReelColumnMotion(initial float32, onSettle func(*reelColumnMotion)) *reelColumnMotion {
	anim := ui.NewAnimated(initial, reelSnapSpring)
	settledSig := ui.NewSignal(true).OwnedWrite()
	m := &reelColumnMotion{
		anim:       anim,
		settledSig: settledSig,
		lastTarget: initial,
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
			vis = float32(calendarcore.NearestReelSlot(vis, domain.IndexFor(draft, spec.Kind)-col.SlotBase, spec))
		} else if !spec.Cyclic {
			_, hi := calendarcore.ColumnBoundsRange(spec, draft)
			vis = ui.Rubberband(vis, -float32(col.SlotBase), float32(hi-col.SlotBase), 2.1)
		}
		col.Shown = vis
		if m.lastTarget != vis || !m.settledSig.Peek() || m.anim.Peek() != vis {
			m.jumpAtRest(vis)
		}
	case still || col.ForceJump:
		col.ForceJump = false
		col.UseFlingVel = false
		col.Shown = col.Target
		if m.lastTarget != col.Target || !m.settledSig.Peek() || m.anim.Peek() != col.Target {
			m.jumpAtRest(col.Target)
		}
	default:
		if m.lastTarget != col.Target || col.UseFlingVel {
			anim := reelSnapSpring
			useFling := col.UseFlingVel
			if useFling {
				anim.Spring.Velocity = col.FlingVel
				col.UseFlingVel = false
			}
			m.lastTarget = col.Target
			if m.anim.Peek() != col.Target || useFling {
				m.settledSig.Set(false)
			}
			m.anim.Animate(col.Target, anim)
		}
		col.Shown = m.anim.Peek()
	}
}
