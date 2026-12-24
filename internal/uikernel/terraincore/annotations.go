package terraincore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Rect is an annotation's stage-local rectangle, in device-independent pixels.
type Rect = kernelbase.Rect

// Size is a label's measured extent, supplied by the component's text engine.
type Size struct{ W, H float32 }

// AnnotationMetrics separates native text measurement from numeric placement.
// Day, Hour and Readout include their padding; tick sizes do not.
type AnnotationMetrics struct {
	Day, Hour, Readout Size
	Days               [7]Size
	Hours              [8]Size
}

// AnnotationLayout places active labels and non-overlapping visible ticks.
// Empty rectangles suppress ticks that have no room; cell -1 has no active labels.
type AnnotationLayout struct {
	Day, Hour, Readout Rect
	Days               [7]Rect
	Hours              [8]Rect
}

func clampBox(b, area Rect) Rect {
	b.W, b.H = min(b.W, area.W), min(b.H, area.H)
	b.X = max(area.X, min(area.X+area.W-b.W, b.X))
	b.Y = max(area.Y, min(area.Y+area.H-b.H, b.Y))
	return b
}

func overlap(a, b Rect, gap float32) float32 {
	if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
		return 0
	}
	w := min(a.X+a.W+gap, b.X+b.W) - max(a.X-gap, b.X)
	h := min(a.Y+a.H+gap, b.Y+b.H) - max(a.Y-gap, b.Y)
	return max(0, w) * max(0, h)
}

func capBox(p Projection, cell int, height float32) Rect {
	x, z := float64(cell%24)-11.5, float64(cell/24)-3
	left, top := float32(math.Inf(1)), float32(math.Inf(1))
	right, bottom := float32(math.Inf(-1)), float32(math.Inf(-1))
	for _, dx := range [2]float64{-Half, Half} {
		for _, dz := range [2]float64{-Half, Half} {
			v := p.Point(Vec{X: x + dx, Y: float64(height), Z: z + dz})
			left, right = min(left, v.X), max(right, v.X)
			top, bottom = min(top, v.Y), max(bottom, v.Y)
		}
	}
	return Rect{X: left, Y: top, W: right - left, H: bottom - top}
}

// Try any axis-aligned positions first, then either side of the active
// column, above/below it and around the cap. Stay inside the stage.
func annotationBox(area, cap, column, day, hour, size Rect, aligned ...Point) Rect {
	right, left := column.X+column.W+10, column.X-size.W-10
	if cap.X+cap.W/2 > area.X+area.W/2 {
		right, left = left, right
	}
	x, y := cap.X+cap.W/2-size.W/2, cap.Y+cap.H/2-size.H/2
	positions := [8][2]float32{
		{right, y}, {left, y}, {x, column.Y - size.H - 10}, {x, column.Y + column.H + 10},
		{x, cap.Y - size.H - 10}, {x, cap.Y + cap.H + 10}, {area.X, area.Y}, {area.X + area.W - size.W, area.Y + area.H - size.H},
	}
	controls := Rect{X: area.X + area.W - 92, Y: area.Y, W: 92, H: 28}
	best := size
	collision, score := float32(math.Inf(1)), float32(math.Inf(1))
	consider := func(x, y float32) bool {
		candidate := clampBox(Rect{X: x, Y: y, W: size.W, H: size.H}, area)
		// Actual occlusion takes precedence over preferred gaps and column clearance.
		hard := overlap(candidate, cap, 0) + overlap(candidate, day, 0) + overlap(candidate, hour, 0)
		cost := overlap(candidate, cap, 8)*10000 +
			(overlap(candidate, day, 4)+overlap(candidate, hour, 4)+overlap(candidate, controls, 4))*1000 +
			overlap(candidate, column, 6)
		if hard < collision || hard == collision && cost < score {
			best, collision, score = candidate, hard, cost
		}
		return cost == 0
	}
	for _, pos := range aligned {
		if consider(pos.X, pos.Y) {
			return best
		}
	}
	for _, pos := range positions {
		if consider(pos[0], pos[1]) {
			return best
		}
	}
	if collision == 0 {
		return best
	}
	// Large labels can exhaust the preferred positions. Rectangle obstacles
	// partition the remaining free space at their edges; at most 100 candidates
	// cover those boundaries, without a pixel scan or another layout state.
	var xs, ys [10]float32
	xs[0], xs[1] = area.X, area.X+area.W-size.W
	ys[0], ys[1] = area.Y, area.Y+area.H-size.H
	for i, obstacle := range [4]Rect{cap, day, hour, controls} {
		xs[2+i*2], xs[3+i*2] = obstacle.X-size.W, obstacle.X+obstacle.W
		ys[2+i*2], ys[3+i*2] = obstacle.Y-size.H, obstacle.Y+obstacle.H
	}
	for _, x := range xs {
		for _, y := range ys {
			if consider(x, y) {
				return best
			}
		}
	}

	return best
}

// LayoutAnnotations fits measured labels around the original hour's column.
// Text, fonts, formatting, focus and painting remain in the public component.
func LayoutAnnotations(p Projection, heights *[168]float32, metrics AnnotationMetrics, cell int) AnnotationLayout {
	if cell < 0 || cell >= len(heights) {
		cell = -1
	}
	area := Rect{X: 8, Y: 8, W: max(1, p.Width-16), H: max(1, p.Height-16)}
	var a AnnotationLayout
	var cap Rect
	if cell >= 0 {
		day, hour := cell/24, cell%24
		size := metrics.Day
		point := p.Point(Vec{X: -12.9, Y: 0, Z: float64(day) - 3})
		a.Day = clampBox(Rect{X: point.X - size.W, Y: point.Y - size.H/2, W: size.W, H: size.H}, area)
		size = metrics.Hour
		point = p.Point(Vec{X: float64(hour) - 11.5, Y: 0, Z: 4.2})
		a.Hour = clampBox(Rect{X: point.X - size.W/2, Y: point.Y, W: size.W, H: size.H}, area)
		if overlap(a.Day, a.Hour, 4) > 0 {
			a.Hour.Y = a.Day.Y + a.Day.H + 4
			a.Hour = clampBox(a.Hour, area)
			if overlap(a.Day, a.Hour, 4) > 0 {
				a.Hour.X = a.Day.X + a.Day.W + 4
				a.Hour = clampBox(a.Hour, area)
			}
		}
		cap = capBox(p, cell, heights[cell])
		// Orbiting can project an axis onto the active cap. Keep the axis
		// anchors unless a badge would obscure that surface.
		placeHour := func(dayBox Rect) Rect {
			return annotationBox(area, cap, cap, dayBox, Rect{}, a.Hour,
				Point{a.Hour.X, cap.Y - a.Hour.H - 10}, Point{a.Hour.X, cap.Y + cap.H + 10})
		}
		if overlap(a.Day, cap, 0) > 0 {
			placeDay := func(hourBox Rect) Rect {
				return annotationBox(area, cap, cap, Rect{}, hourBox, a.Day,
					Point{cap.X - a.Day.W - 10, a.Day.Y}, Point{cap.X + cap.W + 10, a.Day.Y})
			}
			shifted := placeDay(a.Hour)
			// If both badges must move, the old hour can block the only
			// aligned day position. Try the hour first to keep both axes.
			if shifted.Y != a.Day.Y && overlap(a.Hour, cap, 0) > 0 {
				h := placeHour(Rect{})
				if d := placeDay(h); d.Y == a.Day.Y && h.X == a.Hour.X && overlap(d, h, 0) == 0 {
					shifted, a.Hour = d, h
				}
			}
			a.Day = shifted
		}
		if overlap(a.Hour, cap, 0) > 0 {
			a.Hour = placeHour(a.Day)
		}
		column := cap
		for day := range 7 {
			box := capBox(p, day*24+hour, heights[day*24+hour])
			right, bottom := max(column.X+column.W, box.X+box.W), max(column.Y+column.H, box.Y+box.H)
			column.X, column.Y = min(column.X, box.X), min(column.Y, box.Y)
			column.W, column.H = right-column.X, bottom-column.Y
		}
		a.Readout = annotationBox(area, cap, column, a.Day, a.Hour, Rect{W: metrics.Readout.W, H: metrics.Readout.H})
	}
	var occupied [15]Rect
	count := 0
	addTick := func(size Size, point Point, rightAligned bool) Rect {
		x, y := point.X-12, point.Y
		if rightAligned {
			x, y = point.X-size.W-6, point.Y-size.H/2
		}
		box := clampBox(Rect{X: x, Y: y, W: size.W, H: size.H}, area)
		if overlap(box, cap, 4)+overlap(box, a.Day, 4)+overlap(box, a.Hour, 4)+overlap(box, a.Readout, 4) > 0 {
			return Rect{}
		}
		for _, other := range occupied[:count] {
			if overlap(box, other, 4) > 0 {
				return Rect{}
			}
		}
		occupied[count], count = box, count+1
		return box
	}
	for day := range a.Days {
		if cell >= 0 && day == cell/24 {
			continue
		}
		a.Days[day] = addTick(metrics.Days[day], p.Point(Vec{X: -12.9, Y: 0, Z: float64(day) - 3}), true)
	}
	for i := range a.Hours {
		hour := i * 3
		if cell >= 0 && hour == cell%24 {
			continue
		}
		a.Hours[i] = addTick(metrics.Hours[i], p.Point(Vec{X: float64(hour) - 11.5, Y: 0, Z: 4.2}), false)
	}
	return a
}
