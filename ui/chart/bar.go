package chart

import (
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

// BarChartMode places visible series side by side (BarGrouped, the default),
// stacks positive and negative values separately (BarStacked), or shows each
// nonnegative part as a share of its category’s visible total (BarNormalized).
type BarChartMode uint8

const (
	// BarGrouped places visible series side by side within each category band.
	BarGrouped BarChartMode = iota
	// BarStacked stacks positive and negative visible series separately per category.
	BarStacked
	// BarNormalized scales nonnegative visible series to shares of each category's total on 0..1.
	BarNormalized
)

const (
	_ uint = uint(BarGrouped) - uint(chartcore.BarGrouped)
	_ uint = uint(chartcore.BarGrouped) - uint(BarGrouped)
	_ uint = uint(BarStacked) - uint(chartcore.BarStacked)
	_ uint = uint(chartcore.BarStacked) - uint(BarStacked)
	_ uint = uint(BarNormalized) - uint(chartcore.BarNormalized)
	_ uint = uint(chartcore.BarNormalized) - uint(BarNormalized)
)

// BarChartOptions configures chart presentation and caller callbacks.
// Chain Element.Disabled on the returned element to disable the chart.
type BarChartOptions struct {
	// Label names the chart in the visible header and accessibility tree.
	Label prop.Text
	// Description provides supplementary accessible context for the chart plot.
	Description prop.Text
	// Unit appends a measurement unit to the chart header and accessible readings;
	// floating visual readout rows keep values compact without repeating the unit.
	Unit prop.Text
	// Error reports a host error message while keeping existing data visible.
	Error prop.Text
	// HighlightSeriesID names an external series ID to emphasize across categories;
	// built-in legend hover takes precedence while active.
	HighlightSeriesID prop.Text
	// Loading indicates an in-flight host refresh while keeping adopted bars visible.
	Loading prop.Bool
	// Range overrides the axis of grouped and stacked bars.
	Range func() *LineChartRange

	// Height sets the plot height in DIPs; non-positive values use the default chart height.
	Height float32
	// Mode selects grouped, stacked, or normalized bar layout; zero defaults to BarGrouped.
	Mode BarChartMode
	// Horizontal flips categories onto the vertical axis and values onto the horizontal axis when true.
	Horizontal bool
	// Segmented draws stacked and normalized bars as gapped rounded blocks with a minimum visible floor and zero-day slots.
	Segmented bool
	// HideLabel omits the visible title and unit header while preserving Label and Unit for assistive readings.
	HideLabel bool
	// HideValueAxis omits numeric value axis ticks, gridlines, and baseline rules while retaining category labels.
	HideValueAxis bool
	// HideHelp omits the visible footer inspection caption while preserving assistive keyboard instructions.
	HideHelp bool
	// ShowShares appends visible nonnegative percentage shares to stacked bar readouts.
	ShowShares bool
	// SortReadoutByValue orders visible series descending in the category readout and omits zero-value series on complete categories.
	SortReadoutByValue bool
	// HideLegend omits the interactive series legend bar when true.
	HideLegend bool
	// NegativeColor optionally overrides the bar fill and readout swatch color for
	// negative observations across all series (commonly used on single-series diverging charts).
	NegativeColor style.Color
	// FormatValue formats numeric values for ticks and readouts; nil uses the default formatter.
	FormatValue func(float64) string
	// OnInspect reports user inspection changes and clearing on data removal.
	// Direct Inspect calls do not emit callbacks.
	OnInspect func(categoryID string)
	// OnActivate is invoked on primary click or Enter for the inspected category.
	OnActivate func(categoryID string)
	// OnVisibilityChange is invoked after the user toggles a series' visibility in the legend.
	OnVisibilityChange func(seriesID string, visible bool)
}

type barModel struct {
	status   string
	value    chartcore.Linear
	ticks    []chartcore.Tick
	geometry *chartcore.AreaGeometry
}

func (state *BarChartState) model(o BarChartOptions) *barModel {
	state.updates.data.Get()
	s := &state.core.Trend
	if len(s.Points()) == 0 || len(s.Series()) == 0 {
		return &barModel{status: "empty"}
	}
	var rng chartcore.Range
	var has bool
	if o.Mode != BarNormalized {
		rng, has = readRange(o.Range)
	}
	if !chartcore.ValidRange(rng, has) {
		return &barModel{status: "lineInvalidRange"}
	}
	mode := chartcore.BarMode(o.Mode)
	g := state.core.BarGeometry(mode)
	if !g.Valid || o.Mode == BarNormalized && len(state.core.Targets) > 0 {
		return &barModel{status: "barInvalidData"}
	}
	y, ticks := state.core.BarScale(g, mode, o.HideValueAxis, rng, has, o.FormatValue)
	return &barModel{value: y, ticks: ticks, geometry: g}
}

// BarChart presents categories with a native plot and individually named marks.
// A nil state returns an empty element.
func BarChart(state *BarChartState, o BarChartOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	c := ui.Current()
	state.updates.bind(state, o.OnInspect)
	if state.targetLabels == nil {
		state.targetLabels = ui.NewSignal(uint64(0))
	}
	s := &state.core.Trend
	s.EnsureReady()
	if !kernelbase.PosFinite32(o.Height) {
		o.Height = 250
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	data := ui.NewMemo(func() *barModel { return state.model(o) })

	return chartRoot(func(root ui.Element, effDisabled ui.Reader[bool]) {
		title, unit := o.Label, o.Unit
		if o.HideLabel {
			title, unit = nil, nil
		}
		legend := (header{
			state:    s,
			updates:  &state.updates,
			colors:   func() []style.Color { return state.seriesColors },
			label:    title,
			unit:     unit,
			hide:     o.HideLegend,
			disabled: effDisabled,
			change:   func(id string, v bool) bool { return state.SetSeriesVisible(id, v) },
			onChange: o.OnVisibilityChange,
			target: func() string {
				state.targetLabels.Get()
				if len(state.core.Targets) > 0 && o.Mode != BarNormalized {
					return chartcore.TargetsLegendLabel(state.core.Targets, i18n.TextFor(c.Locale(), "barTarget", nil))
				}
				return ""
			},
		}).build()
		highlight := func() string {
			if v := legend(); v != "" {
				return v
			}
			if v := prop.ReadText(o.HighlightSeriesID); v != "" && s.SeriesVisible(v) {
				return v
			}
			return ""
		}

		plotBody(o.Height, o.Loading, o.Error, func() string { return data.Get().status }, func() {
			var area ui.Element
			fit := plotAxisFit{ctx: c, tokens: tokens}
			endPadding := plotEndPadding
			if o.HideValueAxis {
				endPadding = 4
			}
			axes := chart.Axes{Gap: 8, Label: axisLabel(o.Horizontal, &area, endPadding), Ticks: func(side chart.Side) []chart.Tick {
				d := data.Get()
				if d.status != "" {
					return nil
				}
				left, bottom := state.uiCategoryTicks()
				if side == chart.Left {
					if o.Horizontal {
						height := area.Size().Get().Height
						if height <= 0 {
							height = o.Height
						}
						return fit.fitVerticalCategories(state, state.core.CategoriesRev, state.core.Categories.Left, left, height)
					}
					if !o.HideValueAxis {
						return fit.cachedUITicks(d.ticks)
					}
				}
				if side != chart.Bottom {
					return nil
				}
				width := area.Size().Get().Width
				if width <= 0 {
					width = c.Size().Get().Width
				}
				if o.Horizontal {
					if o.HideValueAxis {
						return nil
					}
					_, ticks, _ := fit.fitNumericBottom(state, d.ticks, width)
					return ticks
				}
				_, ticks, _ := fit.fitCategories(state, state.core.CategoriesRev, state.core.Categories.Bottom, bottom, width)
				return ticks
			}}
			helpKey := "lineInspectHelp"
			if o.Horizontal {
				helpKey = "barInspectVerticalHelp"
			}
			help := func() string { return i18n.TextFor(c.Locale(), helpKey, nil) }

			// When help is omitted, an extra footer would move controls below
			// the plot. Place empty-mark notices inside the plot instead.
			plotNoticeKey := ui.NewMemo(func() string {
				if !o.HideHelp {
					return ""
				}
				d := data.Get()
				if d.status != "" {
					return ""
				}
				visible, known := s.HasVisibleAndKnown()
				if d.geometry != nil && d.geometry.Mode != chartcore.AreaOverlay {
					known = d.geometry.HasComplete()
				}
				if !visible {
					return "lineAllHidden"
				}
				if !known {
					return "lineAllMissing"
				}
				return ""
			})
			var reading *ui.Memo[*barReading]
			// Plot coordinates are physical. Only the readout content follows the host.
			dir := mount.WatchDirection(c, root)
			plot := chart.Plot(axes, func(el ui.Element) {
				area = el.Role(ui.RoleGroup)
				mount.BindLabel(area, o.Label)
				area.Description(func() string {
					desc := prop.ReadText(o.Description)
					if !o.HideHelp || effDisabled.Get() {
						return desc
					}
					if desc == "" {
						return help()
					}
					return desc + ". " + help()
				})
				var pointer ui.Point
				var positions barPositions
				pointerOwned := ui.NewSignal(false).OwnedWrite()
				hitSeries := ui.NewSignal("").OwnedWrite()
				var motionState chartcore.BarMarkMotionState
				settled := ui.NewSignal(true).OwnedWrite()
				var wake func()
				stop := func() {
					if wake != nil {
						wake()
						wake = nil
					}
					motionState.Settling = time.Time{}
					settled.Set(true)
				}
				guard := bindPlotMotion(area, effDisabled, reduced, stop)
				ui.OnCleanup(func() {
					if wake != nil {
						wake()
						wake = nil
					}
					area = ui.Element{}
				})
				var grid axisGrid
				var layout chartcore.BarSegmentedLayout
				var marksPool [2]barMarks
				poolIdx := 0
				var marks *barMarks
				segmented := o.Segmented && o.Mode != BarGrouped
				var extent *ui.Memo[float32]
				if segmented {
					extent = ui.NewMemo(func() float32 {
						size := area.Size().Get()
						if o.Horizontal {
							return size.Width
						}
						return size.Height
					})
				}
				model := ui.NewMemo(func() *barMarks {
					d := data.Get()
					if d.status != "" {
						marksPool[0].release()
						marksPool[1].release()
						marks = nil
						return nil
					}
					if segmented {
						layout.Observe(extent.Get(), o.Horizontal)
					}
					now := c.Now()
					snap := layout.ConsumeSnap()
					key := chartcore.BarMotionKey{Owner: state, Revision: s.GeometryRev() + state.targetGeometry, Visibility: s.Visibility(), Mode: chartcore.BarMode(o.Mode), Horizontal: o.Horizontal, Segmented: segmented, DomLo: d.value.Lo, DomHi: d.value.Hi}
					if guard.paused {
						guard.paused = false
						motionState.Settling = time.Time{}
					}
					changed, _ := motionState.Prepare(now, theme.DurationSlow, key, guard.still(), snap && motionState.Key.Horizontal == o.Horizontal, false)
					prevCount := 0
					if marks != nil {
						prevCount = len(marks.items)
					}
					next := state.makeMarksInto(&marksPool[poolIdx], d, o, format, &layout, prevCount)
					poolIdx = 1 - poolIdx
					if len(next.keys) == 0 || snap {
						motionState.Settling = time.Time{}
					} else if marks != nil && motionState.SettlingRemaining(now) > 0 {
						if !changed {
							now = marks.started
						}
						next.transition(marks, now)
					}
					if marks != nil {
						// The idle pool entry must not retain the previous snapshot.
						marks.points = nil
						marks.band = chartcore.Band{}
					}
					marks = next
					return next
				})
				type barMarkSlot struct {
					label    string
					geom     barMarkGeom
					labelSig *ui.Signal[string]
					geomSig  *ui.Signal[barMarkGeom]
				}
				slots := make(map[string]*barMarkSlot)
				var cachedKeys []string
				keysMemo := ui.NewMemoFunc(func() []string {
					m := model.Get()
					if m == nil || len(m.keys) == 0 {
						cachedKeys = nil
						return nil
					}
					if slices.Equal(cachedKeys, m.keys) {
						return cachedKeys
					}
					cachedKeys = slices.Clone(m.keys)
					return cachedKeys
				}, func(a, b []string) bool { return slices.Equal(a, b) })
				curHighlight := ""
				recomputeHit := func() {
					var id string
					if pointerOwned.Get() && settled.Peek() && area.Valid() {
						zoom := c.Zoom()
						scale := c.Scale().Get() * zoom
						if x, y, ok := area.WindowToLocal(pointer.X/zoom, pointer.Y/zoom); ok {
							id = model.Peek().hitSeries(s.SelectedIndex(), x, y, area.LayoutBounds(), scale, s.Series(), curHighlight)
						}
					}
					hitSeries.Set(id)
				}
				ui.Effect(func() {
					m := model.Get()
					if m == nil || len(m.keys) == 0 {
						guard.clear()
					} else {
						for i, key := range m.keys {
							slot, ok := slots[key]
							if !ok {
								continue
							}
							v := m.items[i]
							if !v.target && slot.label != v.label {
								slot.label = v.label
								slot.labelSig.Set(v.label)
							}
							if g := v.geom(); slot.geom != g {
								slot.geom = g
								slot.geomSig.Set(g)
							}
						}
					}
					if wake != nil {
						wake()
						wake = nil
					}
					// Only a pointer-owned readout needs a wake to restore emphasis.
					if remain := motionState.SettlingRemaining(c.Now()); m != nil && remain > 0 && pointerOwned.Get() {
						settled.Set(false)
						wake = c.After(remain, func() { wake = nil; settled.Set(true) })
					} else {
						settled.Set(true)
					}
					area.Repaint()
				})
				ui.Effect(func() {
					settled.Get()
					area.Size().Get()
					model.Get()
					state.updates.data.Get()
					state.updates.cursor.Get()
					curHighlight = highlight()
					recomputeHit()
					tokens.Get()
					area.Repaint()
				})
				ui.Box().Style(style.Position(style.Absolute), style.Insets(0), style.Overflow(style.Clip)).IgnoreInput(true).Children(func() {
					mount.ForStrings(keysMemo.Get, func(key string) {
						var initMark barMark
						if m := model.Peek(); m != nil {
							if idx, ok := m.byKey[key]; ok {
								initMark = m.items[idx]
							}
						}
						isTarget, targetID := initMark.target, initMark.targetID
						slot := &barMarkSlot{
							label: initMark.label,
							geom:  initMark.geom(),
						}
						if !isTarget {
							slot.labelSig = ui.NewSignal(initMark.label).OwnedWrite()
						}
						slot.geomSig = ui.NewSignal(slot.geom).OwnedWrite()
						slots[key] = slot
						ui.OnCleanup(func() { delete(slots, key) })
						box := ui.Box()
						if isTarget {
							box.Label(func() string {
								state.targetLabels.Get()
								if goal, exists := state.core.Target(targetID); exists {
									return barTargetLabel(goal, i18n.TextFor(c.Locale(), "barTarget", nil)) + ": " + format(goal.Value)
								}
								return ""
							})
						} else {
							box.Label(slot.labelSig.Get)
						}
						box.Style(style.Dynamic(func() style.Attr { return slot.geomSig.Get().placement() }))
					})
				})
				reading = state.bindBarReadout(area, dir, model, data, hitSeries, o, format)
				plotNotice := ui.NewMemo(func() plotNoticeLayout {
					key := plotNoticeKey.Get()
					if key == "" {
						return plotNoticeLayout{}
					}
					d := data.Get()
					t := tokens.Get()
					sz := area.Size().Get()
					plotW, plotH := sz.Width, sz.Height
					if plotH <= 0 {
						plotH = o.Height
					}
					if plotW <= 0 {
						plotW = c.Size().Get().Width
					}
					var obstacles []chartcore.Rect
					if m := model.Get(); m != nil {
						for i := range m.items {
							v := &m.items[i]
							if !v.target {
								continue
							}
							b := chartcore.BarMarkBox(chartcore.Rect{W: plotW, H: plotH}, v.x, v.y, v.horizontal, 1)
							if v.horizontal {
								b.X -= 1 + plotObstacleMargin
								b.W = 2 + 2*plotObstacleMargin
								b.Y -= plotObstacleMargin
								b.H += 2 * plotObstacleMargin
							} else {
								b.Y -= 1 + plotObstacleMargin
								b.H = 2 + 2*plotObstacleMargin
								b.X -= plotObstacleMargin
								b.W += 2 * plotObstacleMargin
							}
							obstacles = append(obstacles, b)
						}
					}
					if !o.HideValueAxis && d.value.Lo < 0 && d.value.Hi > 0 {
						if o.Horizontal {
							x := d.value.At(0) * plotW
							obstacles = append(obstacles, chartcore.Rect{X: x - plotObstacleMargin, Y: 0, W: 2 * plotObstacleMargin, H: plotH})
						} else {
							y := (1 - d.value.At(0)) * plotH
							obstacles = append(obstacles, chartcore.Rect{X: 0, Y: y - plotObstacleMargin, W: plotW, H: 2 * plotObstacleMargin})
						}
					}
					if r := reading.Get(); r != nil && r.at.Fits {
						panelH := r.at.Height
						if panelH <= 0 {
							panelH = r.panel.heightForWidth(r.at.Width, t.Typography)
						}
						if rb := chartcore.BarFloatingReadoutRect(plotW, plotH, r.at, panelH); rb.W > 0 && rb.H > 0 {
							obstacles = append(obstacles, chartcore.Rect{
								X: rb.X - plotObstacleMargin,
								Y: rb.Y - plotObstacleMargin,
								W: rb.W + 2*plotObstacleMargin,
								H: rb.H + 2*plotObstacleMargin,
							})
						}
					}
					return computePlotNotice(c, []string{i18n.TextFor(c.Locale(), key, nil)}, t, plotW, plotH, obstacles, false, false)
				})
				mountPlotNotice(plotNotice, tokens)
				state.bindBarInput(area, effDisabled, o, &positions, &pointer, pointerOwned, recomputeHit, func() string {
					if r := reading.Get(); r != nil {
						return r.panel.accessibleText()
					}
					if key := plotNoticeKey.Get(); key != "" && plotNotice.Get().text == "" {
						return i18n.TextFor(c.Locale(), key, nil)
					}
					return ""
				})
				area.Draw(func(p *ui.Painter, r ui.Rect) {
					m := model.Peek()
					if m == nil || !paintutil.VisibleOverlap(r, p.Visible()) {
						return
					}
					d := data.Peek()
					t := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					horizontal, hideValueAxis := o.Horizontal, o.HideValueAxis
					ticks, value := d.ticks, d.value
					baselineColor, gridColor, hoverColor := t.Chart.Baseline, t.Chart.Grid, t.Surface.Hover
					selected := s.SelectedIndex()
					if selected >= 0 && reading.Peek() == nil {
						selected = -1
					}
					p.Clip(r, 0, func() {
						if !hideValueAxis {
							if horizontal {
								grid.drawAxisGridV(p, r, ticks, baselineColor, gridColor)
							} else {
								grid.drawAxisGridH(p, r, ticks, baselineColor, gridColor)
							}
							if value.Lo < 0 && value.Hi > 0 {
								if horizontal {
									x := chart.X(r, value.At(0))
									p.Line(x, r.Y, x, r.Y+r.H, 1, baselineColor)
								} else {
									y := chart.Y(r, value.At(0))
									p.Line(r.X, y, r.X+r.W, y, 1, baselineColor)
								}
							}
						}
						q := float32(1)
						if active := guard.active(p, r); !active && wake != nil {
							guard.deferSettle()
						} else if active && !motionState.Settling.IsZero() {
							q = m.progress(p.Now())
						}
						positions.sample(m, q, state.layoutRevision(), r)
						if selected >= 0 {
							cat := m.bandAt(selected, q)
							// Without a bar, a filled band can look like an observation.
							if m.byCat[selected] != 0 {
								p.Fill(uiRect(chartcore.BarHighlightBand(coreRect(r), cat, horizontal)), hoverColor, 6)
							} else if horizontal {
								grid.drawDashedHLine(p, r.X, r.X+r.W, chart.Y(r, 1-cat.Mid()), 1, 3, 3, t.Chart.Cursor)
							} else {
								grid.drawDashedVLine(p, chart.X(r, cat.Mid()), r.Y, r.Y+r.H, 1, 3, 3, t.Chart.Cursor)
							}
						}
						m.draw(&positions, p, r, q, state, o, curHighlight, selected, t)
						if q < 1 {
							guard.next(p)
						}
					})
				})
			}).Direction(ui.LeftToRight).Style(style.Height(o.Height), style.Width(style.Fill), style.MinWidth(0))
			if o.HideValueAxis {
				plot.Style(style.Padding(6, endPadding, 4, endPadding))
			} else {
				plot.Style(style.Padding(8, endPadding, 6, 4))
			}
			ui.Dynamic(func() {
				r := reading.Get()
				if r == nil || r.at.Fits {
					return
				}
				ui.Box().Style(style.Width(style.Fill), style.Align(style.Center)).IgnoreInput(true).Children(func() {
					r.panel.render(ui.Column().Style(style.Width(r.panel.preferredWidth), style.MaxWidth(style.Percent(97)), style.MinWidth(0)))
				})
			})
			footerMinH := ui.NewMemo(func() float32 {
				if o.HideHelp || effDisabled.Get() {
					return 0
				}
				t := tokens.Get()
				w := root.Size().Get().Width
				if w <= 0 {
					w = c.Size().Get().Width
				}
				locale := c.Locale()
				return max(
					captionHeightForWidth(c, help(), t, w),
					captionHeightForWidth(c, i18n.TextFor(locale, "lineAllHidden", nil), t, w),
					captionHeightForWidth(c, i18n.TextFor(locale, "lineAllMissing", nil), t, w),
				)
			})
			ui.Dynamic(func() {
				if plotNoticeKey.Get() != "" {
					return
				}
				d := data.Get()
				visible, known := s.HasVisibleAndKnown()
				if d.geometry != nil && d.geometry.Mode != chartcore.AreaOverlay {
					known = d.geometry.HasComplete()
				}
				minH := footerMinH.Get()
				renderFooter := func(el func()) {
					if minH > 0 {
						ui.Column().Style(style.Width(style.Fill), style.MinHeight(minH)).Children(el)
						return
					}
					el()
				}
				if !visible {
					renderFooter(func() {
						ui.Text(i18n.Live(c, "lineAllHidden")).Style(paintutil.SecondaryCaption(tokens), style.AlignSelf(style.Center), style.TextAlign(style.Center))
					})
				} else if !known {
					renderFooter(func() {
						ui.Text(i18n.Live(c, "lineAllMissing")).Style(paintutil.SecondaryCaption(tokens), style.AlignSelf(style.Center), style.TextAlign(style.Center))
					})
				} else if !effDisabled.Get() && !o.HideHelp {
					renderFooter(func() {
						ui.Text(help).Style(paintutil.SecondaryCaption(tokens))
					})
				}
			})
		})
	})
}

func barTargetLabel(t chartcore.BarTarget, fallback string) string {
	if t.Label != "" {
		return t.Label
	}
	return fallback
}

func (state *BarChartState) bindBarInput(area ui.Element, disabled ui.Reader[bool], o BarChartOptions, positions *barPositions, pointer *ui.Point, pointerOwned *ui.Signal[bool], recomputeHit func(), reading func() string) {
	c := ui.Current()
	var st chartcore.BarSelectState
	in := plotInput{owner: state, paintedLayout: &positions.layout, pointer: &st.PlotPointer, updates: &state.updates, disabled: disabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading, navigation: func(k ui.Key) chartcore.KeyAction {
		if !o.Horizontal {
			return horizontalKeys(k)
		}
		switch k {
		case ui.KeyDown:
			return chartcore.KeyNext
		case ui.KeyUp:
			return chartcore.KeyPrev
		}
		return chartcore.KeyNone
	}, step: func(e plotEvent) (string, bool) {
		if e.enter {
			return state.InspectedID(), false
		}
		s := &state.core.Trend
		centers := state.core.Categories.Centers
		markHit := 0
		if len(positions.moving) != 0 && e.pointerHit() {
			centers = positions.moving
			markHit = positions.markHit(e.x, e.y)
		}
		res := chartcore.StepBarSelection(&st, s.SelectedIndex(), centers, func(i int) string { return s.Points()[i].ID }, chartcore.BarSelectInput{
			MarkHit: markHit, Unordered: positions.unordered, CategoriesRev: state.layoutRevision(), Horizontal: o.Horizontal, Interactive: !e.off, Over: e.over, Moved: e.moved, Held: e.held, Pressed: e.press, PressedInside: e.over, Clicked: e.click, LocalX: e.x, LocalY: e.y, BoundsW: e.w, BoundsH: e.h, Key: e.key, Activatable: o.OnActivate != nil,
		})
		s.SetSelectedIndex(res.Selected)
		if res.PointerOwned && e.pointerHit() {
			// A stationary pointer keeps its window position across content zooms.
			zoom := c.Zoom()
			*pointer = ui.Point{X: st.X * zoom, Y: st.Y * zoom}
		}
		pointerOwned.Set(res.PointerOwned)
		recomputeHit()
		return res.Activated, res.Announce
	}}
	in.bind(area)
}
