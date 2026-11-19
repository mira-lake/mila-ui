package card

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// toolCallActivity paints only the running outline. The fill stays transparent
// so the reader's attention can return to the adjacent conversation.
func toolCallActivity(c *ui.Context, root ui.Element) {
	t := c.Theme()
	ink := t.Focus
	tip := ink.Mix(t.Text, .34)
	if c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive() {
		return
	}
	path := ui.Local(root, "running-outline", func() ui.Path { return ui.Path{} })
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		v := p.Visible()
		if r.W <= 2 || r.H <= 2 || max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
			return
		}
		now := p.Now().UnixNano()
		const breath = 4 * time.Second
		wave := float32(.5 - .5*math.Cos(2*math.Pi*float64(now%int64(breath))/float64(breath)))
		x, y := r.X+.5, r.Y+.5
		right, bottom := r.X+r.W-.5, r.Y+r.H-.5
		box := ui.Rect{X: x, Y: y, W: right - x, H: bottom - y}
		rad := min(float32(7.5), box.W/2, box.H/2)
		p.Stroke(box, ink.Alpha(.07+.11*wave), rad, 1)

		path.Reset().MoveTo(x+rad, y).LineTo(right-rad, y).QuadTo(right, y, right, y+rad).
			LineTo(right, bottom-rad).QuadTo(right, bottom, right-rad, bottom).
			LineTo(x+rad, bottom).QuadTo(x, bottom, x, bottom-rad).
			LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
		const orbit = 5200 * time.Millisecond
		head := float32(float64(now%int64(orbit)) / float64(orbit))
		perimeter := 2*(box.W+box.H) - (8-2*math.Pi)*rad
		tail := min(float32(112)/perimeter, .22)
		// Tapered segments build a smooth luminous comet along the 1px border
		// without touching the interior reading surface.
		const steps = 10
		for i := range steps {
			frac := float32(i+1) / steps
			start := head - tail*(1-float32(i)/steps)
			segColor := ink.Alpha(.03 + .055*frac*frac)
			if i == steps-1 {
				segColor = tip.Alpha(.48)
			}
			if start < 0 {
				p.StrokePath(path.Trim(1+start, 1), 1, segColor)
			}
			p.StrokePath(path.Trim(max(0, start), head), 1, segColor)
		}
		p.AnimationFrameRate(30)
	})
}

// toolCallRecapBeam leaves the reading surface untouched. A short band of
// light crosses the bottom edge and fades as it clears each rounded corner.
func toolCallRecapBeam(c *ui.Context, head ui.Element) {
	if c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive() {
		return
	}
	t := c.Theme()
	cool := t.Focus.Mix(t.TextMuted, .18)
	warm := t.Accent.Mix(cool, .48)
	head.DrawOver(func(p *ui.Painter, r ui.Rect) {
		v := p.Visible()
		if r.W <= 2 || r.H <= 2 || max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
			return
		}
		const period = 3600 * time.Millisecond
		phase := float32(p.Now().UnixNano()%int64(period)) / float32(period)
		// Soft sine envelope fades the beam gently at entry and exit.
		envelope := float32(math.Sin(math.Pi * float64(phase)))
		envelope = .35 + .65*envelope
		w := min(156, r.W*.38)
		x := r.X - w + phase*(r.W+w)
		stops := []ui.GradientStop{
			{At: 0, Color: cool.Alpha(0)},
			{At: .28, Color: cool.Alpha(.42 * envelope)},
			{At: .56, Color: cool.Mix(t.Text, .44).Alpha(.86 * envelope)},
			{At: .76, Color: warm.Alpha(.54 * envelope)},
			{At: 1, Color: warm.Alpha(0)},
		}
		halo := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{At: 0, Color: cool.Alpha(0)},
			{At: .55, Color: cool.Alpha(.20 * envelope)},
			{At: 1, Color: warm.Alpha(0)},
		}}
		p.Clip(r, 7, func() {
			p.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - 3, W: w, H: 3}, halo, 0)
			p.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - 1.5, W: w, H: 1.5}, ui.LinearGradient{Angle: 90, Stops: stops}, 0)
		})
		p.AnimationFrameRate(30)
	})
}
