package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"time"
)

type workingAfterglow = workingcore.WorkingAfterglow

type workingBarMotion struct {
	last   time.Time
	Moving bool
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
	if moving && m.Moving && dt > 0 && dt <= 250*time.Millisecond {
		m.phase += float32(dt) / float32(3800*time.Millisecond)
		if m.phase >= 1 {
			m.phase -= 1
		}
	}
	m.last, m.Moving = now, moving
	m.frame.X, m.frame.Width, m.frame.Phase = r.X, r.W, m.phase
	m.frame.Strength = m.fade.Step(now, moving, animate)
	if moving && workingTextAnimated || !moving && m.frame.Strength > 0 {
		p.AnimationFrameRate(30)
	}
}
