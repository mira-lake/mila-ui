package chart

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type barMark struct {
	label, targetID                    string
	index, series, previousHit         int
	category, numeric                  chartcore.Span
	x, y, fromX, fromY                 chartcore.Span
	horizontal, hairline, zero, target bool
	corners                            chartcore.BarCornerMask
}

type barMarkGeom struct {
	x, y                         chartcore.Span
	horizontal, hairline, target bool
}

func (v barMark) geom() barMarkGeom {
	return barMarkGeom{x: v.x, y: v.y, horizontal: v.horizontal, hairline: v.hairline, target: v.target}
}

type barMarks struct {
	band      chartcore.Band
	points    []chartcore.TrendPoint
	revision  uint64
	fromBands []chartcore.Span
	keys      []string
	items     []barMark
	byKey     map[string]int
	// One-based mark indices form reverse paint-order chains per category.
	byCat     []int
	seriesInk []style.Color
	tops      []chartcore.BarFootprint
	started   time.Time
	lastCount int
}

func (m *barMarks) release() {
	m.band = chartcore.Band{}
	m.points = nil
	m.fromBands = nil
	m.keys = nil
	m.items = nil
	m.byKey = nil
	m.byCat = nil
	m.seriesInk = nil
	m.tops = nil
	m.lastCount = 0
}

const barInitialMarkCap = 64

func (m *barMarks) resetFor(numPoints, expectedMarks, prevCount int) {
	demand := max(prevCount, m.lastCount)
	if demand == 0 {
		demand = min(expectedMarks, barInitialMarkCap)
	} else {
		demand = min(demand, expectedMarks)
	}
	if numPoints == 0 || expectedMarks == 0 || (cap(m.keys) > 512 && demand < cap(m.keys)/4) {
		m.release()
	} else {
		clear(m.keys)
		m.keys = m.keys[:0]
		clear(m.items)
		m.items = m.items[:0]
		clear(m.byKey)
		if cap(m.byCat) > 512 && numPoints < cap(m.byCat)/4 {
			m.fromBands = nil
			m.byCat = nil
		}
	}
	if m.keys == nil && demand > 0 {
		m.keys = make([]string, 0, demand)
		m.items = make([]barMark, 0, demand)
	}
	if m.byKey == nil {
		m.byKey = make(map[string]int, max(8, demand))
	}
	m.fromBands = m.fromBands[:0]
	m.byCat = chartcore.ResizeSlice(m.byCat, numPoints)
	clear(m.byCat)
	m.tops = nil
	m.started = time.Time{}
}

func (m *barMarks) add(key string, v barMark) {
	v.x, v.y = chartcore.ProjectBarMarkSpans(v.category, v.numeric, v.horizontal)
	v.fromX, v.fromY = v.x, v.y
	idx := len(m.items)
	m.keys = append(m.keys, key)
	if !v.zero && !v.target && v.numeric.Lo != v.numeric.Hi {
		v.previousHit = m.byCat[v.index]
		m.byCat[v.index] = idx + 1
	}
	m.items = append(m.items, v)
	m.byKey[key] = idx
}

// hitSeries resolves the emphasized series ID for category index catIdx at
// local pointer coordinates (x, y), scanning only marks belonging to catIdx
// in reverse order. Highlighted bars paint above their faded neighbors.
func (m *barMarks) hitSeries(catIdx int, x, y float32, positions *barPositions, series []chartcore.TrendSeries, highlight string) string {
	if m == nil || catIdx < 0 || catIdx >= len(m.byCat) || positions.plot.Empty() {
		return ""
	}
	point := positions.point(x, y)
	var hit string
	for j := m.byCat[catIdx]; j != 0; {
		hm := &m.items[j-1]
		j = hm.previousHit
		if hm.box(positions.plot, 1, positions.scale).Contains(point) {
			id := series[hm.series].ID
			if highlight == "" || id == highlight {
				return id
			}
			if hit == "" {
				hit = id
			}
		}
	}
	return hit
}

func (state *BarChartState) makeMarksInto(result *barMarks, d *barModel, o BarChartOptions, format func(float64) string, segLayout *chartcore.BarSegmentedLayout, prevCount int) *barMarks {
	s := &state.core.Trend
	g, value, band := d.geometry, d.value, state.core.Categories.Band
	points, seriesList, visible := s.Points(), s.Series(), s.VisibleCount()
	mode := chartcore.BarMode(o.Mode)
	segmentedStacked := o.Segmented && o.Mode != BarGrouped
	var segCategories []chartcore.SegmentedCategorySpans
	if segmentedStacked {
		segCategories = segLayout.Categories(state, &state.core, g, mode, o.Horizontal, value)
	}
	state.syncBarCacheRevision()
	useCachedLabels := o.FormatValue == nil
	expectedMarks := len(points)*visible + len(state.core.Targets)
	if segmentedStacked {
		expectedMarks += len(points)
	}
	result.resetFor(len(points), expectedMarks, prevCount)
	result.band = band
	result.points, result.revision = points, s.StructRev()
	trackFootprints := !o.Horizontal
	if trackFootprints {
		result.tops = state.core.ResetBarTops()
	}
	barTops := result.tops
	slot := 0
	for k, series := range seriesList {
		if s.SeriesHidden(series.ID) {
			continue
		}
		for i, p := range points {
			var numeric chartcore.Span
			isZeroHairline := false
			if segmentedStacked {
				sc := segCategories[i]
				if !sc.Visible[k] {
					continue
				}
				numeric = sc.Spans[k]
				if trackFootprints {
					barTops[i].YHi = max(barTops[i].YHi, max(numeric.Lo, numeric.Hi))
				}
			} else {
				lo, hi := g.Low[k][i], g.High[k][i]
				if !kernelbase.IsFinite64(lo) || !kernelbase.IsFinite64(hi) {
					continue
				}
				segLo, segHi := min(lo, hi), max(lo, hi)
				if series.Values[i] == 0 && hi == lo {
					if lo < value.Lo || lo > value.Hi {
						continue
					}
					isZeroHairline = true
				} else if segHi <= value.Lo || segLo >= value.Hi {
					continue
				}
				// Clip before conversion to float32, preserving negative direction.
				numeric = value.Span(max(value.Lo, min(value.Hi, lo)), max(value.Lo, min(value.Hi, hi)))
				if trackFootprints {
					barTops[i].YHi = max(barTops[i].YHi, max(numeric.Lo, numeric.Hi))
				}
			}
			category := band.Band(i)
			if o.Mode == BarGrouped && visible > 1 {
				category = chartcore.GroupedCategorySpan(category, slot, visible)
			}
			var barLabel string
			if useCachedLabels {
				barLabel = state.barMarkDefaultLabelFor(k, i, p.Label, series.Label, series.Values[i])
			} else {
				barLabel = p.Label + ", " + series.Label + ": " + format(series.Values[i])
			}
			var ends chartcore.BarStackEnds
			if i < len(state.core.StackEnds) {
				ends = state.core.StackEnds[i]
			}
			corners := chartcore.BarMarkCorners(mode, o.Horizontal, segmentedStacked, series.Values[i], k, ends)

			result.add(state.barMarkKeyFor(k, i, p.ID, series.ID), barMark{label: barLabel, index: i, series: k, category: category, numeric: numeric, horizontal: o.Horizontal, hairline: isZeroHairline, corners: corners})
		}
		slot++
	}
	if segmentedStacked {
		for i, p := range points {
			sc := segCategories[i]
			if sc.ZeroSlot {
				result.add("bar-empty-"+keyutil.KeyPart(p.ID), barMark{label: p.Label + ": " + format(0), index: i, category: band.Band(i), numeric: sc.ZeroSpan, horizontal: o.Horizontal, zero: true})
			}
		}
	}
	for i, p := range points {
		if target, ok := state.core.Target(p.ID); ok {
			if target.Value >= value.Lo && target.Value <= value.Hi {
				at := value.At(target.Value)
				result.add("bar-target-"+keyutil.KeyPart(p.ID), barMark{targetID: p.ID, index: i, category: band.Band(i), numeric: chartcore.Span{Lo: at, Hi: at}, horizontal: o.Horizontal, target: true})
			}
		}
	}
	// Sparse snapshots can rotate through every coordinate without
	// changing the series or category structure.
	limit := max(64, 2*len(result.items))
	if len(state.barKeyCache) > limit {
		state.barKeyCache = nil
	}
	if len(state.barLabelCache) > limit {
		state.barLabelCache = nil
	}
	result.lastCount = len(result.items)
	return result
}

func (g barMarkGeom) placement() style.Attr {
	base := chart.RectStyle(uiSpan(g.x), uiSpan(g.y))
	if !g.target && !g.hairline {
		return base
	}
	size := float32(1)
	if g.target {
		size = 2
	}
	if g.horizontal {
		return style.Of(base, style.Width(size), style.Margin(0, 0, 0, -size/2))
	}
	return style.Of(base, style.Height(size), style.Margin(-size/2, 0, 0, 0))
}

func (m *barMarks) progress(now time.Time) float32 {
	return ui.EaseOut(min(1, max(0, float32(now.Sub(m.started))/float32(theme.DurationSlow))))
}

func (v barMark) at(q float32) (chartcore.Span, chartcore.Span) {
	if q >= 1 {
		return v.x, v.y
	}
	return barSpanAt(v.fromX, v.x, q), barSpanAt(v.fromY, v.y, q)
}

func barSpanAt(a, b chartcore.Span, q float32) chartcore.Span {
	return chartcore.Span{Lo: a.Lo + (b.Lo-a.Lo)*q, Hi: a.Hi + (b.Hi-a.Hi)*q}
}

func (m *barMarks) bandAt(i int, q float32) chartcore.Span {
	target := m.band.Band(i)
	if q >= 1 || len(m.fromBands) == 0 {
		return target
	}
	return barSpanAt(m.fromBands[i], target, q)
}

func (m *barMarks) transition(old *barMarks, now time.Time) {
	m.started = now
	q := old.progress(now)
	m.transitionBands(old, q)
	for i, key := range m.keys {
		v := &m.items[i]
		if prevIdx, ok := old.byKey[key]; ok {
			v.fromX, v.fromY = old.items[prevIdx].at(q)
		} else if len(m.fromBands) != 0 {
			// A newly available value has no previous mark. Keep its
			// relative group slot as the category moves.
			from, to := m.fromBands[v.index], m.band.Band(v.index)
			if v.category != to && to.Hi > to.Lo {
				scale := (from.Hi - from.Lo) / (to.Hi - to.Lo)
				from = chartcore.Span{Lo: from.Lo + (v.category.Lo-to.Lo)*scale, Hi: from.Lo + (v.category.Hi-to.Lo)*scale}
			}
			v.fromX, v.fromY = chartcore.ProjectBarMarkSpans(from, v.numeric, v.horizontal)
		}
	}
}

func (m *barMarks) transitionBands(old *barMarks, q float32) {
	// A missing value has no mark to match, but its category must move too
	// or it can intercept a hit on a bar passing through the vacant slot.
	if m.revision == old.revision && (q >= 1 || len(old.fromBands) == 0) {
		return
	}
	m.fromBands = chartcore.ResizeSlice(m.fromBands, len(m.points))
	var index map[string]int
	if m.revision != old.revision {
		index = make(map[string]int, len(old.points))
		for i, p := range old.points {
			index[p.ID] = i
		}
	}
	for i, p := range m.points {
		from := i
		if index != nil {
			j, ok := index[p.ID]
			if !ok {
				m.fromBands[i] = m.band.Band(i)
				continue
			}
			from = j
		}
		m.fromBands[i] = old.bandAt(from, q)
	}
}

func (v *barMark) box(r ui.Rect, q, scale float32) ui.Rect {
	x, y := v.at(q)
	return uiRect(chartcore.BarMarkBox(coreRect(r), x, y, v.horizontal, scale))
}

func (m *barMarks) draw(positions *barPositions, p *ui.Painter, r ui.Rect, q float32, state *BarChartState, o BarChartOptions, highlight string, selected int, t *theme.Tokens) {
	s := &state.core.Trend
	seriesList := s.Series()
	m.seriesInk = chartcore.ResizeSlice(m.seriesInk, len(seriesList))
	for k := range seriesList {
		m.seriesInk[k] = paintutil.Color(p.Theme(), seriesColorAt(s, state.seriesColors, t, k))
	}
	hasNegColor := o.NegativeColor != (style.Color{})
	var negInk style.Color
	if hasNegColor {
		negInk = paintutil.Color(p.Theme(), o.NegativeColor)
	}
	scale := p.Scale()
	draw := func(v *barMark) {
		box := v.box(r, q, scale)
		if len(positions.moving) > 0 && !v.target && !v.hairline {
			positions.hits = append(positions.hits, paintedBar{box, v.index})
		}
		if v.target || v.hairline && ((v.horizontal && box.W < 1) || (!v.horizontal && box.H < 1)) {
			size := float32(1)
			if v.target {
				size = 2
			}
			if v.horizontal {
				box.X -= size / 2
				box.W = size
			} else {
				box.Y -= size / 2
				box.H = size
			}
			if v.target {
				snapScale := max(float32(1), scale)
				snap := func(x float32) float32 { return float32(math.Round(float64(x*snapScale))) / snapScale }
				if v.horizontal {
					box.X = snap(box.X)
					box.W = snap(size)
				} else {
					box.Y = snap(box.Y)
					box.H = snap(size)
				}
				p.Fill(box, t.Chart.Threshold, snap(size)/2)
				return
			}
			// A zero on the plot boundary must keep its full hairline inside the clip.
			if v.horizontal {
				box.X = max(r.X, min(box.X, r.X+r.W-box.W))
			} else {
				box.Y = max(r.Y, min(box.Y, r.Y+r.H-box.H))
			}
		}
		color := t.Chart.Grid
		dimSeries := false
		if !v.zero {
			ser := seriesList[v.series]
			color = m.seriesInk[v.series]
			if hasNegColor && ser.Values[v.index] < 0 {
				color = negInk
			}
			dimSeries = highlight != "" && highlight != ser.ID
		}
		color = themerecipe.ChartBarFill(t, color, dimSeries, selected >= 0 && selected != v.index)
		if v.zero {
			p.Fill(box, color, theme.RadiusPill)
			return
		}
		var radii [4]float32
		mask := v.corners
		for i, on := range [4]bool{mask.TopLeft, mask.TopRight, mask.BottomRight, mask.BottomLeft} {
			if on {
				radii[i] = t.Radius.Control
			}
		}
		p.FillRadii(box, radii, color)
	}

	// When multiple bars share a device pixel, paint the dimmed bars
	// first. Leave target indicators above both groups.
	layered := false
	if selected >= 0 || highlight != "" {
		extent := r.W
		if o.Horizontal {
			extent = r.H
		}
		span := m.band.Band(0)
		if o.Mode == BarGrouped {
			span = chartcore.GroupedCategorySpan(span, 0, s.VisibleCount())
		}
		layered = (span.Hi-span.Lo)*extent*scale < 1
	}
	dimmed := func(v *barMark) bool {
		return !v.target && (selected >= 0 && selected != v.index ||
			highlight != "" && !v.zero && seriesList[v.series].ID != highlight)
	}
	if layered {
		for i := range m.items {
			v := &m.items[i]
			if dimmed(v) {
				draw(v)
			}
		}
	}
	for i := range m.items {
		v := &m.items[i]
		if !layered || !dimmed(v) {
			draw(v)
		}
	}
}

// Retain the last painted category positions independently of the model pool.
// Only reorders and changes in category count require a linear hit test.
type barPositions struct {
	layout    uint64
	moving    []float32
	plot      ui.Rect
	scale     float32
	unordered bool
	hits      []paintedBar
}

type paintedBar struct {
	box   ui.Rect
	index int
}

func (b *barPositions) point(x, y float32) ui.Point {
	return ui.Point{X: b.plot.X + x, Y: b.plot.Y + y}
}

// Reordering can place several categories under one pointer. Keep the
// painted order, including the extra layer for emphasized dense bars.
func (b *barPositions) markHit(x, y float32) int {
	p := b.point(x, y)
	for i := len(b.hits) - 1; i >= 0; i-- {
		if b.hits[i].box.Contains(p) {
			return b.hits[i].index + 1
		}
	}
	return 0
}

func (b *barPositions) sample(m *barMarks, q float32, layout uint64, plot ui.Rect, scale float32) {
	b.plot, b.scale = plot, scale
	b.hits = b.hits[:0]
	if cap(b.hits) > 512 && len(m.items) < cap(b.hits)/4 {
		b.hits = nil
	}
	b.layout = layout
	b.moving = b.moving[:0]
	if cap(b.moving) > 512 && len(m.byCat) < cap(b.moving)/4 {
		b.moving = nil
	}
	if q < 1 && len(m.fromBands) != 0 {
		if cap(b.hits) < len(m.items) {
			b.hits = make([]paintedBar, 0, len(m.items))
		}
		b.moving = chartcore.ResizeSlice(b.moving, len(m.fromBands))
		for i := range b.moving {
			b.moving[i] = m.bandAt(i, q).Mid()
		}
	}
	b.unordered = !slices.IsSorted(b.moving)
}
