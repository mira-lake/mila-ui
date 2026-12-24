package chart

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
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
	// Unit appends a measurement unit to the header, readouts, and accessible values.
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
	// NegativeColor optionally overrides the bar fill color for negative single-series values.
	NegativeColor style.Color
	// FormatValue formats numeric values for ticks and readouts; nil uses the default formatter.
	FormatValue func(float64) string
	// OnInspect is invoked when the inspected category ID changes (empty string when cleared).
	OnInspect func(categoryID string)
	// OnActivate is invoked on primary click or Enter for the inspected category.
	OnActivate func(categoryID string)
	// OnVisibilityChange is invoked after the user toggles a series' visibility in the legend.
	OnVisibilityChange func(seriesID string, visible bool)
}

// barPointerPos holds the latest local pointer coordinates privately on the
// mount without creating a reactive signal per mousemove.
type barPointerPos struct {
	owned bool
	x, y  float32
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
	state.updates.init()
	if state.targetLabels == nil {
		state.targetLabels = ui.NewSignal(uint64(0))
	}
	s := &state.core.Trend
	s.EnsureReady()
	if !chartcore.FinitePositive(o.Height) {
		o.Height = 250
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	data := ui.NewMemo(func() *barModel { return state.model(o) })

	return chartRoot(func(effDisabled ui.Reader[bool]) {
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
			axes := chart.Axes{Gap: 8, Label: axisLabel(o.Horizontal), Ticks: func(side chart.Side) []chart.Tick {
				d := data.Get()
				if d.status != "" {
					return nil
				}
				left, bottom := state.uiCategoryTicks()
				if side == chart.Left {
					if o.Horizontal {
						return left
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

			var reading *ui.Memo[*barReading]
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
				var ptrPos barPointerPos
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
				var layout chartcore.BarSegmentedLayout
				var marks *barMarks
				segmented := o.Segmented && o.Mode != BarGrouped
				model := ui.NewMemo(func() *barMarks {
					d := data.Get()
					if d.status != "" {
						marks = nil
						return nil
					}
					if segmented {
						size := area.Size().Get()
						extent := size.Height
						if o.Horizontal {
							extent = size.Width
						}
						layout.Observe(extent, o.Horizontal)
					}
					now := c.Now()
					snap := layout.ConsumeSnap()
					key := chartcore.BarMotionKey{Owner: state, Revision: state.core.Revision, Visibility: s.Visibility(), Mode: chartcore.BarMode(o.Mode), Horizontal: o.Horizontal, Segmented: segmented, DomLo: d.value.Lo, DomHi: d.value.Hi}
					if guard.paused {
						guard.paused = false
						motionState.Settling = time.Time{}
					}
					motionState.Prepare(now, theme.DurationSlow, key, guard.still(), snap && motionState.Key.Horizontal == o.Horizontal, false)
					next := state.makeMarks(d, o, format, &layout)
					if len(next.keys) == 0 {
						motionState.Settling = time.Time{}
					} else if marks != nil && motionState.SettlingRemaining(now) > 0 {
						next.transition(marks, now)
					}
					marks = next
					return next
				})
				recomputeHit := func() {
					if !ptrPos.owned || !settled.Peek() || !area.Valid() {
						hitSeries.Set("")
						return
					}
					sz := area.Size().Peek()
					m := model.Peek()
					hitSeries.Set(m.hitSeries(s.SelectedIndex(), ptrPos.x, ptrPos.y, sz.Width, sz.Height, o.Horizontal, s.Series()))
				}
				ui.Effect(func() {
					m := model.Get()
					if m == nil || len(m.keys) == 0 {
						guard.clear()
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
					state.updates.cursor.Get()
					recomputeHit()
				})
				curHighlight := ""
				ui.Effect(func() {
					state.updates.data.Get()
					state.updates.cursor.Get()
					curHighlight = highlight()
					tokens.Get()
					area.Repaint()
				})
				ui.Box().Style(style.Position(style.Absolute), style.Insets(0), style.Overflow(style.Clip)).IgnoreInput(true).Children(func() {
					mount.ForStrings(func() []string {
						if m := model.Get(); m != nil {
							return m.keys
						}
						return nil
					}, func(key string) {
						mark := func() barMark {
							m := model.Get()
							if m == nil {
								return barMark{}
							}
							return m.byKey[key]
						}
						ui.Box().Label(func() string {
							v := mark()
							if v.target {
								state.targetLabels.Get()
								if goal, exists := state.core.Target(v.targetID); exists {
									return barTargetLabel(goal, i18n.TextFor(c.Locale(), "barTarget", nil)) + ": " + format(goal.Value)
								}
								return ""
							}
							return v.label
						}).Style(style.Dynamic(func() style.Attr { return mark().placement() }))
					})
				})
				reading = state.bindBarReadout(area, model, data, hitSeries, o, format)
				state.bindBarInput(area, effDisabled, o, &ptrPos, pointerOwned, recomputeHit, func() string {
					if r := reading.Get(); r != nil {
						return r.panel.accessibleText()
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
					ticks, value, band := d.ticks, d.value, state.core.Categories.Band
					baselineColor, gridColor, hoverColor := t.Chart.Baseline, t.Chart.Grid, t.Surface.Hover
					selected, numPoints := s.SelectedIndex(), len(s.Points())
					p.Clip(r, 0, func() {
						if !hideValueAxis {
							if horizontal {
								drawAxisGridV(p, r, ticks, baselineColor, gridColor)
							} else {
								drawAxisGridH(p, r, ticks, baselineColor, gridColor)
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
						if selected >= 0 && selected < numPoints {
							cat := band.Band(selected)
							// Without a bar, a filled band can look like an observation.
							if slices.ContainsFunc(m.byCat[selected], func(b barHitMark) bool { return b.numeric.Hi != b.numeric.Lo }) {
								p.Fill(uiRect(chartcore.BarHighlightBand(coreRect(r), cat, horizontal)), hoverColor, 6)
							} else if horizontal {
								drawDashedHLine(p, r.X, r.X+r.W, chart.Y(r, 1-cat.Mid()), 1, 3, 3, t.Chart.Cursor)
							} else {
								drawDashedVLine(p, chart.X(r, cat.Mid()), r.Y, r.Y+r.H, 1, 3, 3, t.Chart.Cursor)
							}
						}
						q := float32(1)
						if active := guard.active(p, r); !active && wake != nil {
							guard.deferSettle()
						} else if active && !motionState.Settling.IsZero() {
							q = m.progress(p.Now())
						}
						m.draw(p, r, q, state, o, curHighlight, selected, t)
						if q < 1 {
							guard.next(p)
						}
					})
				})
			}).Style(style.Height(o.Height), style.Width(style.Fill), style.MinWidth(0))
			if o.HideValueAxis {
				plot.Style(style.Padding(6, 4, 4, 4))
			} else {
				plot.Style(style.Padding(8, 14, 6, 4))
			}
			ui.Dynamic(func() {
				r := reading.Get()
				if r == nil || r.at.Fits {
					return
				}
				w := plot.Size().Get().Width
				if w == 0 {
					w = c.Size().Get().Width
				}
				ui.Box().Style(style.Width(style.Fill), style.Align(style.Center)).IgnoreInput(true).Children(func() {
					r.panel.render(ui.Column().Style(style.Width(min(r.panel.preferredWidth, w*.97)), style.MaxWidth(style.Percent(100)), style.MinWidth(0)))
				})
			})
			ui.Dynamic(func() {
				state.updates.data.Get()
				visible, known := s.HasVisibleAndKnown()
				if !visible {
					ui.Text(i18n.Live(c, "lineAllHidden")).Style(paintutil.SecondaryCaption(tokens), style.AlignSelf(style.Center))
				} else if !known {
					ui.Text(i18n.Live(c, "lineAllMissing")).Style(paintutil.SecondaryCaption(tokens), style.AlignSelf(style.Center))
				} else if !effDisabled.Get() && !o.HideHelp {
					ui.Text(help).Style(paintutil.SecondaryCaption(tokens))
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

func (state *BarChartState) bindBarInput(area ui.Element, disabled ui.Reader[bool], o BarChartOptions, ptrPos *barPointerPos, pointerOwned *ui.Signal[bool], recomputeHit func(), reading func() string) {
	var st chartcore.BarSelectState
	in := plotInput{owner: state, pointer: &st.PlotPointer, updates: &state.updates, disabled: disabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading, navigation: func(k ui.Key) chartcore.KeyAction {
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
			return state.SelectedID(), false
		}
		s := &state.core.Trend
		res := chartcore.StepBarSelection(&st, s.SelectedIndex(), state.core.Categories.Centers, func(i int) string { return s.Points()[i].ID }, chartcore.BarSelectInput{
			CategoriesRev: state.core.CategoriesRev, Horizontal: o.Horizontal, Interactive: !e.off, Over: e.over, Moved: e.moved, Held: e.held, Pressed: e.press, PressedInside: e.over, Clicked: e.click, LocalX: e.x, LocalY: e.y, BoundsW: e.w, BoundsH: e.h, Key: e.key, Activatable: o.OnActivate != nil,
		})
		s.SetSelectedIndex(res.Selected)
		*ptrPos = barPointerPos{owned: res.PointerOwned, x: e.x, y: e.y}
		pointerOwned.Set(res.PointerOwned)
		recomputeHit()
		return res.Activated, res.Announce
	}}
	in.bind(area)
}
