package chart

import (
	"math"

	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

const (
	segmentedGapDIP      float32 = 2
	segmentedMinBlockDIP float32 = 3
	segmentedZeroSlotDIP float32 = 3
)

type segmentedCacheKey struct {
	owner      *BarChartState
	revision   uint64
	visibility uint64
	mode       BarChartMode
	horiz      bool
	extent     float32
	domLo      float64
	domHi      float64
}

type barSegmentedLayout struct {
	valid    bool
	horiz    bool
	extent   float32
	snapNext bool

	cacheValid bool
	cacheKey   segmentedCacheKey
	cached     []segmentedCategorySpans
}

func (l *barSegmentedLayout) observe(extent float32, horiz bool) bool {
	if extent <= 0 || math.IsNaN(float64(extent)) || math.IsInf(float64(extent), 0) {
		return false
	}
	if l.valid && l.horiz == horiz && math.Abs(float64(extent-l.extent)) <= 0.5 {
		return false
	}
	l.valid = true
	l.horiz = horiz
	l.extent = extent
	l.snapNext = true
	return true
}

func (l *barSegmentedLayout) current(horiz bool) float32 {
	if l.valid && l.horiz == horiz && l.extent > 0 {
		return l.extent
	}
	return 0
}

func (l *barSegmentedLayout) clearCache() {
	if !l.cacheValid && l.cached == nil && l.cacheKey.owner == nil {
		return
	}
	l.cacheValid = false
	l.cacheKey = segmentedCacheKey{}
	l.cached = nil
}

func (l *barSegmentedLayout) categories(
	state *BarChartState,
	g *areaChartGeometry,
	mode BarChartMode,
	horiz bool,
	value chart.Linear,
) []segmentedCategorySpans {
	extent := l.current(horiz)
	key := segmentedCacheKey{
		owner:      state,
		revision:   state.revision,
		visibility: state.trend.visibility,
		mode:       mode,
		horiz:      horiz,
		extent:     extent,
		domLo:      value.Lo,
		domHi:      value.Hi,
	}
	if l.cacheValid && l.cacheKey == key {
		return l.cached
	}
	points := state.trend.data.Points
	out := make([]segmentedCategorySpans, len(points))
	for i := range points {
		out[i] = computeSegmentedCategory(g, state.trend.data.Series, state.trend.hidden, i, mode, value, extent)
	}
	l.cacheValid = true
	l.cacheKey = key
	l.cached = out
	return out
}

type segmentedPart struct {
	seriesIdx int
	visLo     float64
	visHi     float64
	weight    float64
}

type segmentedCategorySpans struct {
	spans    []chart.Span
	visible  []bool
	zeroSlot bool
	zeroSpan chart.Span
}

// computeSegmentedCategory computes pixel-calibrated normalized spans along the
// value axis for one complete stacked or normalized category. Segments are
// checked against [value.Lo, value.Hi] before distributing gaps and minimum
// block thicknesses so clipped segments never steal space, while preserving
// tiny nonzero segments whose cumulative float64 bounds collapse onto an
// adjacent huge segment inside the visible domain.
func computeSegmentedCategory(
	g *areaChartGeometry,
	series []LineChartSeries,
	hidden map[string]bool,
	catIdx int,
	mode BarChartMode,
	value chart.Linear,
	extentPx float32,
) segmentedCategorySpans {
	n := len(series)
	out := segmentedCategorySpans{
		spans:   make([]chart.Span, n),
		visible: make([]bool, n),
	}
	if g == nil || catIdx < 0 || catIdx >= len(g.complete) || !g.complete[catIdx] {
		return out
	}
	domLo, domHi := value.Lo, value.Hi
	if !lineFinite(domLo) || !lineFinite(domHi) || domHi <= domLo {
		return out
	}

	allZero := true
	var pos, neg []segmentedPart
	for k, s := range series {
		if hidden[s.ID] {
			continue
		}
		v := s.Values[catIdx]
		if math.IsNaN(v) || v == 0 {
			continue
		}
		allZero = false
		a, b := g.low[k][catIdx], g.high[k][catIdx]
		if !lineFinite(a) || !lineFinite(b) {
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
		part := segmentedPart{
			seriesIdx: k,
			visLo:     visLo,
			visHi:     visHi,
			weight:    weight,
		}
		if v > 0 {
			pos = append(pos, part)
		} else {
			neg = append(neg, part)
		}
	}

	if allZero {
		// Emit a single neutral baseline capsule only when every visible
		// observation in the complete category is genuinely zero and zero lies
		// inside the plotted domain.
		if domLo <= 0 && domHi >= 0 {
			out.zeroSlot = true
			out.zeroSpan = segmentedZeroSlotSpan(value, extentPx)
		}
		return out
	}

	if len(pos) > 0 {
		allocateSegmentedSide(pos, true, value, extentPx, &out)
	}
	if len(neg) > 0 {
		allocateSegmentedSide(neg, false, value, extentPx, &out)
	}
	return out
}

func segmentedZeroSlotSpan(value chart.Linear, extentPx float32) chart.Span {
	z := uimath.Clamp01(value.At(0))
	if extentPx <= 0 {
		const fallbackFrac float32 = 0.015
		lo := max(float32(0), min(1-fallbackFrac, z-fallbackFrac/2))
		return chart.Span{Lo: lo, Hi: min(1, lo+fallbackFrac)}
	}
	slotPx := min(segmentedZeroSlotDIP, extentPx)
	centerPx := z * extentPx
	loPx := centerPx - slotPx/2
	if loPx < 0 {
		loPx = 0
	}
	if loPx+slotPx > extentPx {
		loPx = max(0, extentPx-slotPx)
	}
	return chart.Span{Lo: uimath.Clamp01(loPx / extentPx), Hi: uimath.Clamp01((loPx + slotPx) / extentPx)}
}

func allocateSegmentedSide(
	parts []segmentedPart,
	positive bool,
	value chart.Linear,
	extentPx float32,
	out *segmentedCategorySpans,
) {
	m := len(parts)
	if m == 0 {
		return
	}
	// Pre-layout fallback: proportional clipped fractions without pixel gaps.
	if extentPx <= 0 {
		for _, p := range parts {
			lo := uimath.Clamp01(value.At(p.visLo))
			hi := uimath.Clamp01(value.At(p.visHi))
			if hi < lo {
				lo, hi = hi, lo
			}
			out.spans[p.seriesIdx] = chart.Span{Lo: lo, Hi: hi}
			out.visible[p.seriesIdx] = true
		}
		return
	}

	var startFrac, endFrac, maxPx float32
	if positive {
		startFrac = uimath.Clamp01(value.At(parts[0].visLo))
		endFrac = uimath.Clamp01(value.At(parts[m-1].visHi))
		if endFrac < startFrac {
			endFrac = startFrac
		}
		maxPx = (1 - startFrac) * extentPx
	} else {
		// Negative parts grow away from zero in series order: parts[0] is
		// closest to zero (largest visHi), parts[m-1] is furthest (smallest visLo).
		startFrac = uimath.Clamp01(value.At(parts[0].visHi))
		endFrac = uimath.Clamp01(value.At(parts[m-1].visLo))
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
	minStackPx := min(maxPx, float32(m)*segmentedMinBlockDIP)
	targetPx := min(maxPx, max(rawPx, minStackPx))
	if targetPx <= 0 {
		return
	}

	gap := segmentedGapDIP
	minSeg := segmentedMinBlockDIP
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
	lengths := distributeSegmentedLengths(parts, fillPx, minSeg)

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
		out.spans[p.seriesIdx] = chart.Span{
			Lo: uimath.Clamp01(loPx / extentPx),
			Hi: uimath.Clamp01(hiPx / extentPx),
		}
		out.visible[p.seriesIdx] = true
	}
}

// distributeSegmentedLengths allocates fillPx across parts using water-filling
// so every part receives at least minSeg while remaining budget stays
// proportional to normalized visible weights.
func distributeSegmentedLengths(parts []segmentedPart, fillPx, minSeg float32) []float32 {
	m := len(parts)
	lengths := make([]float32, m)
	if m == 0 || fillPx <= 0 {
		return lengths
	}
	if m == 1 {
		lengths[0] = fillPx
		return lengths
	}
	maxW := 0.0
	for _, p := range parts {
		if p.weight > maxW {
			maxW = p.weight
		}
	}
	weights := make([]float64, m)
	for i, p := range parts {
		if maxW > 0 {
			weights[i] = p.weight / maxW
		} else {
			weights[i] = 1
		}
	}

	locked := make([]bool, m)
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
