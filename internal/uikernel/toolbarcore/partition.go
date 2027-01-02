package toolbarcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ItemFit records one item's resolved inline width, visibility, and whether a
// pinned label compacted to icon-only.
type ItemFit struct {
	Width   float32
	Kept    bool
	Compact bool
}

// ItemFitInput supplies the measured width and collapse eligibility for one
// item before Partition runs.
type ItemFitInput struct {
	Width      float32
	Pinned     bool
	CanCompact bool
}

// GroupSpan locates one group's items within a Layout's flat item slice and
// tracks how many folded into overflow.
type GroupSpan struct {
	Start  int
	Count  int
	Folded int
}

// Kept returns the number of items in the group that remain inline.
func (g GroupSpan) Kept() int {
	return g.Count - g.Folded
}

// Layout stores the per-frame width-fitting and priority-collapse partition
// across toolbar groups, reusing bounded scratch storage for zero steady-state
// allocations.
type Layout struct {
	groups      []GroupSpan
	items       []ItemFit
	inputs      []ItemFitInput
	foldedTotal int
	maxWidth    float32
	minPosWidth float32
}

// reset clears the layout and releases oversized scratch slices back to the GC.
func (l *Layout) reset() {
	if cap(l.items) > maxRetainedItems {
		l.items = nil
		l.inputs = nil
	} else {
		l.items = l.items[:0]
		l.inputs = l.inputs[:0]
	}
	if cap(l.groups) > maxRetainedGroups {
		l.groups = nil
	} else {
		l.groups = l.groups[:0]
	}
	l.foldedTotal = 0
	l.maxWidth = 0
	l.minPosWidth = 0
}

// Begin prepares the layout for a new build pass with groupCount groups and
// itemCount total items, shrinking retained buffers after oversized bursts.
func (l *Layout) Begin(groupCount, itemCount int) {
	if groupCount < 0 {
		groupCount = 0
	}
	if itemCount < 0 {
		itemCount = 0
	}
	if cap(l.items) > maxRetainedItems && itemCount < cap(l.items)/4 {
		l.items = nil
		l.inputs = nil
	}
	if cap(l.groups) > maxRetainedGroups && groupCount < cap(l.groups)/4 {
		l.groups = nil
	}
	if cap(l.groups) < groupCount {
		l.groups = make([]GroupSpan, 0, groupCount)
	} else {
		l.groups = l.groups[:0]
	}
	if cap(l.items) < itemCount {
		l.items = make([]ItemFit, 0, itemCount)
		l.inputs = make([]ItemFitInput, 0, itemCount)
	} else {
		l.items = l.items[:0]
		l.inputs = l.inputs[:0]
	}
	l.foldedTotal = 0
	l.maxWidth = 0
	l.minPosWidth = 0
}

// BeginGroup registers the next source group starting at the current flat item
// offset. Only items actually added belong to the span.
func (l *Layout) BeginGroup() {
	l.groups = append(l.groups, GroupSpan{Start: len(l.items)})
}

// AddItem appends one item's measured width and priority metadata in source order.
func (l *Layout) AddItem(in ItemFitInput) {
	if n := len(l.groups); n != 0 {
		l.groups[n-1].Count++
	}
	in.Width = kernelbase.ClampNonNeg32(in.Width)
	if in.Width > l.maxWidth {
		l.maxWidth = in.Width
	}
	if in.Width > 0 && (l.minPosWidth == 0 || in.Width < l.minPosWidth) {
		l.minPosWidth = in.Width
	}
	l.items = append(l.items, ItemFit{Width: in.Width, Kept: true})
	l.inputs = append(l.inputs, in)
}

// GroupCount returns the number of registered source groups.
func (l *Layout) GroupCount() int {
	return len(l.groups)
}

// HasOverflow reports whether at least one item folded into the overflow menu.
func (l *Layout) HasOverflow() bool {
	return l.foldedTotal > 0
}

// Group returns the span metadata for group index gi.
func (l *Layout) Group(gi int) GroupSpan {
	return l.groups[gi]
}

// Item returns the resolved fit decision for flat item index flatIdx.
func (l *Layout) Item(flatIdx int) ItemFit {
	return l.items[flatIdx]
}

// widthBucket maps any positive finite float32 into one of 32 binary exponent
// buckets (8 exponent bits per bucket). Within a bucket values differ by at
// most 2^8, leaving 21 guard bits in float64 so folding or compacting extreme
// widths alongside small widths stays O(1) without catastrophic cancellation.
func widthBucket(w float32) int {
	return int((math.Float32bits(w)>>23)&0xff) >> 3
}

func float64Bucket(v float64) int {
	if v <= 0 {
		return 0
	}
	exp := int((math.Float64bits(v)>>52)&0x7ff) - 1023 + 127
	if exp <= 0 {
		return 0
	}
	if exp >= 255 {
		return 31
	}
	return exp >> 3
}

type widthAccumulator struct {
	total    float64
	buckets  [32]float64
	bucketed bool
}

func (a *widthAccumulator) add(w float32) {
	if a.bucketed {
		if w > 0 {
			a.buckets[widthBucket(w)] += float64(w)
		}
		return
	}
	a.total += float64(w)
}

func (a *widthAccumulator) activateBuckets(l *Layout) {
	a.bucketed = true
	clear(a.buckets[:])
	for gi := range l.groups {
		g := l.groups[gi]
		for i := g.Start; i < g.Start+g.Count; i++ {
			if l.items[i].Kept && l.items[i].Width > 0 {
				a.buckets[widthBucket(l.items[i].Width)] += float64(l.items[i].Width)
			}
		}
	}
}

func (a *widthAccumulator) sub(w float32) {
	if a.bucketed {
		if w > 0 {
			b := widthBucket(w)
			a.buckets[b] -= float64(w)
			if a.buckets[b] < 0 {
				a.buckets[b] = 0
			}
		}
		return
	}
	a.total -= float64(w)
	if a.total < 0 {
		a.total = 0
	}
}

func (a *widthAccumulator) replace(prevW, nextW float32) {
	if a.bucketed {
		if prevW > 0 {
			b := widthBucket(prevW)
			a.buckets[b] -= float64(prevW)
			if a.buckets[b] < 0 {
				a.buckets[b] = 0
			}
		}
		if nextW > 0 {
			a.buckets[widthBucket(nextW)] += float64(nextW)
		}
		return
	}
	a.total += float64(nextW) - float64(prevW)
	if a.total < 0 {
		a.total = 0
	}
}

func (a *widthAccumulator) clear() {
	a.total = 0
	if a.bucketed {
		clear(a.buckets[:])
	}
}

// Partition decides which items stay inline, which pinned labels compact to
// icon-only, and which items fold into overflow under budget and moreW.
// Items fold from the trailing end: unpinned items fold first, then pinned
// labels compact lazily via compactWidth, and finally compact pinned items fold
// if the toolbar still cannot fit alongside the overflow trigger.
func (l *Layout) Partition(budget, moreW float32, compactWidth func(groupIdx, itemIdx int) float32) {
	l.foldedTotal = 0
	totalItems := len(l.items)
	if totalItems == 0 {
		for gi := range l.groups {
			l.groups[gi].Count = 0
			l.groups[gi].Folded = 0
		}
		return
	}

	budget64 := float64(kernelbase.ClampNonNeg32(budget))
	moreW32 := kernelbase.ClampNonNeg32(moreW)
	moreW64 := float64(moreW32)

	maxW := max(l.maxWidth, moreW32)
	minPosW := l.minPosWidth
	if moreW32 > 0 && (minPosW == 0 || moreW32 < minPosW) {
		minPosW = moreW32
	}
	needsBuckets := func(maxV, minV float32, count int) bool {
		if float64(maxV)*float64(count) >= exactRecomputeThreshold {
			return true
		}
		// Keep float64 fast-path accumulation exact above float32's 24-bit significand
		// (1e7 * 2^24 < 2^48 << 2^53); bucketed mode stays exact up to ~2^22 items/bucket.
		return minV > 0 && float64(max(maxV, groupGap))*float64(count) >= float64(minV)*1e7
	}

	// Reset decisions so repeated calls on the same input are idempotent.
	keptItems := 0
	keptGroups := 0
	acc := widthAccumulator{bucketed: needsBuckets(maxW, minPosW, totalItems+1)}

	for gi := range l.groups {
		g := &l.groups[gi]
		g.Folded = 0
		if g.Count > 0 {
			keptGroups++
			keptItems += g.Count
			for i := g.Start; i < g.Start+g.Count; i++ {
				w := kernelbase.ClampNonNeg32(l.inputs[i].Width)
				l.items[i] = ItemFit{Width: w, Kept: true}
				acc.add(w)
			}
		}
	}
	if keptItems == 0 {
		return
	}

	moreBucket := widthBucket(moreW32)

	// Each adjacent pair takes an item gap. Crossing a nonempty group
	// boundary adds a divider and one extra gap, regardless of which groups
	// survived. Keep totals so folding each item costs constant time.
	fits := func(includeMore bool) bool {
		gaps := float64(max(0, keptItems-1))*float64(ItemGap) + float64(max(0, keptGroups-1))*float64(groupGap-ItemGap)
		if includeMore && keptItems > 0 {
			gaps += float64(ItemGap)
		}
		if !acc.bucketed {
			total := acc.total + gaps
			if includeMore {
				total += moreW64
			}
			return total <= budget64
		}
		// Compare from large to small so a very wide item, overflow trigger, or
		// gap total cannot swallow a smaller width at the budget boundary.
		remaining := budget64
		gapsBucket := -1
		if gaps > 0 {
			gapsBucket = float64Bucket(gaps)
		}
		addMore := includeMore && moreW32 > 0
		for i := len(acc.buckets) - 1; i >= 0; i-- {
			if b := acc.buckets[i]; b > 0 {
				remaining -= b
				if remaining < 0 {
					return false
				}
			}
			if addMore && i == moreBucket {
				remaining -= moreW64
				if remaining < 0 {
					return false
				}
			}
			if i == gapsBucket {
				remaining -= gaps
				if remaining < 0 {
					return false
				}
			}
		}
		return true
	}
	if fits(false) {
		return
	}

	drop := func(gi, flatIdx int) {
		prevW := l.items[flatIdx].Width
		l.groups[gi].Folded++
		l.foldedTotal++
		if l.groups[gi].Folded == l.groups[gi].Count {
			keptGroups--
		}
		l.items[flatIdx].Kept = false
		keptItems--
		if keptItems == 0 {
			acc.clear()
			return
		}
		acc.sub(prevW)
	}

	// Phase 1: Fold unpinned actions before compacting pinned labels.
	for gi := len(l.groups) - 1; gi >= 0; gi-- {
		g := l.groups[gi]
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			if l.inputs[flatIdx].Pinned {
				continue
			}
			drop(gi, flatIdx)
			if fits(true) {
				return
			}
		}
	}

	// Phase 2: Compact kept pinned labels lazily from the trailing end.
	for gi := len(l.groups) - 1; gi >= 0; gi-- {
		g := l.groups[gi]
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			if !l.items[flatIdx].Kept || !l.inputs[flatIdx].CanCompact {
				continue
			}
			prevW := l.items[flatIdx].Width
			nextW := prevW
			if compactWidth != nil {
				nextW = kernelbase.ClampNonNeg32(compactWidth(gi, ii))
			}
			l.items[flatIdx].Width = nextW
			l.items[flatIdx].Compact = true
			if nextW > maxW {
				maxW = nextW
			}
			if nextW > 0 && (minPosW == 0 || nextW < minPosW) {
				minPosW = nextW
			}
			if !acc.bucketed && needsBuckets(maxW, minPosW, keptItems+1) {
				acc.activateBuckets(l)
			} else {
				acc.replace(prevW, nextW)
			}
			// The trigger and its gap take space only after the first fold.
			if fits(l.foldedTotal > 0) {
				return
			}
		}
	}

	// Phase 3: Even compact pinned actions may have to fold to leave room for More.
	for gi := len(l.groups) - 1; gi >= 0; gi-- {
		g := l.groups[gi]
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			if !l.items[flatIdx].Kept {
				continue
			}
			drop(gi, flatIdx)
			if fits(true) {
				return
			}
		}
	}
}

// GroupSeparatorTracker prunes empty groups and emits a separator only between
// adjacent non-empty groups (never leading, trailing, or consecutive).
type GroupSeparatorTracker struct {
	shown int
}

// Next advances the tracker for one group. When nonEmpty is true, show is true,
// separator is true iff an earlier non-empty group was shown, and index is the
// 0-based visible group ordinal.
func (t *GroupSeparatorTracker) Next(nonEmpty bool) (show, separator bool, index int) {
	if !nonEmpty {
		return false, false, 0
	}
	index = t.shown
	t.shown++
	return true, index > 0, index
}
