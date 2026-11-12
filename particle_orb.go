package mila

import (
	"cmp"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// ParticleOrbOptions describes a decorative point cloud. The host supplies an
// adjacent status label; Phase and Active do not start a task or audio capture.
type ParticleOrbOptions struct {
	// Size is the square's edge in DIP. Zero selects 144; small sizes use fewer dots.
	Size         float32
	Phase        WorkingOrbPhase
	Active       bool
	ReduceMotion bool
}

// ParticleOrb projects a rotating sphere of points into native painter circles.
// Thinking folds it into a tilted orbit; resting and paused poses stay still.
func ParticleOrb(c *ui.Context, o ParticleOrbOptions) ui.Element {
	size := o.Size
	if size <= 0 {
		size = 144
	}
	root := ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true)
	motion := ui.Local(root, "particle-orb-pose", func() particleOrbMotion { return particleOrbMotion{} })
	active := o.Active && c.WindowActive() && !o.ReduceMotion && !c.Preferences().ReduceMotion
	ink, accent := c.Theme().Text, c.Theme().Accent
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		drawParticleOrb(p, r, ink, accent, o.Phase, active, motion)
	})
}

type orbPoint struct{ x, y, z, orbit float64 }
type orbProjection struct {
	x, y, z, radius float32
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

type particleOrbMotion struct {
	last                time.Time
	angle, fold, energy float64
	speed               float64
	moving              bool
	projected           [256]orbProjection
}

func (m *particleOrbMotion) step(now time.Time, phase WorkingOrbPhase, active bool) {
	fold, energy, speed := 0.0, 1.0, .38
	switch phase {
	case OrbThinking:
		fold, energy, speed = 1, .65, 1.1
	case OrbResting, OrbPaused:
		energy, speed = 0, 0
	}
	moving := active && speed > 0
	if m.last.IsZero() {
		m.angle, m.fold, m.energy, m.speed = .35, fold, energy, speed
	}
	dt := now.Sub(m.last).Seconds()
	if !m.moving || !moving || dt < 0 || dt > .25 {
		dt = 0
	}
	if moving {
		blend := 1 - math.Exp(-dt/.16)
		m.fold += (fold - m.fold) * blend
		m.energy += (energy - m.energy) * blend
		m.speed += (speed - m.speed) * blend
		m.angle = math.Mod(m.angle+dt*m.speed, 2*math.Pi)
	} else {
		m.fold, m.energy, m.speed = fold, energy, speed
	}
	m.last, m.moving = now, moving
}

func drawParticleOrb(p *ui.Painter, r ui.Rect, ink, accent ui.Color, phase WorkingOrbPhase, active bool, motion *particleOrbMotion) {
	motion.step(p.Now(), phase, active)
	if motion.moving {
		p.AnimationFrameRate(30)
	}
	set := 1
	if r.W < 72 {
		set = 0
	}
	points := particleOrbPoints()[set]
	angle, fold, energy := motion.angle, motion.fold, motion.energy
	sin, cos := math.Sincos(angle)
	radius := float64(min(r.W, r.H)) * .37
	dot := max(.65, float64(r.W)/150)
	opacity := 1.0
	if phase == OrbPaused {
		opacity = .45
	}
	for i, point := range points {
		x, z := point.x*cos+point.z*sin, -point.x*sin+point.z*cos
		y, z := point.y*.951-z*.309, point.y*.309+z*.951
		wave := 1 + energy*.035*math.Sin(3*math.Atan2(y, x)+angle*1.6+z*2)
		orbit := point.orbit + angle*.8
		x = x*wave*(1-fold) + math.Cos(orbit)*1.04*fold
		y = y*wave*(1-fold) + math.Sin(orbit)*.52*fold
		z = z*(1-fold) + math.Sin(orbit)*.8*fold
		perspective := 2.8 / (2.8 - z*.35)
		depth := max(0.0, min(1.0, (z+1)/2))
		tint := energy * depth * (.15 + .45*(.5+.5*math.Sin(point.orbit*2-angle*1.3)))
		motion.projected[i] = orbProjection{
			x: r.X + r.W/2 + float32(x*radius*perspective),
			y: r.Y + r.H/2 + float32(y*radius*perspective),
			z: float32(z), radius: float32(dot * (.65 + .7*depth)),
			color: ink.Mix(accent, float32(tint)).Alpha(float32((.15 + .75*math.Pow(depth, .8)) * opacity)),
		}
	}
	projected := motion.projected[:len(points)]
	slices.SortFunc(projected, func(a, b orbProjection) int { return cmp.Compare(a.z, b.z) })
	for _, point := range projected {
		p.Fill(ui.Rect{X: point.x - point.radius, Y: point.y - point.radius, W: 2 * point.radius, H: 2 * point.radius}, point.color, point.radius)
	}
}
