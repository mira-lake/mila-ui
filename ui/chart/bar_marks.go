package chart

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type barMark struct {
	label, targetID                    string
	index, series                      int
	category, numeric                  chartcore.Span
	x, y, fromX, fromY                 chartcore.Span
	horizontal, hairline, zero, target bool
	corners                            chartcore.BarCornerMask
}

// barHitMark stores the per-category hit-testable subset of a non-target,
// non-zero bar mark so hover hit-testing resolves by category index in O(series).
type barHitMark struct {
	series   int
	category chartcore.Span
	numeric  chartcore.Span
	hairline bool
}

type barMarks struct {
	keys    []string
	byKey   map[string]barMark
	byCat   [][]barHitMark
	tops    []chartcore.BarFootprint
	started time.Time
}

func (m *barMarks) add(key string, v barMark) {
	v.x, v.y = chartcore.ProjectBarMarkSpans(v.category, v.numeric, v.horizontal)
	v.fromX, v.fromY = v.x, v.y
	m.keys = append(m.keys, key)
	m.byKey[key] = v
	if !v.zero && !v.target && v.index >= 0 && v.index < len(m.byCat) {
		m.byCat[v.index] = append(m.byCat[v.index], barHitMark{
			series:   v.series,
			category: v.category,
			numeric:  v.numeric,
			hairline: v.hairline,
		})
	}
}

// hitSeries resolves the emphasized series ID for category index catIdx at
// local pointer coordinates (x, y), scanning only marks belonging to catIdx
// in reverse draw order so overlapping marks keep exact top-most precedence.
func (m *barMarks) hitSeries(catIdx int, x, y, w, h float32, horizontal bool, series []chartcore.TrendSeries) string {
	if m == nil || catIdx < 0 || catIdx >= len(m.byCat) || w <= 0 || h <= 0 {
		return ""
	}
	hits := m.byCat[catIdx]
	if len(hits) == 0 {
		return ""
	}
	cat, val := chartcore.BarPointerCoords(x, y, w, h, horizontal)
	for j := len(hits) - 1; j >= 0; j-- {
		hm := hits[j]
		if chartcore.HitTestBarMark(cat, val, hm.category, hm.numeric, hm.hairline) {
			if hm.series >= 0 && hm.series < len(series) {
				return series[hm.series].ID
			}
		}
	}
	return ""
}

func (state *BarChartState) makeMarks(d *barModel, o BarChartOptions, format func(float64) string, segLayout *chartcore.BarSegmentedLayout) *barMarks {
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
	zeroOutside := value.At(0) < 0 || value.At(0) > 1
	result := &barMarks{
		byKey: make(map[string]barMark),
		byCat: make([][]barHitMark, len(points)),
	}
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
					barTops[i].YHi = max(barTops[i].YHi, numeric.Hi)
				}
			} else {
				lo, hi := g.Low[k][i], g.High[k][i]
				if !kernelbase.IsFinite64(lo) || !kernelbase.IsFinite64(hi) {
					continue
				}
				numeric = value.Span(lo, hi)
				// Clip numeric geometry before construction; inspection keeps raw values.
				numeric.Lo = kernelbase.Clamp01(numeric.Lo)
				numeric.Hi = kernelbase.Clamp01(numeric.Hi)
				if trackFootprints {
					barTops[i].YHi = max(barTops[i].YHi, numeric.Hi)
				}
				if series.Values[i] == 0 && zeroOutside {
					continue
				}
				isZeroHairline = hi == lo && series.Values[i] == 0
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
			at := value.At(target.Value)
			if at >= 0 && at <= 1 {
				result.add("bar-target-"+keyutil.KeyPart(p.ID), barMark{targetID: p.ID, index: i, category: band.Band(i), numeric: chartcore.Span{Lo: at, Hi: at}, horizontal: o.Horizontal, target: true})
			}
		}
	}
	return result
}

func (v barMark) placement() style.Attr {
	base := chart.RectStyle(uiSpan(v.x), uiSpan(v.y))
	if !v.target && !v.hairline {
		return base
	}
	size := float32(1)
	if v.target {
		size = 2
	}
	if v.horizontal {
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
	lerp := func(a, b chartcore.Span) chartcore.Span {
		return chartcore.Span{Lo: a.Lo + (b.Lo-a.Lo)*q, Hi: a.Hi + (b.Hi-a.Hi)*q}
	}
	return lerp(v.fromX, v.x), lerp(v.fromY, v.y)
}

func (m *barMarks) transition(old *barMarks, now time.Time) {
	m.started = now
	q := old.progress(now)
	for key, v := range m.byKey {
		if prev, ok := old.byKey[key]; ok {
			v.fromX, v.fromY = prev.at(q)
			m.byKey[key] = v
		}
	}
}

func (m *barMarks) draw(p *ui.Painter, r ui.Rect, q float32, state *BarChartState, o BarChartOptions, highlight string, selected int, t *theme.Tokens) {
	s := &state.core.Trend
	for _, key := range m.keys {
		v := m.byKey[key]
		x, y := v.at(q)
		box := ui.Rect{X: chart.X(r, min(x.Lo, x.Hi)), Y: chart.Y(r, max(y.Lo, y.Hi)), W: r.W * (max(x.Lo, x.Hi) - min(x.Lo, x.Hi)), H: r.H * (max(y.Lo, y.Hi) - min(y.Lo, y.Hi))}
		if v.target || v.hairline {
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
				scale := max(float32(1), p.Scale())
				snap := func(x float32) float32 { return float32(math.Round(float64(x*scale))) / scale }
				if v.horizontal {
					box.X = snap(box.X)
					box.W = snap(size)
				} else {
					box.Y = snap(box.Y)
					box.H = snap(size)
				}
				p.Fill(box, t.Chart.Threshold, snap(size)/2)
				continue
			}
			// A zero on the plot boundary must keep its full hairline inside the clip.
			if v.horizontal {
				box.X = max(r.X, min(box.X, r.X+r.W-box.W))
			} else {
				box.Y = max(r.Y, min(box.Y, r.Y+r.H-box.H))
			}
		}
		color := t.Chart.Grid
		if !v.zero {
			ser := s.Series()[v.series]
			color = paintutil.Color(p.Theme(), barSeriesColor(s, state.seriesColors, *t, v.series, ser.Values[v.index], o.NegativeColor))
			if highlight != "" && highlight != ser.ID {
				color = color.Mix(t.Surface.Canvas, .78)
			}
		}
		if selected >= 0 && selected != v.index {
			color = color.Mix(t.Surface.Canvas, .24)
		}
		if v.zero {
			p.Fill(box, color, theme.RadiusPill)
			continue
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
}
