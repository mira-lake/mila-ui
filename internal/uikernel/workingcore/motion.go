package workingcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const workingFadeDuration = 300 * time.Millisecond

// WorkingAfterglow retains light after movement stops, without advancing it.
type WorkingAfterglow struct {
	active  bool
	stop    time.Time
	decayed float32
}

// Step fades a stopped activity over 300ms; denied motion clears the fade.
func (f *WorkingAfterglow) Step(now time.Time, active, animate bool) float32 {
	if !animate {
		*f = WorkingAfterglow{}
		return 0
	}
	if active {
		f.active, f.stop, f.decayed = true, time.Time{}, 0
		return 1
	}
	if f.active {
		f.active, f.stop, f.decayed = false, now, 0
	}
	if f.stop.IsZero() {
		return 0
	}
	t := max(float32(now.Sub(f.stop))/float32(workingFadeDuration), f.decayed)
	if t >= 1 {
		f.stop, f.decayed = time.Time{}, 0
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

// WorkingOrbMotion integrates a numeric pose and material from supplied times.
// Host observations and view rebuilds do
// not reset the angle. A long gap resumes without integrating hidden time.
type WorkingOrbMotion struct {
	last      time.Time
	Angle     float64
	Profile   OrbMaterial
	Moving    bool
	Afterglow WorkingAfterglow
	Glow      float32
	exit      OrbMaterial
}

// Step eases active phase changes without resetting pose, and freezes movement
// on stop. Gaps over 250ms do not integrate hidden time.
func (m *WorkingOrbMotion) Step(now time.Time, phase WorkingOrbPhase, active bool) {
	if !m.last.IsZero() && now.Before(m.last) {
		now = m.last
	}
	target := OrbProfile(phase)
	moving := active && target.Speed > 0
	var dt float64
	if m.last.IsZero() {
		m.Angle = -28
		m.Profile = target
	} else {
		dt = now.Sub(m.last).Seconds()
	}
	if dt > .25 {
		m.Afterglow = WorkingAfterglow{}
	}
	if m.Moving && !moving {
		m.exit = m.Profile
	}
	m.Glow = m.Afterglow.Step(now, moving, true)
	if !m.Moving || !moving || dt > .25 {
		dt = 0
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.Profile.Spread += (target.Spread - m.Profile.Spread) * blend
		m.Profile.Luster += (target.Luster - m.Profile.Luster) * blend
		m.Profile.Speed += (target.Speed - m.Profile.Speed) * blend
		m.Profile.Aura += (target.Aura - m.Profile.Aura) * blend
		m.Profile.Rings += (target.Rings - m.Profile.Rings) * blend
		// The rear fold and halo turn at .71 and .62 times the front
		// fold's rate. All three repeat together after 100 front turns.
		m.Angle = math.Mod(m.Angle+dt*m.Profile.Speed, 100*360)
	} else {
		m.Profile = target
		g := float64(m.Glow)
		m.Profile.Spread += (m.exit.Spread - target.Spread) * g
		m.Profile.Luster += (m.exit.Luster - target.Luster) * g
		m.Profile.Aura += (m.exit.Aura - target.Aura) * g
		m.Profile.Rings += (m.exit.Rings - target.Rings) * g
		m.Profile.Speed = 0
	}
	m.last, m.Moving = now, moving
}

// ParticleFigure distinguishes a spherical field from an independent ring.
type ParticleFigure uint8

const (
	ParticleSphere ParticleFigure = iota
	ParticleCircle
)

// ParticleOrbMotion integrates angular, breathing and light phases without UI state.
type ParticleOrbMotion struct {
	last         time.Time
	Angle, Light float64
	Speed        float64
	Breath, Rate float64
	Moving       bool
	Afterglow    WorkingAfterglow
	Glow         float32
	exitLight    float64
	SpeedScale   float64

	// BreathWeight and Dim are the sphere's breath and paused-material strengths.
	BreathWeight, Dim         float32
	exitBreathWeight, exitDim float32
}

// Step advances a permitted field, preserves continuity across phase changes,
// and excludes hidden gaps from elapsed movement. A resting sphere is static;
// a resting ring retains its separate slow drift.
func (m *ParticleOrbMotion) Step(now time.Time, phase WorkingOrbPhase, active bool, figure ParticleFigure) {
	if !m.last.IsZero() && now.Before(m.last) {
		now = m.last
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
		if m.SpeedScale > 0 {
			speed *= m.SpeedScale
		}
	}
	moving := active && speed > 0
	var dt float64
	if m.last.IsZero() {
		m.Angle, m.Light, m.Speed = .35, light, speed
		m.Rate = rate
		if figure == ParticleSphere && moving {
			m.BreathWeight = 1
		}
	} else {
		dt = now.Sub(m.last).Seconds()
	}
	if dt > .25 {
		m.Afterglow = WorkingAfterglow{}
	}
	if m.Moving && !moving {
		m.exitLight = m.Light
	}
	m.Glow = m.Afterglow.Step(now, moving, true)
	if !m.Moving || !moving || dt > .25 {
		dt = 0
	}
	if figure == ParticleSphere {
		m.stepSphereLight(phase, moving, dt)
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.Light += (light - m.Light) * blend
		m.Speed += (speed - m.Speed) * blend
		m.Rate += (rate - m.Rate) * blend
		// Both figures and their 1.8× light sweep repeat together after five turns.
		period := 10 * math.Pi
		m.Angle = math.Mod(m.Angle+dt*m.Speed, period)
		m.Breath = math.Mod(m.Breath+dt*m.Rate, 1)
	} else {
		m.Light = light + (m.exitLight-light)*float64(m.Glow)
		m.Speed, m.Rate = 0, 0
	}
	m.last, m.Moving = now, moving
}

func (m *ParticleOrbMotion) stepSphereLight(phase WorkingOrbPhase, moving bool, dt float64) {
	if moving {
		// Resume from the displayed material, including a partially faded exit.
		step := float32(dt / workingFadeDuration.Seconds())
		m.BreathWeight = min(1, m.BreathWeight+step)
		m.Dim = max(0, m.Dim-step)
		return
	}
	if m.Moving {
		m.exitBreathWeight, m.exitDim = m.BreathWeight, m.Dim
	}
	targetDim := float32(0)
	if phase == OrbPaused {
		targetDim = 1
	}
	m.BreathWeight = m.exitBreathWeight * m.Glow
	m.Dim = targetDim + (m.exitDim-targetDim)*m.Glow
}

// WorkingDotBreath maps a normalized cycle to a smooth, periodic light strength.
func WorkingDotBreath(phase float64) float32 {
	t := float32(.5 - .5*math.Cos(phase*2*math.Pi))
	return kernelbase.Smoothstep32(0, 1, t)
}
