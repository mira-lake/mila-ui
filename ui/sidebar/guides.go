package sidebar

import "github.com/egoist/mygo/ui"

// path records whether each visible ancestor level has a following sibling.
// Painting inside the existing row preserves its full-width hit target and
// native tree navigation; the last child ends its connector at the elbow.
func drawTreeGuides(c *ui.Context, row ui.Element, path []bool, active, expanded bool, gap float32, stroke, accent ui.Color) {
	if len(path) == 0 && !expanded {
		return
	}
	rtl := c.Direction() == ui.RightToLeft
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if expanded {
			x := float32(10.5) + float32(len(path))*20
			if rtl {
				x = r.W - x
			}
			p.Fill(ui.Rect{X: r.X + x - .5, Y: r.Y + r.H/2 + 7, W: 1, H: r.H/2 - 7 + gap/2}, stroke, 0)
		}
		for level, continues := range path {
			direct := level == len(path)-1
			if !continues && !direct {
				continue
			}
			color := stroke
			if direct && active {
				color = accent
			}
			x := float32(10.5) + float32(level)*20
			if rtl {
				x = r.W - x
			}
			h := r.H + gap
			if direct && !continues {
				h = r.H/2 + gap/2
			}
			p.Fill(ui.Rect{X: r.X + x - .5, Y: r.Y - gap/2, W: 1, H: h}, color, 0)
			if direct {
				if rtl {
					x -= 10
				}
				p.Fill(ui.Rect{X: r.X + x, Y: r.Y + r.H/2, W: 10, H: 1}, color, 0)
			}
		}
	})
}
