package card

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// toolCallActivity paints only the running outline. The fill stays transparent
// so the reader's attention can return to the adjacent conversation.
func toolCallActivity(c *ui.Context, root ui.Element) {
	ink := c.Theme().Focus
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
		rad := min(float32(5.5), box.W/2, box.H/2)
		p.Stroke(box, ink.Alpha(.04+.09*wave), rad, 1)

		path.Reset().MoveTo(x+rad, y).LineTo(right-rad, y).QuadTo(right, y, right, y+rad).
			LineTo(right, bottom-rad).QuadTo(right, bottom, right-rad, bottom).
			LineTo(x+rad, bottom).QuadTo(x, bottom, x, bottom-rad).
			LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
		const orbit = 6 * time.Second
		head := float32(float64(now%int64(orbit)) / float64(orbit))
		perimeter := 2*(box.W+box.H) - (8-2*math.Pi)*rad
		tail := min(float32(84)/perimeter, .17)
		// A few overlapping strokes fade the short highlight into the outline.
		for i := range 5 {
			start := head - tail*(1-float32(i)/5)
			if start < 0 {
				p.StrokePath(path.Trim(1+start, 1), 1, ink.Alpha(.08))
			}
			p.StrokePath(path.Trim(max(0, start), head), 1, ink.Alpha(.08))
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
	cool := t.Focus.Mix(t.TextMuted, .26)
	warm := t.Accent.Mix(cool, .52)
	stops := []ui.GradientStop{
		{At: 0, Color: cool.Alpha(0)}, {At: .33, Color: cool.Alpha(.34)},
		{At: .59, Color: cool.Mix(t.Text, .34).Alpha(.68)},
		{At: .74, Color: warm.Alpha(.46)}, {At: 1, Color: warm.Alpha(0)},
	}
	halo := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
		{At: 0, Color: cool.Alpha(0)}, {At: .58, Color: cool.Alpha(.13)}, {At: 1, Color: warm.Alpha(0)},
	}}
	head.DrawOver(func(p *ui.Painter, r ui.Rect) {
		v := p.Visible()
		if r.W <= 2 || r.H <= 2 || max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
			return
		}
		const period = 3900 * time.Millisecond
		phase := float32(p.Now().UnixNano()%int64(period)) / float32(period)
		w := min(130, r.W*.34)
		x := r.X - w + phase*(r.W+w)
		p.Clip(r, 5, func() {
			p.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - 3, W: w, H: 3}, halo, 0)
			p.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - 1.5, W: w, H: 1.5}, ui.LinearGradient{Angle: 90, Stops: stops}, 0)
		})
		p.AnimationFrameRate(30)
	})
}
