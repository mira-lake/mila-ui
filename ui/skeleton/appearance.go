package skeleton

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const cycle = 1600 * time.Millisecond

type placeholderPaint struct {
	base, shine ui.Color
	animation   Animation
	rtl         bool
	watch       paintutil.DisabledWatch
	disabled    *bool
	pace        motion.FramePace
}

type placeholderFrame struct {
	color ui.Color
	// Only shimmer has a gradient angle (90 or 270); zero is a solid fill.
	angle float32
	stops [3]ui.GradientStop
}

func appearance(c *ui.Context, box ui.Element, style Style) placeholderPaint {
	tok := theme.TokensOf(c)
	// Placeholder ink must remain visible on every resting surface,
	// including OLED surfaces that all share the same black fill.
	base, shine := tok.Border.Hairline, tok.Border.Subtle
	switch {
	case tok.Mode == theme.AppearanceLight:
		base, shine = shine, base
	case tok.Traits.FlatRestingSurfaces:
		if !tok.HighContrast {
			base = tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
			shine = tok.Surface.Canvas.Mix(tok.Text.Primary, .195)
		}
	}
	paint := placeholderPaint{base: base, shine: shine, animation: style.Animation, rtl: c.Direction() == ui.RightToLeft}
	if !motion.Reduced(c, style.ReduceMotion) && (style.Animation == Pulse || style.Animation == Shimmer) {
		paint.watch = paintutil.BindDisabledWatch(c, box)
		paint.disabled = ui.Local(box, "skeleton-disabled", func() bool { return false })
		paint.pace = motion.PaceOf(c, motion.CadenceAmbient)
	}
	return paint
}

func (paint placeholderPaint) frame(c *ui.Context, p *ui.Painter, r ui.Rect) placeholderFrame {
	frame := placeholderFrame{color: paint.base}
	if paint.disabled == nil {
		return frame
	}
	if disabled, _ := paint.watch.Sample(c, paint.disabled); disabled || !paintutil.PaintActive(c, r, p.Visible()) {
		return frame
	}
	// A common clock keeps related shapes in phase without retained state,
	// goroutines or a view rebuild. Resolve it once for all lines in a Draw.
	phase := paintutil.CyclePhase(p.Now(), cycle)
	if paint.animation == Pulse {
		strength := paintutil.CosineAtPhase(phase)
		frame.color = paint.base.Mix(paint.shine, strength)
	} else {
		center := float32(phase)*1.6 - .3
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
	motion.RequestFrame(p, paint.pace)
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

func positive(value, fallback float32) float32 {
	if value > 0 && !math.IsInf(float64(value), 0) {
		return value
	}
	return fallback
}
