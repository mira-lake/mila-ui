package chart

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	lineDimAmount      = .75
	lineDimAmountBlack = .48
)

func lineDimFactor(black bool) float32 {
	if black {
		return lineDimAmountBlack
	}
	return lineDimAmount
}

type linePaintPoint struct {
	x, y, base float32
	outside    *wideOrdinates
}
type linePaintSeries struct {
	color                       ui.Color
	tone                        theme.Tone
	hidden                      bool
	id                          string
	from, to                    []linePaintPoint
	xs, ys                      []float32
	isolated                    []int
	lows                        []float32
	wide                        []*wideOrdinates
	gradientTop, gradientBottom float32
	fill                        *ui.Path
	path                        ui.Path
	pathRect                    ui.Rect
	pathCurve                   chart.Curve
	pathScale                   float32
	pathSettled                 bool
}

// Paint-only finite motion keeps the retained view at rest. The cache holds
// only the current snapshot's paths, never a history of samples or UI elements.
type lineChartPaint struct {
	owner      *LineChartState
	revision   uint64
	visibility uint64
	kind       uint8
	lo, hi     float64
	started    time.Time
	enter      bool
	series     []*linePaintSeries
	pointIndex map[string]int
	oldSeries  map[string]*linePaintSeries
	previous   []linePaintPoint
}

const lineMotionDuration = 280 * time.Millisecond

func (m *lineChartPaint) progress(now time.Time) float32 {
	if m.started.IsZero() {
		return 1
	}
	p := min(1, max(0, float32(now.Sub(m.started))/float32(lineMotionDuration)))
	return 1 - (1-p)*(1-p)*(1-p)
}

func lineMix(a, b linePaintPoint, q float32) linePaintPoint {
	// A large outgoing ordinate can round away a much smaller target.
	if q == 1 || math.IsNaN(float64(a.y)) || math.IsNaN(float64(b.y)) {
		return b
	}
	if a.outside != nil || b.outside != nil {
		withBase := (a.outside != nil && a.outside.base != nil) || (b.outside != nil && b.outside.base != nil)
		return mixWidePoint(a, b, q, withBase)
	}
	return linePaintPoint{x: a.x + (b.x-a.x)*q, y: a.y + (b.y-a.y)*q, base: a.base + (b.base-a.base)*q}
}

func (m *lineChartPaint) prepare(now time.Time, s *LineChartState, xs []float32, y chart.Linear, reduced bool, geometry *areaChartGeometry) {
	kind, visibility := uint8(0), uint64(0)
	if geometry != nil {
		kind = uint8(geometry.mode) + 1
		visibility = geometry.visibility
	}
	if m.owner != s || (geometry == nil) != (m.kind == 0) {
		// A new state or a switch between a line and a filled band
		// starts its own motion, even when the point IDs match.
		*m = lineChartPaint{}
	}
	// Equal revisions can belong to different host states at the same plot.
	if m.owner != s || m.kind != kind || m.visibility != visibility || m.revision != s.revision || m.lo != y.Lo || m.hi != y.Hi {
		q := m.progress(now)
		m.enter = m.revision == 0
		m.owner, m.kind, m.visibility = s, kind, visibility
		m.revision, m.lo, m.hi, m.started = s.revision, y.Lo, y.Hi, now
		m.retarget(s.data, xs, y, geometry, q, reduced)
	}
	if reduced {
		m.started = time.Time{}
	}
}

// Retain each series' buffers by ID. All rows share the same point order,
// so one index and one row of scratch suffice even when both axes reorder.
func (m *lineChartPaint) retarget(data LineChartSnapshot, xs []float32, y chart.Linear, geometry *areaChartGeometry, q float32, reduced bool) {
	if m.oldSeries == nil {
		m.oldSeries = make(map[string]*linePaintSeries, len(data.Series))
		m.pointIndex = make(map[string]int, len(xs))
	}
	for _, v := range m.series {
		m.oldSeries[v.id] = v
	}
	m.series = resizeSamples(m.series, len(data.Series))
	for k, series := range data.Series {
		v := m.oldSeries[series.ID]
		var previous []linePaintPoint
		if v == nil {
			v = &linePaintSeries{id: series.ID}
		} else if !reduced {
			m.previous = resizeSamples(m.previous, len(v.to))
			previous = m.previous
			for i := range v.to {
				previous[i] = lineMix(v.from[i], v.to[i], q)
			}
		}
		m.series[k] = v
		v.reset(len(xs), geometry != nil)
		wide := false
		for i, value := range series.Values {
			var base *float64
			if geometry != nil {
				value, base = geometry.high[k][i], &geometry.low[k][i]
			}
			target := projectTrendPoint(xs[i], value, base, y)
			from := target
			if len(previous) != 0 {
				if j, ok := m.pointIndex[data.Points[i].ID]; ok {
					from = previous[j]
				}
			}
			v.from[i], v.to[i] = from, target
			wide = wide || from.outside != nil || target.outside != nil
		}
		if wide {
			v.wide = resizeSamples(v.wide, len(xs))
			clear(v.wide)
		} else {
			v.wide = nil
		}
	}
	clear(m.previous)
	m.previous = m.previous[:0]
	clear(m.oldSeries)
	clear(m.pointIndex)
	for i, point := range data.Points {
		m.pointIndex[point.ID] = i
	}
}

func (v *linePaintSeries) reset(n int, area bool) {
	v.from = resizeSamples(v.from, n)
	v.to = resizeSamples(v.to, n)
	v.xs = resizeSamples(v.xs, n)
	v.ys = resizeSamples(v.ys, n)
	if area {
		v.lows = resizeSamples(v.lows, n)
	}
	v.fill, v.pathSettled = nil, false
}

func (m *lineChartPaint) draw(p *ui.Painter, pace motion.FramePace, r ui.Rect, o LineChartOptions, area *AreaChartOptions, highlight string, selected int, cursorColor, canvasColor, baselineColor ui.Color, black bool, drawZero bool, zeroAt float32, crosshairThresholds []trendThreshold) {
	q := m.progress(p.Now())
	// MyGo snaps path masks to quarter pixels and accepts spans up to
	// 2^22 device pixels. A radius of 2^20 retains sub-quarter-pixel
	// precision and leaves room for both tails and the boundary stroke.
	limit := float32(1<<20) / (p.Scale() * r.H)
	paint := func() {
		for _, v := range m.series {
			if v.hidden {
				continue
			}
			if q == 1 && v.pathSettled && v.pathRect == r && v.pathCurve == o.Curve && v.pathScale == p.Scale() {
				continue
			}
			clip := false
			for i := range v.to {
				point := lineMix(v.from[i], v.to[i], q)
				v.xs[i], v.ys[i] = point.x, point.y
				if v.lows != nil {
					v.lows[i] = point.base
				}
				if v.wide != nil {
					v.wide[i] = point.outside
				}
				clip = clip || point.y < .5-limit || point.y > .5+limit ||
					(v.lows != nil && (point.base < .5-limit || point.base > .5+limit))
			}
			if clip {
				v.clipPaths(r, o.Curve, p.Scale())
			} else {
				if area != nil {
					v.fill = chart.Area(r, v.xs, v.lows, v.ys, o.Curve)
					v.gradientTop, v.gradientBottom = 0, 1
				}
				chart.LineInto(&v.path, r, v.xs, v.ys, o.Curve)
			}
			v.pathRect, v.pathCurve, v.pathScale, v.pathSettled = r, o.Curve, p.Scale(), q == 1
			if v.pathSettled {
				v.isolated = v.isolated[:0]
				for i, y := range v.ys {
					if y >= 0 && y <= 1 && v.isolatedAt(i) {
						v.isolated = append(v.isolated, i)
					}
				}
			}
		}
		// Fill all layers first, so overlapping areas never recolor another
		// series' boundary or selected marker.
		if area != nil {
			oledOverlay := black && area.Mode == AreaOverlay
			visibleSeries := 0
			if oledOverlay {
				for _, v := range m.series {
					if !v.hidden {
						visibleSeries++
					}
				}
			}
			for _, v := range m.series {
				if v.hidden {
					continue
				}
				dimmed := highlight != "" && highlight != v.id
				if oledOverlay {
					from := v.tone.Border.Mix(v.tone.SurfacePressed, .35)
					if area.Gradient {
						from = v.tone.Border
					}
					if visibleSeries > 1 {
						from = v.tone.SurfacePressed.Mix(v.tone.Border, .25)
					}
					if dimmed {
						from = v.tone.Surface
					}
					to := ui.Transparent
					if v.gradientTop != 0 || v.gradientBottom != 1 {
						from, to = from.MixOklab(to, v.gradientTop), from.MixOklab(to, v.gradientBottom)
					}
					p.FillPathGradient(v.fill, ui.LinearGradient{
						Angle: 180,
						From:  from,
						To:    to,
					})
				} else if area.Gradient {
					from, to := v.tone.SurfacePressed, v.tone.Surface
					if area.Mode != AreaOverlay {
						from, to = v.tone.SurfacePressed, v.tone.SurfaceHover
					}
					if dimmed {
						from, to = v.tone.Surface, ui.Transparent
					}
					if v.gradientTop != 0 || v.gradientBottom != 1 {
						from, to = from.MixOklab(to, v.gradientTop), from.MixOklab(to, v.gradientBottom)
					}
					p.FillPathGradient(v.fill, ui.LinearGradient{
						Angle: 180,
						From:  from,
						To:    to,
					})
				} else {
					fill := v.tone.SurfaceHover
					if area.Mode != AreaOverlay {
						fill = v.tone.SurfacePressed
					}
					if dimmed {
						fill = v.tone.Surface
					}
					p.FillPath(v.fill, fill)
				}
			}
		}
		if area != nil && drawZero {
			zy := min(r.Y+r.H-0.5, max(r.Y+0.5, chart.Y(r, zeroAt)))
			p.Line(r.X, zy, r.X+r.W, zy, 1, baselineColor)
		}
		if selected >= 0 && len(m.series) > 0 && selected < len(m.series[0].to) {
			x := chart.X(r, m.series[0].to[selected].x)
			drawDashedVLineAvoiding(p, x, r, 1, 3, 3, cursorColor, crosshairThresholds)
		}
		dimAmount := lineDimFactor(black)
		for _, v := range m.series {
			if v.hidden {
				continue
			}
			color := v.color
			strokeW := float32(2.25)
			if highlight != "" {
				if highlight == v.id {
					strokeW = 2.6
				} else {
					color = color.Mix(canvasColor, dimAmount)
					strokeW = 1.75
				}
			}
			p.StrokePath(&v.path, strokeW, color)
		}
	}
	if m.enter && q < 1 {
		clip := r
		clip.W *= q
		p.Clip(clip, 0, paint)
	} else {
		paint()
	}
	if q < 1 {
		motion.RequestFrame(p, pace)
	}
}

func lineMarkerBounds(r ui.Rect) ui.Rect {
	if r.W <= 0 || r.H <= 0 {
		return ui.Rect{}
	}
	return ui.Rect{X: r.X - 8, Y: r.Y - 8, W: r.W + 16, H: r.H + 16}
}

func drawDashedVLineAvoiding(p *ui.Painter, x float32, r ui.Rect, width, dash, gap float32, c ui.Color, thresholds []trendThreshold) {
	if len(thresholds) == 0 {
		drawDashedVLine(p, x, r.Y, r.Y+r.H, width, dash, gap, c)
		return
	}
	const pad = float32(2)
	cur := r.Y
	y1 := r.Y + r.H
	for _, b := range thresholds {
		if b.width <= 0 || b.height <= 0 {
			continue
		}
		bx := r.X + r.W - thresholdInset - b.width
		if x < bx-pad || x > bx+b.width+pad {
			continue
		}
		by := r.Y + b.top
		segEnd := min(y1, by-pad)
		if segEnd > cur {
			drawDashedVLine(p, x, cur, segEnd, width, dash, gap, c)
		}
		cur = max(cur, by+b.height+pad)
	}
	if y1 > cur {
		drawDashedVLine(p, x, cur, y1, width, dash, gap, c)
	}
}

func (m *lineChartPaint) drawMarkers(p *ui.Painter, r ui.Rect, o LineChartOptions, highlight string, selected int, canvasColor ui.Color, black bool) {
	q := m.progress(p.Now())
	clip := lineMarkerBounds(r)
	if m.enter && q < 1 {
		clip.W -= r.W * (1 - q)
	}
	dimAmount := lineDimFactor(black)
	p.Clip(clip, 0, func() {
		for _, v := range m.series {
			if v.hidden {
				continue
			}
			color := v.color
			if highlight != "" && highlight != v.id {
				color = color.Mix(canvasColor, dimAmount)
			}
			draw := func(i int) {
				x, y := chart.X(r, v.xs[i]), chart.Y(r, v.ys[i])
				if i == selected {
					p.Fill(ui.Rect{X: x - 7, Y: y - 7, W: 14, H: 14}, v.tone.SurfacePressed, 7)
					p.Fill(ui.Rect{X: x - 4.5, Y: y - 4.5, W: 9, H: 9}, canvasColor, 4.5)
					p.Fill(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, color, 2.75)
				} else {
					p.Fill(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, canvasColor, 3.5)
					p.Fill(ui.Rect{X: x - 2.25, Y: y - 2.25, W: 4.5, H: 4.5}, color, 2.25)
				}
			}
			if q == 1 && v.pathSettled && !o.ShowPoints {
				// Interleave the selected marker in point order, including
				// when it is itself an isolated point.
				next := selected
				for _, i := range v.isolated {
					if next >= 0 && next < i {
						if v.markerVisible(next) {
							draw(next)
						}
						next = -1
					} else if next == i {
						next = -1
					}
					draw(i)
				}
				if v.markerVisible(next) {
					draw(next)
				}
				continue
			}
			for i := range v.xs {
				if v.markerVisible(i) && (i == selected || o.ShowPoints || v.isolatedAt(i)) {
					draw(i)
				}
			}
		}
	})
}

func (v *linePaintSeries) markerVisible(i int) bool {
	return i >= 0 && i < len(v.ys) && v.ys[i] >= 0 && v.ys[i] <= 1
}

func (v *linePaintSeries) isolatedAt(i int) bool {
	return (i == 0 || math.IsNaN(float64(v.ys[i-1]))) &&
		(i == len(v.ys)-1 || math.IsNaN(float64(v.ys[i+1])))
}
