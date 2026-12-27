package tablecore

import (
	"math"
	"testing"
)

func TestResolveCollectionNotice(t *testing.T) {
	cases := []struct {
		name             string
		count            int
		unknown, loading bool
		errText          string
		want             NoticeKind
	}{
		{"error-empty", 0, true, true, "offline", NoticeError},
		{"error-retained", 3, true, true, "offline", NoticeErrorRetained},
		{"loading-empty", 0, true, true, "", NoticeLoading},
		{"loading-retained", 2, true, true, "", NoticeLoadingRetained},
		{"unknown", 0, true, false, "", NoticeUnknown},
		{"unknown-positive", 4, true, false, "", NoticeUnknown},
		{"empty", 0, false, false, "", NoticeEmpty},
		{"ready-positive", 5, false, false, "", NoticeNone},
		{"negative-count", -1, false, false, "", NoticeNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveCollectionNotice(tc.count, tc.unknown, tc.loading, tc.errText); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestResolvePagination(t *testing.T) {
	// First page with unknown total and HasMore.
	p := ResolvePagination(PaginationInput{
		Page: 1, Total: -1, HasMore: true, HasPreviousCB: true, HasNextCB: true,
	})
	if !p.TotalUnknown || !p.ShowPrevious || !p.PreviousDisabled || p.CanPrevious || p.NextIsLoadMore || p.NextDisabled || !p.CanNext {
		t.Fatalf("first page unknown total mismatch: %+v", p)
	}

	// Busy suppresses callbacks while keeping button Disabled=false for busy visual style.
	p = ResolvePagination(PaginationInput{
		Page: 2, Total: 20, HasMore: true, Busy: true, HasPreviousCB: true, HasNextCB: true,
	})
	if p.TotalUnknown || p.PreviousDisabled || p.CanPrevious || p.NextDisabled || p.CanNext {
		t.Fatalf("busy pagination mismatch: %+v", p)
	}

	// Ancestor disabled blocks action dispatch without changing busy visual styling.
	p = ResolvePagination(PaginationInput{
		Page: 2, Total: 20, HasMore: true, Busy: true, InheritedDisabled: true, HasPreviousCB: true, HasNextCB: true,
	})
	if p.PreviousDisabled || p.CanPrevious || p.NextDisabled || p.CanNext {
		t.Fatalf("inherited-disabled busy mismatch: %+v", p)
	}

	// More mode hides previous and switches next to Load more.
	p = ResolvePagination(PaginationInput{
		Page: 3, Total: -1, HasMore: true, More: true, HasPreviousCB: true, HasNextCB: true,
	})
	if p.ShowPrevious || p.CanPrevious || !p.NextIsLoadMore || p.NextDisabled || !p.CanNext {
		t.Fatalf("load-more mismatch: %+v", p)
	}

	// Missing callbacks disable actions even when bounds allow navigation.
	p = ResolvePagination(PaginationInput{Page: 3, Total: 50, HasMore: true})
	if !p.PreviousDisabled || p.CanPrevious || !p.NextDisabled || p.CanNext {
		t.Fatalf("nil callbacks mismatch: %+v", p)
	}

	// Explicit disabled disables both.
	p = ResolvePagination(PaginationInput{
		Page: 3, Total: 50, HasMore: true, Disabled: true, HasPreviousCB: true, HasNextCB: true,
	})
	if !p.PreviousDisabled || p.CanPrevious || !p.NextDisabled || p.CanNext {
		t.Fatalf("explicit disabled mismatch: %+v", p)
	}
}

func TestPageNavWindowLimits(t *testing.T) {
	for limit := 0; limit <= PageNavMaxWindow+1; limit++ {
		n := min(max(1, limit), PageNavMaxWindow)
		for _, tc := range []struct{ page, start int }{
			{1, 1},
			{50, 50 - n/2},
			{math.MaxInt, math.MaxInt - n + 1},
		} {
			plan := ResolvePageNav(PageNavInput{Page: tc.page, PageCount: math.MaxInt}, limit)
			if plan.Visible != n || plan.WindowStart != tc.start || plan.WindowEnd != tc.start+(n-1) {
				t.Fatalf("page=%d limit=%d got %+v, want %d slots starting at %d", tc.page, limit, plan, n, tc.start)
			}
		}
	}
}

func TestResolvePageNavAndActions(t *testing.T) {
	if plan := ResolvePageNav(PageNavInput{Page: 1, PageCount: 0, HasOnChange: true}, PageNavMaxWindow); !plan.Empty {
		t.Fatalf("PageCount=0 should be empty: %+v", plan)
	}
	if plan := ResolvePageNav(PageNavInput{Page: 1, PageCount: -5, HasOnChange: true}, PageNavMaxWindow); !plan.Empty {
		t.Fatalf("PageCount<0 should be empty: %+v", plan)
	}
	if next, ok := ResolvePageNavAction(PageNavPlan{Empty: true, Interactive: true}, PageNavNext, 0); ok || next != 0 {
		t.Fatalf("empty plan allowed action: (%d, %v)", next, ok)
	}

	// Single-page boundaries.
	p1 := ResolvePageNav(PageNavInput{Page: 1, PageCount: 1, HasOnChange: true}, PageNavMaxWindow)
	if p1.Empty || p1.Visible != 1 || p1.WindowStart != 1 || p1.WindowEnd != 1 || !p1.PrevDisabled || !p1.NextDisabled || p1.ViewportW != PageNavSlotSize || p1.MaxSlotX != 0 {
		t.Fatalf("PageCount=1 plan mismatch: %+v", p1)
	}
	if _, ok := ResolvePageNavAction(p1, PageNavPrevious, 0); ok {
		t.Fatal("prev allowed on page 1")
	}
	if _, ok := ResolvePageNavAction(p1, PageNavNext, 0); ok {
		t.Fatal("next allowed on single page")
	}
	if _, ok := ResolvePageNavAction(p1, PageNavJump, 1); ok {
		t.Fatal("jump to current page allowed")
	}
	if _, ok := ResolvePageNavAction(p1, PageNavActionKind(99), 1); ok {
		t.Fatal("unknown action kind allowed")
	}

	// 12-page symmetric sliding window checks.
	wantStarts := map[int]int{1: 1, 2: 1, 3: 1, 4: 2, 5: 3, 8: 6, 10: 8, 11: 8, 12: 8}
	for page, wantStart := range wantStarts {
		plan := ResolvePageNav(PageNavInput{Page: page, PageCount: 12, HasOnChange: true}, PageNavMaxWindow)
		if plan.WindowStart != wantStart || plan.WindowEnd != wantStart+4 || plan.Visible != 5 {
			t.Fatalf("page=%d: window=%d..%d visible=%d, want %d..%d", page, plan.WindowStart, plan.WindowEnd, plan.Visible, wantStart, wantStart+4)
		}
		if wantMark := float32(page-wantStart) * pageNavPitch; plan.MarkTargetX != wantMark {
			t.Fatalf("page=%d: MarkTargetX=%v want %v", page, plan.MarkTargetX, wantMark)
		}
	}

	// Clamping and overflow safety at MinInt and MaxInt.
	pMin := ResolvePageNav(PageNavInput{Page: math.MinInt, PageCount: math.MaxInt, HasOnChange: true}, PageNavMaxWindow)
	if pMin.Page != 1 || pMin.WindowStart != 1 || pMin.WindowEnd != 5 {
		t.Fatalf("MinInt clamp mismatch: %+v", pMin)
	}
	pMaxPrev := ResolvePageNav(PageNavInput{Page: math.MaxInt - 1, PageCount: math.MaxInt, HasOnChange: true}, PageNavMaxWindow)
	if next, ok := ResolvePageNavAction(pMaxPrev, PageNavNext, 0); !ok || next != math.MaxInt {
		t.Fatalf("MaxInt-1 -> Next = (%d, %v), want (MaxInt, true)", next, ok)
	}
	if prev, ok := ResolvePageNavAction(pMaxPrev, PageNavPrevious, 0); !ok || prev != math.MaxInt-2 {
		t.Fatalf("MaxInt-1 -> Prev = (%d, %v), want (MaxInt-2, true)", prev, ok)
	}
	if target, ok := ResolvePageNavAction(pMaxPrev, PageNavJump, math.MaxInt); !ok || target != math.MaxInt {
		t.Fatalf("MaxInt-1 -> Jump(MaxInt) = (%d, %v)", target, ok)
	}
	if _, ok := ResolvePageNavAction(pMaxPrev, PageNavJump, 0); ok {
		t.Fatal("Jump(0) allowed")
	}

	pMax := ResolvePageNav(PageNavInput{Page: math.MaxInt, PageCount: math.MaxInt, HasOnChange: true}, PageNavMaxWindow)
	if pMax.WindowStart != math.MaxInt-4 || pMax.WindowEnd != math.MaxInt || !pMax.NextDisabled {
		t.Fatalf("MaxInt plan mismatch: %+v", pMax)
	}
	if _, ok := ResolvePageNavAction(pMax, PageNavNext, 0); ok {
		t.Fatal("Next allowed at MaxInt boundary")
	}

	// Disabled, Busy, and nil OnPageChange suppress actions.
	for _, in := range []PageNavInput{
		{Page: 3, PageCount: 10, Disabled: true, HasOnChange: true},
		{Page: 3, PageCount: 10, Busy: true, HasOnChange: true},
		{Page: 3, PageCount: 10, HasOnChange: false},
	} {
		plan := ResolvePageNav(in, PageNavMaxWindow)
		if plan.Interactive {
			t.Fatalf("expected non-interactive for %+v", in)
		}
		if _, ok := ResolvePageNavAction(plan, PageNavNext, 0); ok {
			t.Fatalf("action allowed while unavailable: %+v", in)
		}
	}
}

func TestPageNavBeltStepAndRebase(t *testing.T) {
	if s := PlanPageNavBeltStep(5, 5, 20); s.Op != PageNavBeltHold || s.Offset != 0 {
		t.Fatalf("hold = %+v", s)
	}
	if s := PlanPageNavBeltStep(5, 6, 20); s.Op != PageNavBeltRebase || s.Offset != -pageNavPitch {
		t.Fatalf("+1 rebase = %+v", s)
	}
	if s := PlanPageNavBeltStep(5, 7, 20); s.Op != PageNavBeltRebase || s.Offset != -2*pageNavPitch {
		t.Fatalf("+2 rebase = %+v", s)
	}
	if s := PlanPageNavBeltStep(5, 4, 20); s.Op != PageNavBeltRebase || s.Offset != pageNavPitch {
		t.Fatalf("-1 rebase = %+v", s)
	}
	if s := PlanPageNavBeltStep(5, 3, 20); s.Op != PageNavBeltRebase || s.Offset != 2*pageNavPitch {
		t.Fatalf("-2 rebase = %+v", s)
	}
	// Far jumps enter at ±1.5*pitch clamped to available local room.
	if s := PlanPageNavBeltStep(1, 10, 20); s.Op != PageNavBeltFarJump || s.Offset != -1.5*pageNavPitch {
		t.Fatalf("forward far jump = %+v", s)
	}
	if s := PlanPageNavBeltStep(20, 10, 20); s.Op != PageNavBeltFarJump || s.Offset != 1.5*pageNavPitch {
		t.Fatalf("backward far jump = %+v", s)
	}
	// Clamped near window edges (windowStart=1 has 0 pages on left; windowStart=maxStart has 0 on right).
	if s := PlanPageNavBeltStep(20, 1, 20); s.Op != PageNavBeltFarJump || s.Offset != 1.5*pageNavPitch {
		t.Fatalf("backward jump to start = %+v", s)
	}
	if s := PlanPageNavBeltStep(1, 2, 20); s.Op != PageNavBeltRebase || s.Offset != -pageNavPitch {
		t.Fatalf("1->2 rebase = %+v", s)
	}
	if s := PlanPageNavBeltStep(1, 2, 2); s.Op != PageNavBeltRebase {
		t.Fatalf("1->2 max=2 = %+v", s)
	}
	if s := PlanPageNavBeltStep(10, 1, 1); s.Op != PageNavBeltFarJump || s.Offset != 0 {
		t.Fatalf("clamped to 0 when maxStart=1: %+v", s)
	}
	// Extreme int boundaries never overflow.
	if s := PlanPageNavBeltStep(math.MinInt, math.MaxInt, math.MaxInt); s.Op != PageNavBeltFarJump || s.Offset != -1.5*pageNavPitch {
		t.Fatalf("MinInt->MaxInt = %+v", s)
	}
	if s := PlanPageNavBeltStep(math.MaxInt, 1, math.MaxInt); s.Op != PageNavBeltFarJump || s.Offset != 1.5*pageNavPitch {
		t.Fatalf("MaxInt->1 = %+v", s)
	}
	if s := PlanPageNavBeltStep(5, 0, 0); s.Op != PageNavBeltFarJump || s.Offset != 0 {
		t.Fatalf("maxStart<=0 normalized: %+v", s)
	}

	// RebasePageNavBelt guards non-finite values and overflow.
	step := PageNavBeltStep{Op: PageNavBeltRebase, Offset: -pageNavPitch}
	if got := RebasePageNavBelt(12, step); got != 12-pageNavPitch {
		t.Fatalf("normal rebase = %v", got)
	}
	if got := RebasePageNavBelt(float32(math.NaN()), step); got != -pageNavPitch {
		t.Fatalf("NaN currentX rebase = %v", got)
	}
	if got := RebasePageNavBelt(float32(-math.MaxFloat32), PageNavBeltStep{Offset: -math.MaxFloat32}); got != -math.MaxFloat32 {
		t.Fatalf("overflow rebase = %v", got)
	}
	if got := RebasePageNavBelt(10, PageNavBeltStep{Offset: float32(math.NaN())}); got != 0 {
		t.Fatalf("NaN offset rebase = %v", got)
	}
}

func TestLayoutPageNavSlotsAndHelpers(t *testing.T) {
	var transit [PageNavMaxTransit]PageNavTransitSlot
	var window [PageNavMaxWindow]PageNavWindowSlot

	// Empty plan returns 0, 0.
	if tc, wc := LayoutPageNavSlots(PageNavPlan{Empty: true}, 0, false, &transit, &window); tc != 0 || wc != 0 {
		t.Fatalf("empty layout = (%d, %d)", tc, wc)
	}

	// Settled 5-page window with font tier checks (999 -> Body, 1000 -> Caption, 10000 -> Micro).
	plan := ResolvePageNav(PageNavInput{Page: 1000, PageCount: 10002, HasOnChange: true}, PageNavMaxWindow)
	tc, wc := LayoutPageNavSlots(plan, 0.01, false, &transit, &window)
	if tc != 0 || wc != 5 {
		t.Fatalf("settled layout = (%d, %d), want (0, 5)", tc, wc)
	}
	if window[0].Page != 998 || window[0].FontTier != PageNavFontBody || window[2].Page != 1000 || !window[2].Active || window[2].FontTier != PageNavFontCaption {
		t.Fatalf("unexpected window slots: %+v", window[:wc])
	}
	planMicro := ResolvePageNav(PageNavInput{Page: 10000, PageCount: 10002, HasOnChange: true}, PageNavMaxWindow)
	_, wc = LayoutPageNavSlots(planMicro, 0, true, &transit, &window)
	if window[2].FontTier != PageNavFontMicro || !window[2].Active || window[2].HasOpacity {
		t.Fatalf("active slot dimmed when groupDisabled: %+v", window[2])
	}
	if !window[0].HasOpacity || math.Abs(float64(window[0].Alpha-0.55)) > 1e-5 {
		t.Fatalf("inactive slot not dimmed by 0.55 when groupDisabled: %+v", window[0])
	}

	// Mid-flight conveyor produces transit slots and fades entering slots cleanly.
	planMid := ResolvePageNav(PageNavInput{Page: 50, PageCount: 100, HasOnChange: true}, PageNavMaxWindow)
	tc, wc = LayoutPageNavSlots(planMid, -1.5*pageNavPitch, false, &transit, &window)
	if wc != 5 || tc == 0 {
		t.Fatalf("mid-flight layout = (%d, %d)", tc, wc)
	}
	// Far-jump entry puts rightmost slot past maxSlotX+fadeSpan -> alpha == 0 -> IgnoreInput & AccessHidden.
	last := window[wc-1]
	if !last.IgnoreInput || !last.AccessHidden || last.Alpha != 0 {
		t.Fatalf("expected fully faded incoming non-active slot: %+v", last)
	}
	// When the host's current page itself is at the entering edge (Page=100), AccessHidden stays false.
	planEnd := ResolvePageNav(PageNavInput{Page: 100, PageCount: 100, HasOnChange: true}, PageNavMaxWindow)
	_, wc = LayoutPageNavSlots(planEnd, -1.5*pageNavPitch, false, &transit, &window)
	if cur := window[wc-1]; !cur.Active || !cur.IgnoreInput || cur.AccessHidden {
		t.Fatalf("active entering slot lost assistive visibility: %+v", cur)
	}

	// Mid-flight transit dimming under groupDisabled.
	tc, _ = LayoutPageNavSlots(planMid, -18, true, &transit, &window)
	if tc == 0 || transit[0].Alpha <= 0 || transit[0].Alpha > 0.45 {
		t.Fatalf("groupDisabled transit alpha out of (0, 0.45]: tc=%d slot=%+v", tc, transit[0])
	}

	// Non-finite beltX falls back safely to settled.
	tc, wc = LayoutPageNavSlots(planMid, float32(math.NaN()), false, &transit, &window)
	if tc != 0 || wc != 5 || window[0].StartX != PageNavClipPadX {
		t.Fatalf("NaN beltX fallback mismatch: tc=%d wc=%d slot0=%+v", tc, wc, window[0])
	}

	// Huge beltX at MaxInt PageCount never overflows or hangs.
	planMax := ResolvePageNav(PageNavInput{Page: math.MaxInt - 5, PageCount: math.MaxInt, HasOnChange: true}, PageNavMaxWindow)
	tc, wc = LayoutPageNavSlots(planMax, float32(math.MaxFloat32/4), false, &transit, &window)
	if tc > PageNavMaxTransit || wc != 5 {
		t.Fatalf("huge beltX produced invalid counts: tc=%d wc=%d", tc, wc)
	}

	// Helper edge coverage.
	if a := pageNavEdgeAlpha(float32(math.NaN()), 100); a != 0 {
		t.Fatalf("NaN edge alpha = %v", a)
	}
	if a := pageNavEdgeAlpha(5, -10); a <= 0 || a >= 1 {
		t.Fatalf("negative maxSlotX edge alpha = %v", a)
	}
	if n := clampFloatToIntRange(math.NaN(), -5, 5); n != -5 {
		t.Fatalf("NaN clampFloatToIntRange = %d", n)
	}
	if n := clampFloatToIntRange(1e30, -5, 5); n != 5 {
		t.Fatalf("high clampFloatToIntRange = %d", n)
	}
	if n := clampFloatToIntRange(0, 5, 2); n != 5 {
		t.Fatalf("inverted bounds clampFloatToIntRange = %d", n)
	}
}
