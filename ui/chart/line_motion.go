package chart

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const lineMotionDuration = 280 * time.Millisecond

type linePaintVisual struct {
	toneStamp uint64
	color     style.Color
	tone      theme.Tone
	fill      *ui.Path
	path      ui.Path
}

// Paint-only finite motion keeps the retained view at rest. The cache holds
// only the current snapshot's paths, never a history of samples or UI elements.
type lineChartPaint struct {
	grid           axisGrid
	core           chartcore.TrendMotionState
	layout         uint64
	painted        []float32
	unordered      bool
	visuals        []linePaintVisual
	readout        lineReadoutMotion
	sampledAnchors []float32
	crossSegs      []chartcore.Span
	thTops         []float32
	thWidths       []float32
	thHeights      []float32
}

func (m *lineChartPaint) prepare(now time.Time, s *LineChartState, xs []float32, y chartcore.Linear, reduced bool, geometry *chartcore.AreaGeometry) bool {
	changed := m.core.Prepare(now, lineMotionDuration, s, &s.core, xs, y, reduced, geometry)
	m.visuals = chartcore.ResizeSlice(m.visuals, len(m.core.Series))
	return changed
}

func (m *lineChartPaint) draw(p *ui.Painter, q float32, r ui.Rect, o LineChartOptions, area *AreaChartOptions, highlight string, selected int, t *theme.Tokens, drawZero bool, zeroAt float32, crosshairThresholds []trendThreshold) {
	m.painted = m.core.ToX
	m.unordered = false
	curve := coreCurve(o.Curve)
	cr := coreRect(r)
	paint := func() {
		visibleSeries := 0
		for k, v := range m.core.Series {
			if v.Hidden {
				continue
			}
			visibleSeries++
			vis := &m.visuals[k]
			if v.PathSettled && v.PathRect == cr && v.PathCurve == curve && v.PathScale == p.Scale() {
				continue
			}
			clip := v.Sample(q, r.H, p.Scale())
			vis.path.Reset()
			if clip {
				if v.Lows != nil {
					vis.fill = clipAreaPaths(vis.fill, &vis.path, cr, v, curve, p.Scale())
				} else {
					vis.fill = nil
					clipLinePaths(&vis.path, cr, v, curve, p.Scale())
				}
			} else {
				if area != nil {
					if vis.fill == nil {
						vis.fill = &ui.Path{}
					} else {
						vis.fill.Reset()
					}
					chartcore.BuildAreaAndLinePaths(uiPathSink{vis.fill}, uiPathSink{&vis.path}, cr, v.Xs, v.Lows, v.Ys, curve)
					v.GradientTop, v.GradientBottom = 0, 1
				} else {
					vis.fill = nil
					chartcore.BuildLinePath(uiPathSink{&vis.path}, cr, v.Xs, v.Ys, curve)
				}
			}
			v.PathRect, v.PathCurve, v.PathScale, v.PathSettled = cr, curve, p.Scale(), q == 1 || m.core.Enter
			if v.PathSettled {
				v.UpdateIsolated()
			}
		}
		if q < 1 && !m.core.Enter {
			for _, v := range m.core.Series {
				if !v.Hidden {
					m.painted = v.Xs
					m.unordered = !slices.IsSorted(m.painted)
					break
				}
			}
		}
		// Fill all layers first, so overlapping areas never recolor another
		// series' boundary or selected marker.
		if area != nil {
			overlay := area.Mode == AreaOverlay
			for k, v := range m.core.Series {
				if v.Hidden {
					continue
				}
				vis := &m.visuals[k]
				dimmed := highlight != "" && highlight != v.ID
				plan := themerecipe.ChartAreaFill(t, vis.tone, overlay, area.Gradient, visibleSeries > 1, dimmed, v.GradientTop, v.GradientBottom)
				if plan.DrawGradient {
					p.FillPathGradient(vis.fill, ui.LinearGradient{
						Angle: 180,
						From:  plan.From,
						To:    plan.To,
					})
				}
				if plan.DrawSolid {
					p.FillPath(vis.fill, plan.From)
				}
			}
		}
		if area != nil && drawZero {
			zy := min(r.Y+r.H-0.5, max(r.Y+0.5, chart.Y(r, zeroAt)))
			p.Line(r.X, zy, r.X+r.W, zy, 1, t.Chart.Baseline)
		}
		if selX, ok := m.core.SelectedX(selected, q); ok {
			x := chart.X(r, selX)
			m.drawDashedVLineAvoiding(p, x, r, 1, 3, 3, t.Chart.Cursor, crosshairThresholds)
		}
		for k, v := range m.core.Series {
			if v.Hidden {
				continue
			}
			vis := &m.visuals[k]
			color := vis.color
			strokeW := float32(2.25)
			if highlight != "" {
				if highlight == v.ID {
					strokeW = 2.6
				} else {
					color = themerecipe.ChartLineDimColor(t, color)
					strokeW = 1.75
				}
			}
			p.StrokePath(&vis.path, strokeW, color)
		}
	}
	if m.core.Enter && q < 1 {
		clip := r
		clip.W *= q
		p.Clip(clip, 0, paint)
	} else {
		paint()
	}
}

func (m *lineChartPaint) drawDashedVLineAvoiding(p *ui.Painter, x float32, r ui.Rect, width, dash, gap float32, c style.Color, thresholds []trendThreshold) {
	if len(thresholds) == 0 {
		m.grid.drawDashedVLine(p, x, r.Y, r.Y+r.H, width, dash, gap, c)
		return
	}
	n := len(thresholds)
	m.thTops = chartcore.ResizeSlice(m.thTops, n)
	m.thWidths = chartcore.ResizeSlice(m.thWidths, n)
	m.thHeights = chartcore.ResizeSlice(m.thHeights, n)
	for i, b := range thresholds {
		m.thTops[i], m.thWidths[i], m.thHeights[i] = b.top, b.width, b.height
	}
	m.crossSegs = chartcore.CrosshairAvoidSegments(m.crossSegs, x, coreRect(r), m.thTops, m.thWidths, m.thHeights, thresholdInset, 2)
	for _, seg := range m.crossSegs {
		m.grid.drawDashedVLine(p, x, seg.Lo, seg.Hi, width, dash, gap, c)
	}
}

func (m *lineChartPaint) drawMarkers(p *ui.Painter, q float32, r ui.Rect, o LineChartOptions, highlight string, selected int, t *theme.Tokens) {
	clip := uiRect(chartcore.LineMarkerBounds(coreRect(r)))
	if m.core.Enter && q < 1 {
		clip.W -= r.W * (1 - q)
	}
	canvasColor := t.Surface.Canvas
	p.Clip(clip, 0, func() {
		for k, v := range m.core.Series {
			if v.Hidden {
				continue
			}
			vis := &m.visuals[k]
			color := vis.color
			if highlight != "" && highlight != v.ID {
				color = themerecipe.ChartLineDimColor(t, color)
			}
			draw := func(i int) {
				x, y := chart.X(r, v.Xs[i]), chart.Y(r, v.Ys[i])
				if i == selected {
					p.Fill(ui.Rect{X: x - 7, Y: y - 7, W: 14, H: 14}, vis.tone.SurfacePressed, 7)
					p.Fill(ui.Rect{X: x - 4.5, Y: y - 4.5, W: 9, H: 9}, canvasColor, 4.5)
					p.Fill(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, color, 2.75)
				} else {
					p.Fill(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, canvasColor, 3.5)
					p.Fill(ui.Rect{X: x - 2.25, Y: y - 2.25, W: 4.5, H: 4.5}, color, 2.25)
				}
			}
			if v.PathSettled && !o.ShowPoints {
				// Interleave the selected marker in point order, including
				// when it is itself an isolated point.
				next := selected
				for _, i := range v.Isolated {
					if next >= 0 && next < i {
						if v.MarkerVisible(next) {
							draw(next)
						}
						next = -1
					} else if next == i {
						next = -1
					}
					draw(i)
				}
				if v.MarkerVisible(next) {
					draw(next)
				}
				continue
			}
			for i := range v.Xs {
				if v.MarkerVisible(i) && (i == selected || o.ShowPoints || v.IsolatedAt(i)) {
					draw(i)
				}
			}
		}
	})
}

// A zero stamp requests line colors only. The next inspection must
// still pick up any series color changed while the cursor was hidden.
func (m *lineChartPaint) resolveColors(native *ui.Theme, t *theme.Tokens, s *LineChartState, stamp uint64) {
	for k := range m.visuals {
		if m.core.Series[k].Hidden {
			continue
		}
		vis := &m.visuals[k]
		color := paintutil.Color(native, s.lineColor(t, k))
		if vis.color != color {
			vis.color = color
			vis.toneStamp = 0
		}
		if stamp != 0 && stamp != vis.toneStamp {
			vis.tone = chartDataTone(t, color)
			vis.toneStamp = stamp
		}
	}
}

// Keep one destination per mount. Data transitions already supply interpolated
// anchors, so only a change of inspection between adjacent samples eases.
type lineReadoutMotion struct {
	placement chartcore.TrendReadout
	index     int
	target    chartcore.Rect
	x, from   float32
	started   time.Time
}

func (m *lineReadoutMotion) place(now time.Time, selected int, avail chartcore.Rect, w, h, x float32, anchors []float32, still bool) chartcore.Rect {
	left := m.placement.Left
	box := m.placement.Place(avail, w, h, x, anchors)
	if still || selected != m.index || box != m.target {
		m.started = time.Time{}
		adjacent := selected == m.index+1 || selected == m.index-1
		if !still && adjacent && left == m.placement.Left && box.Y == avail.Y && m.target.Y == box.Y && m.target.W > 0 {
			// Bound travel in both directions by the spare gap around the
			// marker, including the first frame after a rapid reversal.
			gap := max(box.X-x, x-box.X-box.W)
			travel := max(0, gap-10)
			lo := max(avail.X, box.X-travel)
			hi := min(avail.X+avail.W-box.W, box.X+travel)
			m.from = max(lo, min(hi, m.x))
			if m.from != box.X {
				m.started = now
			}
		}
	}
	m.index, m.target = selected, box
	if !m.started.IsZero() {
		if elapsed := now.Sub(m.started); elapsed < theme.DurationPress {
			box.X = m.from + (box.X-m.from)*ui.EaseOut(max(0, float32(elapsed)/float32(theme.DurationPress)))
		} else {
			m.started = time.Time{}
		}
	}
	m.x = box.X
	return box
}
