package tableofcontents

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func (s *State) advanceMarker(c *ui.Context, target float32, reduced bool) {
	now := c.Now()
	elapsed := now.Sub(s.stamp)
	goal := float64(target)
	switch {
	case s.stamp.IsZero(), reduced, target < 0, elapsed < 0, elapsed >= time.Second:
		s.value = goal
	case s.value != goal:
		// Only bounded, nonnegative durations reach the exponential.
		s.value += (goal - s.value) * -math.Expm1(-22*elapsed.Seconds())
		if math.Abs(goal-s.value) < .002 {
			s.value = goal
		} else {
			motion.RequestContextFrame(c)
		}
	}
	s.stamp = now
}

type lanePoint struct{ x, y float32 }

type laneRow struct {
	activeRow
	x float32
}

// A column owns its local geometry, including while an old layout paints its exit.
type laneGeometry struct {
	rows    []laneRow
	points  []lanePoint
	path    ui.Path
	changed bool

	read, dot ui.Path
	readY     float32
	hasRead   bool
}

func (g *laneGeometry) resize(n int) {
	if n == len(g.rows) {
		return
	}
	if n == 0 || n < cap(g.rows)/2 {
		// Release the paths and their command buffers with a much smaller document.
		*g = laneGeometry{}
	}
	clear(g.rows[min(n, len(g.rows)):])
	g.rows = slices.Grow(g.rows[:0], n)[:n]
	g.changed = true
}

func (g *laneGeometry) bind(i int, handle *ui.Handle, x float32) {
	row := &g.rows[i]
	row.handle = handle
	if row.x != x {
		row.x = x
		g.changed = true
	}
}

func (g *laneGeometry) measure(c *ui.Context, originY float32) {
	ready := true
	for i := range g.rows {
		row := &g.rows[i]
		box := row.handle.Bounds(c)
		top := box.Y - originY
		// Subtracting a fractional scroll origin can round the local offset.
		// Keep it when it still places the row at its committed window Y.
		if (row.top != top && originY+row.top != box.Y) || row.height != box.H {
			row.top, row.height = top, box.H
			g.changed = true
		}
		ready = ready && box.H > 0
	}
	if !g.changed {
		return
	}
	g.changed = false
	g.hasRead = false
	g.points = g.points[:0]
	g.path.Reset()
	if !ready || len(g.rows) == 0 {
		return
	}

	// Both strokes and the marker follow the same samples around each bend.
	g.points = slices.Grow(g.points, 2+9*(len(g.rows)-1))
	for i, row := range g.rows {
		if i == 0 {
			g.points = append(g.points, lanePoint{row.x, row.top + 4})
		} else {
			prev := g.points[len(g.points)-1]
			for j := 1; j <= 8; j++ {
				t := float32(j) / 8
				smooth := t * t * (3 - 2*t)
				g.points = append(g.points, lanePoint{prev.x + (row.x-prev.x)*smooth, prev.y + (row.top+5-prev.y)*t})
			}
		}
		g.points = append(g.points, lanePoint{row.x, row.top + row.height - 5})
	}
	g.path.MoveTo(g.points[0].x, g.points[0].y)
	for _, pt := range g.points[1:] {
		g.path.LineTo(pt.x, pt.y)
	}
}

func (g *laneGeometry) paint(p *ui.Painter, box ui.Rect, rtl bool, value float32, base, accent ui.Color) {
	if !paintutil.VisibleOverlap(box, p.Visible()) {
		return
	}
	transform := ui.Translation(box.X, box.Y)
	if rtl {
		transform = ui.Scaling(-1, 1).Then(ui.Translation(box.X+box.W, box.Y))
	}
	p.Transform(transform, 0, 0, func() { g.draw(p, value, base, accent) })
}

func (g *laneGeometry) draw(p *ui.Painter, value float32, base, accent ui.Color) {
	if len(g.points) == 0 {
		return
	}
	p.StrokePath(&g.path, 1, base)
	if value < 0 {
		return
	}
	index := min(len(g.rows)-1, int(value))
	row := g.rows[index]
	end := row.top + row.height
	if index+1 < len(g.rows) {
		end = g.rows[index+1].top
	}
	y := row.top + (end-row.top)*(value-float32(index))
	y = max(g.points[0].y, min(y, g.points[len(g.points)-1].y))
	if !g.hasRead || g.readY != y {
		g.projectRead(y)
	}
	p.StrokePath(&g.read, 1.5, accent)
	p.FillPath(&g.dot, accent)
}

func (g *laneGeometry) projectRead(y float32) {
	tip := g.points[0]
	g.read.Reset().MoveTo(tip.x, tip.y)
	for _, next := range g.points[1:] {
		if next.y > y {
			if tip.y < y {
				t := (y - tip.y) / (next.y - tip.y)
				tip = lanePoint{tip.x + (next.x-tip.x)*t, y}
				g.read.LineTo(tip.x, tip.y)
			}
			break
		}
		tip = next
		g.read.LineTo(tip.x, tip.y)
	}
	g.dot.Reset().Circle(tip.x, tip.y, 2.5)
	g.readY, g.hasRead = y, true
}
