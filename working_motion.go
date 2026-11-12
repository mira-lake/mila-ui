package mila

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const workingFadeDuration = 300 * time.Millisecond

// workingAfterglow retains light after movement stops, without advancing it.
type workingAfterglow struct {
	active bool
	stop   time.Time
}

func (f *workingAfterglow) step(now time.Time, active, animate bool) float32 {
	if !animate {
		*f = workingAfterglow{}
		return 0
	}
	if active {
		f.active, f.stop = true, time.Time{}
		return 1
	}
	if f.active {
		f.active, f.stop = false, now
	}
	if f.stop.IsZero() {
		return 0
	}
	t := float32(now.Sub(f.stop)) / float32(workingFadeDuration)
	if t >= 1 {
		f.stop = time.Time{}
		return 0
	}
	return 1 - max(t, 0)
}

type workingBarMotion struct {
	last   time.Time
	moving bool
	phase  float32
	fade   workingAfterglow
	frame  workingTextFrame
}

func (m *workingBarMotion) paint(p *ui.Painter, r ui.Rect, active, animate bool) {
	now := p.Now()
	moving := active && animate
	dt := now.Sub(m.last)
	if dt > 250*time.Millisecond && !active {
		m.fade = workingAfterglow{}
	}
	if moving && m.moving && dt > 0 && dt <= 250*time.Millisecond {
		m.phase += float32(dt) / float32(3800*time.Millisecond)
		if m.phase >= 1 {
			m.phase -= 1
		}
	}
	m.last, m.moving = now, moving
	m.frame.X, m.frame.Width, m.frame.Phase = r.X, r.W, m.phase
	m.frame.Strength = m.fade.step(now, moving, animate)
	if moving && workingTextAnimated || !moving && m.frame.Strength > 0 {
		p.AnimationFrameRate(30)
	}
}
