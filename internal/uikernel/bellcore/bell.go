package bellcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// BellOpenAngle is the resting tilt in degrees when the notification panel is open.
	BellOpenAngle = float32(-12)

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

// BellConfig supplies caller-owned motion durations derived from theme tokens.
type BellConfig struct {
	TiltDuration time.Duration
	RingDuration time.Duration
}

// BellMotion tracks continuous open-tilt and damped-oscillation bell ring poses.
type BellMotion struct {
	lastAt time.Time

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
		return BellOpenAngle
	}
	return 0
}

// SettledTilt returns the target resting tilt angle in degrees.
func (st *BellMotion) SettledTilt() float32 {
	return st.tiltTo
}

// Animating reports whether either tilt or ring motion is still active.
func (st *BellMotion) Animating() bool {
	return st.tiltActive || st.ringActive
}

// Snap immediately settles the bell at the resting pose for open.
func (st *BellMotion) Snap(open bool) {
	target := bellTiltTarget(open)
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

func (st *BellMotion) sampleTime(now time.Time) time.Time {
	if now.Before(st.lastAt) {
		return st.lastAt
	}
	st.lastAt = now
	return now
}

// pruneFinished retires finished motion channels without redundant
// trigonometric evaluation and returns the clamped monotonic sample time.
func (st *BellMotion) pruneFinished(now time.Time, cfg BellConfig) time.Time {
	if !st.Animating() {
		return now
	}
	at := st.sampleTime(now)
	if st.tiltActive && (st.tiltDur <= 0 || at.Sub(st.tiltStart) >= st.tiltDur) {
		st.tiltFrom = st.tiltTo
		st.tiltActive = false
		st.tiltStart = time.Time{}
		st.tiltDur = 0
	}
	if st.ringActive && at.Sub(st.ringStart) >= cfg.RingDuration {
		st.ringActive = false
		st.ringStart = time.Time{}
		st.ringA = 0
		st.ringB = 0
		st.ringRelFrom = 0
	}
	if !st.Animating() {
		st.lastAt = time.Time{}
	}
	return at
}

func (st *BellMotion) sampleTilt(at time.Time) float32 {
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
	return st.tiltFrom + (st.tiltTo-st.tiltFrom)*easeOutCubic(u)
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
	val = 1 - s*s*(3-2*s)
	derivPerU = (-6 * s * (1 - s)) / span
	return val, derivPerU
}

func bellSmoothstep(u float64) float64 {
	return kernelbase.Smoothstep64(0, 1, u)
}

func (st *BellMotion) evalRawRing(sec float64) (pos, vel float64) {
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

func (st *BellMotion) sampleRing(at time.Time, cfg BellConfig) (bodyDeg, clapperRelDeg float32, velDeg float64, done bool) {
	if !st.ringActive {
		return 0, 0, 0, true
	}
	elapsed := at.Sub(st.ringStart)
	if elapsed <= 0 {
		return float32(st.ringA), float32(st.ringRelFrom), bellRingOmega*st.ringB - bellRingDamping*st.ringA, false
	}
	durSec := cfg.RingDuration.Seconds()
	sec := elapsed.Seconds()
	if durSec <= 0 || sec >= durSec {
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

// Sample evaluates the composed bell body angle and relative clapper lag at now.
func (st *BellMotion) Sample(now time.Time, cfg BellConfig) (bodyDeg, clapperRelDeg float32, done bool) {
	at := st.pruneFinished(now, cfg)
	tilt := st.sampleTilt(at)
	ringBody, ringRel, _, _ := st.sampleRing(at, cfg)
	return tilt + ringBody, ringRel, !st.Animating()
}

// StartTilt retargets the resting open/closed tilt smoothly from the current angle.
func (st *BellMotion) StartTilt(now time.Time, open bool, cfg BellConfig) {
	at := st.pruneFinished(now, cfg)
	cur := st.sampleTilt(at)
	target := bellTiltTarget(open)
	dist := float32(math.Abs(float64(target - cur)))
	full := float32(math.Abs(float64(BellOpenAngle)))
	if dist <= 1e-3 || full <= 0 || cfg.TiltDuration <= 0 {
		st.tiltFrom = target
		st.tiltTo = target
		st.tiltStart = time.Time{}
		st.tiltDur = 0
		st.tiltActive = false
		return
	}
	// Preserve the integer duration at full distance. The largest duration
	// rounds up to 2^63 when converted to float64.
	dur := cfg.TiltDuration
	if dist < full {
		ratio := float64(dist) / float64(full)
		dur = max(1, dur/180, time.Duration(math.Round(float64(dur)*ratio)))
	}
	st.lastAt = at
	st.tiltFrom = cur
	st.tiltTo = target
	st.tiltStart = at
	st.tiltDur = dur
	st.tiltActive = true
}

// TriggerRing starts or continuously coalesces a bounded bell ring oscillation.
func (st *BellMotion) TriggerRing(now time.Time, open bool, cfg BellConfig) {
	at := st.pruneFinished(now, cfg)
	if cfg.RingDuration <= 0 {
		return
	}
	st.lastAt = at
	baseVel := bellRingBaseVel
	if open {
		baseVel *= bellRingOpenScale
	}
	maxAmp := (baseVel / bellRingOmega) * bellRingMaxAmpScale

	curPos, curRel, curVel, done := st.sampleRing(at, cfg)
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

func clamp64(v, lo, hi float64) float64 {
	return kernelbase.Clamp64(v, lo, hi)
}
