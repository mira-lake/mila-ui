package notificationcenter

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/bellcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	bellViewBox                  = float32(24)
	bellStrokeWidth              = float32(2)
	bellBodyPivotX               = float32(12)
	bellBodyPivotY               = float32(3)
	bellClapperPivotX            = float32(12)
	bellClapperPivotY            = float32(12)
	notificationBellRingDuration = 600 * time.Millisecond
)

var bellMotionConfig = bellcore.BellConfig{
	TiltDuration: theme.DurationNormal,
	RingDuration: notificationBellRingDuration,
}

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
	owner       any
	initialized bool
	lastUnread  int
	motion      bellcore.BellMotion
}

func renderBellIcon(c *ui.Context, owner any, triggerHandle *ui.Handle, anchor ui.Element, iconSize float32, unread int, activePose bool, ink ui.Color, disabledNow, deferLate, reduced bool) (active bool, syncDisabled func() bool) {
	c.Key("button-icon")
	box := ui.Box(c).Size(iconSize, iconSize).Shrink(0).Center().AccessHidden(true)
	st := ui.Local(box, bellStateKey{}, func() bellMotionState { return bellMotionState{} })

	inView := anchor.InView()
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	prefReduced := motion.Reduced(c, reduced)
	hardInstant := !inView || prefReduced || c.Instant() || c.WindowHidden() || !c.WindowActive() || disabledNow
	now := c.Now()

	switch {
	case !st.initialized || st.owner != owner:
		st.owner = owner
		st.initialized = true
		st.lastUnread = unread
		st.motion.Snap(activePose)
	case hardInstant:
		st.lastUnread = unread
		st.motion.Snap(activePose)
	case deferLate:
		// Keep prior settled pose and unread baseline until the shared wrapper
		// confirms committed disabled state in paint.
		st.motion.Snap(st.motion.Open)
	default:
		if activePose != st.motion.Open {
			st.motion.StartTilt(now, activePose, bellMotionConfig)
		}
		if unread > st.lastUnread {
			st.motion.TriggerRing(now, activePose, bellMotionConfig)
		}
		st.lastUnread = unread
		st.motion.PruneFinished(now, bellMotionConfig)
	}

	pendingUnread, pendingOpen := unread, activePose
	syncDisabled = func() bool {
		changed := st.lastUnread != pendingUnread || st.motion.Open != pendingOpen || st.motion.Animating()
		st.lastUnread = pendingUnread
		st.motion.Snap(pendingOpen)
		return changed
	}

	if !st.motion.Animating() {
		settled := st.motion.SettledTilt()
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			paintBell(p, r, settled, 0, ink)
		})
		return false, syncDisabled
	}

	watch := paintutil.WatchDisabledHandle(c, triggerHandle)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			st.motion.Snap(st.motion.Open)
			return
		}
		if watch.Disabled(c) || prefReduced || !paintutil.PaintActive(c, r, clip) {
			st.motion.Snap(st.motion.Open)
			paintBell(p, r, st.motion.SettledTilt(), 0, ink)
			return
		}
		bodyDeg, clapperRelDeg, done := st.motion.Sample(p.Now(), bellMotionConfig)
		if !done {
			motion.RequestFrame(p, pace)
		}
		paintBell(p, r, bodyDeg, clapperRelDeg, ink)
	})
	return true, syncDisabled
}
