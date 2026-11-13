package workingcore

import (
	"cmp"
	"github.com/egoist/mygo/ui"
	"math"
	"slices"
	"sync"
	"time"
)

// ParticleOrbOptions describes a decorative point field with a host status label.
type ParticleOrbOptions struct {
	// Size is the square's edge in DIP. Zero selects 144; small sizes use fewer dots.
	Size  float32
	Phase WorkingOrbPhase
	// Active permits motion. Resting spheres stay still; resting rings rotate slowly.
	Active       bool
	ReduceMotion bool
}

// ParticleOrb retains a round sphere in every phase. Resting stays still;
// working accelerates with whole-sphere breathing between gray and the accent.
func ParticleOrb(c *ui.Context, o ParticleOrbOptions) ui.Element {
	return particleFigureView(c, o, ParticleSphere)
}

// ParticleRingOptions shares size, phase and motion permission with the sphere.
type ParticleRingOptions = ParticleOrbOptions

// ParticleRing draws an independent circular particle orbit with an open center.
// Its shape never changes into a sphere when the phase changes.
func ParticleRing(c *ui.Context, o ParticleRingOptions) ui.Element {
	return particleFigureView(c, o, ParticleCircle)
}

type particleFigure uint8

const (
	ParticleSphere particleFigure = iota
	ParticleCircle
)

func particleFigureView(c *ui.Context, o ParticleOrbOptions, figure particleFigure) ui.Element {
	size := o.Size
	if size <= 0 {
		size = 144
	}
	root := ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true)
	motion := ui.Local(root, figure, func() ParticleOrbMotion { return ParticleOrbMotion{} })
	animate := c.WindowActive() && !o.ReduceMotion && !c.Preferences().ReduceMotion
	active := o.Active && animate
	ink, accent := c.Theme().Text, c.Theme().Accent
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !animate {
			motion.afterglow, motion.Moving = WorkingAfterglow{}, false
		}
		motion.speedScale = 1 - .7*float64(min(max((size-28)/116, 0), 1))
		drawParticleOrb(p, r, ink, accent, o.Phase, active, figure, motion)
	})
}

type orbPoint struct{ x, y, z, orbit float64 }
type orbProjection struct {
	x, y, z, radius float32
	alpha           float32
	color           ui.Color
}

var particleOrbPoints = sync.OnceValue(func() [2][]orbPoint {
	var sets [2][]orbPoint
	for set, count := range []int{48, 256} {
		points := make([]orbPoint, count)
		for i := range points {
			y := 1 - 2*(float64(i)+.5)/float64(count)
			radius, angle := math.Sqrt(1-y*y), float64(i)*math.Pi*(3-math.Sqrt(5))
			points[i] = orbPoint{math.Cos(angle) * radius, y, math.Sin(angle) * radius, float64(i) * 2 * math.Pi / float64(count)}
		}
		sets[set] = points
	}
	return sets
})

type ParticleOrbMotion struct {
	last         time.Time
	Angle, Light float64
	Speed        float64
	Breath, Rate float64
	Moving       bool
	afterglow    WorkingAfterglow
	Glow         float32
	exitLight    float64
	speedScale   float64
	projected    [256]orbProjection
}

func (m *ParticleOrbMotion) Step(now time.Time, phase WorkingOrbPhase, active bool, figure particleFigure) {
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
		if m.speedScale > 0 {
			speed *= m.speedScale
		}
	}
	moving := active && speed > 0
	if m.last.IsZero() {
		m.Angle, m.Light, m.Speed = .35, light, speed
		m.Rate = rate
	}
	dt := now.Sub(m.last).Seconds()
	if dt > .25 {
		m.afterglow = WorkingAfterglow{}
	}
	if m.Moving && !moving {
		m.exitLight = m.Light
	}
	m.Glow = m.afterglow.Step(now, moving, true)
	if !m.Moving || !moving || dt < 0 || dt > .25 {
		dt = 0
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.Light += (light - m.Light) * blend
		m.Speed += (speed - m.Speed) * blend
		m.Rate += (rate - m.Rate) * blend
		m.Angle = math.Mod(m.Angle+dt*m.Speed, 2*math.Pi)
		m.Breath = math.Mod(m.Breath+dt*m.Rate, 1)
	} else {
		m.Light = light + (m.exitLight-light)*float64(m.Glow)
		m.Speed, m.Rate = 0, 0
	}
	m.last, m.Moving = now, moving
}

func drawParticleOrb(p *ui.Painter, r ui.Rect, ink, accent ui.Color, phase WorkingOrbPhase, active bool, figure particleFigure, motion *ParticleOrbMotion) {
	motion.Step(p.Now(), phase, active, figure)
	if motion.Moving || motion.Glow > 0 {
		p.AnimationFrameRate(30)
	}
	set := 1
	if r.W < 72 {
		set = 0
	}
	points := particleOrbPoints()[set]
	angle, light := motion.Angle, motion.Light
	sin, cos := math.Sincos(angle)
	size := min(r.W, r.H)
	radius := float64(size) * .38
	dot := max(.65, float64(r.W)/150)
	opacity := 1.0
	if phase == OrbPaused {
		opacity = .45 + .55*float64(motion.Glow)
	}
	breath := float32(0)
	if figure == ParticleSphere {
		breath = WorkingDotBreath(motion.Breath) * motion.Glow
		breath *= 1 - .55*min(max((size-28)/116, 0), 1)
		// Color and brightness breathe together across the entire sphere, so
		// the active state remains readable at the compact working-bar size.
		ink = ink.Mix(accent, .82*breath)
		opacity *= float64(.82 + .18*breath)
		// Orthographic points and a fixed circular shell keep the silhouette
		// round. Phase lighting never changes positions or the shell's size.
		shellRadius := size * .415
		shell := ui.Rect{X: r.X + r.W/2 - shellRadius, Y: r.Y + r.H/2 - shellRadius, W: 2 * shellRadius, H: 2 * shellRadius}
		p.FillRadialGradient(shell, ui.RadialGradient{Center: ui.Point{X: .35, Y: .28}, Radius: 2 * shellRadius, Stops: []ui.GradientStop{
			{Color: ink.Alpha(float32(.035 * opacity)), At: 0},
			{Color: ink.Alpha(float32(.01 * opacity)), At: 1},
		}}, shellRadius)
		p.Stroke(shell, ink.Alpha(float32(.14*opacity)), shellRadius, max(.5, min(.75, size/200)))
	}
	for i, point := range points {
		x, z := point.x*cos+point.z*sin, -point.x*sin+point.z*cos
		y, z := point.y*.951-z*.309, point.y*.309+z*.951
		focus := max(0, min(1, (light-.45)/.55))
		beam := math.Pow(max(0, math.Cos(y*3-angle*1.8)), 8+14*focus)
		if figure == ParticleCircle {
			orbit := point.orbit + angle
			x, y, z = math.Cos(orbit), math.Sin(orbit), math.Sin(orbit)*.4
			beam = math.Pow(max(0, math.Cos(point.orbit-angle*1.8)), 8)
		}
		depth := max(0.0, min(1.0, (z+1)/2))
		tint := light * depth * (.1 + .7*beam)
		if figure == ParticleSphere {
			tint *= .14
		}
		alpha := float32((.12 + .65*math.Pow(depth, .8) + .2*beam*light) * opacity)
		pointColor := ink.Mix(accent, float32(tint))
		if figure == ParticleSphere {
			pointColor = pointColor.Mix(ui.RGB(255, 255, 255), float32(.22*focus*beam))
		}
		motion.projected[i] = orbProjection{
			x: r.X + r.W/2 + float32(x*radius),
			y: r.Y + r.H/2 + float32(y*radius),
			z: float32(z), radius: float32(dot * (.65 + .7*depth)),
			color: pointColor.Alpha(alpha), alpha: alpha,
		}
	}
	projected := motion.projected[:len(points)]
	slices.SortFunc(projected, func(a, b orbProjection) int { return cmp.Compare(a.z, b.z) })
	for _, point := range projected {
		dot := ui.Rect{X: point.x - point.radius, Y: point.y - point.radius, W: 2 * point.radius, H: 2 * point.radius}
		if figure == ParticleCircle {
			p.Fill(dot, point.color, point.radius)
			continue
		}
		// Subpixel marks read as soft light; larger foreground points can also
		// retain a contour as their center clears. Neither changes its extent.
		detail := max(float32(0), min(float32(1), (point.radius-1)/.25))
		core := point.alpha * (1 - .32*detail*breath)
		p.Fill(dot, point.color.Alpha(core), point.radius)
		if detail > 0 {
			p.Stroke(dot, point.color.Alpha(point.alpha*.62*detail), point.radius, min(.4, point.radius*.35))
			glint := point.radius * .28
			position := .28 + .44*breath
			p.Fill(ui.Rect{X: dot.X + dot.W*position - glint, Y: dot.Y + dot.H*position - glint, W: 2 * glint, H: 2 * glint}, point.color.Mix(ui.RGB(255, 255, 255), .45).Alpha(point.alpha*.18*detail), glint)
		}
	}
}
