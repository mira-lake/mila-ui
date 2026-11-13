package workingcore

import (
	"github.com/egoist/mygo/ui"
	"math"
	"sync"
	"time"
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

type workingOrbProfile struct{ spread, Luster, Speed, aura, Rings float64 }

func OrbProfile(phase WorkingOrbPhase) workingOrbProfile {
	switch phase {
	case OrbThinking:
		return workingOrbProfile{spread: .76, Luster: .86, Speed: 24, aura: .25, Rings: .68}
	case OrbResting:
		return workingOrbProfile{spread: .9, Luster: 1, aura: .16}
	case OrbPaused:
		return workingOrbProfile{spread: .72, Luster: .35, aura: .055}
	default:
		return workingOrbProfile{spread: 1.04, Luster: 1, Speed: 46, aura: .3, Rings: 1}
	}
}

// Only paint-local state is retained. Host observations and view rebuilds do
// not reset the angle. A long gap resumes without integrating hidden time.
type WorkingOrbMotion struct {
	last      time.Time
	Angle     float64
	Profile   workingOrbProfile
	Moving    bool
	afterglow WorkingAfterglow
	Glow      float32
	exit      workingOrbProfile
}

func (m *WorkingOrbMotion) Step(now time.Time, phase WorkingOrbPhase, active bool) {
	target := OrbProfile(phase)
	moving := active && target.Speed > 0
	if m.last.IsZero() {
		m.Angle = -28
		m.Profile = target
	}
	dt := now.Sub(m.last).Seconds()
	if dt > .25 {
		m.afterglow = WorkingAfterglow{}
	}
	if m.Moving && !moving {
		m.exit = m.Profile
	}
	m.Glow = m.afterglow.Step(now, moving, true)
	if !m.Moving || !moving || dt < 0 || dt > .25 {
		dt = 0
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.Profile.spread += (target.spread - m.Profile.spread) * blend
		m.Profile.Luster += (target.Luster - m.Profile.Luster) * blend
		m.Profile.Speed += (target.Speed - m.Profile.Speed) * blend
		m.Profile.aura += (target.aura - m.Profile.aura) * blend
		m.Profile.Rings += (target.Rings - m.Profile.Rings) * blend
		m.Angle = math.Mod(m.Angle+dt*m.Profile.Speed, 360)
	} else {
		m.Profile = target
		g := float64(m.Glow)
		m.Profile.spread += (m.exit.spread - target.spread) * g
		m.Profile.Luster += (m.exit.Luster - target.Luster) * g
		m.Profile.aura += (m.exit.aura - target.aura) * g
		m.Profile.Rings += (m.exit.Rings - target.Rings) * g
		m.Profile.Speed = 0
	}
	m.last, m.Moving = now, moving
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

func drawWorkingOrbHalo(p *ui.Painter, cx, cy float32, ink ui.Color, motion *WorkingOrbMotion) {
	aura := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
	strength := float32(motion.Profile.aura)
	p.FillRadialGradient(aura, ui.RadialGradient{Radius: 14, Stops: []ui.GradientStop{
		{Color: ink.Alpha(.85 * strength), At: .65},
		{Color: ink.Alpha(.42 * strength), At: .82},
		{Color: ui.Transparent, At: 1},
	}}, 14)
	weight := float32(motion.Profile.Rings)
	if weight == 0 {
		return
	}
	p.Transform(ui.Translation(cx, cy), 0, 0, func() {
		for i, ring := range workingOrbRings() {
			p.FillPathConicGradient(ring, ui.ConicGradient{Angle: float32(motion.Angle)*.62 + float32(i)*180,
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

func drawWorkingOrb(p *ui.Painter, r ui.Rect, ink ui.Color, phase WorkingOrbPhase, active bool, motion *WorkingOrbMotion) {
	motion.Step(p.Now(), phase, active)
	if motion.Moving || motion.Glow > 0 {
		p.AnimationFrameRate(30)
	}
	const size float32 = 20
	scale := size / 12
	ball := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
	cx, cy := ball.X+size/2, ball.Y+size/2
	drawWorkingOrbHalo(p, cx, cy, ink, motion)
	pearl := ui.RGB(247, 249, 250)
	shade := ui.RGB(24, 29, 34).Mix(ink, .18)
	luster := float32(motion.Profile.Luster)
	// Small markers need broad dark and light surfaces: a bright base and
	// reflection together would flatten the moving folds into one pale pixel mass.
	base := ink.Mix(shade, .44).Mix(pearl, .06+.04*luster)
	p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .32, Y: .26}, Radius: 11 * scale,
		Stops: []ui.GradientStop{{Color: base.Mix(pearl, .24*luster), At: 0}, {Color: base, At: .45}, {Color: shade, At: 1}}}, size/2)
	p.Clip(ball, size/2, func() {
		p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .56, Y: .61}, Radius: 4.8 * scale,
			Stops: []ui.GradientStop{{Color: shade.Alpha(.6 * luster), At: 0}, {Color: ui.Transparent, At: 1}}}, size/2)
		spread := float32(motion.Profile.spread)
		angle := float32(motion.Angle)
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
