package working

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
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

// WorkingActivityOptions supplies animation permission, phase and visual choice.
// Inactive, unfocused and reduced-animation instances retain a static marker.
type WorkingActivityOptions struct {
	Variant      WorkingActivityVariant
	Active       bool
	ReduceMotion bool
	// OrbPhase affects the orb and particle variants; Active independently gates animation.
	OrbPhase WorkingOrbPhase
}

// WorkingActivity draws a 28-DIP-wide decorative mark: 28 DIP high for the orbs
// and 20 for the other variants. Provide an adjacent truthful status label.
// Enabled, visible markers request paint-only updates while animating.
func WorkingActivity(c *ui.Context, o WorkingActivityOptions) ui.Element {
	tok := theme.TokensOf(c)
	return workingActivityInBar(c, o, workingActiveInk(tok), nil, workingWavePeriod, tok)
}

func workingActiveInk(tok theme.Tokens) ui.Color {
	return tok.Status.Info.Mark.Mix(tok.Text.Primary, .65)
}

func workingActivityInBar(c *ui.Context, o WorkingActivityOptions, codexInk ui.Color, clock *workingBarClock, period time.Duration, tok theme.Tokens) ui.Element {
	if o.Variant == WorkingParticles || o.Variant == WorkingParticleRing {
		opts := ParticleOrbOptions{Size: 28, Phase: o.OrbPhase, Active: o.Active, ReduceMotion: o.ReduceMotion}
		if o.Variant == WorkingParticleRing {
			return ParticleRing(c, opts)
		}
		return ParticleOrb(c, opts)
	}
	pace := motion.PaceOf(c, motion.CadenceAmbient)
	if o.Variant == WorkingKimi {
		pace = workingMoonPace(c)
	}
	allowed := workingWindowMotion(c, o.ReduceMotion)
	light, rim := workingSpecular(tok), tok.Border.Hairline
	root := ui.Box(c).Size(28, 20).Shrink(0).AccessHidden(true)
	if o.Variant == WorkingOrb {
		root.Height(28)
		animation := ui.Local(root, "orb-motion", func() workingOrbMotion { return workingOrbMotion{} })
		ink := tok.Text.Primary.Mix(tok.Surface.Base, .24)
		shade := tok.Surface.Inset
		if tok.Mode == theme.AppearanceLight {
			shade = tok.Surface.Inverse
		}
		return root.Draw(func(p *ui.Painter, r ui.Rect) {
			if !workingPaintVisible(c, p, r) {
				animation.Afterglow, animation.Moving = workingAfterglow{}, false
				return
			}
			animate := allowed && workingPaintEnabled(root)
			if !animate {
				animation.Afterglow, animation.Moving = workingAfterglow{}, false
			}
			drawWorkingOrb(p, pace, r, ink, light, shade, rim, o.OrbPhase, o.Active && animate, animation)
		})
	}
	if o.Variant == WorkingCodex {
		animation := ui.Local(root, "dot-motion", func() workingDotMotion { return workingDotMotion{} })
		return root.Draw(func(p *ui.Painter, r ui.Rect) {
			if !workingPaintVisible(c, p, r) {
				animation.fade = workingAfterglow{}
				return
			}
			now := p.Now()
			if now.Sub(animation.last) > 250*time.Millisecond {
				animation.fade = workingAfterglow{}
			}
			animation.last = now
			animate := allowed && workingPaintEnabled(root)
			active := o.Active && animate
			if clock != nil {
				animation.phase = clock.step(now, period, active, animate)
			} else if active {
				animation.phase = paintutil.CyclePhase(now, 2*time.Second)
			}
			glow := animation.fade.Step(now, active, animate)
			if active || glow > 0 {
				motion.RequestFrame(p, pace)
			}
			drawWorkingDotFrame(p, r, codexInk, light, rim, workingcore.WorkingDotBreath(animation.phase)*glow)
		})
	}
	dark, brand := tok.Mode != theme.AppearanceLight, tok.Accent.Brand.Mark
	colors := [...]ui.Color{tok.Accent.Purple.Mark, tok.Accent.Blue.Mark, tok.Accent.Teal.Mark, tok.Accent.Green.Mark, tok.Accent.Amber.Mark, tok.Accent.Rose.Mark}
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		if workingPaintVisible(c, p, r) {
			drawWorkingActivity(p, pace, r, o.Variant, dark, brand, colors, o.Active && allowed && workingPaintEnabled(root))
		}
	})
}

type workingDotMotion struct {
	last  time.Time
	phase float64
	fade  workingAfterglow
}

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

func drawWorkingActivity(p *ui.Painter, pace motion.FramePace, r ui.Rect, variant WorkingActivityVariant, dark bool, brand ui.Color, colors [6]ui.Color, active bool) {
	mark := ui.Rect{X: r.X + (r.W-20)/2, Y: r.Y + (r.H-20)/2, W: 20, H: 20}
	now := p.Now()
	switch variant {
	case WorkingKimi:
		drawWorkingMoon(p, pace, mark, dark, active)
	case WorkingClaude:
		frame := 5
		if active {
			frame = int(paintutil.CyclePhase(now, 2*time.Second) * 10)
			if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 && fps < 5 {
				if delay := float64(time.Second) / float64(fps); delay < 1<<63 {
					p.After(time.Duration(delay))
				}
			} else {
				p.After(200 * time.Millisecond)
			}
		}
		p.Icon(workingStarGlyphs()[frame], mark, brand)
	case WorkingGemini:
		frames := [10]uint8{0x0b, 0x19, 0x39, 0x38, 0x3c, 0x34, 0x26, 0x27, 0x07, 0x0f}
		frame := 0
		ink := colors[1]
		if active {
			frame = int(paintutil.CyclePhase(now, 800*time.Millisecond) * 10)
			phase := paintutil.CyclePhase(now, 4*time.Second) * 6
			index := int(phase)
			ink = colors[index].Mix(colors[(index+1)%6], float32(phase-float64(index)))
			motion.RequestFrame(p, pace)
		}
		// All 10 frames use the 6-dot (2x3) Braille spinner grid (bits 0..5):
		// width = 5 + 2.5 = 7.5 DIP, height = 2*4 + 2.5 = 10.5 DIP.
		originX := r.X + (r.W-7.5)/2
		originY := r.Y + (r.H-10.5)/2
		for dot := range 6 {
			if frames[frame]&(1<<dot) == 0 {
				continue
			}
			x, y := 0, dot
			if dot >= 3 {
				x, y = 1, dot-3
			}
			p.Fill(ui.Rect{X: originX + float32(x)*5, Y: originY + float32(y)*4, W: 2.5, H: 2.5}, ink, 1.25)
		}
	default:
		var cycle float64
		if active {
			cycle = paintutil.CyclePhase(now, 4800*time.Millisecond)
			motion.RequestFrame(p, pace)
		}
		for i, height := range [5]float32{8, 14, 10, 14, 8} {
			alpha, scale := float32(.65), float32(1)
			if active {
				phase := math.Mod(cycle-float64(i)*.19/4.8+1, 1)
				alpha, scale = workingRasterFrame(phase)
			}
			h := height * scale
			p.Fill(ui.Rect{X: r.X + (r.W-22)/2 + float32(i)*5, Y: r.Y + (r.H-h)/2, W: 2, H: h}, brand.Alpha(alpha), 1)
		}
	}
}

// The dot's silhouette never changes. Only its interior fill and the position
// of a clipped highlight vary, following the painter's shared two-second clock.
func drawWorkingDotFrame(p *ui.Painter, r ui.Rect, ink, light, rim ui.Color, t float32) {
	dot := ui.Rect{X: r.X + (r.W-8)/2, Y: r.Y + (r.H-8)/2, W: 8, H: 8}
	core := .76 - .66*t
	stops := [...]ui.GradientStop{{Color: ink.Alpha(core), At: 0}, {Color: ink.Alpha(core), At: .76}, {Color: rim.Mix(ink, .65), At: 1}}
	p.FillRadialGradient(dot, ui.RadialGradient{Center: ui.Point{X: .5, Y: .5}, Radius: 4, Stops: stops[:]}, 4)
	p.Stroke(dot, rim, 4, .65)
	sheen := [...]ui.GradientStop{{Color: light.Alpha(.24 + .12*t), At: 0}, {Color: ui.Transparent, At: 1}}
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

// The specular light uses the light face of each appearance's surface pair.
func workingSpecular(tok theme.Tokens) ui.Color {
	switch tok.Mode {
	case theme.AppearanceDark:
		return tok.Surface.Inverse
	case theme.AppearanceBlack:
		return tok.Text.OnInverse
	default:
		return tok.Surface.Overlay
	}
}
