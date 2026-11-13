package terraincore_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"math"
	"testing"
)

// Ray/axis-aligned-box intersection is an independent visibility oracle: it
// tests the projected painter order rather than comparing it to another sort.
func terrainRayPick(p terraincore.Projection, heights *[168]float32, x, y float32) int {
	sx, sy := float64((x-p.CenterX)/p.Fit), float64((y-p.CenterY)/p.Fit)
	world := func(rx, ry, depth float64) terraincore.Vec {
		rz := ry*p.SinP + depth*p.CosP
		return terraincore.Vec{X: rx*p.CosY + rz*p.SinY + float64(p.Camera.X), Y: -ry*p.CosP + depth*p.SinP + float64(p.Camera.Y), Z: -rx*p.SinY + rz*p.CosY + float64(p.Camera.Z)}
	}
	var origin, direction terraincore.Vec
	if p.CosP < .0001 {
		origin = world(sx, sy, 1000)
		point := world(sx, sy, 999)
		direction = terraincore.Vec{X: point.X - origin.X, Y: point.Y - origin.Y, Z: point.Z - origin.Z}
	} else {
		focal := 90 * (1 + .65*p.CosP) / p.CosP
		origin = world(0, 0, focal)
		point := world(sx, sy, 0)
		direction = terraincore.Vec{X: point.X - origin.X, Y: point.Y - origin.Y, Z: point.Z - origin.Z}
	}
	nearest, cell := math.Inf(1), -1
	for i, h := range heights {
		cx, cz := float64(i%24)-11.5, float64(i/24)-3
		low := [3]float64{cx - .445, 0, cz - .445}
		high := [3]float64{cx + .445, float64(h), cz + .445}
		o, d := [3]float64{origin.X, origin.Y, origin.Z}, [3]float64{direction.X, direction.Y, direction.Z}
		entry, exit := float64(0), math.Inf(1)
		for axis := range 3 {
			if math.Abs(d[axis]) < 1e-10 {
				if o[axis] < low[axis] || o[axis] > high[axis] {
					exit = -1
				}
				continue
			}
			a, b := (low[axis]-o[axis])/d[axis], (high[axis]-o[axis])/d[axis]
			entry = max(entry, min(a, b))
			exit = min(exit, max(a, b))
		}
		if entry <= exit && exit >= 0 && entry < nearest {
			cell, nearest = i, entry
		}
	}
	return cell
}

func TestTerrainVisibleFacesMatchRayIntersection(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	for _, yaw := range []float32{-2.7, -1.57, -.85, -.48, 0, .6, 1.57, 2.4} {
		for _, pitch := range []float32{.3, .78, 1.2, math.Pi / 2} {
			p := terraincore.NewProjection(terraincore.Camera{Yaw: yaw, Pitch: pitch, Zoom: 1}, 800, 340)
			faces := terraincore.Scene(nil, p, &heights)
			if len(faces) < 168 || len(faces) > 504 {
				t.Fatalf("unexpected visible surfaces: %d", len(faces))
			}
			for y := float32(31.37); y < 315; y += 9.1 {
				for x := float32(29.73); x < 770; x += 11.2 {
					got := terraincore.Pick(faces, x, y)
					want := terrainRayPick(p, &heights, x, y)
					if got != want {
						t.Fatalf("yaw=%g pitch=%g at %g,%g: painted %d but nearest ray hit %d", yaw, pitch, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestTerrainTopViewKeepsCoordinateAndMissingFootprints(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32(i%9)/2
	}
	p := terraincore.NewProjection(terraincore.Camera{Pitch: math.Pi / 2, Zoom: 1}, 390, 280)
	faces := terraincore.Scene(nil, p, &heights)
	if len(faces) != 168 {
		t.Fatalf("Top view has %d surfaces, want 168", len(faces))
	}
	for i := range heights {
		point := p.Point(terraincore.Vec{X: float64(i%24) - 11.5, Y: float64(heights[i]), Z: float64(i/24) - 3})
		if cell := terraincore.Pick(faces, point.X, point.Y); cell != i {
			t.Fatalf("Top view original coordinate %d picked %d", i, cell)
		}
	}
}
