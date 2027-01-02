package terraincore

import (
	"math"
	"testing"
)

func refFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func refFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func refFiniteRect(r Rect) bool {
	return refFinite32(r.X) && refFinite32(r.Y) && refFinite32(r.W) && refFinite32(r.H)
}

func decodeHeights(raw []byte) [168]float32 {
	var h [168]float32
	if len(raw) == 0 {
		return h
	}
	for i := range h {
		b := raw[i%len(raw)]
		switch b {
		case 251:
			h[i] = float32(math.NaN())
		case 252:
			h[i] = float32(math.Inf(1))
		case 253:
			h[i] = float32(math.Inf(-1))
		case 254:
			h[i] = 1e37
		case 255:
			h[i] = -5
		default:
			h[i] = float32(b) * 0.04
		}
	}
	return h
}

func rayBoxSlab(o, d, low, high [3]float64) (entry, exit float64, hit bool) {
	entry, exit = 0, math.Inf(1)
	for axis := range 3 {
		if low[axis] > high[axis] {
			return 0, -1, false
		}
		if math.Abs(d[axis]) < 1e-10 {
			if o[axis] < low[axis] || o[axis] > high[axis] {
				return 0, -1, false
			}
			continue
		}
		a, b := (low[axis]-o[axis])/d[axis], (high[axis]-o[axis])/d[axis]
		entry = max(entry, min(a, b))
		exit = min(exit, max(a, b))
	}
	return entry, exit, entry <= exit && exit >= 0
}

// Independent 3D ray/AABB slab intersection oracle matching the perspective/orthographic camera model.
// Uses float64 inverse projection, unit-length ray direction, and per-column screen-precision world
// tolerances so boundary ambiguity is detected accurately on both parallel and perspective rays
// without distant grazing boxes masking a clear foreground hit.
func refRayPick(p Projection, heights *[168]float32, x, y float32) (cell int, nearEdge bool) {
	sx := (float64(x) - float64(p.CenterX)) / float64(p.Fit)
	sy := (float64(y) - float64(p.CenterY)) / float64(p.Fit)
	world := func(rx, ry, depth float64) Vec {
		rz := ry*p.SinP + depth*p.CosP
		return Vec{
			X: rx*p.CosY + rz*p.SinY + float64(p.Camera.X),
			Y: -ry*p.CosP + depth*p.SinP + float64(p.Camera.Y),
			Z: -rx*p.SinY + rz*p.CosY + float64(p.Camera.Z),
		}
	}
	var origin, dir Vec
	if math.Abs(p.CosP) < 1e-7 {
		origin = world(sx, sy, 1000)
		pt := world(sx, sy, 999)
		dir = Vec{pt.X - origin.X, pt.Y - origin.Y, pt.Z - origin.Z}
	} else {
		focal := 90 * (1 + 0.65*p.CosP) / p.CosP
		origin = world(0, 0, focal)
		pt := world(sx, sy, 0)
		dir = Vec{pt.X - origin.X, pt.Y - origin.Y, pt.Z - origin.Z}
	}
	dLen := math.Sqrt(dir.X*dir.X + dir.Y*dir.Y + dir.Z*dir.Z)
	if dLen == 0 || !refFinite64(dLen) {
		return -1, true
	}
	o := [3]float64{origin.X, origin.Y, origin.Z}
	d := [3]float64{dir.X / dLen, dir.Y / dLen, dir.Z / dLen}

	type paddedCandidate struct {
		cell     int
		padEntry float64
		tol      float64
	}
	var padded [168]paddedCandidate
	paddedCount := 0
	bestEntry := math.Inf(1)
	bestCell := -1
	bestShrunk := false

	for i, hf := range heights {
		if !refFinite32(hf) {
			hf = 0
		}
		cx, cz := float64(i%24)-11.5, float64(i/24)-3
		h64 := float64(hf)
		low := [3]float64{cx - Half, min(0, h64), cz - Half}
		high := [3]float64{cx + Half, max(0, h64), cz + Half}

		// Convert a 2e-3 DIP screen-space margin into world units at this column's depth.
		rz0 := (cx-float64(p.Camera.X))*p.SinY + (cz-float64(p.Camera.Z))*p.CosY
		depth := rz0*p.CosP + (h64*0.5-float64(p.Camera.Y))*p.SinP
		perspective := 1 + 0.65*p.CosP
		denom := max(1e-3, perspective-depth/90*p.CosP)
		pxPerWorld := float64(p.Fit) * perspective / denom
		tol := max(2e-3/pxPerWorld, 1e-5)

		padLow := [3]float64{low[0] - tol, low[1] - tol, low[2] - tol}
		padHigh := [3]float64{high[0] + tol, high[1] + tol, high[2] + tol}
		padEntry, _, padHit := rayBoxSlab(o, d, padLow, padHigh)
		if !padHit {
			continue
		}

		shrunkLow := [3]float64{low[0] + tol, low[1] + tol, low[2] + tol}
		shrunkHigh := [3]float64{high[0] - tol, high[1] - tol, high[2] - tol}
		_, _, shrunkHit := rayBoxSlab(o, d, shrunkLow, shrunkHigh)

		padded[paddedCount] = paddedCandidate{cell: i, padEntry: padEntry, tol: tol}
		paddedCount++

		if entry, _, hit := rayBoxSlab(o, d, low, high); hit && entry < bestEntry {
			bestCell, bestEntry, bestShrunk = i, entry, shrunkHit
		}
	}

	if bestCell >= 0 && !bestShrunk {
		return bestCell, true
	}
	for _, cand := range padded[:paddedCount] {
		if cand.cell == bestCell {
			continue
		}
		if cand.padEntry <= bestEntry+cand.tol {
			return bestCell, true
		}
	}
	return bestCell, false
}

func FuzzProjectionSceneAndPick(f *testing.F) {
	nan32, inf32, ninf32 := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	f.Add(float32(-0.48), float32(0.78), float32(1), float32(0), float32(0), float32(0), float32(800), float32(340), float32(400), float32(170), []byte{10, 40, 80, 120}, false)
	f.Add(float32(0), float32(math.Pi/2), float32(1.5), float32(3.5), float32(2), float32(-1), float32(600), float32(320), float32(300), float32(160), []byte{20, 60, 100}, false)
	f.Add(float32(math.Pi), float32(0.3), float32(2.5), float32(11.5), float32(4), float32(3), float32(390), float32(280), float32(120), float32(95), []byte{5, 25, 90, 180}, false)
	f.Add(nan32, inf32, nan32, inf32, ninf32, nan32, nan32, inf32, nan32, inf32, []byte{251, 252, 253}, false)
	f.Add(float32(0), float32(0.78), float32(1), float32(0), float32(0), float32(0), float32(800), float32(420), float32(400), float32(210), []byte{254, 10, 20}, false)
	f.Add(float32(0), float32(0), float32(1), float32(0), float32(0), float32(0), float32(0), float32(-10), float32(10), float32(10), []byte{}, true)
	f.Add(float32(1), float32(0.5), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(0), float32(0), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(0), float32(0), []byte{100}, false)
	// Top-view projected boundary edge, clear interior cell hit, clear exterior near-edge miss,
	// clear far gap, and near-top perspective boundary.
	f.Add(float32(0), float32(math.Pi/2), float32(1), float32(0), float32(0), float32(0), float32(800), float32(420), float32(159.00166), float32(119.00001), []byte{50}, false)
	f.Add(float32(0), float32(math.Pi/2), float32(1), float32(0), float32(0), float32(0), float32(800), float32(420), float32(159.01166), float32(119.01001), []byte{50}, false)
	f.Add(float32(0), float32(math.Pi/2), float32(1), float32(0), float32(0), float32(0), float32(800), float32(420), float32(158.99165), float32(119.01001), []byte{50}, false)
	f.Add(float32(0), float32(math.Pi/2), float32(1), float32(0), float32(0), float32(0), float32(800), float32(420), float32(20), float32(20), []byte{50}, false)
	f.Add(float32(0), float32(1.5707), float32(1), float32(0), float32(0), float32(0), float32(1400), float32(900), float32(39.043335), float32(283.98962), []byte{50}, false)

	f.Fuzz(func(t *testing.T, yaw, pitch, zoom, camX, camY, camZ, width, height, pickX, pickY float32, rawH []byte, useNil bool) {
		cam := Camera{Yaw: yaw, Pitch: pitch, Zoom: zoom, X: camX, Y: camY, Z: camZ}
		p := NewProjection(cam, width, height)

		// 1. NewProjection must always produce finite geometry fields and Fit >= 1.
		for name, v := range map[string]float32{
			"Width": p.Width, "Height": p.Height, "Fit": p.Fit,
			"CenterX": p.CenterX, "CenterY": p.CenterY,
		} {
			if !refFinite32(v) {
				t.Fatalf("NewProjection(%+v, %v, %v) non-finite %s=%v", cam, width, height, name, v)
			}
		}
		if p.Fit < 1 {
			t.Fatalf("NewProjection Fit=%v < 1", p.Fit)
		}
		if !refFinite64(p.SinY) || !refFinite64(p.CosY) || !refFinite64(p.SinP) || !refFinite64(p.CosP) {
			t.Fatalf("NewProjection non-finite trig: sinY=%v cosY=%v sinP=%v cosP=%v", p.SinY, p.CosY, p.SinP, p.CosP)
		}

		// Point must never return NaN/Inf even at extreme coordinates or singularities.
		for _, v := range []Vec{
			{0, 0, 0},
			{1, 0, 148.5},
			{1, 0, 200},
			{float64(pickX), float64(pickY), float64(camZ)},
		} {
			pt := p.Point(v)
			if !refFinite32(pt.X) || !refFinite32(pt.Y) {
				t.Fatalf("Point(%+v) returned non-finite %+v on projection %+v", v, pt, p)
			}
		}

		var heightsPtr *[168]float32
		var heights [168]float32
		if !useNil {
			heights = decodeHeights(rawH)
			heightsPtr = &heights
		}

		// 2. FitHeights safety and finiteness.
		pFit := p
		pFit.FitHeights(heightsPtr)
		if !refFinite32(pFit.Fit) || pFit.Fit <= 0 || !refFinite32(pFit.CenterX) || !refFinite32(pFit.CenterY) {
			t.Fatalf("FitHeights corrupted projection: %+v", pFit)
		}
		var nilProj *Projection
		nilProj.FitHeights(heightsPtr)

		// 3. Scene output invariants + dst reuse parity.
		faces := Scene(nil, pFit, heightsPtr)
		reused := Scene(make([]Face, 3, 16), pFit, heightsPtr)
		if len(faces) != len(reused) {
			t.Fatalf("Scene dst reuse len mismatch: %d vs %d", len(faces), len(reused))
		}
		if heightsPtr == nil {
			if len(faces) != 0 {
				t.Fatalf("Scene(nil heights) returned %d faces, want 0", len(faces))
			}
		}
		present := make(map[int]bool, len(faces))
		for i, fc := range faces {
			if fc != reused[i] {
				t.Fatalf("Scene dst reuse mismatch at %d: %+v vs %+v", i, fc, reused[i])
			}
			if fc.Cell < 0 || fc.Cell >= 168 || fc.Side < 0 || fc.Side > 4 || fc.Top != (fc.Side == 4) {
				t.Fatalf("Scene emitted invalid face metadata: %+v", fc)
			}
			if !refFinite32(fc.Shade) || fc.Shade <= 0 || fc.Shade > 1 {
				t.Fatalf("Scene emitted invalid shade: %+v", fc)
			}
			for j, pt := range fc.Points {
				if !refFinite32(pt.X) || !refFinite32(pt.Y) {
					t.Fatalf("Scene face %d vertex %d non-finite: %+v", i, j, fc)
				}
			}
			present[fc.Cell] = true
		}

		// 4. Pick safety on arbitrary coordinates and poisoned NaN/Inf faces.
		gotPick := Pick(faces, pickX, pickY)
		if !refFinite32(pickX) || !refFinite32(pickY) {
			if gotPick != -1 {
				t.Fatalf("Pick non-finite (%v,%v) = %d, want -1", pickX, pickY, gotPick)
			}
		} else if gotPick != -1 && !present[gotPick] {
			t.Fatalf("Pick returned cell %d absent from faces", gotPick)
		}
		poisonFaces := []Face{
			{Cell: 7, Points: [4]Point{{float32(math.NaN()), 0}, {10, 0}, {10, 10}, {0, 10}}},
			{Cell: 8, Points: [4]Point{{float32(math.Inf(1)), 0}, {10, 0}, {10, 10}, {0, 10}}},
		}
		if gotPoison := Pick(poisonFaces, 5, 5); gotPoison != -1 {
			t.Fatalf("Pick matched non-finite face: cell=%d, want -1", gotPoison)
		}

		// 5. Independent ray/AABB oracle on well-conditioned above-ground scenes.
		if !useNil &&
			refFinite32(yaw) && math.Abs(float64(yaw)) <= 10 &&
			refFinite32(pitch) && pitch >= 0.2 && pitch <= math.Pi/2 &&
			refFinite32(zoom) && zoom >= 0.5 && zoom <= 3 &&
			refFinite32(camX) && math.Abs(float64(camX)) <= 12 &&
			refFinite32(camY) && math.Abs(float64(camY)) <= 8 &&
			refFinite32(camZ) && math.Abs(float64(camZ)) <= 6 &&
			refFinite32(width) && width >= 180 && width <= 1400 &&
			refFinite32(height) && height >= 160 && height <= 900 &&
			refFinite32(pickX) && pickX >= 0 && pickX <= width &&
			refFinite32(pickY) && pickY >= 0 && pickY <= height {
			var cleanH [168]float32
			for i := range cleanH {
				b := byte(i)
				if len(rawH) > 0 {
					b = rawH[i%len(rawH)]
				}
				cleanH[i] = 0.05 + float32(b%100)*0.08
			}
			pRay := NewProjection(cam, width, height)
			pRay.FitHeights(&cleanH)
			rayFaces := Scene(nil, pRay, &cleanH)
			wantCell, nearEdge := refRayPick(pRay, &cleanH, pickX, pickY)
			if !nearEdge {
				if gotCell := Pick(rayFaces, pickX, pickY); gotCell != wantCell {
					t.Fatalf("ray oracle mismatch at (%v,%v) cam=%+v: Pick=%d want=%d",
						pickX, pickY, cam, gotCell, wantCell)
				}
			}
		}
	})
}

func TestRefRayPickTopViewUnambiguousHitAndMiss(t *testing.T) {
	var cleanH [168]float32
	for i := range cleanH {
		cleanH[i] = 0.05 + float32(50%100)*0.08
	}
	pTop := NewProjection(Camera{Pitch: math.Pi / 2, Zoom: 1}, 800, 420)
	pTop.FitHeights(&cleanH)
	topFaces := Scene(nil, pTop, &cleanH)

	for _, tc := range []struct {
		name     string
		x, y     float32
		wantCell int
		wantEdge bool
	}{
		{"clear-interior", 159.01166, 119.01001, 4, false},
		{"clear-exterior", 158.99165, 119.01001, -1, false},
		{"projected-edge", 159.00166, 119.00001, 4, true},
	} {
		wantCell, nearEdge := refRayPick(pTop, &cleanH, tc.x, tc.y)
		gotCell := Pick(topFaces, tc.x, tc.y)
		if nearEdge != tc.wantEdge {
			t.Errorf("%s (%g,%g): nearEdge=%v, want %v (ref=%d pick=%d)", tc.name, tc.x, tc.y, nearEdge, tc.wantEdge, wantCell, gotCell)
		}
		if gotCell != tc.wantCell || wantCell != tc.wantCell {
			t.Errorf("%s (%g,%g): Pick=%d ref=%d, want %d", tc.name, tc.x, tc.y, gotCell, wantCell, tc.wantCell)
		}
	}

	pNearTop := NewProjection(Camera{Pitch: 1.5707, Zoom: 1}, 1400, 900)
	pNearTop.FitHeights(&cleanH)
	nearFaces := Scene(nil, pNearTop, &cleanH)
	wantCell, nearEdge := refRayPick(pNearTop, &cleanH, 39.043335, 283.98962)
	if !nearEdge {
		if gotCell := Pick(nearFaces, 39.043335, 283.98962); gotCell != wantCell {
			t.Errorf("near-top perspective boundary: Pick=%d, want %d", gotCell, wantCell)
		}
	}
}

func FuzzLayoutAnnotations(f *testing.F) {
	nan32, inf32, ninf32 := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	f.Add(float32(-0.48), float32(0.78), float32(1.55), float32(3.5), float32(4.8), float32(-1), float32(814), float32(420), float32(45), float32(23), float32(56), float32(23), float32(194), float32(33), float32(24), float32(17), 2*24+15, []byte{10, 40, 200}, false)
	f.Add(float32(math.Pi), float32(1.03), float32(1.55), float32(3.5), float32(4.8), float32(-1), float32(814), float32(420), float32(124), float32(23), float32(56), float32(23), float32(194), float32(33), float32(32), float32(17), 0, []byte{1, 2, 3}, false)
	f.Add(float32(-2.4), float32(math.Pi/2), float32(3), float32(11.5), float32(0), float32(3), float32(300), float32(280), float32(38), float32(20), float32(56), float32(20), float32(190), float32(48), float32(24), float32(16), -1, []byte{50}, false)
	f.Add(nan32, inf32, nan32, inf32, ninf32, nan32, nan32, inf32, nan32, inf32, ninf32, float32(-10), float32(0), nan32, float32(-5), float32(0), 50, []byte{251, 252, 253, 254}, false)
	f.Add(float32(0), float32(0.78), float32(1), float32(0), float32(0), float32(0), float32(800), float32(420), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), 10, []byte{20}, true)
	f.Add(float32(0.6), float32(0.3), float32(1), float32(0), float32(0), float32(0), float32(10), float32(10), float32(200), float32(100), float32(200), float32(100), float32(300), float32(200), float32(50), float32(30), 167, []byte{254, 255}, false)
	f.Add(float32(0), float32(math.Pi/2), float32(1e8), float32(0), float32(0), float32(0), float32(800), float32(420), float32(45), float32(23), float32(56), float32(23), float32(194), float32(33), float32(24), float32(17), 84, []byte{50}, false)

	f.Fuzz(func(t *testing.T, yaw, pitch, zoom, camX, camY, camZ, width, height, dayW, dayH, hourW, hourH, readW, readH, tickW, tickH float32, rawCell int, rawH []byte, useNil bool) {
		cam := Camera{Yaw: yaw, Pitch: pitch, Zoom: zoom, X: camX, Y: camY, Z: camZ}
		p := NewProjection(cam, width, height)
		var heightsPtr *[168]float32
		var heights [168]float32
		if !useNil {
			heights = decodeHeights(rawH)
			heightsPtr = &heights
			p.FitHeights(heightsPtr)
		}

		// Map cell across [-2, 169] while preserving raw extreme values on some seeds.
		cell := rawCell
		if rawCell > 200 || rawCell < -10 {
			cell = rawCell % 172
			if cell < 0 {
				cell += 172
			}
			cell -= 2
		}

		metrics := AnnotationMetrics{
			Day:     Size{dayW, dayH},
			Hour:    Size{hourW, hourH},
			Readout: Size{readW, readH},
		}
		for i := range metrics.Days {
			metrics.Days[i] = Size{tickW, tickH}
		}
		for i := range metrics.Hours {
			metrics.Hours[i] = Size{tickW, tickH}
		}

		layout := LayoutAnnotations(p, heightsPtr, metrics, cell)
		// Determinism check.
		if again := LayoutAnnotations(p, heightsPtr, metrics, cell); again != layout {
			t.Fatalf("LayoutAnnotations non-deterministic: %+v vs %+v", layout, again)
		}

		active := heightsPtr != nil && cell >= 0 && cell < 168
		if !active {
			if layout.Day != (Rect{}) || layout.Hour != (Rect{}) || layout.Readout != (Rect{}) {
				t.Fatalf("inactive LayoutAnnotations retained active badges: %+v", layout)
			}
		} else {
			if layout.Days[cell/24] != (Rect{}) {
				t.Fatalf("active day %d duplicated as tick: %+v", cell/24, layout.Days[cell/24])
			}
			if cell%3 == 0 && layout.Hours[(cell%24)/3] != (Rect{}) {
				t.Fatalf("active hour %d duplicated as tick: %+v", cell%24, layout.Hours[(cell%24)/3])
			}
		}

		// Every emitted rectangle must be finite with non-negative dimensions.
		checkRect := func(name string, r Rect) {
			if !refFiniteRect(r) {
				t.Fatalf("LayoutAnnotations non-finite %s: %+v", name, r)
			}
			if r.W < 0 || r.H < 0 {
				t.Fatalf("LayoutAnnotations negative size %s: %+v", name, r)
			}
		}
		checkRect("Day", layout.Day)
		checkRect("Hour", layout.Hour)
		checkRect("Readout", layout.Readout)
		for i, r := range layout.Days {
			checkRect("Days", r)
			if r != (Rect{}) && (r.W <= 0 || r.H <= 0) {
				t.Fatalf("LayoutAnnotations Days[%d] non-zero rect with zero dimension: %+v", i, r)
			}
		}
		for i, r := range layout.Hours {
			checkRect("Hours", r)
			if r != (Rect{}) && (r.W <= 0 || r.H <= 0) {
				t.Fatalf("LayoutAnnotations Hours[%d] non-zero rect with zero dimension: %+v", i, r)
			}
		}

		// Viewport containment when area is a moderate finite rectangle.
		areaW, areaH := max(float32(1), p.Width-16), max(float32(1), p.Height-16)
		if refFinite32(areaW) && refFinite32(areaH) && areaW <= 1e5 && areaH <= 1e5 {
			const tol = 1e-2
			checkInside := func(name string, r Rect) {
				if r == (Rect{}) {
					return
				}
				if r.X < 8-tol || r.Y < 8-tol || r.X+r.W > 8+areaW+tol || r.Y+r.H > 8+areaH+tol {
					t.Fatalf("LayoutAnnotations %s=%+v escaped area [8..%g]x[8..%g]", name, r, 8+areaW, 8+areaH)
				}
			}
			checkInside("Day", layout.Day)
			checkInside("Hour", layout.Hour)
			checkInside("Readout", layout.Readout)
			for _, r := range layout.Days {
				checkInside("Days", r)
			}
			for _, r := range layout.Hours {
				checkInside("Hours", r)
			}
		}

		// Tick clearance contract: visible ticks must not collide with active badges or each other.
		type tickRec struct {
			pill  Rect
			inset bool
			day   bool
		}
		var ticks []tickRec
		pillOf := func(r Rect, inset bool) Rect {
			if !inset {
				return r
			}
			return Rect{X: r.X - 2, Y: r.Y, W: r.W + 4, H: r.H}
		}
		for i, r := range layout.Days {
			if r != (Rect{}) {
				ticks = append(ticks, tickRec{pillOf(r, layout.InsetDays[i]), layout.InsetDays[i], true})
			}
		}
		for i, r := range layout.Hours {
			if r != (Rect{}) {
				ticks = append(ticks, tickRec{pillOf(r, layout.InsetHours[i]), layout.InsetHours[i], false})
			}
		}
		// Independent overlap check (without calling unexported overlap).
		rectsOverlapGap := func(a, b Rect, gap float32) bool {
			if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
				return false
			}
			// Guard precision for huge coordinates.
			if math.Abs(float64(a.X)) > 1e5 || math.Abs(float64(b.X)) > 1e5 || math.Abs(float64(a.Y)) > 1e5 || math.Abs(float64(b.Y)) > 1e5 {
				return false
			}
			const eps = 1e-3
			return float64(a.X)+float64(a.W)+float64(gap) > float64(b.X)+eps &&
				float64(b.X)+float64(b.W)+float64(gap) > float64(a.X)+eps &&
				float64(a.Y)+float64(a.H)+float64(gap) > float64(b.Y)+eps &&
				float64(b.Y)+float64(b.H)+float64(gap) > float64(a.Y)+eps
		}
		for i, tk := range ticks {
			for _, badge := range []Rect{layout.Day, layout.Hour, layout.Readout} {
				if rectsOverlapGap(tk.pill, badge, 4) {
					t.Fatalf("tick pill %+v collided with active badge %+v", tk.pill, badge)
				}
			}
			for _, prev := range ticks[:i] {
				gap := float32(4)
				if tk.inset && prev.inset && tk.day != prev.day {
					gap = 8
				}
				if rectsOverlapGap(tk.pill, prev.pill, gap) {
					t.Fatalf("tick pills %+v and %+v violated gap %g", tk.pill, prev.pill, gap)
				}
			}
		}
	})
}
