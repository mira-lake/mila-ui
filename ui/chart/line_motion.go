package chart

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const lineDimAmount = .75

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
	ids        []string
	series     []linePaintSeries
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
		old := make(map[string]map[string]linePaintPoint, len(m.series))
		q := m.progress(now)
		for k := range m.series {
			series := &m.series[k]
			points := make(map[string]linePaintPoint, len(m.ids))
			for i, id := range m.ids {
				points[id] = lineMix(series.from[i], series.to[i], q)
			}
			old[series.id] = points
		}
		m.enter = m.revision == 0
		m.owner, m.kind, m.visibility = s, kind, visibility
		m.revision, m.lo, m.hi, m.started = s.revision, y.Lo, y.Hi, now
		m.ids = make([]string, len(xs))
		for i, point := range s.data.Points {
			m.ids[i] = point.ID
		}
		m.series = make([]linePaintSeries, len(s.data.Series))
		for k, series := range s.data.Series {
			v := linePaintSeries{id: series.ID, from: make([]linePaintPoint, len(xs)), to: make([]linePaintPoint, len(xs)), xs: make([]float32, len(xs)), ys: make([]float32, len(xs))}
			if geometry != nil {
				v.lows = make([]float32, len(xs))
			}
			for i, value := range series.Values {
				var base *float64
				if geometry != nil {
					value, base = geometry.high[k][i], &geometry.low[k][i]
				}
				target := projectTrendPoint(xs[i], value, base, y)
				v.from[i], v.to[i] = target, target
				if previous, ok := old[series.ID][m.ids[i]]; ok {
					v.from[i] = previous
				}
				if v.wide == nil && (v.from[i].outside != nil || target.outside != nil) {
					v.wide = make([]*wideOrdinates, len(xs))
				}
			}
			m.series[k] = v
		}
	}
	if reduced {
		m.started = time.Time{}
	}
}

func (m *lineChartPaint) draw(p *ui.Painter, r ui.Rect, o LineChartOptions, area *AreaChartOptions, highlight string, selected int, reduced bool, t theme.Tokens) {
	q := m.progress(p.Now())
	if reduced {
		q = 1
	}
	// MyGo snaps path masks to quarter pixels and accepts spans up to
	// 2^22 device pixels. A radius of 2^20 retains sub-quarter-pixel
	// precision and leaves room for both tails and the boundary stroke.
	limit := float32(1<<20) / (p.Scale() * r.H)
	paint := func() {
		for k := range m.series {
			v := &m.series[k]
			if v.hidden {
				continue
			}
			rebuild := q < 1 || !v.pathSettled || v.pathRect != r || v.pathCurve != o.Curve || v.pathScale != p.Scale()
			clip := false
			for i := range v.to {
				point := lineMix(v.from[i], v.to[i], q)
				v.xs[i], v.ys[i] = point.x, point.y
				if v.lows != nil {
					v.lows[i] = point.base
				}
				if rebuild {
					if v.wide != nil {
						v.wide[i] = point.outside
					}
					clip = clip || point.y < .5-limit || point.y > .5+limit ||
						(v.lows != nil && (point.base < .5-limit || point.base > .5+limit))
				}
			}
			if rebuild {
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
			}
		}
		// Fill all layers first, so overlapping areas never recolor another
		// series' boundary or selected marker.
		if area != nil {
			for k := range m.series {
				v := &m.series[k]
				if v.hidden {
					continue
				}
				dimmed := highlight != "" && highlight != v.id
				if area.Gradient {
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
		if selected >= 0 && selected < len(m.ids) {
			x := chart.X(r, m.series[0].to[selected].x)
			drawDashedVLine(p, x, r.Y, r.Y+r.H, 1, 3, 3, t.Chart.Cursor)
		}
		for k := range m.series {
			v := &m.series[k]
			if v.hidden {
				continue
			}
			color := v.color
			strokeW := float32(2.25)
			if highlight != "" {
				if highlight == v.id {
					strokeW = 2.6
				} else {
					color = color.Mix(t.Surface.Canvas, lineDimAmount)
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
		p.AnimationFrame()
	}
}

func (m *lineChartPaint) drawMarkers(p *ui.Painter, r ui.Rect, o LineChartOptions, highlight string, selected int, reduced bool, t theme.Tokens) {
	q := m.progress(p.Now())
	if reduced {
		q = 1
	}
	ringColor := t.Surface.Canvas
	clip := ui.Rect{X: r.X - 8, Y: r.Y - 8, W: r.W + 16, H: r.H + 16}
	if m.enter && q < 1 {
		clip.W = r.W*q + 16
	}
	p.Clip(clip, 0, func() {
		for k := range m.series {
			v := &m.series[k]
			if v.hidden {
				continue
			}
			color := v.color
			if highlight != "" && highlight != v.id {
				color = color.Mix(t.Surface.Canvas, lineDimAmount)
			}
			for i := range v.xs {
				if math.IsNaN(float64(v.ys[i])) || v.ys[i] < 0 || v.ys[i] > 1 {
					continue
				}
				isolated := (i == 0 || math.IsNaN(float64(v.ys[i-1]))) && (i == len(v.ys)-1 || math.IsNaN(float64(v.ys[i+1])))
				x, y := chart.X(r, v.xs[i]), chart.Y(r, v.ys[i])
				if i == selected {
					p.Fill(ui.Rect{X: x - 7, Y: y - 7, W: 14, H: 14}, v.tone.SurfacePressed, 7)
					p.Fill(ui.Rect{X: x - 4.5, Y: y - 4.5, W: 9, H: 9}, ringColor, 4.5)
					p.Fill(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, color, 2.75)
				} else if o.ShowPoints || isolated {
					p.Fill(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, ringColor, 3.5)
					p.Fill(ui.Rect{X: x - 2.25, Y: y - 2.25, W: 4.5, H: 4.5}, color, 2.25)
				}
			}
		}
	})
}
