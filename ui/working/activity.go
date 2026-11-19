package working

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
	"sync"
	"time"
)

// WorkingActivityVariant selects a decorative activity presentation. It does
// not select a provider, model or execution state.
type WorkingActivityVariant uint8

const (
	// WorkingCodex alternates between a solid and hollow dot with a soft internal sheen.
	WorkingCodex WorkingActivityVariant = iota
	WorkingKimi
	WorkingClaude
	WorkingGemini
	// WorkingRaster retains Mila's original five-line activity mark.
	WorkingRaster
	// WorkingOrb keeps a circular silhouette around flowing pearl-like folds.
	WorkingOrb
	// WorkingParticles is the sparse point-cloud alternative for compact bars.
	WorkingParticles
	// WorkingParticleRing retains the orbit as a separate circular presentation.
	WorkingParticleRing
)

// WorkingActivityOptions supplies motion permission, phase and visual choice.
// Inactive, unfocused and reduced-motion instances retain a static marker.
type WorkingActivityOptions struct {
	Variant      WorkingActivityVariant
	Active       bool
	ReduceMotion bool
	// OrbPhase affects the orb and particle variants; Active independently gates motion.
	OrbPhase WorkingOrbPhase
}

// WorkingActivity draws a 28-DIP-wide decorative mark: 28 DIP high for the orbs
// and 20 for the other variants. Provide an adjacent truthful status label.
// Animation runs only during visible painting;
// no timer, view rebuild, task execution or progress measurement is started.
func WorkingActivity(c *ui.Context, o WorkingActivityOptions) ui.Element {
	animate := c.WindowActive() && !o.ReduceMotion && !c.Preferences().ReduceMotion
	active := o.Active && animate
	if o.Variant == WorkingParticles || o.Variant == WorkingParticleRing {
		opts := ParticleOrbOptions{Size: 28, Phase: o.OrbPhase, Active: active, ReduceMotion: o.ReduceMotion}
		if o.Variant == WorkingParticleRing {
			return ParticleRing(c, opts)
		}
		return ParticleOrb(c, opts)
	}
	color := theme.Colors(c.Theme().Dark).Brand
	if o.Variant == WorkingCodex {
		color = c.Theme().Accent.Mix(c.Theme().Text, .65)
	}
	root := ui.Box(c).Size(28, 20).Shrink(0).AccessHidden(true)
	if o.Variant == WorkingOrb {
		root.Height(28)
		motion := ui.Local(root, "orb-motion", func() workingOrbMotion { return workingOrbMotion{} })
		ink := c.Theme().Text.Mix(c.Theme().Surface, .24)
		return root.Draw(func(p *ui.Painter, r ui.Rect) {
			if !workingPaintVisible(p, r) {
				motion.Afterglow, motion.Moving = workingAfterglow{}, false
				return
			}
			if !animate {
				motion.Afterglow, motion.Moving = workingAfterglow{}, false
			}
			drawWorkingOrb(p, r, ink, o.OrbPhase, active, motion)
		})
	}
	if o.Variant == WorkingCodex {
		motion := ui.Local(root, "dot-motion", func() workingDotMotion { return workingDotMotion{} })
		return root.Draw(func(p *ui.Painter, r ui.Rect) {
			if !workingPaintVisible(p, r) {
				motion.fade = workingAfterglow{}
				return
			}
			if p.Now().Sub(motion.last) > 250*time.Millisecond {
				motion.fade = workingAfterglow{}
			}
			motion.last = p.Now()
			if active {
				motion.phase = workingPhase(p.Now(), 2*time.Second)
				p.AnimationFrameRate(30)
			}
			glow := motion.fade.Step(p.Now(), active, animate)
			if !active && glow > 0 {
				p.AnimationFrameRate(30)
			}
			drawWorkingDotFrame(p, r, color, workingcore.WorkingDotBreath(motion.phase)*glow)
		})
	}
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		if workingPaintVisible(p, r) {
			drawWorkingActivity(p, r, o.Variant, color, active)
		}
	})
}

type workingDotMotion struct {
	last  time.Time
	phase float64
	fade  workingAfterglow
}

var workingMoonGlyphs = sync.OnceValue(func() [8]*ui.SVG {
	paths := [8]string{"", "M10 2A8 8 0 0 1 10 18A5 8 0 0 0 10 2", "M10 2A8 8 0 0 1 10 18Z", "M10 2A8 8 0 0 1 10 18A5 8 0 0 1 10 2", "M10 2A8 8 0 1 1 10 18A8 8 0 0 1 10 2", "M10 2A8 8 0 0 0 10 18A5 8 0 0 0 10 2", "M10 2A8 8 0 0 0 10 18Z", "M10 2A8 8 0 0 0 10 18A5 8 0 0 1 10 2"}
	var glyphs [8]*ui.SVG
	for i, path := range paths {
		glyphs[i] = ui.MustParseSVG([]byte(`<svg viewBox="0 0 20 20"><path d="` + path + `" fill="currentColor"/></svg>`))
	}
	return glyphs
})

// Vector frames keep the warm starburst optically centered independently of
// platform font fallback. They are activity shapes, not provider logos.
var workingStarGlyphs = sync.OnceValue(func() [10]*ui.SVG {
	var glyphs [10]*ui.SVG
	for frame, rays := range [10]int{0, 4, 6, 6, 8, 10, 8, 6, 6, 4} {
		body := `<circle cx="10" cy="10" r="1.4" fill="currentColor"/>`
		if rays != 0 {
			var points strings.Builder
			outer := 6.0 + float64(min(frame, 10-frame))*.32
			for i := range rays * 2 {
				angle := float64(i)*math.Pi/float64(rays) - math.Pi/2
				radius := outer
				if i%2 == 1 {
					radius = 2.4
				}
				fmt.Fprintf(&points, "%.3f,%.3f ", 10+radius*math.Cos(angle), 10+radius*math.Sin(angle))
			}
			body = `<polygon points="` + points.String() + `" fill="currentColor"/>`
		}
		glyphs[frame] = ui.MustParseSVG([]byte(`<svg viewBox="0 0 20 20">` + body + `</svg>`))
	}
	return glyphs
})

func workingPhase(now time.Time, period time.Duration) float64 {
	return float64(now.UnixNano()%int64(period)) / float64(period)
}

func drawWorkingActivity(p *ui.Painter, r ui.Rect, variant WorkingActivityVariant, color ui.Color, active bool) {
	mark := ui.Rect{X: r.X + (r.W-20)/2, Y: r.Y + (r.H-20)/2, W: 20, H: 20}
	now := p.Now()
	switch variant {
	case WorkingCodex:
		drawWorkingDot(p, r, color, active)
	case WorkingKimi:
		frame := 4
		if active {
			frame = int(workingPhase(now, 960*time.Millisecond) * 8)
			p.After(120 * time.Millisecond)
		}
		// Painter.Icon uses one ink color. Paint the lunar disk separately so
		// the dark base never becomes an opaque tinted mask over every phase.
		disk := ui.Rect{X: mark.X + 2, Y: mark.Y + 2, W: 16, H: 16}
		p.Fill(disk, ui.Hex("#353947"), 8)
		p.Icon(workingMoonGlyphs()[frame], mark, ui.Hex("#e6dfc5"))
		p.Stroke(disk, ui.Hex("#9c9eaa"), 8, .6)
	case WorkingClaude:
		frame := 5
		if active {
			frame = int(workingPhase(now, 2*time.Second) * 10)
			p.After(200 * time.Millisecond)
		}
		p.Icon(workingStarGlyphs()[frame], mark, ui.Hex("#d77757"))
	case WorkingGemini:
		frames := [10]uint8{0x0b, 0x19, 0x39, 0x38, 0x3c, 0x34, 0x26, 0x27, 0x07, 0x0f}
		frame := 0
		ink := ui.Hex("#87afff")
		if active {
			frame = int(workingPhase(now, 800*time.Millisecond) * 10)
			colors := [6]ui.Color{ui.Hex("#b98aee"), ui.Hex("#6597ee"), ui.Hex("#58bbbf"), ui.Hex("#76b981"), ui.Hex("#c7a344"), ui.Hex("#e580aa")}
			phase := workingPhase(now, 4*time.Second) * 6
			index := int(phase)
			ink = colors[index].Mix(colors[(index+1)%6], float32(phase-float64(index)))
			p.AnimationFrameRate(30)
		}
		for dot := range 8 {
			if frames[frame]&(1<<dot) == 0 {
				continue
			}
			x, y := 0, dot
			if dot >= 3 && dot <= 5 {
				x, y = 1, dot-3
			} else if dot == 6 {
				x, y = 0, 3
			} else if dot == 7 {
				x, y = 1, 3
			}
			p.Fill(ui.Rect{X: mark.X + 6 + float32(x)*5, Y: mark.Y + 3 + float32(y)*4, W: 2.5, H: 2.5}, ink, 1.25)
		}
	default:
		for i, height := range [5]float32{8, 14, 10, 14, 8} {
			alpha, scale := float32(.65), float32(1)
			if active {
				phase := math.Mod(workingPhase(now, 4800*time.Millisecond)-float64(i)*.19/4.8+1, 1)
				alpha, scale = workingRasterFrame(phase)
			}
			h := height * scale
			p.Fill(ui.Rect{X: r.X + (r.W-24)/2 + float32(i)*5, Y: r.Y + (r.H-h)/2, W: 2, H: h}, color.Alpha(alpha), 1)
		}
		if active {
			p.AnimationFrameRate(30)
		}
	}
}

// The dot's silhouette never changes. Only its interior fill and the position
// of a clipped highlight vary, following the painter's shared two-second clock.
func drawWorkingDot(p *ui.Painter, r ui.Rect, ink ui.Color, active bool) {
	t := float32(0)
	if active {
		t = workingcore.WorkingDotBreath(workingPhase(p.Now(), 2*time.Second))
		p.AnimationFrameRate(30)
	}
	drawWorkingDotFrame(p, r, ink, t)
}

func drawWorkingDotFrame(p *ui.Painter, r ui.Rect, ink ui.Color, t float32) {
	dot := ui.Rect{X: r.X + (r.W-8)/2, Y: r.Y + (r.H-8)/2, W: 8, H: 8}
	core := .76 - .66*t
	stops := [...]ui.GradientStop{{Color: ink.Alpha(core), At: 0}, {Color: ink.Alpha(core), At: .76}, {Color: ink.Alpha(.7), At: 1}}
	p.FillRadialGradient(dot, ui.RadialGradient{Center: ui.Point{X: .5, Y: .5}, Radius: 4, Stops: stops[:]}, 4)
	p.Stroke(dot, ink.Alpha(.52), 4, .65)
	light := ink.Mix(ui.RGB(255, 255, 255), .45)
	sheen := [...]ui.GradientStop{{Color: light.Alpha(.24), At: 0}, {Color: light.Alpha(0), At: 1}}
	position := .28 + .44*t
	p.FillRadialGradient(dot, ui.RadialGradient{Center: ui.Point{X: position, Y: position}, Radius: 3.3, Stops: sheen[:]}, 4)
}

func workingRasterFrame(phase float64) (float32, float32) {
	frames := [...]struct{ at, opacity, scale float64 }{{0, .4, 1}, {.28, 1, 1.12}, {.36, 1, 1.12}, {.65, .4, 1}, {.78, .5, .72}, {1, .4, 1}}
	for i := 1; i < len(frames); i++ {
		left, right := frames[i-1], frames[i]
		if phase <= right.at {
			t := (phase - left.at) / (right.at - left.at)
			t = t * t * (3 - 2*t)
			return float32(left.opacity + (right.opacity-left.opacity)*t), float32(left.scale + (right.scale-left.scale)*t)
		}
	}
	return .4, 1
}
