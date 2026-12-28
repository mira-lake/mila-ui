package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Keep data invalidation separate from cursor movement. A detached state
// needs no window resources or signal writes until its first mount.
type changes struct {
	data, cursor  *ui.Signal[uint64]
	host, removed uint64
	inspecting    bool
}

func (v *changes) bind(owner plotInspection, inspect func(string)) {
	if v.data == nil {
		v.data = ui.NewSignal(uint64(0))
		v.cursor = ui.NewSignal(uint64(0))
	}
	if inspect == nil {
		return
	}
	seen := v.removed
	ui.Watch(v.data.Get, func(_, _ uint64) {
		if seen != v.removed {
			seen = v.removed
			if owner.InspectedID() == "" {
				v.call(inspect, "")
			}
		}
	})
}

// Keep host-driven invalidation separate from input callbacks. A replacement
// inside OnInspect is already known to the caller and must not echo back.
func (v *changes) replaced(before, after string) {
	if before != "" && after == "" {
		v.host++
		if !v.inspecting {
			v.removed++
		}
	}
}

func (v *changes) call(inspect func(string), id string) {
	v.inspecting = true
	defer func() { v.inspecting = false }()
	inspect(id)
}

func notify(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

type plotMotion struct {
	area           ui.Element
	ctx            *ui.Context
	reduced        ui.Reader[bool]
	gate           *overlay.AvailabilityGate
	pace           ui.Reader[motion.FramePace]
	pacer          *mount.FramePacer
	stop           func()
	onWake         func()
	paused, queued bool
	wakeLoop       *ui.FrameLoop
}

func plotPace() ui.Reader[motion.FramePace] { return motion.PaceOf(motion.CadenceInteractive) }

func bindPlotMotion(area ui.Element, disabled, reduced ui.Reader[bool], stop func()) *plotMotion {
	return newPlotMotion(area, disabled, reduced, plotPace(), stop)
}

func newPlotMotion(area ui.Element, disabled, reduced ui.Reader[bool], pace ui.Reader[motion.FramePace], stop func()) *plotMotion {
	c := ui.Current()
	m := &plotMotion{
		ctx:     c,
		area:    area,
		reduced: reduced,
		gate:    overlay.TrackAvailability(area, disabled, nil),
		pace:    pace,
		stop:    stop,
	}
	m.pacer = mount.NewFrameWake(c, func() {
		if m.paused || m.reduced.Peek() || !m.gate.Peek().CanAnimate() {
			m.settle()
			return
		}
		if m.onWake != nil {
			m.onWake()
		}
		if m.area.Valid() {
			m.area.Repaint()
		}
	})
	ui.OnCleanup(func() {
		m.clear()
		m.area = ui.Element{}
	})
	first := true
	ui.Watch(func() bool {
		return !m.gate.Get().CanAnimate() || reduced.Get()
	}, func(off, _ bool) {
		if !first && off {
			m.settle()
			if m.area.Valid() {
				m.area.Repaint()
			}
		}
		first = false
	})
	return m
}

// Only trends move retained readouts with painted marks. On display-paced
// frames, update before layout using the same clock as the upcoming paint.
func bindTrendMotion(area ui.Element, disabled, reduced ui.Reader[bool], pace ui.Reader[motion.FramePace], stop func()) *plotMotion {
	m := newPlotMotion(area, disabled, reduced, pace, stop)
	m.wakeLoop = ui.OnFrame(func(ui.Frame) bool {
		if m.area.Valid() && m.onWake != nil && !m.paused && !m.still() {
			m.onWake()
		}
		return false
	})
	m.wakeLoop.Stop()
	return m
}

func (m *plotMotion) clear() {
	m.pacer.Cancel()
	if m.wakeLoop != nil {
		m.wakeLoop.Stop()
	}
}

func (m *plotMotion) settle() {
	m.clear()
	m.stop()
	m.paused = false
}

// still reports synchronous motion suppression prior to paint. Inherited
// disabled changes are gated directly by Painter.Disabled during paint so a
// same-frame enable+revise transition starts immediately without waiting a
// frame for the passive disabled probe to post.
func (m *plotMotion) still() bool {
	a := m.gate.Peek()
	a.Disabled = false // Painter.Disabled supplies the current frame's value.
	return m.reduced.Peek() || !a.CanAnimate()
}

// Sample late ancestor changes at paint. The next update consumes the
// settled endpoints before it can retarget an interrupted transition.
func (m *plotMotion) active(p *ui.Painter, r ui.Rect) bool {
	active := !p.Disabled() && !m.still() && paintutil.VisibleOverlap(r, p.Visible())
	if !active {
		m.paused = true
		if m.pacer.Pending() {
			m.pacer.Cancel()
			m.deferSettle()
		}
	}
	return active && !m.paused
}

// Late disabled styles are only available while painting. Coalesce
// cleanup and recheck ownership after the frame, including rapid retargets.
func (m *plotMotion) deferSettle() {
	if m.queued {
		return
	}
	m.queued = true
	m.ctx.Post(func() {
		m.queued = false
		if m.area.Valid() && m.paused {
			m.settle()
		}
	})
}

func (m *plotMotion) next(p *ui.Painter) {
	if m.pacer.Pending() {
		return
	}
	m.pacer.Request(p, m.pace.Peek())
	if !m.pacer.Pending() && m.onWake != nil {
		m.wakeLoop.Start()
	}
}

// A retarget may arrive between frames. Start at the last displayed pose
// and measure elapsed time from the first paint of the new destination.
type motionStart struct {
	pending, changed, consecutive bool
	painted                       time.Time
}

func (s *motionStart) sample(now time.Time) time.Time {
	if !s.painted.IsZero() {
		return s.painted
	}
	return now
}

func (s *motionStart) prepare(changed bool, start time.Time) {
	if start.IsZero() {
		s.clear()
		return
	}
	if changed {
		s.changed = true
		// Isolated retargets preserve the last pose for one frame. A stream
		// advances from that pose by the actual time between paints.
		s.pending = !s.consecutive
	}
}

func (s *motionStart) align(start *time.Time, now time.Time) {
	// A layout pass can repaint the same frame more than once.
	if now.Equal(s.painted) && !s.changed {
		return
	}
	s.consecutive, s.changed = s.changed, false
	s.painted = now
	if s.pending && !start.IsZero() {
		*start = now
	}
	s.pending = false
}

func (s *motionStart) clear() {
	*s = motionStart{}
}
