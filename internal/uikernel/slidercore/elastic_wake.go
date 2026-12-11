package slidercore

import (
	"math"
	"time"
)

// Elastic slider segment density and wake physics constants.
const (
	ElasticMinSegments     = 12
	ElasticMaxSegments     = 64
	ElasticDefaultSegments = 48
	ElasticSlimSegments    = 56

	ElasticWakeMinDtSec   = 0.004
	ElasticWakePauseSec   = 0.16
	ElasticWakeEpsilon    = 0.004
	ElasticLitEpsilon     = 0.004
	ElasticWakeDecayRate  = 4.2
	ElasticLitFallRate    = 7.8
	ElasticSpeedSatPerSec = 28.0
	ElasticMaxSweepSpan   = 14
	ElasticClickRippleR   = 3
)

// ElasticResolveSegments resolves the configured tick count for standard or
// slim density, clamping positive custom overrides to [12, 64].
func ElasticResolveSegments(slim bool, custom int) int {
	if custom > 0 {
		return max(ElasticMinSegments, min(ElasticMaxSegments, custom))
	}
	if slim {
		return ElasticSlimSegments
	}
	return ElasticDefaultSegments
}

// ElasticDrawSegments adapts the drawn segment count for narrow track widths so
// gaps remain distinct while staying within [1, ElasticMaxSegments].
func ElasticDrawSegments(configured int, width, minPitch float32) int {
	n := configured
	if IsFinite32(width) && IsFinite32(minPitch) && width > 0 && minPitch > 0 && width < float32(configured)*minPitch {
		n = max(1, int(width/minPitch))
	}
	return min(ElasticMaxSegments, max(1, n))
}

// ElasticBarTargetLit returns the target fill state (0 or 1) for bar i relative
// to markerX and track direction.
func ElasticBarTargetLit(i int, trackX, pitch, markerX float32, rtl bool) float32 {
	cx := trackX + (float32(i)+.5)*pitch
	if (cx < markerX) != rtl {
		return 1
	}
	return 0
}

type elasticPendingEdit struct {
	active         bool
	fromAt         float32
	toAt           float32
	now            time.Time
	continuousDrag bool
}

// ElasticWake retains per-segment trailing lift and fill-transition state in
// fixed-size buffers so repaint frames allocate zero heap memory and stop
// requesting frames once every segment settles. Build passes only queue
// normalized edit intent via Prepare; Advance owns grid sizing, frame
// timestamps, and settled detection.
type ElasticWake struct {
	initialized bool
	animating   bool
	needsSnap   bool
	wasPressed  bool
	lastConfig  int
	lastCount   int
	lastRTL     bool
	lastAt      float32
	lastMoveAt  time.Time
	lastFrameAt time.Time
	smoothSpeed float64
	pending     elasticPendingEdit

	wake [ElasticMaxSegments]float32
	lit  [ElasticMaxSegments]float32
}

// Lit returns the current fill intensity in [0, 1] for segment i, or 0 if out of bounds.
func (s *ElasticWake) Lit(i int) float32 {
	if i < 0 || i >= ElasticMaxSegments {
		return 0
	}
	return s.lit[i]
}

// Wake returns the current trailing lift intensity for segment i, or 0 if out of bounds.
func (s *ElasticWake) Wake(i int) float32 {
	if i < 0 || i >= ElasticMaxSegments {
		return 0
	}
	return s.wake[i]
}

// Animating reports whether any segment still has unsettled wake or fade motion.
func (s *ElasticWake) Animating() bool {
	return s.animating
}

// Count returns the segment count from the most recent Advance pass.
func (s *ElasticWake) Count() int {
	return s.lastCount
}

func (s *ElasticWake) clearWake() {
	clear(s.wake[:])
	s.smoothSpeed = 0
}

func (s *ElasticWake) resetIntent(now time.Time, configured int, rtl bool, at float32) {
	s.initialized = true
	s.animating = false
	s.needsSnap = true
	s.wasPressed = false
	s.lastConfig = configured
	s.lastRTL = rtl
	s.lastAt = at
	s.lastMoveAt = now
	s.lastFrameAt = now
	s.pending = elasticPendingEdit{}
	s.clearWake()
}

// Prepare records normalized edit intent during a build pass without mutating
// painted wake/lit arrays or advancing paint timestamps.
func (s *ElasticWake) Prepare(
	now time.Time,
	rebound bool,
	configured int,
	rtl, userEdited, pressed, canceled, still bool,
	at float32,
) {
	at = clampUnit32(at)
	if still || !s.initialized || rebound || s.lastConfig != configured || s.lastRTL != rtl {
		s.resetIntent(now, configured, rtl, at)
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

func (s *ElasticWake) decayWake(n int, dt float64) bool {
	fall := float32(math.Exp(-ElasticWakeDecayRate * dt))
	live := false
	for i := range n {
		v := s.wake[i]
		if v <= 0 {
			continue
		}
		v *= fall
		if !IsFinite32(v) || v <= ElasticWakeEpsilon {
			s.wake[i] = 0
		} else {
			s.wake[i] = v
			live = true
		}
	}
	return live
}

func (s *ElasticWake) decayLit(n int, dt float64, trackX, pitch, refMarkerX float32, rtl bool) bool {
	fallAlpha := float32(1 - math.Exp(-ElasticLitFallRate*dt))
	live := false
	for i := range n {
		target := ElasticBarTargetLit(i, trackX, pitch, refMarkerX, rtl)
		cur := s.lit[i]
		if target >= cur {
			s.lit[i] = target
			continue
		}
		if cur-target <= ElasticLitEpsilon {
			s.lit[i] = target
			continue
		}
		cur += (target - cur) * fallAlpha
		if !IsFinite32(cur) || cur-target <= ElasticLitEpsilon {
			s.lit[i] = target
		} else {
			s.lit[i] = cur
			live = true
		}
	}
	return live
}

func (s *ElasticWake) consumePending(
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
	case dtMove > ElasticWakePauseSec || dtMove < 0:
		s.smoothSpeed = 0
	case dtMove == 0:
		inst := deltaBars / 0.016
		s.smoothSpeed = s.smoothSpeed*0.55 + inst*0.45
	default:
		inst := deltaBars / max(ElasticWakeMinDtSec, dtMove)
		s.smoothSpeed = s.smoothSpeed*0.55 + inst*0.45
	}
	if !IsFinite64(s.smoothSpeed) || s.smoothSpeed < 0 {
		s.smoothSpeed = 0
	}
	s.lastMoveAt = edit.now

	speedFactor := 1 - math.Exp(-s.smoothSpeed/ElasticSpeedSatPerSec)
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
			if d > ElasticClickRippleR {
				s.lit[i] = ElasticBarTargetLit(i, trackX, pitch, markerX, rtl)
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
		const centerPush float32 = 0.55
		const sidePush float32 = 0.42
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
	steps := min(span, ElasticMaxSweepSpan)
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
		// Quadratic taper keeps fast sweeps sculpted behind the indicator while
		// slow bar-by-bar drags lift each crossed segment cleanly.
		taper := float32(0.28 + 0.72*t*t)
		push := headPush * taper
		if push > s.wake[idx] {
			s.wake[idx] = push
		}
	}
}

// Advance brings per-segment wake and fill-transition values to now for the
// painted geometry and returns true only while motion remains unsettled.
func (s *ElasticWake) Advance(
	now time.Time,
	drawSegments int,
	trackX, trackW, pitch, markerW, markerX float32,
	rtl, still bool,
) bool {
	n := min(drawSegments, ElasticMaxSegments)
	if n <= 0 || !IsFinite32(trackX) || !IsFinite32(trackW) || !IsFinite32(pitch) || !IsFinite32(markerW) || !IsFinite32(markerX) {
		s.animating = false
		return false
	}

	if still || s.needsSnap {
		s.lastCount = n
		for i := range n {
			s.lit[i] = ElasticBarTargetLit(i, trackX, pitch, markerX, rtl)
		}
		s.clearWake()
		s.pending = elasticPendingEdit{}
		s.needsSnap = false
		s.animating = false
		s.lastFrameAt = now
		return false
	}

	// When a live resize crosses a narrow-width density boundary on the same
	// frame as an input edit, re-baseline the resized array before consuming
	// the queued edit so the user's current stroke is preserved cleanly.
	if s.lastCount != n {
		s.lastCount = n
		s.clearWake()
		for i := range n {
			s.lit[i] = ElasticBarTargetLit(i, trackX, pitch, markerX, rtl)
		}
		s.animating = false
		s.lastFrameAt = now
	}

	edit := s.pending
	s.pending = elasticPendingEdit{}

	dt := now.Sub(s.lastFrameAt).Seconds()
	if !IsFinite64(dt) || dt < 0 {
		dt = 0
	}
	s.lastFrameAt = now

	// Advance any already-running wake and fill-fade by dt before injecting new
	// edits so continuous per-frame reverse drags keep fading earlier bars
	// while the pointer is still moving.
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
		target := ElasticBarTargetLit(i, trackX, pitch, markerX, rtl)
		if target >= s.lit[i] || s.lit[i]-target <= ElasticLitEpsilon {
			s.lit[i] = target
		} else {
			live = true
		}
		if s.wake[i] > ElasticWakeEpsilon {
			live = true
		} else {
			s.wake[i] = 0
		}
	}

	s.animating = live
	return live
}

func clampUnit32(v float32) float32 {
	if !IsFinite32(v) {
		return 0
	}
	return max(float32(0), min(float32(1), v))
}
