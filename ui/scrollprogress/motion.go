package scrollprogress

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	springPrecision = 0.0005
	accessSyncDelta = 0.005
)

func accessChanged(built, live float32) bool {
	return math.Abs(float64(live-built)) >= accessSyncDelta || formatPercent(live) != formatPercent(built)
}

// springOmega and hoverOmega define natural angular frequencies for critically
// damped springs aligned with theme.DurationSlow (scroll glide) and
// theme.DurationFast (scrub hover thickness), strictly overshoot-free from rest.
var (
	springOmega = 2 * math.Pi / theme.DurationSlow.Seconds()
	hoverOmega  = 2 * math.Pi / theme.DurationFast.Seconds()
)

type scalarSpring struct {
	initialized bool
	value       float64
	velocity    float64
	target      float64
	at          time.Time
	moving      bool
}

func (s *scalarSpring) sample(now time.Time, goal, omega float64, snap bool) (float32, bool) {
	if snap || !s.initialized {
		s.value = goal
		s.target = goal
		s.velocity = 0
		s.at = now
		s.moving = false
		s.initialized = true
		return uimath.Clamp01Finite(float32(goal)), false
	}

	if s.moving {
		dt := now.Sub(s.at).Seconds()
		if dt > 0 {
			s.advance(dt, omega)
		}
	}
	s.at = now

	if goal != s.target {
		s.target = goal
		if math.Abs(s.value-s.target) > springPrecision || math.Abs(s.velocity) > springPrecision*omega {
			s.moving = true
		} else {
			s.value = s.target
			s.velocity = 0
			s.moving = false
		}
	}

	return uimath.Clamp01Finite(float32(s.value)), s.moving
}

func (s *scalarSpring) advance(dt, omega float64) {
	x := s.value - s.target
	b := s.velocity + omega*x
	decay := math.Exp(-omega * dt)
	s.value = s.target + (x+b*dt)*decay
	s.velocity = (s.velocity - omega*b*dt) * decay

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

	if math.Abs(s.value-s.target) <= springPrecision && math.Abs(s.velocity) <= springPrecision*omega {
		s.value = s.target
		s.velocity = 0
		s.moving = false
	}
}

type springState struct {
	scalar       scalarSpring
	forceSnap    bool
	builtAt      time.Time
	pendingPaint bool
	hasSource    bool
	lastScroll   *ui.ScrollState
	lastExplicit bool
}

func (s *springState) willRebind(scroll *ui.ScrollState, explicit bool) bool {
	return s.hasSource && (s.lastExplicit != explicit || (!explicit && s.lastScroll != scroll))
}

func (s *springState) prepareBuild(now time.Time, scroll *ui.ScrollState, explicit, snap bool) {
	if s.willRebind(scroll, explicit) {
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

func (s *springState) samplePaint(p *ui.Painter, c *ui.Context, r ui.Rect, liveTarget float32, liveScrollable, snap, disabledNow bool, pace motion.FramePace) float32 {
	s.pendingPaint = false
	goal := float64(uimath.Clamp01Finite(liveTarget))
	immediate := snap || !liveScrollable || s.forceSnap || disabledNow || !paintutil.PaintActive(c, r, p.Visible())
	s.forceSnap = false

	shown, moving := s.scalar.sample(p.Now(), goal, springOmega, immediate)
	if moving {
		motion.RequestFrame(p, pace)
	}
	return shown
}

type barState struct {
	spring       springState
	hover        scalarSpring
	lateDisabled bool
	scrubbing    bool
	dragCut      bool
	pendingSeek  seekPhase
	pendingFrac  float32
	hasLastSeek  bool
	lastSeek     float32
	glideTaken   bool
	glideTarget  float32
}

type seekPhase uint8

const (
	noSeek seekPhase = iota
	heldSeek
	releaseSeek
)

func (s *barState) endScrub(cut bool) {
	s.scrubbing = false
	s.pendingSeek = noSeek
	s.dragCut = cut
	s.hasLastSeek = false
	s.glideTaken = false
}
