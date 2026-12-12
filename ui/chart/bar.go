package chart

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarChartMode places visible series side by side (BarGrouped, the default),
// stacks positive and negative values separately (BarStacked), or shows each
// nonnegative part as a share of its category’s visible total (BarNormalized).
type BarChartMode uint8

const (
	BarGrouped BarChartMode = iota
	BarStacked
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
type BarChartOptions struct {
	RangeFunc func() *LineChartRange
	// Reactive fields override the corresponding static options.
	DisabledFunc, ReduceMotionFunc, LoadingFunc func() bool
	ErrorFunc                                   func() string
	HorizontalFunc                              func() bool
	HighlightSeriesIDFunc                       func() string
	Label, Description, Unit                    string
	Height                                      float32
	Mode                                        BarChartMode
	Horizontal                                  bool
	Segmented                                   bool // Draws stacked/normalized bars as gapped rounded blocks with a minimum visible segment floor and zero-day slots.
	HideLabel                                   bool // Omits the visible title and unit header while preserving Label and Unit for assistive readings.
	HideValueAxis                               bool // Omits numeric value axis ticks, gridlines and baseline rules while retaining category labels.
	HideHelp                                    bool // Omits the visible footer inspection caption while preserving assistive keyboard instructions.
	ShowShares                                  bool // Appends visible nonnegative percentage shares to stacked bar readouts.
	SortReadoutByValue                          bool // Orders visible series descending in the category readout and omits zero-value series on complete categories.
	HideLegend, Disabled, ReduceMotion          bool
	Loading                                     bool
	Error                                       string
	HighlightSeriesID                           string          // External series ID to emphasize across categories; built-in legend hover takes precedence while active.
	Range                                       *LineChartRange // Overrides the axis of grouped and stacked bars.
	NegativeColor                               style.Color
	FormatValue                                 func(float64) string
	OnInspect, OnActivate                       func(categoryID string)
	OnVisibilityChange                          func(seriesID string, visible bool)
}

type barPointerState struct {
	owned bool
	x, y  float32
}

type barModel struct {
	status     string
	value      chartcore.Linear
	ticks      []chartcore.Tick
	geometry   *chartcore.AreaGeometry
	horizontal bool
}

func (state *BarChartState) model(o BarChartOptions, horizontal bool, domain *LineChartRange) *barModel {
	state.updates.data.Get()
	s := &state.core.Trend
	if len(s.Points()) == 0 || len(s.Series()) == 0 {
		return &barModel{status: "empty"}
	}
	if o.Mode == BarNormalized {
		domain = nil
	}
	rng, has := coreRange(domain)
	if !chartcore.ValidRange(rng, has) {
		return &barModel{status: "lineInvalidRange"}
	}
	mode := chartcore.BarMode(o.Mode)
	g := state.core.BarGeometry(mode)
	if !g.Valid || o.Mode == BarNormalized && len(state.core.Targets) > 0 {
		return &barModel{status: "barInvalidData"}
	}
	y, ticks := state.core.BarScale(g, mode, o.HideValueAxis, rng, has, o.FormatValue)
	return &barModel{value: y, ticks: ticks, geometry: g, horizontal: horizontal}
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
	disabled := readers.Live(o.Disabled, o.DisabledFunc)
	reduced := motion.Reduced(readers.Live(o.ReduceMotion, o.ReduceMotionFunc))
	horiz := readers.Live(o.Horizontal, o.HorizontalFunc)
	domain := readers.Live(o.Range, o.RangeFunc)
	external := readers.Live(o.HighlightSeriesID, o.HighlightSeriesIDFunc)
	data := ui.NewMemo(func() *barModel { return state.model(o, horiz(), domain()) })
	return chartRoot(disabled, func() {
		title, unit := o.Label, o.Unit
		if o.HideLabel {
			title, unit = "", ""
		}
		legend := (header{state: s, updates: &state.updates, colors: func() []style.Color { return state.seriesColors }, label: title, unit: unit, hide: o.HideLegend, disabled: disabled, reduced: reduced.Get, change: state.SetSeriesVisible, onChange: o.OnVisibilityChange, target: func() string {
			state.targetLabels.Get()
			if len(state.core.Targets) > 0 && o.Mode != BarNormalized {
				return chartcore.TargetsLegendLabel(state.core.Targets, i18n.Text("barTarget", nil))
			}
			return ""
		}}).build()
		highlight := func() string {
			if v := legend(); v != "" {
				return v
			}
			if v := external(); v != "" && s.SeriesVisible(v) {
				return v
			}
			return ""
		}
		plotBody(func() float32 { return o.Height }, readers.Live(o.Loading, o.LoadingFunc), readers.Live(o.Error, o.ErrorFunc), func() string { return data.Get().status }, func() {
			targetLabel := i18n.Text("barTarget", nil)
			vHelp, hHelp := i18n.Text("barInspectVerticalHelp", nil), i18n.Text("lineInspectHelp", nil)
			var area ui.Element
			fit := plotAxisFit{ctx: c, tokens: tokens}
			axes := chart.Axes{Gap: 8, Label: axisLabel(horiz), Ticks: func(side chart.Side) []chart.Tick {
				d := data.Get()
				if d.status != "" {
					return nil
				}
				left, bottom := state.uiCategoryTicks()
				if side == chart.Left {
					if d.horizontal {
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
				if d.horizontal {
					if o.HideValueAxis {
						return nil
					}
					_, ticks, _ := fit.fitNumericBottom(state, d.ticks, width)
					return ticks
				}
				_, ticks, _ := fit.fitCategories(state, state.core.CategoriesRev, state.core.Categories.Bottom, bottom, width)
				return ticks
			}}
			help := func() string {
				if horiz() {
					return vHelp
				}
				return hHelp
			}
			var reading *ui.Memo[*barReading]
			plot := chart.Plot(axes, func(el ui.Element) {
				area = el.Role(ui.RoleGroup).Label(o.Label).Description(func() string {
					if !o.HideHelp || disabled() {
						return o.Description
					}
					if o.Description == "" {
						return help()
					}
					return o.Description + ". " + help()
				})
				pointer := ui.NewSignal(barPointerState{})
				pointerOwned := ui.NewMemo(func() bool { return pointer.Get().owned })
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
				guard := bindPlotMotion(area, disabled, reduced, stop)
				ui.OnCleanup(func() {
					if wake != nil {
						wake()
					}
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
						if d.horizontal {
							extent = size.Width
						}
						layout.Observe(extent, d.horizontal)
					}
					now := c.Now()
					snap := layout.ConsumeSnap()
					key := chartcore.BarMotionKey{Owner: state, Revision: state.core.Revision, Visibility: s.Visibility(), Mode: chartcore.BarMode(o.Mode), Horizontal: d.horizontal, Segmented: segmented, DomLo: d.value.Lo, DomHi: d.value.Hi}
					if guard.paused {
						guard.paused = false
						motionState.Settling = time.Time{}
					}
					motionState.Prepare(now, theme.DurationSlow, key, guard.still(), snap && motionState.Key.Horizontal == d.horizontal, false)
					next := state.makeMarks(d, o, format, &layout)
					if len(next.keys) == 0 {
						motionState.Settling = time.Time{}
					} else if marks != nil && motionState.SettlingRemaining(now) > 0 {
						next.transition(marks, now)
					}
					marks = next
					return next
				})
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
				ui.Effect(func() { state.updates.cursor.Get(); highlight(); tokens.Get(); area.Repaint() })
				ui.Box().Style(style.Position(style.Absolute), style.Insets(0), style.Overflow(style.Clip)).IgnoreInput(true).Children(func() {
					ui.For(func() []any {
						if m := model.Get(); m != nil {
							return m.keys
						}
						return nil
					}, func(k any) any { return k }, func(key any) {
						mark := func() barMark {
							m := model.Get()
							if m == nil {
								return barMark{}
							}
							return m.byKey[key]
						}
						ui.Box().Label(func() string {
							if tk, ok := key.(barTargetKey); ok {
								state.targetLabels.Get()
								model.Get()
								if goal, exists := state.core.Target(tk.pointID); exists {
									return barTargetLabel(goal, targetLabel) + ": " + format(goal.Value)
								}
								return ""
							}
							return mark().label
						}).Style(style.Dynamic(func() style.Attr { return mark().placement() }))
					})
				})
				reading = state.bindBarReadout(area, model, data, pointer, settled, o, format)
				state.bindBarInput(area, disabled, horiz, o, pointer, func() string {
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
					t := theme.TokensPtrFor(p.Theme())
					horizontal, hideValueAxis := d.horizontal, o.HideValueAxis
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
						// Subtle hover/focus highlight band behind the inspected category.
						if selected >= 0 && selected < numPoints {
							p.Fill(uiRect(chartcore.BarHighlightBand(coreRect(r), band.Band(selected), horizontal)), hoverColor, 6)
						}
						q := float32(1)
						if active := guard.active(p, r); !active && wake != nil {
							guard.deferSettle()
						} else if active && !motionState.Settling.IsZero() {
							q = m.progress(p.Now())
						}
						m.draw(p, r, q, state, o, ui.Untrack(highlight), selected, t)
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
				t := tokens.Get()
				st := style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
				if !visible {
					ui.Text(i18n.Text("lineAllHidden", nil)).Style(st, style.AlignSelf(style.Center))
				} else if !known {
					ui.Text(i18n.Text("lineAllMissing", nil)).Style(st, style.AlignSelf(style.Center))
				} else if !disabled() && !o.HideHelp {
					ui.Text(help).Style(st)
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

func (state *BarChartState) bindBarInput(area ui.Element, disabled, horiz func() bool, o BarChartOptions, pointer *ui.Signal[barPointerState], reading func() string) {
	var st chartcore.BarSelectState
	in := plotInput{owner: state, pointer: &st.PlotPointer, updates: &state.updates, disabled: disabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading, navigation: func(k ui.Key) chartcore.KeyAction {
		if !horiz() {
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
			CategoriesRev: state.core.CategoriesRev, Horizontal: horiz(), Interactive: !e.off, Over: e.over, Moved: e.moved, Held: e.held, Pressed: e.press, PressedInside: e.over, Clicked: e.click, LocalX: e.x, LocalY: e.y, BoundsW: e.w, BoundsH: e.h, Key: e.key, Activatable: o.OnActivate != nil,
		})
		s.SetSelectedIndex(res.Selected)
		pointer.Set(barPointerState{owned: res.PointerOwned, x: e.x, y: e.y})
		return res.Activated, res.Announce
	}}
	in.bind(area)
}
