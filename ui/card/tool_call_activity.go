package card

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// toolCallActivity paints only the running outline. The fill stays transparent
// so the reader's attention can return to the adjacent conversation.
func toolCallActivity(c *ui.Context, root ui.Element, pixels bool) {
	ink := c.Theme().Focus
	still := c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive()
	if pixels {
		ink = toolCallGray(c.Theme().TextMuted)
	}
	if still && !pixels {
		return
	}
	path := ui.Local(root, "running-outline", func() ui.Path { return ui.Path{} })
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		v := p.Visible()
		if r.W <= 2 || r.H <= 2 || max(v.X, r.X) >= min(v.X+v.W, r.X+r.W) || max(v.Y, r.Y) >= min(v.Y+v.H, r.Y+r.H) {
			return
		}
		now := p.Now().UnixNano()

		inset := float32(.5)
		if pixels {
			inset = 1
		}
		x, y := r.X+inset, r.Y+inset
		right, bottom := r.X+r.W-inset, r.Y+r.H-inset
		box := ui.Rect{X: x, Y: y, W: right - x, H: bottom - y}
		rad := min(6-inset, box.W/2, box.H/2)

		path.Reset().MoveTo(x+rad, y).LineTo(right-rad, y).QuadTo(right, y, right, y+rad).
			LineTo(right, bottom-rad).QuadTo(right, bottom, right-rad, bottom).
			LineTo(x+rad, bottom).QuadTo(x, bottom, x, bottom-rad).
			LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
		const orbit = 6 * time.Second
		head := float32(float64(now%int64(orbit)) / float64(orbit))
		perimeter := 2*(box.W+box.H) - (8-2*math.Pi)*rad
		if pixels {
			if still {
				head = .125
			}
			paintPixelOutline(p, path, head, perimeter, ink)
		} else {
			const breath = 4 * time.Second
			wave := float32(.5 - .5*math.Cos(2*math.Pi*float64(now%int64(breath))/float64(breath)))
			p.Stroke(box, ink.Alpha(.04+.09*wave), rad, 1)
			tail := min(float32(84)/perimeter, .17)
			for i := range 5 {
				strokeOutlineSpan(p, path, head, tail*(1-float32(i)/5), 1, ink.Alpha(.08))
			}
		}
		if still {
			return
		}
		p.AnimationFrameRate(30)
	})
}

// Each butt-ended dash is as long as it is thick. The transparent gaps stay
// open around the corners and where the last edge meets the first.
func paintPixelOutline(p *ui.Painter, path *ui.Path, head, perimeter float32, ink ui.Color) {
	const side, pitch = 2, 4.5
	count := min(14, int(perimeter/pitch))
	path.Cap(ui.ButtCap)
	for i := range count {
		end := head - float32(i)*pitch/perimeter
		if end < 0 {
			end++
		}
		alpha := .82 - .60*float32(i)/float32(count)
		strokeOutlineSpan(p, path, end, side/perimeter, side, ink.Alpha(alpha))
	}
}

func strokeOutlineSpan(p *ui.Painter, path *ui.Path, end, length, width float32, color ui.Color) {
	start := end - length
	if start < 0 {
		p.StrokePath(path.Trim(1+start, 1), width, color)
	}
	p.StrokePath(path.Trim(max(0, start), end), width, color)
}

// Use the theme's secondary text brightness while keeping the trail achromatic.
func toolCallGray(muted ui.Color) ui.Color {
	gray := uint8((uint32(muted.R)*30 + uint32(muted.G)*59 + uint32(muted.B)*11) / 100)
	return ui.RGB(gray, gray, gray)
}
