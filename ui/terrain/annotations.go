package terrain

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
)

type terrainTick struct {
	Text string
	Box  ui.Rect
}

type terrainAnnotations struct {
	Cell               int
	Day, Hour, Readout ui.Rect
	label              string
	Days               [7]terrainTick
	Hours              [8]terrainTick
}

func (m *terrainMotion) annotationCell(unavailable bool) int {
	if unavailable || m.pressing {
		return -1
	}
	if m.Highlight >= 0 {
		return m.Highlight
	}
	return m.Fly
}

func terrainClampBox(b, area ui.Rect) ui.Rect {
	b.W, b.H = min(b.W, area.W), min(b.H, area.H)
	b.X = max(area.X, min(area.X+area.W-b.W, b.X))
	b.Y = max(area.Y, min(area.Y+area.H-b.H, b.Y))
	return b
}

func terrainOverlap(a, b ui.Rect, gap float32) float32 {
	if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
		return 0
	}
	w := min(a.X+a.W+gap, b.X+b.W) - max(a.X-gap, b.X)
	h := min(a.Y+a.H+gap, b.Y+b.H) - max(a.Y-gap, b.Y)
	return max(0, w) * max(0, h)
}

func terrainCapBox(p terrainProjection, cell int, height float32) ui.Rect {
	x, z := float64(cell%24)-11.5, float64(cell/24)-3
	left, top := float32(math.Inf(1)), float32(math.Inf(1))
	right, bottom := float32(math.Inf(-1)), float32(math.Inf(-1))
	for _, dx := range []float64{-terrainHalf, terrainHalf} {
		for _, dz := range []float64{-terrainHalf, terrainHalf} {
			v := p.Point(terrainVec{X: x + dx, Y: float64(height), Z: z + dz})
			left, right = min(left, v.X), max(right, v.X)
			top, bottom = min(top, v.Y), max(bottom, v.Y)
		}
	}
	return ui.Rect{X: left, Y: top, W: right - left, H: bottom - top}
}

// Prefer a side of the active hour column. Near an edge or in a narrow plot,
// try above/below it, then the active cap. Every candidate stays inside the stage.
func terrainReadoutBox(area, cap, column, day, hour, size ui.Rect) ui.Rect {
	right, left := column.X+column.W+10, column.X-size.W-10
	if cap.X+cap.W/2 > area.X+area.W/2 {
		right, left = left, right
	}
	x, y := cap.X+cap.W/2-size.W/2, cap.Y+cap.H/2-size.H/2
	positions := [8][2]float32{
		{right, y}, {left, y}, {x, column.Y - size.H - 10}, {x, column.Y + column.H + 10},
		{x, cap.Y - size.H - 10}, {x, cap.Y + cap.H + 10}, {area.X, area.Y}, {area.X + area.W - size.W, area.Y + area.H - size.H},
	}
	controls := ui.Rect{X: area.X + area.W - 92, Y: area.Y, W: 92, H: 28}
	best, score := size, float32(math.Inf(1))
	for _, pos := range positions {
		candidate := terrainClampBox(ui.Rect{X: pos[0], Y: pos[1], W: size.W, H: size.H}, area)
		cost := terrainOverlap(candidate, cap, 8)*10000 +
			(terrainOverlap(candidate, day, 4)+terrainOverlap(candidate, hour, 4)+terrainOverlap(candidate, controls, 4))*1000 +
			terrainOverlap(candidate, column, 6)
		if cost < score {
			best, score = candidate, cost
		}
		if cost == 0 {
			break
		}
	}
	return best
}

func layoutTerrainAnnotations(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions, scene *terrainSceneCache, cell int) terrainAnnotations {
	p := scene.Projection
	area := ui.Rect{X: 8, Y: 8, W: max(1, p.Width-16), H: max(1, p.Height-16)}
	a := terrainAnnotations{Cell: cell}
	measure := func(text string, weight int, width float32) (float32, float32) {
		return c.MeasureText(width, ui.Span{Text: text, Font: c.Theme().Font, Size: theme.FontCaption, Weight: weight})
	}
	if cell >= 0 {
		day, hour := cell/24, cell%24
		dw, dh := measure(s.Days[day], 600, 0)
		point := p.Point(terrainVec{X: -12.9, Y: 0, Z: float64(day) - 3})
		a.Day = terrainClampBox(ui.Rect{X: point.X - min(112, dw+14), Y: point.Y - (dh+4)/2, W: min(112, dw+14), H: dh + 4}, area)
		_, hh := measure(fmt.Sprintf("%02d:00", hour), 600, 0)
		point = p.Point(terrainVec{X: float64(hour) - 11.5, Y: 0, Z: 4.2})
		a.Hour = terrainClampBox(ui.Rect{X: point.X - 28, Y: point.Y, W: 56, H: hh + 4}, area)
		if terrainOverlap(a.Day, a.Hour, 4) > 0 {
			a.Hour.Y = a.Day.Y + a.Day.H + 4
			a.Hour = terrainClampBox(a.Hour, area)
			if terrainOverlap(a.Day, a.Hour, 4) > 0 {
				a.Hour.X = a.Day.X + a.Day.W + 4
				a.Hour = terrainClampBox(a.Hour, area)
			}
		}
		a.label = terrainHourLabel(s, cell, o)
		w, _ := measure(a.label, 500, 0)
		w = min(area.W, min(240, max(80, float32(math.Ceil(float64(w)))+22)))
		_, h := measure(a.label, 500, max(1, w-22))
		_, line := measure("M", 500, 0)
		cap := terrainCapBox(p, cell, scene.heights[cell])
		column := cap
		for day := range 7 {
			box := terrainCapBox(p, day*24+hour, scene.heights[day*24+hour])
			right, bottom := max(column.X+column.W, box.X+box.W), max(column.Y+column.H, box.Y+box.H)
			column.X, column.Y = min(column.X, box.X), min(column.Y, box.Y)
			column.W, column.H = right-column.X, bottom-column.Y
		}
		a.Readout = terrainReadoutBox(area, cap, column, a.Day, a.Hour, ui.Rect{W: w, H: min(h, 2*line) + 16})
	}
	var occupied [15]ui.Rect
	count := 0
	addTick := func(text string, point terrainPoint, rightAligned bool) terrainTick {
		w, h := measure(text, 400, 0)
		x, y := point.X-12, point.Y
		if rightAligned {
			x, y = point.X-w-6, point.Y-h/2
		}
		box := terrainClampBox(ui.Rect{X: x, Y: y, W: w, H: h}, area)
		if terrainOverlap(box, a.Day, 4)+terrainOverlap(box, a.Hour, 4)+terrainOverlap(box, a.Readout, 4) > 0 {
			return terrainTick{}
		}
		for _, other := range occupied[:count] {
			if terrainOverlap(box, other, 4) > 0 {
				return terrainTick{}
			}
		}
		occupied[count], count = box, count+1
		return terrainTick{Text: text, Box: box}
	}
	for day, label := range s.Days {
		if cell >= 0 && day == cell/24 {
			continue
		}
		runes := []rune(label)
		if len(runes) > 7 {
			label = string(runes[:6]) + "…"
		}
		a.Days[day] = addTick(label, p.Point(terrainVec{X: -12.9, Y: 0, Z: float64(day) - 3}), true)
	}
	for i, hour := range [8]int{0, 3, 6, 9, 12, 15, 18, 21} {
		if cell >= 0 && hour == cell%24 {
			continue
		}
		a.Hours[i] = addTick(terrainHourTick(hour, p.Width), p.Point(terrainVec{X: float64(hour) - 11.5, Y: 0, Z: 4.2}), false)
	}
	return a
}
