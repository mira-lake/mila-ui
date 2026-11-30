package notificationcenter

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	bellViewBox       = float32(24)
	bellStrokeWidth   = float32(2)
	bellOpenAngle     = float32(-12)
	bellBodyPivotX    = float32(12)
	bellBodyPivotY    = float32(3)
	bellClapperPivotX = float32(12)
	bellClapperPivotY = float32(12)

	bellTiltDuration = theme.DurationNormal
	bellRingDuration = 5 * theme.DurationFast
	bellTiltMinStep  = bellTiltDuration / 180

	bellRingOmega       = 2 * math.Pi * 3.75
	bellRingDamping     = 4.6
	bellRingBaseVel     = 605.0
	bellRingOpenScale   = 0.55
	bellRingBurstGain   = 0.72
	bellRingMaxAmpScale = 1.20
	bellTailStart       = 0.80

	bellClapperLagSec   = 0.042
	bellClapperGain     = 0.58
	bellClapperMaxDeg   = 14.0
	bellClapperBlendSec = 0.055
)

type bellVecOp uint8

const (
	bellMove bellVecOp = iota
	bellLine
	bellCube
)

type bellVecCmd struct {
	op                   bellVecOp
	x1, y1, x2, y2, x, y float32
}

type bellAffine struct {
	a, b, c, d, e, f float32
}

// Precomputed cubic Bezier geometry on the 24x24 icon grid for the bell body
// and clapper strokes so rest and open-tilt frames stay allocation-free.
var bellBodyCmds = [...]bellVecCmd{
	{op: bellMove, x: 3.262, y: 15.326},
	{op: bellCube, x1: 2.99509, y1: 15.61855, x2: 2.92596, y2: 16.04104, x: 3.08571, y: 16.40340},
	{op: bellCube, x1: 3.24546, y1: 16.76576, x2: 3.60399, y2: 16.99971, x: 4.00000, y: 17.00000},
	{op: bellLine, x: 20, y: 17},
	{op: bellCube, x1: 20.39596, y1: 17.00014, x2: 20.75472, y2: 16.76664, x: 20.91489, y: 16.40451},
	{op: bellCube, x1: 21.07506, y1: 16.04239, x2: 21.00648, y2: 15.61987, x: 20.74000, y: 15.32700},
	{op: bellCube, x1: 19.41, y1: 13.956, x2: 18, y2: 12.499, x: 18, y: 8},
	{op: bellCube, x1: 18.00000, y1: 4.68629, x2: 15.31371, y2: 2.00000, x: 12.00000, y: 2.00000},
	{op: bellCube, x1: 8.68629, y1: 2.00000, x2: 6.00000, y2: 4.68629, x: 6.00000, y: 8.00000},
	{op: bellCube, x1: 6, y1: 12.499, x2: 4.589, y2: 13.956, x: 3.262, y: 15.326},
}

var bellClapperCmds = [...]bellVecCmd{
	{op: bellMove, x: 10.268, y: 21},
	{op: bellCube, x1: 10.62528, y1: 21.61875, x2: 11.28551, y2: 21.99991, x: 12.00000, y: 21.99991},
	{op: bellCube, x1: 12.71449, y1: 21.99991, x2: 13.37472, y2: 21.61875, x: 13.73200, y: 21.00000},
}

var bellPathPool = sync.Pool{New: func() any { return &ui.Path{} }}

func bellFitAffine(ox, oy, scale float32) bellAffine {
	return bellAffine{a: scale, d: scale, e: ox, f: oy}
}

func bellRotateAffine(px, py, deg float32) bellAffine {
	rad := float64(deg) * math.Pi / 180
	cosR, sinR := float32(math.Cos(rad)), float32(math.Sin(rad))
	return bellAffine{
		a: cosR, b: sinR,
		c: -sinR, d: cosR,
		e: px - (cosR*px - sinR*py),
		f: py - (sinR*px + cosR*py),
	}
}

// then composes m followed by next (next * m).
func (m bellAffine) then(next bellAffine) bellAffine {
	return bellAffine{
		a: next.a*m.a + next.c*m.b,
		b: next.b*m.a + next.d*m.b,
		c: next.a*m.c + next.c*m.d,
		d: next.b*m.c + next.d*m.d,
		e: next.a*m.e + next.c*m.f + next.e,
		f: next.b*m.e + next.d*m.f + next.f,
	}
}

func (m bellAffine) apply(x, y float32) (float32, float32) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

func emitBellPath(dst *ui.Path, cmds []bellVecCmd, m bellAffine) {
	dst.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	for _, cmd := range cmds {
		switch cmd.op {
		case bellMove:
			x, y := m.apply(cmd.x, cmd.y)
			dst.MoveTo(x, y)
		case bellLine:
			x, y := m.apply(cmd.x, cmd.y)
			dst.LineTo(x, y)
		case bellCube:
			x1, y1 := m.apply(cmd.x1, cmd.y1)
			x2, y2 := m.apply(cmd.x2, cmd.y2)
			x, y := m.apply(cmd.x, cmd.y)
			dst.CubeTo(x1, y1, x2, y2, x, y)
		}
	}
}

func paintBell(p *ui.Painter, r ui.Rect, bodyDeg, clapperRelDeg float32, ink ui.Color) {
	if p == nil || r.W <= 0 || r.H <= 0 || ink.A == 0 {
		return
	}
	scale := min(r.W, r.H) / bellViewBox
	ox := r.X + (r.W-bellViewBox*scale)/2
	oy := r.Y + (r.H-bellViewBox*scale)/2
	sw := bellStrokeWidth * scale

	fit := bellFitAffine(ox, oy, scale)
	bodyRot := bellRotateAffine(bellBodyPivotX, bellBodyPivotY, bodyDeg)
	bodyMat := bodyRot.then(fit)
	clapperMat := bodyMat
	if clapperRelDeg != 0 {
		clapperMat = bellRotateAffine(bellClapperPivotX, bellClapperPivotY, clapperRelDeg).then(bodyRot).then(fit)
	}

	scratch := bellPathPool.Get().(*ui.Path)
	defer bellPathPool.Put(scratch)

	emitBellPath(scratch, bellBodyCmds[:], bodyMat)
	p.StrokePath(scratch, sw, ink)

	emitBellPath(scratch, bellClapperCmds[:], clapperMat)
	p.StrokePath(scratch, sw, ink)
}

type bellStateKey struct{}

type bellMotionState struct {
	owner       *State
	initialized bool
	open        bool
	lastUnread  int
	lastAt      time.Time

	tiltFrom   float32
	tiltTo     float32
	tiltStart  time.Time
	tiltDur    time.Duration
	tiltActive bool

	ringActive  bool
	ringStart   time.Time
	ringA       float64
	ringB       float64
	ringRelFrom float64
}

func bellTiltTarget(open bool) float32 {
	if open {
		return bellOpenAngle
	}
	return 0
}

func (st *bellMotionState) animating() bool {
	return st.tiltActive || st.ringActive
}

func (st *bellMotionState) snap(open bool) {
	target := bellTiltTarget(open)
	st.open = open
	st.tiltFrom = target
	st.tiltTo = target
	st.tiltStart = time.Time{}
	st.tiltDur = 0
	st.tiltActive = false
	st.ringActive = false
	st.ringStart = time.Time{}
	st.ringA = 0
	st.ringB = 0
	st.ringRelFrom = 0
	st.lastAt = time.Time{}
}

func (st *bellMotionState) sampleTime(now time.Time) time.Time {
	if !st.lastAt.IsZero() && now.Before(st.lastAt) {
		return st.lastAt
	}
	st.lastAt = now
	return now
}

// pruneFinished is the sole deadline cleanup path for both build and paint,
// retiring finished channels without redundant trigonometric evaluation.
func (st *bellMotionState) pruneFinished(now time.Time) time.Time {
	if !st.animating() {
		return now
	}
	at := st.sampleTime(now)
	if st.tiltActive && (st.tiltDur <= 0 || at.Sub(st.tiltStart) >= st.tiltDur) {
		st.tiltFrom = st.tiltTo
		st.tiltActive = false
		st.tiltStart = time.Time{}
		st.tiltDur = 0
	}
	if st.ringActive && at.Sub(st.ringStart) >= bellRingDuration {
		st.ringActive = false
		st.ringStart = time.Time{}
		st.ringA = 0
		st.ringB = 0
		st.ringRelFrom = 0
	}
	if !st.animating() {
		st.lastAt = time.Time{}
	}
	return at
}

func (st *bellMotionState) sampleTilt(at time.Time) float32 {
	if !st.tiltActive || st.tiltDur <= 0 {
		return st.tiltTo
	}
	elapsed := at.Sub(st.tiltStart)
	if elapsed <= 0 {
		return st.tiltFrom
	}
	if elapsed >= st.tiltDur {
		return st.tiltTo
	}
	u := float32(float64(elapsed) / float64(st.tiltDur))
	return st.tiltFrom + (st.tiltTo-st.tiltFrom)*ui.EaseOut(u)
}

func bellTailEnvelope(u float64) (val, derivPerU float64) {
	if u <= bellTailStart {
		return 1, 0
	}
	if u >= 1 {
		return 0, 0
	}
	span := 1 - bellTailStart
	s := (u - bellTailStart) / span
	// 1 - smoothstep(s) = 1 - (3s^2 - 2s^3)
	val = 1 - s*s*(3-2*s)
	derivPerU = (-6 * s * (1 - s)) / span
	return val, derivPerU
}

func bellSmoothstep(u float64) float64 {
	if u <= 0 {
		return 0
	}
	if u >= 1 {
		return 1
	}
	return u * u * (3 - 2*u)
}

func (st *bellMotionState) evalRawRing(sec float64) (pos, vel float64) {
	if sec <= 0 {
		// Hold the retrigger origin continuously across negative lag lookups so
		// the clapper stays C0 continuous as sec crosses bellClapperLagSec.
		return st.ringA, 0
	}
	env := math.Exp(-bellRingDamping * sec)
	cosW := math.Cos(bellRingOmega * sec)
	sinW := math.Sin(bellRingOmega * sec)
	pos = env * (st.ringA*cosW + st.ringB*sinW)
	vel = env * ((-bellRingDamping*st.ringA+bellRingOmega*st.ringB)*cosW +
		(-bellRingOmega*st.ringA-bellRingDamping*st.ringB)*sinW)
	return pos, vel
}

func (st *bellMotionState) sampleRing(at time.Time) (bodyDeg, clapperRelDeg float32, velDeg float64, done bool) {
	if !st.ringActive {
		return 0, 0, 0, true
	}
	elapsed := at.Sub(st.ringStart)
	if elapsed <= 0 {
		return float32(st.ringA), float32(st.ringRelFrom), bellRingOmega*st.ringB - bellRingDamping*st.ringA, false
	}
	durSec := bellRingDuration.Seconds()
	sec := elapsed.Seconds()
	if sec >= durSec {
		return 0, 0, 0, true
	}
	u := sec / durSec
	tail, tailDU := bellTailEnvelope(u)
	rawPos, rawVel := st.evalRawRing(sec)
	pos := tail * rawPos
	vel := tail*rawVel + (tailDU/durSec)*rawPos

	lagPos, _ := st.evalRawRing(sec - bellClapperLagSec)
	relRaw := clamp64((lagPos-rawPos)*bellClapperGain, -bellClapperMaxDeg, bellClapperMaxDeg)
	blend := bellSmoothstep(sec / bellClapperBlendSec)
	rel := tail * (st.ringRelFrom*(1-blend) + relRaw*blend)
	return float32(pos), float32(rel), vel, false
}

func (st *bellMotionState) sample(now time.Time) (bodyDeg, clapperRelDeg float32, done bool) {
	at := st.pruneFinished(now)
	tilt := st.sampleTilt(at)
	ringBody, ringRel, _, _ := st.sampleRing(at)
	return tilt + ringBody, ringRel, !st.animating()
}

func (st *bellMotionState) startTilt(now time.Time, open bool) {
	at := st.pruneFinished(now)
	cur := st.sampleTilt(at)
	target := bellTiltTarget(open)
	st.open = open
	dist := float32(math.Abs(float64(target - cur)))
	full := float32(math.Abs(float64(bellOpenAngle)))
	if dist <= 1e-3 || full <= 0 {
		st.tiltFrom = target
		st.tiltTo = target
		st.tiltStart = time.Time{}
		st.tiltDur = 0
		st.tiltActive = false
		return
	}
	ratio := min(1.0, float64(dist)/float64(full))
	dur := max(bellTiltMinStep, time.Duration(math.Round(float64(bellTiltDuration)*ratio)))
	st.tiltFrom = cur
	st.tiltTo = target
	st.tiltStart = at
	st.tiltDur = dur
	st.tiltActive = true
}

func (st *bellMotionState) triggerRing(now time.Time, open bool) {
	at := st.pruneFinished(now)
	baseVel := bellRingBaseVel
	if open {
		baseVel *= bellRingOpenScale
	}
	maxAmp := (baseVel / bellRingOmega) * bellRingMaxAmpScale

	curPos, curRel, curVel, done := st.sampleRing(at)
	if done {
		st.ringA = 0
		st.ringB = baseVel / bellRingOmega
		st.ringRelFrom = 0
		st.ringStart = at
		st.ringActive = true
		return
	}

	dir := 1.0
	switch {
	case curVel < -25:
		dir = -1.0
	case curVel > 25:
		dir = 1.0
	case curPos > 1:
		dir = -1.0
	case curPos < -1:
		dir = 1.0
	}
	ringA := float64(curPos)
	nextVel := curVel + dir*baseVel*bellRingBurstGain
	ringB := (nextVel + bellRingDamping*ringA) / bellRingOmega
	// Within a fixed mode, bound sqrt(A^2 + B^2) <= maxAmp so repeated bursts
	// cannot accumulate unbounded swing. If a cross-mode transition (such as a
	// closed-state peak switching straight to open mode) leaves |ringA| >= maxAmp,
	// preserve continuous position in ringA and zero ringB so no extra energy is
	// injected while the residual swing damps back cleanly.
	if math.Abs(ringA) >= maxAmp {
		ringB = 0
	} else {
		maxB := math.Sqrt(maxAmp*maxAmp - ringA*ringA)
		ringB = clamp64(ringB, -maxB, maxB)
	}
	st.ringA = ringA
	st.ringB = ringB
	st.ringRelFrom = float64(curRel)
	st.ringStart = at
	st.ringActive = true
}

func renderBellIcon(c *ui.Context, s *State, anchor ui.Element, tok *theme.Tokens, disabledNow, deferLate, reduced bool) (active bool, syncDisabled func() bool) {
	c.Key("button-icon")
	box := ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().AccessHidden(true)
	st := ui.Local(box, bellStateKey{}, func() bellMotionState { return bellMotionState{} })

	unread := s.UnreadCount()
	inView := anchor.InView()
	prefReduced := reduced || c.Preferences().ReduceMotion
	hardInstant := !inView || prefReduced || c.Instant() || c.WindowHidden() || !c.WindowActive() || disabledNow
	now := c.Now()

	switch {
	case !st.initialized || st.owner != s:
		st.owner = s
		st.initialized = true
		st.lastUnread = unread
		st.snap(s.Open)
	case hardInstant:
		st.lastUnread = unread
		st.snap(s.Open)
	case deferLate:
		// Keep prior settled pose and unread baseline until the shared wrapper
		// confirms committed disabled state in paint.
		st.snap(st.open)
	default:
		if s.Open != st.open {
			st.startTilt(now, s.Open)
		}
		if unread > st.lastUnread {
			st.triggerRing(now, s.Open)
		}
		st.lastUnread = unread
		st.pruneFinished(now)
	}

	ink := tok.Action.OnSecondary
	if disabledNow {
		ink = tok.Disabled.Icon
	}

	pendingUnread, pendingOpen := unread, s.Open
	syncDisabled = func() bool {
		changed := st.lastUnread != pendingUnread || st.open != pendingOpen || st.animating()
		st.lastUnread = pendingUnread
		st.snap(pendingOpen)
		return changed
	}

	if !st.animating() {
		settled := st.tiltTo
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			paintBell(p, r, settled, 0, ink)
		})
		return false, syncDisabled
	}

	watch := paintutil.WatchDisabledHandle(c, &s.trigger)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			st.snap(st.open)
			return
		}
		if watch.Disabled(c) || prefReduced || p.Preferences().ReduceMotion || !paintutil.PaintActive(c, r, clip) {
			st.snap(st.open)
			paintBell(p, r, st.tiltTo, 0, ink)
			return
		}
		bodyDeg, clapperRelDeg, done := st.sample(p.Now())
		if !done {
			p.AnimationFrame()
		}
		paintBell(p, r, bodyDeg, clapperRelDeg, ink)
	})
	return true, syncDisabled
}

func clamp64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
