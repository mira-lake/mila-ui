package slidercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

func TestBubbleFormattingTrackerPlacementAndOutline(t *testing.T) {
	if got := slidercore.FormatBubbleValue(math.NaN(), 0, 100, 0, nil); got != "NaN" {
		t.Fatalf("FormatBubbleValue NaN = %q", got)
	}
	if got := slidercore.FormatBubbleValue(math.Inf(1), 0, 100, 0, func(v float64) string { return "inf" }); got != "inf" {
		t.Fatalf("FormatBubbleValue custom Inf = %q", got)
	}
	if got := slidercore.FormatBubbleValue(math.Copysign(0, -1), 0, 100, 1, nil); got != "0" {
		t.Fatalf("FormatBubbleValue -0 = %q", got)
	}
	if got := slidercore.FormatBubbleValue(42, 0, 100, 1, func(float64) string { return "42%" }); got != "42%" {
		t.Fatalf("FormatBubbleValue custom = %q", got)
	}
	// Continuous spans.
	for _, tc := range []struct {
		v, lo, hi, step float64
		want            string
	}{
		{42.3, 0, 100, 0, "42"},
		{1.25, 0, 5, 0, "1.2"},
		{0.256, 0, 1, 0, "0.26"},
		{0.0567, 0, 0.1, 0, "0.057"},
		{0.00123, 0, 0.01, 0, "0.00123"},
		{1e-9, 0, 1, 1e-8, "1e-09"},
		{2e12, 0, 5e12, 0, "2e+12"},
		{-1e-6, -1, 1, 0, "0.0"},
		{-1e-6, -1, 1, 0.1, "-1e-06"},
		{1e-5, 0, 1, 0.01, "1e-05"},
		{0, 0, 0.001, 0, "0"},
	} {
		if got := slidercore.FormatBubbleValue(tc.v, tc.lo, tc.hi, tc.step, nil); got != tc.want {
			t.Errorf("FormatBubbleValue(%v,%v,%v,%v) = %q, want %q", tc.v, tc.lo, tc.hi, tc.step, got, tc.want)
		}
	}

	// BubbleTracker lifecycle, key-step dwell, and tilt inertia.
	var bt slidercore.BubbleTracker
	t0 := time.Unix(1000, 0)
	dec := bt.ResolveFrame(slidercore.BubbleFrameInput{
		Now:          t0,
		KeyStepHold:  900 * time.Millisecond,
		Visible:      true,
		WindowActive: true,
		HasFocus:     true,
		KeyStepFired: true,
	})
	if !dec.BubbleActive || dec.KeyStepRemaining != 900*time.Millisecond || dec.Still || dec.HardCut {
		t.Fatalf("ResolveFrame keyStep = %+v", dec)
	}
	decExp := bt.ResolveFrame(slidercore.BubbleFrameInput{
		Now:          t0.Add(time.Second),
		KeyStepHold:  900 * time.Millisecond,
		Visible:      true,
		WindowActive: true,
		HasFocus:     true,
	})
	if decExp.BubbleActive || decExp.KeyStepRemaining != 0 {
		t.Fatalf("ResolveFrame expired = %+v", decExp)
	}
	bt.ArmKeyStep(t0, 0)
	if active, rem := bt.KeyStepRemaining(t0, true); active || rem != 0 {
		t.Fatalf("zero hold key step = (%v, %v)", active, rem)
	}
	decDis := bt.ResolveFrame(slidercore.BubbleFrameInput{
		Now:          t0,
		KeyStepHold:  900 * time.Millisecond,
		Disabled:     true,
		Visible:      true,
		WindowActive: true,
	})
	if !decDis.Still || !decDis.HardCut || decDis.BubbleActive {
		t.Fatalf("ResolveFrame disabled = %+v", decDis)
	}
	bt.Reset()
	if bt.HasAnchor() || bt.Label() != "" {
		t.Fatal("Reset should clear anchor and label")
	}

	bt.SetAnchor(100, 40, 58, "50")
	if !bt.HasAnchor() || bt.Label() != "50" {
		t.Fatal("SetAnchor failed")
	}
	bt.SetAnchor(float32(math.NaN()), 40, 58, "51")
	ax, at, ab := bt.Anchor()
	if ax != 100 || at != 40 || ab != 58 || bt.Label() != "51" {
		t.Fatalf("SetAnchor NaN should preserve anchor: (%v,%v,%v) %q", ax, at, ab, bt.Label())
	}
	bt.SetLastThumbIdx(1)
	if bt.LastThumbIdx() != 1 {
		t.Fatal("SetLastThumbIdx failed")
	}

	// Velocity/tilt ramp, reversal, hold, decay to zero.
	tilt, sched := bt.SampleTiltTarget(t0, true, false, 0, 100)
	if tilt != 0 || sched != slidercore.BubbleScheduleNone {
		t.Fatalf("initial tilt = (%v, %v)", tilt, sched)
	}
	tilt, sched = bt.SampleTiltTarget(t0.Add(16*time.Millisecond), true, false, 0, 160)
	if tilt >= 0 || math.Abs(float64(tilt)) > slidercore.BubbleMaxTiltDeg || sched != slidercore.BubbleScheduleNone {
		t.Fatalf("rightward drag tilt = (%v, %v)", tilt, sched)
	}
	// Direction reversal flips tilt sign.
	tiltRev, _ := bt.SampleTiltTarget(t0.Add(32*time.Millisecond), true, false, 0, 80)
	if tiltRev <= 0 {
		t.Fatalf("reversal tilt = %v, want > 0", tiltRev)
	}
	// Same timestamp movement branch.
	_, _ = bt.SampleTiltTarget(t0.Add(32*time.Millisecond), true, false, 0, 60)
	// Brief idle within hold window asks for IdlePoll.
	_, sched = bt.SampleTiltTarget(t0.Add(42*time.Millisecond), true, false, 0, 60)
	if sched != slidercore.BubbleScheduleIdlePoll {
		t.Fatalf("within hold window sched = %v, want IdlePoll", sched)
	}
	// Past hold window asks for Frame and decays smoothly to zero.
	cur := t0.Add(80 * time.Millisecond)
	settled := false
	for range 60 {
		_, sched = bt.SampleTiltTarget(cur, true, false, 0, 60)
		if sched == slidercore.BubbleScheduleNone {
			settled = true
			break
		}
		cur = cur.Add(16 * time.Millisecond)
	}
	if !settled {
		t.Fatal("bubble tilt velocity did not settle to zero")
	}
	// Release resets velocity immediately.
	if tilt, sched = bt.SampleTiltTarget(cur, false, false, 0, 60); tilt != 0 || sched != slidercore.BubbleScheduleNone {
		t.Fatalf("release tilt = (%v, %v)", tilt, sched)
	}

	// Placement above vs flipped below.
	above := slidercore.ComputeBubblePlacement(slidercore.BubblePlacementInput{
		TextWidth: 30, AnchorX: 200, AnchorTop: 100, AnchorBot: 118,
		ViewportW: 400, ViewportH: 300, Open: 1, Tilt: 20,
	})
	if above.Flipped || above.PivotY != 1 || above.DrawTilt != float32(slidercore.BubbleMaxTiltDeg) || above.Scale != 1 || above.Opacity != 1 {
		t.Fatalf("placement above = %+v", above)
	}
	below := slidercore.ComputeBubblePlacement(slidercore.BubblePlacementInput{
		TextWidth: 30, AnchorX: 10, AnchorTop: 12, AnchorBot: 30,
		ViewportW: 400, ViewportH: 300, Open: -10, Tilt: 10,
	})
	if !below.Flipped || below.PivotY != 0 || below.DrawTilt != -10 || below.Scale != 0.05 || below.Opacity != 0 || below.Left != slidercore.BubbleEdgeMargin {
		t.Fatalf("placement below = %+v", below)
	}
	// Normal spring overshoot preserves unclamped lift and scale while keeping opacity in [0,1].
	overshoot := slidercore.ComputeBubblePlacement(slidercore.BubblePlacementInput{
		TextWidth: 30, AnchorX: 200, AnchorTop: 100, AnchorBot: 118,
		ViewportW: 400, ViewportH: 300, Open: 1.15, Tilt: 0,
	})
	wantOvershootTop := float32(100) - slidercore.BubbleThumbGap - (slidercore.BubbleCapsuleHeight + slidercore.BubbleTipHeight) + (1-1.15)*slidercore.BubbleLiftDistance
	if math.Abs(float64(overshoot.Top-wantOvershootTop)) > 1e-4 || overshoot.Scale <= 1 || overshoot.Opacity != 1 {
		t.Fatalf("placement overshoot = %+v, want top=%v", overshoot, wantOvershootTop)
	}
	// Extreme finite float32 inputs saturate cleanly without producing Inf/NaN.
	for _, extreme := range []slidercore.BubblePlacementInput{
		{TextWidth: 30, AnchorX: math.MaxFloat32, AnchorTop: math.MaxFloat32, AnchorBot: math.MaxFloat32, ViewportW: 400, ViewportH: 300, Open: math.MaxFloat32, Tilt: 5},
		{TextWidth: 30, AnchorX: -math.MaxFloat32, AnchorTop: -math.MaxFloat32, AnchorBot: -math.MaxFloat32, ViewportW: 400, ViewportH: 300, Open: -math.MaxFloat32, Tilt: -5},
		{TextWidth: math.MaxFloat32, AnchorX: 0, AnchorTop: -math.MaxFloat32, AnchorBot: math.MaxFloat32, ViewportW: 0, ViewportH: 0, Open: math.MaxFloat32, Tilt: 0},
	} {
		ep := slidercore.ComputeBubblePlacement(extreme)
		if !slidercore.IsFinite32(ep.Width) || !slidercore.IsFinite32(ep.Height) ||
			!slidercore.IsFinite32(ep.Left) || !slidercore.IsFinite32(ep.Top) ||
			!slidercore.IsFinite32(ep.TipX) || !slidercore.IsFinite32(ep.PivotX) ||
			!slidercore.IsFinite32(ep.Scale) || !slidercore.IsFinite32(ep.Opacity) ||
			!slidercore.IsFinite32(ep.DrawTilt) {
			t.Fatalf("extreme placement non-finite: %+v", ep)
		}
		var extOps [16]slidercore.PathOp
		for _, op := range slidercore.AppendBubbleOutline(extOps[:0], ep.Left, ep.Top, ep.Width, slidercore.BubbleCapsuleHeight, slidercore.BubbleCapsuleRadius, ep.TipX, slidercore.BubbleTipWidth, slidercore.BubbleTipHeight, ep.Flipped) {
			if !slidercore.IsFinite32(op.X1) || !slidercore.IsFinite32(op.Y1) ||
				!slidercore.IsFinite32(op.X2) || !slidercore.IsFinite32(op.Y2) ||
				!slidercore.IsFinite32(op.X3) || !slidercore.IsFinite32(op.Y3) {
				t.Fatalf("extreme outline op non-finite: %+v", op)
			}
		}
	}

	// Outline ops and zero-alloc check.
	var opsBuf [16]slidercore.PathOp
	for _, flipped := range []bool{false, true} {
		ops := slidercore.AppendBubbleOutline(opsBuf[:0], 10, 20, 48, 24, 10, 24, 10, 4.5, flipped)
		if len(ops) != 14 || ops[0].Kind != slidercore.PathMoveTo || ops[len(ops)-1].Kind != slidercore.PathClose {
			t.Fatalf("flipped=%v outline len=%d", flipped, len(ops))
		}
	}
	allocs := testing.AllocsPerRun(200, func() {
		_ = slidercore.AppendBubbleOutline(opsBuf[:0], 10, 20, 48, 24, 10, 24, 10, 4.5, false)
	})
	if allocs != 0 {
		t.Fatalf("AppendBubbleOutline allocs = %v, want 0", allocs)
	}
}

func TestElasticWakeDensityPullCommitAndZeroAllocs(t *testing.T) {
	if slidercore.ElasticResolveSegments(false, 0) != 48 ||
		slidercore.ElasticResolveSegments(true, 0) != 56 ||
		slidercore.ElasticResolveSegments(false, 4) != 12 ||
		slidercore.ElasticResolveSegments(false, 200) != 64 {
		t.Fatal("ElasticResolveSegments mismatch")
	}
	if slidercore.ElasticDrawSegments(48, 400, 3.6) != 48 ||
		slidercore.ElasticDrawSegments(48, 36, 3.6) != 10 ||
		slidercore.ElasticDrawSegments(48, 1, 3.6) != 1 {
		t.Fatal("ElasticDrawSegments mismatch")
	}
	if p := slidercore.ElasticRubberBandPull(50, 200); p != 0 {
		t.Fatalf("inside pull = %v, want 0", p)
	}
	if p := slidercore.ElasticRubberBandPull(-48, 200); math.Abs(float64(p+6)) > 1e-4 {
		t.Fatalf("left pull at -48 = %v, want -6", p)
	}
	if p := slidercore.ElasticRubberBandPull(float32(math.Inf(1)), 200); p != 12 {
		t.Fatalf("+Inf pull = %v, want 12", p)
	}
	if p := slidercore.ElasticRubberBandPull(float32(math.NaN()), 200); p != 0 {
		t.Fatalf("NaN pull = %v, want 0", p)
	}

	var wake slidercore.ElasticWake
	metrics := slidercore.ElasticPresetMetrics(false)
	slimMetrics := slidercore.ElasticPresetMetrics(true)
	if slimMetrics.MaxBarH >= metrics.MaxBarH {
		t.Fatal("slim metrics should be shorter than standard")
	}
	t0 := time.Unix(2000, 0)
	rect := slidercore.Rect{X: 0, Y: 0, W: 300, H: 48}
	var barBuf [slidercore.ElasticMaxSegments]slidercore.ElasticBar

	// Initial frame snaps cleanly with zero animation.
	wake.Prepare(t0, false, 48, false, false, false, false, false, 0.2)
	frame, bars := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t0, Rect: rect, Segments: 48, Metrics: metrics, At: 0.2, Pointer: 0.2,
	}, &wake, barBuf[:0])
	if !frame.Valid || frame.Animating || len(bars) == 0 || wake.Count() != 48 {
		t.Fatalf("initial elastic frame = %+v bars=%d", frame, len(bars))
	}

	// Distant track click triggers local ripple and animates.
	t1 := t0.Add(16 * time.Millisecond)
	wake.Prepare(t1, false, 48, false, true, false, false, false, 0.8)
	frame, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t1, Rect: rect, Segments: 48, Metrics: metrics, At: 0.8, Pointer: 0.8, Bloom: 1,
	}, &wake, barBuf[:0])
	if !frame.Animating {
		t.Fatal("distant click should activate wake")
	}

	// Continuous drag sweep backward triggers wake + lit fade, then settles cleanly to zero idle spin.
	t2 := t1.Add(16 * time.Millisecond)
	wake.Prepare(t2, false, 48, false, true, true, false, false, 0.7)
	_, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t2, Rect: rect, Segments: 48, Metrics: metrics, At: 0.7, Pointer: 0.7, Bloom: 1, Hold: 1,
	}, &wake, barBuf[:0])
	t3 := t2.Add(16 * time.Millisecond)
	wake.Prepare(t3, false, 48, false, true, true, false, false, 0.4)
	frame, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t3, Rect: rect, Segments: 48, Metrics: metrics, At: 0.4, Pointer: 0.4, Bloom: 1, Hold: 1,
	}, &wake, barBuf[:0])
	if !frame.Animating {
		t.Fatal("continuous sweep should be animating")
	}

	// Multiple rapid edits before paint coalesce into one pending sweep, and cancel clears wasPressed.
	t4 := t3.Add(16 * time.Millisecond)
	wake.Prepare(t4, false, 48, false, true, true, false, false, 0.405)
	wake.Prepare(t4.Add(4*time.Millisecond), false, 48, false, true, true, true, false, 0.41)
	_, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t4.Add(8 * time.Millisecond), Rect: rect, Segments: 48, Metrics: metrics, At: 0.41, Pointer: 0.41,
	}, &wake, barBuf[:0])

	// Advance frames until settled (zero idle spin).
	cur := t4
	settled := false
	for range 200 {
		cur = cur.Add(16 * time.Millisecond)
		frame, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
			Now: cur, Rect: rect, Segments: 48, Metrics: metrics, At: 0.405, Pointer: 0.405,
		}, &wake, barBuf[:0])
		if !frame.Animating {
			settled = true
			break
		}
	}
	if !settled || wake.Animating() {
		t.Fatal("ElasticWake failed to settle to zero idle spin")
	}

	// Resize across narrow width boundary + external edit snap + out-of-bounds accessors.
	narrowRect := slidercore.Rect{X: 0, Y: 0, W: 60, H: 48}
	wake.Prepare(cur.Add(16*time.Millisecond), false, 48, false, false, false, false, false, 0.5)
	frame, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: cur.Add(16 * time.Millisecond), Rect: narrowRect, Segments: 48, Metrics: metrics, At: 0.5, Pointer: 0.5, Disabled: true,
	}, &wake, barBuf[:0])
	if frame.Animating || frame.DrawSegments >= 48 {
		t.Fatalf("narrow external update = %+v", frame)
	}
	if wake.Lit(-1) != 0 || wake.Wake(999) != 0 {
		t.Fatal("out-of-bounds Lit/Wake should return 0")
	}

	// Zero allocations on steady-state frame computation.
	allocs := testing.AllocsPerRun(200, func() {
		cur = cur.Add(16 * time.Millisecond)
		_, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
			Now: cur, Rect: rect, Segments: 48, Metrics: metrics, At: 0.5, Pointer: 0.5, Bloom: 0.5, Hold: 0.2, Pull: 4,
		}, &wake, barBuf[:0])
	})
	if allocs != 0 {
		t.Fatalf("ComputeElasticFrame steady-state allocs = %v, want 0", allocs)
	}

	// ElasticCommit state machine.
	var commit slidercore.ElasticCommit
	if commit.Active() || commit.Release(50) {
		t.Fatal("idle commit should not release")
	}
	if v, canceled := commit.Abort(50); canceled || v != 50 {
		t.Fatalf("idle abort = (%v, %v)", v, canceled)
	}
	commit.Begin(50)
	commit.Preview(80)
	if !commit.Active() || !commit.Release(80) || commit.Active() {
		t.Fatal("normal drag release should commit once")
	}
	commit.Begin(50)
	commit.Preview(80)
	if v, canceled := commit.Abort(80); !canceled || v != 50 || commit.Active() {
		t.Fatalf("abort preview = (%v, %v)", v, canceled)
	}
	commit.Begin(50)
	commit.Preview(80)
	if v, canceled := commit.Abort(20); canceled || v != 20 {
		t.Fatalf("abort with external write should preserve external value: (%v, %v)", v, canceled)
	}
	commit.Begin(50)
	commit.Clear()
	if commit.Active() {
		t.Fatal("Clear should deactivate commit")
	}
}
