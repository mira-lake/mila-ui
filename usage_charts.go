package mila

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// UsageDay is one host-provided natural day (including leap days). Week/Weekday
// are host calendar positions, Sunday=0. No missing date is synthesized as zero.
// Geometry is approximate and used only for plotting. Exact is never parsed.
type UsageDay struct {
	ID, Label, Exact, Status, Detail string
	Week, Weekday                    int
	Geometry                         float64
	Known, Covered, Future           bool
	Level                            uint8 // positive known amounts: host supplies intensity 1..4
}

// UsageChartState keeps inspection distinct from an applied day filter.
type UsageChartState struct {
	Selected                   int
	CalendarSelection          string
	BarsScroll, CalendarScroll ui.ScrollState
}

func usageDayText(d UsageDay) string {
	value := d.Exact
	if !d.Known {
		value = "未知"
	}
	return d.Label + " · " + value + " Token · " + d.Status + " · " + d.Detail
}
func usageGeometry(d UsageDay) bool {
	return d.Known && d.Covered && !d.Future && d.Geometry >= 0 && !math.IsNaN(d.Geometry) && !math.IsInf(d.Geometry, 0)
}

// UsageBars uses the pinned official native chart. Pointer/arrow inspection
// changes no query; click or Enter emits the original selected day explicitly.
func UsageBars(c *ui.Context, s *UsageChartState, days []UsageDay, open func(UsageDay)) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Text(c, "按日期 · Token").FontSize(FontSection).FontWeight(600)
		ui.Text(c, "蓝柱：有观测；零值保留底线。缺测不补零。悬停或左右键读数，Enter／点击筛选；横向滚动查看长范围。").TextColor(c.Theme().TextMuted)
		if len(days) == 0 {
			ui.Text(c, "此范围没有日期观测")
			return
		}
		labels := make([]string, len(days))
		xs := make([]float32, len(days))
		hi := float64(1)
		for i, d := range days {
			labels[i] = d.Label
			if usageGeometry(d) {
				hi = max(hi, d.Geometry)
			}
		}
		x := chart.NewBand(labels...).Padding(.3, .15)
		y := chart.NewLinear(0, hi).Nice(4)
		for i := range days {
			xs[i] = x.At(i)
		}
		ui.ScrollHorizontal(c).Clip().TrackScroll(&s.BarsScroll).FillWidth().Height(250).Children(func() {
			chart.Plot(c, chart.Axes{Left: y.Ticks(4), Bottom: x.Ticks()}, func(area ui.Element) {
				area.Key("usage-plot").Label("日期Token柱图").Description("左右、Home、End读数，Enter打开所选日；Escape清除读数")
				chart.Select(c, area, &s.Selected, xs, func(i int) string { return usageDayText(days[i]) })
				if i := s.Selected; i >= 0 && i < len(days) {
					chart.RuleX(c, xs[i], 1).Background(c.Theme().Focus)
					if area.Shortcut(0, ui.KeyEnter) || area.Clicked() {
						if open != nil {
							open(days[i])
						}
					}
				}
				for i, d := range days {
					if !usageGeometry(d) {
						continue
					}
					chart.Rect(c, x.Band(i), y.Span(0, d.Geometry)).MinHeight(2).Background(c.Theme().Accent).Label(usageDayText(d)).Tooltip(usageDayText(d))
				}
			}).FillWidth().MinWidth(max(560, float32(len(days))*84)).Height(220).Gap(SpaceControl).Label("日期用量")
		})
		if s.Selected >= 0 && s.Selected < len(days) {
			ui.Text(c, usageDayText(days[s.Selected])).Selectable()
		}
	})
}

// UsageCalendar lays out only host-supplied days as native focusable buttons.
// Supply all natural days for an annual view; non-year padding remains blank.
// No date engine, aggregate, collector or inferred coverage lives in this view.
func UsageCalendar(c *ui.Context, s *UsageChartState, days []UsageDay, open func(UsageDay)) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Text(c, "年度活动 · 每格一天").FontSize(FontSection).FontWeight(600)
		ui.Text(c, "蓝色深浅：宿主量级 1—4；0：真零；?：未知；—：未覆盖；·：未来。Tab、Enter可读并选日；横向滚动覆盖全年。").TextColor(c.Theme().TextMuted)
		if len(days) == 0 {
			ui.Text(c, "年度数据未提供")
			return
		}
		ui.ScrollHorizontal(c).Clip().TrackScroll(&s.CalendarScroll).FillWidth().Height(220).Children(func() {
			ui.Grid(c).Columns(54).Gap(SpaceMicro).MinWidth(1292).Children(func() {
				for _, d := range days {
					if d.Week < 0 || d.Week > 53 || d.Weekday < 0 || d.Weekday > 6 {
						continue
					}
					c.Key(d.ID)
					caption := ""
					color := c.Theme().Border
					switch {
					case d.Future:
						caption = "·"
					case !d.Covered:
						caption = "—"
					case !d.Known:
						caption = "?"
					case d.Geometry == 0:
						caption = "0"
					default:
						color = c.Theme().Accent.Alpha(.25 + .18*float32(min(d.Level, 4)))
					}
					b := StyleButton(c, ui.Button(c, caption), ButtonStyle{Variant: Quiet}).Size(20, 24).Padding(0).ColumnStart(d.Week + 1).RowStart(d.Weekday + 1).Background(color).Label(usageDayText(d)).Tooltip(usageDayText(d))
					if s.CalendarSelection == d.ID {
						b.Border(2, c.Theme().Focus)
					}
					b.OnClick(func() {
						s.CalendarSelection = d.ID
						if open != nil {
							open(d)
						}
					})
				}
			})
		})
		for _, d := range days {
			if d.ID == s.CalendarSelection {
				ui.Text(c, usageDayText(d)).Selectable()
				break
			}
		}
	})
}
