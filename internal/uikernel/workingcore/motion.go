package workingcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const workingFadeDuration = 300 * time.Millisecond

// WorkingAfterglow retains light after movement stops, without advancing it.
type WorkingAfterglow struct {
	active, fading bool
	stop           time.Time
	decayed        float32
}

// Step fades a stopped activity over 300ms; denied motion clears the fade.
func (f *WorkingAfterglow) Step(now time.Time, active, animate bool) float32 {
	if !animate {
		*f = WorkingAfterglow{}
		return 0
	}
	if active {
		*f = WorkingAfterglow{active: true}
		return 1
	}
	if f.active {
		*f = WorkingAfterglow{fading: true, stop: now}
	}
	if !f.fading {
		return 0
	}
	t := max(float32(now.Sub(f.stop))/float32(workingFadeDuration), f.decayed)
	if t >= 1 {
		*f = WorkingAfterglow{}
		return 0
	}
	f.decayed = t
	return 1 - t
}

// WorkingOrbPhase selects the material and rhythm of WorkingOrb. The host
// supplies the adjacent status label and separately enables actual activity.
type WorkingOrbPhase uint8

const (
	OrbWorking WorkingOrbPhase = iota
	OrbThinking
	OrbResting
	OrbPaused
)

// OrbMaterial contains numeric material strengths and angular speed.
type OrbMaterial struct{ Spread, Luster, Speed, Aura, Rings float64 }

// Compare painted strengths at drawing precision, ignoring angular speed.
func (m OrbMaterial) matches(target OrbMaterial) bool {
	return float32(m.Spread) == float32(target.Spread) && float32(m.Luster) == float32(target.Luster) &&
		float32(m.Aura) == float32(target.Aura) && float32(m.Rings) == float32(target.Rings)
}

// OrbProfile returns the target material for the supplied decorative phase.
func OrbProfile(phase WorkingOrbPhase) OrbMaterial {
	switch phase {
	case OrbThinking:
		return OrbMaterial{Spread: .76, Luster: .86, Speed: 24, Aura: .25, Rings: .68}
	case OrbResting:
		return OrbMaterial{Spread: .9, Luster: 1, Aura: .16}
	case OrbPaused:
		return OrbMaterial{Spread: .72, Luster: .35, Aura: .055}
	default:
		return OrbMaterial{Spread: 1.04, Luster: 1, Speed: 46, Aura: .3, Rings: 1}
	}
}

const responseTime = .16

// A visibility interruption clears Moving and Afterglow. The first visible
// sample then keeps the held pose, regardless of the time spent off screen.
type motionClock struct {
	last        time.Time
	initialized bool
	Moving      bool
	Afterglow   WorkingAfterglow
	Glow        float32
}

// step returns elapsed moving time and the fraction of the remaining
// material difference to cover this frame.
func (c *motionClock) step(now time.Time, moving bool) (dt, blend float64) {
	if c.initialized && now.Before(c.last) {
		now = c.last
	}
	if c.Moving && moving {
		// Allow a full second of visible motion but bound jumps after stalls.
		dt = min(1, now.Sub(c.last).Seconds())
	}
	previous := c.Glow
	c.last, c.initialized, c.Moving = now, true, moving
	c.Glow = c.Afterglow.Step(now, moving, true)
	if moving {
		return dt, 1 - math.Exp(-dt/responseTime)
	}
	if c.Glow == 0 {
		return 0, 1
	}
	// Interpolate from the last displayed value so retargeting neither
	// jumps nor extends the original exit deadline.
	return 0, 1 - float64(c.Glow)/float64(previous)
}

// Integrate the exponential velocity curve over the whole frame.
func advance(position, velocity, target, dt, blend, period float64) (float64, float64) {
	change := (target - velocity) * blend
	distance := target*dt - responseTime*change
	return math.Mod(position+distance, period), velocity + change
}

// WorkingOrbMotion integrates a numeric pose and material from supplied times.
type WorkingOrbMotion struct {
	motionClock
	Angle   float64
	Profile OrbMaterial
}

// Step eases active phase changes and freezes movement on stop.
func (m *WorkingOrbMotion) Step(now time.Time, phase WorkingOrbPhase, active bool) {
	target := OrbProfile(phase)
	moving := active && target.Speed > 0
	if !m.initialized {
		m.Angle = -28
		m.Profile = target
	}
	dt, blend := m.step(now, moving)
	if moving {
		// The rear fold and halo turn at .71 and .62 times the front
		// fold's rate. All three repeat together after 100 front turns.
		m.Angle, m.Profile.Speed = advance(m.Angle, m.Profile.Speed, target.Speed, dt, blend, 100*360)
	} else {
		m.Profile.Speed, target.Speed = 0, 0
		if m.Glow == 0 || m.Profile.matches(target) {
			m.Profile = target
			m.Afterglow, m.Glow = WorkingAfterglow{}, 0
			return
		}
	}
	m.Profile.Spread += (target.Spread - m.Profile.Spread) * blend
	m.Profile.Luster += (target.Luster - m.Profile.Luster) * blend
	m.Profile.Aura += (target.Aura - m.Profile.Aura) * blend
	m.Profile.Rings += (target.Rings - m.Profile.Rings) * blend
}

// ParticleFigure distinguishes a spherical field from an independent ring.
type ParticleFigure uint8

const (
	ParticleSphere ParticleFigure = iota
	ParticleCircle
)

// ParticleOrbMotion integrates angular, breathing and light phases without UI state.
type ParticleOrbMotion struct {
	motionClock
	Angle, Light float64
	Speed        float64
	Breath, Rate float64
	// SpeedScale attenuates sphere speed. Values outside (0,1] use full speed.
	SpeedScale float64

	// BreathWeight and Dim are the breath and paused-material strengths.
	BreathWeight, Dim float32
}

// Step advances a permitted field, preserves continuity across phase changes,
// and excludes hidden gaps from elapsed movement. A resting sphere is static;
// a resting ring retains its separate slow drift.
func (m *ParticleOrbMotion) Step(now time.Time, phase WorkingOrbPhase, active bool, figure ParticleFigure) {
	if phase > OrbPaused {
		phase = OrbWorking
	}
	light, speed := .45, .7
	rate := .5
	switch phase {
	case OrbThinking:
		light, speed = 1, 1.05
	case OrbResting:
		light, speed = .12, .16
		rate = 1 / 2.8
	case OrbPaused:
		light, speed = 0, 0
		rate = 0
	}
	if figure == ParticleSphere {
		switch phase {
		case OrbResting:
			speed, rate = 0, 0
		case OrbWorking:
			speed = 2.8
		case OrbThinking:
			speed = 1.6
		}
		if m.SpeedScale > 0 && m.SpeedScale <= 1 {
			speed *= m.SpeedScale
		}
	}
	moving := active && speed > 0
	if !m.initialized {
		m.Angle, m.Light, m.Speed = .35, light, speed
		m.Rate = rate
		if figure == ParticleSphere && moving {
			m.BreathWeight = 1
		}
	}
	dt, blend := m.step(now, moving)
	if moving {
		// Both figures and their 1.8× light sweep repeat together after five turns.
		m.Angle, m.Speed = advance(m.Angle, m.Speed, speed, dt, blend, 10*math.Pi)
		m.Breath, m.Rate = advance(m.Breath, m.Rate, rate, dt, blend, 1)
		m.Light += (light - m.Light) * blend
		step := float32(dt / workingFadeDuration.Seconds())
		if figure == ParticleSphere {
			m.BreathWeight = min(1, m.BreathWeight+step)
		}
		m.Dim = max(0, m.Dim-step)
		return
	}
	m.Speed, m.Rate = 0, 0
	dim := float32(0)
	if phase == OrbPaused {
		dim = 1
	}
	if m.Glow == 0 || (float32(m.Light) == float32(light) && m.BreathWeight == 0 && m.Dim == dim) {
		m.Light, m.BreathWeight, m.Dim = light, 0, dim
		m.Afterglow, m.Glow = WorkingAfterglow{}, 0
		return
	}
	m.Light += (light - m.Light) * blend
	m.BreathWeight -= m.BreathWeight * float32(blend)
	m.Dim += (dim - m.Dim) * float32(blend)
}

// WorkingDotBreath maps a normalized cycle to a smooth, periodic light strength.
func WorkingDotBreath(phase float64) float32 {
	t := float32(.5 - .5*math.Cos(phase*2*math.Pi))
	return kernelbase.Smoothstep32(0, 1, t)
}
