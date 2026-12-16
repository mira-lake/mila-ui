package slidercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

func FuzzScaleAndSnap(f *testing.F) {
	f.Add(50.0, 0.0, 100.0, 5.0, uint8(0))
	f.Add(math.NaN(), 0.0, 100.0, 0.0, uint8(1))
	f.Add(math.Inf(1), -1e308, 1e308, 0.0, uint8(2))
	f.Add(math.Inf(-1), 100.0, 0.0, -5.0, uint8(3))
	f.Add(0.3, 0.0, 1.0, 0.1, uint8(4))
	f.Add(1e-300, 0.0, 1e300, 1e-300, uint8(5))
	f.Add(0.0, math.NaN(), math.Inf(1), math.NaN(), uint8(6))

	f.Fuzz(func(t *testing.T, v, minVal, maxVal, step float64, action uint8) {
		_ = slidercore.ValidateScale(minVal, maxVal, step)
		_ = slidercore.ValidateMark(v, minVal, maxVal)

		frac := slidercore.Fraction(v, minVal, maxVal)
		if !slidercore.IsFinite32(frac) || frac < 0 || frac > 1 {
			t.Fatalf("Fraction out of [0,1]: %v", frac)
		}
		vfrac := slidercore.VisualFraction(v, minVal, maxVal, action&1 != 0)
		if !slidercore.IsFinite32(vfrac) || vfrac < 0 || vfrac > 1 {
			t.Fatalf("VisualFraction out of [0,1]: %v", vfrac)
		}

		ticks := slidercore.TickCount(minVal, maxVal, step)
		if ticks < 0 || ticks > slidercore.PrecisionMaxTicks {
			t.Fatalf("TickCount out of range: %d", ticks)
		}

		snapped := slidercore.SnapValue(v, minVal, maxVal, step)
		if !slidercore.IsFinite64(snapped) {
			t.Fatalf("SnapValue non-finite: %v", snapped)
		}
		if slidercore.IsFinite64(minVal) && slidercore.IsFinite64(maxVal) {
			lo, hi := min(minVal, maxVal), max(minVal, maxVal)
			if snapped < lo || snapped > hi {
				t.Fatalf("SnapValue(%v,%v,%v,%v) = %v outside [%v,%v]", v, minVal, maxVal, step, snapped, lo, hi)
			}
		}

		ks, ps := slidercore.StepSizes(minVal, maxVal, step)
		if !slidercore.IsFinite64(ks) || !slidercore.IsFinite64(ps) || ks < 0 || ps < 0 {
			t.Fatalf("StepSizes invalid: (%v, %v)", ks, ps)
		}

		formatted := slidercore.FormatBubbleValue(v, minVal, maxVal, step, nil)
		if formatted == "" {
			t.Fatal("FormatBubbleValue returned empty string")
		}
		if parsed, ok := slidercore.ParseNumber(formatted, minVal, maxVal, step); ok && !slidercore.IsFinite64(parsed) {
			t.Fatalf("ParseNumber accepted non-finite: %v", parsed)
		}
	})
}

func FuzzRangeDragAndKeys(f *testing.F) {
	f.Add(20.0, 80.0, 0.0, 100.0, 5.0, float32(100), float32(10), float32(220), float32(10), int8(0), false, uint8(1))
	f.Add(50.0, 50.0, 0.0, 100.0, 10.0, float32(80), float32(-30), float32(220), float32(10), int8(1), true, uint8(0))
	f.Add(math.NaN(), math.Inf(1), 100.0, 0.0, 0.0, float32(math.NaN()), float32(math.Inf(-1)), float32(0), float32(20), int8(-1), false, uint8(5))
	f.Add(-1e308, 1e308, -1e308, 1e308, 0.0, float32(5), float32(2), float32(1), float32(10), int8(-1), true, uint8(3))

	f.Fuzz(func(t *testing.T, low, high, minVal, maxVal, step float64, localX, dragDX, width, inset float32, hit int8, rtl bool, action uint8) {
		nLow, nHigh := slidercore.NormalizeRange(low, high, minVal, maxVal)
		if !slidercore.IsFinite64(nLow) || !slidercore.IsFinite64(nHigh) || nLow > nHigh {
			t.Fatalf("NormalizeRange invariant broken: (%v, %v)", nLow, nHigh)
		}

		kLow, kHigh, _ := slidercore.RangeApplyKey(low, high, minVal, maxVal, step, int(hit)&1, slidercore.KeyAction(action%6))
		if !slidercore.IsFinite64(kLow) || !slidercore.IsFinite64(kHigh) || kLow > kHigh {
			t.Fatalf("RangeApplyKey invariant broken: (%v, %v)", kLow, kHigh)
		}

		var drag slidercore.RangeDrag
		res1 := drag.Update(slidercore.RangeDragInput{
			Hit: int(hit), LocalX: localX, DragDX: dragDX, Width: width, Inset: inset, RTL: rtl,
			Low: low, High: high, MinVal: minVal, MaxVal: maxVal, Step: step,
		})
		if !slidercore.IsFinite64(res1.Low) || !slidercore.IsFinite64(res1.High) || res1.Low > res1.High {
			t.Fatalf("RangeDrag.Update #1 broken: %+v", res1)
		}
		if res1.ActiveKnob != 0 && res1.ActiveKnob != 1 {
			t.Fatalf("RangeDrag.Update #1 invalid knob: %d", res1.ActiveKnob)
		}

		res2 := drag.Update(slidercore.RangeDragInput{
			Hit: int(hit), LocalX: localX + dragDX, DragDX: dragDX, Width: width, Inset: inset, RTL: rtl,
			Low: res1.Low, High: res1.High, MinVal: minVal, MaxVal: maxVal, Step: step,
		})
		if !slidercore.IsFinite64(res2.Low) || !slidercore.IsFinite64(res2.High) || res2.Low > res2.High {
			t.Fatalf("RangeDrag.Update #2 broken: %+v", res2)
		}
	})
}

func FuzzElasticWakeAndFrame(f *testing.F) {
	f.Add(float32(300), float32(48), 48, false, float32(0.2), float32(0.8), float32(0.5), float32(1), float32(-100), int16(16), false, false, false)
	f.Add(float32(1), float32(48), 64, true, float32(0), float32(1), float32(1), float32(1), float32(math.Inf(1)), int16(0), true, false, false)
	f.Add(float32(math.NaN()), float32(48), -5, false, float32(math.NaN()), float32(math.Inf(-1)), float32(math.NaN()), float32(2), float32(math.NaN()), int16(-50), false, true, true)

	f.Fuzz(func(t *testing.T, width, height float32, customSeg int, slim bool, at1, at2, bloom, hold, ptrX float32, dtMs int16, rtl, still, disabled bool) {
		segments := slidercore.ElasticResolveSegments(slim, customSeg)
		if segments < slidercore.ElasticMinSegments || segments > slidercore.ElasticMaxSegments {
			t.Fatalf("ElasticResolveSegments out of range: %d", segments)
		}
		metrics := slidercore.ElasticPresetMetrics(slim)
		drawSegs := slidercore.ElasticDrawSegments(segments, width, metrics.MinPitch)
		if drawSegs < 1 || drawSegs > slidercore.ElasticMaxSegments {
			t.Fatalf("ElasticDrawSegments out of range: %d", drawSegs)
		}
		pull := slidercore.ElasticRubberBandPull(ptrX, width)
		if !slidercore.IsFinite32(pull) || math.Abs(float64(pull)) > slidercore.ElasticMaxPullDIP+1e-4 {
			t.Fatalf("ElasticRubberBandPull invalid: %v", pull)
		}

		var wake slidercore.ElasticWake
		var barBuf [slidercore.ElasticMaxSegments]slidercore.ElasticBar
		t0 := time.Unix(5000, 0)
		rect := slidercore.Rect{X: 0, Y: 0, W: width, H: height}

		wake.Prepare(t0, segments, rtl, true, true, false, still, at1)
		frame1, bars1 := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
			Now: t0, Rect: rect, Segments: segments, Metrics: metrics,
			At: at1, Pointer: at1, Bloom: bloom, Hold: hold, Pull: pull,
			RTL: rtl, Disabled: disabled, Still: still,
		}, &wake, barBuf[:0])
		if frame1.Valid {
			checkFiniteRect(t, "marker1", frame1.MarkerRect)
			for _, b := range bars1 {
				checkFiniteRect(t, "bar1", b.Rect)
			}
		}

		dt := time.Duration(dtMs) * time.Millisecond
		t1 := t0.Add(dt)
		wake.Prepare(t1, segments, rtl, true, true, false, still, at2)
		frame2, bars2 := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
			Now: t1, Rect: rect, Segments: segments, Metrics: metrics,
			At: at2, Pointer: at2, Bloom: bloom, Hold: hold, Pull: pull,
			RTL: rtl, Disabled: disabled, Still: still,
		}, &wake, barBuf[:0])
		if frame2.Valid {
			checkFiniteRect(t, "marker2", frame2.MarkerRect)
			for _, b := range bars2 {
				checkFiniteRect(t, "bar2", b.Rect)
			}
		}

		// Wake stability invariant: with no further edits, advancing time MUST settle with zero idle spin.
		cur := t1
		if cur.Before(t0) {
			cur = t0
		}
		for range 120 {
			cur = cur.Add(32 * time.Millisecond)
			f, _ := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
				Now: cur, Rect: rect, Segments: segments, Metrics: metrics,
				At: at2, Pointer: at2, Bloom: 0, Hold: 0, Pull: 0,
				RTL: rtl, Disabled: disabled, Still: still,
			}, &wake, barBuf[:0])
			if !f.Animating {
				return
			}
		}
		t.Fatal("ElasticWake failed wake-stability invariant (did not settle)")
	})
}

func FuzzBubblePlacementAndTilt(f *testing.F) {
	f.Add(float32(30), float32(150), float32(80), float32(98), float32(400), float32(300), float32(1), float32(8), float32(40), int16(16))
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(0), float32(10), float32(10), float32(10), float32(-5), float32(999), float32(math.NaN()), int16(-10))
	f.Add(float32(30), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(400), float32(300), float32(math.MaxFloat32), float32(5), float32(10), int16(16))
	f.Add(float32(30), float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(400), float32(300), float32(-math.MaxFloat32), float32(-5), float32(-10), int16(16))

	f.Fuzz(func(t *testing.T, textW, anchorX, anchorTop, anchorBot, winW, winH, open, tilt, dx float32, dtMs int16) {
		p := slidercore.ComputeBubblePlacement(slidercore.BubblePlacementInput{
			TextWidth: textW, AnchorX: anchorX, AnchorTop: anchorTop, AnchorBot: anchorBot,
			ViewportW: winW, ViewportH: winH, Open: open, Tilt: tilt,
		})
		if !slidercore.IsFinite32(p.Width) || p.Width < slidercore.BubbleMinWidth ||
			!slidercore.IsFinite32(p.Height) || p.Height <= 0 ||
			!slidercore.IsFinite32(p.Left) || !slidercore.IsFinite32(p.Top) ||
			!slidercore.IsFinite32(p.TipX) || !slidercore.IsFinite32(p.PivotX) ||
			!slidercore.IsFinite32(p.Scale) || p.Scale < 0.05 ||
			!slidercore.IsFinite32(p.Opacity) || p.Opacity < 0 || p.Opacity > 1 ||
			!slidercore.IsFinite32(p.DrawTilt) || math.Abs(float64(p.DrawTilt)) > slidercore.BubbleMaxTiltDeg+1e-4 {
			t.Fatalf("ComputeBubblePlacement invalid: %+v", p)
		}

		var opsBuf [16]slidercore.PathOp
		ops := slidercore.AppendBubbleOutline(opsBuf[:0], p.Left, p.Top, p.Width, slidercore.BubbleCapsuleHeight, slidercore.BubbleCapsuleRadius, p.TipX, slidercore.BubbleTipWidth, slidercore.BubbleTipHeight, p.Flipped)
		if len(ops) != 14 {
			t.Fatalf("outline ops = %d, want 14", len(ops))
		}
		for _, op := range ops {
			if !slidercore.IsFinite32(op.X1) || !slidercore.IsFinite32(op.Y1) ||
				!slidercore.IsFinite32(op.X2) || !slidercore.IsFinite32(op.Y2) ||
				!slidercore.IsFinite32(op.X) || !slidercore.IsFinite32(op.Y) {
				t.Fatalf("non-finite path op: %+v", op)
			}
		}

		var bt slidercore.BubbleTracker
		t0 := time.Unix(6000, 0)
		_, _ = bt.SampleTiltTarget(t0, true, false, 0, anchorX)
		t1 := t0.Add(time.Duration(dtMs) * time.Millisecond)
		ang, _ := bt.SampleTiltTarget(t1, true, false, 0, anchorX+dx)
		if !slidercore.IsFinite32(ang) || math.Abs(float64(ang)) > slidercore.BubbleMaxTiltDeg+1e-4 {
			t.Fatalf("SampleTiltTarget invalid: %v", ang)
		}
		// Holding still must decay cleanly to BubbleScheduleNone.
		cur := t1
		if cur.Before(t0) {
			cur = t0
		}
		for range 120 {
			cur = cur.Add(20 * time.Millisecond)
			_, sched := bt.SampleTiltTarget(cur, true, false, 0, anchorX+dx)
			if sched == slidercore.BubbleScheduleNone {
				return
			}
		}
		t.Fatal("BubbleTracker velocity failed to settle")
	})
}

func FuzzReasoningLayoutAndPixel(f *testing.F) {
	f.Add(float32(280), float32(36), float32(16), float32(12), float32(0.5), uint8(4), false, float32(24), float32(28), float32(32), int16(16))
	f.Add(float32(0), float32(24), float32(10), float32(8), float32(math.NaN()), uint8(1), true, float32(math.NaN()), float32(100), float32(0), int16(-20))
	f.Add(float32(6000), float32(36), float32(16), float32(12), float32(0.75), uint8(100), false, float32(20), float32(20), float32(20), int16(16))
	f.Add(float32(320), float32(36), float32(10), float32(8), float32(1.0), uint8(17), true, float32(24), float32(24), float32(24), int16(16))

	f.Fuzz(func(t *testing.T, trackW, trackH, inset, edgePull, frac float32, rawCount uint8, rtl bool, w0, w1, w2 float32, dtMs int16) {
		count := int(rawCount % 129)
		widths := make([]float32, count)
		for i := range widths {
			switch i % 3 {
			case 0:
				widths[i] = w0
			case 1:
				widths[i] = w1
			default:
				widths[i] = w2
			}
		}
		var slotScratch []slidercore.ReasoningLabelSlot
		slots, fits := slidercore.AppendReasoningLabelSlots(slotScratch[:0], widths, trackW, inset, edgePull)
		if fits {
			if len(slots) != count {
				t.Fatalf("slots len = %d, want %d", len(slots), count)
			}
			for _, s := range slots {
				if !slidercore.IsFinite32(s.At) || !slidercore.IsFinite32(s.SlotWidth) || !slidercore.IsFinite32(s.MarginStart) || s.SlotWidth < 28 {
					t.Fatalf("invalid label slot: %+v", s)
				}
			}
		}

		r := slidercore.Rect{X: 0, Y: 0, W: trackW, H: trackH}
		geom := slidercore.ComputeReasoningTrack(r, 24, slidercore.ReasoningTrackMargin, inset, frac, rtl, true, rawCount&1 == 0)
		checkFiniteRect(t, "track", geom.TrackRect)
		checkFiniteRect(t, "fill", geom.FillRect)

		var tickScratch []slidercore.ReasoningTick
		ticks := slidercore.AppendReasoningTicks(tickScratch[:0], geom, count, 4, frac, rtl, true)
		if len(ticks) != count {
			t.Fatalf("ticks len = %d, want %d", len(ticks), count)
		}
		for _, tk := range ticks {
			checkFiniteRect(t, "tick", tk.Rect)
		}

		var stream slidercore.ReasoningStream
		t0 := time.Unix(7000, 0)
		stream.Advance(t0, true, frac)
		stream.Advance(t0.Add(time.Duration(dtMs)*time.Millisecond), true, frac)
		var ptBuf [slidercore.ReasoningParticleCount]slidercore.ReasoningParticleSample
		pts := stream.SampleParticles(geom.TrackRect, geom.FillRect, true, rtl, 1.0, frac, ptBuf[:0])
		for _, pt := range pts {
			checkFiniteRect(t, "dot", pt.DotRect)
			checkFiniteRect(t, "halo", pt.HaloRect)
		}

		// Pixel field safety on clamped reasonable track dimensions.
		if trackW > 0 && trackW <= 2048 && trackH > 0 && trackH <= 64 && slidercore.IsFinite32(trackW) && slidercore.IsFinite32(trackH) {
			var pf slidercore.BasicPixelField
			pr := slidercore.Rect{X: 0, Y: 0, W: trackW, H: trackH}
			pf.Prepare(t0, true, true, false, rtl, true, w0, w1, slidercore.BasicPixelPrepareOptions{})
			_ = pf.Step(t0, pr, pr, 0, false)
			pf.Prepare(t0.Add(30*time.Millisecond), true, false, false, rtl, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
			exitRes := pf.Step(t0.Add(500*time.Millisecond), pr, pr, 0, false)
			if exitRes.Draw || exitRes.RequestFrame {
				t.Fatalf("pixel exit failed to settle: %+v", exitRes)
			}
		}
	})
}

func checkFiniteRect(t *testing.T, label string, r slidercore.Rect) {
	t.Helper()
	if !slidercore.IsFinite32(r.X) || !slidercore.IsFinite32(r.Y) || !slidercore.IsFinite32(r.W) || !slidercore.IsFinite32(r.H) {
		t.Fatalf("%s has non-finite rect: %+v", label, r)
	}
}

func clampUICoord(v float32) float32 {
	if !slidercore.IsFinite32(v) {
		return 0
	}
	const maxCoord = float32(1e6)
	if v > maxCoord {
		return maxCoord
	}
	if v < -maxCoord {
		return -maxCoord
	}
	return v
}

func FuzzPrecisionAndCommit(f *testing.F) {
	f.Add(float32(0), float32(0), float32(200), float32(24), float32(10), float32(12), float32(2), float32(120), int16(11), false, 10.0, 40.0, 40.0)
	f.Add(float32(math.NaN()), float32(0), float32(-5), float32(24), float32(10), float32(12), float32(math.Inf(1)), float32(0), int16(100), true, math.NaN(), 20.0, 20.0)
	f.Add(float32(10), float32(5), float32(12), float32(16), float32(10), float32(13), float32(100), float32(10), int16(0), true, 0.0, 50.0, 30.0)
	f.Add(float32(math.MaxFloat32), float32(0), float32(math.MaxFloat32), float32(24), float32(10), float32(math.MaxFloat32), float32(0), float32(math.MaxFloat32), int16(11), true, 10.0, 40.0, 40.0)
	f.Add(float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(math.Inf(-1)), float32(math.Inf(1)), int16(-10), false, math.Inf(-1), math.Inf(1), 0.0)

	f.Fuzz(func(t *testing.T, x, y, w, h, inset, cy, fillA, fillB float32, rawTicks int16, rtl bool, startV, previewV, currentV float64) {
		// Layer (a): arbitrary raw float32 inputs (including NaN, ±Inf, ±MaxFloat32) must never panic
		// and tick output must remain bounded.
		_ = slidercore.PrecisionFillStart(x, w, inset, rtl)
		rawGeom := slidercore.ComputePrecisionTrack(slidercore.Rect{X: x, Y: y, W: w, H: h}, inset, cy, fillA, fillB)
		if rawGeom.Valid {
			var rawBuf [slidercore.PrecisionMaxTicks]slidercore.PrecisionTick
			rawTicksOut := slidercore.AppendPrecisionTicks(rawBuf[:0], rawGeom, int(rawTicks))
			if len(rawTicksOut) > slidercore.PrecisionMaxTicks {
				t.Fatalf("raw precision ticks exceeded max: %d", len(rawTicksOut))
			}
		}
		_ = slidercore.ComputePrecisionThumb(fillA, cy, fillB, inset, 2, 2, 2, rtl, true, true)
		_, _, _, _ = slidercore.FocusRingGeometry(slidercore.Rect{X: x, Y: y, W: w, H: h}, inset, cy, fillA, 2)

		// Layer (b): representable UI coordinate domain (|v| <= 1e6) must produce strictly finite
		// geometry and preserve all geometric invariants without float32 overflow.
		ux, uy := clampUICoord(x), clampUICoord(y)
		uw, uh := clampUICoord(w), clampUICoord(h)
		uInset, uCy := clampUICoord(inset), clampUICoord(cy)
		uFillA, uFillB := clampUICoord(fillA), clampUICoord(fillB)

		fillStart := slidercore.PrecisionFillStart(ux, uw, uInset, rtl)
		if !slidercore.IsFinite32(fillStart) {
			t.Fatalf("PrecisionFillStart non-finite: %v", fillStart)
		}
		geom := slidercore.ComputePrecisionTrack(slidercore.Rect{X: ux, Y: uy, W: uw, H: uh}, uInset, uCy, uFillA, uFillB)
		if geom.Valid {
			checkFiniteRect(t, "precisionTrack", geom.TrackRect)
			if geom.HasFill {
				checkFiniteRect(t, "precisionFill", geom.FillRect)
				if geom.FillRect.W < 0 {
					t.Fatalf("negative precision fill width: %+v", geom.FillRect)
				}
			}
			var tickBuf [slidercore.PrecisionMaxTicks]slidercore.PrecisionTick
			ticks := slidercore.AppendPrecisionTicks(tickBuf[:0], geom, int(rawTicks))
			if len(ticks) > slidercore.PrecisionMaxTicks {
				t.Fatalf("precision ticks exceeded max: %d", len(ticks))
			}
			for _, tk := range ticks {
				checkFiniteRect(t, "precisionTick", tk.Rect)
			}
		}

		thumb := slidercore.ComputePrecisionThumb(uFillA, uCy, uFillB, uInset, 2, 2, 2, rtl, true, true)
		checkFiniteRect(t, "thumbOuter", thumb.OuterRect)
		checkFiniteRect(t, "thumbInner", thumb.InnerRect)
		if thumb.HasHalo {
			checkFiniteRect(t, "thumbHalo", thumb.HaloRect)
		}

		if ring, rad, sw, ok := slidercore.FocusRingGeometry(slidercore.Rect{X: ux, Y: uy, W: uw, H: uh}, uInset, uCy, uFillA, 2); ok {
			checkFiniteRect(t, "focusRing", ring)
			if !slidercore.IsFinite32(rad) || rad < 0 || !slidercore.IsFinite32(sw) || sw <= 0 {
				t.Fatalf("FocusRingGeometry invalid: rad=%v sw=%v", rad, sw)
			}
		}

		var commit slidercore.ElasticCommit
		commit.Begin(startV)
		commit.Preview(previewV)
		if rtl {
			_, _ = commit.Abort(currentV)
		} else {
			_ = commit.Release(currentV)
		}
		if commit.Active() {
			t.Fatal("ElasticCommit stayed active after Release/Abort")
		}
	})
}
