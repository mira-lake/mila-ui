package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type dateDemo struct {
	Filter                               mila.DateFilterValue
	Picker                               mila.DatePickerState
	Seed                                 time.Time
	Events                               int
	Start, End, AppliedStart, AppliedEnd time.Time
	HasStart, HasEnd                     bool
	Error                                string
	Query, PeriodID                      string
	Periods                              []mila.ReportPeriod
	CurrentPeriod                        mila.ReportPeriod
}

var dateLabels = mila.DateFilterLabels{
	Unknown: "日期未知", Unfiltered: "不限日期", Open: "选择筛选日期",
	Browsing: "浏览日期 · 尚未采用", BrowseHelp: "月历高亮是候选日期。翻月和移动不会更改筛选；采用后才生效。",
	Adopt: "采用此日期", Cancel: "取消浏览", Clear: "清除日期筛选", NoSeed: "缺少可用浏览日期",
}
var periodLabels = mila.PeriodLabels{Select: "选择报告周期", Previous: "上一期", Next: "下一期"}

func newDates() dateDemo {
	z := time.FixedZone("示例东八区", 8*60*60)
	start := time.Date(2024, 2, 28, 9, 15, 37, 123, z)
	end := time.Date(2024, 3, 1, 18, 45, 37, 123, z)
	return dateDemo{Seed: start, Start: start, End: end, AppliedStart: start, AppliedEnd: end, HasStart: true, HasEnd: true, PeriodID: "report-b", Periods: []mila.ReportPeriod{
		{ID: "report-a", Label: "月度报告", Detail: "2023-12-01 00:00 ≤ t < 2024-01-01 00:00 · UTC+08:00\n已结束 · 完整覆盖（调用方合成状态）· 已到首期，上期不可用", NextID: "report-b"},
		{ID: "report-b", Label: "月度报告", Detail: "2024-01-01 00:00 ≤ t < 2024-02-01 00:00 · UTC+08:00\n已结束 · 部分覆盖：仅1月12日至20日有记录，缺样未补零", PreviousID: "report-a", NextID: "report-c"},
		{ID: "report-c", Label: "观察区间", Detail: "2024-02-28 09:15 ≤ t < 2024-03-01 18:45 · UTC+08:00\n区间状态未知 · 暂无数据 · 下期未知，不从日历推算周期", PreviousID: "report-b"},
	}}
}

func dateInstant(t time.Time) string { return t.Format("2006-01-02 15:04:05.000000000 -07:00") }

func (s *State) dates(c *ui.Context) {
	d := &s.Dates
	p := mila.Colors(s.Dark)
	switch s.Page {
	case 26:
		section(c, "日期与可取消过滤", "本地合成统计 · 日期是调用方当地日历日；未知与不限日期分别呈现。", func() {
			c.Key("filter")
			if v, ok := mila.DateFilter(c, &d.Picker, d.Filter, d.Seed, dateLabels); ok {
				d.Filter = v
				d.Events++
			}
			intent := "日期未知 · 尚无可靠查询条件"
			if d.Filter.Mode == mila.DateUnfiltered {
				intent = "查询意图：不加日期约束"
			}
			if d.Filter.Mode == mila.DateSelected {
				intent = "查询意图：当地日期 " + d.Filter.Day.Format("2006-01-02") + "（UTC+08:00），按日历次日作不含上界"
			}
			text(c, intent, 14, c.Theme().Text)
			text(c, fmt.Sprintf("明确选择／清除回调：%d 次 · 无真实查询或计量", d.Events), 12, p.Secondary)
			action(c, "unknown-date", "模拟日期未知", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.Filter = mila.DateFilterValue{Mode: mila.DateUnknown}; d.Picker.Open = false })
		})
		code(c, "c.Key(targetID)\nif proposed, ok := mila.DateFilter(c, &picker, filter, browseStart, labels); ok {\n    filter = proposed // caller adopts explicit local intent\n}\n// docs/dates.md: native DateInput / Calendar.Browse")
	case 27:
		section(c, "编辑范围，明确采用", "本地合成统计 · 起点包含、终点不包含；UTC+08:00，秒及纳秒保留。日期只改日历日，时间控件编辑时分。", func() {
			text(c, "已采用：["+dateInstant(d.AppliedStart)+"，"+dateInstant(d.AppliedEnd)+")", 14, c.Theme().Text)
			for _, f := range []struct {
				key, label string
				value      *time.Time
				present    *bool
			}{{"start", "起点", &d.Start, &d.HasStart}, {"end", "终点", &d.End, &d.HasEnd}} {
				c.Key(f.key)
				ui.Column(c).Gap(8).Children(func() {
					ui.Checkbox(c, f.present, f.label+"已提供")
					c.Key("date")
					ui.DateInput(c, f.value).Label(f.label + "日期").Disabled(!*f.present).MinWidth(0).MaxWidthPercent(100)
					c.Key("time")
					ui.TimeInput(c, f.value).Label(f.label + "时间").Disabled(!*f.present)
					text(c, "编辑值："+dateInstant(*f.value), 12, p.Secondary)
				})
			}
			if d.Error != "" {
				ui.Text(c, d.Error).TextColor(c.Theme().Danger).Role(ui.RoleAlert)
			}
			mila.ActionGroup(c).Children(func() {
				action(c, "apply-range", "应用范围", mila.ButtonStyle{Variant: mila.Primary}, func() {
					switch {
					case !d.HasStart || !d.HasEnd:
						d.Error = "起止尚未完整；编辑值保留，已采用范围不变。"
					case !d.Start.Before(d.End):
						d.Error = "终点必须晚于起点；编辑值保留，已采用范围不变。"
					default:
						d.AppliedStart, d.AppliedEnd = d.Start, d.End
						d.Error = ""
					}
				})
				action(c, "cancel-range", "取消编辑", mila.ButtonStyle{}, func() { d.Start, d.End = d.AppliedStart, d.AppliedEnd; d.HasStart, d.HasEnd = true, true; d.Error = "" })
			})
		})
	case 28:
		section(c, "调用方报告周期", "本地合成普通报告 · 稳定ID选择，周期起止、状态及采样覆盖分开。选择只表达意图。", func() {
			if d.CurrentPeriod.ID != d.PeriodID {
				d.CurrentPeriod = mila.ReportPeriod{ID: d.PeriodID, Label: "当前周期", Detail: "未提供此周期的范围与覆盖"}
			}
			found := false
			for _, p := range d.Periods {
				if p.ID == d.PeriodID {
					d.CurrentPeriod = p
					found = true
				}
			}
			detail := d.CurrentPeriod.Label + "\n" + d.CurrentPeriod.Detail
			if !found {
				detail += "\n目录未知，保留原周期与最后提供的范围；前后期不可用"
			}
			c.Key("period")
			if id, ok := mila.PeriodSelect(c, &d.Query, d.PeriodID, detail, d.Periods, periodLabels); ok {
				d.PeriodID = id
			}
			mila.ActionGroup(c).Children(func() {
				action(c, "reorder-periods", "重排合成目录", mila.ButtonStyle{Variant: mila.Quiet}, func() {
					if len(d.Periods) > 1 {
						d.Periods[0], d.Periods[2] = d.Periods[2], d.Periods[0]
					}
				})
				action(c, "unknown-periods", "模拟目录未知", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.Periods = nil })
			})
		})
	}
	text(c, "用法：docs/dates.md · 不含采集、保存、订阅或调度任务。", 12, p.Secondary)
}
