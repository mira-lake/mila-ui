package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// UsageReportDemo is the retained synthetic host for the public report parts.
// Root integration: field *UsageReportDemo, init NewUsageReportDemo(), View(c).
// Publish must schedule on this demo's original Window.Update. Nil is synchronous
// Tester-only adoption; it is never a transport or real usage collector.
type UsageReportDemo struct {
	HostActive              bool
	Publish                 func(func())
	Composed, TestOpen      bool
	FilterQuery             string
	FilterOpen              bool
	FilterIDs, FilterSearch [5]string
	Appearance              *mila.Appearance
	Sources                 [2]mila.UsageState
	Details                 map[mila.UsageDetailQuery]*mila.UsageDetailsState
	Active                  int
	SavedDetails            [2]map[mila.UsageDetailQuery]*mila.UsageDetailsState
	SavedCurrent            [2]mila.UsageDetailQuery
	BeforeDate              mila.UsageRef
	Detail                  bool
	Current                 mila.UsageDetailQuery
	Stack                   []mila.UsageDetailQuery
	Filter                  mila.DateFilterValue
	Picker                  mila.DatePickerState
	Range                   mila.UsageRangeDraft
	PeriodQuery             string
	ReportScroll            ui.ScrollState
	Pending                 []func()
	Events                  []string
}

// NewUsageReportDemo initializes host data once, outside rendering.
func NewUsageReportDemo() *UsageReportDemo {
	d := &UsageReportDemo{Details: make(map[mila.UsageDetailQuery]*mila.UsageDetailsState), Filter: mila.DateFilterValue{Mode: mila.DateUnfiltered}}
	for i := range d.Sources {
		ref := mila.UsageRef{Program: "synthetic", Server: fmt.Sprint("server-", i), Account: fmt.Sprint("account-", i), Session: fmt.Sprint("session-", i), Window: "usage-gallery", Source: fmt.Sprint("source-", i), Version: "1", Query: "all-models", Timezone: "UTC+08:00", Period: "2024", Year: 2024, Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.FixedZone("UTC+08:00", 8*3600)), End: time.Date(2025, 1, 1, 0, 0, 0, 0, time.FixedZone("UTC+08:00", 8*3600))}
		r := d.Sources[i].Begin(ref)
		d.Sources[i].Apply(r, usageSample(ref), "")
	}
	d.SavedDetails[0] = d.Details
	d.SavedDetails[1] = make(map[mila.UsageDetailQuery]*mila.UsageDetailsState)
	d.BeforeDate = d.Sources[0].Ref
	d.resetRange()
	return d
}
func usageSample(ref mila.UsageRef) mila.UsageSnapshot {
	data := mila.UsageSnapshot{Scope: fmt.Sprintf("合成来源 %s / %s / %s · %s 至 %s", ref.Source, ref.Account, ref.Session, ref.Start.Format(time.RFC3339), ref.End.Format(time.RFC3339)) + " · 查询 " + ref.Query, Coverage: "部分覆盖；仅此来源，非账号全局；未归属单列", Sampled: "合成观察 2024-12-20T12:00:00+08:00", Method: "总量由宿主同范围提供，不求可见页之和；缓存已含在输入，不再加总。命中率为宿主整体口径；缺价格不视为免费。年度总跨度不代表完整采样。"}
	for _, v := range []struct{ label, value, quality string }{{"总 Token", "900719925474099312345", "权威原整数"}, {"输入 Token", "900719925474099300000", "含缓存，不重复相加"}, {"输出 Token", "12345", "实际观测"}, {"缓存命中 Token", "12345678901234567890", "输入子集"}, {"命中率", "1.370645697077962%", "宿主加权口径"}, {"实际费用 · USD", "0.123456789012345678", "账单真值；部分范围"}, {"API估算 · USD", "≈ 19.887654321012345678", "价格表2024-12；非账单"}} {
		data.Summary = append(data.Summary, mila.ValueOptions{Label: v.label, Value: v.value, Known: true, Quality: v.quality})
	}
	data.Summary = append(data.Summary, mila.ValueOptions{Label: "可靠请求次数", Missing: "未提供", Quality: "不能拿轮数补齐"})
	first := time.Date(ref.Year, 1, 1, 0, 0, 0, 0, ref.Start.Location())
	offset := int(first.Weekday())
	for day, n := first, 0; day.Year() == ref.Year; day, n = day.AddDate(0, 0, 1), n+1 {
		v := float64((n * 31) % 900)
		row := mila.UsageDay{ID: day.Format("2006-01-02"), Label: day.Format("01-02"), Week: (n + offset) / 7, Weekday: (n + offset) % 7, Exact: fmt.Sprintf("%d", int(v)), Geometry: v, Known: true, Covered: true, Level: uint8(1 + n%4), Status: "有观测", Detail: ref.Timezone + "；自然日边界由合成宿主定义"}
		switch {
		case n > 354:
			row.Future = true
			row.Known = false
			row.Status = "未来"
		case n%17 == 0:
			row.Covered = false
			row.Known = false
			row.Status = "未覆盖"
		case n%13 == 0:
			row.Known = false
			row.Status = "未知缺测"
		case n%7 == 0:
			row.Geometry = 0
			row.Exact = "0"
			row.Status = "真零"
		}
		data.Calendar = append(data.Calendar, row)
		if !day.Before(ref.Start) && day.Before(ref.End) && n >= 56 && n < 63 {
			data.Days = append(data.Days, row)
		}
	}
	return data
}
func (d *UsageReportDemo) dispatch(fn func()) {
	if d.Publish != nil {
		d.Publish(fn)
	} else {
		fn()
	}
}
func (d *UsageReportDemo) resetRange() {
	r := d.Sources[d.Active].Ref
	d.Range = mila.UsageRangeDraft{Start: r.Start, End: r.End}
}
func (d *UsageReportDemo) read(ref mila.UsageRef, mode string) {
	if d.Composed && !d.HostActive {
		return
	}
	s := &d.Sources[d.Active]
	if s.Ref != ref {
		d.Detail = false
	}
	r := s.Begin(ref)
	snap := usageSample(ref)
	d.Pending = append(d.Pending, func() {
		ok := s.Apply(r, snap, "")
		d.Events = append(d.Events, fmt.Sprintf("原请求 %s/%s v%s 接受=%v", ref.Source, ref.Session, ref.Version, ok))
	})
	if mode != "hold" {
		d.reply(mode)
	}
}
func (d *UsageReportDemo) reply(mode string) {
	if mode == "fail" {
		s := &d.Sources[d.Active]
		r := s.Begin(s.Ref)
		d.dispatch(func() { s.Apply(r, mila.UsageSnapshot{}, "合成读取失败；上一份范围与采样时点保留") })
		return
	}
	if mode == "empty" {
		s := &d.Sources[d.Active]
		r := s.Begin(s.Ref)
		d.dispatch(func() {
			s.Apply(r, mila.UsageSnapshot{Scope: "明确成功空范围", Coverage: "无观测，不是零总量", Sampled: "合成空读时点"}, "")
		})
		return
	}
	if len(d.Pending) > 0 {
		fn := d.Pending[0]
		d.Pending = d.Pending[1:]
		d.dispatch(fn)
	}
}
func (d *UsageReportDemo) detail(ref mila.UsageRef, q mila.UsageDetailQuery) {
	state := d.Details[q]
	if state == nil {
		state = &mila.UsageDetailsState{}
		d.Details[q] = state
	}
	d.Current = q
	d.Detail = true
	r := state.Begin(ref, q)
	rows := []mila.UsageDetailRow{}
	for i := 0; i < 3; i++ {
		next := q
		label := "模型 / very-long-model-name-with-exact-version-2024-12"
		if q.Day == "" {
			label = fmt.Sprintf("2024-02-%d", 26+i)
			next.Day = label
		} else if q.Model == "" {
			next.Model = fmt.Sprint("model-", i)
		} else {
			label = "会话 / 同名但独立身份的长会话标题"
			next.Session = fmt.Sprint("session-", i)
		}
		rows = append(rows, mila.UsageDetailRow{ID: fmt.Sprintf("%s-%s-%d-%d", q.Day, q.Model, q.Page, i), Label: label, Tokens: "900719925474099312345", ActualCost: "USD 0.123456789012345678", Estimate: "≈ USD 19.88（非账单）", Detail: fmt.Sprintf("原日=%s，原模型=%s，原会话=%s；第%d页；%s", q.Day, q.Model, next.Session, q.Page, q.Search), Next: next, CanOpen: q.Session == ""})
	}
	d.dispatch(func() {
		state.Apply(r, mila.UsageDetailSnapshot{Rows: rows, Total: -1, HasMore: q.Page < 3, Scope: fmt.Sprint(ref.Source, " · 原日 ", q.Day, " · ", q.Model, " · ", q.Session), Sampled: "合成同版本页观察"}, "")
	})
}

// Close is permanent host disposal; temporary hiding does not call it.
func (d *UsageReportDemo) Close() {
	for i := range d.Sources {
		d.Sources[i].Close()
	}
	for _, group := range d.SavedDetails {
		for _, s := range group {
			s.Close()
		}
	}
	d.Pending = nil
	d.Publish = nil
}

// View needs a bounded width and height; no common gallery registration is made.
func (d *UsageReportDemo) View(c *ui.Context) {
	s := &d.Sources[d.Active]
	column := ui.Column(c).FillWidth().Grow(1).MinHeight(0).Gap(mila.SpaceControl)
	if !d.Composed {
		column.Padding(mila.SpaceControl)
	}
	column.Children(func() {
		tools := func() {
			mila.QueryBar(c, func() {
				action(c, "usage-source", "切换两源 / 两会话", mila.ButtonStyle{}, func() {
					d.SavedCurrent[d.Active] = d.Current
					d.Active = 1 - d.Active
					d.Detail = false
					d.Details = d.SavedDetails[d.Active]
					d.Current = d.SavedCurrent[d.Active]
					d.FilterQuery = d.Sources[d.Active].Ref.Query
					d.FilterIDs = [5]string{}
					d.Stack = nil
					d.Filter = mila.DateFilterValue{Mode: mila.DateUnfiltered}
					d.BeforeDate = d.Sources[d.Active].Ref
					d.resetRange()
				})
				action(c, "usage-mode", "报告 / 明细", mila.ButtonStyle{}, func() {
					if !d.Detail {
						q := d.Current
						if q.Page < 1 {
							q = mila.UsageDetailQuery{Page: 1, PageSize: 3}
						}
						d.detail(s.Ref, q)
					} else {
						d.Detail = false
					}
				})
				action(c, "usage-hold", "保留旧读请求", mila.ButtonStyle{}, func() { d.read(s.Ref, "hold") })
				action(c, "usage-revise", "切换版本并重读", mila.ButtonStyle{}, func() { ref := s.Ref; ref.Version += "+"; d.read(ref, "") })
				action(c, "usage-reply", "送回最早请求", mila.ButtonStyle{}, func() { d.reply("") })
				action(c, "usage-fail", "失败保旧", mila.ButtonStyle{}, func() { d.reply("fail") })
				action(c, "usage-empty", "成功真空", mila.ButtonStyle{}, func() { d.reply("empty") })
			})
		}
		if d.Composed {
			mila.AdvancedSettings(c, "演示与回执测试", &d.TestOpen, tools)
		} else {
			tools()
		}
		if len(d.Events) > 0 {
			ui.Text(c, d.Events[len(d.Events)-1]).Role(ui.RoleStatus)
		}
		c.Key("usage-detail")
		ui.Column(c).Hidden(!d.Detail).Grow(1).MinHeight(0).Children(func() {
			st := d.Details[d.Current]
			if st != nil {
				mila.UsageDetails(c, st, mila.UsageDetailsOptions{Read: d.detail, Open: func(ref mila.UsageRef, row mila.UsageDetailRow) {
					d.Stack = append(d.Stack, d.Current)
					d.detail(ref, row.Next)
				}, Back: func() {
					if len(d.Stack) > 0 {
						d.Current = d.Stack[len(d.Stack)-1]
						d.Stack = d.Stack[:len(d.Stack)-1]
					} else {
						d.Detail = false
					}
				}}).Grow(1).MinHeight(0)
			}
		})
		c.Key("usage-report")
		ui.Scroll(c).Hidden(d.Detail).Clip().TrackScroll(&d.ReportScroll).FillWidth().Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				mila.QueryBar(c, func() {
					mila.StyleInput(c, ui.TextInput(c, &d.FilterQuery)).Label("程序 / 账号 / 模型 / 渠道 / 项目筛选").Placeholder("宿主结构化查询的合成标识").Width(320).MaxWidthPercent(100)
					action(c, "usage-filter", "应用同范围筛选", mila.ButtonStyle{}, func() {
						ref := s.Ref
						ref.Query = fmt.Sprintf("%s | program=%s account=%s model=%s channel=%s project=%s", d.FilterQuery, d.FilterIDs[0], d.FilterIDs[1], d.FilterIDs[2], d.FilterIDs[3], d.FilterIDs[4])
						d.read(ref, "")
					})
					action(c, "usage-filter-open", "展开 / 收起低频筛选", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.FilterOpen = !d.FilterOpen })
					action(c, "usage-filter-clear", "移除筛选", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.FilterQuery = ""; d.FilterIDs = [5]string{}; ref := s.Ref; ref.Query = ""; d.read(ref, "") })
				})
				if d.FilterOpen {
					for i, label := range []string{"程序", "账号", "模型", "渠道", "项目"} {
						c.Key(fmt.Sprintf("usage-filter-%d", i))
						_, id, chosen := mila.SearchSelect(c, &d.FilterSearch[i], d.FilterIDs[i], []mila.SearchOption{{ID: "", Label: "全部" + label}, {ID: fmt.Sprintf("%d-a", i), Label: label + "甲（合成）"}, {ID: fmt.Sprintf("%d-b", i), Label: label + "乙（合成）"}}, mila.SearchOptions{Appearance: d.Appearance, Label: label + "筛选"})
						if chosen {
							d.FilterIDs[i] = id
						}
					}
				}
				c.Key("usage-date")
				if next, ok := mila.DateFilter(c, &d.Picker, d.Filter, s.Ref.Start, mila.DateFilterLabels{Unknown: "日期未知", Unfiltered: "全部日期", Open: "筛选日期", Browsing: "候选日期", BrowseHelp: "浏览不应用；取消保留原范围", Adopt: "采用日期", Cancel: "取消浏览", Clear: "清除日期筛选", NoSeed: "无可用日期"}); ok {
					ref := s.Ref
					if next.Mode == mila.DateSelected {
						if d.Filter.Mode != mila.DateSelected {
							d.BeforeDate = ref
						}
						ref.Start = time.Date(next.Day.Year(), next.Day.Month(), next.Day.Day(), 0, 0, 0, 0, next.Day.Location())
						ref.End = ref.Start.AddDate(0, 0, 1)
					} else {
						ref.Start = d.BeforeDate.Start
						ref.End = d.BeforeDate.End
					}
					d.Filter = next
					d.read(ref, "")
				}
				c.Key("usage-range")
				mila.UsageRange(c, &d.Range, s.Ref, func(ref mila.UsageRef) {
					d.Filter = mila.DateFilterValue{Mode: mila.DateUnfiltered}
					d.BeforeDate = ref
					d.read(ref, "")
				})
				c.Key("usage-period")
				if id, ok := mila.PeriodSelect(c, &d.PeriodQuery, s.Ref.Period, "年度目录由宿主提供；2024含闰日，完整日历不等完整覆盖", []mila.ReportPeriod{{ID: "2024", Label: "2024 年", NextID: "2025"}, {ID: "2025", Label: "2025 年", PreviousID: "2024"}}, mila.PeriodLabels{Select: "报告年度", Previous: "上一年", Next: "下一年"}); ok {
					ref := s.Ref
					ref.Period = id
					d.Filter = mila.DateFilterValue{Mode: mila.DateUnfiltered}
					if id == "2024" {
						ref.Year = 2024
					} else {
						ref.Year = 2025
					}
					ref.Start = time.Date(ref.Year, 1, 1, 0, 0, 0, 0, ref.Start.Location())
					ref.End = ref.Start.AddDate(1, 0, 0)
					d.Range.Start = ref.Start
					d.Range.End = ref.End
					d.read(ref, "")
				}
				// The outer host scroll owns the complete report and filter viewport.
				mila.UsageReport(c, s, mila.UsageReportOptions{Refresh: func(ref mila.UsageRef) { d.read(ref, "") }, Day: func(ref mila.UsageRef, day mila.UsageDay) {
					d.detail(ref, mila.UsageDetailQuery{Day: day.ID, Page: 1, PageSize: 3})
				}})
			})
		})
	})
}
