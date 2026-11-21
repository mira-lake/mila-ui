package skeleton

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const cycle = 1600 * time.Millisecond

type placeholderPaint struct {
	base, shine ui.Color
	animation   Animation
	rtl         bool
}

type placeholderFrame struct {
	color ui.Color
	// Only shimmer has a gradient angle (90 or 270); zero is a solid fill.
	angle float32
	stops [3]ui.GradientStop
}

func appearance(c *ui.Context, style Style) placeholderPaint {
	tok := theme.TokensFor(c.Theme())
	// Placeholder ink must remain visible on every resting surface,
	// including OLED surfaces that all share the same black fill.
	base, shine := tok.Border.Hairline, tok.Border.Subtle
	if tok.Mode == theme.AppearanceLight {
		base, shine = shine, base
	}
	paint := placeholderPaint{base: base, shine: shine, animation: style.Animation, rtl: c.Direction() == ui.RightToLeft}
	if style.ReduceMotion || c.Preferences().ReduceMotion {
		paint.animation = Static
	}
	return paint
}

func (paint placeholderPaint) frame(p *ui.Painter) placeholderFrame {
	frame := placeholderFrame{color: paint.base}
	if paint.animation != Pulse && paint.animation != Shimmer {
		return frame
	}
	// A common clock keeps related shapes in phase without retained state,
	// goroutines or a view rebuild. Resolve it once for all lines in a Draw.
	phase := float32(p.Now().UnixMilli()%cycle.Milliseconds()) / float32(cycle.Milliseconds())
	if paint.animation == Pulse {
		strength := float32((1 - math.Cos(float64(phase)*2*math.Pi)) / 2)
		frame.color = paint.base.Mix(paint.shine, strength)
	} else {
		center := phase*1.6 - .3
		frame.angle = 90
		if paint.rtl {
			frame.angle = 270
		}
		frame.stops = [3]ui.GradientStop{
			{Color: paint.base, At: center - .3},
			{Color: paint.shine, At: center},
			{Color: paint.base, At: center + .3},
		}
	}
	p.AnimationFrameRate(30)
	return frame
}

func (frame placeholderFrame) fill(p *ui.Painter, r ui.Rect, radius float32) {
	radius = min(radius, min(r.W, r.H)/2)
	if frame.angle != 0 {
		p.FillGradient(r, ui.LinearGradient{Angle: frame.angle, Stops: frame.stops[:]}, radius)
	} else {
		p.Fill(r, frame.color, radius)
	}
}

// MyGo can call Draw just outside the clip to allow for visual overflow.
// Placeholder fills stay inside their boxes, so only visible fills move.
func overlaps(r, clip ui.Rect) bool {
	return r.W > 0 && r.H > 0 && clip.W > 0 && clip.H > 0 &&
		r.X < clip.X+clip.W && clip.X < r.X+r.W &&
		r.Y < clip.Y+clip.H && clip.Y < r.Y+r.H
}

func positive(value, fallback float32) float32 {
	if value > 0 && !math.IsInf(float64(value), 0) {
		return value
	}
	return fallback
}
