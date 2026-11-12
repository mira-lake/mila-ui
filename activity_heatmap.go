package mila

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// ActivityHeatmapOptions controls a calendar chart. The host owns Label, Unit,
// snapshots and all selection effects. Color tints the four nonzero levels;
// zero uses the theme surface. Thresholds are three increasing positive upper
// bounds; an all-zero array selects quarters of the peak. Invalid arrays fall
// back to that automatic scale. Legend emphasis changes no underlying values.
type ActivityHeatmapOptions struct {
	Label, Unit                        string
	Color                              ui.Color
	Thresholds                         [3]float64
	WeekStartsOn                       time.Weekday // Sunday (default) or Monday.
	ShowLegend, ReduceMotion, Disabled bool
	Loading                            bool
	Error                              string // A failed/loading read retains the previous visible snapshot.
	OnSelect                           func(HeatmapDay)
	// FormatValue formats the exact total before native digit transitions. Nil uses %g.
	FormatValue func(float64) string
}

const (
	heatmapPitch float32 = 12 // Dense calendar geometry: 9-DIP cells and 3-DIP gaps.
	heatmapCell  float32 = 9
	heatmapSweep         = 600 * time.Millisecond
)

type heatmapMotion struct {
	revision           uint64
	colors             [5]ui.Color
	thresholds         [3]float64
	week               time.Weekday
	started            time.Time
	from, to           [366]ui.Color
	total              float64
	totalDown          bool
	initial            bool
	handles            [366]ui.Handle
	highlight          int // 0 means no emphasis; 1–5 name the five legend levels.
	dismissed          string
	scroll             ui.ScrollState
	lastReadout        string
	keyboardReadout    bool
	pointerKnown       bool
	pointerX, pointerY float32
}

func heatmapScale(s *ActivityHeatmapState, requested [3]float64) [3]float64 {
	valid := requested[0] > 0 && requested[0] < requested[1] && requested[1] < requested[2] && !math.IsInf(requested[2], 0)
	if valid {
		return requested
	}
	peak := s.summary.Peak.Value
	return [3]float64{peak / 4, peak / 2, peak * .75}
}
func heatmapLevel(value float64, thresholds [3]float64) int {
	if value <= 0 {
		return 0
	}
	for i, bound := range thresholds {
		if value <= bound {
			return i + 1
		}
	}
	return 4
}
func heatmapPalette(c *ui.Context, accent ui.Color) [5]ui.Color {
	t := c.Theme()
	if accent.A == 0 {
		accent = t.Success
	}
	base := t.Surface
	return [5]ui.Color{base, base.Mix(accent, .25), base.Mix(accent, .5), base.Mix(accent, .75), accent}
}
func heatmapProgress(now, start time.Time, column, columns int, reduced bool) float32 {
	if reduced {
		return 1
	}
	delay := time.Duration(float64(column)/float64(max(1, columns-1))*280) * time.Millisecond
	progress := float32(now.Sub(start)-delay) / float32(320*time.Millisecond)
	return ui.EaseOut(max(0, min(1, progress)))
}

// ActivityHeatmap composes native chart marks, buttons, focus, scrolling and a
// single moving readout. Up/Down use the native roving focus group; Left/Right
// move a week, Home/End reach the range endpoints, Enter/Space select a date.
// Finite paint-only waves settle without rebuilding the view every frame.
func ActivityHeatmap(c *ui.Context, s *ActivityHeatmapState, o ActivityHeatmapOptions) ui.Element {
	t := c.Theme()
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Label(o.Label).Role(ui.RoleGroup).Busy(o.Loading)
	motion := ui.Local(root, "activity-heatmap", func() heatmapMotion { return heatmapMotion{} })
	// Native input observation leaves focus-group keys and button activation intact.
	// Compare window positions so keyboard-driven scrolling is not a mouse move.
	x, y, _ := root.PointerPosition()
	bounds := root.Bounds()
	x, y = x+bounds.X, y+bounds.Y
	if motion.pointerKnown && (x != motion.pointerX || y != motion.pointerY) {
		motion.keyboardReadout = false
	}
	motion.pointerX, motion.pointerY, motion.pointerKnown = x, y, true
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputKeyUp:
			motion.keyboardReadout = true
		case ui.InputPointerDown:
			motion.keyboardReadout = false
		}
	})
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	disabled := o.Disabled || o.Loading || o.Error != ""
	colors := heatmapPalette(c, o.Color)
	thresholds := heatmapScale(s, o.Thresholds)
	week := o.WeekStartsOn
	if week != time.Monday {
		week = time.Sunday
	}
	offset, columns := 0, 1
	if len(s.days) > 0 {
		offset = (int(s.dates[0].Weekday()) - int(week) + 7) % 7
		columns = (offset + len(s.days) + 6) / 7
	}
	if motion.revision != s.revision || motion.colors != colors || motion.thresholds != thresholds || motion.week != week {
		oldStart, initial := motion.started, motion.revision == 0
		for i, day := range s.days {
			progress := heatmapProgress(c.Now(), oldStart, (offset+i)/7, columns, reduced)
			motion.from[i] = motion.from[i].Mix(motion.to[i], progress)
			if initial {
				motion.from[i] = colors[0]
			}
			motion.to[i] = colors[heatmapLevel(day.Value, thresholds)]
		}
		motion.totalDown = s.summary.Total < motion.total
		motion.total = s.summary.Total
		motion.revision, motion.started, motion.colors, motion.thresholds, motion.week, motion.initial = s.revision, c.Now(), colors, thresholds, week, initial
	}
	if reduced {
		motion.started = c.Now().Add(-heatmapSweep)
	}
	root.Children(func() {
		if len(s.days) > 0 {
			ui.Row(c).Wrap().Gap(SpaceInline).AlignItems(ui.Center).Children(func() {
				format := o.FormatValue
				if format == nil {
					format = func(value float64) string { return fmt.Sprintf("%g", value) }
				}
				total := ui.Text(c, format(s.summary.Total)).MinWidth(64).NoWrap().FontSize(FontSection).FontWeight(600).TextColor(t.Text)
				if !reduced {
					total.ContentTransition(ui.ContentTransition{Numeric: true, Down: motion.totalDown, Animation: &ui.Animation{Duration: 350 * time.Millisecond}})
				}
				ui.Text(c, o.Unit).FontSize(FontBody).TextColor(c.Theme().TextMuted)
			})
		}
		if o.Loading {
			ui.Text(c, componentText(c, "heatmapLoading", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if o.Error != "" {
			ui.Text(c, o.Error).FontSize(FontCaption).TextColor(c.Theme().Danger)
		}
		if len(s.days) == 0 {
			ui.Text(c, componentText(c, "heatmapEmpty", nil)).FontSize(FontBody).TextColor(c.Theme().TextMuted).Padding(SpaceSection, 0)
			return
		}
		// Labels and cells share one horizontally scrollable coordinate system.
		viewport := ui.ScrollHorizontal(c).FillWidth().MinWidth(0).TrackScroll(&motion.scroll)
		viewWidth := motion.scroll.Bounds(c).W
		viewport.Children(func() {
			width := float32(columns) * heatmapPitch
			ui.Column(c).Width(width + 34).Shrink(0).Gap(SpaceInline).Children(func() {
				ui.Box(c).Margin(0, 0, 0, 34).Width(width).Height(18).Children(func() {
					for i, date := range s.dates {
						if i != 0 && date.Day() != 1 {
							continue
						}
						if i > 0 && (offset+i)/7 == 0 {
							continue
						}
						col := (offset + i) / 7
						if col > columns-3 && i != 0 {
							continue
						}
						text := date.Format("Jan")
						if c.Locale() != "en" && c.Locale() != "en-US" {
							text = fmt.Sprintf("%d月", date.Month())
						}
						ui.Text(c, text).Absolute().Left(float32(col) * heatmapPitch).Top(0).FontSize(FontCaption).TextColor(c.Theme().TextMuted).NoWrap()
					}
				})
				ticks := []chart.Tick{}
				for row := 0; row < 7; row++ {
					day := time.Weekday((int(week) + row) % 7)
					if day != time.Monday && day != time.Wednesday && day != time.Friday {
						continue
					}
					label := day.String()[:3]
					if c.Locale() != "en" && c.Locale() != "en-US" {
						label = []string{"日", "一", "二", "三", "四", "五", "六"}[day]
					}
					ticks = append(ticks, chart.Tick{At: 1 - (float32(row)*heatmapPitch+heatmapCell/2)/(7*heatmapPitch), Label: label})
				}
				active, focusedDay := -1, -1
				chart.Plot(c, chart.Axes{Left: ticks, Label: func(_ chart.Side, tick chart.Tick) {
					ui.Text(c, tick.Label).Width(22).FontSize(FontCaption).TextColor(c.Theme().TextMuted).NoWrap()
				}}, func(area ui.Element) {
					area.FocusGroup(ui.Vertical).Label(o.Label)
					for i, day := range s.days {
						col, row := (offset+i)/7, (offset+i)%7
						c.Key(day.Date)
						mark := chart.Rect(c, chart.Span{Lo: float32(col) / float32(columns), Hi: (float32(col) + heatmapCell/heatmapPitch) / float32(columns)}, chart.Span{Lo: 1 - (float32(row)+heatmapCell/heatmapPitch)/7, Hi: 1 - float32(row)/7})
						mark.Children(func() {
							cell := ui.ButtonBase(c).Fill().Padding(0).Radius(2).Label(day.Label).Disabled(disabled).Bind(&motion.handles[i])
							cell.OnClick(func() {
								s.Selected = day.Date
								motion.dismissed = ""
								if o.OnSelect != nil {
									o.OnSelect(day)
								}
							})
							cell.OnShortcut(0, ui.KeyLeft, func() { motion.handles[max(0, i-7)].Focus(c) })
							cell.OnShortcut(0, ui.KeyRight, func() { motion.handles[min(len(s.days)-1, i+7)].Focus(c) })
							cell.OnShortcut(0, ui.KeyEscape, func() { motion.dismissed = day.Date })
							hovered, focused, pressed := cell.Hovered(), cell.Focused(), cell.Pressed()
							if focused {
								focusedDay = i
							}
							if hovered {
								active = i
							}
							selected := s.Selected == day.Date
							if selected {
								cell.Description(componentText(c, "heatmapSelected", nil))
							}
							level := heatmapLevel(day.Value, thresholds)
							focusColor := c.Theme().Focus
							cell.Draw(func(p *ui.Painter, r ui.Rect) {
								progress := heatmapProgress(p.Now(), motion.started, col, columns, reduced)
								fill := motion.from[i].Mix(motion.to[i], progress)
								if motion.highlight != 0 && motion.highlight != level+1 {
									fill = colors[0].Mix(fill, .2)
								}
								if disabled {
									fill = colors[0].Mix(fill, .4)
								}
								if pressed && !disabled {
									fill = fill.Mix(focusColor, .4)
								} else if hovered && !disabled {
									fill = fill.Mix(focusColor, .2)
								}
								if motion.initial && !reduced {
									r.Y += (1 - progress) * 3
								}
								p.Fill(r, fill, 2)
								if selected {
									p.Stroke(r, focusColor, 2, 1.5)
								}
								if progress < 1 {
									p.AnimationFrameRate(60)
								}
							})
						})
					}
					if focusedDay >= 0 && (motion.keyboardReadout || active < 0) {
						active = focusedDay
					}
					activeDate := ""
					if active >= 0 {
						activeDate = s.days[active].Date
					}
					if motion.lastReadout != activeDate {
						motion.dismissed = ""
						motion.lastReadout = activeDate
					}
					if active >= 0 && motion.dismissed != s.days[active].Date {
						day := s.days[active]
						col, row := (offset+active)/7, (offset+active)%7
						// One readout follows the active cell; keep it inside the chart width.
						tooltipWidth := float32(220)
						if viewWidth > 0 {
							tooltipWidth = min(tooltipWidth, max(60, viewWidth-2*SpaceControl))
						}
						left := max(0, motion.scroll.X-34) + tooltipWidth/2
						right := min(max(width, viewWidth-34), motion.scroll.X+max(tooltipWidth, viewWidth)-34) - tooltipWidth/2
						at := max(left, min(max(left, right), (float32(col)+.5)*heatmapPitch)) / width
						anchor := chart.Anchor(c, at, 1-float32(row)/7, ui.Center, ui.End, func() {
							readout := ui.Text(c, day.Label).Role(ui.RoleTooltip).Width(tooltipWidth).MinWidth(0).MaxLines(2).FontSize(FontCaption).TextColor(t.Text).Background(overlaySurfaceColor(t)).Padding(SpaceInline, SpaceControl).Radius(t.Radius).Border(1, t.Border).Margin(0, 0, SpaceInline, 0).PassThrough()
							if !reduced {
								readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: &ui.Animation{Duration: 180 * time.Millisecond}})
							}
						}).PassThrough()
						if !reduced {
							anchor.Transition(ui.ElementTransition{Position: true, Duration: 180 * time.Millisecond})
						}
					}
				}).Width(width+34).Height(7*heatmapPitch).GapX(SpaceControl).Margin(28, 0, 0, 0)
			})
		})
		if o.ShowLegend {
			ui.Row(c).Wrap().Gap(SpaceMicro).AlignItems(ui.Center).Children(func() {
				ui.Text(c, componentText(c, "heatmapLess", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Margin(0, SpaceMicro, 0, 0)
				for level, color := range colors {
					c.Key(level)
					label := componentText(c, "heatmapLevel", map[string]any{"level": level})
					if level == 0 {
						label += ": 0"
					} else if level == 4 {
						label += fmt.Sprintf(": > %g", thresholds[2])
					} else {
						label += fmt.Sprintf(": ≤ %g", thresholds[level-1])
					}
					on := motion.highlight == level+1
					b := ui.ToggleBase(c, &on).Size(22, 24).Padding(0).Label(label).Tooltip(label).Disabled(o.Disabled)
					if !o.Disabled {
						if b.Pressed() {
							b.Background(t.SurfacePressed).Radius(3)
						} else if b.Hovered() {
							b.Background(t.SurfaceHover).Radius(3)
						}
					}
					b.OnClick(func() {
						if on {
							motion.highlight = level + 1
						} else {
							motion.highlight = 0
						}
					})
					b.Children(func() {
						ui.Box(c).Size(heatmapCell, heatmapCell).Radius(2).Background(color).AlignSelf(ui.Center).Margin(6, 0, 0, 0)
					})
					if motion.highlight == level+1 {
						b.Background(c.Theme().Selection).Radius(3)
					}
				}
				ui.Text(c, componentText(c, "heatmapMore", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Margin(0, 0, 0, SpaceMicro)
			})
		}
	})
	return root
}
