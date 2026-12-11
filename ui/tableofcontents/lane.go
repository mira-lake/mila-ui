package tableofcontents

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

type lanePoint struct{ x, y float32 }

type laneRow struct {
	key         string
	el          ui.Element
	x           float32
	top, height float32
}

// laneGeometry owns one mounted column's measured track and frozen paint state,
// including while an exiting host finishes its exit transition.
type laneGeometry struct {
	rows    []laneRow
	points  []lanePoint
	path    ui.Path
	changed bool

	read, dot ui.Path
	readY     float32
	hasRead   bool

	value        float64
	target       float32
	stamp        time.Time
	rtl          bool
	base, accent s.Color
	disabled     bool
	disposed     bool
}

func (g *laneGeometry) resize(n int) {
	if n == len(g.rows) {
		return
	}
	if n == 0 || n < cap(g.rows)/2 {
		// Release the paths and their command buffers with a much smaller document.
		g.rows = nil
		g.points = nil
		g.path = ui.Path{}
		g.read = ui.Path{}
		g.dot = ui.Path{}
		g.readY = 0
		g.hasRead = false
	}
	clear(g.rows[min(n, len(g.rows)):])
	g.rows = slices.Grow(g.rows[:0], n)[:n]
	g.changed = true
}

func (g *laneGeometry) syncRows(snap tocSnapshot, slots *handlepool.Slots[string]) {
	g.resize(len(snap.items))
	for i, item := range snap.items {
		key := snap.keys[i]
		el, _ := slots.Get(key)
		x := 4 + rowIndent(item.Level)
		row := &g.rows[i]
		if row.key != key || row.el != el || row.x != x {
			row.key = key
			row.el = el
			row.x = x
			g.changed = true
		}
	}
}

func (g *laneGeometry) measure(originY float32) {
	ready := true
	for i := range g.rows {
		row := &g.rows[i]
		box := row.el.LayoutBounds()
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
				g.points = append(g.points, lanePoint{
					prev.x + (row.x-prev.x)*smooth,
					prev.y + (row.top+5-prev.y)*t,
				})
			}
		}
		g.points = append(g.points, lanePoint{row.x, row.top + row.height - 5})
	}
	g.path.MoveTo(g.points[0].x, g.points[0].y)
	for _, pt := range g.points[1:] {
		g.path.LineTo(pt.x, pt.y)
	}
}

func (g *laneGeometry) advanceMarker(now time.Time, target float32, reduced bool) (moved, moving bool) {
	elapsed := now.Sub(g.stamp)
	goal := float64(target)
	prev := g.value
	switch {
	case g.stamp.IsZero(), reduced, target < 0, elapsed < 0, elapsed >= time.Second:
		g.value = goal
	case g.value != goal:
		if elapsed > 0 {
			// Only bounded, nonnegative durations reach the exponential.
			g.value += (goal - g.value) * -math.Expm1(-22*elapsed.Seconds())
			if math.Abs(goal-g.value) < .002 {
				g.value = goal
			}
		}
		moving = g.value != goal
	}
	g.target = target
	g.stamp = now
	return g.value != prev, moving
}

func (g *laneGeometry) paint(p *ui.Painter, box ui.Rect) {
	if !paintutil.VisibleOverlap(box, p.Visible()) {
		return
	}
	transform := ui.Translation(box.X, box.Y)
	if g.rtl {
		transform = ui.Scaling(-1, 1).Then(ui.Translation(box.X+box.W, box.Y))
	}
	p.Transform(transform, func() { g.draw(p, float32(g.value), g.base, g.accent) })
}

func (g *laneGeometry) draw(p *ui.Painter, value float32, base, accent s.Color) {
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
