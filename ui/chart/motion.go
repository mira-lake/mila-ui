package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

type plotMotion struct {
	area             ui.Element
	ctx              *ui.Context
	reduced, visible ui.Reader[bool]
	pace             ui.Reader[motion.FramePace]
	pacer            *mount.FramePacer
	stop             func()
	onWake           func()
	paused, queued   bool
}

func bindPlotMotion(area ui.Element, disabled, reduced ui.Reader[bool], stop func()) *plotMotion {
	c := ui.Current()
	m := &plotMotion{
		ctx:     c,
		area:    area,
		reduced: reduced,
		visible: area.InView(ui.InViewOptions{}),
		pace:    motion.PaceOf(motion.CadenceInteractive),
		stop:    stop,
	}
	m.pacer = mount.NewFrameWake(c, func() {
		if m.paused || m.still() {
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
		shown := m.visible.Get()
		return c.WindowHidden().Get() || !c.WindowActive().Get() || disabled.Get() || reduced.Get() || !shown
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

func (m *plotMotion) clear() {
	m.pacer.Cancel()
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
	c := m.ctx
	return m.reduced.Peek() || c.WindowHidden().Peek() || !c.WindowActive().Peek() || (!m.visible.Peek() && m.area.Valid() && m.area.LayoutBounds().W > 0)
}

// Sample late ancestor changes at paint. The next update consumes the
// settled endpoints before it can retarget an interrupted transition.
func (m *plotMotion) active(p *ui.Painter, r ui.Rect) bool {
	active := !p.Disabled() && !m.reduced.Peek() && paintutil.PaintActive(m.ctx, r, p.Visible())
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

func (s *motionStart) clear() {
	s.pending = false
}
