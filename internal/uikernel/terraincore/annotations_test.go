package terraincore

import (
	"fmt"
	"math"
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
