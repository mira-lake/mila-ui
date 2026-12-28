package metercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestQuotaWindowProjectionAndIndicator(t *testing.T) {
	if metercore.NextDisplayMode(metercore.DisplayUsed) != metercore.DisplayRemaining ||
		metercore.NextDisplayMode(metercore.DisplayRemaining) != metercore.DisplayUsed {
		t.Fatal("NextDisplayMode toggle failed")
	}

	elapsed := 30.0
	w := metercore.WindowInput{
		ID:        "5h",
		Label:     "5h window",
		Remaining: 65,
		Elapsed:   &elapsed,
		Detail:    "Rolling",
		Meta:      "Resets in 3h",
	}
	usedProj := metercore.ProjectWindow(w, 25, 10, metercore.DisplayUsed)
	if usedProj.Used != 35 || usedProj.Remaining != 65 || usedProj.BarValue != 35 || usedProj.ReferenceMarker != 30 || usedProj.ValueText != "35%" || usedProj.InlineNote != "Rolling · Resets in 3h" {
		t.Fatalf("DisplayUsed projection = %+v", usedProj)
	}
	remProj := metercore.ProjectWindow(w, 25, 10, metercore.DisplayRemaining)
	if remProj.BarValue != 65 || remProj.ReferenceMarker != 70 || remProj.ValueText != "65%" {
		t.Fatalf("DisplayRemaining projection = %+v", remProj)
	}

	unkProj := metercore.ProjectWindow(metercore.WindowInput{Unknown: true, Detail: "Syncing"}, 25, 10, metercore.DisplayUsed)
	if unkProj.Tier != metercore.HealthUnknown || unkProj.BarValue != 0 || unkProj.ValueText != "—" || unkProj.InlineNote != "Syncing" {
		t.Fatalf("unknown projection = %+v", unkProj)
	}

	if left, ok := metercore.ElapsedTickLeft(200, 50, 12); !ok || left != 94 {
		t.Fatalf("ElapsedTickLeft(200, 50, 12) = (%v, %v), want (94, true)", left, ok)
	}
	if left, ok := metercore.ElapsedTickLeft(200, 0, 12); !ok || left != 0 {
		t.Fatalf("ElapsedTickLeft clamp low = (%v, %v)", left, ok)
	}
	if _, ok := metercore.ElapsedTickLeft(0, 50, 12); ok {
		t.Fatal("ElapsedTickLeft accepted zero bar width")
	}

	keys, seen := metercore.ResolveOccurrenceKeys(nil, nil, []string{"a", "", "a", "b"})
	if len(keys) != 4 || !keys[0].Explicit || keys[0].Occ != 0 || keys[1].Explicit || keys[1].Occ != 1 || keys[2].Occ != 1 || keys[3].ID != "b" {
		t.Fatalf("ResolveOccurrenceKeys = %+v", keys)
	}
	keys, _ = metercore.ResolveOccurrenceKeys(keys, seen, []string{"b"})
	if len(keys) != 1 || keys[0].Occ != 0 {
		t.Fatalf("reused ResolveOccurrenceKeys = %+v", keys)
	}

	// Indicator projection, scale, z-index.
	proj := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
		Primary: 100, HasSecondary: true, Secondary: 50, Badge: "PRO", Size: 36, CornerBadge: true,
	})
	if proj.CenterText != "100" || proj.Badge != "PR" || proj.PrimaryTarget != 1 || proj.SecondaryTarget != 0.5 {
		t.Fatalf("ProjectPoolIndicator = %+v", proj)
	}
	unkInd := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
		PrimaryUnknown: true, HasSecondary: false, Size: 50, CornerBadge: true,
	})
	if unkInd.CenterText != "—" || unkInd.PrimaryTarget != 0 || unkInd.SecondaryTier != metercore.HealthNormal {
		t.Fatalf("unknown ProjectPoolIndicator = %+v", unkInd)
	}
	if s := metercore.IndicatorTargetScale(true, false, false, true, false, false, false); s != 0.90 {
		t.Fatalf("pressed scale = %v", s)
	}
	if s := metercore.IndicatorTargetScale(true, false, false, false, true, false, false); s != 1.15 {
		t.Fatalf("hover scale = %v", s)
	}
	if s := metercore.IndicatorTargetScale(true, false, false, false, false, false, true); s != 1.06 {
		t.Fatalf("selected scale = %v", s)
	}
	if s := metercore.IndicatorTargetScale(false, false, false, true, true, true, true); s != 1 {
		t.Fatalf("non-interactive scale = %v", s)
	}
	if z := metercore.IndicatorZIndex(false, false, false, true, false, 1.0); z != 1 {
		t.Fatalf("selected z-index = %d", z)
	}
	if z := metercore.IndicatorZIndex(true, false, false, false, false, 1.0); z != 2 {
		t.Fatalf("hovered z-index = %d", z)
	}
	if z := metercore.IndicatorZIndex(false, false, false, false, false, 1.0); z != 0 {
		t.Fatalf("resting z-index = %d", z)
	}
}

func TestWaveAndPoolGeometry(t *testing.T) {
	if g := metercore.ComputePoolGeometry(metercore.Rect{W: 10, H: 10}, false); g.Valid {
		t.Fatal("tiny pool geometry should be invalid")
	}
	g := metercore.ComputePoolGeometry(metercore.Rect{X: 0, Y: 0, W: 36, H: 36}, true)
	if !g.Valid || !g.HasCornerBadge || g.ArcSpan >= 2*math.Pi || g.BadgeR <= 0 {
		t.Fatalf("corner badge PoolGeometry = %+v", g)
	}
	if spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, 1, metercore.HealthNormal, false); spec.Kind != metercore.SecondaryArcFullCircle {
		t.Fatalf("full circle secondary arc = %+v", spec)
	}
	if spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, 0.5, metercore.HealthNormal, true); spec.Kind != metercore.SecondaryArcPartial {
		t.Fatalf("partial secondary arc = %+v", spec)
	}
	if spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, 0, metercore.HealthDanger, true); spec.Kind != metercore.SecondaryArcDepletedDanger {
		t.Fatalf("depleted danger arc = %+v", spec)
	}
	if spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, 0, metercore.HealthNormal, true); spec.Kind != metercore.SecondaryArcNone {
		t.Fatalf("zero normal secondary arc = %+v", spec)
	}
	if spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, 0.5, metercore.HealthUnknown, true); spec.Kind != metercore.SecondaryArcDashedUnknown {
		t.Fatalf("unknown secondary arc = %+v", spec)
	}
	pts := metercore.SampleArc(nil, g.CX, g.CY, g.RingR, g.ArcStart, g.ArcStart+g.ArcSpan, false)
	if len(pts) < 7 {
		t.Fatalf("SampleArc produced too few points: %d", len(pts))
	}
	if empty := metercore.SampleArc(pts, g.CX, g.CY, g.RingR, 2, 1, false); len(empty) != 0 {
		t.Fatalf("negative span SampleArc returned %d points", len(empty))
	}

	vf, partial := metercore.VisualLiquidFraction(0.02)
	if vf != 0.09 || !partial {
		t.Fatalf("VisualLiquidFraction(0.02) = (%v, %v)", vf, partial)
	}
	vf, partial = metercore.VisualLiquidFraction(0.99)
	if vf != 0.99 || partial {
		t.Fatalf("VisualLiquidFraction(0.99) = (%v, %v)", vf, partial)
	}
	amp := metercore.WaveAmplitude(g.InnerR, 0.5, 0.5)
	if amp <= 0 {
		t.Fatalf("WaveAmplitude = %v", amp)
	}
	var samples [metercore.WaveSampleCount][2]float32
	metercore.SampleWave(&samples, g.InnerRect, 0.5, metercore.RestingWavePhase, amp)
	br, bl := metercore.WaveClosePoints(g.InnerRect)
	if br[0] <= bl[0] {
		t.Fatalf("WaveClosePoints invalid: br=%v bl=%v", br, bl)
	}

	var ripple metercore.RippleState
	now := time.Unix(100, 0)
	if _, _, active := ripple.Step(now, 720*time.Millisecond, 0.5, 0.5, false, false); active {
		t.Fatal("initial ripple step should settle without animation")
	}
	if phaseDelta, energy, active := ripple.Step(now.Add(10*time.Millisecond), 720*time.Millisecond, 0.4, 0.5, false, false); !active || energy != 1 || phaseDelta != 0 {
		t.Fatalf("change-triggered ripple start = (%v, %v, %v)", phaseDelta, energy, active)
	}
	if phaseDelta, energy, active := ripple.Step(now.Add(370*time.Millisecond), 720*time.Millisecond, 0.4, 0.5, false, false); !active || phaseDelta <= 0 || energy <= 0 || energy >= 1 {
		t.Fatalf("mid ripple = (%v, %v, %v)", phaseDelta, energy, active)
	}
	if _, _, active := ripple.Step(now.Add(time.Second), 720*time.Millisecond, 0.4, 0.5, false, false); active {
		t.Fatal("expired ripple remained active")
	}
}

func TestRailIdentitySelectionPopoverAndBottomAlign(t *testing.T) {
	inputs := []metercore.RailPoolInput{
		{ID: ""},
		{ID: "pool-0"},
		{ID: "dup"},
		{ID: "dup"},
		{ID: "dup#1"},
	}
	rows, reserved := metercore.ResolveRailPools(nil, nil, inputs)
	if len(rows) != 5 {
		t.Fatalf("len(rows) = %d", len(rows))
	}
	wantIDs := []string{"pool-0#1", "pool-0", "dup", "dup#1#1", "dup#1"}
	for i, want := range wantIDs {
		if rows[i].OpenID != want {
			t.Fatalf("row[%d].OpenID = %q, want %q", i, rows[i].OpenID, want)
		}
	}
	// Reuse buffers on second call.
	rows, _ = metercore.ResolveRailPools(rows, reserved, inputs[:2])
	if len(rows) != 2 || rows[0].OpenID != "pool-0#1" || rows[1].OpenID != "pool-0" {
		t.Fatalf("reused ResolveRailPools = %+v", rows)
	}

	var sel metercore.RailSelection
	var openID string
	var pinned bool
	sel.Open(&openID, &pinned, "pool-0#1")
	if openID != "pool-0#1" || !pinned {
		t.Fatalf("Open = (%q, %v)", openID, pinned)
	}
	rec := sel.ReconcileOpen(&openID, &pinned, rows, false, false)
	if rec.Retired || !sel.Owns(openID, rows[0].Key) {
		t.Fatalf("ReconcileOpen failed: rec=%+v sel=%+v openID=%q", rec, sel, openID)
	}
	// Rename alias while retaining source.
	rowsNoCollision, _ := metercore.ResolveRailPools(nil, nil, []metercore.RailPoolInput{{ID: ""}})
	rec2 := sel.ReconcileOpen(&openID, &pinned, rowsNoCollision, false, false)
	if rec2.Retired || !rec2.OpenChanged || openID != "pool-0" {
		t.Fatalf("alias update reconcile = (%+v, OpenID=%q)", rec2, openID)
	}
	// Disabled rail retires open selection.
	rec3 := sel.ReconcileOpen(&openID, &pinned, rowsNoCollision, false, true)
	if !rec3.Retired || openID != "" || pinned {
		t.Fatalf("disabled reconcile = %+v", rec3)
	}

	// CommitOpen, auto-close, pending refresh state machine.
	com := sel.CommitOpen(&openID, &pinned, &rows[0], true, true)
	if !com.OpenChanged || !com.Switched || !sel.ShouldAutoClose(openID, pinned, &rows[0], false, false, false, false) {
		t.Fatalf("CommitOpen/ShouldAutoClose = (%+v, %+v)", com, sel)
	}
	now := time.Unix(200, 0)
	sel.PendingRefresh = metercore.RailRefresh{Key: rows[0].Key, At: now.Add(140 * time.Millisecond)}
	if act, wait := sel.StepPendingRefresh(openID, now, true); act != metercore.RefreshActionWait || wait != 140*time.Millisecond {
		t.Fatalf("pending refresh wait = (%v, %v)", act, wait)
	}
	if act, wait := sel.StepPendingRefresh(openID, now.Add(140*time.Millisecond), true); act != metercore.RefreshActionWait || wait != time.Nanosecond {
		t.Fatalf("pending refresh layout frame = (%v, %v)", act, wait)
	}
	if act, _ := sel.StepPendingRefresh(openID, now.Add(140*time.Millisecond+time.Nanosecond), true); act != metercore.RefreshActionFire {
		t.Fatalf("pending refresh fire = %v", act)
	}
	sel.SuppressHover = rows[0].Key
	sel.ClearStaleHoverSuppression(&rows[1])
	if sel.SuppressHover.Present {
		t.Fatal("stale hover suppression not cleared")
	}

	// Popover layout: anchored vs tiny-viewport fallback.
	wide := metercore.ComputePopoverLayout(800, 600, metercore.Rect{X: 0, Y: 0, W: 52, H: 600}, metercore.Rect{X: 8, Y: 450, W: 36, H: 36}, 316, 400, false)
	if !wide.UseAnchored || wide.EffWidth != 316 || wide.EffMaxHeight != 400 || wide.Anchor != metercore.PopoverAnchorBottom {
		t.Fatalf("wide popover layout = %+v", wide)
	}
	tiny := metercore.ComputePopoverLayout(160, 200, metercore.Rect{X: 0, Y: 0, W: 52, H: 200}, metercore.Rect{X: 60, Y: 80, W: 40, H: 36}, 316, 0, true)
	if tiny.UseAnchored || tiny.AbsLeft < tiny.EdgeMargin || tiny.EffWidth > 160-2*tiny.EdgeMargin {
		t.Fatalf("tiny popover layout = %+v", tiny)
	}

	// Bottom-align state & scroll helpers.
	var ba metercore.BottomAlignState
	act1 := ba.Step(400, 5, 0, 120)
	if !act1.ScheduleImmediate || !act1.ShouldScroll || act1.ScrollToY != 120 || !act1.Invalidate {
		t.Fatalf("initial BottomAlign = %+v", act1)
	}
	act2 := ba.Step(400, 6, 120, 160)
	if !act2.ShouldScroll || act2.ScrollToY != 160 {
		t.Fatalf("growth BottomAlign = %+v", act2)
	}
	if above, below := metercore.RailScrollIndicators(10, 100); !above || !below {
		t.Fatalf("RailScrollIndicators = (%v, %v)", above, below)
	}
	if metercore.RailItemTargetX(false, false, true, false, false) != 2.5 ||
		metercore.RailItemTargetX(false, false, false, false, true) != 1.5 ||
		metercore.RailItemTargetX(true, false, true, false, true) != 0 {
		t.Fatal("RailItemTargetX mismatch")
	}
}

func TestSampleArcCapsExcessiveSpan(t *testing.T) {
	pts := metercore.SampleArc(nil, 20, 20, 14, 0, 100*2*math.Pi, false)
	if len(pts) < 2 || len(pts) > 97 {
		t.Fatalf("SampleArc with 100-turn span returned %d points, want bounded <= 97", len(pts))
	}
}

func TestIndicatorZIndexDisabledGate(t *testing.T) {
	for _, tc := range []struct {
		name                                     string
		hovered, focusVisible, pressed, selected bool
		scale                                    float32
	}{
		{"hovered", true, false, false, false, 1.0},
		{"focusVisible", false, true, false, false, 1.0},
		{"pressed", false, false, true, false, 1.0},
		{"selected_scaled", false, false, false, true, 1.15},
	} {
		if z := metercore.IndicatorZIndex(tc.hovered, tc.focusVisible, tc.pressed, tc.selected, true, tc.scale); z != 0 {
			t.Errorf("disabled %s: IndicatorZIndex = %d, want 0", tc.name, z)
		}
	}
}

func TestProjectPoolIndicatorUnknownDashFontSize(t *testing.T) {
	unk := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
		PrimaryUnknown: true,
		Size:           36,
		CornerBadge:    true,
	})
	twoChar := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
		Primary:     5,
		Size:        36,
		CornerBadge: true,
	})
	if unk.CenterText != "—" {
		t.Fatalf("CenterText = %q, want em dash", unk.CenterText)
	}
	if unk.CenterFontSize != twoChar.CenterFontSize {
		t.Fatalf("single-rune unknown CenterFontSize = %v, want %v (same as %q)", unk.CenterFontSize, twoChar.CenterFontSize, twoChar.CenterText)
	}
}
