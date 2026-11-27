package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

const reasoningParticleCount = 14

var reasoningParticles = buildReasoningParticles()

type reasoningParticle struct {
	delay    time.Duration
	duration time.Duration
	opacity  float32
	scale    float32
	top      float32
	x        float32
}

func reasoningHash(index, seed int) float64 {
	v := math.Sin(float64(index+1)*12.9898+float64(seed)*78.233) * 43758.5453
	return v - math.Floor(v)
}

func buildReasoningParticles() [reasoningParticleCount]reasoningParticle {
	var out [reasoningParticleCount]reasoningParticle
	for i := range out {
		speed := 0.8 + reasoningHash(i, 21)*0.4
		out[i] = reasoningParticle{
			delay:    time.Duration((float64(i)*0.14 + reasoningHash(i, 17)*1.2) * float64(time.Second)),
			duration: time.Duration(1.9 / speed * float64(time.Second)),
			opacity:  float32(0.42 + reasoningHash(i, 11)*0.55),
			scale:    float32(0.55 + reasoningHash(i, 12)*0.45),
			top:      float32(0.16 + reasoningHash(i, 23)*0.68),
			x:        float32(0.06 + reasoningHash(i, 14)*0.88),
		}
	}
	return out
}

type reasoningStreamState struct {
	phase    float64
	lastTick time.Time
	ticking  bool
	disabled bool // Sampled from the completed track.
}

func paintReasoningGradient(p *ui.Painter, r ui.Rect, angle, middle, alpha float32, start, mid, end ui.Color) {
	stops := [...]ui.GradientStop{
		{At: 0, Color: start.Alpha(alpha)},
		{At: middle, Color: mid.Alpha(alpha)},
		{At: 1, Color: end.Alpha(alpha)},
	}
	p.FillGradient(r, ui.LinearGradient{Angle: angle, Stops: stops[:]}, reasoningTrackHeight/2)
}

func paintReasoningGlow(p *ui.Painter, track ui.Rect, rtl bool, position, dy, radius, height float32, color ui.Color) {
	if rtl {
		position = 1 - position
	}
	r := ui.Rect{X: track.X + track.W*position - radius, Y: track.Y + dy, W: 2 * radius, H: height}
	stops := [...]ui.GradientStop{{At: 0, Color: color}, {At: 1, Color: ui.Transparent}}
	p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.5}, Radius: radius, Stops: stops[:]}, 0)
}

func (s *reasoningStreamState) advance(now time.Time, streamSpeed bool, ultrafastBlend float32) {
	if streamSpeed && s.ticking {
		if dt := now.Sub(s.lastTick).Seconds(); dt > 0 && dt < 0.25 {
			s.phase += dt * (1 + 0.85*float64(ultrafastBlend))
		}
	}
	s.ticking, s.lastTick = streamSpeed, now
}

// paintParticles streams toward the start of the fill in a speed tier and
// otherwise drifts around fixed points on the Ultra track.
func (s *reasoningStreamState) paintParticles(p *ui.Painter, trackRect, fillRect ui.Rect, streamSpeed, rtl bool, particleAlpha, ultrafastBlend float32, ink ui.Color) {
	for _, pt := range reasoningParticles {
		var px, py, env float32
		py = trackRect.Y + pt.top*trackRect.H
		if streamSpeed {
			period := pt.duration.Seconds()
			cycle := math.Mod(s.phase+pt.delay.Seconds(), period) / period
			// Travel right-to-left in LTR (left-to-right in RTL).
			travel := float32(1 - cycle)
			if rtl {
				travel = float32(cycle)
			}
			px = fillRect.X + travel*fillRect.W
			switch {
			case cycle < 0.08:
				env = float32(cycle / 0.08)
			case cycle > 0.92:
				env = float32((1 - cycle) / 0.08)
			default:
				env = 1
			}
		} else {
			phase := 2 * math.Pi * paintutil.CyclePhase(s.lastTick.Add(pt.delay), pt.duration)
			dx := float32(math.Sin(phase)) * 3.5
			dy := float32(math.Cos(phase*0.85)) * 2.2
			px = trackRect.X + pt.x*trackRect.W + dx
			py += dy
			env = 1
		}
		a := pt.opacity * env * particleAlpha
		if a <= 0.01 {
			continue
		}
		dotR := 1.65 * pt.scale
		if streamSpeed && ultrafastBlend > 0.05 {
			tailLen := (9 + 8*pt.scale) * ultrafastBlend
			tailH := dotR * 1.35
			tailRect := ui.Rect{X: px, Y: py - tailH/2, W: tailLen, H: tailH}
			tailAngle := float32(90)
			if rtl {
				tailRect.X = px - tailLen
				tailAngle = 270
			}
			p.FillGradient(tailRect, ui.LinearGradient{
				Angle: tailAngle,
				From:  ink.Alpha(0.72 * a * ultrafastBlend),
				To:    ui.Transparent,
			}, tailH/2)
		}
		haloR := dotR * 2.4
		halo := ui.Rect{X: px - haloR, Y: py - haloR, W: haloR * 2, H: haloR * 2}
		p.Fill(halo, ink.Alpha(0.24*a), haloR)
		dot := ui.Rect{X: px - dotR, Y: py - dotR, W: dotR * 2, H: dotR * 2}
		p.Fill(dot, ink.Alpha(0.88*a), dotR)
	}
}
