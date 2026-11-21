package card

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// toolCallActivity paints only the running outline. The fill stays transparent
// so the reader's attention can return to the adjacent conversation.
func toolCallActivity(c *ui.Context, root ui.Element, expandedHeader bool) {
	t := c.Theme()
	ink := t.Focus
	tip := ink.Mix(t.Text, .38)
	if !t.Dark {
		// On light surfaces, mixing toward dark text muddies the highlight; keep
		// the comet head pure, luminous accent blue.
		tip = ink
	}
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
		head := float32(float64(now%int64(orbit)) / float64(orbit))
		tail := min(float32(112)/perimeter, .22)
		// Disjoint tapered segments build a fluid luminous comet along the 1px
		// border without stacking alpha at the head or touching the interior.
		const steps = 10
		const overlap = float32(.002)
		peakAlpha := float32(.56)
		if !t.Dark {
			peakAlpha = .68
		}
		for i := range steps {
			frac := float32(i+1) / steps
			segStart := head - tail*(1-float32(i)/steps)
			segEnd := head - tail*(1-frac)
			if i < steps-1 {
				segEnd += overlap
			}
			segColor := ink.Alpha(.05 + .36*frac*frac)
			if i == steps-1 {
				segColor = tip.Alpha(peakAlpha)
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
