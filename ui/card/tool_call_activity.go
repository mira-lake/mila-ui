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

// The squares are the entire mark. Each travels on the same orbit, with space
// between its edges and the next square even on the diagonal.
func toolCallPixelOrbit(c *ui.Context) {
	const period = 1200 * time.Millisecond
	const diameter, side, radius = 16, 2, 6.25
	ink := c.Theme().Focus
	still := c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive()
	ui.Box(c).Size(diameter, diameter).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if max(r.X, visible.X) >= min(r.X+r.W, visible.X+visible.W) || max(r.Y, visible.Y) >= min(r.Y+r.H, visible.Y+visible.H) {
			return
		}
		head := -math.Pi / 2
		if !still {
			head += 2 * math.Pi * float64(p.Now().UnixNano()%int64(period)) / float64(period)
			p.AnimationFrameRate(30)
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		for i, alpha := range [...]float32{1, .86, .67, .48, .32, .18} {
			sin, cos := math.Sincos(head - float64(i)*math.Pi/5)
			p.Fill(ui.Rect{X: cx + radius*float32(cos) - side/2, Y: cy + radius*float32(sin) - side/2, W: side, H: side}, ink.Alpha(alpha), 0)
		}
	})
}
