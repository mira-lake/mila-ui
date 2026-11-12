package mila

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

type linePaintPoint struct{ x, y float32 }
type linePaintSeries struct {
	color    ui.Color
	hidden   bool
	id       string
	from, to []linePaintPoint
	xs, ys   []float32
	path     ui.Path
}

// Paint-only finite motion keeps the retained view at rest. The cache holds
// only the current snapshot's paths, never a history of samples or UI elements.
type lineChartPaint struct {
	revision uint64
	lo, hi   float64
	started  time.Time
	enter    bool
	ids      []string
	series   []linePaintSeries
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
	if math.IsNaN(float64(a.y)) || math.IsNaN(float64(b.y)) {
		return b
	}
	return linePaintPoint{a.x + (b.x-a.x)*q, a.y + (b.y-a.y)*q}
}

func (m *lineChartPaint) prepare(now time.Time, s *LineChartState, xs []float32, y chart.Linear, reduced bool) {
	if m.revision != s.revision || m.lo != y.Lo || m.hi != y.Hi {
		old := make(map[string]map[string]linePaintPoint, len(m.series))
		q := m.progress(now)
		for _, series := range m.series {
			points := make(map[string]linePaintPoint, len(m.ids))
			for i, id := range m.ids {
				points[id] = lineMix(series.from[i], series.to[i], q)
			}
			old[series.id] = points
		}
		m.enter = m.revision == 0
		m.revision, m.lo, m.hi, m.started = s.revision, y.Lo, y.Hi, now
		m.ids = make([]string, len(xs))
		for i, point := range s.data.Points {
			m.ids[i] = point.ID
		}
		m.series = make([]linePaintSeries, len(s.data.Series))
		for k, series := range s.data.Series {
			v := linePaintSeries{id: series.ID, from: make([]linePaintPoint, len(xs)), to: make([]linePaintPoint, len(xs)), xs: make([]float32, len(xs)), ys: make([]float32, len(xs))}
			for i, value := range series.Values {
				target := linePaintPoint{xs[i], y.At(value)}
				v.from[i], v.to[i] = target, target
				if previous, ok := old[series.ID][m.ids[i]]; ok {
					v.from[i] = previous
				}
			}
			m.series[k] = v
		}
	}
	if reduced {
		m.started = time.Time{}
	}
}

func (m *lineChartPaint) draw(p *ui.Painter, r ui.Rect, o LineChartOptions, highlight string, selected int, reduced bool, t *ui.Theme) {
	q := m.progress(p.Now())
	if reduced {
		q = 1
	}
	paint := func() {
		if selected >= 0 && selected < len(m.ids) {
			x := chart.X(r, m.series[0].to[selected].x)
			p.Line(x, r.Y, x, r.Y+r.H, 1, t.TextMuted.Alpha(.45))
		}
		for k := range m.series {
			v := &m.series[k]
			if v.hidden {
				continue
			}
			color := v.color
			if highlight != "" && highlight != v.id {
				color = color.Alpha(.2)
			}
			for i := range v.to {
				point := lineMix(v.from[i], v.to[i], q)
				v.xs[i], v.ys[i] = point.x, point.y
			}
			p.StrokePath(chart.LineInto(&v.path, r, v.xs, v.ys, o.Curve), 2, color)
			for i := range v.xs {
				if math.IsNaN(float64(v.ys[i])) {
					continue
				}
				isolated := (i == 0 || math.IsNaN(float64(v.ys[i-1]))) && (i == len(v.ys)-1 || math.IsNaN(float64(v.ys[i+1])))
				if o.ShowPoints || isolated || i == selected {
					size := float32(5)
					if i == selected {
						size = 8
					}
					x, y := chart.X(r, v.xs[i]), chart.Y(r, v.ys[i])
					p.Fill(ui.Rect{X: x - size/2, Y: y - size/2, W: size, H: size}, color, size/2)
				}
			}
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
