package tablecore

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func FuzzColumnOrderReconcile(f *testing.F) {
	f.Add(uint8(5), uint16(0b00001), []byte{0, 2, 1, 4, 3}, []byte{1, 4, 2})
	f.Add(uint8(6), uint16(0b00101), []byte{5, 4, 3, 2, 1, 0}, []byte{2, 5, 5, 9, 1})
	f.Add(uint8(0), uint16(0), []byte{}, []byte{0, 1})
	f.Add(uint8(1), uint16(1), []byte{0}, []byte{})
	f.Add(uint8(8), uint16(0b10101010), []byte{7, 6, 5, 4, 3, 2, 1, 0}, []byte{0, 3, 6})

	f.Fuzz(func(t *testing.T, rawN uint8, fixedMask uint16, firstPerm, secondPerm []byte) {
		n := int(rawN % 12)
		cols := make([]testCol, n)
		for i := range n {
			cols[i] = testCol{
				id:    "c" + strconv.Itoa(i),
				fixed: (fixedMask & (1 << uint(i))) != 0,
			}
		}
		buildOrder := func(raw []byte) []string {
			if len(raw) > 20 {
				raw = raw[:20]
			}
			out := make([]string, len(raw))
			for i, b := range raw {
				out[i] = "c" + strconv.Itoa(int(b%16))
			}
			return out
		}

		// Independent reference oracle implementing the column order contract.
		oracle := func(prev, cur []string) []string {
			if n == 0 {
				return nil
			}
			fixedByID := make(map[string]bool, n)
			for _, c := range cols {
				fixedByID[c.id] = c.fixed
			}
			var dedup []string
			seen := make(map[string]bool, n)
			for _, id := range cur {
				if _, ok := fixedByID[id]; ok && !seen[id] {
					seen[id] = true
					dedup = append(dedup, id)
				}
			}
			if len(dedup) == n {
				return dedup
			}
			// Partial order: permute only named movable IDs across their slots.
			var movables []string
			for _, id := range dedup {
				if !fixedByID[id] {
					movables = append(movables, id)
				}
			}
			var base []string
			inBase := make(map[string]bool, n)
			for _, id := range prev {
				if _, ok := fixedByID[id]; ok && !inBase[id] {
					inBase[id] = true
					base = append(base, id)
				}
			}
			for _, c := range cols {
				if !inBase[c.id] {
					inBase[c.id] = true
					base = append(base, c.id)
				}
			}
			mi := 0
			out := make([]string, len(base))
			for i, id := range base {
				if seen[id] && !fixedByID[id] {
					out[i] = movables[mi]
					mi++
				} else {
					out[i] = id
				}
			}
			return out
		}

		var state ColumnOrder
		cur1 := buildOrder(firstPerm)
		want1 := oracle(nil, cur1)
		got1, changed1 := reconcileCols(&state, cur1, cols)
		if n == 0 {
			if len(got1) != 0 {
				t.Fatalf("empty catalog returned %v", got1)
			}
			return
		}
		if !changed1 || !slices.Equal(got1, want1) {
			t.Fatalf("step1: got=(%v,%v) want=%v (cur=%v cols=%+v)", got1, changed1, want1, cur1, cols)
		}
		// Idempotence on repeat call with same order.
		if next, changed := reconcileCols(&state, got1, cols); changed || next != nil {
			t.Fatalf("step1 repeat not idempotent: (%v, %v)", next, changed)
		}
		// Detached slice check.
		snap1 := slices.Clone(got1)
		got1[0] = "tampered"

		cur2 := buildOrder(secondPerm)
		want2 := oracle(snap1, cur2)
		got2, changed2 := reconcileCols(&state, cur2, cols)
		if slices.Equal(cur2, snap1) {
			if changed2 || got2 != nil {
				t.Fatalf("step2 unchanged order signaled change: (%v, %v)", got2, changed2)
			}
		} else {
			if !changed2 || !slices.Equal(got2, want2) {
				t.Fatalf("step2: got=(%v,%v) want=%v (prev=%v cur=%v cols=%+v)", got2, changed2, want2, snap1, cur2, cols)
			}
		}
	})
}

func FuzzPageNavPlanAndAction(f *testing.F) {
	f.Add(1, 0, uint8(0b001), 1, uint8(0))
	f.Add(1, 1, uint8(0b001), 1, uint8(1))
	f.Add(5, 12, uint8(0b001), 8, uint8(2))
	f.Add(math.MinInt, math.MaxInt, uint8(0b001), math.MaxInt, uint8(2))
	f.Add(math.MaxInt-1, math.MaxInt, uint8(0b001), math.MaxInt, uint8(1))
	f.Add(math.MaxInt, math.MaxInt, uint8(0b001), 1, uint8(0))
	f.Add(3, 10, uint8(0b111), 4, uint8(2))

	f.Fuzz(func(t *testing.T, page, pageCount int, flags uint8, target int, rawKind uint8) {
		disabled := flags&1 != 0
		busy := flags&2 != 0
		hasCB := flags&4 != 0

		plan := ResolvePageNav(PageNavInput{
			Page: page, PageCount: pageCount,
			Disabled: disabled, Busy: busy, HasOnChange: hasCB,
		}, PageNavMaxWindow)

		// Independent oracle.
		if pageCount <= 0 {
			if !plan.Empty {
				t.Fatalf("PageCount=%d must produce Empty plan: %+v", pageCount, plan)
			}
			for _, k := range []PageNavActionKind{PageNavPrevious, PageNavNext, PageNavJump} {
				if _, ok := ResolvePageNavAction(plan, k, target); ok {
					t.Fatalf("Empty plan allowed action %v", k)
				}
			}
			return
		}
		if plan.Empty {
			t.Fatalf("positive PageCount=%d produced Empty plan", pageCount)
		}

		wantPage := page
		if wantPage < 1 {
			wantPage = 1
		}
		if wantPage > pageCount {
			wantPage = pageCount
		}
		if plan.Page != wantPage || plan.PageCount != pageCount {
			t.Fatalf("clamped page = %d/%d, want %d/%d", plan.Page, plan.PageCount, wantPage, pageCount)
		}
		wantVis := pageCount
		if wantVis > 5 {
			wantVis = 5
		}
		if plan.Visible != wantVis {
			t.Fatalf("Visible=%d want %d", plan.Visible, wantVis)
		}
		if plan.WindowStart < 1 || plan.WindowEnd > pageCount || plan.WindowEnd-plan.WindowStart+1 != wantVis {
			t.Fatalf("window [%d..%d] violates bounds/length %d/%d", plan.WindowStart, plan.WindowEnd, wantVis, pageCount)
		}
		if plan.Page < plan.WindowStart || plan.Page > plan.WindowEnd {
			t.Fatalf("active page %d outside window [%d..%d]", plan.Page, plan.WindowStart, plan.WindowEnd)
		}
		// Centered invariant when at least 2 pages exist on each side.
		if pageCount >= 5 && wantPage >= 3 && wantPage <= pageCount-2 {
			if plan.WindowStart != wantPage-2 || plan.WindowEnd != wantPage+2 {
				t.Fatalf("not centered: page=%d count=%d window=[%d..%d]", wantPage, pageCount, plan.WindowStart, plan.WindowEnd)
			}
		}

		wantInteractive := !disabled && !busy && hasCB
		if plan.Interactive != wantInteractive {
			t.Fatalf("Interactive=%v want %v", plan.Interactive, wantInteractive)
		}

		kind := PageNavActionKind(rawKind % 4)
		gotNext, ok := ResolvePageNavAction(plan, kind, target)
		if !wantInteractive {
			if ok {
				t.Fatalf("non-interactive plan emitted action (%d)", gotNext)
			}
			return
		}
		switch kind {
		case PageNavPrevious:
			if wantPage == 1 {
				if ok {
					t.Fatal("Previous emitted at page 1")
				}
			} else if !ok || gotNext != wantPage-1 {
				t.Fatalf("Previous = (%d, %v), want (%d, true)", gotNext, ok, wantPage-1)
			}
		case PageNavNext:
			if wantPage == pageCount {
				if ok {
					t.Fatal("Next emitted at PageCount")
				}
			} else if !ok || gotNext != wantPage+1 {
				t.Fatalf("Next = (%d, %v), want (%d, true)", gotNext, ok, wantPage+1)
			}
		case PageNavJump:
			wantOK := target >= 1 && target <= pageCount && target != wantPage
			if ok != wantOK || (wantOK && gotNext != target) {
				t.Fatalf("Jump(%d) from %d/%d = (%d, %v), want (%d, %v)", target, wantPage, pageCount, gotNext, ok, target, wantOK)
			}
		default:
			if ok {
				t.Fatalf("invalid action kind %d succeeded", kind)
			}
		}
	})
}

func FuzzPageNavBeltMotionAndSlots(f *testing.F) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	f.Add(1, 5, 20, float32(0), false)
	f.Add(1, 10, 50, float32(-54), false)
	f.Add(50, 1, 50, float32(54), true)
	f.Add(math.MinInt, math.MaxInt, math.MaxInt, nan, false)
	f.Add(math.MaxInt, 1, math.MaxInt, inf, true)
	f.Add(10, 12, 100, float32(math.MaxFloat32), false)
	f.Add(10, 8, 100, float32(-math.MaxFloat32), true)

	f.Fuzz(func(t *testing.T, prevStart, page, pageCount int, beltX float32, groupDisabled bool) {
		plan := ResolvePageNav(PageNavInput{Page: page, PageCount: pageCount, HasOnChange: true}, PageNavMaxWindow)
		if plan.Empty {
			return
		}
		step := PlanPageNavBeltStep(prevStart, plan.WindowStart, plan.MaxStart)
		if !kernelbase.IsFinite32(step.Offset) {
			t.Fatalf("non-finite belt offset: %+v", step)
		}
		if step.Op == PageNavBeltFarJump {
			maxLeft := float32(min(plan.WindowStart-1, 2)) * pageNavPitch
			maxRight := float32(min(plan.MaxStart-plan.WindowStart, 2)) * pageNavPitch
			if step.Offset < -maxLeft-1e-4 || step.Offset > maxRight+1e-4 {
				t.Fatalf("far-jump offset %v out of local clamp [-%v, %v]", step.Offset, maxLeft, maxRight)
			}
		}
		rebased := RebasePageNavBelt(beltX, step)
		if !kernelbase.IsFinite32(rebased) {
			t.Fatalf("non-finite rebased beltX: %v", rebased)
		}

		var transit [PageNavMaxTransit]PageNavTransitSlot
		var window [PageNavMaxWindow]PageNavWindowSlot
		tc, wc := LayoutPageNavSlots(plan, beltX, groupDisabled, &transit, &window)
		if wc != plan.Visible {
			t.Fatalf("windowCount=%d want %d", wc, plan.Visible)
		}
		if tc < 0 || tc > PageNavMaxTransit {
			t.Fatalf("transitCount=%d out of bounds", tc)
		}

		seenTransit := map[int]bool{}
		for i := range tc {
			s := transit[i]
			if s.Page < 1 || s.Page > plan.PageCount {
				t.Fatalf("transit page %d out of [1..%d]", s.Page, plan.PageCount)
			}
			if s.Page >= plan.WindowStart && s.Page <= plan.WindowEnd {
				t.Fatalf("transit page %d overlaps active window [%d..%d]", s.Page, plan.WindowStart, plan.WindowEnd)
			}
			if seenTransit[s.Page] {
				t.Fatalf("duplicate transit page %d", s.Page)
			}
			seenTransit[s.Page] = true
			if !kernelbase.IsFinite32(s.StartX) || !kernelbase.IsFinite32(s.TopY) || !kernelbase.IsFinite32(s.Alpha) || s.Alpha <= 0 || s.Alpha > 1 {
				t.Fatalf("invalid transit slot geometry/alpha: %+v", s)
			}
		}

		activeCount := 0
		for i := range wc {
			s := window[i]
			if s.Page != plan.WindowStart+i {
				t.Fatalf("window slot %d page=%d want %d", i, s.Page, plan.WindowStart+i)
			}
			if !kernelbase.IsFinite32(s.StartX) || !kernelbase.IsFinite32(s.TopY) || !kernelbase.IsFinite32(s.Alpha) || s.Alpha < 0 || s.Alpha > 1 {
				t.Fatalf("invalid window slot: %+v", s)
			}
			if s.Active {
				activeCount++
				if s.AccessHidden {
					t.Fatalf("active slot %+v must never be AccessHidden", s)
				}
			}
			if !kernelbase.IsFinite32(beltX) || kernelbase.Abs32(beltX) <= pageNavSettleEpsilon {
				wantX := float32(i)*pageNavPitch + PageNavClipPadX
				if kernelbase.Abs32(s.StartX-wantX) > 1e-4 {
					t.Fatalf("settled slot %d StartX=%v want %v", i, s.StartX, wantX)
				}
			}
		}
		if activeCount != 1 {
			t.Fatalf("activeCount=%d, want 1", activeCount)
		}
	})
}

func FuzzValueBarScalePlanAndRect(f *testing.F) {
	f.Add(1., 1., float32(91000), float32(0), float32(75000.0234375), float32(28), float32(.12), float32(1), float32(4), float32(0), uint8(2))
	f.Add(1., 1., float32(1), float32(0), float32(16777216), float32(28), float32(1), float32(1), float32(4), float32(0), uint8(2))
	nan64, inf64, ninf64 := math.NaN(), math.Inf(1), math.Inf(-1)
	nan32, inf32 := float32(math.NaN()), float32(math.Inf(1))
	f.Add(50.0, 100.0, float32(10), float32(20), float32(200), float32(28), float32(0.5), float32(1), float32(6), float32(26), uint8(0b01))
	f.Add(0.0, 100.0, float32(0), float32(0), float32(100), float32(26), float32(0), float32(1), float32(4), float32(0), uint8(0b00))
	f.Add(1e-300, 1e300, float32(0), float32(0), float32(2), float32(10), float32(0), float32(1), float32(4), float32(-1), uint8(0b11))
	f.Add(1e308, 1e-308, float32(-50), float32(10), float32(300), float32(32), float32(1), float32(0.5), float32(10), float32(40), uint8(0b10))
	f.Add(nan64, inf64, nan32, inf32, float32(-10), float32(1), nan32, inf32, nan32, nan32, uint8(0b111))
	f.Add(ninf64, -5.0, float32(math.MaxFloat32), float32(0), float32(math.MaxFloat32), float32(26), float32(0.5), float32(1), float32(4), inf32, uint8(0b01))

	f.Fuzz(func(t *testing.T, val, scale float64, bx, by, bw, bh, drawnRatio, entranceP, radius, minH float32, flags uint8) {
		unknown := flags&1 != 0
		anchorEnd := flags&2 != 0
		rtl := flags&4 != 0

		// Independent ValueBarScale oracle over 3 synthetic rows.
		sampleVals := [3]float64{val, scale, val * 0.5}
		sampleKnown := [3]bool{!unknown, true, flags&8 != 0}
		gotScale := ValueBarScale(3, func(i int) (float64, bool) { return sampleVals[i], sampleKnown[i] })
		var wantScale float64
		for i := range sampleVals {
			v := sampleVals[i]
			if sampleKnown[i] && !math.IsNaN(v) && !math.IsInf(v, 0) && v > wantScale {
				wantScale = v
			}
		}
		if gotScale != wantScale || !kernelbase.IsFinite64(gotScale) || gotScale < 0 {
			t.Fatalf("ValueBarScale = %v, want %v", gotScale, wantScale)
		}

		plan := ResolveValueBar(ValueBarInput{
			Value: val, Scale: scale, Unknown: unknown,
			AnchorEnd: anchorEnd, MinHeight: minH, RTL: rtl,
		})
		if !kernelbase.IsFinite32(plan.TargetRatio) || plan.TargetRatio < 0 || plan.TargetRatio > 1 {
			t.Fatalf("TargetRatio out of [0,1]: %+v", plan)
		}
		if !kernelbase.IsFinite32(plan.MinHeight) || plan.MinHeight <= 0 {
			t.Fatalf("MinHeight invalid: %+v", plan)
		}
		if plan.UnknownText == "" {
			t.Fatal("empty UnknownText fallback")
		}
		// Classification exclusivity.
		if plan.IsUnknown && (plan.IsZero || plan.HasPositiveBar) {
			t.Fatalf("unknown overlaps zero/positive: %+v", plan)
		}
		if plan.IsZero && plan.HasPositiveBar {
			t.Fatalf("zero overlaps positive: %+v", plan)
		}

		bounds := Rect{X: bx, Y: by, W: bw, H: bh}
		bar, ok := ResolveValueBarRect(bounds, plan, drawnRatio, entranceP, radius)
		if !ok {
			return
		}
		if !plan.HasPositiveBar || plan.IsUnknown || plan.IsZero {
			t.Fatalf("painted bar for non-positive plan: %+v bar=%+v", plan, bar)
		}
		for _, v := range []float32{bar.Rect.X, bar.Rect.Y, bar.Rect.W, bar.Rect.H, bar.Radius} {
			if !kernelbase.IsFinite32(v) {
				t.Fatalf("non-finite bar output: %+v", bar)
			}
		}
		if bar.Rect.W <= 0 || bar.Rect.H <= 0 || bar.Radius < 0 {
			t.Fatalf("non-positive bar size or negative radius: %+v", bar)
		}
		if bar.Radius > min(bar.Rect.W, bar.Rect.H)/2+1e-4 {
			t.Fatalf("radius exceeds half min dimension: %+v", bar)
		}
		if bar.Rect.W == bw && bar.Rect.X != bx {
			t.Fatalf("full width bar shifted from %v to %v", bx, bar.Rect.X)
		}
		// Independent containment & LTR<->RTL horizontal mirror symmetry on moderate finite bounds.
		if math.Abs(float64(bx)) < 1e5 && math.Abs(float64(by)) < 1e5 && bw > 0 && bw < 1e5 && bh > 2 && bh < 1e5 {
			const tol = 1e-2
			if float64(bar.Rect.X) < float64(bx)-tol || float64(bar.Rect.X)+float64(bar.Rect.W) > float64(bx)+float64(bw)+tol {
				t.Fatalf("bar horizontal overflow: bounds=%+v bar=%+v", bounds, bar)
			}
			if float64(bar.Rect.Y) < float64(by)-tol || float64(bar.Rect.Y)+float64(bar.Rect.H) > float64(by)+float64(bh)+tol {
				t.Fatalf("bar vertical overflow: bounds=%+v bar=%+v", bounds, bar)
			}

			mirroredPlan := ResolveValueBar(ValueBarInput{
				Value: val, Scale: scale, Unknown: unknown,
				AnchorEnd: anchorEnd, MinHeight: minH, RTL: !rtl,
			})
			mirroredBar, okM := ResolveValueBarRect(bounds, mirroredPlan, drawnRatio, entranceP, radius)
			if !okM {
				t.Fatalf("mirrored RTL=%v failed to paint", !rtl)
			}
			if kernelbase.Abs32(bar.Rect.W-mirroredBar.Rect.W) > tol || kernelbase.Abs32(bar.Rect.H-mirroredBar.Rect.H) > tol {
				t.Fatalf("LTR/RTL size mismatch: %+v vs %+v", bar, mirroredBar)
			}
			wantMirrorX := float64(bx) + float64(bw) - (float64(bar.Rect.X) - float64(bx) + float64(bar.Rect.W))
			if math.Abs(float64(mirroredBar.Rect.X)-wantMirrorX) > tol {
				t.Fatalf("LTR/RTL mirror X mismatch: got=%v want=%v (bounds=%+v bar=%+v)", mirroredBar.Rect.X, wantMirrorX, bounds, bar)
			}
		}
	})
}

func FuzzEntranceClockStaggerAndTemplate(f *testing.F) {
	f.Add(0, int64(2100e6), int64(200e6), int64(500e6), int64(-200e6), uint8(0), "142.6", 142.6, float32(0.5))
	f.Add(5, int64(0), int64(0), int64(800e6), int64(1500e6), uint8(1), "$1,234,567.89 USD", 1234567.89, float32(0.25))
	f.Add(-3, int64(math.MaxInt64), int64(math.MaxInt64), int64(100e6), int64(100e6), uint8(0), "12.3%", 0.123, float32(0.75))
	f.Add(100, int64(-50), int64(-10), int64(0), int64(math.MaxInt64/2), uint8(0b111), "¥1,234.50 元", 1234.50, float32(math.NaN()))
	f.Add(2, int64(1000e6), int64(250e6), int64(-999e6), int64(5000e6), uint8(0b10), "0012.3", 12.3, float32(1))

	f.Fuzz(func(t *testing.T, rowIdx int, durNs, stagNs, dt1Ns, dt2Ns int64, flags uint8, tmpl string, val float64, progress float32) {
		shared := flags&1 != 0
		reduce1 := flags&2 != 0
		winInst1 := flags&4 != 0
		key2Diff := flags&8 != 0

		var clock EntranceClock
		var cell EntranceCellState
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

		in1 := EntranceSampleInput{
			RowIndex:      rowIdx,
			EntranceKey:   "gen-a",
			Duration:      time.Duration(durNs),
			Stagger:       time.Duration(stagNs),
			ReduceMotion:  reduce1,
			WindowInstant: winInst1,
		}
		p0, d0 := SampleEntrance(&clock, shared, &cell, base, in1)
		p1, d1 := SampleEntrance(&clock, shared, &cell, base.Add(time.Duration(dt1Ns)), in1)

		in2 := in1
		in2.ReduceMotion = false
		in2.WindowInstant = false
		if key2Diff {
			in2.EntranceKey = "gen-b"
		}
		p2, d2 := SampleEntrance(&clock, shared, &cell, base.Add(time.Duration(dt2Ns)), in2)

		for idx, pair := range []struct {
			p float32
			d time.Duration
		}{{p0, d0}, {p1, d1}, {p2, d2}} {
			if !kernelbase.IsFinite32(pair.p) || pair.p < 0 || pair.p > 1 {
				t.Fatalf("step %d invalid progress %v", idx, pair.p)
			}
			if pair.d < 0 {
				t.Fatalf("step %d negative delay %v", idx, pair.d)
			}
			if pair.p > 0 && pair.d != 0 {
				t.Fatalf("step %d active entrance with non-zero delay %v", idx, pair.d)
			}
		}
		// Monotonicity within the same EntranceKey, even when dt1Ns < 0 (backward clock jump).
		if p1 < p0 {
			t.Fatalf("same-generation progress rewound: %v -> %v", p0, p1)
		}
		if !key2Diff && p2 < p1 {
			t.Fatalf("same-generation step2 rewound: %v -> %v", p1, p2)
		}
		if (winInst1 || reduce1) && (p0 != 1 || d0 != 0) {
			t.Fatalf("instant/reduced step0 did not settle immediately: (%v, %v)", p0, d0)
		}

		// Structured independent reference oracle for numeric templates:
		// generate a valid template from independently chosen prefix, suffix,
		// decimal precision (0..9), grouping, and positive magnitude, then compare
		// the full formatted string against an independent strconv.FormatFloat
		// reference.
		prefixes := [...]string{"", "$", "¥", "约 ", "~"}
		suffixes := [...]string{"", " h", " 元", " USD", " ms"}
		prefix := prefixes[int(flags>>4)%len(prefixes)]
		suffix := suffixes[int(flags>>6)%len(suffixes)]
		decimals := int(uint(rowIdx) % 10)
		grouped := flags&16 != 0

		target := val
		if !kernelbase.IsFinite64(target) || target <= 0 || target > 1e20 {
			bits := math.Float64bits(val)
			target = float64(bits%1_000_000_000+1) / math.Pow10(decimals%5)
		}
		refFormatNumber := func(x float64, dec int, useGroup bool) string {
			s := strconv.FormatFloat(x, 'f', dec, 64)
			if !useGroup {
				return s
			}
			intPart, fracPart := s, ""
			if dot := strings.IndexByte(s, '.'); dot >= 0 {
				intPart, fracPart = s[:dot], s[dot:]
			}
			if len(intPart) <= 3 {
				return s
			}
			out := make([]byte, 0, len(s)+(len(intPart)-1)/3)
			for i := 0; i < len(intPart); i++ {
				if i > 0 && (len(intPart)-i)%3 == 0 {
					out = append(out, ',')
				}
				out = append(out, intPart[i])
			}
			out = append(out, fracPart...)
			return string(out)
		}

		clampedP := float32(0)
		if !math.IsNaN(float64(progress)) && !math.IsInf(float64(progress), 0) && progress > 0 {
			clampedP = progress
			if clampedP > 1 {
				clampedP = 1
			}
		}
		expectedCurrent := target * float64(clampedP)
		if math.IsNaN(expectedCurrent) || math.IsInf(expectedCurrent, 0) || expectedCurrent <= 0 {
			expectedCurrent = 0
		}

		validTmpl := prefix + refFormatNumber(target, decimals, grouped) + suffix
		gotDisplay, gotAnim := FormatValueBarEntranceText(validTmpl, target, progress, nil)
		wantDisplay := prefix + refFormatNumber(expectedCurrent, decimals, grouped) + suffix
		if !gotAnim || gotDisplay != wantDisplay {
			t.Fatalf("structured template %q (target=%v p=%v dec=%d grouped=%v): got=(%q, %v), want=(%q, true)",
				validTmpl, target, progress, decimals, grouped, gotDisplay, gotAnim, wantDisplay)
		}

		// Arbitrary-string rejection and no-panic checks (without calling back
		// into the parser under test).
		display, anim := FormatValueBarEntranceText(tmpl, val, progress, nil)
		if !kernelbase.IsFinite64(val) || val <= 0 || tmpl == "" {
			if anim || display != tmpl {
				t.Fatalf("invalid val/empty template (%q, %v) animated -> (%q, %v)", tmpl, val, display, anim)
			}
		}
		if !anim {
			if display != tmpl {
				t.Fatalf("non-animated output altered verbatim text: tmpl=%q display=%q", tmpl, display)
			}
		} else {
			hasDigit := false
			for i := 0; i < len(display); i++ {
				if display[i] >= '0' && display[i] <= '9' {
					hasDigit = true
					break
				}
			}
			if !hasDigit {
				t.Fatalf("animated output %q from %q contained no ASCII digit", display, tmpl)
			}
		}
	})
}
