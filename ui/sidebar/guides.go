package sidebar

import "github.com/egoist/mygo/ui"

const connectedIndent float32 = 40

// Only handles cross the build/paint boundary. Their committed geometry keeps
// the rails attached during native disclosure, scrolling and row removal.
type guideRow struct {
	handle                   *ui.Handle
	id                       string
	parent, last             int
	depth                    int
	branch, command, current bool
}

func guideHandle() ui.Handle { return ui.Handle{} }

func styleConnectedRow(c *ui.Context, row ui.Element, depth int) {
	t := c.Theme()
	row.FillWidth().MinWidth(0).Height(32).Shrink(0).AlignItems(ui.Center).
		Padding(0, 16).PaddingStart(float32(depth) * connectedIndent).Gap(8).Background(ui.Transparent)
	if row.FocusVisible() {
		row.Draw(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, t.Focus, 4, 1) })
	}
}

func drawTreeGuides(c *ui.Context, root ui.Element, rows []guideRow, selected string) {
	t := c.Theme()
	rtl := c.Direction() == ui.RightToLeft
	motion := ui.Local(root, "guide-selection", func() guideSelection { return guideSelection{current: selected} })
	if motion.current != selected {
		motion.previous, motion.current = motion.current, selected
		root.Jump("guide-reveal", 0)
	}
	progress := root.AnimateTo("guide-reveal", 1, guideAnimation)
	previous := motion.previous
	root.DrawOver(func(p *ui.Painter, _ ui.Rect) {
		bounds := make([]ui.Rect, len(rows))
		for i, row := range rows {
			bounds[i] = row.handle.Bounds(c)
		}
		// A parent's trunk ends at its last real child. Local commands such as
		// Show more remain outside the structure and never extend its rail.
		xAt := func(i int, inset float32) float32 {
			r := bounds[i]
			x := float32(rows[i].depth)*connectedIndent + inset
			if rtl {
				return r.X + r.W - x
			}
			return r.X + x
		}
		vertical := func(x, y, end, width float32, ink ui.Color) {
			if end > y {
				p.Fill(ui.Rect{X: x - width/2, Y: y, W: width, H: end - y}, ink, 0)
			}
		}
		horizontal := func(x, end, y, width float32, ink ui.Color) {
			p.Fill(ui.Rect{X: min(x, end), Y: y - width/2, W: max(x, end) - min(x, end), H: width}, ink, 0)
		}
		base := t.Text.Alpha(.18)
		for i, row := range rows {
			if row.branch && row.parent < 0 {
				// Every top-level group owns the same marker, whether open or
				// closed. Current location changes ink, never its presence.
				ink := t.Text.Alpha(.28)
				if row.current {
					ink = t.Text
				}
				r := bounds[i]
				vertical(xAt(i, -8), r.Y+r.H/2-6, r.Y+r.H/2+6, 1.5, ink)
			}
			if row.last >= 0 {
				last := bounds[row.last]
				vertical(xAt(i, 14), bounds[i].Y+bounds[i].H, last.Y+last.H/2, 1, base)
			}
			if row.parent >= 0 && !row.command {
				horizontal(xAt(row.parent, 14), xAt(i, -8), bounds[i].Y+bounds[i].H/2, 1, base)
			}
		}
		drawReach := func(id string, amount float32) {
			if id == "" || amount <= 0 {
				return
			}
			leaf := -1
			for i, row := range rows {
				if !row.command && (row.id == id || id == selected && row.current && row.last < 0) {
					leaf = i
					if row.id == id {
						break
					}
				}
			}
			if leaf < 0 {
				return
			}
			// Nested folded branches and standalone destinations retain a local
			// cue; top-level group markers are drawn consistently above.
			topGroup := rows[leaf].branch && rows[leaf].parent < 0
			if !topGroup && (rows[leaf].id != id || rows[leaf].parent < 0) {
				r := bounds[leaf]
				vertical(xAt(leaf, -8), r.Y+r.H/2-6, r.Y+r.H/2+6, 1.5, t.Text.Alpha(amount))
			}
			var chain []int
			for i := leaf; rows[i].parent >= 0; i = rows[i].parent {
				chain = append(chain, i)
			}
			total := float32(0)
			for _, i := range chain {
				parent := rows[i].parent
				total += max(0, bounds[i].Y+bounds[i].H/2-bounds[parent].Y-bounds[parent].H) + 18
			}
			remaining := total * amount
			for j := len(chain) - 1; j >= 0 && remaining > 0; j-- {
				i := chain[j]
				parent := rows[i].parent
				x := xAt(parent, 14)
				start, end := bounds[parent].Y+bounds[parent].H, bounds[i].Y+bounds[i].H/2
				length := max(0, end-start)
				vertical(x, start, start+min(length, remaining), 1.5, t.Text)
				remaining -= length
				if remaining > 0 {
					distance := min(float32(18), remaining)
					if rtl {
						distance = -distance
					}
					horizontal(x, x+distance, end, 1.5, t.Text)
					remaining -= 18
				}
			}
		}
		if progress < 1 {
			drawReach(previous, 1-progress)
		}
		drawReach(selected, progress)
	})
}
