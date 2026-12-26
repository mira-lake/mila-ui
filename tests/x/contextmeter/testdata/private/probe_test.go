package contextmeter

import (
	"fmt"
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func referenceCompactionTargetAmount(key metercore.ItemKey, itemValue float64, targets []metercore.CompactionTarget) float64 {
	if key.Kind != metercore.ItemCategory || key.ID == "" || !metercore.FinitePositive(itemValue) {
		return 0
	}
	var amount float64
	for _, t := range targets {
		if t.CategoryID == key.ID && metercore.IsFinite(t.Amount) && t.Amount > 0 && t.Amount <= itemValue {
			amount = max(amount, t.Amount)
		}
	}
	return amount
}

func referenceProjectCompactionAffected(window metercore.Amount, items []metercore.TrackItem, targets []metercore.CompactionTarget, out *[metercore.WindowCells]bool) {
	*out = [metercore.WindowCells]bool{}
	if !metercore.AmountValid(window) || window.Amount <= 0 || len(targets) == 0 {
		return
	}
	winAmt := window.Amount
	start := 0.0
	for _, item := range items {
		if item.Key.Kind != metercore.ItemCategory {
			continue
		}
		val := item.Value
		if !metercore.IsFinite(val) || val < 0 {
			val = 0
		}
		if amount := referenceCompactionTargetAmount(item.Key, val, targets); amount > 0 {
			for i := range out {
				at := (float64(i) + 0.5) / metercore.WindowCells * winAmt
				if at >= start && at < start+amount {
					out[i] = true
				}
			}
		}
		start += val
	}
}

func TestCompactionTargetIndexLinearScalingAndParity(t *testing.T) {
	// 1. Exact parity with metercore.CompactionTargetAmount & ProjectCompactionAffected
	// including duplicates, out-of-bounds, non-finite values, and duplicate IDs.
	items := []metercore.TrackItem{
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "a"}, Value: 30},
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "b"}, Value: 40},
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "dup", Fallback: 1}, Value: 10},
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "dup", Fallback: 2}, Value: 25},
		{Key: metercore.ItemKey{Kind: metercore.ItemReserve}, Value: 15},
	}
	targets := []ContextCompactionTarget{
		{CategoryID: "a", Amount: 5},
		{CategoryID: "a", Amount: 20},
		{CategoryID: "a", Amount: 999}, // out of bounds -> must be ignored
		{CategoryID: "a", Amount: math.NaN()},
		{CategoryID: "b", Amount: math.Inf(1)},
		{CategoryID: "b", Amount: -4},
		{CategoryID: "b", Amount: 12},
		{CategoryID: "dup", Amount: 8},
		{CategoryID: "dup", Amount: 18}, // valid for ordinal 1 (25), out-of-bounds for ordinal 0 (10)
		{CategoryID: "missing", Amount: 10},
	}
	coreTargets := make([]metercore.CompactionTarget, len(targets))
	for i, target := range targets {
		coreTargets[i] = metercore.CompactionTarget(target)
	}
	ix := buildCompactionTargetIndex(items, targets)
	for _, it := range items {
		got := ix.amountFor(it)
		want := referenceCompactionTargetAmount(it.Key, it.Value, coreTargets)
		if got != want {
			t.Fatalf("item %+v: amountFor=%v, want %v", it.Key, got, want)
		}
	}
	var gotAff, wantAff [metercore.WindowCells]bool
	win := metercore.Amount{Known: true, Amount: 120}
	projectCompactionAffectedLinear(win, items, ix, &gotAff)
	referenceProjectCompactionAffected(win, items, coreTargets, &wantAff)
	if gotAff != wantAff {
		t.Fatalf("projectCompactionAffectedLinear mismatch with metercore")
	}

	// 2. Large-scale 1k / 2k / 4k categories & targets must complete linearly with zero per-lookup allocs.
	for _, n := range []int{1000, 2000, 4000} {
		bigItems := make([]metercore.TrackItem, n)
		bigTargets := make([]ContextCompactionTarget, n)
		for i := range n {
			id := fmt.Sprintf("c%d", i)
			bigItems[i] = metercore.TrackItem{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: id}, Value: 10}
			bigTargets[i] = ContextCompactionTarget{CategoryID: id, Amount: 5}
		}
		bigIx := buildCompactionTargetIndex(bigItems, bigTargets)
		var aff [metercore.WindowCells]bool
		projectCompactionAffectedLinear(metercore.Amount{Known: true, Amount: float64(n * 10)}, bigItems, bigIx, &aff)
		allocs := testing.AllocsPerRun(100, func() {
			_ = bigIx.amountFor(bigItems[n/2])
		})
		if allocs != 0 {
			t.Fatalf("N=%d: amountFor allocated %.1f times per call, want 0", n, allocs)
		}
	}
}
