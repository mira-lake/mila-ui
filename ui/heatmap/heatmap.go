package heatmap

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"time"
)

// ActivityHeatmapOptions controls a calendar chart. The host owns Label, Unit,
// snapshots and all selection effects. Color tints the four nonzero levels;
// zero uses the theme surface. Thresholds are three increasing positive upper
// bounds; an all-zero array selects quarters of the peak. Invalid arrays fall
// back to that automatic scale. Legend emphasis changes no underlying values.
type ActivityHeatmapOptions struct {
	Label, Unit string
	Color       ui.Color
	Thresholds  [3]float64
	// CellSize is the square side in DIPs, clamped to 9–32. Zero or nonfinite uses 9.
	CellSize                           float32
	WeekStartsOn                       time.Weekday // Sunday (default) or Monday.
	ShowLegend, ReduceMotion, Disabled bool
	Loading                            bool
	Error                              string // A failed/loading read retains the previous visible snapshot.
	OnSelect                           func(HeatmapDay)
	// FormatValue formats the exact total before native digit transitions. Nil uses %g.
	FormatValue func(float64) string
}

const heatmapSweep = 600 * time.Millisecond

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
	cellSize := o.CellSize
	if cellSize <= 0 || math.IsNaN(float64(cellSize)) || math.IsInf(float64(cellSize), 0) {
		cellSize = 9
	}
	cellSize = max(9, min(32, cellSize))
	pitch := cellSize + max(3, cellSize/6)
	radius := min(float32(4), cellSize*2/9)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Label(o.Label).Role(ui.RoleGroup).Busy(o.Loading)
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
			ui.Row(c).Wrap().MinHeight(24).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
				format := o.FormatValue
				if format == nil {
					format = func(value float64) string { return fmt.Sprintf("%g", value) }
				}
				total := ui.Text(c, format(s.summary.Total)).NoWrap().FontSize(theme.FontSection).FontWeight(600).TextColor(t.Text)
				if !reduced {
					total.ContentTransition(ui.ContentTransition{Numeric: true, Down: motion.totalDown, Animation: &ui.Animation{Duration: 350 * time.Millisecond}})
				}
				ui.Text(c, o.Unit).FontSize(theme.FontBody).TextColor(t.TextMuted)
			})
		}
		// Reserve one line for status or the floating readout, keeping the calendar still.
		status, statusColor := "", t.TextMuted
		if o.Error != "" {
			status, statusColor = o.Error, t.Danger
		} else if o.Loading {
			status = i18n.Text(c, "heatmapLoading", nil)
		}
		ui.Text(c, status).FillWidth().MinWidth(0).Height(18).MaxLines(1).FontSize(theme.FontCaption).TextColor(statusColor).Tooltip(status)
		if len(s.days) == 0 {
			ui.Text(c, i18n.Text(c, "heatmapEmpty", nil)).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).Padding(theme.SpaceSection, 0)
			return
		}
		// Only months and dates scroll. Weekday references remain beside the grid.
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
			ui.Box(c).Width(22).Shrink(0).Height(7*pitch).Margin(18+theme.SpaceInline, 0, 0, 0).Children(func() {
				for row := 0; row < 7; row++ {
					day := time.Weekday((int(week) + row) % 7)
					if day != time.Monday && day != time.Wednesday && day != time.Friday {
						continue
					}
					label := day.String()[:3]
					if c.Locale() != "en" && c.Locale() != "en-US" {
						label = []string{"日", "一", "二", "三", "四", "五", "六"}[day]
					}
					ui.Row(c).Absolute().Left(0).Top(float32(row) * pitch).Height(cellSize).AlignItems(ui.Center).Children(func() {
						ui.Text(c, label).FontSize(theme.FontCaption).TextColor(t.TextMuted).NoWrap()
					})
				}
			})
			viewport := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).TrackScroll(&motion.scroll)
			viewWidth := motion.scroll.Bounds(c).W
			viewport.Children(func() {
				width := float32(columns) * pitch
				ui.Column(c).Width(width).Shrink(0).Gap(theme.SpaceInline).Padding(0, 0, t.ScrollbarWidth+theme.SpaceInline, 0).Children(func() {
					months := ui.Box(c).Width(width).Height(18)
					months.Children(func() {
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
							ui.Text(c, text).Absolute().Left(float32(col) * pitch).Top(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).NoWrap()
						}
					})
					active, focusedDay := -1, -1
					chart.Plot(c, chart.Axes{}, func(area ui.Element) {
						area.FocusGroup(ui.Vertical).Label(o.Label)
						for i, day := range s.days {
							col, row := (offset+i)/7, (offset+i)%7
							c.Key(day.Date)
							mark := chart.Rect(c, chart.Span{Lo: float32(col) / float32(columns), Hi: (float32(col) + cellSize/pitch) / float32(columns)}, chart.Span{Lo: 1 - (float32(row)+cellSize/pitch)/7, Hi: 1 - float32(row)/7})
							mark.Children(func() {
								cell := ui.ButtonBase(c).Fill().Padding(0).Radius(radius).Label(day.Label).Disabled(disabled).Bind(&motion.handles[i])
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
									cell.Description(i18n.Text(c, "heatmapSelected", nil))
								}
								level := heatmapLevel(day.Value, thresholds)
								focusColor := c.Theme().Focus
								// Handle.Focus preserves pointer-origin focus visibility for week shortcuts.
								shortcutFocus := focused && motion.keyboardReadout && !cell.FocusVisible()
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
									p.Fill(r, fill, radius)
									if selected {
										// Selection stays inside the cell; native keyboard focus owns the blue outer ring.
										p.Stroke(r, t.Text, radius, 1)
									}
									if shortcutFocus && !disabled {
										p.FocusRing(r, [4]float32{radius, radius, radius, radius})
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
							col := (offset + active) / 7
							// Float above the months, outside the scroller's clip and all seven rows.
							tooltipWidth := float32(220)
							if viewWidth > 0 {
								tooltipWidth = min(tooltipWidth, max(60, viewWidth-2*theme.SpaceControl))
							}
							left := max(motion.scroll.X, min(motion.scroll.X+max(0, viewWidth-tooltipWidth), (float32(col)+.5)*pitch-tooltipWidth/2))
							anchor := ui.Box(c).Absolute().Size(0, 0).Left(left + tooltipWidth/2).Top(0)
							ui.Overlay(c, func() {
								readout := ui.Text(c, day.Label).Role(ui.RoleTooltip).Width(tooltipWidth).MinWidth(0).MaxLines(2).FontSize(theme.FontCaption).TextColor(t.Text).Background(theme.OverlaySurfaceColor(t)).Padding(theme.SpaceInline, theme.SpaceControl).Radius(t.Radius).Border(1, t.Border).PassThrough()
								readout.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 18+2*theme.SpaceInline, 0)
								if !reduced {
									readout.ContentTransition(ui.ContentTransition{Numeric: true, Animation: &ui.Animation{Duration: 180 * time.Millisecond}})
									readout.Transition(ui.ElementTransition{Position: true, Duration: 180 * time.Millisecond})
								}
							})
						}
					}).Width(width).Height(7 * pitch)
				})
			})
		})
		if o.ShowLegend {
			ui.Row(c).Wrap().Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "heatmapLess", nil)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Margin(0, theme.SpaceMicro, 0, 0)
				for level, color := range colors {
					c.Key(level)
					label := i18n.Text(c, "heatmapLevel", map[string]any{"level": level})
					if level == 0 {
						label += ": 0"
					} else if level == 4 {
						label += fmt.Sprintf(": > %g", thresholds[2])
					} else {
						label += fmt.Sprintf(": ≤ %g", thresholds[level-1])
					}
					on := motion.highlight == level+1
					legendSize := min(float32(14), cellSize)
					b := ui.ToggleBase(c, &on).Size(22, 24).AlignItems(ui.Center).Justify(ui.Center).Padding(0).Label(label).Tooltip(label).Disabled(o.Disabled)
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
						ui.Box(c).Size(legendSize, legendSize).Radius(min(float32(3), radius)).Background(color)
					})
					if motion.highlight == level+1 {
						b.Background(c.Theme().Selection).Radius(3)
					}
				}
				ui.Text(c, i18n.Text(c, "heatmapMore", nil)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Margin(0, 0, 0, theme.SpaceMicro)
			})
		}
	})
	return root
}
