package tabscore

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func FuzzOverflowAndCompression(f *testing.F) {
	f.Add(float32(900), float32(800), float32(1200), float32(32), float32(36), float32(48), float32(0), float32(0), int(12), uint8(0), uint8(1), true, true, true, true, false)
	f.Add(float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(-10), float32(-5), int(0), uint8(2), uint8(0), false, false, false, false, true)
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.NaN()), float32(1e30), float32(-1e30), float32(math.NaN()), float32(math.Inf(1)), int(500), uint8(3), uint8(1), true, true, false, true, true)
	f.Add(float32(180), float32(160), float32(200), float32(24), float32(28), float32(0), float32(260), float32(12), int(1), uint8(1), uint8(0), false, true, true, false, false)

	f.Fuzz(func(t *testing.T, width, vpW, listW, leadW, addW, trailW, maxTabW, stripInset float32, count int, variantRaw, overflowRaw uint8, compact, hasLead, hasAdd, hasTrail, rtl bool) {
		if count < -5 {
			count = -5
		}
		if count > 5000 {
			count = 5000
		}
		o := StripOptions{
			Variant:     Variant(variantRaw % 4),
			Overflow:    OverflowMode(overflowRaw % 2),
			Compact:     compact,
			MaxTabWidth: maxTabW,
			StripInset:  stripInset,
		}
		var ov OverflowState
		m := OverflowState{
			Width: width, ViewportWidth: vpW, ListWidth: listW,
			LeadingWidth: leadW, AddWidth: addW, TrailingWidth: trailW,
		}
		ov.UpdateMeasurements(m)
		// Independent oracle: all stored measurements are finite and non-negative.
		for _, v := range []float32{ov.Width, ov.ViewportWidth, ov.ListWidth, ov.LeadingWidth, ov.AddWidth, ov.TrailingWidth} {
			if !kernelbase.IsFinite32(v) || v < 0 {
				t.Fatalf("non-finite or negative stored measurement: %+v", ov)
			}
		}
		// Idempotence: applying the identical raw measurement again must not report a change.
		if ch, _ := ov.UpdateMeasurements(m); ch {
			t.Fatalf("repeated identical UpdateMeasurements reported changed=true")
		}

		availVP, availTab, measured := ov.CompressBudget(o, defaultTestMetrics, hasLead, hasAdd, hasTrail)
		if !kernelbase.IsFinite32(availVP) || availVP < 0 || !kernelbase.IsFinite32(availTab) || availTab < 0 {
			t.Fatalf("invalid CompressBudget: (%v,%v,%v)", availVP, availTab, measured)
		}
		if availTab > availVP {
			t.Fatalf("availTab %v > availVP %v", availTab, availVP)
		}

		w := CompressTabWidth(availTab, count, o, defaultTestMetrics, measured)
		if !kernelbase.IsFinite32(w) || w <= 0 {
			t.Fatalf("invalid CompressTabWidth: %v", w)
		}
		if measured && count > 0 {
			if w < compressMinTabWidth {
				t.Fatalf("CompressTabWidth %v below floor %v", w, compressMinTabWidth)
			}
			// Independent monotonicity oracle: adding another tab cannot widen uniform width.
			wMore := CompressTabWidth(availTab, count+1, o, defaultTestMetrics, measured)
			if wMore > w+1e-4 {
				t.Fatalf("non-monotonic compress width: count=%d->%v, count+1->%v", count, w, wMore)
			}
		}

		capW := ov.CappedScrollMaxTabWidth(o, defaultTestMetrics, count, hasAdd, hasTrail)
		if !kernelbase.IsFinite32(capW) {
			t.Fatalf("non-finite CappedScrollMaxTabWidth: %v", capW)
		}

		lay := ResolveTabLayout(o, defaultTestMetrics, hasAdd, compact, w)
		if !hasAdd && lay.ShowClose {
			t.Fatal("non-closable tab showed close button")
		}
		if o.Overflow == OverflowCompress {
			if w < 48 && lay.ShowClose {
				t.Fatalf("compress tabW=%v < 48 still showed close", w)
			}
			if w < 56 && lay.ShowLabel {
				t.Fatalf("compress tabW=%v < 56 still showed label", w)
			}
		}
		if !kernelbase.IsFinite32(lay.Gap) || !kernelbase.IsFinite32(lay.SidePad) || !kernelbase.IsFinite32(lay.ClosePad) || !kernelbase.IsFinite32(lay.UnderlineInset) || !kernelbase.IsFinite32(lay.MaxWidth) {
			t.Fatalf("non-finite TabItemLayout: %+v", lay)
		}

		nextScroll := StepScrollX(width, vpW, listW, hasLead)
		maxScroll := kernelbase.NonNegFinite32(vpW)
		if !kernelbase.IsFinite32(nextScroll) || nextScroll < 0 || nextScroll > maxScroll {
			t.Fatalf("StepScrollX out of bounds [0,%v]: got %v", maxScroll, nextScroll)
		}

		_, _, fadeW, inset := OverflowFadeGeometry(Rect{X: width, Y: 0, W: vpW, H: 36}, Rect{X: leadW, Y: 0, W: listW, H: 36}, o.Variant == VariantDeck)
		if !kernelbase.IsFinite32(fadeW) || fadeW < 0 || !kernelbase.IsFinite32(inset) || inset < 0 {
			t.Fatalf("invalid OverflowFadeGeometry: fadeW=%v inset=%v", fadeW, inset)
		}
		_, _, sy, sh := OverflowSeamGeometry(Rect{X: width, Y: 0, W: vpW, H: 42}, Rect{X: leadW, Y: 0, W: listW, H: 42}, RowHeight(o))
		if !kernelbase.IsFinite32(sy) || !kernelbase.IsFinite32(sh) || sh < 0 {
			t.Fatalf("invalid OverflowSeamGeometry: y=%v h=%v", sy, sh)
		}
		_ = ov.NeedsNavigation(o, defaultTestMetrics, hasAdd, hasTrail)
		_, _ = DeckOverflowRadii(maxTabW, compact, hasLead, hasAdd, hasTrail, rtl)
	})
}

func FuzzPluckedGeometryAndMotion(f *testing.F) {
	f.Add(float32(10), float32(20), float32(120), float32(36), float32(50), float32(25), int64(45), uint8(0), true, false, false, true, false, false)
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(-5), float32(0), float32(math.Inf(-1)), float32(math.NaN()), int64(-100), uint8(1), false, true, true, false, true, true)
	f.Add(float32(1e20), float32(-1e20), float32(1e20), float32(31), float32(1e19), float32(15), int64(1500), uint8(2), true, true, false, true, false, true)

	f.Fuzz(func(t *testing.T, rx, ry, rw, rh, px, py float32, elapsedMS int64, devRaw uint8, closable, rtl, reduced, hovered, pressed, on bool) {
		if elapsedMS < -10_000 {
			elapsedMS = -10_000
		}
		if elapsedMS > 10_000 {
			elapsedMS = 10_000
		}
		t0 := time.Unix(5000, 0)
		var p PluckedState
		p.OnPointerDown(px, py, PointerDevice(devRaw%3))
		p.OnPointerMove(px+4, py-6, t0, testPluckedTimings.VelWindow)
		p.OnPointerUp(px+4, py-6, t0.Add(10*time.Millisecond))

		tabRect := Rect{X: rx, Y: ry, W: rw, H: rh}
		stripRect := Rect{X: 0, Y: 0, W: 600, H: 42}
		fc := p.BeginFrame(t0.Add(100*time.Millisecond), 0, rtl, reduced, testPluckedTimings)
		st := p.PrepareItem("tab", false)
		_ = p.UpdateItem(st, closable, hovered, pressed, false, false, on, tabRect, stripRect, true, 12, &fc)
		p.EndFrame(1, false, true)

		evalTime := t0.Add(100*time.Millisecond + time.Duration(elapsedMS)*time.Millisecond)
		stroke := EvalPluckedStroke(tabRect, 12, closable, rtl, st, evalTime, on, reduced)

		// Independent geometric and termination invariants.
		for _, v := range []float32{stroke.X0, stroke.X1, stroke.RestY, stroke.CtrlX, stroke.CtrlY, stroke.TrimFrom, stroke.TrimTo} {
			if !kernelbase.IsFinite32(v) {
				t.Fatalf("non-finite stroke field: %+v", stroke)
			}
		}
		if stroke.Draw {
			if stroke.X1-stroke.X0 <= 2 {
				t.Fatalf("drawn span too narrow: %+v", stroke)
			}
			if kernelbase.IsFiniteRect(tabRect) && (stroke.X0 < tabRect.X-1e-3 || stroke.X1 > tabRect.X+tabRect.W+1e-3) {
				t.Fatalf("drawn span [%v,%v] outside tab [%v,%v]", stroke.X0, stroke.X1, tabRect.X, tabRect.X+tabRect.W)
			}
		}
		if stroke.Trim {
			if stroke.TrimFrom < 0 || stroke.TrimTo > 1 || stroke.TrimFrom > stroke.TrimTo {
				t.Fatalf("invalid trim range [%v,%v]", stroke.TrimFrom, stroke.TrimTo)
			}
		}
		if reduced {
			if stroke.NeedFrame {
				t.Fatal("reduced motion requested animation frame")
			}
			if stroke.Draw && !stroke.Flat {
				t.Fatalf("reduced motion bent string: %+v", stroke)
			}
		}
		// Idle termination oracle: well past max ring (1.1s) + reveal (138ms), string must settle idle and flat.
		far := EvalPluckedStroke(tabRect, 12, closable, rtl, st, t0.Add(5*time.Second), on, reduced)
		if far.NeedFrame || (far.Draw && !far.Flat) {
			t.Fatalf("plucked string failed to settle flat and idle after 5s: %+v", far)
		}
	})
}

func FuzzDragReorderInvariants(f *testing.F) {
	f.Add(uint8(4), uint8(0), float32(150), float32(12), float32(300), float32(40), float32(200), false, false, false)
	f.Add(uint8(5), uint8(3), float32(math.NaN()), float32(20), float32(0), float32(0), float32(100), true, true, true)
	f.Add(uint8(3), uint8(1), float32(math.Inf(1)), float32(-50), float32(200), float32(50), float32(50), true, false, false)
	f.Add(uint8(3), uint8(2), float32(math.Inf(-1)), float32(50), float32(200), float32(50), float32(50), false, true, false)

	f.Fuzz(func(t *testing.T, nRaw, fromRaw uint8, ptrX, grabDelta, vpW, scrollX, maxX float32, rtl, reduced, isDeck bool) {
		n := int(nRaw%12) + 2
		from := int(fromRaw) % n
		items := make(testTabList, n)
		widths := make([]float32, n)
		for i := range n {
			items[i] = TabMeta{ID: fmt.Sprintf("tab-%d", i), Label: "T"}
			widths[i] = float32(40 + (i*23)%90)
		}

		// Build monotonic physical coordinates (LTR increases X, RTL decreases X).
		listBox := Rect{X: 10, Y: 0, W: 1000, H: 36}
		shells := make([]Rect, n)
		cursor := float32(0)
		if rtl {
			cursor = 1000
			for i := range n {
				cursor -= widths[i]
				shells[i] = Rect{X: listBox.X + cursor, Y: 0, W: widths[i], H: 36}
				cursor -= 4
			}
		} else {
			for i := range n {
				shells[i] = Rect{X: listBox.X + cursor, Y: 0, W: widths[i], H: 36}
				cursor += widths[i] + 4
			}
		}

		homeStart := shells[from].X - listBox.X
		pressPtrX := homeStart + grabDelta
		var d DragState
		BeginDragPress(&d, items, from, pressPtrX, 0, shells[from].X, shells[from].W, listBox.X)
		if BeginDragTrack(&d, items, from, listBox, 12, true) {
			for i, sb := range shells {
				if !d.UpdateSlotBounds(i, sb, listBox) {
					t.Fatalf("UpdateSlotBounds(%d) unexpectedly failed", i)
				}
			}
			d.MarkLifted()
		}
		d.UpdatePosition(ptrX, from, rtl)

		activeIdx, targetIdx, offsetX, slots := d.ActiveDragPose(from)
		if activeIdx != from || targetIdx < 0 || targetIdx >= n || !kernelbase.IsFinite32(offsetX) {
			t.Fatalf("invalid ActiveDragPose: active=%d target=%d offset=%v", activeIdx, targetIdx, offsetX)
		}

		// Independent visual-X oracle computed directly from shell geometry and
		// pressPtrX/ptrX without reading d.dragVisualX or d.grabOffsetX.
		wantGrab := shells[from].W * 0.5
		if kernelbase.IsFinite32(pressPtrX) {
			rawGrab := pressPtrX - homeStart
			if kernelbase.IsFinite32(rawGrab) {
				wantGrab = max(float32(0), min(rawGrab, shells[from].W))
			}
		}
		leftShell, rightShell := shells[0], shells[n-1]
		if rtl {
			leftShell, rightShell = rightShell, leftShell
		}
		lo := (leftShell.X - listBox.X) - 6
		hi := (rightShell.X - listBox.X) + rightShell.W - shells[from].W + 6
		if hi < lo {
			hi = lo
		}
		var wantRawX float32
		switch {
		case math.IsNaN(float64(ptrX)):
			wantRawX = homeStart
		case math.IsInf(float64(ptrX), -1):
			wantRawX = lo
		case math.IsInf(float64(ptrX), 1):
			wantRawX = hi
		default:
			wantRawX = ptrX - min(wantGrab, shells[from].W)
			if !kernelbase.IsFinite32(wantRawX) {
				wantRawX = homeStart
			}
		}
		wantVisX := max(lo, min(wantRawX, hi))
		if kernelbase.Abs32((homeStart+offsetX)-wantVisX) > 1e-3 {
			t.Fatalf("drag visual X = %v, independent oracle = %v (pressPtrX=%v ptrX=%v rtl=%v)", homeStart+offsetX, wantVisX, pressPtrX, ptrX, rtl)
		}

		// Independent brute-force nearest-slot oracle against wantVisX.
		bruteLanding := func(to int) float32 {
			sx := shells[to].X - listBox.X
			if (!rtl && to > from) || (rtl && to < from) {
				return sx + shells[to].W - shells[from].W
			}
			return sx
		}
		bestIdx := from
		bestDist := math.Abs(float64(wantVisX) - float64(bruteLanding(from)))
		for cand := range n {
			dist := math.Abs(float64(wantVisX) - float64(bruteLanding(cand)))
			if dist < bestDist {
				bestIdx, bestDist = cand, dist
			}
		}
		if targetIdx != bestIdx {
			t.Fatalf("nearest slot = %d, brute oracle = %d (wantVisX=%v rtl=%v)", targetIdx, bestIdx, wantVisX, rtl)
		}

		// Independent NeighborShiftX oracle: only strictly crossed slots shift, RTL negates LTR.
		step := slots[from].W + 4
		for i := range n {
			sLTR := NeighborShiftX(i, from, targetIdx, step, false)
			sRTL := NeighborShiftX(i, from, targetIdx, step, true)
			if sLTR != -sRTL {
				t.Fatalf("RTL shift %v != -LTR %v", sRTL, sLTR)
			}
			crossed := (targetIdx > from && i > from && i <= targetIdx) || (targetIdx < from && i >= targetIdx && i < from)
			if crossed && kernelbase.Abs32(sLTR) != step {
				t.Fatalf("crossed index %d shift=%v, want ±%v", i, sLTR, step)
			}
			if !crossed && sLTR != 0 {
				t.Fatalf("uncrossed index %d shifted by %v", i, sLTR)
			}
		}

		// DeckDividerPair oracle: never returns dragged tab or out-of-range index.
		for k := 0; k+1 < n; k++ {
			if l, r, ok := DeckDividerPair(k, n, from, targetIdx); ok {
				if l < 0 || l >= n || r < 0 || r >= n || l == from || r == from || l == r {
					t.Fatalf("invalid DeckDividerPair(%d) = (%d,%d) for drag %d->%d", k, l, r, from, targetIdx)
				}
			}
		}

		well := DragWellGeometry(listBox, slots, activeIdx, targetIdx, rtl, isDeck)
		if !well.Show || !kernelbase.IsFiniteRect(well.Well) || !kernelbase.IsFiniteRect(well.Bar) {
			t.Fatalf("invalid DragWellGeometry: %+v", well)
		}

		// AutoScroll safety oracle.
		nextScroll, _, _ := d.StepAutoScroll(ptrX, true, vpW, scrollX, maxX, rtl, time.Unix(100, 0), 12*time.Millisecond)
		if !kernelbase.IsFinite32(nextScroll) {
			t.Fatalf("non-finite auto-scroll: %v", nextScroll)
		}

		// Commit validation rejects mutated slice.
		if commitID, ok := d.FinishRelease(from, true, true, false, ptrX, rtl, reduced); ok {
			mut := append(testTabList(nil), items...)
			mut[from].Disabled = true
			if _, valid := ValidateCommitDrag(&d, mut, commitID, false, true); valid {
				t.Fatal("ValidateCommitDrag accepted disabled tab")
			}
		}
	})
}

func baselineMatchesSearch(lowerQuery, label, subtitle string) bool {
	if lowerQuery == "" {
		return true
	}
	return strings.Contains(strings.ToLower(label), lowerQuery) ||
		strings.Contains(strings.ToLower(subtitle), lowerQuery)
}

func FuzzSearchUnicodeMatching(f *testing.F) {
	f.Add("OPENAPI", "API Spec", "docs/openapi.yaml", "Closed Spec", "archive/openapi", "r1", "raw:r1", false, true)
	f.Add("spec", "ſpec", "sub", "Spec", "", "x", "dup:1:x", false, true)
	f.Add("  σύν  ", "Σύνοψη", "sub", "ςύνοψη", "", "", "tab-recent-1-x", false, true)
	f.Add("kelvin", "Kelvin", "İstanbul", "kelvin", "", "k", "k", false, true)
	f.Add("aaaaab", "aaaaaaaaaaab", "", "aaaa", "aaaaab", "a", "b", false, true)
	f.Add("", "Tab", "Sub", "Recent", "", "", "", true, false)
	f.Add("   \t\n ", "İSTANBUL", "i", "", "", "id", "dup:0:id", false, true)
	f.Add("foo bar", "foo", "bar", "foo bar", "", "x", "x", false, true)

	f.Fuzz(func(t *testing.T, query, l1, s1, l2, s2, rid1, rid2 string, disabled1, recentExp bool) {
		items := testTabList{
			{ID: "t1", Label: l1, Subtitle: s1, Disabled: disabled1, Closable: true},
			{ID: "t2", Label: s2, Subtitle: l1, Disabled: false, Closable: false},
			{ID: "", Label: l1, Subtitle: s1},
		}
		recent := testRecentList{
			{ID: rid1, Label: l2, Subtitle: s2},
			{ID: rid1, Label: l1, Subtitle: s1},
			{ID: rid2, Label: s2, Subtitle: l2},
			{ID: "", Label: l2, Subtitle: s1},
		}

		s := NewSearchState()
		s.OpenPopover()
		if !recentExp {
			s.ToggleRecentExpanded()
		}
		s.Query = query

		gotOpen, _ := FilterOpenTabs(&s, items)
		gotRecent, _ := FilterRecentEntries(&s, recent)
		gotKind, gotID := ResolveSearchSubmit(&s, items, recent, false, true)

		// Unique keys oracle for arbitrary/colliding/empty recent IDs (small <=8 and large >8 paths).
		for _, list := range []testRecentList{recent, append(append(append(testRecentList(nil), recent...), recent...), recent...)} {
			rIdx, _ := FilterRecentEntries(&s, list)
			s.PrepareRecentKeys(len(rIdx))
			keys := make(map[string]bool, len(rIdx))
			for pos := range rIdx {
				k := RecentRowKey(&s, list, rIdx, pos)
				if k == "" || keys[k] {
					t.Fatalf("empty or colliding recent row key %q in len=%d", k, len(rIdx))
				}
				keys[k] = true
			}
			s.FinishRecentKeys()
		}

		// Independent differential oracle against stdlib strings.ToLower + strings.Contains
		// on valid UTF-8 inputs.
		if utf8.ValidString(query) && utf8.ValidString(l1) && utf8.ValidString(s1) && utf8.ValidString(l2) && utf8.ValidString(s2) {
			normQ := strings.ToLower(strings.TrimSpace(query))
			var wantOpen []int
			for i, it := range items {
				if baselineMatchesSearch(normQ, it.Label, it.Subtitle) {
					wantOpen = append(wantOpen, i)
				}
			}
			if len(gotOpen) != len(wantOpen) {
				t.Fatalf("FilterOpenTabs mismatch for query %q: got=%v want=%v", query, gotOpen, wantOpen)
			}
			for i := range wantOpen {
				if gotOpen[i] != wantOpen[i] {
					t.Fatalf("FilterOpenTabs[%d] = %d, want %d", i, gotOpen[i], wantOpen[i])
				}
			}

			var wantRecent []int
			for i, e := range recent {
				if baselineMatchesSearch(normQ, e.Label, e.Subtitle) {
					wantRecent = append(wantRecent, i)
				}
			}
			if len(gotRecent) != len(wantRecent) {
				t.Fatalf("FilterRecentEntries mismatch: got=%v want=%v", gotRecent, wantRecent)
			}
			for i := range wantRecent {
				if gotRecent[i] != wantRecent[i] {
					t.Fatalf("FilterRecentEntries[%d] = %d, want %d", i, gotRecent[i], wantRecent[i])
				}
			}

			wantKind, wantID := SearchSubmitNone, ""
			for _, idx := range wantOpen {
				if !items[idx].Disabled && items[idx].ID != "" {
					wantKind, wantID = SearchSubmitOpen, items[idx].ID
					break
				}
			}
			if wantKind == SearchSubmitNone && recentExp && len(wantRecent) > 0 {
				wantKind, wantID = SearchSubmitRecent, recent[wantRecent[0]].ID
			}
			if gotKind != wantKind || gotID != wantID {
				t.Fatalf("ResolveSearchSubmit = (%v,%q), want (%v,%q)", gotKind, gotID, wantKind, wantID)
			}
		}

		// Closing clears query and blocks deferred select/close/restore.
		s.ClosePopover()
		if s.Open || s.Query != "" || CanSelectSearchOpen(&s, items, "t2", false) || CanRestoreSearchRecent(&s, recent, rid1, false, true) {
			t.Fatal("ClosePopover failed to lock out search actions")
		}
	})
}

func FuzzSelectionAndFocusRecovery(f *testing.F) {
	f.Add(uint8(5), uint8(2), uint8(0b00101), uint8(0b11010), "tab-2", int8(1), false, false, true, false)
	f.Add(uint8(0), uint8(0), uint8(0), uint8(0), "", int8(-1), true, true, false, true)
	f.Add(uint8(4), uint8(3), uint8(0b11111), uint8(0), "missing", int8(1), false, false, true, true)

	f.Fuzz(func(t *testing.T, nRaw, prevRaw, disMask, closeMask uint8, reqID string, deltaRaw int8, stripDisabled, windowHidden, hasAdd, rtl bool) {
		n := int(nRaw % 9)
		items := make(testTabList, n)
		for i := range n {
			id := fmt.Sprintf("tab-%d", i)
			if i == n-1 && (disMask&0x80) != 0 {
				id = "" // exercise empty-ID resilience
			}
			items[i] = TabMeta{
				ID:       id,
				Label:    id,
				Disabled: (disMask & (1 << uint(i%7))) != 0,
				Closable: (closeMask & (1 << uint(i%7))) != 0,
			}
		}
		st := StripState{Index: int(prevRaw) % 10, ShownID: "tab-0"}
		idx, sel, _ := ResolveInitialSelection(&st, items, reqID)

		// Independent selection oracle.
		wantSel := -1
		if reqID != "" {
			for i, it := range items {
				if it.ID == reqID && !it.Disabled {
					wantSel = i
					break
				}
			}
		}
		if wantSel < 0 && n > 0 {
			from := max(0, min(st.Index, n-1))
			for i := from; i < n; i++ {
				if !items[i].Disabled {
					wantSel = i
					break
				}
			}
			if wantSel < 0 {
				for i := from - 1; i >= 0; i-- {
					if !items[i].Disabled {
						wantSel = i
						break
					}
				}
			}
		}
		wantIdx := wantSel
		if wantIdx < 0 {
			wantIdx = 0
		}
		if sel != wantSel || idx != wantIdx {
			t.Fatalf("ResolveInitialSelection = (%d,%d), want (%d,%d)", idx, sel, wantIdx, wantSel)
		}
		if sel >= 0 && items[sel].Disabled {
			t.Fatalf("selected disabled tab %d", sel)
		}

		delta := int(deltaRaw)
		if to, ok := ResolveKeyboardReorder(items, reqID, delta, stripDisabled, true); ok {
			if stripDisabled || to < 0 || to >= n || reqID == "" {
				t.Fatalf("invalid ResolveKeyboardReorder = (%d,%v)", to, ok)
			}
			from := IndexByID(items, reqID)
			if from < 0 || items[from].Disabled || to != from+delta || to == from {
				t.Fatalf("ResolveKeyboardReorder broke invariant: from=%d delta=%d to=%d", from, delta, to)
			}
		}

		res := ReconcileRevealAndFocus(&st, items, ReconcileInput{
			Selected:      sel,
			SelectedID:    reqID,
			PreviousIndex: st.Index,
			Viewport:      Rect{X: 0, Y: 0, W: 200, H: 36},
			TargetBounds:  Rect{X: 250, Y: 0, W: 80, H: 36},
			StripDisabled: stripDisabled,
			WindowHidden:  windowHidden,
			HasAdd:        hasAdd,
			HadListFocus:  true,
			RTL:           rtl,
		})
		if !kernelbase.IsFinite32(res.ScrollDelta) {
			t.Fatalf("non-finite ScrollDelta: %v", res.ScrollDelta)
		}
		if (stripDisabled || windowHidden) && res.FocusTarget != focusNone {
			t.Fatalf("focus recovered while disabled=%v hidden=%v: %v", stripDisabled, windowHidden, res.FocusTarget)
		}
		if res.FocusTarget == FocusAddButton && (sel >= 0 || !hasAdd) {
			t.Fatalf("invalid FocusAddButton with sel=%d hasAdd=%v", sel, hasAdd)
		}
	})
}
