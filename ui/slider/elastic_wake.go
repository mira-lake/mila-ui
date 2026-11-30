package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	elasticMinSegments     = 12
	elasticMaxSegments     = 64
	elasticDefaultSegments = 48
	elasticSlimSegments    = 56

	elasticWakeMinDtSec   = 0.004
	elasticWakePauseSec   = 0.16
	elasticWakeEpsilon    = 0.004
	elasticLitEpsilon     = 0.004
	elasticWakeDecayRate  = 4.2
	elasticLitFallRate    = 7.8
	elasticSpeedSatPerSec = 28.0
	elasticMaxSweepSpan   = 14
	elasticClickRippleR   = 3
)

func elasticResolveSegments(slim bool, custom int) int {
	if custom > 0 {
		return max(elasticMinSegments, min(elasticMaxSegments, custom))
	}
	if slim {
		return elasticSlimSegments
	}
	return elasticDefaultSegments
}

func elasticDrawSegments(configured int, width, minPitch float32) int {
	n := configured
	if width > 0 && width < float32(configured)*minPitch {
		n = max(1, int(width/minPitch))
	}
	return min(elasticMaxSegments, max(1, n))
}

type elasticPendingEdit struct {
	active         bool
	fromAt         float32
	toAt           float32
	now            time.Time
	continuousDrag bool
}

// elasticWakeState retains per-segment trailing lift and fill-transition state
// in fixed-size buffers so repaint frames allocate zero heap memory and stop
// scheduling frames once every segment settles. Build passes only queue
// normalized edit intent; advancePaint is the sole owner of grid-count sizing,
// frame timestamps, and AnimationFrame scheduling.
type elasticWakeState struct {
	initialized   bool
	animating     bool
	needsSnap     bool
	paintDisabled bool
	wasPressed    bool
	lastConfig    int
	lastCount     int
	lastRTL       bool
	lastAt        float32
	lastSource    *float64
	lastMoveAt    time.Time
	lastFrameAt   time.Time
	smoothSpeed   float64
	pending       elasticPendingEdit

	wake [elasticMaxSegments]float32
	lit  [elasticMaxSegments]float32
}

func (s *elasticWakeState) clearWake() {
	clear(s.wake[:])
	s.smoothSpeed = 0
}

func (s *elasticWakeState) resetIntent(now time.Time, source *float64, configured int, rtl bool, at float32) {
	s.initialized = true
	s.animating = false
	s.needsSnap = true
	s.wasPressed = false
	s.lastConfig = configured
	s.lastRTL = rtl
	s.lastAt = at
	s.lastSource = source
	s.lastMoveAt = now
	s.lastFrameAt = now
	s.pending = elasticPendingEdit{}
	s.clearWake()
}

// prepare records normalized edit intent during build without mutating painted
// arrays or advancing paint timestamps.
func (s *elasticWakeState) prepare(
	now time.Time,
	source *float64,
	configured int,
	rtl, userEdited, pressed, canceled, still bool,
	at float32,
) {
	if still || !s.initialized || s.lastSource != source || s.lastConfig != configured || s.lastRTL != rtl {
		s.resetIntent(now, source, configured, rtl, at)
		return
	}

	if canceled {
		s.wasPressed = false
	}
	continuousDrag := pressed && s.wasPressed
	s.wasPressed = pressed

	if math.Abs(float64(at-s.lastAt)) <= 1e-6 {
		return
	}

	if !userEdited {
		// External model updates adopt the new value quietly without launching
		// a drag wake or keeping extra animation frames alive.
		s.lastAt = at
		s.needsSnap = true
		s.pending = elasticPendingEdit{}
		s.clearWake()
		s.animating = false
		return
	}

	if !s.pending.active {
		s.pending = elasticPendingEdit{
			active:         true,
			fromAt:         s.lastAt,
			toAt:           at,
			now:            now,
			continuousDrag: continuousDrag,
		}
	} else {
		s.pending.toAt = at
		s.pending.now = now
		s.pending.continuousDrag = s.pending.continuousDrag || continuousDrag
	}
	s.lastAt = at
}

func (s *elasticWakeState) decayWake(n int, dt float64) bool {
	fall := float32(math.Exp(-elasticWakeDecayRate * dt))
	live := false
	for i := range n {
		v := s.wake[i]
		if v <= 0 {
			continue
		}
		v *= fall
		if v <= elasticWakeEpsilon {
			s.wake[i] = 0
		} else {
			s.wake[i] = v
			live = true
		}
	}
	return live
}

func (s *elasticWakeState) decayLit(n int, dt float64, trackX, pitch, refMarkerX float32, rtl bool) bool {
	fallAlpha := float32(1 - math.Exp(-elasticLitFallRate*dt))
	live := false
	for i := range n {
		target := elasticBarTargetLit(i, trackX, pitch, refMarkerX, rtl)
		cur := s.lit[i]
		if target >= cur {
			s.lit[i] = target
			continue
		}
		if cur-target <= elasticLitEpsilon {
			s.lit[i] = target
			continue
		}
		cur += (target - cur) * fallAlpha
		if cur-target <= elasticLitEpsilon {
			s.lit[i] = target
		} else {
			s.lit[i] = cur
			live = true
		}
	}
	return live
}

func (s *elasticWakeState) consumePending(
	n int,
	edit elasticPendingEdit,
	trackX, pitch, markerX float32,
	rtl bool,
) {
	fromPos := edit.fromAt*float32(n) - 0.5
	toPos := edit.toAt*float32(n) - 0.5
	fromIdx := max(0, min(n-1, int(math.Round(float64(fromPos)))))
	toIdx := max(0, min(n-1, int(math.Round(float64(toPos)))))

	deltaBars := math.Abs(float64(toPos - fromPos))
	dtMove := edit.now.Sub(s.lastMoveAt).Seconds()
	switch {
	case dtMove > elasticWakePauseSec || dtMove < 0:
		s.smoothSpeed = 0
	case dtMove == 0:
		inst := deltaBars / 0.016
		s.smoothSpeed = s.smoothSpeed*0.55 + inst*0.45
	default:
		inst := deltaBars / max(elasticWakeMinDtSec, dtMove)
		s.smoothSpeed = s.smoothSpeed*0.55 + inst*0.45
	}
	s.lastMoveAt = edit.now

	speedFactor := 1 - math.Exp(-s.smoothSpeed/elasticSpeedSatPerSec)
	headPush := float32(0.56 + 0.44*speedFactor)

	diff := toIdx - fromIdx
	span := diff
	if span < 0 {
		span = -span
	}

	// Distant track clicks focus a compact local ripple around the landing
	// segment and snap bars outside that neighborhood immediately so jumping
	// across the track never creates a track-wide fade wall.
	if !edit.continuousDrag && span > 6 {
		for i := range n {
			d := i - toIdx
			if d < 0 {
				d = -d
			}
			if d > elasticClickRippleR {
				s.lit[i] = elasticBarTargetLit(i, trackX, pitch, markerX, rtl)
				s.wake[i] = 0
				continue
			}
			df := float64(d)
			push := float32(0.78 * math.Exp(-df*df/3.6))
			if push > s.wake[i] {
				s.wake[i] = push
			}
		}
		return
	}

	// Single-bar edits (such as small keyboard steps where the active bar may
	// sit beneath the value indicator) gently ripple immediate visible neighbors.
	if span == 0 {
		centerPush := float32(0.55)
		sidePush := float32(0.42)
		for offset := -1; offset <= 1; offset++ {
			idx := toIdx + offset
			if idx < 0 || idx >= n {
				continue
			}
			push := sidePush
			if offset == 0 {
				push = centerPush
			}
			if push > s.wake[idx] {
				s.wake[idx] = push
			}
		}
		return
	}

	dir := 1
	if diff < 0 {
		dir = -1
	}
	steps := min(span, elasticMaxSweepSpan)
	startIdx := toIdx - dir*steps
	for step := 0; step <= steps; step++ {
		idx := startIdx + dir*step
		if idx < 0 || idx >= n {
			continue
		}
		t := float32(1)
		if steps > 0 {
			t = float32(step) / float32(steps)
		}
		// Quadratic taper keeps fast sweeps sculpted behind the indicator
		// while slow bar-by-bar drags lift each crossed segment cleanly.
		taper := float32(0.28 + 0.72*t*t)
		push := headPush * taper
		if push > s.wake[idx] {
			s.wake[idx] = push
		}
	}
}

// advancePaint brings per-segment wake and fill-transition values to p.Now()
// for the exact painted geometry and requests another frame only while active.
func (s *elasticWakeState) advancePaint(
	p *ui.Painter,
	drawSegments int,
	trackX, trackW, pitch, markerW, markerX float32,
	rtl, still bool,
	pace motion.FramePace,
) {
	n := min(drawSegments, elasticMaxSegments)
	if n <= 0 {
		s.animating = false
		return
	}
	now := p.Now()

	if still || s.needsSnap {
		s.lastCount = n
		for i := range n {
			s.lit[i] = elasticBarTargetLit(i, trackX, pitch, markerX, rtl)
		}
		s.clearWake()
		s.pending = elasticPendingEdit{}
		s.needsSnap = false
		s.animating = false
		s.lastFrameAt = now
		return
	}

	// When a live resize crosses a narrow-width density boundary on the same
	// frame as an input edit, re-baseline the resized array before consuming the
	// queued edit so the user's current stroke is preserved cleanly.
	if s.lastCount != n {
		s.lastCount = n
		s.clearWake()
		for i := range n {
			s.lit[i] = elasticBarTargetLit(i, trackX, pitch, markerX, rtl)
		}
		s.animating = false
		s.lastFrameAt = now
	}

	edit := s.pending
	s.pending = elasticPendingEdit{}

	dt := now.Sub(s.lastFrameAt).Seconds()
	if dt < 0 {
		dt = 0
	}
	s.lastFrameAt = now

	// Advance any already-running wake and fill-fade by dt before injecting new
	// edits so continuous per-frame reverse drags keep fading earlier bars while
	// the pointer is still moving.
	if s.animating && dt > 0 {
		refMarkerX := markerX
		if edit.active {
			refMarkerX = trackX + max(markerW/2, min(trackW-markerW/2, edit.fromAt*trackW))
		}
		s.decayWake(n, dt)
		s.decayLit(n, dt, trackX, pitch, refMarkerX, rtl)
	}

	if edit.active {
		s.consumePending(n, edit, trackX, pitch, markerX, rtl)
	}

	// Forward fill responds immediately so newly crossed ticks lift cleanly
	// above the filled baseline without lagging behind the indicator; check
	// remaining wake and fading bars to decide whether another frame is needed.
	live := false
	for i := range n {
		target := elasticBarTargetLit(i, trackX, pitch, markerX, rtl)
		if target >= s.lit[i] || s.lit[i]-target <= elasticLitEpsilon {
			s.lit[i] = target
		} else {
			live = true
		}
		if s.wake[i] > elasticWakeEpsilon {
			live = true
		} else {
			s.wake[i] = 0
		}
	}

	s.animating = live
	if live {
		motion.RequestFrame(p, pace)
	}
}

func elasticBarTargetLit(i int, trackX, pitch, markerX float32, rtl bool) float32 {
	cx := trackX + (float32(i)+.5)*pitch
	if (cx < markerX) != rtl {
		return 1
	}
	return 0
}
