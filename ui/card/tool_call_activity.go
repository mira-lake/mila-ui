package card

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type toolCallMotion struct {
	watch    paintutil.DisabledWatch
	disabled *bool
}

type toolCallAvailability struct {
	watching, disabled bool
}

func watchToolCallMotion(c *ui.Context, owner ui.Element, reduced bool) toolCallMotion {
	state := ui.Local(owner, "tool-call-availability", func() toolCallAvailability { return toolCallAvailability{} })
	if motion.Reduced(c, reduced) || c.WindowHidden() || !c.WindowActive() || !owner.InView() {
		state.watching = false
		return toolCallMotion{}
	}
	// The tree may have changed while painting was paused. Once drawing
	// resumes, the completed tree accounts for modifiers applied after build.
	if !state.watching {
		state.disabled = owner.IsDisabled()
		state.watching = true
	}
	return toolCallMotion{
		watch:    paintutil.BindDisabledWatch(c, owner),
		disabled: &state.disabled,
	}
}

// observe samples the completed tree on an existing private surface when
// visible. A standalone or clipped heading can still have a visible card
// edge; cover the owner there without taking either of its paint callbacks.
func (m toolCallMotion) observe(c *ui.Context, owner, surface ui.Element) {
	if m.disabled == nil {
		return
	}
	if !surface.InView() {
		owner.Children(func() {
			surface = ui.Box(c.Key("motion-watch")).Absolute().Top(0).Bottom(0).Start(0).End(0).PassThrough().AccessHidden(true)
		})
	}
	surface.Draw(func(_ *ui.Painter, _ ui.Rect) { m.watch.Sample(c, m.disabled) })
}

func watchStandaloneHeader(c *ui.Context, owner ui.Element, reduced bool) toolCallMotion {
	m := watchToolCallMotion(c, owner, reduced)
	m.observe(c, owner, ui.Element{})
	return m
}

func (m toolCallMotion) paused() bool { return m.disabled == nil || *m.disabled }

func (m toolCallMotion) paintActive(c *ui.Context, r, clip ui.Rect) bool {
	if m.disabled == nil || !paintutil.PaintActive(c, r, clip) {
		return false
	}
	disabled, _ := m.watch.Sample(c, m.disabled)
	return !disabled
}

// toolCallActivity paints only the running outline. The fill stays transparent
// so the reader's attention can return to the adjacent conversation.
func toolCallActivity(c *ui.Context, root ui.Element, tok theme.Tokens, expandedHeader bool, animation toolCallMotion) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	if animation.paused() {
		return
	}
	ink := tok.Status.Info.Mark
	tip := ink
	if tok.Mode != theme.AppearanceLight {
		tip = tok.Status.Info.Text
	}
	path := ui.Local(root, "running-outline", func() ui.Path { return ui.Path{} })
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 2 || r.H <= 2 || !animation.paintActive(c, r, p.Visible()) {
			return
		}
		now := p.Now()
		const breath = 4 * time.Second
		wave := paintutil.CosinePulse(now, breath)
		x, y := r.X+.5, r.Y+.5
		right, bottom := r.X+r.W-.5, r.Y+r.H-.5
		box := ui.Rect{X: x, Y: y, W: right - x, H: bottom - y}
		rad := min(float32(6.5), box.W/2, box.H/2)

		path.Reset().MoveTo(x+rad, y).LineTo(right-rad, y).QuadTo(right, y, right, y+rad)
		var perimeter float32
		if expandedHeader {
			path.LineTo(right, bottom).LineTo(x, bottom).LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
			perimeter = 2*(box.W+box.H) - (4-math.Pi)*rad
		} else {
			path.LineTo(right, bottom-rad).QuadTo(right, bottom, right-rad, bottom).
				LineTo(x+rad, bottom).QuadTo(x, bottom, x, bottom-rad).
				LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
			perimeter = 2*(box.W+box.H) - (8-2*math.Pi)*rad
		}
		p.StrokePath(path, 1, ink.Alpha(.07+.11*wave))

		const orbit = 5200 * time.Millisecond
		head := float32(paintutil.CyclePhase(now, orbit))
		tail := min(float32(112)/perimeter, .22)
		// Disjoint tapered segments build a fluid luminous comet along the 1px
		// border without stacking alpha at the head or touching the interior.
		const steps = 10
		const overlap = float32(.002)
		for i := range steps {
			frac := float32(i+1) / steps
			segStart := head - tail*(1-float32(i)/steps)
			segEnd := head - tail*(1-frac)
			if i < steps-1 {
				segEnd += overlap
			}
			segColor := ink.Alpha(.05 + .36*frac*frac)
			if i == steps-1 {
				segColor = tip
			}
			strokeWrap := func(a, b float32) {
				if a < 0 && b <= 0 {
					p.StrokePath(path.Trim(1+a, 1+b), 1, segColor)
				} else if a < 0 {
					p.StrokePath(path.Trim(1+a, 1), 1, segColor)
					p.StrokePath(path.Trim(0, b), 1, segColor)
				} else {
					p.StrokePath(path.Trim(a, b), 1, segColor)
				}
			}
			strokeWrap(segStart, segEnd)
		}
		motion.RequestFrame(p, ambientPace)
	})
}

// toolCallRecapBeam leaves the reading surface untouched. A short band of
// light crosses the bottom edge and fades as it clears each rounded corner.
func toolCallRecapBeam(c *ui.Context, head ui.Element, tok theme.Tokens, animation toolCallMotion) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	if animation.paused() {
		return
	}
	cool, warm := tok.Accent.Blue.Mark, tok.Accent.Teal.Mark
	tip := tok.Accent.Blue.Text
	radius := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
	head.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 2 || r.H <= 2 || !animation.paintActive(c, r, p.Visible()) {
			return
		}
		const period = 3600 * time.Millisecond
		phase := float32(paintutil.CyclePhase(p.Now(), period))
		// Soft sine envelope fades the beam gently at entry and exit.
		envelope := float32(math.Sin(math.Pi * float64(phase)))
		envelope = .35 + .65*envelope
		w := min(156, r.W*.38)
		x := r.X - w + phase*(r.W+w)
		stops := [...]ui.GradientStop{
			{At: 0, Color: ui.Transparent},
			{At: .28, Color: cool.Alpha(.42 * envelope)},
			{At: .56, Color: tip.Alpha(.86 * envelope)},
			{At: .76, Color: warm.Alpha(.54 * envelope)},
			{At: 1, Color: ui.Transparent},
		}
		haloStops := [...]ui.GradientStop{
			{At: 0, Color: ui.Transparent},
			{At: .55, Color: cool.Alpha(.20 * envelope)},
			{At: 1, Color: ui.Transparent},
		}
		halo := ui.LinearGradient{Angle: 90, Stops: haloStops[:]}
		p.Clip(r, radius, func() {
			p.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - 3, W: w, H: 3}, halo, 0)
			p.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - 1.5, W: w, H: 1.5}, ui.LinearGradient{Angle: 90, Stops: stops[:]}, 0)
		})
		motion.RequestFrame(p, ambientPace)
	})
}
