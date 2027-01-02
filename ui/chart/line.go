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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Curve selects how line and area charts connect adjacent points.
type Curve = chart.Curve

const (
	// CurveLinear connects points with straight segments.
	CurveLinear = chart.CurveLinear
	// CurveMonotone smooths the line without overshooting adjacent values.
	CurveMonotone = chart.CurveMonotone
	// CurveStepAfter holds each value until the next point.
	CurveStepAfter = chart.CurveStepAfter
	// CurveStepBefore switches to the next value at the start of the segment.
	CurveStepBefore = chart.CurveStepBefore
	// CurveStep switches values at the midpoint of each segment.
	CurveStep = chart.CurveStep
)

// LineChartRange is an explicit finite increasing Y domain whose bounds have
// finite difference and magnitude at most math.MaxFloat64/8.
type LineChartRange struct {
	// Min is the lower bound of the explicit Y-axis domain.
	Min float64
	// Max is the upper bound of the explicit Y-axis domain.
	Max float64
}

// LineChartThreshold marks Value with a dashed horizontal rule and a badge
// showing Label and the formatted value. Value uses Y-axis units, including
// fractions from 0 to 1 for normalized areas. Only finite values inside the
// displayed domain (including its endpoints) are drawn. Zero Color uses the theme.
type LineChartThreshold struct {
	// Label names the threshold badge displayed beside the rule.
	Label string
	// Value sets the horizontal rule position in Y-axis units.
	Value float64
	// Color overrides the threshold rule and badge color; zero uses the theme's threshold color.
	Color style.Color
}

// LineChartOptions configures chart presentation and caller callbacks.
// Chain Element.Disabled on the returned element to disable the chart.
type LineChartOptions struct {
	// Label names the chart in the visible header and accessibility tree.
	Label prop.Text
	// Description provides supplementary accessible context for the chart plot.
	Description prop.Text
	// Unit appends a measurement unit to the chart header and accessible readings;
	// floating visual readout rows keep values compact without repeating the unit.
	Unit prop.Text
	// Error is supplied by the host; existing data stays visible.
	Error prop.Text
	// Loading indicates an in-flight host refresh while keeping adopted data visible.
	Loading prop.Bool
	// Range optionally returns an explicit finite increasing Y-axis domain; nil fits the data automatically.
	Range func() *LineChartRange
	// Thresholds optionally returns horizontal reference rules drawn within the visible Y domain.
	Thresholds func() []LineChartThreshold

	// Height sets the plot height in DIPs; non-positive values default to 240 DIPs.
	Height float32
	// Curve selects the segment interpolation style used between adjacent known points.
	Curve Curve
	// ShowPoints renders circular point markers at known observations when true.
	ShowPoints bool
	// HideLegend omits the interactive series legend bar when true.
	HideLegend bool
	// FormatValue formats numeric values for ticks, readouts, and thresholds; nil uses the default formatter.
	FormatValue func(float64) string
	// OnInspect reports user inspection changes and clearing on data removal.
	// Direct Inspect calls and replacements inside OnInspect do not emit callbacks.
	// Read InspectedID after such a replacement to update external details.
	OnInspect func(pointID string)
	// OnActivate is invoked on primary click or Enter for the inspected point, distinct from inspection.
	OnActivate func(pointID string)
}

// LineChart composes MyGo axes, line paths, plot inspection and legend buttons. The
// caller retains state; the component performs no I/O or periodic data sampling.
func LineChart(s *LineChartState, o LineChartOptions) ui.Element {
	if s == nil {
		panic("chart: LineChart requires a non-nil *LineChartState")
	}
	return trendChart(s, o, nil, plotPace())
}

const trendReadoutInset = 4

func trendChart(s *LineChartState, o LineChartOptions, areaOptions *AreaChartOptions, pace ui.Reader[motion.FramePace]) ui.Element {
	c := ui.Current()
	s.core.EnsureReady()
	s.updates.bind(s, o.OnInspect)
	height := o.Height
	if !kernelbase.PosFinite32(height) {
		height = 240
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	reduced := motion.Reduced()
	tokens := theme.TokensOf()

	return chartRoot(func(root ui.Element, effDisabled ui.Reader[bool]) {
		highlight := (header{
			state:    &s.core,
			updates:  &s.updates,
			colors:   func() []style.Color { return s.seriesColors },
			label:    o.Label,
			unit:     o.Unit,
			hide:     o.HideLegend,
			disabled: effDisabled,
			change:   func(id string, v bool) bool { return s.SetSeriesVisible(id, v) },
		}).build()

		type model struct {
			status, footer string
			marks          bool
			y              chartcore.Linear
			ticks          []chartcore.Tick
			geometry       *chartcore.AreaGeometry
			thresholds     []LineChartThreshold
		}
		var scratch thresholdScratch
		data := ui.NewMemo(func() *model {
			s.updates.data.Get()
			var mode AreaChartMode
			if areaOptions != nil {
				mode = areaOptions.Mode
			}
			var r chartcore.Range
			var has bool
			if mode != AreaNormalized {
				r, has = readRange(o.Range)
			}
			if !chartcore.ValidRange(r, has) {
				return &model{status: "lineInvalidRange"}
			}
			if len(s.core.Points()) == 0 || len(s.core.Series()) == 0 {
				return &model{status: "empty"}
			}
			d := new(model)
			if o.Thresholds != nil {
				d.thresholds = o.Thresholds()
			}
			values := scratch.fillValues(d.thresholds)
			if areaOptions == nil {
				d.y, d.ticks = s.core.LineScale(r, has, values, o.FormatValue)
			} else {
				coreMode := chartcore.AreaMode(mode)
				d.geometry = s.core.AreaGeometry(coreMode)
				if !d.geometry.Valid {
					return &model{status: "areaInvalidData"}
				}
				d.y, d.ticks = d.geometry.Scale(coreMode, r, has, values, o.FormatValue)
			}
			d.footer, d.marks = s.core.FooterStatus(d.geometry)
			return d
		})

		plotBody(height, o.Loading, o.Error, func() string { return data.Get().status }, func() {
			ui.OnCleanup(func() { scratch = thresholdScratch{} })
			fit := plotAxisFit{ctx: c, tokens: tokens}
			var area ui.Element
			var paint lineChartPaint
			var start motionStart
			type badges struct {
				labels []trendThreshold
				strip  float32
				below  bool
			}
			var placement *ui.Memo[*badges]
			axes := chart.Axes{Gap: 8, Label: axisLabel(false, &area, plotEndPadding), Ticks: func(side chart.Side) []chart.Tick {
				d := data.Get()
				if side == chart.Left {
					return fit.cachedUITicks(d.ticks)
				}
				if side != chart.Bottom || d.status != "" {
					return nil
				}
				xs, regular := s.core.XPositions()
				w := area.Size().Get().Width
				if w <= 0 {
					w = c.Size().Get().Width
				}
				_, ticks, _, _ := fit.fitTrendX(s, s.core.LabelsRev(), s.core.XGeomRev(), s.core.Points(), xs, regular, w)
				return ticks
			}}
			// Plot coordinates are physical. Only the readout content follows the host.
			dir := mount.WatchDirection(c, root)
			chart.Plot(axes, func(el ui.Element) {
				area = el.Role(ui.RoleGroup)
				mount.BindLabel(area, o.Label)
				area.Description(func() string {
					desc := prop.ReadText(o.Description)
					if effDisabled.Get() {
						return desc
					}
					help := i18n.TextFor(c.Locale(), "lineInspectHelp", nil)
					if desc == "" {
						return help
					}
					return desc + ". " + help
				})
				ui.OnCleanup(func() { area = ui.Element{} })
				readoutTick := ui.NewSignal(uint64(0)).OwnedWrite()
				var animatingReadout bool
				var guard *plotMotion
				effectiveProgress := func(now time.Time) float32 {
					if guard.paused || guard.still() || paint.core.Started.IsZero() {
						return 1
					}
					if start.pending {
						return 0
					}
					return paint.core.Progress(now, lineMotionDuration)
				}
				guard = bindTrendMotion(area, effDisabled, reduced, pace, func() {
					paint.core.StopMotion()
					paint.readout.started = time.Time{}
					start.clear()
					if animatingReadout {
						animatingReadout = false
						readoutTick.Set(readoutTick.Peek() + 1)
					}
				})
				advanceReadout := func() {
					// A queued wake can run before the dismissal frame paints.
					if s.core.SelectedIndex() >= 0 {
						readoutTick.Set(readoutTick.Peek() + 1)
					}
				}
				readoutIndex := func(d *model) int {
					if d.status != "" || d.footer == "lineAllHidden" {
						return -1
					}
					return s.core.SelectedIndex()
				}
				// A batched resize or theme change can request placement before
				// the repaint effect runs. Sample motion from the same snapshot.
				prepared := ui.NewMemo(func() *model {
					d := data.Get()
					if d.status != "" {
						return d
					}
					if guard.paused {
						paint.core.StopMotion()
						start.clear()
					}
					xs, _ := s.core.XPositions()
					changed := paint.prepare(start.sample(c.Now()), s, xs, d.y, guard.still() || !d.marks, d.geometry)
					start.prepare(changed, paint.core.Started)
					for k, v := range s.core.Series() {
						paint.core.Series[k].Hidden = s.core.SeriesHidden(v.ID)
					}
					return d
				})
				ui.Effect(func() {
					d := prepared.Get()
					if d.status != "" {
						return
					}
					if guard.paused || !d.marks {
						guard.paused = false
						guard.clear()
					}
					if sel := s.core.SelectedIndex(); sel >= 0 && paint.core.AnimatesSelected(sel) {
						animatingReadout = true
						readoutTick.Set(readoutTick.Peek() + 1)
					} else if animatingReadout {
						animatingReadout = false
						readoutTick.Set(readoutTick.Peek() + 1)
					}
					area.Repaint()
				})
				ui.Effect(func() {
					s.updates.cursor.Get()
					highlight()
					tokens.Get()
					area.Repaint()
				})
				if o.Thresholds != nil {
					// Stage 1: filter, format, and sort thresholds on data/scale changes.
					formatted := ui.NewMemo(func() *formattedThresholds {
						d := data.Get()
						if d.status != "" {
							return nil
						}
						return scratch.filterAndFormat(d.thresholds, d.y, format)
					})
					// Stage 2: resolve colors and shape threshold text on formatted/theme changes.
					measured := ui.NewMemo(func() *measuredThresholds {
						return measureFormattedThresholds(formatted.Get(), tokens.Get())
					})
					var budgetAxisW *ui.Memo[float32]
					if areaOptions != nil && areaOptions.Mode != AreaNormalized {
						dataRev := ui.NewMemo(func() uint64 { s.updates.data.Get(); return s.core.Revision() })
						budgetAxisW = ui.NewMemo(func() float32 {
							dataRev.Get()
							if len(s.core.Points()) == 0 || len(s.core.Series()) == 0 {
								return 0
							}
							r, has := readRange(o.Range)
							if !chartcore.ValidRange(r, has) {
								return 0
							}
							th := o.Thresholds()
							vals := make([]float64, len(th))
							for i, v := range th {
								vals[i] = v.Value
							}
							allTicks, emptyTicks := s.core.AreaBudgetTicks(chartcore.AreaMode(areaOptions.Mode), r, has, vals, o.FormatValue)
							t := tokens.Get()
							tickFont := style.Of(style.Font(t.Typography.UIFont), style.FontSize(t.Typography.Micro), style.FontFeatures("tnum"))
							var widest float32
							for _, list := range [2][]chartcore.Tick{allTicks, emptyTicks} {
								for _, tk := range list {
									if w := c.ShapeText(tk.Label, tickFont, 0).Width; w > widest {
										widest = w
									}
								}
							}
							if widest <= 0 {
								return 0
							}
							return min(float32(88), float32(math.Ceil(float64(widest)))) + 8
						})
					}
					// Stage 3: position pre-measured badges on resize without reshaping text.
					placement = ui.NewMemoFunc(func() *badges {
						d := data.Get()
						m := measured.Get()
						if d.status != "" || m == nil || len(m.items) == 0 {
							return &badges{}
						}
						plotSize := area.Size().Get()
						layoutSize := plotSize
						if budgetAxisW != nil && plotSize.Width > 0 && plotSize.Height > 0 {
							if rootW := root.Size().Get().Width; rootW > 0 {
								if budgetW := max(float32(0), rootW-4-plotEndPadding-budgetAxisW.Get()); budgetW > 0 {
									layoutSize.Width = budgetW
								}
							}
						}
						labels, strip, below := scratch.layoutMeasured(m.items, d.y, layoutSize)
						return &badges{labels, strip, below}
					}, func(a, b *badges) bool {
						return a.below == b.below && a.strip == b.strip && slices.Equal(a.labels, b.labels)
					})
					ui.Dynamic(func() {
						a := placement.Get()
						t := tokens.Get()
						if !a.below {
							for _, b := range a.labels {
								b.badge(t).Style(style.Position(style.Absolute), style.Right(thresholdInset), style.Top(b.top), style.NoWrap(true), style.ZIndex(1))
							}
						}
						area.Repaint()
					})
				}
				toneStamp := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })
				area.Draw(func(p *ui.Painter, r ui.Rect) {
					d := data.Peek()
					if d.status != "" || !paintutil.VisibleOverlap(uiRect(chartcore.LineMarkerBounds(coreRect(r))), p.Visible()) {
						return
					}
					base := tokens.Peek()
					t := paintutil.PainterTokens(p.Theme(), base)
					selected := readoutIndex(d)
					highlighted := ui.Untrack(highlight)
					q := float32(1)
					// Once a paused data transition has settled, let this paint
					// recheck eligibility even without a new data revision.
					if paint.core.Started.IsZero() && !start.pending {
						guard.paused = false
					}
					if guard.active(p, r) {
						start.align(&paint.core.Started, p.Now())
						q = paint.core.Progress(p.Now(), lineMotionDuration)
					} else if !paint.core.Started.IsZero() || start.pending {
						paint.core.StopMotion()
						start.clear()
					}
					var stamp uint64
					if areaOptions != nil || selected >= 0 {
						if t == base {
							stamp = toneStamp.Peek()
						} else {
							stamp = paintutil.TokenStamp(t)
						}
					}
					paint.resolveColors(p.Theme(), t, s, stamp)
					y := d.y
					drawZero := y.Lo <= 0 && y.Hi >= 0
					var zeroAt float32
					if drawZero {
						zeroAt = y.At(0)
					}
					paint.grid.drawAxisGridH(p, r, d.ticks, t.Chart.Baseline, t.Chart.Grid)
					var thresholds, avoid []trendThreshold
					below := false
					if placement != nil {
						a := placement.Peek()
						thresholds, below = a.labels, a.below
					}
					if selected >= 0 && !below {
						avoid = thresholds
					}
					p.Clip(r, 0, func() {
						if areaOptions == nil && y.Lo < 0 && y.Hi > 0 {
							zy := chart.Y(r, zeroAt)
							p.Line(r.X, zy, r.X+r.W, zy, 1, t.Chart.Baseline)
						}
						for _, b := range thresholds {
							paint.grid.drawDashedHLine(p, r.X, r.X+r.W, chart.Y(r, y.At(b.value)), 1.25, 5, 4, paintutil.Color(p.Theme(), b.rule))
						}
						paint.draw(p, q, r, o, areaOptions, highlighted, selected, t, drawZero, zeroAt, avoid)
					})
					paint.layout = s.layoutRevision()
					paint.drawMarkers(p, q, r, o, highlighted, selected, t)
					if !paint.readout.started.IsZero() && guard.paused {
						paint.readout.started = time.Time{}
					}
					guard.onWake = nil
					if q < 1 || !paint.readout.started.IsZero() {
						if animatingReadout {
							guard.onWake = advanceReadout
						}
						guard.next(p)
						return
					}
					guard.clear()
					if animatingReadout {
						animatingReadout = false
						c.Post(func() {
							if area.Valid() {
								advanceReadout()
							}
						})
					}
				})
				var readoutCache readoutMeasureCache
				type lineReadoutModel struct {
					selected int
					readout  chartReadout
				}
				type lineReadoutBox struct {
					visible   bool
					pos       chartcore.Rect
					maxHeight float32
				}
				// Stage 1: format and measure readout content only when inspected point, data, or theme change.
				readoutModel := ui.NewMemo(func() *lineReadoutModel {
					s.updates.cursor.Get()
					d := data.Get()
					readoutCache.sync(s.core.TextStructRev())
					selected := readoutIndex(d)
					if selected < 0 {
						return nil
					}
					areaGeometry := d.geometry
					reverseStack := areaGeometry != nil && areaGeometry.Mode != chartcore.AreaOverlay
					readout := newChartReadout(c, tokens, s, areaGeometry, selected, format, reverseStack, &readoutCache)
					return &lineReadoutModel{selected: selected, readout: readout}
				})
				// Stage 2: compute floating readout placement independently of content formatting/shaping.
				readoutPos := ui.NewMemo(func() lineReadoutBox {
					rm := readoutModel.Get()
					animatingReadout = false
					if rm == nil {
						paint.readout = lineReadoutMotion{}
						return lineReadoutBox{}
					}
					readoutTick.Get()
					d := prepared.Get()
					t := tokens.Get()
					size := area.Size().Get()
					plotBounds := ui.Rect{W: size.Width, H: size.Height}
					strip := float32(0)
					if placement != nil {
						strip = placement.Get().strip
					}
					avail := chartcore.Rect{
						X: trendReadoutInset,
						Y: trendReadoutInset,
						W: max(0, plotBounds.W-2*trendReadoutInset-strip),
						H: max(0, plotBounds.H-2*trendReadoutInset),
					}
					if avail.W <= 0 || avail.H <= 0 {
						paint.readout = lineReadoutMotion{}
						return lineReadoutBox{}
					}
					now := c.Now()
					q := effectiveProgress(now)
					anchorFrac, _ := paint.core.SelectedX(rm.selected, q)
					anchorX := anchorFrac * plotBounds.W
					panelW := min(rm.readout.preferredWidth, avail.W)
					panelH := rm.readout.heightForWidth(panelW, t.Typography)
					// Give the marker its full clearance without wrapping labels
					// unless the card would otherwise cross the marker.
					room := max(anchorX-avail.X, avail.X+avail.W-anchorX)
					if side := room - 10; side < panelW && rm.readout.fitsRows(side, t.Typography) {
						sideH := rm.readout.heightForWidth(side, t.Typography)
						if sideH <= avail.H && (room < panelW || sideH == panelH) {
							panelW, panelH = side, sideH
						}
					}
					paint.sampledAnchors = paint.core.CollectSampledAnchors(paint.sampledAnchors, rm.selected, q, plotBounds.H)
					// Without marks a data replacement snaps to its new layout.
					// A shifted index may still refer to the same inspected point.
					reindexed := !d.marks && paint.layout != s.layoutRevision()
					pos := paint.readout.place(now, rm.selected, avail, panelW, panelH, anchorX, paint.sampledAnchors, reindexed || q < 1 || guard.paused || guard.still())
					animatingReadout = !paint.readout.started.IsZero() || q < 1 && paint.core.AnimatesSelected(rm.selected)
					return lineReadoutBox{visible: true, pos: pos, maxHeight: avail.H}
				})
				readoutVisible := ui.NewMemo(func() bool {
					return readoutPos.Get().visible
				})
				// Cache static mark, threshold, and baseline obstacles independently of
				// readoutPos so pointer/keyboard inspection moves do not rescan all points.
				staticNoticeObstacles := ui.NewMemoFunc(func() []chartcore.Rect {
					d := data.Get()
					showKeys := !effDisabled.Get() && area.FocusVisible()
					if d.status != "" || d.marks && !showKeys {
						return nil
					}
					sz := area.Size().Get()
					plotW, plotH := sz.Width, sz.Height
					if plotH <= 0 {
						plotH = height
					}
					if plotW <= 0 {
						plotW = c.Size().Get().Width
					}
					var obstacles []chartcore.Rect
					if placement != nil {
						a := placement.Get()
						for _, b := range a.labels {
							lineY := (1 - d.y.At(b.value)) * plotH
							obstacles = append(obstacles, chartcore.Rect{X: 0, Y: lineY - plotObstacleMargin, W: plotW, H: 2 * plotObstacleMargin})
							if !a.below {
								obstacles = append(obstacles, chartcore.Rect{
									X: plotW - thresholdInset - b.width - plotObstacleMargin,
									Y: b.top - plotObstacleMargin,
									W: b.width + 2*plotObstacleMargin,
									H: b.height + 2*plotObstacleMargin,
								})
							}
						}
					}
					if d.marks {
						markMargin := plotObstacleMargin
						if o.ShowPoints {
							markMargin = 8
						}
						obstacles = chartcore.AppendTrendMarkObstacles(obstacles, &s.core, d.geometry, d.y, coreCurve(o.Curve), plotW, plotH, markMargin)
					} else if areaOptions == nil && d.y.Lo < 0 && d.y.Hi > 0 {
						zy := (1 - d.y.At(0)) * plotH
						obstacles = append(obstacles, chartcore.Rect{X: 0, Y: zy - plotObstacleMargin, W: plotW, H: 2 * plotObstacleMargin})
					}
					return obstacles
				}, slices.Equal)
				plotNotice := ui.NewMemo(func() plotNoticeLayout {
					d := data.Get()
					showKeys := !effDisabled.Get() && area.FocusVisible()
					if d.status != "" || d.marks && !showKeys {
						return plotNoticeLayout{}
					}
					locale := c.Locale()
					baseText := i18n.TextFor(locale, d.footer, nil)
					helpText := i18n.TextFor(locale, "lineInspectHelp", nil)
					var candidates [2]string
					nCandidates := 0
					if !d.marks {
						if showKeys && d.footer != "lineInspectHelp" {
							candidates[nCandidates] = baseText + " " + helpText
							nCandidates++
						}
						candidates[nCandidates] = baseText
						nCandidates++
					} else {
						if d.footer != "lineInspectHelp" {
							candidates[nCandidates] = baseText + " " + helpText
							nCandidates++
						}
						candidates[nCandidates] = helpText
						nCandidates++
					}
					t := tokens.Get()
					sz := area.Size().Get()
					plotW, plotH := sz.Width, sz.Height
					if plotH <= 0 {
						plotH = height
					}
					if plotW <= 0 {
						plotW = c.Size().Get().Width
					}
					obstacles := staticNoticeObstacles.Get()
					if box := readoutPos.Get(); box.visible {
						combined := make([]chartcore.Rect, len(obstacles)+1)
						copy(combined, obstacles)
						combined[len(obstacles)] = chartcore.Rect{
							X: box.pos.X - plotObstacleMargin,
							Y: box.pos.Y - plotObstacleMargin,
							W: box.pos.W + 2*plotObstacleMargin,
							H: box.pos.H + 2*plotObstacleMargin,
						}
						obstacles = combined
					}
					return computePlotNotice(c, candidates[:nCandidates], t, plotW, plotH, obstacles, d.marks, d.marks)
				})
				mountPlotNotice(plotNotice, tokens)
				reading := func() string {
					s.updates.cursor.Get()
					d := data.Get()
					i := readoutIndex(d)
					if i >= 0 {
						loc := trendLocale(c)
						unit := prop.ReadText(o.Unit)
						if d.geometry != nil {
							return chartcore.FormatCompositionReading(&s.core, d.geometry, i, format, unit, loc)
						}
						return chartcore.FormatLineReading(&s.core, i, format, unit, loc.Missing)
					}
					if d.status == "" && !d.marks && plotNotice.Get().text == "" {
						return i18n.TextFor(c.Locale(), d.footer, nil)
					}
					return ""
				}
				trendInput(area, s, o, effDisabled, &paint, reading)
				ui.Show(readoutVisible.Get, func() {
					layer := ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.ZIndex(2))
					layer.Children(func() {
						// The plot and its reserved threshold strip use physical coordinates.
						panel := ui.ScrollView().Style(
							style.Attach(style.AnchorTopLeft, style.AnchorTopLeft),
							theme.Style(func(t *theme.Tokens) style.Attr {
								st := (chartReadout{}).style(t.Typography)
								return style.Of(t.FloatingStyle(), style.Padding(st.PadY, st.PadX), style.Gap(st.Gap), style.Overflow(style.Scroll))
							}),
							style.MinWidth(0),
							style.Dynamic(func() style.Attr {
								box := readoutPos.Get()
								return style.Of(
									style.Margin(box.pos.Y, 0, 0, box.pos.X),
									style.Width(box.pos.W),
									style.MaxHeight(box.maxHeight),
								)
							}),
						)
						mount.MirrorDirection(panel, dir)
						panel.Children(func() {
							ui.Dynamic(func() {
								rm := readoutModel.Get()
								if rm == nil {
									return
								}
								rm.readout.renderBody(tokens.Get(), false)
							})
						})
					})
				})
			}).Direction(ui.LeftToRight).Style(style.Height(height), style.Width(style.Fill), style.MinWidth(0), style.Padding(8, plotEndPadding, 6, 4))
			if placement != nil {
				ui.Dynamic(func() {
					a := placement.Get()
					below, thresholds := a.below, a.labels
					t := tokens.Get()
					if below {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Start), style.Gap(thresholdGap)).Children(func() {
							for _, b := range thresholds {
								b.badge(t).Style(style.MaxWidth(style.Percent(100)), style.MinWidth(0))
							}
						})
					}
				})
			}
		})
	})
}
