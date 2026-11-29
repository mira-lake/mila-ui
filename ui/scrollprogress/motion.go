package scrollprogress

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	springPrecision = 0.0005
	accessSyncDelta = 0.005
)

// springOmega defines the natural angular frequency of a critically damped
// spring matching theme.DurationSlow (260 ms): responsive during continuous
// scrolling, smooth across discrete wheel ticks, and strictly overshoot-free
// from rest.
var springOmega = 2 * math.Pi / theme.DurationSlow.Seconds()

type springState struct {
	initialized  bool
	value        float64
	velocity     float64
	target       float64
	at           time.Time
	moving       bool
	forceSnap    bool
	builtAt      time.Time
	pendingPaint bool
	hasSource    bool
	lastScroll   *ui.ScrollState
	lastExplicit bool
}

func (s *springState) prepareBuild(now time.Time, scroll *ui.ScrollState, explicit, snap bool) {
	if s.hasSource && (s.lastExplicit != explicit || (!explicit && s.lastScroll != scroll)) {
		s.forceSnap = true
	}
	s.hasSource = true
	s.lastExplicit = explicit
	if explicit {
		s.lastScroll = nil
	} else {
		s.lastScroll = scroll
	}
	if !s.builtAt.IsZero() && !now.Equal(s.builtAt) && s.pendingPaint {
		s.forceSnap = true
	}
	s.builtAt = now
	s.pendingPaint = true
	if snap {
		s.forceSnap = true
	}
}

func (s *springState) samplePaint(p *ui.Painter, c *ui.Context, r ui.Rect, liveTarget float32, liveScrollable, snap, disabledNow bool) float32 {
	s.pendingPaint = false
	now := p.Now()
	goal := float64(clamp01(liveTarget))

	if snap || !liveScrollable || !s.initialized || s.forceSnap || disabledNow || !paintutil.PaintActive(c, r, p.Visible()) {
		s.value = goal
		s.target = goal
		s.velocity = 0
		s.at = now
		s.moving = false
		s.initialized = true
		s.forceSnap = false
		return float32(goal)
	}

	if s.moving {
		dt := now.Sub(s.at).Seconds()
		if dt > 0 {
			s.advance(dt)
		}
	}
	s.at = now

	if goal != s.target {
		s.target = goal
		if math.Abs(s.value-s.target) > springPrecision || math.Abs(s.velocity) > springPrecision*springOmega {
			s.moving = true
		} else {
			s.value = s.target
			s.velocity = 0
			s.moving = false
		}
	}

	if s.moving {
		p.AnimationFrame()
	}
	return clamp01(float32(s.value))
}

func (s *springState) advance(dt float64) {
	x := s.value - s.target
	b := s.velocity + springOmega*x
	decay := math.Exp(-springOmega * dt)
	s.value = s.target + (x+b*dt)*decay
	s.velocity = (s.velocity - springOmega*b*dt) * decay

	if s.value <= 0 {
		s.value = 0
		if s.velocity < 0 {
			s.velocity = 0
		}
	} else if s.value >= 1 {
		s.value = 1
		if s.velocity > 0 {
			s.velocity = 0
		}
	}

	if math.Abs(s.value-s.target) <= springPrecision && math.Abs(s.velocity) <= springPrecision*springOmega {
		s.value = s.target
		s.velocity = 0
		s.moving = false
	}
}
