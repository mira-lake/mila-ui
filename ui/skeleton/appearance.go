package skeleton

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const cycle = 1600 * time.Millisecond

type placeholderPaint struct {
	c          *ui.Context
	tokens     ui.Reader[*theme.Tokens]
	reduced    ui.Reader[bool]
	pace       ui.Reader[motion.FramePace]
	animation  Animation
	canAnimate bool
	moving     bool
	rtl        bool
}

type placeholderFrame struct {
	color s.Color
	// Only shimmer has a gradient angle (90 or 270); zero is a solid fill.
	angle float32
	stops [3]ui.GradientStop
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(false)
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
}

func styleCanAnimate(style Style) bool {
	if style.ReduceMotion {
		return false
	}
	if style.AnimationFunc != nil {
		return true
	}
	return style.Animation == Pulse || style.Animation == Shimmer
}

func newPlaceholderPaint(box, canvas ui.Element, style Style, needDirection bool) *placeholderPaint {
	c := ui.Current()
	canAnimate := styleCanAnimate(style)
	st := &placeholderPaint{
		c:          c,
		tokens:     theme.TokensOf(),
		animation:  style.Animation,
		canAnimate: canAnimate,
	}
	if canAnimate {
		st.reduced = combineReduce(style.ReduceMotion, style.ReduceMotionFunc)
		st.pace = motion.PaceOf(motion.CadenceAmbient)
		timer := paintutil.NewRepaintTimer(canvas)
		// Draw can skip every line when the clip shows only a paragraph gap.
		// Commit the next frame only if a visible fill requested it.
		canvas.DrawOver(func(p *ui.Painter, _ ui.Rect) {
			if st.moving {
				timer.Request(p, motion.BoundedFrameDelay(st.pace.Peek().EffectiveFPS(p.Accelerated()), 0))
				st.moving = false
			} else {
				timer.Cancel()
			}
		})
	}

	trackDir := needDirection || (canAnimate && (style.AnimationFunc != nil || style.Animation == Shimmer))
	if trackDir {
		// Subscribe to window and subtree direction changes while querying box's
		// effective subtree direction so explicit Direction overrides stay honored.
		dirInit := false
		ui.Watch(func() ui.Direction {
			dir := c.Direction()
			if box.Valid() {
				box.Children(func() {
					dir = ui.Untrack(c.Direction)
				})
			}
			return dir
		}, func(next, _ ui.Direction) {
			st.rtl = next == ui.RightToLeft
			if dirInit && canvas.Valid() {
				canvas.Repaint()
			}
			dirInit = true
		})
	}

	stateInit := false
	ui.Effect(func() {
		_ = st.tokens.Get()
		_ = c.Theme()
		if canAnimate {
			_ = st.reduced.Get()
			_ = st.pace.Get()
			if style.AnimationFunc != nil {
				st.animation = style.AnimationFunc()
			}
		}
		if stateInit && canvas.Valid() {
			canvas.Repaint()
		}
		stateInit = true
	})

	return st
}

func (st *placeholderPaint) palette(p *ui.Painter) (base, shine s.Color) {
	tok := resolvePaintTokens(st.tokens.Peek(), p.Theme())
	// Placeholder ink must remain visible on every resting surface,
	// including OLED surfaces that all share the same black fill.
	base, shine = tok.Border.Hairline, tok.Border.Subtle
	switch {
	case tok.Mode == theme.AppearanceLight:
		base, shine = shine, base
	case tok.Traits.FlatRestingSurfaces:
		if !tok.HighContrast {
			base = tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
			shine = tok.Surface.Canvas.Mix(tok.Text.Primary, .195)
		}
	}
	return base, shine
}

func (st *placeholderPaint) frame(p *ui.Painter, r ui.Rect, disabled bool) placeholderFrame {
	base, shine := st.palette(p)
	frame := placeholderFrame{color: base}
	if !st.canAnimate {
		return frame
	}
	anim := st.animation
	if anim != Pulse && anim != Shimmer {
		return frame
	}
	if disabled || st.reduced.Peek() || p.ReduceMotion() || !paintutil.PaintActive(st.c, r, p.Visible()) {
		return frame
	}
	// Resolve the shared clock once for all visible lines in a Draw.
	phase := paintutil.CyclePhase(p.Now(), cycle)
	if anim == Pulse {
		strength := paintutil.CosineAtPhase(phase)
		frame.color = base.Mix(shine, strength)
	} else {
		center := float32(phase)*1.6 - .3
		frame.angle = 90
		if st.rtl {
			frame.angle = 270
		}
		frame.stops = [3]ui.GradientStop{
			{Color: base, At: center - .3},
			{Color: shine, At: center},
			{Color: base, At: center + .3},
		}
	}
	st.moving = true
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
	if value > 0 && !math.IsInf(float64(value), 0) && !math.IsNaN(float64(value)) {
		return value
	}
	return fallback
}
