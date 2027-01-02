package backdropcore

import (
	"math"
	"testing"
	"time"
)

func refNormalizeExitStyle(style ExitStyle) ExitStyle {
	if style == ExitZoomFade || style == ExitSweep {
		return style
	}
	return ExitRipple
}

func refNormalizeExitDuration(d time.Duration) time.Duration {
	if d <= 0 {
		return DefaultExitDuration
	}
	if d < MinExitDuration {
		return MinExitDuration
	}
	if d > MaxExitDuration {
		return MaxExitDuration
	}
	return d
}

func FuzzExitChoreography(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	tiny := float32(math.SmallestNonzeroFloat32)

	f.Add("ripple", int64(340e6), int64(100e6), int64(250e6), float32(0.35), float32(800), float32(600), float32(0.5), float32(0.48), float32(200), float32(150))
	f.Add("zoom-fade", int64(0), int64(-10e6), int64(500e6), float32(0.5), float32(640), float32(480), float32(0), float32(0), float32(320), float32(240))
	f.Add("sweep", int64(1200e6), int64(0), int64(1200e6), float32(0.01), float32(400), tiny, float32(0.5), float32(0.5), float32(100), float32(0))
	f.Add("ripple", int64(120e6), int64(1), int64(math.MaxInt64), float32(0.01), float32(1e-42), float32(1e-42), float32(0.5), float32(0.5), float32(0), float32(0))
	f.Add("ripple", int64(340e6), int64(10), int64(20), float32(0.2), float32(1e38), float32(1e38), float32(0.5), float32(0.48), float32(-3e38), float32(0))
	f.Add("ripple", int64(340e6), int64(10), int64(20), float32(0.5), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(1), float32(1), float32(0), float32(0))
	f.Add("unknown", int64(math.MinInt64), int64(math.MinInt64), int64(math.MaxInt64), nan, posInf, negInf, nan, posInf, negInf, nan)
	f.Add("", int64(-1), int64(50e6), int64(50e6), float32(-0.5), float32(0), float32(-10), float32(-0.1), float32(1.1), float32(10), float32(20))

	f.Fuzz(func(t *testing.T, styleRaw string, durNs, dt1Ns, dt2Ns int64, progress, width, height, ox, oy, px, py float32) {
		style := ExitStyle(styleRaw)
		normStyle := NormalizeExitStyle(style)
		if normStyle != refNormalizeExitStyle(style) {
			t.Fatalf("NormalizeExitStyle(%q) = %q, want %q", style, normStyle, refNormalizeExitStyle(style))
		}
		if NormalizeExitStyle(normStyle) != normStyle {
			t.Fatalf("NormalizeExitStyle not idempotent for %q", normStyle)
		}

		dur := time.Duration(durNs)
		normDur := NormalizeExitDuration(dur)
		if normDur != refNormalizeExitDuration(dur) {
			t.Fatalf("NormalizeExitDuration(%v) = %v, want %v", dur, normDur, refNormalizeExitDuration(dur))
		}
		if NormalizeExitDuration(normDur) != normDur {
			t.Fatalf("NormalizeExitDuration not idempotent for %v", normDur)
		}

		nox, noy := NormalizeExitOrigin(ox, oy)
		if !isFinite32(nox) || nox <= 0 || nox > 1 || !isFinite32(noy) || noy <= 0 || noy > 1 {
			t.Fatalf("NormalizeExitOrigin(%v, %v) = (%v, %v) out of (0,1]", ox, oy, nox, noy)
		}
		nox2, noy2 := NormalizeExitOrigin(nox, noy)
		if nox2 != nox || noy2 != noy {
			t.Fatalf("NormalizeExitOrigin not idempotent: (%v,%v) -> (%v,%v)", nox, noy, nox2, noy2)
		}

		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		t1 := base.Add(time.Duration(dt1Ns))
		t2 := base.Add(time.Duration(dt2Ns))
		p1 := ExitProgress(base, t1, dur)
		p2 := ExitProgress(base, t2, dur)
		for _, p := range []float32{p1, p2} {
			if !isFinite32(p) || p < 0 || p > 1 {
				t.Fatalf("ExitProgress out of [0,1]: %v (dur=%v)", p, dur)
			}
		}
		if dur <= 0 {
			if p1 != 1 || p2 != 1 {
				t.Fatalf("non-positive duration %v gave progress (%v, %v), want 1", dur, p1, p2)
			}
		} else {
			if dt1Ns <= dt2Ns && p1 > p2 {
				t.Fatalf("ExitProgress regressed: dt1=%d -> %v, dt2=%d -> %v (dur=%v)", dt1Ns, p1, dt2Ns, p2, dur)
			}
			if got := ExitProgress(base, base, dur); got != 0 {
				t.Fatalf("ExitProgress at start = %v, want 0", got)
			}
			if got := ExitProgress(base, base.Add(dur), dur); got != 1 {
				t.Fatalf("ExitProgress at dur = %v, want 1", got)
			}
		}

		scale := ExitCanvasScale(style, progress)
		if !isFinite32(scale) || scale < 1 || scale > ZoomFadeMaxScale+1e-6 {
			t.Fatalf("ExitCanvasScale(%q, %v) out of [1, %v]: %v", style, progress, ZoomFadeMaxScale, scale)
		}
		if normStyle != ExitZoomFade {
			if scale != 1 {
				t.Fatalf("non-zoom style %q scale = %v, want 1", normStyle, scale)
			}
		} else {
			var wantP float64
			if isFinite32(progress) && progress > 0 {
				wantP = min(1, float64(progress))
			}
			eased := 1 - math.Pow(1-wantP, 3)
			wantScale := 1 + float64(ZoomFadeMaxScale-1)*eased
			if math.Abs(float64(scale)-wantScale) > 1e-5 {
				t.Fatalf("ExitCanvasScale(zoom-fade, %v) = %v, want %v", progress, scale, wantScale)
			}
		}

		frame := NewExitFrame(style, progress, width, height, ox, oy)
		sample := frame.Sample(px, py)
		checkSample := func(label string, s ExitSample) {
			t.Helper()
			if !isFinite32(s.SeamAlpha) || s.SeamAlpha < 0 || s.SeamAlpha > 1 {
				t.Fatalf("%s invalid SeamAlpha: %+v", label, s)
			}
			if !isFinite32(s.RimGlow) || s.RimGlow < 0 || s.RimGlow > 1 {
				t.Fatalf("%s invalid RimGlow: %+v", label, s)
			}
		}
		checkSample("primary", sample)

		validDims := isPosFinite32(width) && isPosFinite32(height)
		validPoint := isFinite32(px) && isFinite32(py)
		if !validDims || !isFinite32(progress) || !validPoint {
			if sample != (ExitSample{}) {
				t.Fatalf("invalid input (%q, p=%v, w=%v, h=%v, pt=(%v,%v)) produced non-zero sample %+v",
					style, progress, width, height, px, py, sample)
			}
			return
		}

		if progress <= 0 {
			if sample != (ExitSample{SeamAlpha: 1, RimGlow: 0}) {
				t.Fatalf("p<=0 sample = %+v, want {1, 0}", sample)
			}
		} else if progress >= 1 {
			if sample != (ExitSample{SeamAlpha: 0, RimGlow: 0}) {
				t.Fatalf("p>=1 sample = %+v, want {0, 0}", sample)
			}
		} else {
			switch normStyle {
			case ExitZoomFade:
				if sample.RimGlow != 0 {
					t.Fatalf("ExitZoomFade emitted non-zero RimGlow: %+v", sample)
				}
				other := frame.Sample(0, 0)
				if sample != other {
					t.Fatalf("ExitZoomFade not spatially uniform: (%v,%v)=%+v vs (0,0)=%+v", px, py, sample, other)
				}
			case ExitSweep:
				if sample.RimGlow > 0.38+1e-5 {
					t.Fatalf("ExitSweep RimGlow %v exceeded 0.38", sample.RimGlow)
				}
				sameRow := frame.Sample(0, py)
				if sample != sameRow {
					t.Fatalf("ExitSweep varied with X: (%v,%v)=%+v vs (0,%v)=%+v", px, py, sample, py, sameRow)
				}
			}
		}

		// Monotonic non-increasing SeamAlpha across progress and non-collapsed
		// early-frame visibility, including for subnormal container dimensions.
		early := NewExitFrame(normStyle, 0.01, width, height, ox, oy)
		mid := NewExitFrame(normStyle, 0.5, width, height, ox, oy)
		late := NewExitFrame(normStyle, 0.9, width, height, ox, oy)
		s01, s50, s90 := early.Sample(px, py), mid.Sample(px, py), late.Sample(px, py)
		checkSample("p=0.01", s01)
		checkSample("p=0.50", s50)
		checkSample("p=0.90", s90)
		if s50.SeamAlpha > s01.SeamAlpha+1e-5 || s90.SeamAlpha > s50.SeamAlpha+1e-5 {
			t.Fatalf("%s SeamAlpha increased with progress at (%v,%v) in %vx%v: p01=%+v p50=%+v p90=%+v",
				normStyle, px, py, width, height, s01, s50, s90)
		}
		// At p=0.01, the bottom-most/origin-opposite point must still be strongly
		// visible (>0.9), guarding against 1/height or 1/maxDist overflow to +Inf.
		switch normStyle {
		case ExitSweep:
			top := early.Sample(0, 0)
			bot := early.Sample(0, height)
			if top.SeamAlpha < 0.9 || bot.SeamAlpha < 0.9 {
				t.Fatalf("ExitSweep p=0.01 collapsed on %vx%v: top=%+v bot=%+v", width, height, top, bot)
			}
		case ExitRipple:
			farX := float32(0)
			if nox <= 0.5 {
				farX = width
			}
			farY := float32(0)
			if noy <= 0.5 {
				farY = height
			}
			far := early.Sample(farX, farY)
			if far.SeamAlpha < 0.9 {
				t.Fatalf("ExitRipple p=0.01 far corner (%v,%v) collapsed on %vx%v: %+v", farX, farY, width, height, far)
			}
			// Central radial symmetry around the normalized origin on moderate coordinates.
			if width >= 1 && width <= 1e5 && height >= 1 && height <= 1e5 &&
				math.Abs(float64(px)) <= 1e5 && math.Abs(float64(py)) <= 1e5 &&
				progress > 0 && progress < 1 {
				oxPx := nox * width
				oyPx := noy * height
				mir := frame.Sample(2*oxPx-px, 2*oyPx-py)
				if math.Abs(float64(mir.SeamAlpha-sample.SeamAlpha)) > 1e-3 ||
					math.Abs(float64(mir.RimGlow-sample.RimGlow)) > 1e-3 {
					t.Fatalf("ExitRipple symmetry mismatch: pt=(%v,%v)=%+v mirror=%+v", px, py, sample, mir)
				}
			}
		}
	})
}

func FuzzHexGeometryAndHitTest(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	f.Add(float32(72), float32(3), int64(1e9), false, 2, 3, float32(800), float32(600), float32(50), float32(40), float32(300), float32(250), float32(120), float32(90), float32(36))
	f.Add(float32(28), float32(1), int64(150e6), true, -5, -7, float32(4000), float32(10000), float32(200), float32(3000), float32(400), float32(300), float32(250), float32(3100), float32(14))
	f.Add(float32(160), float32(16), int64(4e9), false, 0, 0, float32(100), float32(100), float32(-20), float32(-20), float32(150), float32(150), float32(50), float32(50), float32(math.MaxFloat32))
	f.Add(nan, posInf, int64(-100), false, math.MaxInt, math.MinInt, nan, negInf, posInf, nan, float32(0), float32(-5), nan, posInf, nan)
	f.Add(float32(72), float32(8), int64(1e9), false, -1, -1, float32(600), float32(400), float32(0), float32(0), float32(600), float32(400), float32(3e38), float32(3e38), float32(1e38))
	f.Add(float32(72), float32(3), int64(1e9), false, 1, 1, float32(1e-42), float32(1e-42), float32(0), float32(0), float32(1e-42), float32(1e-42), float32(5e-43), float32(5e-43), float32(math.SmallestNonzeroFloat32))

	f.Fuzz(func(t *testing.T, cellSize, cellGap float32, fadeNs int64, noEdgeFade bool, row, col int, width, height, clipX, clipY, clipW, clipH, px, py, apothem float32) {
		rawSpec := HexSpec{
			CellSize:     cellSize,
			CellGap:      cellGap,
			NoEdgeFade:   noEdgeFade,
			FadeDuration: time.Duration(fadeNs),
		}
		spec := NormalizeSpec(rawSpec)
		if !isPosFinite32(spec.CellSize) || spec.CellSize < MinCellSize || spec.CellSize > MaxCellSize {
			t.Fatalf("NormalizeSpec CellSize out of range: %+v", spec)
		}
		if !isPosFinite32(spec.CellGap) || spec.CellGap < MinCellGap || spec.CellGap > MaxCellGap {
			t.Fatalf("NormalizeSpec CellGap out of range: %+v", spec)
		}
		if spec.FadeDuration < MinFadeDuration || spec.FadeDuration > MaxFadeDuration {
			t.Fatalf("NormalizeSpec FadeDuration out of range: %+v", spec)
		}
		if spec.NoEdgeFade != noEdgeFade {
			t.Fatalf("NormalizeSpec dropped NoEdgeFade flag")
		}
		if again := NormalizeSpec(spec); again != spec {
			t.Fatalf("NormalizeSpec not idempotent: %+v -> %+v", spec, again)
		}

		m := ComputeMetrics(rawSpec)
		for _, v := range []float32{
			m.CellSize, m.CellGap, m.PitchX, m.PitchY,
			m.PitchHalfWidth, m.PitchRadius, m.SeamWidth,
			m.HalfWidth, m.Radius, m.RimWidth,
		} {
			if !isPosFinite32(v) {
				t.Fatalf("ComputeMetrics produced non-positive/non-finite field: %+v", m)
			}
		}
		// Independent algebraic oracle for derived honeycomb lattice geometry.
		wantPitchX := float64(spec.CellSize) + float64(spec.CellGap)
		wantPitchR := wantPitchX / math.Sqrt(3)
		wantPitchY := 1.5 * wantPitchR
		if math.Abs(float64(m.PitchX)-wantPitchX) > 1e-4 ||
			math.Abs(float64(m.PitchHalfWidth)-wantPitchX*0.5) > 1e-4 ||
			math.Abs(float64(m.PitchRadius)-wantPitchR) > 1e-4 ||
			math.Abs(float64(m.PitchY)-wantPitchY) > 1e-4 {
			t.Fatalf("ComputeMetrics lattice mismatch: %+v", m)
		}
		if m.SeamWidth < 1 || m.SeamWidth > 6 || m.RimWidth < 1.2-1e-5 || m.RimWidth > 2+1e-5 {
			t.Fatalf("ComputeMetrics stroke widths out of range: %+v", m)
		}
		if m.HalfWidth >= m.PitchHalfWidth || m.Radius >= m.PitchRadius {
			t.Fatalf("inner tile radii must be strictly smaller than pitch radii: %+v", m)
		}

		// HexVerticesForApothem must always emit finite coordinates for all inputs.
		verts := HexVerticesForApothem(px, py, apothem)
		for i, v := range verts {
			if !isFinite32(v[0]) || !isFinite32(v[1]) {
				t.Fatalf("HexVerticesForApothem(%v,%v,%v)[%d] non-finite: %v", px, py, apothem, i, v)
			}
		}
		// Regular hexagon geometric oracle on moderate finite inputs.
		if isFinite32(px) && isFinite32(py) && math.Abs(float64(px)) <= 1e5 && math.Abs(float64(py)) <= 1e5 &&
			isPosFinite32(apothem) && apothem >= 1e-2 && apothem <= 1e5 {
			wantR := float64(apothem) * 2 / math.Sqrt(3)
			coordScale := max(1.0, math.Abs(float64(px)), math.Abs(float64(py)), wantR)
			ulp := float64(math.Nextafter32(float32(coordScale), float32(math.Inf(1))) - float32(coordScale))
			tol := max(1e-3, 4*ulp+wantR*1e-4)
			for i := range 6 {
				dist := math.Hypot(float64(verts[i][0])-float64(px), float64(verts[i][1])-float64(py))
				if math.Abs(dist-wantR) > tol {
					t.Fatalf("vertex %d dist=%v want %v (center=(%v,%v) apothem=%v)", i, dist, wantR, px, py, apothem)
				}
				next := verts[(i+1)%6]
				side := math.Hypot(float64(next[0]-verts[i][0]), float64(next[1]-verts[i][1]))
				if math.Abs(side-wantR) > tol {
					t.Fatalf("edge %d length=%v want %v", i, side, wantR)
				}
				mx := (float64(verts[i][0]) + float64(next[0])) * 0.5
				my := (float64(verts[i][1]) + float64(next[1])) * 0.5
				edgeDist := math.Hypot(mx-float64(px), my-float64(py))
				if math.Abs(edgeDist-float64(apothem)) > tol {
					t.Fatalf("edge %d apothem=%v want %v", i, edgeDist, apothem)
				}
			}
		}

		// SharedSeamArc must always emit finite coordinates even for extreme inputs.
		arc := SharedSeamArc(px, py, m)
		for i, pt := range arc {
			if !isFinite32(pt[0]) || !isFinite32(pt[1]) {
				t.Fatalf("SharedSeamArc(%v,%v,m)[%d] non-finite: %v", px, py, i, pt)
			}
		}

		// Unnormalized / corrupted HexMetrics must never panic or leak non-finite outputs.
		rawMetrics := HexMetrics{
			CellSize:       cellSize,
			CellGap:        cellGap,
			PitchX:         cellSize,
			PitchY:         cellGap,
			PitchHalfWidth: apothem,
			PitchRadius:    width,
			HalfWidth:      height,
		}
		if rcx, rcy := CellCenter(CellID{Col: col, Row: row}, rawMetrics); !isFinite32(rcx) || !isFinite32(rcy) {
			t.Fatalf("CellCenter(rawMetrics) non-finite: (%v, %v)", rcx, rcy)
		}
		for i, pt := range SharedSeamArc(px, py, rawMetrics) {
			if !isFinite32(pt[0]) || !isFinite32(pt[1]) {
				t.Fatalf("SharedSeamArc(rawMetrics)[%d] non-finite: %v", i, pt)
			}
		}
		rawHit, hitOK := HitTest(px, py, rawMetrics)
		validRawPitch := isPosFinite32(rawMetrics.PitchX) && isPosFinite32(rawMetrics.PitchY)
		if !validRawPitch || !isPosFinite32(rawMetrics.PitchRadius) || !isPosFinite32(rawMetrics.HalfWidth) {
			if hitOK {
				t.Fatalf("HitTest(rawMetrics=%+v, %v, %v) falsely hit %+v", rawMetrics, px, py, rawHit)
			}
		} else if hitOK {
			if _, _, ok := cellCenter(rawHit.Row, rawHit.Col, rawMetrics); !ok {
				t.Fatalf("HitTest(rawMetrics=%+v, %v, %v) returned unrepresentable center %+v", rawMetrics, px, py, rawHit)
			}
		}
		rrMin, rrMax, rcMin, rcMax := VisibleRangeIn(width, height, clipX, clipY, clipW, clipH, rawMetrics)
		if !validRawPitch {
			if rrMin <= rrMax || rcMin <= rcMax {
				t.Fatalf("VisibleRangeIn(invalid pitch rawMetrics=%+v) returned non-empty rows=[%d,%d] cols=[%d,%d]",
					rawMetrics, rrMin, rrMax, rcMin, rcMax)
			}
		} else if rrMin <= rrMax {
			if rcMin > rcMax ||
				rrMin < -maxIndexBound || rrMax > maxIndexBound ||
				rcMin < -maxIndexBound || rcMax > maxIndexBound {
				t.Fatalf("VisibleRangeIn(rawMetrics) invalid range rows=[%d,%d] cols=[%d,%d]", rrMin, rrMax, rcMin, rcMax)
			}
		}
		if rw := EdgeWeight(px, py, width, height, rawMetrics, noEdgeFade); !isFinite32(rw) || rw < 0 || rw > 1 {
			t.Fatalf("EdgeWeight(rawMetrics) invalid: %v", rw)
		}

		// HitTest arbitrary coordinates: never panic, and any hit satisfies the
		// independent pointy-top hex tile inequalities.
		if hitID, ok := HitTest(px, py, m); ok {
			if hitID.Row < -maxIndexBound || hitID.Row > maxIndexBound ||
				hitID.Col < -maxIndexBound || hitID.Col > maxIndexBound {
				t.Fatalf("HitTest(%v,%v) returned out-of-bound cell %+v", px, py, hitID)
			}
			hcx, hcy := CellCenter(hitID, m)
			lx := math.Abs(float64(px) - float64(hcx))
			ly := math.Abs(float64(py) - float64(hcy))
			hw := float64(m.HalfWidth)
			if lx > hw+1e-4 || 0.5*lx+(math.Sqrt(3)/2)*ly > hw+1e-4 {
				t.Fatalf("HitTest(%v,%v) claimed %+v center=(%v,%v) outside tile hw=%v", px, py, hitID, hcx, hcy, hw)
			}
		}

		// ULP-safe cell round-trip, seam rejection, and shared-edge symmetry.
		rSafe := clampIntRange(row, -10000, 10000)
		cSafe := clampIntRange(col, -10000, 10000)
		id := CellID{Col: cSafe, Row: rSafe}
		cx, cy := CellCenter(id, m)
		if !isFinite32(cx) || !isFinite32(cy) {
			t.Fatalf("CellCenter(%+v) non-finite: (%v,%v)", id, cx, cy)
		}
		if got, ok := HitTest(cx, cy, m); !ok || got != id {
			t.Fatalf("HitTest(CellCenter(%+v)=(%v,%v)) = (%+v, %v)", id, cx, cy, got, ok)
		}

		// Odd-r neighbor symmetry & seam gap rejection on coordinates where float32 ULP << 0.5 DIP.
		rNear := clampIntRange(row, -200, 200)
		cNear := clampIntRange(col, -200, 200)
		nearID := CellID{Col: cNear, Row: rNear}
		ncx, ncy := CellCenter(nearID, m)
		nearArc := SharedSeamArc(ncx, ncy, m)
		oddShift := rNear & 1
		rightNbs := [3]struct {
			id      CellID
			arcFrom int
			arcTo   int
			nbVFrom int
			nbVTo   int
		}{
			// Upper-right neighbor's lower-left edge (v4 -> v3) matches arc[0] -> arc[1].
			{CellID{Col: cNear + oddShift, Row: rNear - 1}, 0, 1, 4, 3},
			// Right neighbor's left vertical edge (v5 -> v4) matches arc[1] -> arc[2].
			{CellID{Col: cNear + 1, Row: rNear}, 1, 2, 5, 4},
			// Lower-right neighbor's upper-left edge (v0 -> v5) matches arc[2] -> arc[3].
			{CellID{Col: cNear + oddShift, Row: rNear + 1}, 2, 3, 0, 5},
		}
		edgeTol := max(1e-2, float64(m.PitchX)*1e-3)
		for _, nb := range rightNbs {
			bx, by := CellCenter(nb.id, m)
			// Midpoint between adjacent centers falls inside the shared seam and must miss.
			midX := float32((float64(ncx) + float64(bx)) * 0.5)
			midY := float32((float64(ncy) + float64(by)) * 0.5)
			if hit, ok := HitTest(midX, midY, m); ok {
				t.Fatalf("seam midpoint between %+v and %+v hit %+v", nearID, nb.id, hit)
			}
			// Shared edge endpoints match neighbor's lattice polygon vertices.
			nbVerts := HexVerticesForApothem(bx, by, m.PitchHalfWidth)
			a0, a1 := nearArc[nb.arcFrom], nearArc[nb.arcTo]
			b0, b1 := nbVerts[nb.nbVFrom], nbVerts[nb.nbVTo]
			if math.Hypot(float64(a0[0]-b0[0]), float64(a0[1]-b0[1])) > edgeTol ||
				math.Hypot(float64(a1[0]-b1[0]), float64(a1[1]-b1[1])) > edgeTol {
				t.Fatalf("shared seam mismatch between %+v and %+v: arc=(%v,%v) vs nb=(%v,%v)",
					nearID, nb.id, a0, a1, b0, b1)
			}
		}

		// VisibleRangeIn bounds, non-emptiness for moderate valid clips, and hit containment.
		rMin, rMax, cMin, cMax := VisibleRangeIn(width, height, clipX, clipY, clipW, clipH, m)
		if rMin <= rMax {
			if cMin > cMax ||
				rMin < -maxIndexBound || rMax > maxIndexBound ||
				cMin < -maxIndexBound || cMax > maxIndexBound {
				t.Fatalf("VisibleRangeIn invalid range: rows=[%d,%d] cols=[%d,%d]", rMin, rMax, cMin, cMax)
			}
		}
		// Independently determine whether a finite, moderate intersection exists
		// well inside maxIndexBound so an erroneous empty range cannot skip checks.
		if isPosFinite32(width) && isPosFinite32(height) &&
			isFinite32(clipX) && isFinite32(clipY) &&
			isPosFinite32(clipW) && isPosFinite32(clipH) &&
			width <= 1e5 && height <= 1e5 && clipW <= 1e5 && clipH <= 1e5 &&
			math.Abs(float64(clipX)) <= 1e5 && math.Abs(float64(clipY)) <= 1e5 {
			x0 := max(0.0, float64(clipX))
			y0 := max(0.0, float64(clipY))
			x1 := min(float64(width), float64(clipX)+float64(clipW))
			y1 := min(float64(height), float64(clipY)+float64(clipH))
			if x1 <= x0 || y1 <= y0 {
				if rMin <= rMax || cMin <= cMax {
					t.Fatalf("disjoint clip [%v,%v]x[%v,%v] returned non-empty VisibleRangeIn rows=[%d,%d] cols=[%d,%d]",
						x0, x1, y0, y1, rMin, rMax, cMin, cMax)
				}
			} else {
				if rMin > rMax || cMin > cMax {
					t.Fatalf("valid intersection [%v,%v]x[%v,%v] returned empty VisibleRangeIn rows=[%d,%d] cols=[%d,%d]",
						x0, x1, y0, y1, rMin, rMax, cMin, cMax)
				}
				// Sample interior points of the visible intersection and confirm
				// any hit cell is covered by VisibleRangeIn.
				samples := [][2]float32{
					{float32((x0 + x1) * 0.5), float32((y0 + y1) * 0.5)},
					{float32(x0 + (x1-x0)*0.25), float32(y0 + (y1-y0)*0.75)},
				}
				if isFinite32(px) && isFinite32(py) &&
					float64(px) >= x0 && float64(px) <= x1 &&
					float64(py) >= y0 && float64(py) <= y1 {
					samples = append(samples, [2]float32{px, py})
				}
				for _, sp := range samples {
					if hit, ok := HitTest(sp[0], sp[1], m); ok {
						if hit.Row < rMin || hit.Row > rMax || hit.Col < cMin || hit.Col > cMax {
							t.Fatalf("hit %+v at (%v,%v) inside visible rect [%v,%v]x[%v,%v] missed by VisibleRangeIn rows=[%d,%d] cols=[%d,%d]",
								hit, sp[0], sp[1], x0, x1, y0, y1, rMin, rMax, cMin, cMax)
						}
					}
				}
			}
		}

		// EdgeWeight range, fallback, and mirror symmetry invariants.
		w := EdgeWeight(px, py, width, height, m, noEdgeFade)
		if !isFinite32(w) || w < 0 || w > 1 {
			t.Fatalf("EdgeWeight out of [0,1]: %v", w)
		}
		if !isPosFinite32(width) || !isPosFinite32(height) {
			if w != 0 {
				t.Fatalf("EdgeWeight on invalid dims = %v, want 0", w)
			}
		} else if noEdgeFade {
			if w != 1 {
				t.Fatalf("EdgeWeight with noEdgeFade=true = %v, want 1", w)
			}
		} else if isFinite32(px) && isFinite32(py) {
			if px <= 0 || py <= 0 || px >= width || py >= height {
				if w != 0 {
					t.Fatalf("EdgeWeight outside/on perimeter (%v,%v) in %vx%v = %v, want 0", px, py, width, height, w)
				}
			} else if width <= 1e5 && height <= 1e5 {
				wx := EdgeWeight(width-px, py, width, height, m, false)
				wy := EdgeWeight(px, height-py, width, height, m, false)
				if math.Abs(float64(w-wx)) > 1e-3 || math.Abs(float64(w-wy)) > 1e-3 {
					t.Fatalf("EdgeWeight symmetry broken at (%v,%v) in %vx%v: w=%v wx=%v wy=%v", px, py, width, height, w, wx, wy)
				}
			}
		}
	})
}

func FuzzDecayAndTrail(f *testing.F) {
	f.Add(int64(1e9), int64(0), int64(500e6), []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add(int64(math.MaxInt64/5), int64(1e9), int64(math.MaxInt64/3), []byte{1, 10, 2, 20, 3, 30, 0, 255})
	f.Add(int64(2), int64(1), int64(2), []byte{4, 5, 6, 7, 8, 9})
	f.Add(int64(0), int64(-100), int64(100), []byte{255, 254, 253, 252})
	f.Add(int64(math.MinInt64), int64(math.MinInt64), int64(math.MaxInt64), make([]byte, 160))

	f.Fuzz(func(t *testing.T, fadeNs, dt1Ns, dt2Ns int64, ops []byte) {
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		fade := time.Duration(fadeNs)
		t1 := base.Add(time.Duration(dt1Ns))
		t2 := base.Add(time.Duration(dt2Ns))

		d1 := DecayIntensity(base, t1, fade)
		d2 := DecayIntensity(base, t2, fade)
		c1 := CoreDecayIntensity(base, t1, fade)
		c2 := CoreDecayIntensity(base, t2, fade)
		for _, v := range []float32{d1, d2, c1, c2} {
			if !isFinite32(v) || v < 0 || v > 1 {
				t.Fatalf("decay value out of [0,1]: %v (fade=%v)", v, fade)
			}
		}
		if c1 > d1+1e-6 || c2 > d2+1e-6 {
			t.Fatalf("CoreDecayIntensity exceeded DecayIntensity: t1=(%v>%v) t2=(%v>%v)", c1, d1, c2, d2)
		}
		if fade <= 0 {
			if d1 != 0 || d2 != 0 || c1 != 0 || c2 != 0 {
				t.Fatalf("non-positive fade %v produced non-zero decay", fade)
			}
		} else {
			if dt1Ns <= dt2Ns {
				if d2 > d1+1e-6 {
					t.Fatalf("DecayIntensity increased over time: dt1=%d (%v) -> dt2=%d (%v)", dt1Ns, d1, dt2Ns, d2)
				}
				if c2 > c1+1e-6 {
					t.Fatalf("CoreDecayIntensity increased over time: dt1=%d (%v) -> dt2=%d (%v)", dt1Ns, c1, dt2Ns, c2)
				}
			}
			if got := DecayIntensity(base, base, fade); got != 1 {
				t.Fatalf("DecayIntensity at t=0 = %v, want 1", got)
			}
			if got := DecayIntensity(base, base.Add(fade), fade); got != 0 {
				t.Fatalf("DecayIntensity at t=fade = %v, want 0", got)
			}
			if got := CoreDecayIntensity(base, base.Add(fade), fade); got != 0 {
				t.Fatalf("CoreDecayIntensity at t=fade = %v, want 0", got)
			}
		}

		// Trail state machine invariants under hover, leave, prune, eviction,
		// backward clock jumps, and clear sequences.
		var tr Trail
		now := base
		effFade := fade
		if effFade <= 0 {
			effFade = DefaultFadeDuration
		}
		checkTrail := func(step int) {
			t.Helper()
			entries := tr.Entries()
			if len(entries) > maxTrailEntries {
				t.Fatalf("step %d: len(Entries)=%d > max %d", step, len(entries), maxTrailEntries)
			}
			seen := make(map[CellID]struct{}, len(entries))
			hasHoveredEntry := false
			for _, e := range entries {
				if _, dup := seen[e.ID]; dup {
					t.Fatalf("step %d: duplicate CellID %+v in trail", step, e.ID)
				}
				seen[e.ID] = struct{}{}
				if tr.HasHovered() && e.ID == tr.Hovered() {
					hasHoveredEntry = true
				}
			}
			if tr.HasHovered() && !hasHoveredEntry {
				t.Fatalf("step %d: hovered cell %+v missing from Entries", step, tr.Hovered())
			}
		}

		steps := min(len(ops)/2, 80)
		for i := range steps {
			op := ops[2*i]
			arg := ops[2*i+1]
			switch op % 7 {
			case 0, 1:
				// Hover cell from small pool (revisits) or wide pool (evictions).
				c := int(arg)
				r := int(op/7) % 16
				if op%7 == 0 {
					c %= 8
					r %= 4
				}
				tr.SetHover(CellID{Col: c, Row: r}, true, now)
			case 2:
				tr.SetHover(CellID{}, false, now)
			case 3:
				// Advance time forward and prune.
				now = now.Add(time.Duration(arg) * 20 * time.Millisecond)
				needs := tr.Prune(now, fade)
				if !tr.HasHovered() && len(tr.Entries()) == 0 && needs {
					t.Fatalf("step %d: empty unhovered trail requested frame", i)
				}
				if tr.HasHovered() && len(tr.Entries()) == 1 && needs {
					t.Fatalf("step %d: single resting hovered cell requested frame", i)
				}
			case 4:
				// Backward clock jump followed by prune.
				now = now.Add(-time.Duration(int(arg)+1) * 10 * time.Millisecond)
				_ = tr.Prune(now, fade)
			case 5:
				// Burst beyond capacity to exercise oldest-entry eviction.
				for k := range 32 {
					now = now.Add(time.Millisecond)
					tr.SetHover(CellID{Col: int(arg)*32 + k, Row: i}, true, now)
				}
			case 6:
				tr.Clear()
				if tr.HasHovered() || len(tr.Entries()) != 0 {
					t.Fatalf("step %d: Clear left residual state", i)
				}
			}
			checkTrail(i)
		}

		// Releasing hover and advancing past a moderate fade duration must
		// retire all entries and stop requesting frames.
		tr.SetHover(CellID{}, false, now)
		checkTrail(steps)
		settleFade := effFade
		if settleFade > MaxFadeDuration {
			settleFade = MaxFadeDuration
		}
		if needs := tr.Prune(now.Add(settleFade+time.Millisecond), settleFade); needs || len(tr.Entries()) != 0 {
			t.Fatalf("trail did not settle after fade: needs=%v entries=%d", needs, len(tr.Entries()))
		}
	})
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isPosFinite32(v float32) bool {
	return v > 0 && isFinite32(v)
}

func clampIntRange(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
