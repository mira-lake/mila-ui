package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PieChartOptions configures chart presentation and caller callbacks.
// Chain Element.Disabled on the returned element to disable the chart.
type PieChartOptions struct {
	// Label names the chart in the visible header and accessibility tree.
	Label prop.Text
	// Description provides supplementary accessible context for the chart plot.
	Description prop.Text
	// Unit appends a measurement unit to the header, readouts, and accessible values.
	Unit prop.Text
	// CenterLabel sets the secondary caption beneath the center total in Donut mode.
	CenterLabel prop.Text
	// Error reports a host error message while keeping existing slices visible.
	Error prop.Text
	// SelectedID is a host-owned selection, independent of inspection.
	SelectedID prop.Text
	// Loading indicates an in-flight host refresh while keeping adopted slices visible.
	Loading prop.Bool

	// Height sets the plot height in DIPs; non-positive values default to 260 DIPs.
	Height float32
	// Donut renders a hollow ring with an optional center summary instead of a solid disc when true.
	Donut bool
	// ShowTotal displays the visible sum inside the center of a Donut chart when true.
	ShowTotal bool
	// HideLegend omits the interactive category legend list when true.
	HideLegend bool
	// HideReadout omits the auxiliary inspection readout bar when true.
	HideReadout bool
	// FormatValue formats numeric values for the center total, readouts, and accessible readings; nil uses the default formatter.
	FormatValue func(float64) string
	// OnInspect reports user inspection changes and clearing when the
	// inspected category is removed or hidden.
	// Direct Inspect calls do not emit callbacks.
	OnInspect func(categoryID string)
	// OnActivate reports sector clicks. Enter activates the highlighted
	// legend item or, if none is highlighted, the inspected category.
	OnActivate func(categoryID string)
}

// PieChart composes native pie sectors, focus and legend controls.
// Reading does not apply a filter; only click/Enter emits OnActivate.
func PieChart(s *PieChartState, o PieChartOptions) ui.Element {
	c := ui.Current()
	if s == nil {
		panic("chart: PieChart requires a non-nil *PieChartState")
	}
	if !kernelbase.PosFinite32(o.Height) {
		o.Height = 260
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	s.updates.bind(s, o.OnInspect)
	reduced := motion.Reduced()
	tokens := theme.TokensOf()

	return chartRoot(func(_ ui.Element, effDisabled ui.Reader[bool]) {
		keyboard := ui.NewSignal(false)
		legend := (header{
			keyboard: keyboard,
			state:    &s.core.Legend,
			updates:  &s.updates,
			colors:   func() []style.Color { return s.itemColors },
			label:    o.Label,
			unit:     o.Unit,
			hide:     o.HideLegend,
			disabled: effDisabled,
			change:   func(id string, on bool) bool { return s.SetItemVisible(id, on) },
		}).build()

		plotBody(o.Height, o.Loading, o.Error, func() string {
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
				return s.core.ActiveItemID(legend(), prop.ReadText(o.SelectedID))
			})
			statusText := func() string {
				g := geometry.Get()
				switch chartcore.PieStatus(g) {
				case chartcore.PieStatusAllHidden:
					return i18n.TextFor(c.Locale(), "lineAllHidden", nil)
				case chartcore.PieStatusUnknown:
					return i18n.TextFor(c.Locale(), "pieUnknown", nil)
				case chartcore.PieStatusZero:
					return i18n.TextFor(c.Locale(), "pieZero", nil)
				}
				return ""
			}
			area := ui.Box().Style(style.Width(style.Fill), style.Height(o.Height)).Role(ui.RoleGroup)
			mount.BindLabel(area, o.Label)
			mount.BindDescription(area, o.Description)
			ui.OnCleanup(func() { area = ui.Element{} })
			var animation pieChartPaint
			var start motionStart
			guard := bindPlotMotion(area, effDisabled, reduced, func() {
				animation.core.StopMotion()
				start.clear()
			})
			ui.Effect(func() {
				g := geometry.Get()
				if guard.paused {
					guard.settle()
				}
				changed := animation.prepare(start.sample(c.Now()), g, guard.still() || len(g.IDs) == 0)
				start.prepare(changed, animation.core.Started)
				if animation.core.Started.IsZero() {
					guard.clear()
				}
				area.Repaint()
			})
			curSelectedID := ""
			curHasStatus := false
			ui.Effect(func() {
				active.Get()
				curSelectedID = prop.ReadText(o.SelectedID)
				curHasStatus = statusText() != ""
				tokens.Get()
				s.updates.data.Get()
				area.Repaint()
			})
			reading := func() string {
				g := geometry.Get()
				if item, _, ok := s.core.Item(active.Get()); ok && !effDisabled.Get() {
					unit := prop.ReadText(o.Unit)
					text := chartcore.FormatPieReading(item.Label, g, item.Values[0], format, unit, i18n.TextFor(c.Locale(), "lineMissing", nil))
					if s.filteredShare(g) {
						text += " · " + i18n.TextFor(c.Locale(), "pieTotal", nil) + " " + chartcore.WithUnit(format(g.Total), unit)
					}
					return text
				}
				return statusText()
			}
			var layout uint64
			var ptr chartcore.PlotPointer
			in := plotInput{owner: s, paintedLayout: &layout, pointer: &ptr, updates: &s.updates, disabled: effDisabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading,
				legendHighlight: legend,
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
					if e.key != chartcore.KeyNone && !e.blur {
						keyboard.Set(true)
					} else if e.moved {
						keyboard.Set(false)
					}
					if e.enter && ui.Untrack(legend) != "" {
						return active.Peek(), false
					}
					res := chartcore.StepPieSelection(&ptr, s.InspectedID(), geometry.Peek().Visible, func(id string) bool { return s.ItemVisible(id) }, func() string { return animation.paintedSectorAt(e.x, e.y) }, chartcore.PieSelectInput{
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
				t := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				selected, highlight := curSelectedID, active.Peek()
				q := 1.0
				if guard.active(p, r) {
					start.align(&animation.core.Started, p.Now())
					q = animation.progress(p.Now())
				} else {
					start.clear()
				}
				gridColor, selectionColor := t.Chart.Grid, t.Text.Primary
				layout = s.layoutRevision()
				paths := animation.sectorPaths(q, r, innerRatio)
				if curHasStatus {
					animation.empty.reset(r, innerRatio, 0, chartcore.Slice{End: 2 * math.Pi})
					p.FillPath(animation.empty.path, gridColor)
					return
				}
				for i := range paths {
					color := paintutil.Color(p.Theme(), seriesColorAt(&s.core.Legend, s.itemColors, t, g.Indices[i]))
					isActive := highlight != "" && highlight == g.IDs[i]
					isSelected := selected == g.IDs[i]
					color = themerecipe.ChartPieSectorFill(t, color, highlight != "" && !isActive, isSelected)
					if animation.core.Enter && q < 1 {
						color = color.Alpha(float32(.5 + .5*q))
					}
					drawPath := paths[i].paintPath(r, innerRatio, isActive || isSelected)
					p.FillPath(drawPath, color)
					if isSelected {
						p.StrokePath(drawPath, 1.75, selectionColor)
					}
				}
				if q < 1 {
					guard.next(p)
				}
			})

			plotNotice := ui.NewMemo(func() plotNoticeLayout {
				activeID, status := active.Get(), statusText()
				if status == "" || (!o.HideReadout && activeID == "") {
					return plotNoticeLayout{}
				}
				t := tokens.Get()
				sz := area.Size().Get()
				plotW, plotH := sz.Width, sz.Height
				if plotH <= 0 {
					plotH = o.Height
				}
				if plotW <= 0 {
					plotW = c.Size().Get().Width
				}
				if plotW <= 0 {
					plotW = plotH
				}
				var obstacles []chartcore.Rect
				preferBottom := false
				if o.Donut && o.ShowTotal {
					if center := chartcore.PieDonutCenterLayout(plotW, plotH, innerRatio, t.Typography.Micro); center.Show {
						preferBottom = true
						centerH := center.ValueSize * 1.4
						if center.ShowLabel {
							centerH += center.LabelSize*1.4 + center.Gap
						}
						if center.ShowMeta {
							centerH += center.LabelSize*1.4 + center.Gap
						}
						halfW := center.MaxWidth/2 + plotObstacleMargin
						halfH := centerH/2 + plotObstacleMargin
						obstacles = append(obstacles, chartcore.Rect{
							X: plotW/2 - halfW,
							Y: plotH/2 - halfH,
							W: 2 * halfW,
							H: 2 * halfH,
						})
					}
				}
				return computePlotNotice(c, []string{status}, t, plotW, plotH, obstacles, preferBottom, true)
			})
			area.Children(func() {
				if o.Donut && o.ShowTotal {
					ui.Dynamic(func() {
						t := tokens.Get()
						sz := area.Size().Get()
						plotW, plotH := sz.Width, sz.Height
						if plotH <= 0 {
							plotH = o.Height
						}
						if plotW <= 0 {
							plotW = plotH
						}
						center := chartcore.PieDonutCenterLayout(plotW, plotH, innerRatio, t.Typography.Micro)
						if !center.Show {
							return
						}
						activeID, g := active.Get(), geometry.Get()
						missingText := i18n.TextFor(c.Locale(), "lineMissing", nil)
						unit := prop.ReadText(o.Unit)
						label := prop.ReadText(o.CenterLabel)
						if label == "" {
							label = i18n.TextFor(c.Locale(), "pieTotal", nil)
						}
						value := missingText
						meta := unit
						if activeID != "" {
							if item, _, ok := s.core.Item(activeID); ok {
								label = item.Label
								var share string
								value, share = chartcore.FormatPieItem(g, item.Values[0], format, "", missingText)
								meta = share
								if !math.IsNaN(item.Values[0]) && unit != "" {
									meta = unit + " · " + share
								}
							}
						} else if g.Complete && len(g.Visible) > 0 {
							value = format(g.Total)
						}
						chart.Anchor(.5, .5, style.Center, style.Center, func() {
							ui.Column().Style(style.Width(center.MaxWidth), style.Align(style.Center), style.Gap(center.Gap)).Children(func() {
								if center.ShowLabel {
									ui.Text(label).Style(style.FontSize(center.LabelSize), style.FontWeight(500), style.TextColor(t.Text.Secondary), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(center.MaxWidth))
								}
								ui.Text(value).Style(style.FontSize(center.ValueSize), style.FontWeight(700), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(center.MaxWidth))
								if center.ShowMeta && meta != "" {
									ui.Text(meta).Style(style.FontSize(center.LabelSize), style.TextColor(t.Text.Tertiary), style.FontFeatures("tnum"), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(center.MaxWidth))
								}
							})
						}).IgnoreInput(true)
					})
				}
				mountPlotNotice(plotNotice, tokens)
			})
			readoutMinH := ui.NewMemo(func() float32 {
				if o.HideReadout {
					return 0
				}
				s.updates.data.Get()
				t := tokens.Get()
				minH := float32(26)
				plotW := area.Size().Get().Width
				if plotW <= 0 {
					plotW = c.Size().Get().Width
				}
				if plotW > 0 && plotW < 26*t.Typography.Caption && len(s.core.Legend.Series()) > 1 {
					minH = max(minH, 2*(t.Typography.Caption*theme.LineHeightCaption+theme.SpaceMicro))
				}
				if plotW > 0 && len(s.core.Legend.Series()) > 0 {
					minH = max(minH, captionHeightForWidth(c, i18n.TextFor(c.Locale(), "lineAllHidden", nil), t, plotW))
				}
				return minH
			})
			ui.Dynamic(func() {
				if o.HideReadout {
					return
				}
				activeID, g, status := active.Get(), geometry.Get(), statusText()
				missingText := i18n.TextFor(c.Locale(), "lineMissing", nil)
				unit := prop.ReadText(o.Unit)
				pieReadoutStrip(c, s, g, area.Size(), readoutMinH.Get(), activeID, status, format, unit, missingText)
			})
			mount.OptionalText(o.Description, paintutil.SecondaryCaption(tokens))
		})
	})
}

func (s *PieChartState) filteredShare(g *chartcore.PieGeometry) bool {
	return len(g.Visible) < len(s.core.Legend.Series()) && chartcore.PieStatus(g) == chartcore.PieStatusOK
}

func pieReadoutStrip(c *ui.Context, s *PieChartState, g *chartcore.PieGeometry, plot ui.Reader[ui.Size], minHeight float32, activeID, status string, format func(float64) string, unit, missingText string) {
	t := theme.TokensOf().Get()
	filtered := s.filteredShare(g)
	strip := ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Align(style.Center), style.Gap(8), style.MinHeight(minHeight))
	if filtered && plot.Get().Width < 26*t.Typography.Caption && activeID != "" {
		strip.Style(style.Direction(style.Vertical), style.Gap(theme.SpaceMicro))
	}
	strip.Children(func() {
		if activeID != "" {
			if item, idx, ok := s.core.Item(activeID); ok {
				color := seriesColorAt(&s.core.Legend, s.itemColors, t, idx)
				value, share := chartcore.FormatPieItem(g, item.Values[0], format, unit, missingText)
				if filtered {
					share = i18n.TextFor(c.Locale(), "pieVisibleShare", map[string]any{"share": share})
				}
				ui.Row().Style(style.Gap(8), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.NoShrink(true), style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Background(color))
					ui.Text(item.Label).Style(style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(t.Typography.Caption), style.FontWeight(500), style.TextColor(t.Text.Primary))
					ui.Text(value).Style(style.NoShrink(true), style.SingleLine(true), style.FontSize(t.Typography.Caption), style.FontWeight(600), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"))
				})
				tag.Tag(share, tag.Options{
					Size:       tag.Micro,
					Pill:       true,
					Borderless: true,
					Color:      func() style.Color { return color },
				}).Style(style.FontFeatures("tnum"))
				return
			}
		}
		if status != "" {
			ui.Text(status).Style(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary), style.TextAlign(style.Center))
			return
		}
		totalText := chartcore.WithUnit(format(g.Total), unit)
		ui.Text(i18n.TextFor(c.Locale(), "pieTotal", nil)).Style(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
		ui.Text(totalText).Style(style.FontSize(t.Typography.Caption), style.FontWeight(600), style.TextColor(t.Text.Primary), style.FontFeatures("tnum"))
	})
}
