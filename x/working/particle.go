package working

import (
	"cmp"
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ParticleOrbOptions describes a decorative point field with a host status label.
type ParticleOrbOptions struct {
	// Size is the square's edge in DIP. Non-positive or non-finite values default
	// to 144; small sizes use fewer dots.
	Size float32
	// Phase supplies the live decorative phase. Nil defaults to OrbWorking.
	Phase func() WorkingOrbPhase
}

// ParticleOrb retains a round sphere in every phase. Resting stays still;
// working accelerates with whole-sphere breathing between gray and the accent.
// ExecutionWaiting maps to the static resting frame to represent awaiting
// external input, relying on the adjacent status label to distinguish it from
// active loading states.
func ParticleOrb[B ui.BoolValue](active B, o ParticleOrbOptions) ui.Element {
	readActive, _, _ := readers.Bool(active)
	return particleFigureView(readActive, o, particleSphere)
}

// ParticleRingOptions shares size and phase configuration with ParticleOrb.
type ParticleRingOptions = ParticleOrbOptions

// ParticleRing draws an independent circular particle orbit with an open center.
// Its shape never changes into a sphere when the phase changes. ExecutionWaiting
// renders a static single-frame ring to indicate waiting for external input;
// the companion status label distinguishes it from active loading.
func ParticleRing[B ui.BoolValue](active B, o ParticleRingOptions) ui.Element {
	readActive, _, _ := readers.Bool(active)
	return particleFigureView(readActive, o, particleCircle)
}

type particleFigure = workingcore.ParticleFigure

const (
	particleSphere = workingcore.ParticleSphere
	particleCircle = workingcore.ParticleCircle
)

func particleSize(size float32) float32 {
	if size <= 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
		return 144
	}
	return size
}

func particleFigureView(readActive func() bool, o ParticleOrbOptions, figure particleFigure) ui.Element {
	size := particleSize(o.Size)
	root := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true)
	activeMemo := ui.NewMemo(readActive)
	phaseMemo := ui.NewMemo(func() int {
		if o.Phase == nil {
			return int(OrbWorking)
		}
		return int(o.Phase())
	})
	var animation particleOrbMotion
	bindPaint(root, func() {
		_ = activeMemo.Get()
		_ = phaseMemo.Get()
	}, func() { animation.pause() }, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, allowed bool) paintRate {
		return animation.paint(p, r, tok, size, WorkingOrbPhase(phaseMemo.Peek()), activeMemo.Peek(), figure, allowed)
	})
	return root
}

func (a *particleOrbMotion) pause() {
	a.Afterglow, a.Moving = workingAfterglow{}, false
}

func (a *particleOrbMotion) paint(p *ui.Painter, r ui.Rect, tok *theme.Tokens, size float32, phase WorkingOrbPhase, active bool, figure particleFigure, allowed bool) paintRate {
	if !allowed {
		a.pause()
	}
	dim := min(r.W, r.H)
	if dim <= 0 {
		dim = size
	}
	a.SpeedScale = 1 - .7*float64(min(max((dim-28)/116, 0), 1))
	drawParticleOrb(p, r, tok.Text.Primary, tok.Action.Primary, workingSpecular(tok), phase, active && allowed, figure, a)
	return glowRate(a.Moving, a.Glow)
}

type orbPoint struct{ x, y, z, orbit float64 }
type orbProjection struct {
	x, y, z, radius float32
	alpha           float32
	color           s.Color
}

// sortOrbProjections orders projected orb particles back-to-front by depth in
// place with zero heap allocations and without interface or generic sort overhead.
func sortOrbProjections(items []orbProjection) {
	// Ciura gap sequence covering both 48-point and 256-point particle sets.
	for _, gap := range [...]int{132, 57, 23, 10, 4, 1} {
		for i := gap; i < len(items); i++ {
			cur := items[i]
			j := i
			for ; j >= gap && cmp.Compare(items[j-gap].z, cur.z) > 0; j -= gap {
				items[j] = items[j-gap]
			}
			items[j] = cur
		}
	}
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
	workingcore.ParticleOrbMotion
	projected [256]orbProjection
}

func drawParticleOrb(p *ui.Painter, r ui.Rect, ink, accent, specular s.Color, phase WorkingOrbPhase, active bool, figure particleFigure, animation *particleOrbMotion) {
	size := min(r.W, r.H)
	animation.Step(p.Now(), phase, active, figure)
	// Leave room after the 38% projection radius for dots scaled by depth and beam.
	maxDotFraction := .085
	dot := min(max(.65, float64(size)/150), maxDotFraction*float64(size))
	if figure == particleCircle {
		// Ring particles use a wider multi-scale size hierarchy across bands;
		// cap the base radius so outer-band highlights stay inside the bounds.
		maxDotFraction = .052
		dot = min(max(.68, float64(size)/120), maxDotFraction*float64(size))
	}
	set := 1
	if size < 72 {
		set = 0
	}
	points := particleOrbPoints()[set]
	angle, light := animation.Angle, animation.Light
	sin, cos := math.Sincos(angle)
	focus := max(0, min(1, (light-.45)/.55))
	radius := float64(size) * .38
	opacity := 1.0
	if figure == particleCircle {
		energy := max(0.0, min(1.0, (light-.12)/(.45-.12)))
		if phase == OrbPaused {
			opacity = .45 + (.23+.32*energy)*float64(animation.Glow)
		} else {
			// Resting rings keep their monochrome drift while subtly dimming
			// below active phases; tying opacity to animation.Light avoids pops.
			opacity = .68 + .32*energy
		}
	}
	breath := float32(0)
	if figure == particleSphere {
		opacity -= .55 * float64(animation.Dim)
		breath = workingcore.WorkingDotBreath(animation.Breath) * animation.BreathWeight
		breath *= 1 - .55*min(max((size-28)/116, 0), 1)
		// Color and brightness breathe together across the entire sphere, so
		// the active state remains readable at the compact working-bar size.
		ink = ink.Mix(accent, .82*breath)
		opacity *= float64(.82 + .18*breath)
		// Orthographic points and a fixed circular shell keep the silhouette
		// round. Phase lighting never changes positions or the shell's size.
		shellRadius := size * .415
		shell := ui.Rect{X: r.X + r.W/2 - shellRadius, Y: r.Y + r.H/2 - shellRadius, W: 2 * shellRadius, H: 2 * shellRadius}
		shellStops := [...]ui.GradientStop{
			{Color: ink.Alpha(float32(.035 * opacity)), At: 0},
			{Color: ink.Alpha(float32(.01 * opacity)), At: 1},
		}
		p.FillRadialGradient(shell, ui.RadialGradient{Center: ui.Point{X: .35, Y: .28}, Radius: 2 * shellRadius, Stops: shellStops[:]}, shellRadius)
		p.Border(shell, ink.Alpha(float32(.14*opacity)), max(.5, min(.75, size/200)), shellRadius)
	}
	for i, point := range points {
		var x, y, z, beam float64
		pointRadius := float32(0)
		if figure == particleCircle {
			// Distribute particles across three concentric orbital bands with
			// golden-angle phase offsets so the ring reads as a dimensional
			// particle band while keeping an evenly circular outer silhouette.
			ringR, bandScale := 1.0, 0.96
			switch i % 3 {
			case 1:
				ringR, bandScale = 0.915, 1.38
			case 2:
				ringR, bandScale = 0.835, 0.74
			}
			orbit := point.orbit + angle
			sinO, cosO := math.Sincos(orbit)
			x = cosO * ringR
			y = sinO * ringR
			z = max(-1.0, min(1.0, sinO*0.48+point.z*0.52))
			beam = math.Pow(max(0, math.Cos(point.orbit-angle*1.8)), 6)
			depth := max(0.0, min(1.0, (z+1)/2))
			sizeMod := 0.78 + 0.44*math.Abs(point.x)
			pointRadius = float32(dot * bandScale * sizeMod * (0.62 + 0.78*depth + 0.32*beam*light))
		} else {
			x, z = point.x*cos+point.z*sin, -point.x*sin+point.z*cos
			y, z = point.y*.951-z*.309, point.y*.309+z*.951
			beam = math.Pow(max(0, math.Cos(y*3-angle*1.8)), 8+14*focus)
		}
		depth := max(0.0, min(1.0, (z+1)/2))
		tint := light * depth * (.1 + .7*beam)
		if figure == particleSphere {
			tint *= .14
		}
		alpha := float32((.12 + .65*math.Pow(depth, .8) + .2*beam*light) * opacity)
		pointColor := ink.Mix(accent, float32(tint))
		if figure == particleSphere {
			pointColor = pointColor.Mix(specular, float32(.22*focus*beam))
			pointRadius = float32(dot * (.65 + .7*depth))
		} else {
			pointColor = pointColor.Mix(specular, float32(.18*beam*light))
		}
		quant := func(v float64) float32 { return float32(math.Round(v*16)) / 16 }
		localX := quant(float64(r.W/2) + x*radius)
		localY := quant(float64(r.H/2) + y*radius)
		pointRadius = quant(float64(pointRadius))
		animation.projected[i] = orbProjection{
			x: r.X + localX,
			y: r.Y + localY,
			z: float32(z), radius: pointRadius,
			color: pointColor.Alpha(alpha), alpha: alpha,
		}
	}
	projected := animation.projected[:len(points)]
	sortOrbProjections(projected)
	for _, point := range projected {
		dot := ui.Rect{X: point.x - point.radius, Y: point.y - point.radius, W: 2 * point.radius, H: 2 * point.radius}
		if figure == particleCircle {
			p.Fill(dot, point.color, point.radius)
			continue
		}
		// Subpixel marks read as soft light; larger foreground points can also
		// retain a contour as their center clears. Neither changes its extent.
		detail := max(float32(0), min(float32(1), (point.radius-1)/.25))
		core := point.alpha * (1 - .32*detail*breath)
		p.Fill(dot, point.color.Alpha(core), point.radius)
		if detail > 0 {
			p.Border(dot, point.color.Alpha(point.alpha*.62*detail), min(.4, point.radius*.35), point.radius)
			glint := point.radius * .28
			position := .28 + .44*breath
			p.Fill(ui.Rect{X: dot.X + dot.W*position - glint, Y: dot.Y + dot.H*position - glint, W: 2 * glint, H: 2 * glint}, point.color.Mix(specular, .45).Alpha(point.alpha*.18*detail), glint)
		}
	}
}
