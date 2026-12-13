package mount

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// FramePacer keeps the earliest requested repaint deadline for one element or
// custom wake callback.
type FramePacer struct {
	c      *ui.Context
	target ui.Element
	wake   func()
	alive  bool
	cancel func()
	dueAt  time.Time
}

// NewFramePacer cancels pending work when the element is unmounted.
func NewFramePacer(c *ui.Context, target ui.Element) *FramePacer {
	if c == nil {
		c = ui.Current()
	}
	fp := &FramePacer{
		c:      c,
		target: target,
		alive:  true,
	}
	ui.OnCleanup(func() {
		fp.alive = false
		fp.Cancel()
	})
	return fp
}

// NewFrameWake creates a FramePacer that invokes wake when its timer expires
// instead of repainting a single target element.
func NewFrameWake(c *ui.Context, wake func()) *FramePacer {
	if c == nil {
		c = ui.Current()
	}
	fp := &FramePacer{
		c:     c,
		wake:  wake,
		alive: true,
	}
	ui.OnCleanup(func() {
		fp.alive = false
		fp.Cancel()
	})
	return fp
}

// Cancel cancels any pending repaint.
func (fp *FramePacer) Cancel() {
	if fp == nil {
		return
	}
	if fp.cancel != nil {
		fp.cancel()
		fp.cancel = nil
		fp.dueAt = time.Time{}
	}
}

// scheduleAfter schedules a wakeup relative to the supplied frame time.
func (fp *FramePacer) scheduleAfter(now time.Time, delay time.Duration) {
	if fp == nil || !fp.alive {
		return
	}
	at := now.Add(delay)
	if fp.cancel != nil && !at.Before(fp.dueAt) {
		return
	}
	fp.Cancel()
	fp.dueAt = at
	fp.cancel = fp.c.After(delay, func() {
		fp.cancel = nil
		fp.dueAt = time.Time{}
		if !fp.alive {
			return
		}
		if fp.wake != nil {
			fp.wake()
		} else if fp.target.Valid() {
			fp.target.Repaint()
		}
	})
}

// Request schedules a paint at the effective frame rate.
func (fp *FramePacer) Request(p *ui.Painter, pace motion.FramePace) {
	if fp == nil || !fp.alive || p == nil {
		return
	}
	fps := pace.EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		fp.Cancel()
		p.AnimationFrame()
		return
	}
	fp.scheduleAfter(p.Now(), motion.FrameTimerDelay(float64(fps)))
}

// Pending reports whether a timer is waiting to repaint the element.
func (fp *FramePacer) Pending() bool { return fp != nil && fp.cancel != nil }

// Schedule limits the delay to the time left in a finite animation.
func (fp *FramePacer) Schedule(pace motion.FramePace, accelerated bool, remaining time.Duration) {
	if fp == nil || !fp.alive || (fp.wake == nil && !fp.target.Valid()) {
		return
	}
	fps := pace.EffectiveFPS(accelerated)
	if fps <= 0 {
		fps = motion.FPS60
	}
	delay := motion.FrameTimerDelay(float64(fps))
	if remaining > 0 && remaining < delay {
		delay = remaining
	}
	fp.scheduleAfter(fp.c.Now(), delay)
}
