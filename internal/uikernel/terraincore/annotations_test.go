package terraincore

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestOutOfRangeAnnotationCellIsInactive(t *testing.T) {
	p := NewProjection(Camera{Pitch: .7, Zoom: 1}, 400, 280)
	var heights [168]float32
	metrics := AnnotationMetrics{Day: Size{24, 16}, Hour: Size{24, 16}}
	want := LayoutAnnotations(p, &heights, metrics, -1)
	for _, cell := range []int{-2, len(heights)} {
		if got := LayoutAnnotations(p, &heights, metrics, cell); got != want {
			t.Errorf("cell %d: active layout %+v", cell, got)
		}
	}
}

func terrainCaptionMetrics(dayWidth, readoutWidth float32) AnnotationMetrics {
	metrics := AnnotationMetrics{Day: Size{dayWidth, 23}, Hour: Size{56, 23}, Readout: Size{readoutWidth, 33}}
	for i := range metrics.Days {
		metrics.Days[i] = Size{24, 17}
	}
	for i := range metrics.Hours {
		metrics.Hours[i] = Size{32, 17}
	}
	return metrics
}

func TestTerrainZoomedTicksFollowVisibleRowsAndColumns(t *testing.T) {
	var heights [168]float32
	metrics := terrainCaptionMetrics(38, 165)
	const friday = 4*24 + 16
	for _, tc := range []struct {
		name        string
		zoom, x, z  float32
		cell        int
		days, hours []int
	}{
		{"zoom", 1.44, 0, 0, -1, []int{0, 1, 2, 3, 4, 5, 6}, []int{6, 9, 12, 15, 18}},
		{"focus", 1.55, 4.5, 1, friday, []int{1, 2, 3, 5, 6}, []int{9, 12, 15, 18, 21}},
		{"opposite-edge", 1.55, -4.5, -1, -1, []int{0, 1, 2, 3, 4, 5}, []int{0, 3, 6, 9, 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewProjection(Camera{Pitch: math.Pi / 2, Zoom: tc.zoom, X: tc.x, Z: tc.z}, 1048, 420)
			p.FitHeights(&heights)
			a := LayoutAnnotations(p, &heights, metrics, tc.cell)
			if err := annotationMismatch(a, Scene(nil, p, &heights), tc.cell, p.Width, p.Height); err != nil {
				t.Fatal(err)
			}
			for day, box := range a.Days {
				y := p.Point(Vec{Z: float64(day) - 3}).Y
				if (box.W > 0) != slices.Contains(tc.days, day) || box.W > 0 && math.Abs(float64(box.Y+box.H/2-y)) > .01 {
					t.Errorf("day %d at y=%g: tick %+v", day, y, box)
				}
			}
			for i, box := range a.Hours {
				hour := 3 * i
				x := p.Point(Vec{X: float64(hour) - 11.5}).X
				if (box.W > 0) != slices.Contains(tc.hours, hour) || box.W > 0 && math.Abs(float64(box.X+box.W/2-x)) > .01 {
					t.Errorf("hour %d at x=%g: tick %+v", hour, x, box)
				}
			}
		})
	}
}

func TestTerrainFocusedPeakFromBehind(t *testing.T) {
	const cell = 2*24 + 15
	var heights [168]float32
	heights[cell] = 8
	p := NewProjection(Camera{Yaw: math.Pi, Pitch: 1.03, Zoom: 1.55, X: 3.5, Y: 4.8, Z: -1}, 814, 420)
	p.FitHeights(&heights)
	a := LayoutAnnotations(p, &heights, terrainCaptionMetrics(45, 178), cell)
	faces := Scene(nil, p, &heights)
	if err := annotationMismatch(a, faces, cell, p.Width, p.Height); err != nil {
		t.Fatal(err)
	}
	cap, _ := activeCap(faces, cell)
	if center := a.Hour.X + a.Hour.W/2; center < cap.X || center > cap.X+cap.W {
		t.Fatalf("hour shifted to another column: %+v, cap %+v", a.Hour, cap)
	}
}

func TestTerrainRotatedFocusDropsOffstageHours(t *testing.T) {
	const cell = 2*24 + 15
	var heights [168]float32
	heights[cell] = 8
	p := NewProjection(Camera{Yaw: -1.59, Pitch: .78, Zoom: 1.55, X: 3.5, Y: 4.8, Z: -1}, 814, 420)
	p.FitHeights(&heights)
	a := LayoutAnnotations(p, &heights, terrainCaptionMetrics(45, 194), cell)
	if err := annotationMismatch(a, Scene(nil, p, &heights), cell, p.Width, p.Height); err != nil {
		t.Fatal(err)
	}
	for i, box := range a.Hours {
		x := float64(i*3) - 11.5
		if min(p.Point(Vec{X: x, Z: -3.5}).Y, p.Point(Vec{X: x, Z: 3.5}).Y) > p.Height && box.W > 0 {
			t.Errorf("hour %d is below the stage but has a tick at %+v", i*3, box)
		}
	}
	if a.Hours[7].W == 0 {
		t.Fatal("visible evening tick disappeared")
	}
	// The wide active label can crowd its two neighbors. The remaining
	// rows cross the lower edge far enough apart for individual ticks.
	for _, day := range []int{0, 4, 5, 6} {
		if a.Days[day].W == 0 {
			t.Errorf("visible day %d lost its tick", day)
		}
	}
	checkRowCenter(t, p, cell/24, a.Day)
	for day, box := range a.Days {
		if box.W > 0 {
			checkRowCenter(t, p, day, box)
		}
	}
}

func checkRowCenter(t *testing.T, p Projection, day int, box Rect) {
	t.Helper()
	z := float64(day) - 3
	checkSegmentCenter(t, p.Point(Vec{X: -12, Z: z}), p.Point(Vec{X: 12, Z: z}), box)
}

func checkSegmentCenter(t *testing.T, a, b Point, box Rect) {
	t.Helper()
	x, y := float64(box.X+box.W/2-a.X), float64(box.Y+box.H/2-a.Y)
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	length := math.Hypot(dx, dy)
	along := (x*dx + y*dy) / length
	if box.W <= 0 || math.Abs(x*dy-y*dx) > .01*length || along < -.01 || along > length+.01 {
		t.Errorf("label %+v is not centered on projected segment %+v to %+v", box, a, b)
	}
}

func TestTerrainObliqueFocusFollowsProjectedAxes(t *testing.T) {
	const cell = 2*24 + 15
	var heights [168]float32
	heights[cell] = 8
	p := NewProjection(Camera{Yaw: -.48, Pitch: .78, Zoom: 1.55, X: 3.5, Y: 4.8, Z: -1}, 814, 420)
	p.FitHeights(&heights)
	a := LayoutAnnotations(p, &heights, terrainCaptionMetrics(45, 194), cell)
	if err := annotationMismatch(a, Scene(nil, p, &heights), cell, p.Width, p.Height); err != nil {
		t.Fatal(err)
	}
	checkHour := func(hour int, box Rect) {
		t.Helper()
		x := float64(hour) - 11.5
		checkSegmentCenter(t, p.Point(Vec{X: x, Z: 3.5}), p.Point(Vec{X: x, Z: -3.5}), box)
	}
	checkRowCenter(t, p, cell/24, a.Day)
	checkHour(cell%24, a.Hour)
	if a.Days[0].W == 0 || a.Hours[4].W == 0 {
		t.Fatal("missing visible day or hour tick")
	}
	for day, box := range a.Days {
		if box.W > 0 {
			checkRowCenter(t, p, day, box)
		}
	}
	for i, box := range a.Hours {
		if box.W > 0 {
			checkHour(3*i, box)
		}
	}
	// A long day label and the hour badge meet at the same edge.
	// Both can still fit by following the projected column inward.
	wide := LayoutAnnotations(p, &heights, terrainCaptionMetrics(124, 194), cell)
	if err := annotationMismatch(wide, Scene(nil, p, &heights), cell, p.Width, p.Height); err != nil {
		t.Fatal(err)
	}
	checkRowCenter(t, p, cell/24, wide.Day)
	checkHour(cell%24, wide.Hour)
	metrics := terrainCaptionMetrics(124, 194)
	if n := testing.AllocsPerRun(50, func() {
		LayoutAnnotations(p, &heights, metrics, cell)
	}); n != 0 {
		t.Errorf("clipped layout allocated %g times per frame", n)
	}
}

func TestTerrainProjectedLabelEdges(t *testing.T) {
	var heights [168]float32
	metrics := terrainCaptionMetrics(45, 194)
	const day = 3
	for _, tc := range []struct {
		name string
		yaw  float32
	}{
		{"left", -.28}, {"right", math.Pi}, {"top", math.Pi / 2}, {"bottom", -math.Pi/2 + .00001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewProjection(Camera{Yaw: tc.yaw, Pitch: math.Pi / 2, Zoom: 2.5}, 814, 420)
			p.FitHeights(&heights)
			tick := LayoutAnnotations(p, &heights, metrics, -1).Days[day]
			badge := LayoutAnnotations(p, &heights, metrics, day*24+12).Day
			for _, box := range []Rect{tick, badge} {
				checkRowCenter(t, p, day, box)
				gaps := map[string]float32{
					"left": box.X, "right": p.Width - box.X - box.W,
					"top": box.Y, "bottom": p.Height - box.Y - box.H,
				}
				if math.Abs(float64(gaps[tc.name]-8)) > .01 {
					t.Errorf("label missed the near edge: %+v", box)
				}
			}
		})
	}
}

func TestTerrainOffscreenSelectionKeepsBothBadges(t *testing.T) {
	// Browsing from the last hour to the first can leave both axes
	// beyond the same corner of the zoomed viewport.
	var heights [168]float32
	p := NewProjection(Camera{Yaw: -2.4, Pitch: math.Pi / 2, Zoom: 3, X: 11.5, Z: 3}, 814, 420)
	p.FitHeights(&heights)
	metrics := terrainCaptionMetrics(45, 194)
	idle := LayoutAnnotations(p, &heights, metrics, -1)
	if idle.Days[0].W != 0 || idle.Hours[0].W != 0 {
		t.Fatal("offstage axes left ordinary ticks in view")
	}
	active := LayoutAnnotations(p, &heights, metrics, 0)
	if err := annotationMismatch(active, Scene(nil, p, &heights), 0, p.Width, p.Height); err != nil {
		t.Fatal(err)
	}
}

func TestTerrainBothBadgesCoverCap(t *testing.T) {
	const cell = 5 * 24
	var heights [168]float32
	heights[2*24+15], heights[cell] = 8, .3
	p := NewProjection(Camera{Yaw: -.48, Pitch: .3, Zoom: 1.2}, 814, 420)
	p.FitHeights(&heights)
	a := LayoutAnnotations(p, &heights, terrainCaptionMetrics(39, 162), cell)
	if err := annotationMismatch(a, Scene(nil, p, &heights), cell, p.Width, p.Height); err != nil {
		t.Fatal(err)
	}
	if y := p.Point(Vec{X: -12.9, Z: 2}).Y; y < a.Day.Y || y > a.Day.Y+a.Day.H {
		t.Fatalf("day left its row at %g: %+v", y, a.Day)
	}
	if x := p.Point(Vec{X: -11.5, Z: 4.2}).X; x < a.Hour.X || x > a.Hour.X+a.Hour.W {
		t.Fatalf("hour left its column at %g: %+v", x, a.Hour)
	}
}

func TestAnnotationsStayInsideAndAvoidActiveCap(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71)%101)*.08
	}
	// These are text-engine inputs, not a second layout implementation.
	// Both profiles include the padded active labels and every axis tick.
	for _, profile := range []struct {
		name               string
		day, hour, readout Size
		tick               Size
	}{
		{"caption", Size{38, 20}, Size{56, 20}, Size{190, 48}, Size{24, 16}},
		{"larger-caption", Size{48, 24}, Size{56, 24}, Size{220, 56}, Size{32, 20}},
	} {
		t.Run(profile.name, func(t *testing.T) {
			metrics := AnnotationMetrics{Day: profile.day, Hour: profile.hour, Readout: profile.readout}
			for i := range metrics.Days {
				metrics.Days[i] = profile.tick
			}
			for i := range metrics.Hours {
				metrics.Hours[i] = Size{W: profile.tick.W + float32(i%3)*4, H: profile.tick.H}
			}
			var seenDays [7]bool
			var seenHours [8]bool
			cases := 0
			for _, width := range []float32{300, 390, 800} {
				for _, yaw := range []float32{-1.2, -.48, .6} {
					for _, pitch := range []float32{.3, .78, math.Pi / 2} {
						p := NewProjection(Camera{Yaw: yaw, Pitch: pitch, Zoom: 1}, width, 280)
						p.FitHeights(&heights)
						faces := Scene(nil, p, &heights)
						for _, cell := range []int{-1, 0, 23, 72, 99, 144, 167} {
							cases++
							a := LayoutAnnotations(p, &heights, metrics, cell)
							if err := annotationMismatch(a, faces, cell, width, 280); err != nil {
								t.Fatalf("width=%g yaw=%g pitch=%g cell=%d: %v", width, yaw, pitch, cell, err)
							}
							for i, box := range a.Days {
								seenDays[i] = seenDays[i] || box.W > 0
							}
							for i, box := range a.Hours {
								seenHours[i] = seenHours[i] || box.W > 0
							}
						}
					}
				}
			}
			if cases != 189 {
				t.Fatalf("checked %d camera/viewport/activation cases, want 189", cases)
			}
			// Crowded ticks may be suppressed by the original contract. Check
			// every rectangle that is laid out, while rejecting a vacuous pass
			// in which either complete axis disappeared.
			days, hours := 0, 0
			for _, seen := range seenDays {
				if seen {
					days++
				}
			}
			for _, seen := range seenHours {
				if seen {
					hours++
				}
			}
			if days == 0 || hours == 0 {
				t.Fatalf("axis ticks disappeared: days=%d hours=%d", days, hours)
			}
		})
	}
}

// Use the visible top face from the independently ray-tested scene, rather
// than the annotation packer's private cap-box helper, as the obstacle oracle.
func activeCap(faces []Face, cell int) (Rect, bool) {
	for _, face := range faces {
		if face.Cell != cell || !face.Top {
			continue
		}
		left, right := face.Points[0].X, face.Points[0].X
		top, bottom := face.Points[0].Y, face.Points[0].Y
		for _, point := range face.Points[1:] {
			left, right = min(left, point.X), max(right, point.X)
			top, bottom = min(top, point.Y), max(bottom, point.Y)
		}
		return Rect{X: left, Y: top, W: right - left, H: bottom - top}, true
	}
	return Rect{}, false
}

func boxesIntersect(a, b Rect) bool {
	return a.W > 0 && a.H > 0 && b.W > 0 && b.H > 0 &&
		max(a.X, b.X) < min(a.X+a.W, b.X+b.W) &&
		max(a.Y, b.Y) < min(a.Y+a.H, b.Y+b.H)
}

func annotationMismatch(a AnnotationLayout, faces []Face, cell int, width, height float32) error {
	boxes := []Rect{a.Day, a.Hour, a.Readout}
	var cap Rect
	if cell < 0 {
		if a.Day != (Rect{}) || a.Hour != (Rect{}) || a.Readout != (Rect{}) {
			return fmt.Errorf("inactive terrain retained active labels")
		}
	} else {
		for _, box := range boxes {
			if box.W <= 0 || box.H <= 0 {
				return fmt.Errorf("active annotation is missing: %+v", box)
			}
		}
		var ok bool
		cap, ok = activeCap(faces, cell)
		if !ok {
			return fmt.Errorf("active hour has no projected top face")
		}
		if a.Days[cell/24] != (Rect{}) || cell%3 == 0 && a.Hours[cell%24/3] != (Rect{}) {
			return fmt.Errorf("active axis label was duplicated as a tick")
		}
	}
	boxes = append(boxes, a.Days[:]...)
	boxes = append(boxes, a.Hours[:]...)
	for i, box := range boxes {
		if box == (Rect{}) {
			continue
		}
		if boxesIntersect(box, cap) {
			return fmt.Errorf("annotation %d covers active cap: %+v / %+v", i, box, cap)
		}
		for _, value := range []float32{box.X, box.Y, box.W, box.H} {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return fmt.Errorf("non-finite annotation %d: %+v", i, box)
			}
		}
		if box.W <= 0 || box.H <= 0 || box.X < 7.9 || box.Y < 7.9 || box.X+box.W > width-7.9 || box.Y+box.H > height-7.9 {
			return fmt.Errorf("annotation %d clipped: %+v", i, box)
		}
		for j, other := range boxes[:i] {
			if boxesIntersect(box, other) {
				return fmt.Errorf("annotations %d/%d overlap: %+v / %+v", i, j, box, other)
			}
		}
	}
	return nil
}

func TestAnnotationOracleRejectsLostProtection(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = 1
	}
	p := NewProjection(Camera{Yaw: -.48, Pitch: .78, Zoom: 1}, 800, 280)
	p.FitHeights(&heights)
	faces := Scene(nil, p, &heights)
	metrics := AnnotationMetrics{Day: Size{38, 20}, Hour: Size{56, 20}, Readout: Size{190, 48}}
	for i := range metrics.Days {
		metrics.Days[i] = Size{24, 16}
	}
	for i := range metrics.Hours {
		metrics.Hours[i] = Size{32, 16}
	}
	valid := LayoutAnnotations(p, &heights, metrics, 72)
	if err := annotationMismatch(valid, faces, 72, 800, 280); err != nil {
		t.Fatal(err)
	}
	for _, defect := range []struct {
		name string
		edit func(*AnnotationLayout)
	}{
		{"clipped-tick", func(a *AnnotationLayout) { a.Hours[7] = Rect{X: 799, Y: 8, W: 32, H: 16} }},
		{"tick-collision", func(a *AnnotationLayout) { a.Days[0] = a.Readout }},
		{"cap-occlusion", func(a *AnnotationLayout) { a.Readout, _ = activeCap(faces, 72) }},
		{"missing-readout", func(a *AnnotationLayout) { a.Readout = Rect{} }},
	} {
		t.Run(defect.name, func(t *testing.T) {
			broken := valid
			defect.edit(&broken)
			if err := annotationMismatch(broken, faces, 72, 800, 280); err == nil {
				t.Fatal("annotation oracle accepted lost coverage")
			}
		})
	}
}

func TestTerrainInsetTicksPreservePillClearanceOnObliqueFocus(t *testing.T) {
	const cell = 2*24 + 15
	// Realistic weekly height ridge matching oblique peak fly-in.
	var heights [168]float32
	var peakVal float64
	var raw [168]float64
	for day := range 7 {
		for hour := range 24 {
			morning := math.Exp(-math.Pow((float64(hour)-10.5)/2.7, 2))
			afternoon := math.Exp(-math.Pow((float64(hour)-15)/2.5, 2))
			evening := math.Exp(-math.Pow((float64(hour)-21)/2.2, 2)) * .17
			weight := []float64{.91, 1, 1.13, 1.04, .83, .32, .24}[day]
			v := math.Round((.035+morning*.79+afternoon+evening)*weight*3200 + float64((day*37+hour*17)%97))
			raw[day*24+hour] = v
			peakVal = max(peakVal, v)
		}
	}
	for i, v := range raw {
		heights[i] = .045 + float32(v/peakVal)*8
	}

	metrics := terrainCaptionMetrics(45, 194)
	for i := range metrics.Hours {
		metrics.Hours[i] = Size{34, 17}
	}
	const insetPad = float32(2)
	pillBox := func(b Rect, inset bool) Rect {
		if !inset {
			return b
		}
		return Rect{X: b.X - insetPad, Y: b.Y, W: b.W + 2*insetPad, H: b.H}
	}

	checkLayout := func(name string, p Projection, hs *[168]float32, m AnnotationMetrics, requireBothAxes bool) {
		t.Helper()
		a := LayoutAnnotations(p, hs, m, cell)
		if err := annotationMismatch(a, Scene(nil, p, hs), cell, p.Width, p.Height); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		type tickEntry struct {
			name  string
			pill  Rect
			inset bool
			day   bool
		}
		var ticks []tickEntry
		insetDays, insetHours := 0, 0
		for d, box := range a.Days {
			if box.W > 0 {
				if a.InsetDays[d] {
					insetDays++
				}
				ticks = append(ticks, tickEntry{fmt.Sprintf("day-%d", d), pillBox(box, a.InsetDays[d]), a.InsetDays[d], true})
			}
		}
		for i, box := range a.Hours {
			if box.W > 0 {
				if a.InsetHours[i] {
					insetHours++
				}
				ticks = append(ticks, tickEntry{fmt.Sprintf("hour-%02d", i*3), pillBox(box, a.InsetHours[i]), a.InsetHours[i], false})
			}
		}
		if insetDays == 0 {
			t.Fatalf("%s: expected visible inset day ticks to survive", name)
		}
		if requireBothAxes && insetHours == 0 {
			t.Fatalf("%s: expected both day and hour inset ticks to survive (insetDays=%d insetHours=%d)", name, insetDays, insetHours)
		}
		for i, t1 := range ticks {
			if overlap(t1.pill, a.Day, 4)+overlap(t1.pill, a.Hour, 4)+overlap(t1.pill, a.Readout, 4) > 0 {
				t.Fatalf("%s: tick %s pill %+v crowded active badge (day=%+v hour=%+v readout=%+v)",
					name, t1.name, t1.pill, a.Day, a.Hour, a.Readout)
			}
			for _, t2 := range ticks[:i] {
				minGap := float32(4)
				if t1.inset && t2.inset && t1.day != t2.day {
					minGap = 8
				}
				if overlap(t1.pill, t2.pill, minGap) > 0 {
					t.Fatalf("%s: ticks %s (%+v) and %s (%+v) pills closer than %g DIP",
						name, t1.name, t1.pill, t2.name, t2.pill, minGap)
				}
			}
		}
	}

	for _, width := range []float32{740, 814, 840} {
		p := NewProjection(Camera{Yaw: -.48, Pitch: .78, Zoom: 1.55, X: 3.5, Y: heights[cell] * .6, Z: -1}, width, 420)
		p.FitHeights(&heights)
		checkLayout(fmt.Sprintf("ridge-w=%g", width), p, &heights, metrics, false)
	}

	// Known oblique projection with enough room along the cropped edge must retain inset ticks on both axes.
	var spike [168]float32
	spike[cell] = 8
	pRoom := NewProjection(Camera{Yaw: -.48, Pitch: .78, Zoom: 1.55, X: 3.5, Y: 4.8, Z: -1}, 814, 420)
	pRoom.FitHeights(&spike)
	roomMetrics := terrainCaptionMetrics(45, 194)
	checkLayout("oblique-both-axes-w=814", pRoom, &spike, roomMetrics, true)
	if n := testing.AllocsPerRun(50, func() {
		LayoutAnnotations(pRoom, &spike, roomMetrics, cell)
	}); n != 0 {
		t.Errorf("inset pill clearance layout allocated %g times per frame", n)
	}
}

func TestHourTicksStayOutsideReversedTerrain(t *testing.T) {
	p := NewProjection(Camera{Yaw: math.Pi, Pitch: .78, Zoom: 1}, 814, 420)
	var heights [168]float32
	p.FitHeights(&heights)
	layout := LayoutAnnotations(p, &heights, terrainCaptionMetrics(32, 130), -1)
	tick := layout.Hours[5]
	front := p.Point(Vec{X: 3.5, Z: -3.5})
	if tick.W == 0 || tick.Y < front.Y {
		t.Fatalf("15:00 at %+v overlaps the grid ending at %+v", tick, front)
	}
}

func TestLayoutAnnotationsIgnoresSiblingNonFiniteHeights(t *testing.T) {
	const cell = 2*24 + 12
	var clean [168]float32
	for i := range clean {
		clean[i] = float32(i%7) * 0.6
	}
	clean[cell] = 5

	p := NewProjection(Camera{Yaw: -.48, Pitch: .78, Zoom: 1}, 800, 420)
	p.FitHeights(&clean)
	metrics := terrainCaptionMetrics(45, 150)
	want := LayoutAnnotations(p, &clean, metrics, cell)

	sibling := ((cell/24+1)%7)*24 + cell%24
	for _, tc := range []struct {
		name string
		val  float32
	}{
		{"nan", float32(math.NaN())},
		{"pos-inf", float32(math.Inf(1))},
		{"neg-inf", float32(math.Inf(-1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			poisoned := clean
			poisoned[sibling] = tc.val
			cleanZero := clean
			cleanZero[sibling] = 0
			expected := LayoutAnnotations(p, &cleanZero, metrics, cell)
			got := LayoutAnnotations(p, &poisoned, metrics, cell)
			if got != expected {
				t.Fatalf("sibling %s height corrupted LayoutAnnotations:\n  want: %+v\n   got: %+v",
					tc.name, expected.Readout, got.Readout)
			}
			_ = want
		})
	}

	nanRect := Rect{X: float32(math.NaN()), Y: 10, W: float32(math.NaN()), H: 20}
	validRect := Rect{X: 0, Y: 0, W: 100, H: 100}
	if got := overlap(validRect, nanRect, 6); got != 0 || math.IsNaN(float64(got)) {
		t.Fatalf("overlap with NaN rect = %v, want 0", got)
	}
	if got := overlap(nanRect, validRect, 6); got != 0 || math.IsNaN(float64(got)) {
		t.Fatalf("overlap with NaN first rect = %v, want 0", got)
	}
}

func TestLayoutAnnotationsSanitizesDegenerateMetricsAndProjection(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))

	var heights [168]float32
	heights[50] = 1e37
	badProj := NewProjection(Camera{Yaw: nan, Pitch: inf, Zoom: nan}, nan, inf)
	badMetrics := AnnotationMetrics{
		Day:     Size{nan, inf},
		Hour:    Size{ninf, -10},
		Readout: Size{0, nan},
	}
	for i := range badMetrics.Days {
		badMetrics.Days[i] = Size{-5, 0}
	}
	for i := range badMetrics.Hours {
		badMetrics.Hours[i] = Size{nan, 10}
	}
	got := LayoutAnnotations(badProj, &heights, badMetrics, 50)
	checkFiniteNonNeg := func(name string, r Rect) {
		for _, v := range []float32{r.X, r.Y, r.W, r.H} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Errorf("%s non-finite: %+v", name, r)
			}
		}
		if r.W < 0 || r.H < 0 {
			t.Errorf("%s negative dimension: %+v", name, r)
		}
	}
	checkFiniteNonNeg("Day", got.Day)
	checkFiniteNonNeg("Hour", got.Hour)
	checkFiniteNonNeg("Readout", got.Readout)
	for i, r := range got.Days {
		checkFiniteNonNeg("Days", r)
		if r != (Rect{}) {
			t.Errorf("Days[%d] = %+v, want suppressed empty rect for non-positive size", i, r)
		}
	}
	for i, r := range got.Hours {
		checkFiniteNonNeg("Hours", r)
		if r != (Rect{}) {
			t.Errorf("Hours[%d] = %+v, want suppressed empty rect for NaN size", i, r)
		}
	}

	// Zero-size tick metrics on a valid projection must suppress ticks to Rect{}.
	p := NewProjection(Camera{Pitch: 0.78, Zoom: 1}, 800, 420)
	var flat [168]float32
	zeroLayout := LayoutAnnotations(p, &flat, AnnotationMetrics{}, -1)
	for i, r := range zeroLayout.Days {
		if r != (Rect{}) {
			t.Errorf("zero metrics Days[%d] = %+v, want Rect{}", i, r)
		}
	}
	for i, r := range zeroLayout.Hours {
		if r != (Rect{}) {
			t.Errorf("zero metrics Hours[%d] = %+v, want Rect{}", i, r)
		}
	}
}

func TestLayoutAnnotationsNormalOrderMatchesBaseline(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	p := NewProjection(Camera{Yaw: -1.5, Pitch: .3, Zoom: 1}, 300, 340)
	p.FitHeights(&heights)
	got := LayoutAnnotations(p, &heights, terrainCaptionMetrics(45, 194), 67)
	// Exact baseline Readout coordinates for cell 67 on 300x340 (Yaw=-1.5, Pitch=.3).
	if math.Abs(float64(got.Readout.X-50.1559)) > 1e-3 || math.Abs(float64(got.Readout.Y-125.73609)) > 1e-3 {
		t.Fatalf("cell 67 Readout drifted: got (%g, %g), want (50.1559, 125.73609)", got.Readout.X, got.Readout.Y)
	}
}

func TestLayoutAnnotationsClampsHighZoomCancellationInsideStage(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = 2
	}
	p := NewProjection(Camera{Pitch: math.Pi / 2, Zoom: 1e8}, 800, 420)
	p.FitHeights(&heights)
	got := LayoutAnnotations(p, &heights, terrainCaptionMetrics(45, 194), 84)
	const tol = 1e-2
	for name, r := range map[string]Rect{"Day": got.Day, "Hour": got.Hour, "Readout": got.Readout} {
		if r.X < 8-tol || r.Y < 8-tol || r.X+r.W > 792+tol || r.Y+r.H > 412+tol {
			t.Fatalf("high-zoom %s=%+v escaped stage area [8..792]x[8..412]", name, r)
		}
	}
}
