package cardcore

import (
	"math"
	"testing"
	"time"
)

func TestClassifyOutcome(t *testing.T) {
	if got := ClassifyOutcome(OutcomeInput{Busy: true, Succeeded: true, Failed: true}); got != OutcomeNone {
		t.Fatalf("busy = %v, want OutcomeNone", got)
	}
	if got := ClassifyOutcome(OutcomeInput{Attention: true, Failed: true}); got != OutcomeNone {
		t.Fatalf("attention = %v, want OutcomeNone", got)
	}
	if got := ClassifyOutcome(OutcomeInput{SoftAttention: true, Succeeded: true}); got != OutcomeNone {
		t.Fatalf("softAttention = %v, want OutcomeNone", got)
	}
	if got := ClassifyOutcome(OutcomeInput{Failed: true, Succeeded: true}); got != OutcomeFailed {
		t.Fatalf("failed = %v, want OutcomeFailed", got)
	}
	if got := ClassifyOutcome(OutcomeInput{HasFailure: true, Succeeded: true}); got != OutcomeFailed {
		t.Fatalf("hasFailure = %v, want OutcomeFailed", got)
	}
	if got := ClassifyOutcome(OutcomeInput{Succeeded: true, StoppedIcon: true}); got != OutcomeSuccess {
		t.Fatalf("succeeded = %v, want OutcomeSuccess", got)
	}
	if got := ClassifyOutcome(OutcomeInput{StoppedIcon: true}); got != OutcomeStopped {
		t.Fatalf("stopped = %v, want OutcomeStopped", got)
	}
	if got := ClassifyOutcome(OutcomeInput{}); got != OutcomeNone {
		t.Fatalf("empty = %v, want OutcomeNone", got)
	}
}

func TestStatusHandoffLifecycleAndMonotonicClock(t *testing.T) {
	var nilH *StatusHandoff
	if !nilH.FrozenAt().IsZero() || nilH.WithCheck() || nilH.FromArc() {
		t.Fatal("nil StatusHandoff getters mismatch")
	}
	if active, p := nilH.Finish(0.5, false); active || p != 1 {
		t.Fatalf("nil Finish = (%v, %v), want (false, 1)", active, p)
	}

	t0 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	var st StatusHandoff

	// Initial busy mount.
	r0 := st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0})
	if r0.Action != HandoffJumpSettled || !r0.SaveBusyInk || r0.CompletedNow || r0.Reclassified {
		t.Fatalf("init busy = %+v", r0)
	}
	// Still busy at t0+200ms.
	r1 := st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0.Add(200 * time.Millisecond)})
	if r1.Action != HandoffJumpSettled || !r1.SaveBusyInk {
		t.Fatalf("stay busy = %+v", r1)
	}
	// Non-monotonic clock jump backward (t0+100ms < t0+200ms) on completion clamps FrozenAt to t0+200ms.
	r2 := st.Step(HandoffStepInput{Outcome: OutcomeSuccess, Now: t0.Add(100 * time.Millisecond)})
	if r2.Action != HandoffAnimate || !r2.Started || !r2.WithCheck || !r2.CompletedNow || !st.FromArc() || !st.WithCheck() {
		t.Fatalf("start check handoff = %+v", r2)
	}
	if st.FrozenAt() != t0.Add(200*time.Millisecond) {
		t.Fatalf("FrozenAt = %v, want monotonic %v", st.FrozenAt(), t0.Add(200*time.Millisecond))
	}

	// NaN progress unsettled vs settled.
	if active, p := st.Finish(float32(math.NaN()), false); !active || p != 0 {
		t.Fatalf("NaN unsettled = (%v, %v)", active, p)
	}
	if active, p := st.Finish(0.5, false); !active || p != 0.5 {
		t.Fatalf("mid Finish = (%v, %v)", active, p)
	}

	// Reclassify to Failed mid-check cancels immediately.
	r3 := st.Step(HandoffStepInput{Outcome: OutcomeFailed, Now: t0.Add(260 * time.Millisecond)})
	if r3.Action != HandoffJumpSettled || !r3.Reclassified || st.WithCheck() || st.FromArc() {
		t.Fatalf("reclassify = %+v", r3)
	}

	// Steady settled state does nothing.
	r4 := st.Step(HandoffStepInput{Outcome: OutcomeFailed, Now: t0.Add(300 * time.Millisecond)})
	if r4.Action != HandoffNone || r4.CompletedNow || r4.Reclassified {
		t.Fatalf("steady failed = %+v", r4)
	}

	// Split receipt: Busy -> OutcomeNone (keeps sawBusy, clears hadBusyVisual) -> OutcomeSuccess.
	_ = st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0.Add(400 * time.Millisecond)})
	rSplit := st.Step(HandoffStepInput{Outcome: OutcomeNone, Now: t0.Add(450 * time.Millisecond)})
	if rSplit.Action != HandoffNone || rSplit.Reclassified {
		t.Fatalf("split receipt clear busy = %+v", rSplit)
	}
	rArrive := st.Step(HandoffStepInput{Outcome: OutcomeSuccess, HasResultMark: true, Now: t0.Add(700 * time.Millisecond)})
	if rArrive.Action != HandoffAnimate || !rArrive.Started || rArrive.WithCheck || st.FromArc() || !rArrive.CompletedNow {
		t.Fatalf("delayed arrival = %+v, fromArc=%v", rArrive, st.FromArc())
	}
	// Interrupt active handoff with OutcomeNone -> Reclassified.
	rInt := st.Step(HandoffStepInput{Outcome: OutcomeNone, Now: t0.Add(750 * time.Millisecond)})
	if rInt.Action != HandoffJumpSettled || !rInt.Reclassified {
		t.Fatalf("interrupt active with None = %+v", rInt)
	}

	// Instant completion consumes sawBusy once.
	_ = st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0.Add(800 * time.Millisecond)})
	rInst := st.Step(HandoffStepInput{Outcome: OutcomeSuccess, Instant: true, Now: t0.Add(850 * time.Millisecond)})
	if rInst.Action != HandoffJumpSettled || !rInst.CompletedNow {
		t.Fatalf("instant completion = %+v", rInst)
	}
	rInst2 := st.Step(HandoffStepInput{Outcome: OutcomeSuccess, Instant: true, Now: t0.Add(900 * time.Millisecond)})
	if rInst2.CompletedNow {
		t.Fatalf("repeat instant should not set CompletedNow: %+v", rInst2)
	}

	// Finish settling on progress == 1 && settled and on NaN && settled.
	_ = st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0.Add(950 * time.Millisecond)})
	_ = st.Step(HandoffStepInput{Outcome: OutcomeStopped, Now: t0.Add(1000 * time.Millisecond)})
	if active, p := st.Finish(1, true); active || p != 1 {
		t.Fatalf("settled Finish = (%v, %v)", active, p)
	}
	_ = st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0.Add(1050 * time.Millisecond)})
	_ = st.Step(HandoffStepInput{Outcome: OutcomeStopped, Now: t0.Add(1100 * time.Millisecond)})
	if active, p := st.Finish(float32(math.NaN()), true); active || p != 1 {
		t.Fatalf("NaN settled Finish = (%v, %v)", active, p)
	}
}

func TestSampleHandoffSlot(t *testing.T) {
	idle := SampleHandoffSlot(false, true, true, 0.5)
	if idle.ApplySettled || idle.ShowFrozenArc || idle.ShowCheck || idle.SettledAlpha != 1 || idle.SettledScale != 1 {
		t.Fatalf("inactive slot = %+v", idle)
	}

	enter := SampleHandoffSlot(true, true, true, 0.1)
	if !enter.ShowFrozenArc || !enter.ShowCheck || enter.SettledAlpha != 0 || enter.SettledScale != .78 {
		t.Fatalf("check enter slot = %+v", enter)
	}
	hold := SampleHandoffSlot(true, true, true, 0.4)
	if hold.ShowFrozenArc || !hold.ShowCheck || hold.CheckAlpha != 1 || hold.CheckScale != 1 || hold.SettledAlpha != 0 {
		t.Fatalf("check hold slot = %+v", hold)
	}
	exitMid := SampleHandoffSlot(true, true, true, 0.8)
	if exitMid.ShowFrozenArc || !exitMid.ShowCheck || exitMid.SettledAlpha <= 0 || exitMid.SettledScale <= .78 {
		t.Fatalf("check exit mid slot = %+v", exitMid)
	}
	exitEnd := SampleHandoffSlot(true, true, true, 1.0)
	if exitEnd.ShowCheck || exitEnd.SettledAlpha != 1 || exitEnd.SettledScale != 1 {
		t.Fatalf("check exit end slot = %+v", exitEnd)
	}

	directStart := SampleHandoffSlot(true, false, true, 0.2)
	if !directStart.ShowFrozenArc || directStart.ShowCheck || directStart.SettledAlpha <= 0 {
		t.Fatalf("direct start slot = %+v", directStart)
	}
	directEnd := SampleHandoffSlot(true, false, true, 0.9)
	if directEnd.ShowFrozenArc || directEnd.ShowCheck || directEnd.SettledAlpha <= 0.9 {
		t.Fatalf("direct end slot = %+v", directEnd)
	}
}

func TestIconMotionLifecycleAndActivityGeometry(t *testing.T) {
	var nilIcon *IconMotion
	if _, need := nilIcon.PrepareSettle(true, true, false, false, false, time.Now(), time.Second); need {
		t.Fatal("nil IconMotion should not settle")
	}
	nilIcon.Pause()
	if s := nilIcon.Sample(time.Now(), time.Second, time.Second); s.Phase != IconIdle {
		t.Fatalf("nil Sample = %+v", s)
	}

	t0 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	const loopP = 1000 * time.Millisecond
	const hoverD = 400 * time.Millisecond
	const settleD = 200 * time.Millisecond

	var im IconMotion
	// Initial idle mount.
	if ph := im.Step(true, true, false, false, false, false, t0, loopP, hoverD, 0); ph != IconIdle {
		t.Fatalf("init idle = %v", ph)
	}
	// Hover rising edge triggers IconHovering.
	if ph := im.Step(true, true, false, false, false, true, t0.Add(10*time.Millisecond), loopP, hoverD, 0); ph != IconHovering {
		t.Fatalf("hover start = %v, want IconHovering", ph)
	}
	// Non-monotonic paint timestamp clamps to 0 instead of negative phase.
	sHoverBack := im.Sample(t0, loopP, hoverD)
	if sHoverBack.Phase != IconHovering || sHoverBack.PhaseVal != 0 || !sHoverBack.RequestInteractive {
		t.Fatalf("hover back-clock sample = %+v", sHoverBack)
	}
	// Mid hover.
	sHoverMid := im.Sample(t0.Add(210*time.Millisecond), loopP, hoverD)
	if sHoverMid.Phase != IconHovering || math.Abs(float64(sHoverMid.PhaseVal-0.5)) > 1e-4 {
		t.Fatalf("hover mid sample = %+v", sHoverMid)
	}
	// Expire hover cleanly in Sample.
	sHoverEnd := im.Sample(t0.Add(420*time.Millisecond), loopP, hoverD)
	if sHoverEnd.Phase != IconIdle || sHoverEnd.RequestInteractive {
		t.Fatalf("hover end sample = %+v", sHoverEnd)
	}
	// Staying hovered does not re-trigger.
	if ph := im.Step(true, true, false, false, false, true, t0.Add(450*time.Millisecond), loopP, hoverD, 0); ph != IconIdle {
		t.Fatalf("stay hovered = %v, want IconIdle", ph)
	}

	// Start running -> PrepareSettle -> settle -> sample -> expire.
	if ph := im.Step(true, true, false, false, true, false, t0.Add(500*time.Millisecond), loopP, hoverD, 0); ph != IconRunning {
		t.Fatalf("running start = %v", ph)
	}
	sRun := im.Sample(t0.Add(750*time.Millisecond), loopP, hoverD)
	if sRun.Phase != IconRunning || math.Abs(float64(sRun.PhaseVal-0.25)) > 1e-4 || !sRun.RequestAmbient {
		t.Fatalf("running sample = %+v", sRun)
	}
	// Zero loop period returns phase 0 safely.
	if sZero := im.Sample(t0.Add(750*time.Millisecond), 0, hoverD); sZero.PhaseVal != 0 {
		t.Fatalf("zero loopPeriod sample = %+v", sZero)
	}
	phase, needSettle := im.PrepareSettle(true, true, false, false, false, t0.Add(750*time.Millisecond), loopP)
	if !needSettle || math.Abs(float64(phase-0.25)) > 1e-4 {
		t.Fatalf("PrepareSettle = (%v, %v)", phase, needSettle)
	}
	if ph := im.Step(true, true, false, false, false, false, t0.Add(750*time.Millisecond), loopP, hoverD, settleD); ph != IconSettling {
		t.Fatalf("settle start = %v", ph)
	}
	// Non-monotonic paint timestamp during settle clamps progress to 0.
	sSetBack := im.Sample(t0.Add(700*time.Millisecond), loopP, hoverD)
	if sSetBack.Phase != IconSettling || sSetBack.Progress != 0 || !sSetBack.RequestInteractive {
		t.Fatalf("settle back-clock sample = %+v", sSetBack)
	}
	// Pause retires settling to Idle.
	im.Pause()
	if sIdle := im.Sample(t0.Add(800*time.Millisecond), loopP, hoverD); sIdle.Phase != IconIdle {
		t.Fatalf("after Pause sample = %+v", sIdle)
	}

	// Settle with settleDur <= 0 goes straight to Idle; icon swap resets cleanly.
	_ = im.Step(true, true, false, false, true, false, t0.Add(900*time.Millisecond), loopP, hoverD, 0)
	if _, need := im.PrepareSettle(true, true, false, true, false, t0.Add(950*time.Millisecond), loopP); need {
		t.Fatal("iconChanged must suppress PrepareSettle")
	}
	if ph := im.Step(true, true, false, false, false, false, t0.Add(950*time.Millisecond), loopP, hoverD, 0); ph != IconIdle {
		t.Fatalf("zero settleDur = %v, want IconIdle", ph)
	}
	// Offscreen expiry in Step for settling & hovering.
	_ = im.Step(true, true, false, false, true, false, t0.Add(1000*time.Millisecond), loopP, hoverD, 0)
	_ = im.Step(true, true, false, false, false, false, t0.Add(1100*time.Millisecond), loopP, hoverD, settleD)
	if ph := im.Step(true, true, false, false, false, false, t0.Add(1400*time.Millisecond), loopP, hoverD, 0); ph != IconIdle {
		t.Fatalf("expired settle in Step = %v", ph)
	}
	_ = im.Step(true, true, false, false, false, true, t0.Add(1500*time.Millisecond), loopP, hoverD, 0)
	if ph := im.Step(true, true, false, false, false, true, t0.Add(2000*time.Millisecond), loopP, hoverD, 0); ph != IconIdle {
		t.Fatalf("expired hover in Step = %v", ph)
	}
	// Icon swap resets running state; instant resets state.
	_ = im.Step(true, true, false, false, true, false, t0.Add(2100*time.Millisecond), loopP, hoverD, 0)
	if ph := im.Step(true, true, false, true, false, false, t0.Add(2150*time.Millisecond), loopP, hoverD, settleD); ph != IconIdle {
		t.Fatalf("icon swap = %v, want IconIdle", ph)
	}
	if ph := im.Step(false, false, false, false, true, false, t0.Add(2200*time.Millisecond), loopP, hoverD, 0); ph != IconIdle {
		t.Fatalf("no icon = %v, want IconIdle", ph)
	}

	// Activity outline geometry and seam wrap branches.
	if f := SampleActivityOutline(0, 0, 2, 20, false, 0.5, 0.5); f.Valid {
		t.Fatalf("degenerate outline should be invalid: %+v", f)
	}
	if f := SampleActivityOutline(float32(math.NaN()), 0, 100, 30, false, 0.5, 0.5); f.Valid {
		t.Fatalf("NaN outline should be invalid: %+v", f)
	}
	fWrap := SampleActivityOutline(10, 12, 320, 32, false, 0.5, 0.05)
	first, last := fWrap.Parts[0], fWrap.Parts[len(fWrap.Parts)-1]
	if !fWrap.Valid || first.From != 0 || first.TrailTo != 1 || last.To != 1 ||
		first.TrailFrom <= 0 || math.Abs(float64(first.TrailFrom-last.TrailTo)) > 1e-5 {
		t.Fatalf("trail must carry its gradient through the seam: first=%+v last=%+v", first, last)
	}
	fExp := SampleActivityOutline(10, 12, 320, 32, true, 1.0, -0.25)
	if !fExp.Valid || fExp != SampleActivityOutline(10, 12, 320, 32, true, 1.0, .75) {
		t.Fatalf("expanded negative-wrapped outline invalid: %+v", fExp)
	}

	// Recap beam geometry.
	if b := SampleRecapBeam(0, 2, 30, 0.5); b.Valid {
		t.Fatalf("narrow recap beam should be invalid: %+v", b)
	}
	if b := SampleRecapBeam(0, 300, 30, float32(math.NaN())); !b.Valid || b.Envelope != .35 {
		t.Fatalf("NaN phase recap beam should wrap to 0: %+v", b)
	}
	bMid := SampleRecapBeam(10, 500, 32, 0.5)
	if !bMid.Valid || bMid.W != 156 || math.Abs(float64(bMid.Envelope-1)) > 1e-4 {
		t.Fatalf("mid recap beam = %+v", bMid)
	}
}

// The same point in the ramp must travel the same distance per tick,
// including through corners, the short side and the start of a new lap.
func TestActivityOutlineDistance(t *testing.T) {
	for _, width := range []float32{14, 156, 720, 1200} {
		for _, expanded := range []bool{false, true} {
			const height = 30
			corners := 4
			if expanded {
				corners = 2
			}
			arc := 6.5 * (1 + math.Asinh(1)/math.Sqrt2)
			lap := 2*(float64(width)+height-2) - float64(corners)*(13-arc)
			tail := min(112, .22*lap)
			for tick := 0; tick <= 520; tick++ {
				phase := float64(tick) / 520
				f := SampleActivityOutline(10, 12, width, height, expanded, 0, float32(phase))
				var offset, covered float64
				for i, p := range f.Parts {
					if p.To > p.From {
						check := func(trim, u float32) {
							got := offset + float64(trim)*float64(p.Length)
							want := phase*lap - (1-float64(u))*tail
							if math.Abs(math.Remainder(got-want, lap)) > .001 {
								t.Fatalf("width=%v expanded=%t phase=%v part=%d ramp=%v at %v, want %v modulo %v", width, expanded, phase, i, u, got, want, lap)
							}
						}
						check(p.From, p.TrailFrom)
						check(p.To, p.TrailTo)
						covered += float64(p.To-p.From) * float64(p.Length)
					}
					offset += float64(p.Length)
				}
				if !f.Valid || math.Abs(covered-tail) > .001 {
					t.Fatalf("width=%v expanded=%t phase=%v trail covers %v, want %v", width, expanded, phase, covered, tail)
				}
			}
		}
	}
}

func TestActivityOutlineRejectsRoundedAwayInsets(t *testing.T) {
	// At this float32 boundary a 2.1 DIP extent can leave just half
	// a DIP between the two inset endpoints of a square corner.
	const origin = -8388609
	for _, f := range []ActivityOutlineFrame{
		SampleActivityOutline(origin, 0, 2.1, 30, true, 0, 0),
		SampleActivityOutline(0, origin, 720, 2.1, true, 0, 0),
	} {
		if f.Valid {
			t.Fatalf("insets do not fit inside the rounded extent: %+v", f)
		}
	}
}

func TestStaticRunningIconNeedsNoFrames(t *testing.T) {
	for _, period := range []time.Duration{0, -1} {
		var m IconMotion
		now := time.Unix(0, 0)
		m.Step(true, true, false, false, true, false, now, period, 0, 0)
		if p := m.Sample(now.Add(time.Second), period, 0); p.RequestAmbient || p.RequestInteractive {
			t.Errorf("static icon requested frames: %+v", p)
		}
	}
}

func TestValidOutlineHasVisibleTrail(t *testing.T) {
	for _, w := range []float32{800, 1 << 33} {
		f := SampleActivityOutline(0, 0, w, 40, false, 0, .25)
		visible := false
		for _, part := range f.Parts {
			visible = visible || part.To > part.From
		}
		if f.Valid && !visible {
			t.Errorf("width %v returned an empty trail", w)
		}
	}
}
