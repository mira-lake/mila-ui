package chartcore

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// BarMode chooses grouped side-by-side bars, signed stacks, or 0..1 normalized stacks.
type BarMode uint8

const (
	// BarGrouped places visible series side by side within each category band.
	BarGrouped BarMode = iota
	// BarStacked stacks positive series upward from zero and negative series downward.
	BarStacked
	// BarNormalized stacks nonnegative series as shares of each category's visible total.
	BarNormalized
)

// BarCategory identifies one category in host order.
type BarCategory struct {
	ID, Label string
}

// BarTarget specifies an optional reference value attached to one category ID.
type BarTarget struct {
	CategoryID, Label string
	Value             float64
}

// BarStackEnds stores one-based series indices of the outermost positive and
// negative nonempty segments in a stacked category (zero means none on that side).
type BarStackEnds struct {
	Positive, Negative int
}

// BarCategoryLayout holds the band scale, normalized band centers, and ticks
// for vertical (bottom) and horizontal (left) category axes.
type BarCategoryLayout struct {
	Band         Band
	Centers      []float32
	Bottom, Left []Tick
}

// BarFootprint records one vertical bar column's X span and highest normalized Y
// so floating readouts can pick the side with less bar overlap.
type BarFootprint struct {
	XLo, XHi, YHi float32
}

// BarCornerMask selects which corners of a bar mark receive rounding.
type BarCornerMask struct {
	TopLeft, TopRight, BottomRight, BottomLeft bool
}

// BuildBarCategories builds band layout, centers, and bottom/left ticks for points.
func BuildBarCategories(points []TrendPoint) BarCategoryLayout {
	labels := make([]string, len(points))
	for i, p := range points {
		labels[i] = p.Label
	}
	band := NewBand(labels...).Padding(0.3, 0.18)
	ticks := band.Ticks()
	left := cloneTicks(ticks)
	centers := make([]float32, len(ticks))
	for i, tick := range ticks {
		centers[i] = tick.At
		left[i].At = 1 - tick.At
	}
	return BarCategoryLayout{Band: band, Centers: centers, Bottom: ticks, Left: left}
}

// BarState retains detached category data, targets, stack cap indices, and
// reusable bar footprint storage.
type BarState struct {
	Trend         TrendState
	Revision      uint64
	CategoriesRev uint64
	Targets       []BarTarget
	TargetIndex   map[string]int
	SeriesIndex   map[string]int
	Geometry      *AreaGeometry
	StackEnds     []BarStackEnds
	Categories    BarCategoryLayout
	BarTops       []BarFootprint
}

// Replace atomically validates and adopts categories, series, and targets.
// When forceChange is true, identical data still refreshes revision and caches.
func (s *BarState) Replace(categories []BarCategory, series []TrendSeries, targets []BarTarget, forceChange bool) (bool, error) {
	points := s.Trend.Points()
	revision := s.Trend.Revision()
	sameCategories := revision != 0 && len(categories) == len(points)
	if sameCategories {
		for i, c := range categories {
			if c.ID != points[i].ID || c.Label != points[i].Label {
				sameCategories = false
				break
			}
		}
	}
	if !sameCategories {
		points = make([]TrendPoint, len(categories))
		for i, p := range categories {
			points[i] = TrendPoint{ID: p.ID, Label: p.Label, X: float64(i)}
		}
	}
	sameTargets := len(targets) == len(s.Targets)
	if sameTargets {
		for i, a := range targets {
			b := s.Targets[i]
			if a.CategoryID != b.CategoryID || a.Label != b.Label || !SameValue(a.Value, b.Value) {
				sameTargets = false
				break
			}
		}
	}
	index := s.TargetIndex
	if !sameCategories || !sameTargets {
		var err error
		index, err = buildBarTargetIndex(points, targets)
		if err != nil {
			return false, err
		}
	}
	if _, err := s.Trend.Replace(TrendSnapshot{Points: points, Series: series}, forceChange); err != nil {
		return false, fmt.Errorf("bar chart: %w", err)
	}
	if revision == s.Trend.Revision() && sameTargets {
		return false, nil
	}
	s.Revision++
	s.TargetIndex = index
	if !sameTargets {
		if targets == nil {
			s.Targets = nil
		} else {
			s.Targets = make([]BarTarget, len(targets))
			copy(s.Targets, targets)
		}
	}
	if !sameCategories || s.CategoriesRev == 0 {
		s.Categories = BuildBarCategories(points)
		s.CategoriesRev++
	}
	if s.Trend.Revision() != revision {
		s.Geometry = nil
		s.StackEnds = nil
		if len(s.Trend.Points()) == 0 || (cap(s.BarTops) > 256 && len(s.Trend.Points()) < cap(s.BarTops)/4) {
			s.BarTops = nil
		} else if len(s.BarTops) > 0 {
			clear(s.BarTops)
			s.BarTops = s.BarTops[:0]
		}
		idx := make(map[string]int, len(s.Trend.Series()))
		for i, ser := range s.Trend.Series() {
			idx[ser.ID] = i
		}
		s.SeriesIndex = idx
	}
	return true, nil
}

func buildBarTargetIndex(points []TrendPoint, targets []BarTarget) (map[string]int, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	ids := make(map[string]bool, len(points))
	for _, p := range points {
		ids[p.ID] = true
	}
	index := make(map[string]int, len(targets))
	for i, t := range targets {
		_, duplicate := index[t.CategoryID]
		if !ids[t.CategoryID] || duplicate || !IsFinite(t.Value) || math.Abs(t.Value) > MaxDrawableValue {
			return nil, fmt.Errorf("bar chart: invalid target for %q", t.CategoryID)
		}
		index[t.CategoryID] = i
	}
	return index, nil
}

// Target looks up the optional target associated with category id.
func (s *BarState) Target(id string) (BarTarget, bool) {
	i, ok := s.TargetIndex[id]
	if !ok || i < 0 || i >= len(s.Targets) {
		return BarTarget{}, false
	}
	return s.Targets[i], true
}

// SeriesIndexOf returns the index of series id in the current snapshot, or (-1, false).
func (s *BarState) SeriesIndexOf(id string) (int, bool) {
	i, ok := s.SeriesIndex[id]
	if !ok || i < 0 || i >= len(s.Trend.Series()) {
		return -1, false
	}
	return i, true
}

// BarGeometry computes and caches stacked geometry and outer stack cap indices for mode.
func (s *BarState) BarGeometry(mode BarMode) *AreaGeometry {
	g := s.Trend.AreaGeometry(AreaMode(mode))
	if s.Geometry == g {
		return g
	}
	s.Geometry = g
	s.StackEnds = nil
	if mode == BarGrouped || !g.Valid {
		return g
	}
	s.StackEnds = make([]BarStackEnds, len(g.Complete))
	// Only the outermost nonempty segment on each side gets a rounded cap.
	// The shared bounds run from the baseline side toward the outside edge.
	for k, series := range s.Trend.Series() {
		if s.Trend.SeriesHidden(series.ID) {
			continue
		}
		for i, base := range g.Low[k] {
			if !g.Complete[i] {
				continue
			}
			edge := g.High[k][i]
			if edge > base {
				s.StackEnds[i].Positive = k + 1
			} else if edge < base {
				s.StackEnds[i].Negative = k + 1
			}
		}
	}
	return g
}

// BarScale computes the value axis linear scale and ticks for a bar chart.
func (s *BarState) BarScale(g *AreaGeometry, mode BarMode, hideValueAxis bool, domain Range, hasDomain bool, format func(float64) string) (Linear, []Tick) {
	if mode == BarNormalized {
		return NormalizedScale()
	}
	lo, hi := g.Lo, g.Hi
	for _, target := range s.Targets {
		lo, hi = min(lo, target.Value), max(hi, target.Value)
	}
	if hideValueAxis && !hasDomain {
		if lo == hi {
			hi = lo + 1
		} else {
			pad := (hi - lo) * 0.04
			if lo < 0 && !math.IsInf(lo-pad, 0) {
				lo -= pad
			}
			if hi > 0 && !math.IsInf(hi+pad, 0) {
				hi += pad
			}
		}
		return NewLinear(lo, hi), nil
	}
	if lo == hi {
		hi = lo + 1
	} else {
		pad := (hi - lo) * 0.1
		if lo < 0 {
			lo -= pad
		}
		if hi > 0 {
			hi += pad
		}
	}
	return FinishLinearScale(lo, hi, domain, hasDomain, format)
}

// TargetsLegendLabel resolves the shared legend label for targets, falling back
// to defaultLabel when labels vary or are empty.
func TargetsLegendLabel(targets []BarTarget, defaultLabel string) string {
	if len(targets) == 0 {
		return ""
	}
	shared := targets[0].Label
	if shared != "" {
		for _, target := range targets[1:] {
			if target.Label != shared {
				shared = ""
				break
			}
		}
	}
	if shared != "" {
		return shared
	}
	return defaultLabel
}

// ResetBarTops prepares reusable bar footprint entries initialized with band X spans.
func (s *BarState) ResetBarTops() []BarFootprint {
	n := len(s.Trend.Points())
	if cap(s.BarTops) < n {
		s.BarTops = make([]BarFootprint, n)
	} else {
		s.BarTops = s.BarTops[:n]
	}
	for i := range n {
		cat := s.Categories.Band.Band(i)
		s.BarTops[i] = BarFootprint{XLo: cat.Lo, XHi: cat.Hi}
	}
	return s.BarTops
}

// GroupedCategorySpan subdivides a category band for grouped multi-series bars.
func GroupedCategorySpan(category Span, slot, visible int) Span {
	if visible <= 1 {
		return category
	}
	width := (category.Hi - category.Lo) / float32(visible)
	gap := 0.06 * width
	return Span{
		Lo: category.Lo + float32(slot)*width + gap,
		Hi: category.Lo + float32(slot+1)*width - gap,
	}
}

// ProjectBarMarkSpans maps category and value spans into (X, Y) plot spans
// according to orientation.
func ProjectBarMarkSpans(category, numeric Span, horizontal bool) (x, y Span) {
	if horizontal {
		return numeric, Span{Lo: 1 - category.Hi, Hi: 1 - category.Lo}
	}
	return category, numeric
}

// BarMarkCorners determines which corners of a bar mark are rounded.
func BarMarkCorners(mode BarMode, horizontal, segmented bool, value float64, seriesIdx int, ends BarStackEnds) BarCornerMask {
	if value == 0 || math.IsNaN(value) {
		return BarCornerMask{}
	}
	if segmented {
		return BarCornerMask{TopLeft: true, TopRight: true, BottomRight: true, BottomLeft: true}
	}
	roundPos := mode == BarGrouped || ends.Positive == seriesIdx+1
	roundNeg := mode == BarGrouped || ends.Negative == seriesIdx+1
	if value > 0 && roundPos {
		if horizontal {
			return BarCornerMask{TopRight: true, BottomRight: true}
		}
		return BarCornerMask{TopLeft: true, TopRight: true}
	}
	if value < 0 && roundNeg {
		if horizontal {
			return BarCornerMask{TopLeft: true, BottomLeft: true}
		}
		return BarCornerMask{BottomRight: true, BottomLeft: true}
	}
	return BarCornerMask{}
}

// BarPointerCoords converts plot-local pointer coordinates into normalized
// (category, value) fractions for vertical or horizontal bar charts.
func BarPointerCoords(ptrX, ptrY, boundsW, boundsH float32, horizontal bool) (ptrCat, ptrVal float32) {
	if boundsW <= 0 || boundsH <= 0 {
		return -1, -1
	}
	if horizontal {
		return ptrY / boundsH, ptrX / boundsW
	}
	return ptrX / boundsW, 1 - ptrY/boundsH
}

// HitTestBarMark reports whether normalized pointer coordinates fall inside one bar mark.
func HitTestBarMark(ptrCat, ptrVal float32, category, numeric Span, isZeroHairline bool) bool {
	return !isZeroHairline && numeric.Hi > numeric.Lo &&
		ptrCat >= category.Lo && ptrCat <= category.Hi &&
		ptrVal >= numeric.Lo && ptrVal <= numeric.Hi
}

// BarHighlightBand computes the subtle selection backdrop rectangle behind one category.
func BarHighlightBand(r Rect, cat Span, horizontal bool) Rect {
	pad := (cat.Hi - cat.Lo) * 0.16
	if horizontal {
		y0 := PlotY(r, min(1, 1-cat.Lo+pad))
		y1 := PlotY(r, max(0, 1-cat.Hi-pad))
		return Rect{X: r.X, Y: y0, W: r.W, H: max(0, y1-y0)}
	}
	x0 := PlotX(r, max(0, cat.Lo-pad))
	x1 := PlotX(r, min(1, cat.Hi+pad))
	return Rect{X: x0, Y: r.Y, W: max(0, x1-x0), H: r.H}
}

// BarMotionKey identifies the geometric configuration of a bar chart for transition tracking.
type BarMotionKey struct {
	Owner      any
	Revision   uint64
	Visibility uint64
	Mode       BarMode
	Horizontal bool
	Segmented  bool
	DomLo      float64
	DomHi      float64
}

// BarMarkMotionState tracks element transition pausing, snapping, and settle deadlines.
type BarMarkMotionState struct {
	Key      BarMotionKey
	Paused   bool
	Stop     bool
	Snap     bool
	Settling time.Time
}

// Prepare updates bar transition state for the current build, returning whether
// geometry changed and whether the host should invalidate to reattach settled transitions.
func (m *BarMarkMotionState) Prepare(now time.Time, springDuration time.Duration, key BarMotionKey, still, snapLayout bool, guardDisabled bool) (geomChanged, needsInvalidate bool) {
	mounted := m.Key.Owner != nil
	geomChanged = m.Key != key
	if geomChanged {
		m.Key = key
		if mounted && !still && !snapLayout {
			m.Settling = now.Add(springDuration)
		} else {
			m.Settling = time.Time{}
		}
	}
	paused := still || (guardDisabled && (!geomChanged || still))
	if paused {
		m.Settling = time.Time{}
	}
	m.Stop = mounted && paused && !m.Paused
	m.Paused = paused
	m.Snap = snapLayout && !geomChanged
	return geomChanged, m.Stop
}

// SettlingRemaining returns the remaining duration until an in-flight bar transition
// settles, or zero once settled or paused.
func (m *BarMarkMotionState) SettlingRemaining(now time.Time) time.Duration {
	if m.Paused || m.Settling.IsZero() {
		return 0
	}
	if remain := m.Settling.Sub(now); remain > 0 {
		return remain
	}
	m.Settling = time.Time{}
	return 0
}

// TransitionDuration resolves the effective transition duration for a bar mark.
// Returns apply=false when the transition should be temporarily omitted to cancel flight.
func (m *BarMarkMotionState) TransitionDuration(base time.Duration) (duration time.Duration, apply bool) {
	if m.Stop {
		return 0, false
	}
	if m.Paused || m.Snap {
		return -1, true
	}
	return base, true
}

// BarReadoutOrderKey identifies a cached readout series ordering for one category.
type BarReadoutOrderKey struct {
	Owner        any
	Revision     uint64
	Visibility   uint64
	Index        int
	SortByValue  bool
	ReverseStack bool
}

// BarReadoutOrderCache caches sorted or stacked series index order across frames
// while reusing its backing slice without steady-state allocations.
type BarReadoutOrderCache struct {
	Valid   bool
	Key     BarReadoutOrderKey
	Indices []int
}

// Clear resets the cached readout ordering and releases its backing slice.
func (cache *BarReadoutOrderCache) Clear() {
	if !cache.Valid && cache.Indices == nil && cache.Key.Owner == nil {
		return
	}
	cache.Valid = false
	cache.Key = BarReadoutOrderKey{}
	cache.Indices = nil
}

// SeriesIndices returns visible series indices for category index, either sorted
// descending by value (omitting zeros on complete categories, NaNs last) or in
// forward/reverse-stack order.
func (cache *BarReadoutOrderCache) SeriesIndices(
	owner any,
	state *BarState,
	g *AreaGeometry,
	index int,
	sortByValue, reverseStack bool,
) []int {
	s := &state.Trend
	key := BarReadoutOrderKey{
		Owner:        owner,
		Revision:     state.Revision,
		Visibility:   s.Visibility(),
		Index:        index,
		SortByValue:  sortByValue,
		ReverseStack: reverseStack,
	}
	if cache.Valid && cache.Key == key {
		return cache.Indices
	}
	complete := g != nil && index >= 0 && index < len(g.Complete) && g.Complete[index]
	out := cache.Indices[:0]
	seriesList := s.Series()
	if sortByValue && index >= 0 && index < len(s.Points()) {
		for k, series := range seriesList {
			if s.SeriesHidden(series.ID) {
				continue
			}
			v := series.Values[index]
			if complete && !math.IsNaN(v) && v == 0 {
				continue
			}
			out = append(out, k)
		}
		sort.SliceStable(out, func(i, j int) bool {
			va, vb := seriesList[out[i]].Values[index], seriesList[out[j]].Values[index]
			aNaN, bNaN := math.IsNaN(va), math.IsNaN(vb)
			if aNaN != bNaN {
				return !aNaN
			}
			return !aNaN && va > vb
		})
	} else {
		out = s.AppendOrderedSeriesIndices(out, index, reverseStack)
	}
	cache.Valid = true
	cache.Key = key
	cache.Indices = out
	return out
}

// BarReadoutLayoutState detects when observed plot dimensions diverge from those
// used to decide between floating and docked bar readouts.
type BarReadoutLayoutState struct {
	Active bool
	UsedW  float32
	UsedH  float32
}

// Observe reports whether r differs meaningfully from the dimensions last used.
func (l *BarReadoutLayoutState) Observe(r Rect) bool {
	if !l.Active || r.W <= 0 || r.H <= 0 {
		return false
	}
	return kernelbase.Abs32(r.W-l.UsedW) > 0.5 || kernelbase.Abs32(r.H-l.UsedH) > 0.5
}

// BarReadoutSharesEligible reports whether stacked bar percentage shares can be
// safely shown for category index (complete nonnegative stack with positive total).
func BarReadoutSharesEligible(s *TrendState, g *AreaGeometry, index int, mode BarMode, showShares bool) bool {
	if !showShares || mode != BarStacked || g == nil || index < 0 || index >= len(g.Complete) || !g.Complete[index] || g.Total[index] <= 0 {
		return false
	}
	for _, series := range s.Series() {
		if s.SeriesHidden(series.ID) {
			continue
		}
		v := series.Values[index]
		if math.IsNaN(v) || v < 0 {
			return false
		}
	}
	return true
}

// FormatBarSeriesValue formats display and accessible strings for one series row in a bar readout.
func FormatBarSeriesValue(
	v float64,
	mode BarMode,
	g *AreaGeometry,
	index int,
	sharesEligible bool,
	unit string,
	format func(float64) string,
	loc TrendLocale,
) (display, accessible string) {
	if math.IsNaN(v) {
		return loc.Missing, loc.Missing
	}
	base := format(v)
	baseAcc := WithUnit(base, unit)
	if mode == BarNormalized {
		if g == nil || index < 0 || index >= len(g.Complete) || !g.Complete[index] {
			return base + " · " + loc.ShareUnknown, baseAcc + " · " + loc.ShareUnknown
		}
		if g.Total[index] == 0 {
			return base + " · —", baseAcc + " · —"
		}
		share := fmt.Sprintf("%.1f%%", 100*StackFraction(v, g.Total[index]))
		return base + " · " + share, baseAcc + " · " + share
	}
	if sharesEligible && g != nil && index >= 0 && index < len(g.Total) {
		share := FormatCompactShare(v, g.Total[index])
		return base + " · " + share, baseAcc + " · " + share
	}
	return base, baseAcc
}
