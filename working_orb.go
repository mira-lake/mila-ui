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

type workingOrbProfile struct{ spread, luster, speed float64 }

func orbProfile(phase WorkingOrbPhase) workingOrbProfile {
	switch phase {
	case OrbThinking:
		return workingOrbProfile{.76, .86, 24}
	case OrbResting:
		return workingOrbProfile{.9, 1, 0}
	case OrbPaused:
		return workingOrbProfile{.72, .35, 0}
	default:
		return workingOrbProfile{1.04, 1, 46}
	}
}

// Only paint-local state is retained. Host observations and view rebuilds do
// not reset the angle. A long gap resumes without integrating hidden time.
type workingOrbMotion struct {
	last    time.Time
	angle   float64
	profile workingOrbProfile
	moving  bool
}

func (m *workingOrbMotion) step(now time.Time, phase WorkingOrbPhase, active bool) {
	target := orbProfile(phase)
	moving := active && target.speed > 0
	if m.last.IsZero() {
		m.angle = -28
		m.profile = target
	}
	dt := now.Sub(m.last).Seconds()
	if !m.moving || !moving || dt < 0 || dt > .25 {
		dt = 0
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.profile.spread += (target.spread - m.profile.spread) * blend
		m.profile.luster += (target.luster - m.profile.luster) * blend
		m.profile.speed += (target.speed - m.profile.speed) * blend
		m.angle = math.Mod(m.angle+dt*m.profile.speed, 360)
	} else {
		m.profile = target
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

func drawWorkingOrb(p *ui.Painter, r ui.Rect, ink ui.Color, phase WorkingOrbPhase, active bool, motion *workingOrbMotion) {
	motion.step(p.Now(), phase, active)
	if motion.moving {
		p.AnimationFrameRate(30)
	}
	const size float32 = 12
	ball := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
	cx, cy := ball.X+6, ball.Y+6
	pearl := ui.RGB(247, 249, 250)
	shade := ui.RGB(24, 29, 34).Mix(ink, .48)
	luster := float32(motion.profile.luster)
	base := ink.Mix(pearl, .19+.14*luster)
	p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .32, Y: .26}, Radius: 11,
		Stops: []ui.GradientStop{{Color: base.Mix(pearl, .42*luster), At: 0}, {Color: base, At: .45}, {Color: shade, At: 1}}}, 6)
	p.Clip(ball, 6, func() {
		spread := float32(motion.profile.spread)
		angle := float32(motion.angle)
		folds := workingOrbFolds()
		for i, fold := range folds {
			rotation := angle
			if i == 1 {
				rotation = -angle*.71 + 36
			}
			t := ui.Scaling(spread, .85+.15*spread).Then(ui.Rotation(rotation)).Then(ui.Translation(cx, cy))
			p.Transform(t, 0, 0, func() {
				p.FillPathGradient(fold, ui.LinearGradient{Angle: 138, Stops: []ui.GradientStop{
					{Color: pearl.Alpha(.12 * luster), At: 0},
					{Color: pearl.Alpha(.88 * luster), At: .34},
					{Color: base.Mix(pearl, .4).Alpha(.64 * luster), At: .54},
					{Color: shade.Alpha(.14 + .22*luster), At: .83},
					{Color: pearl.Alpha(.16 * luster), At: 1},
				}})
			})
		}
		// The light source stays put as the folds turn under its soft reflection.
		p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .29, Y: .22}, Radius: 5.3,
			Stops: []ui.GradientStop{{Color: pearl.Alpha(.43 * luster), At: 0}, {Color: pearl.Alpha(.09 * luster), At: .42}, {Color: ui.Transparent, At: 1}}}, 6)
	})
	p.Stroke(ball, ink.Mix(pearl, .48).Alpha(.6), 6, .55)
}
