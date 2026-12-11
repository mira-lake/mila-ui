package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Keep data invalidation separate from cursor movement. A detached state
// needs no window resources or signal writes until its first mount.
type changes struct {
	data, cursor *ui.Signal[uint64]
}

func (v *changes) init() {
	if v.data == nil {
		v.data = ui.NewSignal(uint64(0))
		v.cursor = ui.NewSignal(uint64(0))
	}
}

func notify(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

func source[T any](value T, read func() T) func() T {
	if read != nil {
		return read
	}
	return func() T { return value }
}

type plotMotion struct {
	area             ui.Element
	ctx              *ui.Context
	reduced, visible ui.Reader[bool]
	disabled         func() bool
	pace             ui.Reader[motion.FramePace]
	cancel           func()
	stop             func()
	paused, queued   bool
}

func bindPlotMotion(area ui.Element, disabled func() bool, reduced ui.Reader[bool], stop func()) *plotMotion {
	c := ui.Current()
	m := &plotMotion{ctx: c, area: area, reduced: reduced, disabled: disabled, visible: area.InView(ui.InViewOptions{}), pace: motion.PaceOf(motion.CadenceInteractive), stop: stop}
	ui.OnCleanup(m.clear)
	first := true
	ui.Watch(func() bool {
		shown := m.visible.Get()
		return c.WindowHidden().Get() || !c.WindowActive().Get() || disabled() || reduced.Get() || !shown
	}, func(off, _ bool) {
		if !first && off {
			m.settle()
			area.Repaint()
		}
		first = false
	})
	return m
}

func (m *plotMotion) clear() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

func (m *plotMotion) settle() { m.clear(); m.stop(); m.paused = false }

func (m *plotMotion) still() bool {
	c := m.ctx
	return m.reduced.Peek() || ui.Untrack(m.disabled) || c.WindowHidden().Peek() || !c.WindowActive().Peek() || !m.visible.Peek() && m.area.LayoutBounds().W > 0
}

// Sample late ancestor changes at paint. The next update consumes the
// settled endpoints before it can retarget an interrupted transition.
func (m *plotMotion) active(p *ui.Painter, r ui.Rect) bool {
	active := !p.Disabled() && !m.reduced.Peek() && paintutil.PaintActive(m.ctx, r, p.Visible())
	if !active {
		m.paused = true
		if m.cancel != nil {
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
	if m.cancel != nil {
		return
	}
	fps := m.pace.Peek().EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		p.RepaintNext()
		return
	}
	m.cancel = m.ctx.After(time.Duration(float32(time.Second)/max(1, fps)), func() {
		m.cancel = nil
		if m.paused || m.still() {
			m.settle()
			return
		}
		m.area.Repaint()
	})
}

// A retarget may arrive between frames. Start at the last displayed pose
// and measure elapsed time from the first paint of the new destination.
type motionStart struct {
	pending bool
	painted time.Time
}

func (s *motionStart) sample(now time.Time) time.Time {
	if !s.painted.IsZero() {
		return s.painted
	}
	return now
}

func (s *motionStart) prepare(before, after time.Time) {
	if !after.Equal(before) {
		s.pending = !after.IsZero()
	}
}

func (s *motionStart) align(start *time.Time, now time.Time) {
	s.painted = now
	if s.pending && !start.IsZero() {
		*start = now
	}
	s.pending = false
}
