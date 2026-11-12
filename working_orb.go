package mila

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// WorkingOrbPhase selects the material and rhythm of WorkingOrb. The host
// supplies the adjacent status label and separately enables actual activity.
type WorkingOrbPhase uint8

const (
	OrbWorking WorkingOrbPhase = iota
	OrbThinking
	OrbResting
	OrbPaused
)

type workingOrbProfile struct{ spread, luster, speed, aura, rings float64 }

func orbProfile(phase WorkingOrbPhase) workingOrbProfile {
	switch phase {
	case OrbThinking:
		return workingOrbProfile{spread: .76, luster: .86, speed: 24, aura: .25, rings: .68}
	case OrbResting:
		return workingOrbProfile{spread: .9, luster: 1, aura: .16}
	case OrbPaused:
		return workingOrbProfile{spread: .72, luster: .35, aura: .055}
	default:
		return workingOrbProfile{spread: 1.04, luster: 1, speed: 46, aura: .3, rings: 1}
	}
}

// Only paint-local state is retained. Host observations and view rebuilds do
// not reset the angle. A long gap resumes without integrating hidden time.
type workingOrbMotion struct {
	last      time.Time
	angle     float64
	profile   workingOrbProfile
	moving    bool
	afterglow workingAfterglow
	glow      float32
	exit      workingOrbProfile
}

func (m *workingOrbMotion) step(now time.Time, phase WorkingOrbPhase, active bool) {
	target := orbProfile(phase)
	moving := active && target.speed > 0
	if m.last.IsZero() {
		m.angle = -28
		m.profile = target
	}
	dt := now.Sub(m.last).Seconds()
	if dt > .25 {
		m.afterglow = workingAfterglow{}
	}
	if m.moving && !moving {
		m.exit = m.profile
	}
	m.glow = m.afterglow.step(now, moving, true)
	if !m.moving || !moving || dt < 0 || dt > .25 {
		dt = 0
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.profile.spread += (target.spread - m.profile.spread) * blend
		m.profile.luster += (target.luster - m.profile.luster) * blend
		m.profile.speed += (target.speed - m.profile.speed) * blend
		m.profile.aura += (target.aura - m.profile.aura) * blend
		m.profile.rings += (target.rings - m.profile.rings) * blend
		m.angle = math.Mod(m.angle+dt*m.profile.speed, 360)
	} else {
		m.profile = target
		g := float64(m.glow)
		m.profile.spread += (m.exit.spread - target.spread) * g
		m.profile.luster += (m.exit.luster - target.luster) * g
		m.profile.aura += (m.exit.aura - target.aura) * g
		m.profile.rings += (m.exit.rings - target.rings) * g
		m.profile.speed = 0
	}
	m.last, m.moving = now, moving
}

// Immutable paths describe two folded ribbons in a 12-DIP coordinate space.
// Their transforms change during painting; no SVG or path is generated per frame.
var workingOrbFolds = sync.OnceValue(func() [2]*ui.Path {
	return [2]*ui.Path{
		new(ui.Path).MoveTo(-6, -2.8).
			CubeTo(-1.4, -6.7, 6.2, -3.7, 4.4, .6).
			CubeTo(3, 3.8, -2.6, .8, -1.7, 4.7).
			CubeTo(-5.6, 2.2, 2.9, .1, 1.8, -1.7).
			CubeTo(.8, -3.4, -3.6, -.7, -6, -2.8).Close(),
		new(ui.Path).MoveTo(-5.5, 2.7).
			CubeTo(-1.9, 5.9, 5.9, 3.1, 4.8, -.9).
			CubeTo(2.9, -3.4, -2.2, -.4, -1, -4.8).
			CubeTo(-4.9, -1.8, 3.4, .3, 1.9, 2).
			CubeTo(.5, 3.6, -3.6, .8, -5.5, 2.7).Close(),
	}
})

var workingOrbRings = sync.OnceValue(func() [2]*ui.Path {
	return [2]*ui.Path{
		new(ui.Path).Circle(0, 0, 12.1).Circle(0, 0, 11.5).FillRule(ui.EvenOdd),
		new(ui.Path).Circle(0, 0, 13.7).Circle(0, 0, 13.15).FillRule(ui.EvenOdd),
	}
})

func drawWorkingOrbHalo(p *ui.Painter, cx, cy float32, ink ui.Color, motion *workingOrbMotion) {
	aura := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
	strength := float32(motion.profile.aura)
	p.FillRadialGradient(aura, ui.RadialGradient{Radius: 14, Stops: []ui.GradientStop{
		{Color: ink.Alpha(.85 * strength), At: .65},
		{Color: ink.Alpha(.42 * strength), At: .82},
		{Color: ui.Transparent, At: 1},
	}}, 14)
	weight := float32(motion.profile.rings)
	if weight == 0 {
		return
	}
	p.Transform(ui.Translation(cx, cy), 0, 0, func() {
		for i, ring := range workingOrbRings() {
			p.FillPathConicGradient(ring, ui.ConicGradient{Angle: float32(motion.angle)*.62 + float32(i)*180,
				Stops: []ui.GradientStop{
					{Color: ink.Alpha(.09 * weight), At: 0},
					{Color: ink.Alpha(.34 * weight), At: .25},
					{Color: ink.Alpha(.12 * weight), At: .5},
					{Color: ink.Alpha(.24 * weight), At: .75},
					{Color: ink.Alpha(.09 * weight), At: 1},
				}})
		}
	})
}

func drawWorkingOrb(p *ui.Painter, r ui.Rect, ink ui.Color, phase WorkingOrbPhase, active bool, motion *workingOrbMotion) {
	motion.step(p.Now(), phase, active)
	if motion.moving || motion.glow > 0 {
		p.AnimationFrameRate(30)
	}
	const size float32 = 20
	scale := size / 12
	ball := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
	cx, cy := ball.X+size/2, ball.Y+size/2
	drawWorkingOrbHalo(p, cx, cy, ink, motion)
	pearl := ui.RGB(247, 249, 250)
	shade := ui.RGB(24, 29, 34).Mix(ink, .18)
	luster := float32(motion.profile.luster)
	// Small markers need broad dark and light surfaces: a bright base and
	// reflection together would flatten the moving folds into one pale pixel mass.
	base := ink.Mix(shade, .44).Mix(pearl, .06+.04*luster)
	p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .32, Y: .26}, Radius: 11 * scale,
		Stops: []ui.GradientStop{{Color: base.Mix(pearl, .24*luster), At: 0}, {Color: base, At: .45}, {Color: shade, At: 1}}}, size/2)
	p.Clip(ball, size/2, func() {
		p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .56, Y: .61}, Radius: 4.8 * scale,
			Stops: []ui.GradientStop{{Color: shade.Alpha(.6 * luster), At: 0}, {Color: ui.Transparent, At: 1}}}, size/2)
		spread := float32(motion.profile.spread)
		angle := float32(motion.angle)
		folds := workingOrbFolds()
		for i, fold := range folds {
			rotation := angle
			if i == 1 {
				rotation = -angle*.71 + 36
			}
			t := ui.Scaling(scale*spread, scale*(.85+.15*spread)).Then(ui.Rotation(rotation)).Then(ui.Translation(cx, cy))
			p.Transform(t, 0, 0, func() {
				p.FillPathGradient(fold, ui.LinearGradient{Angle: 138, Stops: []ui.GradientStop{
					{Color: pearl.Alpha(.12 * luster), At: 0},
					{Color: pearl.Alpha(.95 * luster), At: .34},
					{Color: base.Mix(pearl, .45).Alpha(.8 * luster), At: .52},
					{Color: shade.Alpha(.25 + .4*luster), At: .76},
					{Color: pearl.Alpha(.16 * luster), At: 1},
				}})
			})
		}
		// The light source stays put as the folds turn under its soft reflection.
		p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .29, Y: .22}, Radius: 5.3 * scale,
			Stops: []ui.GradientStop{{Color: pearl.Alpha(.24 * luster), At: 0}, {Color: pearl.Alpha(.06 * luster), At: .42}, {Color: ui.Transparent, At: 1}}}, size/2)
	})
	p.Stroke(ball, ink.Mix(pearl, .48).Alpha(.6), size/2, .65)
}
