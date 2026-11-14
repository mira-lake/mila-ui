package chart

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

const (
	sparklineMotionDuration = 240 * time.Millisecond
	sparklineCursorDuration = 120 * time.Millisecond
)

type sparklinePaint struct {
	revision  uint64
	kind      uint8
	lo, hi    float64
	base      float32
	started   time.Time
	paintedAt time.Time
	enter     bool
	ids       []string
	raw       []float64
	from, to  []linePaintPoint
	xs, ys    []float32
	lows      []float32
	path      ui.Path

	cursorIndex            int
	cursorFromX, cursorToX float32
	cursorFromY, cursorToY float32
	cursorMissing          bool
	cursorStarted          time.Time
}

func newSparklinePaint() sparklinePaint {
	return sparklinePaint{cursorIndex: -1}
}

func sparklineEaseOut(started time.Time, now time.Time, d time.Duration) float32 {
	if started.IsZero() || d <= 0 {
		return 1
	}
	p := min(1, max(0, float32(now.Sub(started))/float32(d)))
	return 1 - (1-p)*(1-p)*(1-p)
}

func sparklineSampleAtX(pts []linePaintPoint, x float32) (y, base float32) {
	n := len(pts)
	if n == 0 {
		return 0.5, 0
	}
	if x <= pts[0].x || n == 1 {
		return pts[0].y, pts[0].base
	}
	if x >= pts[n-1].x {
		return pts[n-1].y, pts[n-1].base
	}
	for i := 1; i < n; i++ {
		if x <= pts[i].x {
			dx := pts[i].x - pts[i-1].x
			if dx <= 1e-6 {
				return pts[i].y, pts[i].base
			}
			t := (x - pts[i-1].x) / dx
			return pts[i-1].y + (pts[i].y-pts[i-1].y)*t, pts[i-1].base + (pts[i].base-pts[i-1].base)*t
		}
	}
	return pts[n-1].y, pts[n-1].base
}

func (m *sparklinePaint) prepare(now time.Time, s *SparklineState, xs []float32, y chart.Linear, base float32, kind SparklineKind, reduced bool) {
	k := uint8(kind)
	if m.revision != s.revision || m.kind != k || m.lo != y.Lo || m.hi != y.Hi || m.base != base {
		sampleAt := now
		if !m.paintedAt.IsZero() && !m.started.IsZero() && !m.paintedAt.Before(m.started) && m.paintedAt.Before(now) {
			sampleAt = m.paintedAt
		}
		dq := sparklineEaseOut(m.started, sampleAt, sparklineMotionDuration)
		old := make(map[string]linePaintPoint, len(m.ids))
		oldFinite := make([]linePaintPoint, 0, len(m.ids))
		for i, id := range m.ids {
			pt := lineMix(m.from[i], m.to[i], dq)
			old[id] = pt
			if !math.IsNaN(float64(pt.y)) {
				oldFinite = append(oldFinite, pt)
			}
		}

		matched := 0
		for _, p := range s.points {
			if _, ok := old[p.ID]; ok {
				matched++
			}
		}

		isFirst := m.revision == 0
		m.enter = isFirst
		m.revision, m.kind, m.lo, m.hi, m.base = s.revision, k, y.Lo, y.Hi, base
		m.started = now

		n := len(xs)
		slotStep := float32(0)
		if n > 1 {
			slotStep = 1.0 / float32(n-1)
		}
		m.ids = make([]string, n)
		m.raw = make([]float64, n)
		m.from = make([]linePaintPoint, n)
		m.to = make([]linePaintPoint, n)
		m.xs = make([]float32, n)
		m.ys = make([]float32, n)
		m.lows = make([]float32, n)

		for i, p := range s.points {
			m.ids[i] = p.ID
			m.raw[i] = p.Value
			target := linePaintPoint{x: xs[i], y: float32(math.NaN()), base: base}
			if !math.IsNaN(p.Value) {
				target.y = max(-0.25, min(1.25, y.At(p.Value)))
			}
			m.to[i] = target

			switch {
			case isFirst:
				if kind == SparklineBar && !math.IsNaN(p.Value) {
					m.from[i] = linePaintPoint{x: target.x, y: base, base: base}
				} else {
					m.from[i] = target
				}
			case math.IsNaN(p.Value):
				m.from[i] = target
			default:
				if prev, ok := old[p.ID]; ok {
					m.from[i] = prev
				} else if matched > 0 && len(oldFinite) > 0 {
					entryX := min(1.06, target.x+slotStep*0.65)
					if kind == SparklineBar {
						m.from[i] = linePaintPoint{x: entryX, y: base, base: base}
					} else {
						tail := oldFinite[len(oldFinite)-1]
						m.from[i] = linePaintPoint{x: entryX, y: tail.y, base: base}
					}
				} else if len(oldFinite) > 0 {
					sy, sbase := sparklineSampleAtX(oldFinite, target.x)
					if kind == SparklineBar {
						m.from[i] = linePaintPoint{x: target.x, y: sy, base: sbase}
					} else {
						m.from[i] = linePaintPoint{x: target.x, y: sy, base: base}
					}
				} else if kind == SparklineBar {
					m.from[i] = linePaintPoint{x: target.x, y: base, base: base}
				} else {
					m.from[i] = target
				}
			}
		}
	}
	if reduced {
		m.started = time.Time{}
	}
}

func (m *sparklinePaint) syncCursor(now time.Time, selected int, reduced bool) {
	if selected < 0 || selected >= len(m.to) {
		m.cursorIndex = -1
		m.cursorStarted = time.Time{}
		return
	}
	target := m.to[selected]
	missing := math.IsNaN(float64(target.y))
	ty := target.y
	if missing {
		ty = m.base
	}
	if m.cursorIndex < 0 || reduced {
		m.cursorFromX, m.cursorToX = target.x, target.x
		m.cursorFromY, m.cursorToY = ty, ty
		m.cursorStarted = time.Time{}
	} else if m.cursorIndex != selected || m.cursorToX != target.x || m.cursorToY != ty {
		cq := sparklineEaseOut(m.cursorStarted, now, sparklineCursorDuration)
		curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
		curY := m.cursorFromY + (m.cursorToY-m.cursorFromY)*cq
		if m.cursorMissing || missing {
			curY = ty
		}
		m.cursorFromX, m.cursorToX = curX, target.x
		m.cursorFromY, m.cursorToY = curY, ty
		m.cursorStarted = now
	}
	m.cursorIndex = selected
	m.cursorMissing = missing
}

func (m *sparklinePaint) draw(p *ui.Painter, r ui.Rect, o SparklineOptions, curve chart.Curve, primary, negColor ui.Color, selected int, hasDiverging bool, reduced bool, t *ui.Theme) {
	if r.W < 1 || r.H < 1 {
		return
	}
	now := p.Now()
	m.paintedAt = now
	dq := sparklineEaseOut(m.started, now, sparklineMotionDuration)
	cq := sparklineEaseOut(m.cursorStarted, now, sparklineCursorDuration)
	if reduced {
		dq, cq = 1, 1
	}

	p.Clip(r, 0, func() {
		if o.Kind == SparklineBar {
			m.drawBars(p, r, o, primary, negColor, selected, hasDiverging, dq, t)
		} else {
			m.drawLine(p, r, o, curve, primary, selected, hasDiverging, dq, cq, t)
		}
	})

	if !reduced && (dq < 1 || cq < 1) {
		p.AnimationFrame()
	}
}

func sparklinePlotRect(r ui.Rect, kind SparklineKind, inline bool) ui.Rect {
	var padX, padY float32
	if kind == SparklineBar {
		padX = min(1.5, r.W*0.08)
		padY = min(2.0, r.H*0.12)
	} else if inline || r.H <= 28 {
		padX = min(4.0, r.W*0.15)
		padY = min(3.8, r.H*0.18)
	} else {
		padX = min(6.0, r.W*0.15)
		padY = min(6.5, r.H*0.18)
	}
	return ui.Rect{
		X: r.X + padX,
		Y: r.Y + padY,
		W: max(0, r.W-2*padX),
		H: max(0, r.H-2*padY),
	}
}

func sparklineDashedLine(p *ui.Painter, x0, x1, y float32, c ui.Color) {
	for x := x0; x < x1; x += 7 {
		p.Line(x, y, min(x+3.5, x1), y, 1, c)
	}
}

func (m *sparklinePaint) drawLine(p *ui.Painter, r ui.Rect, o SparklineOptions, curve chart.Curve, color ui.Color, selected int, hasDiverging bool, dq, cq float32, t *ui.Theme) {
	plot := sparklinePlotRect(r, SparklineLine, o.Inline)
	if len(m.to) == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, t.Border.Alpha(0.45))
		return
	}
	if !o.Inline && r.H >= 20 {
		p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, t.Border.Alpha(0.36))
	}
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	if hasDiverging {
		zy := chart.Y(plot, m.base)
		p.Line(plot.X, zy, plot.X+plot.W, zy, 1, t.TextMuted.Alpha(0.30))
	}

	lastFinite := -1
	for i := range m.to {
		pt := lineMix(m.from[i], m.to[i], dq)
		m.xs[i], m.ys[i], m.lows[i] = pt.x, pt.y, pt.base
		if !math.IsNaN(float64(pt.y)) {
			lastFinite = i
		}
	}
	if lastFinite < 0 {
		// All observations are missing; show dashed baseline and optional missing cursor.
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 20 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, t.Border.Alpha(0.42))
		if selected >= 0 && selected < len(m.to) {
			curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
			cx := chart.X(plot, curX)
			cy := chart.Y(plot, m.base)
			p.Line(cx, r.Y, cx, r.Y+r.H, 1, t.TextMuted.Alpha(0.36))
			drawHollowDot(p, cx, cy, min(7.5, r.H*0.36), t.TextMuted.Alpha(0.8), t.Background)
		}
		return
	}

	strokeW := float32(2.15)
	if o.Inline || r.H <= 28 {
		strokeW = 1.85
	}

	paintCurve := func(factor float32) {
		if len(m.xs) == 1 {
			return
		}
		if o.Area {
			topAlpha := float32(0.14)
			if t.Dark {
				topAlpha = 0.16
			}
			areaPath := chart.Area(plot, m.xs, m.lows, m.ys, curve)
			p.FillPathGradient(areaPath, ui.LinearGradient{
				Angle: 180,
				From:  color.Alpha(topAlpha * factor),
				To:    color.Alpha(0),
			})
		}
		p.StrokePath(chart.LineInto(&m.path, plot, m.xs, m.ys, curve), strokeW, color.Alpha(factor))
		for i := range m.xs {
			if math.IsNaN(float64(m.ys[i])) {
				continue
			}
			isolated := (i == 0 || math.IsNaN(float64(m.ys[i-1]))) && (i == len(m.ys)-1 || math.IsNaN(float64(m.ys[i+1])))
			if isolated {
				d := min(float32(4.4), r.H*0.3)
				ix, iy := chart.X(plot, m.xs[i]), chart.Y(plot, m.ys[i])
				p.Fill(ui.Rect{X: ix - d/2, Y: iy - d/2, W: d, H: d}, color.Alpha(factor), d/2)
			}
		}
	}

	renderBody := func() {
		if len(m.xs) == 1 {
			// Single-sample series renders one honest centered mark, never a fake line.
			sx, sy := chart.X(plot, m.xs[0]), chart.Y(plot, m.ys[0])
			dot := min(float32(5.6), min(r.W, r.H)*0.42)
			if selected == 0 {
				p.Line(sx, r.Y, sx, r.Y+r.H, 1, t.TextMuted.Alpha(0.36))
				drawActiveDot(p, sx, sy, min(8.0, dot+2.2), color, t.Background)
			} else {
				drawRestingDot(p, sx, sy, dot, color, t.Background)
			}
			return
		}

		if selected >= 0 && selected < len(m.xs) {
			curX := m.cursorFromX + (m.cursorToX-m.cursorFromX)*cq
			curY := m.cursorFromY + (m.cursorToY-m.cursorFromY)*cq
			cx := chart.X(plot, curX)
			leftW := max(0, min(r.W, cx-r.X))
			rightW := max(0, r.W-leftW)
			if leftW > 0 {
				p.Clip(ui.Rect{X: r.X, Y: r.Y, W: leftW, H: r.H}, 0, func() { paintCurve(1) })
			}
			if rightW > 0 {
				p.Clip(ui.Rect{X: r.X + leftW, Y: r.Y, W: rightW, H: r.H}, 0, func() { paintCurve(0.28) })
			}
			p.Line(cx, r.Y, cx, r.Y+r.H, 1, t.TextMuted.Alpha(0.36))
			if m.cursorMissing {
				cy := chart.Y(plot, m.base)
				drawHollowDot(p, cx, cy, min(7.6, r.H*0.36), t.TextMuted.Alpha(0.82), t.Background)
			} else {
				cy := chart.Y(plot, curY)
				dot := float32(8.0)
				if o.Inline || r.H <= 28 {
					dot = min(6.0, r.H*0.34)
				}
				drawActiveDot(p, cx, cy, dot, color, t.Background)
			}
			return
		}

		paintCurve(1)
		if lastFinite >= 0 && r.W >= 36 && r.H >= 16 {
			lx, ly := chart.X(plot, m.xs[lastFinite]), chart.Y(plot, m.ys[lastFinite])
			dot := float32(4.4)
			if o.Inline || r.H <= 28 {
				dot = 3.6
			}
			drawRestingDot(p, lx, ly, dot, color, t.Background)
		}
	}

	if m.enter && dq < 1 {
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * dq, H: r.H}, 0, renderBody)
	} else {
		renderBody()
	}
}

func (m *sparklinePaint) drawBars(p *ui.Painter, r ui.Rect, o SparklineOptions, primary, negColor ui.Color, selected int, hasDiverging bool, dq float32, t *ui.Theme) {
	plot := sparklinePlotRect(r, SparklineBar, o.Inline)
	if plot.W <= 0 || plot.H <= 0 {
		return
	}
	n := len(m.to)
	if n == 0 {
		y := r.Y + r.H - 0.5
		if o.Inline || r.H < 32 {
			y = r.Y + r.H*0.5
		}
		sparklineDashedLine(p, r.X, r.X+r.W, y, t.Border.Alpha(0.45))
		return
	}
	baseY := chart.Y(plot, m.base)
	baseColor := t.Border.Alpha(0.50)
	if hasDiverging {
		baseColor = t.TextMuted.Alpha(0.28)
	}
	p.Line(plot.X, baseY, plot.X+plot.W, baseY, 1, baseColor)

	slotW := plot.W / float32(n)
	gap := min(4.0, max(1.2, slotW*0.26))
	if slotW <= 2.5 {
		gap = max(0.4, slotW*0.15)
	}
	barW := max(1.0, slotW-gap)
	if n == 1 {
		barW = min(14.0, plot.W*0.36)
	}

	for i := range m.to {
		pt := lineMix(m.from[i], m.to[i], dq)
		cx := chart.X(plot, pt.x)
		bx := cx - barW/2
		if selected == i {
			slotX := plot.X + float32(i)*slotW
			p.Fill(ui.Rect{X: slotX, Y: r.Y, W: slotW, H: r.H}, t.TextMuted.Alpha(0.08), 2.5)
		}
		raw := m.raw[i]
		if math.IsNaN(raw) || math.IsNaN(float64(pt.y)) {
			continue
		}

		barColor := primary
		if raw < 0 && negColor != (ui.Color{}) {
			barColor = negColor
		}
		alpha := float32(1)
		if selected >= 0 && selected != i {
			alpha = 0.42
		}

		if raw == 0 {
			// True zero renders a 1 DIP baseline hairline so zero never looks missing.
			p.Fill(ui.Rect{X: bx, Y: baseY - 0.5, W: barW, H: 1.2}, barColor.Alpha(0.75*alpha), 0.5)
			continue
		}

		yVal := chart.Y(plot, max(0, min(1, pt.y)))
		h := max(1.8, float32(math.Abs(float64(yVal-baseY))))
		top := baseY - h
		if raw < 0 {
			top = baseY
		}
		radius := min(2.6, min(barW*0.36, h*0.5))
		p.Fill(ui.Rect{X: bx, Y: top, W: barW, H: h}, barColor.Alpha(alpha), radius)
	}
}

func drawRestingDot(p *ui.Painter, x, y, d float32, color, bg ui.Color) {
	ring := d + 2.6
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawActiveDot(p *ui.Painter, x, y, d float32, color, bg ui.Color) {
	halo := d + 8.6
	ring := d + 3.8
	p.Fill(ui.Rect{X: x - halo/2, Y: y - halo/2, W: halo, H: halo}, color.Alpha(0.22), halo/2)
	p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, bg, ring/2)
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, color, d/2)
}

func drawHollowDot(p *ui.Painter, x, y, d float32, stroke, bg ui.Color) {
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, stroke, d/2)
	inner := max(1.5, d-2.4)
	p.Fill(ui.Rect{X: x - inner/2, Y: y - inner/2, W: inner, H: inner}, bg, inner/2)
}
