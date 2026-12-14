package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PieChartOptions configures chart presentation and caller callbacks.
type PieChartOptions struct {
	// Reactive fields override the corresponding static options.
	DisabledFunc, ReduceMotionFunc, LoadingFunc func() bool
	ErrorFunc                                   func() string
	SelectedIDFunc                              func() string
	Label, Description, Unit                    string
	Height                                      float32
	Donut, ShowTotal                            bool
	CenterLabel                                 string
	HideLegend, Disabled, ReduceMotion          bool
	HideReadout                                 bool
	Loading                                     bool
	Error                                       string
	// SelectedID is a host-owned selection, independent of inspection.
	SelectedID            string
	FormatValue           func(float64) string
	OnInspect, OnActivate func(categoryID string)
}

// PieChart composes native pie sectors, focus and legend controls.
// Reading does not apply a filter; only click/Enter emits OnActivate.
func PieChart(s *PieChartState, o PieChartOptions) ui.Element {
	c := ui.Current()
	if s == nil {
		panic("chart: PieChart requires a non-nil *PieChartState")
	}
	if !chartcore.FinitePositive(o.Height) {
		o.Height = 260
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	s.updates.init()
	disabled := readers.Live(o.Disabled, o.DisabledFunc)
	reduced := motion.Reduced(readers.Live(o.ReduceMotion, o.ReduceMotionFunc))
	selectedID := readers.Live(o.SelectedID, o.SelectedIDFunc)
	tokens := theme.TokensOf()
	return chartRoot(disabled, func() {
		legend := (header{state: &s.core.Legend, updates: &s.updates, colors: func() []style.Color { return s.itemColors }, label: o.Label, unit: o.Unit, hide: o.HideLegend, disabled: disabled, reduced: reduced.Get, change: func(id string, on bool) bool {
			before := s.InspectedID()
			ok := s.SetItemVisible(id, on)
			if before != s.InspectedID() && o.OnInspect != nil {
				o.OnInspect(s.InspectedID())
			}
			return ok
		}}).build()
		plotBody(func() float32 { return o.Height }, readers.Live(o.Loading, o.LoadingFunc), readers.Live(o.Error, o.ErrorFunc), func() string {
			s.updates.data.Get()
			if len(s.core.Legend.Series()) == 0 {
				return "empty"
			}
			return ""
		}, func() {
			geometry := ui.NewMemo(func() *chartcore.PieGeometry { s.updates.data.Get(); return s.core.Composition(o.Donut) })
			active := ui.NewMemo(func() string {
				s.updates.data.Get()
				s.updates.cursor.Get()
				return s.core.ActiveItemID(legend(), selectedID())
			})
			statusText := func() string {
				g := geometry.Get()
				status := ""
				switch chartcore.PieStatus(g) {
				case chartcore.PieStatusAllHidden:
					status = i18n.TextFor(c.Locale(), "lineAllHidden", nil)
				case chartcore.PieStatusUnknown:
					status = i18n.TextFor(c.Locale(), "pieUnknown", nil)
				case chartcore.PieStatusZero:
					status = i18n.TextFor(c.Locale(), "pieZero", nil)
				}
				return status
			}
			area := ui.Box().Style(style.Width(style.Fill), style.Height(o.Height)).Role(ui.RoleGroup).Label(o.Label).Description(o.Description)
			var animation pieChartPaint
			var start motionStart
			guard := bindPlotMotion(area, disabled, reduced, animation.core.StopMotion)
			ui.Effect(func() {
				g := geometry.Get()
				if guard.paused {
					guard.settle()
				}
				before := animation.core.Started
				animation.prepare(start.sample(c.Now()), g, guard.still() || len(g.IDs) == 0)
				start.prepare(before, animation.core.Started)
				if animation.core.Started.IsZero() {
					guard.clear()
				}
				area.Repaint()
			})
			ui.Effect(func() { active.Get(); tokens.Get(); s.updates.data.Get(); area.Repaint() })
			missingText := i18n.Text("lineMissing", nil)
			reading := func() string {
				g := geometry.Get()
				if item, _, ok := s.core.Item(active.Get()); ok && !disabled() {
					return chartcore.FormatPieReading(item.Label, g, item.Values[0], format, o.Unit, missingText)
				}
				return ""
			}
			var ptr chartcore.PlotPointer
			in := plotInput{owner: s, pointer: &ptr, updates: &s.updates, disabled: disabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading,
				navigation: func(k ui.Key) chartcore.KeyAction {
					switch k {
					case ui.KeyDown:
						return chartcore.KeyNext
					case ui.KeyUp:
						return chartcore.KeyPrev
					}
					return horizontalKeys(k)
				},
				step: func(e plotEvent) (string, bool) {
					res := chartcore.StepPieSelection(&ptr, s.InspectedID(), geometry.Peek().Visible, s.ItemVisible, func() string { return animation.paintedSectorAt(e.x, e.y) }, chartcore.PieSelectInput{
						Interactive: !e.off, Over: e.over, Moved: e.moved, Held: e.held, Clicked: e.click, Key: e.key, Enter: e.enter,
					})
					s.core.SetInspectedID(res.Inspected)
					return res.Activated, res.Announce
				},
			}
			in.bind(area)
			innerRatio := float32(0)
			if o.Donut {
				innerRatio = .63
			}
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				g := geometry.Peek()
				t := *theme.TokensPtrFor(p.Theme())
				selected, highlight := ui.Untrack(selectedID), active.Peek()
				q := 1.0
				if guard.active(p, r) {
					start.align(&animation.core.Started, p.Now())
					q = animation.progress(p.Now())
				}
				gridColor, canvasColor, selectionColor := t.Chart.Grid, t.Surface.Canvas, t.Text.Primary
				paths := animation.sectorPaths(q, r, innerRatio)
				if ui.Untrack(statusText) != "" {
					animation.empty.reset(r, innerRatio, 0, chartcore.Slice{End: 2 * math.Pi})
					p.FillPath(animation.empty.path, gridColor)
					return
				}
				for i := range paths {
					color := p.Theme().Resolve(seriesColorAt(&s.core.Legend, s.itemColors, t, g.Indices[i]))
					active := highlight != "" && highlight == g.IDs[i]
					isSelected := selected == g.IDs[i]
					if highlight != "" && !active {
						if isSelected {
							color = color.Mix(canvasColor, .15)
						} else {
							color = color.Mix(canvasColor, .52)
						}
					}
					if animation.core.Enter && q < 1 {
						color = color.Alpha(float32(.5 + .5*q))
					}
					drawPath := paths[i].paintPath(r, innerRatio, active || isSelected)
					p.FillPath(drawPath, color)
					if isSelected {
						p.StrokePath(drawPath, 1.75, selectionColor)
					}
				}
				if q < 1 {
					guard.next(p)
				}
			})

			area.Children(func() {
				ui.Dynamic(func() {
					t := tokens.Get()
					activeID, g := active.Get(), geometry.Get()
					if o.Donut && o.ShowTotal {
						label := o.CenterLabel
						if label == "" {
							label = i18n.Text("pieTotal", nil)
						}
						value := missingText
						meta := o.Unit
						if activeID != "" {
							if item, _, ok := s.core.Item(activeID); ok {
								label = item.Label
								var share string
								value, share = chartcore.FormatPieItem(g, item.Values[0], format, "", missingText)
								meta = share
								if !math.IsNaN(item.Values[0]) && o.Unit != "" {
									meta = o.Unit + " · " + share
								}
							}
						} else if g.Complete && len(g.Visible) > 0 {
							value = format(g.Total)
						}
						chart.Anchor(.5, .5, style.Center, style.Center, func() {
							ui.Column().Style(style.Width(120), style.Align(style.Center), style.Gap(2)).Children(func() {
								ui.Text(label).Style(style.FontSize(t.Typography.Micro), style.FontWeight(500), style.TextColor(t.Text.Secondary), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(120))
								ui.Text(value).Style(style.FontSize(26), style.FontWeight(700), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(120))
								if meta != "" {
									ui.Text(meta).Style(style.FontSize(t.Typography.Micro), style.TextColor(t.Text.Tertiary), style.FontFeatures("tnum"), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(120))
								}
							})
						}).IgnoreInput(true)
					}
				})
			})
			ui.Dynamic(func() {
				t := tokens.Get()
				activeID, g, status := active.Get(), geometry.Get(), statusText()
				if !o.HideReadout {
					pieReadoutStrip(s, g, activeID, status, format, o.Unit, missingText)
				}
				if status != "" && activeID != "" {
					ui.Text(status).Style(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary), style.AlignSelf(style.Center))
				}
				if o.Description != "" {
					ui.Text(o.Description).Style(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
				}
			})
		})
	})
}

func pieReadoutStrip(s *PieChartState, g *chartcore.PieGeometry, activeID, status string, format func(float64) string, unit, missingText string) {
	t := *theme.TokensOf().Get()
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Align(style.Center), style.Gap(8), style.MinHeight(26)).Children(func() {
		if activeID != "" {
			if item, idx, ok := s.core.Item(activeID); ok {
				color := seriesColorAt(&s.core.Legend, s.itemColors, t, idx)
				value, share := chartcore.FormatPieItem(g, item.Values[0], format, unit, missingText)
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Background(color))
				ui.Text(item.Label).Style(style.FontSize(t.Typography.Caption), style.FontWeight(500), style.TextColor(t.Text.Primary))
				ui.Text(value).Style(style.FontSize(t.Typography.Caption), style.FontWeight(600), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"))
				tag.Tag(share, tag.Options{
					Size:       tag.TagMicro,
					Pill:       true,
					Borderless: true,
					Color:      func() style.Color { return color },
				}).Style(style.FontFeatures("tnum"))
				return
			}
		}
		if status != "" {
			ui.Text(status).Style(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
			return
		}
		totalText := chartcore.WithUnit(format(g.Total), unit)
		ui.Text(i18n.Text("pieTotal", nil)).Style(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
		ui.Text(totalText).Style(style.FontSize(t.Typography.Caption), style.FontWeight(600), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"))
	})
}
