package working

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActivityVariant selects a decorative activity presentation. It does
// not select a provider, model or execution state.
type ActivityVariant uint8

const (
	// ActivityCodex alternates between a solid and hollow dot with a soft internal sheen.
	ActivityCodex ActivityVariant = iota
	// ActivityKimi cycles through a shaded lunar orbit.
	ActivityKimi
	// ActivityClaude expands and contracts a warm starburst.
	ActivityClaude
	// ActivityGemini cycles through a two-column, six-dot grid.
	ActivityGemini
	// ActivityRaster retains Mila's original five-line activity mark.
	ActivityRaster
	// ActivityOrb keeps a circular silhouette around flowing pearl-like folds.
	ActivityOrb
	// ActivityParticles is the sparse point-cloud alternative for compact bars.
	ActivityParticles
	// ActivityParticleRing retains the orbit as a separate circular presentation.
	ActivityParticleRing
)

// ActivityOptions supplies visual variant and optional live orb phase for
// Activity. Inactive, unfocused and reduced-motion instances retain a
// static marker.
type ActivityOptions struct {
	// Variant selects the decorative activity shape.
	Variant ActivityVariant
	// OrbPhase supplies the live phase for orb and particle variants. Nil
	// defaults to OrbWorking.
	OrbPhase func() WorkingOrbPhase
}

// Activity draws a 28-DIP-wide decorative mark: 28 DIP high for the orbs
// and 20 for the other variants. Provide an adjacent truthful status label.
// Enabled, visible markers request paint-only updates while animating.
func Activity[B ui.BoolValue](active B, o ActivityOptions) ui.Element {
	readActive, _, _ := readers.Bool(active)
	return mountActivity(readActive, o)
}

func mountActivity(readActive func() bool, o ActivityOptions) ui.Element {
	activeMemo := ui.NewMemo(readActive)
	phaseMemo := ui.NewMemo(func() int {
		if o.OrbPhase == nil {
			return int(OrbWorking)
		}
		return int(o.OrbPhase())
	})
	return activity(o.Variant, func() {
		_ = activeMemo.Get()
		_ = phaseMemo.Get()
	}, func() activitySample {
		return activitySample{active: activeMemo.Peek(), phase: WorkingOrbPhase(phaseMemo.Peek())}
	}, nil, nil)
}

func workingActiveInk(tok *theme.Tokens) s.Color {
	return tok.Status.Info.Mark.Mix(tok.Text.Primary, .65)
}

type activitySample struct {
	active   bool
	phase    WorkingOrbPhase
	thinking bool
}

func activity(variant ActivityVariant, track func(), sample func() activitySample, face *workingFaceTransition, clock *workingBarClock) ui.Element {
	h := float32(20)
	switch variant {
	case ActivityOrb, ActivityParticles, ActivityParticleRing:
		h = 28
	}
	root := ui.Box().Style(s.Width(28), s.Height(h), s.NoShrink(true)).AccessHidden(true)
	var dot workingDotMotion
	var orb workingOrbMotion
	var particles *particleOrbMotion
	if variant == ActivityParticles || variant == ActivityParticleRing {
		particles = new(particleOrbMotion)
	}
	pause := func() {
		orb.Afterglow, orb.Moving = workingAfterglow{}, false
		dot.fade = workingAfterglow{}
		if particles != nil {
			particles.pause()
		}
	}
	bindPaint(root, track, pause, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, allowed bool) paintRate {
		o := sample()
		if !allowed {
			pause()
		}
		active := o.active && allowed
		light, rim := workingSpecular(tok), tok.Border.Hairline
		switch variant {
		case ActivityParticles, ActivityParticleRing:
			figure := particleSphere
			if variant == ActivityParticleRing {
				figure = particleCircle
			}
			return particles.paint(p, r, tok, 28, o.phase, active, figure, allowed)
		case ActivityOrb:
			ink := tok.Text.Secondary
			shade := tok.Surface.Inset
			if !isDarkSurface(tok) {
				shade = tok.Surface.Inverse
			}
			drawWorkingOrb(p, r, ink, light, shade, rim, o.phase, active, &orb)
			return glowRate(orb.Moving, orb.Glow)
		case ActivityCodex:
			now := p.Now()
			if now.Sub(dot.last) > 250*time.Millisecond {
				dot.fade = workingAfterglow{}
			}
			dot.last = now
			ink := workingActiveInk(tok)
			if clock != nil {
				period := workingRipplePeriod
				if o.thinking {
					period = thinkingRipplePeriod
				}
				dot.phase = clock.step(now, period, active, allowed)
				ink = face.displayed.dot
			} else if active {
				dot.phase = paintutil.CyclePhase(now, 2*time.Second)
			}
			glow := dot.fade.Step(now, active, allowed)
			drawWorkingDotFrame(p, r, ink, light, rim, workingcore.WorkingDotBreath(dot.phase)*glow)
			if rate := glowRate(active, glow); rate != quiet {
				return rate
			}
			if face != nil && face.from != face.target {
				return interactive
			}
		default:
			colors := [...]s.Color{tok.Accent.Purple.Mark, tok.Accent.Blue.Mark, tok.Accent.Teal.Mark, tok.Accent.Green.Mark, tok.Accent.Amber.Mark, tok.Accent.Rose.Mark}
			drawWorkingActivity(p, r, variant, isDarkSurface(tok), tok.Accent.Brand.Mark, colors, active, o.thinking || o.phase == OrbThinking)
			if active {
				switch variant {
				case ActivityKimi:
					return moonRate
				case ActivityClaude:
					return starRate
				}
				return ambient
			}
		}
		return quiet
	})
	return root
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

func drawWorkingActivity(p *ui.Painter, r ui.Rect, variant ActivityVariant, dark bool, brand s.Color, colors [6]s.Color, active, thinking bool) {
	mark := ui.Rect{X: r.X + (r.W-20)/2, Y: r.Y + (r.H-20)/2, W: 20, H: 20}
	now := p.Now()
	switch variant {
	case ActivityKimi:
		drawWorkingMoon(p, mark, dark, active)
	case ActivityClaude:
		frame := 5
		if active {
			frame = int(paintutil.CyclePhase(now, 2*time.Second) * 10)
		}
		p.Icon(workingStarGlyphs()[frame], mark, brand)
	case ActivityGemini:
		frames := [10]uint8{0x0b, 0x19, 0x39, 0x38, 0x3c, 0x34, 0x26, 0x27, 0x07, 0x0f}
		frame := 0
		ink := colors[1]
		if active {
			frame = int(paintutil.CyclePhase(now, 800*time.Millisecond) * 10)
			phase := paintutil.CyclePhase(now, 4*time.Second) * 6
			index := int(phase)
			ink = colors[index].Mix(colors[(index+1)%6], float32(phase-float64(index)))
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
			period := 4800 * time.Millisecond
			if thinking {
				period = period * 7 / 5
			}
			cycle = paintutil.CyclePhase(now, period)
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
func drawWorkingDotFrame(p *ui.Painter, r ui.Rect, ink, light, rim s.Color, t float32) {
	dot := ui.Rect{X: r.X + (r.W-8)/2, Y: r.Y + (r.H-8)/2, W: 8, H: 8}
	core := .76 - .66*t
	stops := [...]ui.GradientStop{{Color: ink.Alpha(core), At: 0}, {Color: ink.Alpha(core), At: .76}, {Color: rim.Mix(ink, .65), At: 1}}
	p.FillRadialGradient(dot, ui.RadialGradient{Center: ui.Point{X: .5, Y: .5}, Radius: 4, Stops: stops[:]}, 4)
	p.Border(dot, rim, .65, 4)
	sheen := [...]ui.GradientStop{{Color: light.Alpha(.24 + .12*t), At: 0}, {Color: s.Transparent, At: 1}}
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

func isDarkSurface(tok *theme.Tokens) bool {
	return theme.RelativeLuminance(tok.Surface.Canvas) < 0.5
}

// The specular light uses the light face of each appearance's surface pair.
func workingSpecular(tok *theme.Tokens) s.Color {
	if isDarkSurface(tok) {
		return tok.Surface.Inverse
	}
	return tok.Surface.Overlay
}
