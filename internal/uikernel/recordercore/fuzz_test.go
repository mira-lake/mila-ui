package recordercore

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func float32FromBytes(b []byte, i int) float32 {
	if i*4+4 > len(b) {
		return 0
	}
	u := uint32(b[i*4]) | uint32(b[i*4+1])<<8 | uint32(b[i*4+2])<<16 | uint32(b[i*4+3])<<24
	return math.Float32frombits(u)
}

func FuzzWaveformSamplingAndBarGeometry(f *testing.F) {
	f.Add([]byte{0, 0, 0x40, 0x3f, 0, 0, 0x80, 0x3f}, []byte{0, 0, 0x80, 0x3f, 0, 0, 0, 0x3f}, float32(10), float32(5), float32(220), float32(28), float32(25), int64(50), int64(30), uint8(0))
	f.Add([]byte{}, []byte{0, 0, 0xc0, 0x7f, 0, 0, 0x80, 0x7f}, float32(math.NaN()), float32(0), float32(100), float32(20), float32(16), int64(-100), int64(0), uint8(3))
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0x80, 0x3f, 0, 0, 0x40, 0x3f}, []byte{0, 0, 0x80, 0x3f, 0, 0, 0x40, 0x3f, 0, 0, 0, 0x3f}, float32(0), float32(0), float32(1e30), float32(28), float32(25), int64(70), int64(15), uint8(0))

	f.Fuzz(func(t *testing.T, rawA, rawB []byte, bx, by, bw, bh, amp float32, dtUpdateMS, dtPaintMS int64, flags uint8) {
		reduced := flags&1 != 0
		paused := flags&2 != 0
		appendShift := int((flags >> 2) & 7)

		decode := func(raw []byte) []float32 {
			n := min(len(raw)/4, WaveformBars+12)
			out := make([]float32, n)
			for i := range n {
				out[i] = float32FromBytes(raw, i)
			}
			return out
		}
		sA := decode(rawA)
		sB := decode(rawB)
		if appendShift > 0 && len(sA) > appendShift {
			// Construct a genuine overlapping append on some fuzz iterations.
			sB = append(append([]float32(nil), sA[appendShift:]...), sB[:min(len(sB), appendShift)]...)
		}

		// Independent reference oracle for NormalizeSamples.
		refNormalize := func(src []float32) ([WaveformBars]float32, int) {
			var want [WaveformBars]float32
			n := len(src)
			if n > WaveformBars {
				src = src[n-WaveformBars:]
				n = WaveformBars
			}
			for i := range n {
				v := src[i]
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
					v = 0
				} else if v > 1 {
					v = 1
				}
				want[WaveformBars-n+i] = v
			}
			return want, n
		}

		arrA, nA := NormalizeSamples(sA)
		wantA, wantNA := refNormalize(sA)
		if arrA != wantA || nA != wantNA {
			t.Fatalf("NormalizeSamples mismatch: got (%d) want (%d)", nA, wantNA)
		}
		arrB, nB := NormalizeSamples(sB)
		wantB, wantNB := refNormalize(sB)
		if arrB != wantB || nB != wantNB {
			t.Fatalf("NormalizeSamples(B) mismatch: got (%d) want (%d)", nB, wantNB)
		}

		t0 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		clampDur := func(ms int64) time.Duration {
			const limit = 1 << 30
			if ms < -limit {
				ms = -limit
			} else if ms > limit {
				ms = limit
			}
			return time.Duration(ms) * time.Millisecond
		}
		t1 := t0.Add(clampDur(dtUpdateMS))
		t2 := t1.Add(clampDur(dtPaintMS))

		var wm WaveformMotion
		wm.Reset(arrA, nA, t0)
		if wm.Changed(arrB, nB) {
			wm.Update(arrB, nB, t1, defaultWaveformTiming)
		}

		var frame WaveformFrame
		bounds := Rect{X: bx, Y: by, W: bw, H: bh}
		BuildWaveformFrame(&frame, &wm, bounds, amp, t2, reduced, paused)

		// Independent invariants on emitted geometry.
		if frame.RailCount < 0 || frame.RailCount > WaveformBars {
			t.Fatalf("RailCount out of range: %d", frame.RailCount)
		}
		if frame.BarCount < 0 || frame.BarCount > WaveformBars*2 {
			t.Fatalf("BarCount out of range: %d", frame.BarCount)
		}
		if (reduced || paused) && frame.NeedsFrame {
			t.Fatalf("NeedsFrame=true under reduced=%v paused=%v", reduced, paused)
		}
		validBounds := isFinite(bx) && isFinite(by) && isFinite(bw) && isFinite(bh) && bw > 0 && bh > 0
		if !validBounds {
			if frame.RailCount != 0 || frame.BarCount != 0 || frame.NeedsFrame {
				t.Fatalf("invalid bounds emitted frame: %+v", frame)
			}
			return
		}
		for i := range frame.RailCount {
			d := frame.Rail[i]
			if !d.Rect.allFinite() || d.Rect.W != 2 || d.Rect.H != 2 || !isFinite(d.Alpha) || d.Alpha < 0 || d.Alpha > 1 {
				t.Fatalf("invalid rail dot[%d]: %+v", i, d)
			}
		}
		for i := range frame.BarCount {
			b := frame.Bars[i]
			if !b.Rect.allFinite() || b.Rect.W != 2 || b.Rect.H <= 2 || !isFinite(b.Alpha) || b.Alpha < 0 || b.Alpha > 1 || !isFinite(b.InkMix) || b.InkMix < 0 || b.InkMix > 1 {
				t.Fatalf("invalid bar[%d]: %+v", i, b)
			}
		}
	})
}

func FuzzInPlaceEqualizerAndPulse(f *testing.F) {
	f.Add([]byte{0, 0, 0x40, 0x3f, 0, 0, 0x80, 0x3f}, float32(10), float32(10), float32(36), float32(36), float32(0.8), int64(350), int64(1500), uint8(0))
	f.Add([]byte{}, float32(0), float32(0), float32(28), float32(28), float32(1), int64(-200), int64(0), uint8(7))
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, float32(5), float32(5), float32(40), float32(40), float32(float32(math.NaN())), int64(500), int64(1500), uint8(0))

	f.Fuzz(func(t *testing.T, rawSamples []byte, bx, by, bw, bh, reveal float32, elapsedMS, periodMS int64, flags uint8) {
		reduced := flags&1 != 0
		paused := flags&2 != 0
		strokeElev := flags&4 != 0
		size := Size((flags >> 3) % 4)
		m := MetricsFor(size)

		n := min(len(rawSamples)/4, 12)
		var samples []float32
		if n > 0 {
			samples = make([]float32, n)
			for i := range n {
				samples[i] = float32FromBytes(rawSamples, i)
			}
		}

		// Independent oracle for RecentInPlaceSamples.
		sig := RecentInPlaceSamples(samples)
		if len(samples) == 0 {
			if sig.Supplied || sig.Energy != 0 {
				t.Fatalf("empty samples gave %+v", sig)
			}
		} else {
			if !sig.Supplied {
				t.Fatal("non-empty samples gave Supplied=false")
			}
			var wantSum float64
			anyAudible := false
			for i := range InPlaceEqBarCount {
				idx := len(samples) - InPlaceEqBarCount + i
				if idx < 0 {
					idx = 0
				}
				v := samples[idx]
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
					v = 0
				} else if v > 1 {
					v = 1
				}
				if sig.Bins[i] != v {
					t.Fatalf("bin[%d] = %v, want %v", i, sig.Bins[i], v)
				}
				if v > 0.001 {
					anyAudible = true
				}
				wantSum += float64(v)
			}
			if math.Abs(float64(sig.Energy)-wantSum/4) > 1e-5 {
				t.Fatalf("energy = %v, want %v", sig.Energy, wantSum/4)
			}
			_ = anyAudible
		}

		t0 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		clampDur := func(ms int64) time.Duration {
			const limit = 1 << 30
			if ms < -limit {
				ms = -limit
			} else if ms > limit {
				ms = limit
			}
			return time.Duration(ms) * time.Millisecond
		}
		now := t0.Add(clampDur(elapsedMS))
		period := clampDur(periodMS)
		bounds := Rect{X: bx, Y: by, W: bw, H: bh}

		// Check pulse ring oracle.
		pf := SampleInPlacePulse(bounds, now, t0, period, sig, paused, strokeElev)
		if pf.Visible {
			if !pf.Ring.allFinite() || pf.Ring.W <= 0 || pf.Ring.H <= 0 {
				t.Fatalf("invalid visible pulse ring: %+v", pf)
			}
			minA, maxA := float32(0.04), float32(0.22)
			if strokeElev {
				minA, maxA = 0.08, 0.32
			}
			if !isFinite(pf.Alpha) || pf.Alpha < minA-1e-5 || pf.Alpha > maxA+1e-5 {
				t.Fatalf("pulse alpha %v outside [%v, %v]", pf.Alpha, minA, maxA)
			}
			if (paused || period <= 0) && pf.NeedsFrame {
				t.Fatalf("pulse requested frame when paused=%v period=%v", paused, period)
			}
		}

		// Check equalizer oracle.
		eq := SampleInPlaceEqualizer(bounds, testInPlaceSpecs, sig, reveal, reduced, paused, now, t0, m)
		validBounds := isFinite(bx) && isFinite(by) && isFinite(bw) && isFinite(bh) && bw > 0 && bh > 0
		if eq.Valid != validBounds {
			t.Fatalf("eq.Valid = %v, want %v", eq.Valid, validBounds)
		}
		if !eq.Valid {
			return
		}
		if (reduced || paused) && eq.NeedsFrame {
			t.Fatalf("equalizer requested frame under reduced=%v paused=%v", reduced, paused)
		}
		allSilent := sig.Supplied && sig.Bins[0] <= 0.001 && sig.Bins[1] <= 0.001 && sig.Bins[2] <= 0.001 && sig.Bins[3] <= 0.001
		if allSilent && eq.NeedsFrame {
			t.Fatal("supplied silence requested equalizer animation frame")
		}
		for i, bar := range eq.Bars {
			if !bar.Rect.allFinite() || bar.Rect.W != m.EqBarWidth {
				t.Fatalf("bar[%d] invalid rect: %+v", i, bar)
			}
			if bar.Rect.H < m.EqMinHeight-1e-4 || bar.Rect.H > m.EqMaxHeight+1e-4 {
				t.Fatalf("bar[%d].H = %v outside [%v, %v]", i, bar.Rect.H, m.EqMinHeight, m.EqMaxHeight)
			}
			if allSilent && math.Abs(float64(bar.Rect.H-m.EqMinHeight)) > 1e-4 {
				t.Fatalf("silent bar[%d].H = %v, want baseline %v", i, bar.Rect.H, m.EqMinHeight)
			}
			if !isFinite(bar.MixWeight) || bar.MixWeight < 0 || bar.MixWeight > 1 {
				t.Fatalf("bar[%d].MixWeight = %v out of [0,1]", i, bar.MixWeight)
			}
			if i > 0 && math.Abs(float64(bx)) < 1e6 && math.Abs(float64(bw)) < 1e6 {
				if bar.Rect.X < eq.Bars[i-1].Rect.X {
					t.Fatalf("bars not monotonically left-to-right: %v < %v", bar.Rect.X, eq.Bars[i-1].Rect.X)
				}
			}
		}
	})
}

func FuzzSlidePlacementAndRTLMirroring(f *testing.F) {
	f.Add(float32(760), float32(10), float32(740), float32(20), float32(40), float32(320), float32(1), uint8(0))
	f.Add(float32(300), float32(0), float32(0), float32(250), float32(40), float32(320), float32(0), uint8(3))
	f.Add(float32(180), float32(10), float32(160), float32(10), float32(28), float32(200), float32(0.5), uint8(2))
	f.Add(float32(math.NaN()), float32(math.NaN()), float32(math.Inf(1)), float32(-50), float32(0), float32(-1), float32(math.NaN()), uint8(1))
	// Normal RTL mirror seeds exercising SlideLeft (flags=4,5) and SlideRight (flags=8,10).
	f.Add(float32(760), float32(0), float32(0), float32(120), float32(40), float32(320), float32(1), uint8(4))
	f.Add(float32(760), float32(0), float32(0), float32(580), float32(36), float32(280), float32(1), uint8(5))
	f.Add(float32(760), float32(0), float32(0), float32(600), float32(40), float32(320), float32(1), uint8(8))
	f.Add(float32(420), float32(0), float32(0), float32(20), float32(28), float32(200), float32(1), uint8(10))
	// Float32 rounding boundary near the 80 DIP two-action reversal threshold.
	f.Add(float32(1000), float32(0), float32(0), float32(39.99999), float32(40), float32(320), float32(1), uint8(4))

	f.Fuzz(func(t *testing.T, winW, sbX, sbW, anchorX, anchorW, reqW, amount float32, flags uint8) {
		size := Size(flags % 4)
		exp := Expansion((flags >> 2) % 5)
		phase := Phase((flags >> 5) % 4)
		m := MetricsFor(size)

		// Independent oracle table for size slot, min width, and two-action threshold.
		var wantSlot, wantMinW, wantMinTwo float32
		switch size {
		case SizeMedium:
			wantSlot, wantMinW, wantMinTwo = 36, 144, 72
		case SizeSmall:
			wantSlot, wantMinW, wantMinTwo = 28, 128, 56
		default:
			wantSlot, wantMinW, wantMinTwo = 40, 160, 80
		}
		finite32 := func(v float32) bool {
			return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
		}
		wantW := reqW
		if !finite32(wantW) || wantW <= 0 {
			wantW = 320
		}
		if wantW < wantMinW {
			wantW = wantMinW
		}

		in := SlidePlacementInput{
			WindowWidth:  winW,
			SlideBounds:  Rect{X: sbX, W: sbW},
			AnchorBounds: Rect{X: anchorX, W: anchorW, H: wantSlot},
			Expansion:    exp,
			Phase:        phase,
			Width:        reqW,
			Amount:       amount,
			Metrics:      m,
		}
		var s StripState
		r1 := s.ResolveSlidePlacement(in)
		r2 := s.ResolveSlidePlacement(in)

		// Independent invariants.
		if !finite32(r1.Extent) || r1.Extent <= 0 || r1.Extent > wantW+1e-3 {
			t.Fatalf("extent %v outside (0, %v]", r1.Extent, wantW)
		}
		if r2.NeedsMeasure {
			t.Fatalf("second identical ResolveSlidePlacement still requested NeedsMeasure: %+v", r2)
		}
		if r1.Right != r2.Right || r1.Extent != r2.Extent {
			t.Fatalf("placement not idempotent on identical repeat: %+v vs %+v", r1, r2)
		}

		// Independent RTL horizontal mirroring oracle on well-formed finite coordinates.
		if finite32(winW) && winW >= wantSlot*2 && winW <= 10000 &&
			finite32(anchorX) && anchorX >= 0 && anchorX+wantSlot <= winW &&
			finite32(anchorW) && anchorW > 0 &&
			(!finite32(sbW) || sbW <= 0) &&
			(exp == ExpansionSlideLeft || exp == ExpansionSlideRight) {
			mirrorX := winW - anchorX - wantSlot
			oppositeExp := ExpansionSlideRight
			if exp == ExpansionSlideRight {
				oppositeExp = ExpansionSlideLeft
			}
			var sMirror StripState
			rm := sMirror.ResolveSlidePlacement(SlidePlacementInput{
				WindowWidth:  winW,
				AnchorBounds: Rect{X: mirrorX, W: anchorW, H: wantSlot},
				Expansion:    oppositeExp,
				Phase:        phase,
				Width:        reqW,
				Amount:       amount,
				Metrics:      m,
			})
			// Single-precision mirrorX = winW - anchorX - slot can round onto the
			// opposite side of wantMinTwo when anchorX sits within 1 ULP of the
			// threshold (e.g. 39.99999 + 40 < 80 while 1000 - 920 == 80). Assert
			// mirror symmetry whenever both classifications match symmetrically.
			origLeft := max(wantSlot, anchorX+wantSlot)
			origRight := max(wantSlot, winW-anchorX)
			mirLeft := max(wantSlot, mirrorX+wantSlot)
			mirRight := max(wantSlot, winW-mirrorX)
			sameThresholds := (origLeft < wantMinTwo) == (mirRight < wantMinTwo) &&
				(origRight < wantMinTwo) == (mirLeft < wantMinTwo)
			if sameThresholds {
				if rm.Right == r1.Right {
					t.Fatalf("RTL mirror of %v did not flip side: orig=%+v mirror=%+v (win=%v anchorX=%v mirrorX=%v)", exp, r1, rm, winW, anchorX, mirrorX)
				}
				if math.Abs(float64(rm.Extent-r1.Extent)) > 2e-3 {
					t.Fatalf("RTL mirror changed extent: orig=%v mirror=%v", r1.Extent, rm.Extent)
				}
			}
		}

		// Two-action safety oracle on well-formed finite inputs without custom SlideBounds.
		if finite32(winW) && winW >= 0 && winW <= 10000 &&
			finite32(anchorX) && anchorX >= -1000 && anchorX <= 10000 &&
			finite32(anchorW) && anchorW > 0 &&
			(!finite32(sbW) || sbW <= 0) {
			leftSpace := max(wantSlot, anchorX+wantSlot)
			rightSpace := max(wantSlot, winW-anchorX)
			if r1.Right && rightSpace < wantMinTwo && leftSpace >= wantMinTwo {
				t.Fatalf("chose right (%v < %v) when left (%v) fit two actions", rightSpace, wantMinTwo, leftSpace)
			}
			if !r1.Right && leftSpace < wantMinTwo && rightSpace >= wantMinTwo {
				t.Fatalf("chose left (%v < %v) when right (%v) fit two actions", leftSpace, wantMinTwo, rightSpace)
			}
		}
	})
}

func FuzzDurationFormatting(f *testing.F) {
	f.Add(int64(0), int64(0))
	f.Add(int64(-5_000_000_000), int64(500_000_000))
	f.Add(int64(65_000_000_000), int64(999_999_999))
	f.Add(int64(math.MinInt64), int64(1))
	f.Add(int64(math.MaxInt64), int64(0))

	f.Fuzz(func(t *testing.T, rawNS, subNS int64) {
		d := time.Duration(rawNS)
		// Independent oracle using fmt.Sprintf.
		wantSecs := int64(0)
		if d > 0 {
			wantSecs = int64(d / time.Second)
		}
		want := fmt.Sprintf("%d:%02d", wantSecs/60, wantSecs%60)

		var buf [32]byte
		if got := string(appendElapsed(buf[:0], d)); got != want {
			t.Fatalf("appendElapsed(%v) = %q, want %q", d, got, want)
		}

		var strip StripState
		var inPlace InPlaceState
		if got := strip.FormatElapsed(d); got != want {
			t.Fatalf("StripState.FormatElapsed(%v) = %q, want %q", d, got, want)
		}
		if got := inPlace.FormatElapsed(d); got != want {
			t.Fatalf("InPlaceState.FormatElapsed(%v) = %q, want %q", d, got, want)
		}

		// Within the same positive whole second, adding sub-second remainder keeps identical text.
		if d >= 0 && rawNS <= math.MaxInt64-int64(time.Second) {
			rem := d % time.Second
			delta := subNS % int64(time.Second)
			if delta < 0 {
				delta = -delta
			}
			if rem+time.Duration(delta) < time.Second {
				d2 := d + time.Duration(delta)
				if got2 := strip.FormatElapsed(d2); got2 != want {
					t.Fatalf("same-second cached reading drifted: %q vs %q", got2, want)
				}
			}
		}

		// Settling closed or returning Idle clears retained elapsed string.
		strip.ResolveContent(PhaseIdle, 0, nil, 0)
		if strip.elapsed.valid || strip.elapsed.text != "" {
			t.Fatalf("strip retained elapsed cache after close: %+v", strip.elapsed)
		}
		inPlace.SyncPhase(PhaseIdle, InPlaceStart, time.Time{}, false, false)
		if inPlace.elapsed.valid || inPlace.elapsed.text != "" {
			t.Fatalf("inPlace retained elapsed cache after Idle: %+v", inPlace.elapsed)
		}
	})
}

func FuzzRecorderStateAndFeedbackTransitions(f *testing.F) {
	// Pairs of (stateByte, inputEventByte) covering press+release, cross-phase
	// press+intermediate-build+release, canceled release, and key repeat.
	f.Add([]byte{0x70, 0x05, 0x70, 0x06, 0x71, 0x05, 0x72, 0x06, 0x70, 0x38})
	f.Add([]byte{0x70, 0x05, 0x71, 0x86, 0x71, 0x07, 0x71, 0x06, 0x70, 0x28})
	f.Add([]byte{0xff, 0x10, 0x25, 0x73, 0xaa, 0x01, 0x02, 0x00})

	f.Fuzz(func(t *testing.T, script []byte) {
		t0 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		var strip StripState
		var slots ActionSlots
		var inPlace InPlaceState

		// Independent shadow model tracking strip phase and in-place press/release state.
		var prevStripPhase Phase
		var shRendered InPlaceAction
		var shPressed InPlaceAction
		var shRejectRelease bool
		shInit := false

		for step := 0; step+1 < len(script) && step < 128; step += 2 {
			op := script[step]
			ev := script[step+1]

			phase := Phase(op & 3)
			normPhase := phase
			if normPhase > PhaseProcessing {
				normPhase = PhaseIdle
			}
			disabled := (op>>2)&1 != 0
			hidden := (op>>3)&1 != 0
			hasCancel := (op>>4)&1 != 0
			hasStart := (op>>5)&1 != 0
			hasConfirm := (op>>6)&1 != 0
			focusWithin := (op>>7)&1 != 0
			now := t0.Add(time.Duration(step/2) * 40 * time.Millisecond)

			// 1. Strip state, action slot refresh, and focus oracle.
			sf := strip.BeginFrame(phase, now, disabled, hidden, false)
			if sf.PrevPhase != prevStripPhase || sf.Active != (normPhase != PhaseIdle) || sf.Unavailable != (disabled || hidden) || sf.PhaseChanged != (normPhase != prevStripPhase) {
				t.Fatalf("step %d BeginFrame mismatch: %+v", step, sf)
			}
			avail := ActionAvailability{
				Phase:       phase,
				Unavailable: sf.Unavailable,
				HasStart:    hasStart,
				HasConfirm:  hasConfirm,
				HasCancel:   hasCancel,
			}
			slots.Refresh(avail, func() {}, func() {}, func() {})
			if slots.CanDispatch(ActionStart) != (!sf.Unavailable && normPhase == PhaseIdle && hasStart) {
				t.Fatalf("step %d ActionStart oracle mismatch", step)
			}
			if slots.CanDispatch(ActionConfirm) != (!sf.Unavailable && normPhase == PhaseRecording && hasConfirm) {
				t.Fatalf("step %d ActionConfirm oracle mismatch", step)
			}
			if slots.CanDispatch(ActionCancel) != (!sf.Unavailable && normPhase != PhaseIdle && hasCancel) {
				t.Fatalf("step %d ActionCancel oracle mismatch", step)
			}

			cancelEnabled := !sf.Unavailable && normPhase != PhaseIdle && hasCancel
			anchorEnabled := !sf.Unavailable && HasAnchorAction(normPhase, hasStart, hasConfirm)
			moveFocus := sf.PhaseChanged && focusWithin
			ft := ResolveStripFocus(moveFocus, sf.PrevPhase, normPhase, hasCancel, cancelEnabled, anchorEnabled)
			if ft == FocusCancel && !cancelEnabled {
				t.Fatalf("step %d focused disabled Cancel", step)
			}
			if ft == FocusAnchor && !anchorEnabled {
				t.Fatalf("step %d focused disabled Anchor", step)
			}

			amount := float32(0)
			if sf.Active {
				amount = 1
			}
			_, _, _, show := strip.ResolveContent(phase, time.Duration(step/2)*time.Second, []float32{0.4, 0.7}, amount)
			if !sf.Active && !show && strip.exitCount != 0 {
				t.Fatalf("step %d closed strip retained %d exit samples", step, strip.exitCount)
			}
			strip.CommitPhase(phase)
			prevStripPhase = normPhase

			// 2. In-place state & bidirectional press/release/cancel/key shadow oracle.
			plan := ResolveInPlaceAction(phase, disabled, hasStart, hasConfirm)
			if !shInit {
				shRendered = plan.Action
				shInit = true
			}
			_ = inPlace.SyncPhase(phase, plan.Action, now, false, disabled || hidden)

			// Optional intermediate build before pointer/key event.
			if (ev>>7)&1 != 0 {
				if shPressed != plan.Action {
					shPressed = InPlaceNoAction
				}
				wantMid := plan.Action != InPlaceNoAction && plan.Action == shRendered
				if shRejectRelease {
					wantMid = false
					shRejectRelease = false
				}
				shRendered = plan.Action
				if gotMid := inPlace.AllowClick(plan.Action, false); gotMid != wantMid {
					t.Fatalf("step %d intermediate AllowClick = %v, want %v", step, gotMid, wantMid)
				}
			}

			// Independent pointer event: 0=none, 1=down, 2=up, 3=canceled up.
			isPrimary := (ev>>2)&1 != 0
			switch ev & 3 {
			case 1:
				inPlace.ObservePointer(isPrimary, true, false, false)
				if isPrimary {
					shPressed = shRendered
					shRejectRelease = false
				}
			case 2:
				inPlace.ObservePointer(isPrimary, false, true, false)
				if isPrimary {
					shRejectRelease = shPressed == InPlaceNoAction || shPressed != shRendered
					shPressed = InPlaceNoAction
				}
			case 3:
				inPlace.ObservePointer(isPrimary, false, true, true)
				if isPrimary {
					shRejectRelease = false
					shPressed = InPlaceNoAction
				}
			}

			// Independent key-down event.
			if (ev>>3)&1 != 0 {
				repeat := (ev>>4)&1 != 0
				modsZero := (ev>>5)&1 != 0
				gotConsume := inPlace.ObserveKeyDown(modsZero, true, repeat)
				wantConsume := modsZero && repeat
				if gotConsume != wantConsume {
					t.Fatalf("step %d ObserveKeyDown(modsZero=%v, repeat=%v) = %v, want %v", step, modsZero, repeat, gotConsume, wantConsume)
				}
				if modsZero && !repeat {
					shRejectRelease = false
				}
			}

			buttonHeld := (ev>>6)&1 != 0
			if shPressed != plan.Action {
				shPressed = InPlaceNoAction
			}
			wantAllow := plan.Action != InPlaceNoAction && plan.Action == shRendered
			if shRejectRelease && !buttonHeld {
				wantAllow = false
				shRejectRelease = false
			}
			shRendered = plan.Action
			if gotAllow := inPlace.AllowClick(plan.Action, buttonHeld); gotAllow != wantAllow {
				t.Fatalf("step %d AllowClick(action=%v, held=%v) = %v, want %v", step, plan.Action, buttonHeld, gotAllow, wantAllow)
			}
		}
	})
}
