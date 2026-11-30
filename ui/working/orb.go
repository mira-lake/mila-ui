package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"sync"
)

// WorkingOrbPhase selects a decorative material and rhythm. The caller supplies
// the adjacent status label and separately permits animation with Active. The zero value is OrbWorking.
type WorkingOrbPhase = workingcore.WorkingOrbPhase

const (
	OrbWorking  = workingcore.OrbWorking
	OrbThinking = workingcore.OrbThinking
	OrbResting  = workingcore.OrbResting
	OrbPaused   = workingcore.OrbPaused
)

type workingOrbMotion = workingcore.WorkingOrbMotion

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
	strength := float32(motion.Profile.Aura)
	auraStops := [...]ui.GradientStop{
		{Color: ink.Alpha(.85 * strength), At: .65},
		{Color: ink.Alpha(.42 * strength), At: .82},
		{Color: ui.Transparent, At: 1},
	}
	p.FillRadialGradient(aura, ui.RadialGradient{Radius: 14, Stops: auraStops[:]}, 14)
	weight := float32(motion.Profile.Rings)
	if weight == 0 {
		return
	}
	p.Transform(ui.Translation(cx, cy), 0, 0, func() {
		for i, ring := range workingOrbRings() {
			ringStops := [...]ui.GradientStop{
				{Color: ink.Alpha(.09 * weight), At: 0},
				{Color: ink.Alpha(.34 * weight), At: .25},
				{Color: ink.Alpha(.12 * weight), At: .5},
				{Color: ink.Alpha(.24 * weight), At: .75},
				{Color: ink.Alpha(.09 * weight), At: 1},
			}
			p.FillPathConicGradient(ring, ui.ConicGradient{Angle: float32(math.Mod(motion.Angle*.62, 360)) + float32(i)*180,
				Stops: ringStops[:]})
		}
	})
}

func drawWorkingOrb(p *ui.Painter, pace motion.FramePace, r ui.Rect, ink, pearl ui.Color, tok theme.Tokens, phase WorkingOrbPhase, active bool, animation *workingOrbMotion) {
	animation.Step(p.Now(), phase, active)
	if animation.Moving || animation.Glow > 0 {
		motion.RequestFrame(p, pace)
	}
	const size float32 = 20
	scale := size / 12
	ball := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
	cx, cy := ball.X+size/2, ball.Y+size/2
	drawWorkingOrbHalo(p, cx, cy, ink, animation)
	shade := tok.Surface.Inset
	if tok.Mode == theme.AppearanceLight {
		shade = tok.Surface.Inverse
	}
	shade = shade.Mix(ink, .18)
	luster := float32(animation.Profile.Luster)
	// Small markers need broad dark and light surfaces: a bright base and
	// reflection together would flatten the moving folds into one pale pixel mass.
	base := ink.Mix(shade, .44).Mix(pearl, .06+.04*luster)
	baseStops := [...]ui.GradientStop{{Color: base.Mix(pearl, .24*luster), At: 0}, {Color: base, At: .45}, {Color: shade, At: 1}}
	p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .32, Y: .26}, Radius: 11 * scale,
		Stops: baseStops[:]}, size/2)
	p.Clip(ball, size/2, func() {
		shadeStops := [...]ui.GradientStop{{Color: shade.Alpha(.6 * luster), At: 0}, {Color: ui.Transparent, At: 1}}
		p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .56, Y: .61}, Radius: 4.8 * scale,
			Stops: shadeStops[:]}, size/2)
		spread := float32(animation.Profile.Spread)
		angle := float32(math.Mod(animation.Angle, 360))
		folds := workingOrbFolds()
		for i, fold := range folds {
			rotation := angle
			if i == 1 {
				rotation = float32(math.Mod(-animation.Angle*.71+36, 360))
			}
			t := ui.Scaling(scale*spread, scale*(.85+.15*spread)).Then(ui.Rotation(rotation)).Then(ui.Translation(cx, cy))
			p.Transform(t, 0, 0, func() {
				foldStops := [...]ui.GradientStop{
					{Color: pearl.Alpha(.12 * luster), At: 0},
					{Color: pearl.Alpha(.95 * luster), At: .34},
					{Color: base.Mix(pearl, .45).Alpha(.8 * luster), At: .52},
					{Color: shade.Alpha(.25 + .4*luster), At: .76},
					{Color: pearl.Alpha(.16 * luster), At: 1},
				}
				p.FillPathGradient(fold, ui.LinearGradient{Angle: 138, Stops: foldStops[:]})
			})
		}
		// The light source stays put as the folds turn under its soft reflection.
		reflectionStops := [...]ui.GradientStop{{Color: pearl.Alpha(.24 * luster), At: 0}, {Color: pearl.Alpha(.06 * luster), At: .42}, {Color: ui.Transparent, At: 1}}
		p.FillRadialGradient(ball, ui.RadialGradient{Center: ui.Point{X: .29, Y: .22}, Radius: 5.3 * scale,
			Stops: reflectionStops[:]}, size/2)
	})
	p.Stroke(ball, tok.Border.Hairline, size/2, .65)
}
