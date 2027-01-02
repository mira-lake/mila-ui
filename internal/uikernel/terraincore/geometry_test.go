package terraincore_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"math"
	"testing"
)

func TestPickRejectsNonFiniteCoordinates(t *testing.T) {
	faces := []terraincore.Face{{Cell: 9, Points: [4]terraincore.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}}}
	for _, v := range []float32{float32(math.NaN()), float32(math.Inf(-1)), float32(math.Inf(1))} {
		if terraincore.Pick(faces, v, .5) != -1 || terraincore.Pick(faces, .5, v) != -1 {
			t.Errorf("picked a cell with coordinate %g", v)
		}
	}
}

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

func TestTerrainFittedFlyGeometryMatchesRayIntersection(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	for _, camera := range []terraincore.Camera{
		{Yaw: -.48, Pitch: .3, Zoom: .7},
		{Yaw: 2.4, Pitch: .78, Zoom: 1.85, X: 11.5, Y: 4, Z: 3},
		{Yaw: -2.7, Pitch: 1.2, Zoom: 3, X: -11.5, Y: 2, Z: -3},
		{Pitch: math.Pi / 2, Zoom: 1.85, X: 3.5, Y: 4, Z: 1},
	} {
		for _, width := range []float32{300, 800} {
			p := terraincore.NewProjection(camera, width, 280)
			p.FitHeights(&heights)
			faces := terraincore.Scene(nil, p, &heights)
			for _, face := range faces {
				for _, point := range face.Points {
					if math.IsNaN(float64(point.X)) || math.IsNaN(float64(point.Y)) || math.IsInf(float64(point.X), 0) || math.IsInf(float64(point.Y), 0) {
						t.Fatalf("camera=%+v width=%g: non-finite face %+v", camera, width, face)
					}
				}
			}
			for y := float32(11.37); y < 280; y += 7.1 {
				for x := float32(9.73); x < width; x += 8.2 {
					got := terraincore.Pick(faces, x, y)
					want := terrainRayPick(p, &heights, x, y)
					if got != want {
						t.Fatalf("camera=%+v width=%g at %g,%g: painted %d but nearest ray hit %d", camera, width, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestNilHeightsAndProjectionSingularityGuards(t *testing.T) {
	p := terraincore.NewProjection(terraincore.Camera{Yaw: 0, Pitch: 0, Zoom: 1}, 600, 320)

	// Nil heights must not panic in FitHeights, Scene, or LayoutAnnotations.
	pCopy := p
	pCopy.FitHeights(nil)
	if faces := terraincore.Scene(nil, p, nil); len(faces) != 0 {
		t.Fatalf("Scene(nil heights) len = %d, want 0", len(faces))
	}
	_ = terraincore.LayoutAnnotations(p, nil, terraincore.AnnotationMetrics{}, 10)

	// Perspective singularity at depth = 90*(1/CosP + 0.65) = 148.5 and beyond must stay finite without sign inversion.
	sing := p.Point(terraincore.Vec{X: 1, Y: 0, Z: 148.5})
	if math.IsNaN(float64(sing.X)) || math.IsInf(float64(sing.X), 0) || math.IsNaN(float64(sing.Y)) || math.IsInf(float64(sing.Y), 0) {
		t.Fatalf("Point at perspective singularity returned non-finite %+v", sing)
	}
	beyond := p.Point(terraincore.Vec{X: 1, Y: 0, Z: 200})
	if beyond.X <= p.CenterX {
		t.Fatalf("Point beyond perspective plane inverted X=%v <= CenterX=%v", beyond.X, p.CenterX)
	}

	// Non-finite heights in FitHeights must not corrupt Fit/CenterX/CenterY.
	var badHeights [168]float32
	for i := range badHeights {
		badHeights[i] = float32(math.NaN())
	}
	pBad := p
	pBad.FitHeights(&badHeights)
	if math.IsNaN(float64(pBad.Fit)) || math.IsInf(float64(pBad.Fit), 0) ||
		math.IsNaN(float64(pBad.CenterX)) || math.IsNaN(float64(pBad.CenterY)) {
		t.Fatalf("FitHeights(all NaN) corrupted projection: %+v", pBad)
	}
}

func TestFitHeightsMixedNonFiniteMatchesZeroHeight(t *testing.T) {
	var mixed, zeroed [168]float32
	mixed[0] = 1
	zeroed[0] = 1
	for i := 1; i < len(mixed); i++ {
		mixed[i] = float32(math.NaN())
	}
	cam := terraincore.Camera{Pitch: 0.7, Zoom: 1}
	pMixed := terraincore.NewProjection(cam, 600, 320)
	pMixed.FitHeights(&mixed)
	pZero := terraincore.NewProjection(cam, 600, 320)
	pZero.FitHeights(&zeroed)

	if pMixed.Fit != pZero.Fit || pMixed.CenterX != pZero.CenterX || pMixed.CenterY != pZero.CenterY {
		t.Fatalf("mixed NaN FitHeights = (Fit=%v CX=%v CY=%v), want zero-height parity (Fit=%v CX=%v CY=%v)",
			pMixed.Fit, pMixed.CenterX, pMixed.CenterY, pZero.Fit, pZero.CenterX, pZero.CenterY)
	}
	for _, face := range terraincore.Scene(nil, pMixed, &mixed) {
		for _, pt := range face.Points {
			if pt.X < 0 || pt.X > 600 || pt.Y < 0 || pt.Y > 320 {
				t.Fatalf("mixed NaN face vertex %+v escaped 600x320 viewport", pt)
			}
		}
	}
}

func TestProjectionSceneAndPickGuardNonFiniteAndOverflow(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))

	for _, tc := range []struct {
		name string
		cam  terraincore.Camera
		w, h float32
	}{
		{"all-nonfinite", terraincore.Camera{Yaw: nan, Pitch: inf, Zoom: nan, X: inf, Y: ninf, Z: nan}, nan, inf},
		{"overflow-fit", terraincore.Camera{Yaw: 1, Pitch: 0.5, Zoom: math.MaxFloat32, X: math.MaxFloat32}, math.MaxFloat32, math.MaxFloat32},
	} {
		p := terraincore.NewProjection(tc.cam, tc.w, tc.h)
		for name, v := range map[string]float32{"Width": p.Width, "Height": p.Height, "Fit": p.Fit, "CenterX": p.CenterX, "CenterY": p.CenterY} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Errorf("%s: NewProjection non-finite %s=%v", tc.name, name, v)
			}
		}
		if p.Fit < 1 {
			t.Errorf("%s: NewProjection Fit=%v < 1", tc.name, p.Fit)
		}
		if math.IsNaN(p.SinY) || math.IsNaN(p.CosY) || math.IsNaN(p.SinP) || math.IsNaN(p.CosP) {
			t.Errorf("%s: NewProjection non-finite trig %+v", tc.name, p)
		}
	}

	// Huge finite height must not leak Inf vertices into Scene faces.
	var huge [168]float32
	huge[0] = 1e37
	p := terraincore.NewProjection(terraincore.Camera{Pitch: 0.78, Zoom: 1}, 800, 420)
	for i, face := range terraincore.Scene(nil, p, &huge) {
		for j, pt := range face.Points {
			if math.IsNaN(float64(pt.X)) || math.IsInf(float64(pt.X), 0) ||
				math.IsNaN(float64(pt.Y)) || math.IsInf(float64(pt.Y), 0) {
				t.Fatalf("Scene face %d vertex %d non-finite: %+v", i, j, face)
			}
		}
	}

	// Pick must never match faces containing NaN or Inf vertices.
	poison := []terraincore.Face{
		{Cell: 7, Points: [4]terraincore.Point{{X: nan, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}},
		{Cell: 8, Points: [4]terraincore.Point{{X: inf, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}},
	}
	if got := terraincore.Pick(poison, 5, 5); got != -1 {
		t.Fatalf("Pick(non-finite face) = %d, want -1", got)
	}
}

func TestLargeCoordinateTopViewPreservesVisibleFacesAndPick(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = 1
	}
	p := terraincore.NewProjection(terraincore.Camera{Pitch: math.Pi / 2, Zoom: 1}, 1e22, 1e22)
	faces := terraincore.Scene(nil, p, &heights)
	if len(faces) != 168 {
		t.Fatalf("large-viewport Scene len = %d, want 168", len(faces))
	}
	pt := p.Point(terraincore.Vec{X: .5, Y: 1, Z: 0})
	if got := terraincore.Pick(faces, pt.X, pt.Y); got != 84 {
		t.Fatalf("large-viewport Pick(%+v) = %d, want 84", pt, got)
	}
}
