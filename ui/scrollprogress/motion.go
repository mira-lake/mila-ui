package scrollprogress

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const springPrecision = 0.0005

// springOmega and hoverOmega define natural angular frequencies for critically
// damped springs aligned with theme.DurationSlow (scroll glide) and
// theme.DurationFast (scrub hover thickness and ring hover arrow), strictly
// overshoot-free from rest.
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
	if math.IsNaN(goal) || math.IsInf(goal, 0) {
		goal = 0
	}
	goal = min(max(goal, 0), 1)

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
	scalar    scalarSpring
	forceSnap bool
}

func (s *springState) requestSnap(snap bool) {
	if snap {
		s.forceSnap = true
	}
}

func (s *springState) samplePaint(p *ui.Painter, c *ui.Context, r ui.Rect, liveTarget float32, liveScrollable, snap, disabledNow bool, pace motion.FramePace) float32 {
	goal := float64(uimath.Clamp01Finite(liveTarget))
	immediate := snap || !liveScrollable || s.forceSnap || disabledNow || !paintutil.PaintActive(c, r, p.Visible())
	s.forceSnap = false

	shown, moving := s.scalar.sample(p.Now(), goal, springOmega, immediate)
	if moving {
		motion.RequestFrame(p, pace)
	}
	return shown
}

type progressModel struct {
	target     float32
	scrollable bool
	reduced    bool
}

type progressModelReader struct {
	ver *ui.Memo[uint64]
	cur progressModel
}

func (r *progressModelReader) get() progressModel {
	r.ver.Get()
	return r.cur
}

func (r *progressModelReader) peek() progressModel {
	r.ver.Peek()
	return r.cur
}

func newProgressModelMemo(scroll *ui.ScrollState, progress func() float32, reduced ui.Reader[bool]) *progressModelReader {
	r := &progressModelReader{}
	has := false
	r.ver = readers.VersionMemo(func() bool {
		frac, scrollable := resolveSource(scroll, progress)
		next := progressModel{
			target:     frac,
			scrollable: scrollable,
			reduced:    reduced.Get(),
		}
		if has && next == r.cur {
			return false
		}
		r.cur = next
		has = true
		return true
	})
	return r
}

func newTokenStampMemo(tokens ui.Reader[*theme.Tokens]) *ui.Memo[uint64] {
	return ui.NewMemo(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	})
}

type surfaceWatchKey struct {
	model    progressModel
	tokStamp uint64
	avail    overlay.Availability
	pace     motion.FramePace
}

func watchProgressSurface(
	c *ui.Context,
	alive *bool,
	surface *ui.Element,
	modelMemo *progressModelReader,
	tokStampMemo *ui.Memo[uint64],
	avail *overlay.AvailabilityGate,
	pace ui.Reader[motion.FramePace],
	spring *springState,
	noSpring bool,
	isScrubbing func() bool,
	onAvailability func(a overlay.Availability, scrollable bool),
) {
	watchInit := false
	dirtyWhileOffscreen := false
	var next, prev surfaceWatchKey
	readers.Watch(func() bool {
		next = surfaceWatchKey{
			model:    modelMemo.get(),
			tokStamp: tokStampMemo.Get(),
			avail:    avail.Get(),
			pace:     pace.Get(),
		}
		return watchInit && next == prev
	}, func() {
		if !*alive {
			return
		}
		cur := next
		old := prev
		first := !watchInit
		prev = cur
		watchInit = true

		canAnim := cur.avail.CanAnimate()
		snap := cur.model.reduced || noSpring || c.Instant() || !canAnim || !cur.model.scrollable || (isScrubbing != nil && isScrubbing())
		spring.requestSnap(snap)
		if onAvailability != nil {
			onAvailability(cur.avail, cur.model.scrollable)
		}
		if first {
			return
		}

		// Only repaint when visible and a visual input changed (avoid waking
		// an already-settled idle surface solely because InView flipped true).
		changedVisual := cur.model != old.model ||
			cur.avail.Disabled != old.avail.Disabled ||
			cur.tokStamp != old.tokStamp ||
			cur.avail.Inactive != old.avail.Inactive ||
			cur.pace != old.pace ||
			(!cur.avail.Hidden && old.avail.Hidden)
		visible := !cur.avail.Hidden && (cur.avail.InView || cur.avail.BeforeLayout)
		if !visible {
			if changedVisual {
				dirtyWhileOffscreen = true
			}
			return
		}
		if (changedVisual || dirtyWhileOffscreen) && surface.Valid() {
			dirtyWhileOffscreen = false
			surface.Repaint()
		}
	})
}

type barState struct {
	spring        springState
	hover         scalarSpring
	scrubbing     bool
	dragCut       bool
	hasLastSeek   bool
	lastSeek      float32
	rtl           bool
	hasDragGeom   bool
	dragAxisStart float32
	dragAxisLen   float32
	dragRTL       bool
}

func (s *barState) beginDragGeom(bounds ui.Rect, pos Position) {
	if pos.vertical() {
		s.dragAxisStart, s.dragAxisLen = bounds.Y, bounds.H
	} else {
		s.dragAxisStart, s.dragAxisLen = bounds.X, bounds.W
	}
	s.dragRTL = s.rtl
	s.hasDragGeom = true
}

func (s *barState) sameDragGeom(bounds ui.Rect, pos Position) bool {
	if !s.hasDragGeom {
		return true
	}
	var start, length float32
	if pos.vertical() {
		start, length = bounds.Y, bounds.H
	} else {
		if s.rtl != s.dragRTL {
			return false
		}
		start, length = bounds.X, bounds.W
	}
	return math.Abs(float64(start-s.dragAxisStart)) <= 0.5 && math.Abs(float64(length-s.dragAxisLen)) <= 0.5
}

func (s *barState) endScrub(cut bool) {
	s.scrubbing = false
	s.dragCut = cut
	s.hasLastSeek = false
	s.hasDragGeom = false
}
