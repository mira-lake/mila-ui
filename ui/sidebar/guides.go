package sidebar

import "github.com/egoist/mygo/ui"

const connectedIndent = 28

type treeGuideStyle struct {
	inset, step, elbow, gap, stem float32
	stroke, active                ui.Color
}

// path records whether each visible ancestor level has a following sibling.
// Painting inside the existing row preserves its full-width hit target and
// native tree navigation; the last child ends its connector at the elbow.
func drawTreeGuides(c *ui.Context, row ui.Element, path []bool, active, expanded bool, style treeGuideStyle) {
	if len(path) == 0 && !expanded {
		return
	}
	rtl := c.Direction() == ui.RightToLeft
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if expanded {
			x := style.inset + float32(len(path))*style.step
			if rtl {
				x = r.W - x
			}
			p.Fill(ui.Rect{X: r.X + x - .5, Y: r.Y + r.H/2 + style.stem, W: 1, H: r.H/2 - style.stem + style.gap/2}, style.stroke, 0)
		}
		for level, continues := range path {
			direct := level == len(path)-1
			if !continues && !direct {
				continue
			}
			color := style.stroke
			if direct && active {
				color = style.active
			}
			x := style.inset + float32(level)*style.step
			if rtl {
				x = r.W - x
			}
			h := r.H + style.gap
			if direct && !continues {
				h = r.H/2 + style.gap/2
			}
			p.Fill(ui.Rect{X: r.X + x - .5, Y: r.Y - style.gap/2, W: 1, H: h}, color, 0)
			if direct {
				if rtl {
					x -= style.elbow
				}
				p.Fill(ui.Rect{X: r.X + x, Y: r.Y + r.H/2, W: style.elbow, H: 1}, color, 0)
			}
		}
	})
}

// Keep the rail in its own gutter, outside the quieter selection surface.
func styleConnectedRow(c *ui.Context, row ui.Element, depth int, selected bool) {
	t := c.Theme()
	row.Height(44).Padding(0, 16).PaddingStart(16 + float32(depth)*connectedIndent).Gap(12).Background(ui.Transparent)
	inset := float32(depth)*connectedIndent + 4
	color := ui.Transparent
	if selected {
		color = t.Accent.Alpha(.09)
	} else if row.Hovered() {
		color = t.SurfaceHover.Alpha(.65)
	}
	focus, rtl := row.FocusVisible(), c.Direction() == ui.RightToLeft
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		pill := ui.Rect{X: r.X + inset, Y: r.Y + 2, W: r.W - inset - 4, H: r.H - 4}
		if rtl {
			pill.X = r.X + 4
		}
		if color.A > 0 {
			p.Fill(pill, color, 8)
		}
		if focus {
			p.Stroke(pill, t.Focus, 8, 1)
		}
	})
}
