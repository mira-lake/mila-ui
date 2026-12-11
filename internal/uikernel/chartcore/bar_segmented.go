package chartcore

import "math"

const (
	// SegmentedGapDIP is the target pixel gap between adjacent segmented blocks.
	SegmentedGapDIP float32 = 2
	// SegmentedMinBlockDIP is the minimum visible thickness for tiny nonzero segments.
	SegmentedMinBlockDIP float32 = 3
	// SegmentedZeroSlotDIP is the baseline capsule thickness for complete all-zero categories.
	SegmentedZeroSlotDIP float32 = 3
)

// SegmentedCacheKey identifies a cached segmented bar layout across frames.
type SegmentedCacheKey struct {
	Owner      any
	Revision   uint64
	Visibility uint64
	Mode       BarMode
	Horiz      bool
	Extent     float32
	DomLo      float64
	DomHi      float64
}

// SegmentedPart represents one visible positive or negative segment entering
// pixel-calibrated length distribution.
type SegmentedPart struct {
	SeriesIdx int
	VisLo     float64
	VisHi     float64
	Weight    float64
}

// SegmentedCategorySpans stores pixel-calibrated normalized spans for one stacked category.
type SegmentedCategorySpans struct {
	Spans    []Span
	Visible  []bool
	ZeroSlot bool
	ZeroSpan Span
}

// SegmentedScratch holds reusable temporary buffers for segmented category computation.
type SegmentedScratch struct {
	pos     []SegmentedPart
	neg     []SegmentedPart
	lengths []float32
	weights []float64
	locked  []bool
}

// BarSegmentedLayout caches pixel-calibrated segmented spans and tracks extent
// changes that require snapping layout transitions on the following frame.
type BarSegmentedLayout struct {
	Valid    bool
	Horiz    bool
	Extent   float32
	SnapNext bool

	CacheValid bool
	CacheKey   SegmentedCacheKey
	Cached     []SegmentedCategorySpans
	scratch    SegmentedScratch
}

// Observe records the measured value-axis extent in DIPs and reports whether
// layout must rebuild because orientation or extent changed beyond 0.5 DIP.
func (l *BarSegmentedLayout) Observe(extent float32, horiz bool) bool {
	if extent <= 0 || math.IsNaN(float64(extent)) || math.IsInf(float64(extent), 0) {
		return false
	}
	if l.Valid && l.Horiz == horiz && math.Abs(float64(extent-l.Extent)) <= 0.5 {
		return false
	}
	l.Valid = true
	l.Horiz = horiz
	l.Extent = extent
	l.SnapNext = true
	return true
}

// Current returns the last observed valid extent matching horiz, or 0 before layout.
func (l *BarSegmentedLayout) Current(horiz bool) float32 {
	if l.Valid && l.Horiz == horiz && l.Extent > 0 {
		return l.Extent
	}
	return 0
}

// ConsumeSnap reads and clears the pending transition snap flag.
func (l *BarSegmentedLayout) ConsumeSnap() bool {
	snap := l.SnapNext
	l.SnapNext = false
	return snap
}

// ClearCache discards cached segmented category spans while retaining observed extent.
func (l *BarSegmentedLayout) ClearCache() {
	if !l.CacheValid && l.Cached == nil && l.CacheKey.Owner == nil {
		return
	}
	l.CacheValid = false
	l.CacheKey = SegmentedCacheKey{}
	l.Cached = nil
}

// Categories computes or reuses pixel-calibrated segmented spans for every category in state.
func (l *BarSegmentedLayout) Categories(
	owner any,
	state *BarState,
	g *AreaGeometry,
	mode BarMode,
	horiz bool,
	value Linear,
) []SegmentedCategorySpans {
	extent := l.Current(horiz)
	key := SegmentedCacheKey{
		Owner:      owner,
		Revision:   state.Revision,
		Visibility: state.Trend.Visibility(),
		Mode:       mode,
		Horiz:      horiz,
		Extent:     extent,
		DomLo:      value.Lo,
		DomHi:      value.Hi,
	}
	if l.CacheValid && l.CacheKey == key {
		return l.Cached
	}
	points := state.Trend.Points()
	series := state.Trend.Series()
	out := make([]SegmentedCategorySpans, len(points))
	for i := range points {
		out[i] = computeSegmentedCategoryWithScratch(&l.scratch, g, series, state.Trend.SeriesHidden, i, mode, value, extent)
	}
	l.CacheValid = true
	l.CacheKey = key
	l.Cached = out
	return out
}

// computeSegmentedCategory computes pixel-calibrated normalized spans along the
// value axis for one complete stacked or normalized category. Segments are checked
// against [value.Lo, value.Hi] before distributing gaps and minimum block thicknesses
// so clipped segments never steal space, while preserving tiny nonzero segments whose
// cumulative float64 bounds collapse onto an adjacent huge segment inside the domain.
func computeSegmentedCategory(
	g *AreaGeometry,
	series []TrendSeries,
	isHidden func(string) bool,
	catIdx int,
	mode BarMode,
	value Linear,
	extentPx float32,
) SegmentedCategorySpans {
	var scratch SegmentedScratch
	return computeSegmentedCategoryWithScratch(&scratch, g, series, isHidden, catIdx, mode, value, extentPx)
}

func computeSegmentedCategoryWithScratch(
	scratch *SegmentedScratch,
	g *AreaGeometry,
	series []TrendSeries,
	isHidden func(string) bool,
	catIdx int,
	mode BarMode,
	value Linear,
	extentPx float32,
) SegmentedCategorySpans {
	n := len(series)
	out := SegmentedCategorySpans{
		Spans:   make([]Span, n),
		Visible: make([]bool, n),
	}
	if g == nil || catIdx < 0 || catIdx >= len(g.Complete) || !g.Complete[catIdx] {
		return out
	}
	domLo, domHi := value.Lo, value.Hi
	if !IsFinite(domLo) || !IsFinite(domHi) || domHi <= domLo {
		return out
	}

	allZero := true
	pos := scratch.pos[:0]
	neg := scratch.neg[:0]
	for k, s := range series {
		if isHidden != nil && isHidden(s.ID) {
			continue
		}
		if catIdx >= len(s.Values) {
			continue
		}
		v := s.Values[catIdx]
		if math.IsNaN(v) || v == 0 {
			continue
		}
		allZero = false
		if k >= len(g.Low) || k >= len(g.High) || catIdx >= len(g.Low[k]) || catIdx >= len(g.High[k]) {
			continue
		}
		a, b := g.Low[k][catIdx], g.High[k][catIdx]
		if !IsFinite(a) || !IsFinite(b) {
			continue
		}
		loVal, hiVal := min(a, b), max(a, b)
		if mode != BarNormalized {
			// A segment strictly outside or tangent outside the explicit domain
			// is clipped away. Retain segments whose cumulative float64 bounds
			// collapsed onto a finite interior point (e.g. [1e307, 1]).
			if hiVal <= domLo || loVal >= domHi {
				continue
			}
		}
		visLo, visHi := max(loVal, domLo), min(hiVal, domHi)
		var weight float64
		if visLo == loVal && visHi == hiVal {
			// Unclipped segment: use exact raw magnitude so [1e307, 1] retains
			// its true positive weight regardless of series order.
			weight = math.Abs(v)
		} else {
			weight = visHi - visLo
			if weight <= 0 {
				continue
			}
		}
		part := SegmentedPart{
			SeriesIdx: k,
			VisLo:     visLo,
			VisHi:     visHi,
			Weight:    weight,
		}
		if v > 0 {
			pos = append(pos, part)
		} else {
			neg = append(neg, part)
		}
	}
	scratch.pos = pos
	scratch.neg = neg

	if allZero {
		// Emit a single neutral baseline capsule only when every visible
		// observation in the complete category is genuinely zero and zero lies
		// inside the plotted domain.
		if domLo <= 0 && domHi >= 0 {
			out.ZeroSlot = true
			out.ZeroSpan = SegmentedZeroSlotSpan(value, extentPx)
		}
		return out
	}

	if len(pos) > 0 {
		allocateSegmentedSide(scratch, pos, true, value, extentPx, &out)
	}
	if len(neg) > 0 {
		allocateSegmentedSide(scratch, neg, false, value, extentPx, &out)
	}
	return out
}

// SegmentedZeroSlotSpan returns the normalized baseline capsule span for a
// complete all-zero category.
func SegmentedZeroSlotSpan(value Linear, extentPx float32) Span {
	z := Clamp01(value.At(0))
	// Pre-layout fallback: proportional clipped fractions without pixel gaps.
	if !FinitePositive(extentPx) || math.IsInf(float64(extentPx)*2, 0) {
		const fallbackFrac float32 = 0.015
		lo := max(float32(0), min(1-fallbackFrac, z-fallbackFrac/2))
		return Span{Lo: lo, Hi: min(1, lo+fallbackFrac)}
	}
	slotPx := min(SegmentedZeroSlotDIP, extentPx)
	centerPx := z * extentPx
	loPx := centerPx - slotPx/2
	if loPx < 0 {
		loPx = 0
	}
	if loPx+slotPx > extentPx {
		loPx = max(0, extentPx-slotPx)
	}
	return Span{Lo: Clamp01(loPx / extentPx), Hi: Clamp01((loPx + slotPx) / extentPx)}
}

func allocateSegmentedSide(
	scratch *SegmentedScratch,
	parts []SegmentedPart,
	positive bool,
	value Linear,
	extentPx float32,
	out *SegmentedCategorySpans,
) {
	m := len(parts)
	if m == 0 {
		return
	}
	// Pre-layout fallback: proportional clipped fractions without pixel gaps.
	if !FinitePositive(extentPx) || math.IsInf(float64(extentPx)*2, 0) {
		for _, p := range parts {
			lo := Clamp01(value.At(p.VisLo))
			hi := Clamp01(value.At(p.VisHi))
			if hi < lo {
				lo, hi = hi, lo
			}
			out.Spans[p.SeriesIdx] = Span{Lo: lo, Hi: hi}
			out.Visible[p.SeriesIdx] = true
		}
		return
	}

	var startFrac, endFrac, maxPx float32
	if positive {
		startFrac = Clamp01(value.At(parts[0].VisLo))
		endFrac = Clamp01(value.At(parts[m-1].VisHi))
		if endFrac < startFrac {
			endFrac = startFrac
		}
		maxPx = (1 - startFrac) * extentPx
	} else {
		// Negative parts grow away from zero in series order: parts[0] is
		// closest to zero (largest visHi), parts[m-1] is furthest (smallest visLo).
		startFrac = Clamp01(value.At(parts[0].VisHi))
		endFrac = Clamp01(value.At(parts[m-1].VisLo))
		if endFrac > startFrac {
			endFrac = startFrac
		}
		maxPx = startFrac * extentPx
	}
	if maxPx <= 0 {
		return
	}

	var rawPx float32
	if positive {
		rawPx = (endFrac - startFrac) * extentPx
	} else {
		rawPx = (startFrac - endFrac) * extentPx
	}
	minStackPx := min(maxPx, float32(m)*SegmentedMinBlockDIP)
	targetPx := min(maxPx, max(rawPx, minStackPx))
	if targetPx <= 0 {
		return
	}

	gap := SegmentedGapDIP
	minSeg := SegmentedMinBlockDIP
	if m == 1 {
		gap = 0
		minSeg = min(minSeg, targetPx)
	} else {
		minWithGap := float32(m)*minSeg + float32(m-1)*gap
		if targetPx < minWithGap {
			if targetPx >= float32(m)*minSeg {
				gap = (targetPx - float32(m)*minSeg) / float32(m-1)
			} else {
				gap = 0
				minSeg = targetPx / float32(m)
			}
		}
	}

	fillPx := max(0, targetPx-float32(m-1)*gap)
	lengths := distributeSegmentedLengthsWithScratch(scratch, parts, fillPx, minSeg)

	cursorPx := startFrac * extentPx
	for i, p := range parts {
		segPx := lengths[i]
		var loPx, hiPx float32
		if positive {
			loPx = cursorPx
			hiPx = min(extentPx, cursorPx+segPx)
			cursorPx = hiPx + gap
		} else {
			hiPx = cursorPx
			loPx = max(0, cursorPx-segPx)
			cursorPx = loPx - gap
		}
		out.Spans[p.SeriesIdx] = Span{
			Lo: Clamp01(loPx / extentPx),
			Hi: Clamp01(hiPx / extentPx),
		}
		out.Visible[p.SeriesIdx] = true
	}
}

// distributeSegmentedLengths allocates fillPx across parts via water-filling so
// every part receives at least minSeg while remaining budget stays proportional
// to normalized positive weights. Reuses dst when capacity permits.
func distributeSegmentedLengths(dst []float32, parts []SegmentedPart, fillPx, minSeg float32) []float32 {
	scratch := SegmentedScratch{lengths: dst}
	return distributeSegmentedLengthsWithScratch(&scratch, parts, fillPx, minSeg)
}

func distributeSegmentedLengthsWithScratch(scratch *SegmentedScratch, parts []SegmentedPart, fillPx, minSeg float32) []float32 {
	m := len(parts)
	lengths := ResizeSlice(scratch.lengths, m)
	clear(lengths)
	scratch.lengths = lengths
	if m == 0 || fillPx <= 0 || math.IsNaN(float64(fillPx)) || math.IsInf(float64(fillPx), 0) {
		return lengths
	}
	if minSeg < 0 || math.IsNaN(float64(minSeg)) || math.IsInf(float64(minSeg), 0) {
		minSeg = 0
	}
	if float32(m)*minSeg > fillPx {
		minSeg = fillPx / float32(m)
	}
	if m == 1 {
		lengths[0] = fillPx
		return lengths
	}
	maxW := 0.0
	for _, p := range parts {
		if IsFinite(p.Weight) && p.Weight > maxW {
			maxW = p.Weight
		}
	}
	weights := ResizeSlice(scratch.weights, m)
	scratch.weights = weights
	for i, p := range parts {
		if maxW > 0 && IsFinite(p.Weight) && p.Weight > 0 {
			weights[i] = p.Weight / maxW
		} else if maxW == 0 {
			weights[i] = 1
		} else {
			weights[i] = 0
		}
	}

	locked := ResizeSlice(scratch.locked, m)
	clear(locked)
	scratch.locked = locked
	remFill := float64(fillPx)
	remWeight := 0.0
	unlocked := m
	for _, w := range weights {
		remWeight += w
	}

	for unlocked > 0 {
		changed := false
		for i := range m {
			if locked[i] {
				continue
			}
			var share float64
			if remWeight > 0 {
				share = remFill * (weights[i] / remWeight)
			} else {
				share = remFill / float64(unlocked)
			}
			if share < float64(minSeg) {
				locked[i] = true
				lengths[i] = minSeg
				remFill -= float64(minSeg)
				remWeight -= weights[i]
				unlocked--
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	if remFill < 0 {
		remFill = 0
	}
	var assigned float32
	lastUnlocked := -1
	for i := range m {
		if locked[i] {
			assigned += lengths[i]
			continue
		}
		lastUnlocked = i
		var share float64
		if remWeight > 0 {
			share = remFill * (weights[i] / remWeight)
		} else if unlocked > 0 {
			share = remFill / float64(unlocked)
		}
		lengths[i] = float32(share)
		assigned += lengths[i]
	}
	// Absorb tiny floating-point rounding drift in the final segment.
	idx := lastUnlocked
	if idx < 0 {
		idx = m - 1
	}
	if diff := fillPx - assigned; lengths[idx]+diff > 0 {
		lengths[idx] += diff
	}
	return lengths
}
