package skeleton

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const cycle = 1600 * time.Millisecond

type placeholderPaint struct {
	base, shine ui.Color
	animation   Animation
	rtl         bool
}

func appearance(c *ui.Context, style Style) placeholderPaint {
	t := c.Theme()
	paint := placeholderPaint{base: t.Text.Alpha(.08), shine: t.Text.Alpha(.035), animation: style.Animation, rtl: c.Direction() == ui.RightToLeft}
	if t.Dark {
		paint.shine = t.Text.Alpha(.14)
	}
	if style.ReduceMotion || c.Preferences().ReduceMotion {
		paint.animation = Static
	}
	return paint
}

func (paint placeholderPaint) fill(p *ui.Painter, r ui.Rect, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	radius = min(radius, min(r.W, r.H)/2)
	// A common clock keeps related shapes in phase without retained state,
	// goroutines or a view rebuild. Hidden/offscreen elements never paint.
	phase := float32(p.Now().UnixMilli()%cycle.Milliseconds()) / float32(cycle.Milliseconds())
	switch paint.animation {
	case Pulse:
		strength := float32((1 - math.Cos(float64(phase)*2*math.Pi)) / 2)
		p.Fill(r, paint.base.Mix(paint.shine, strength), radius)
		p.AnimationFrameRate(30)
	case Shimmer:
		center := phase*1.6 - .3
		angle := float32(90)
		if paint.rtl {
			angle = 270
		}
		p.FillGradient(r, ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{Color: paint.base, At: center - .3},
			{Color: paint.shine, At: center},
			{Color: paint.base, At: center + .3},
		}}, radius)
		p.AnimationFrameRate(30)
	default:
		p.Fill(r, paint.base, radius)
	}
}

func positive(value, fallback float32) float32 {
	if value > 0 && !math.IsInf(float64(value), 0) {
		return value
	}
	return fallback
}
