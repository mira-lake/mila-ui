package mila

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// UsageRef is the complete host query identity. Bounds and natural-day policy
// come from the host; Query identifies any additional structured filters.
type UsageRef struct {
	Program, Server, Account, Session, Window, Source, Version, Query, Timezone, Period string
	Start, End                                                                          time.Time
	Year                                                                                int
}

// UsageSnapshot contains authoritative same-range observations, never page sums.
// All quantities and costs retain host-formatted precision through ValueOptions.
type UsageSnapshot struct {
	Summary                          []ValueOptions
	Days                             []UsageDay
	Calendar                         []UsageDay
	Scope, Coverage, Sampled, Method string
}

// UsageRead captures one original report request. Construct only with Begin.
type UsageRead struct {
	owner  *UsageState
	ref    UsageRef
	serial uint64
}

// UsageState belongs to one report scope/window. Hide retains it; Close rejects
// pending replies. All mutation including Apply belongs on the owning UI thread.
type UsageState struct {
	Ref             UsageRef
	Snapshot        UsageSnapshot
	Loaded, Loading bool
	Error           string
	Chart           UsageChartState
	serial          uint64
	closed          bool
}

// Begin invalidates previous reads. Changing identity immediately isolates data.
func (s *UsageState) Begin(ref UsageRef) UsageRead {
	if s.Ref != ref {
		s.Snapshot = UsageSnapshot{}
		s.Loaded = false
		s.Error = ""
		s.Chart = UsageChartState{Selected: -1}
	}
	s.Ref = ref
	s.serial++
	s.closed = false
	s.Loading = true
	s.Error = ""
	return UsageRead{owner: s, ref: ref, serial: s.serial}
}

// Apply rejects obsolete requests, including failed replies. A failure retains
// only the previous same-ref observation and its original sample/scope labels.
func (s *UsageState) Apply(r UsageRead, data UsageSnapshot, failure string) bool {
	if r.owner != s || s.closed || r.serial == 0 || r.serial != s.serial || r.ref != s.Ref {
		return false
	}
	s.Loading = false
	s.Error = failure
	s.serial++
	if failure == "" {
		data.Summary = slices.Clone(data.Summary)
		data.Days = slices.Clone(data.Days)
		data.Calendar = slices.Clone(data.Calendar)
		s.Snapshot = data
		s.Loaded = true
		s.Chart.Selected = -1
	}
	return true
}

// Close invalidates reads without erasing loaded text. Cancel actual workers and
// release this state on permanent disposal; hiding is not disposal.
func (s *UsageState) Close() { s.closed = true; s.Loading = false; s.serial++ }

// UsageReportOptions supplies local intents; opening a day never collects or runs.
type UsageReportOptions struct {
	Refresh func(UsageRef)
	Day     func(UsageRef, UsageDay)
}

// UsageReport composes same-source summary, official chart and annual calendar.
// Place below the host filters in a bounded growing pane, keyed by original scope.
func UsageReport(c *ui.Context, s *UsageState, o UsageReportOptions) ui.Element {
	ref, data := s.Ref, s.Snapshot
	return ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceSection).Children(func() {
			ui.Text(c, "Token 用量报告").FontSize(FontTitle).FontWeight(600)
			ui.Text(c, data.Scope).Selectable()
			StyleButton(c, ui.Button(c, "重读原范围"), ButtonStyle{}).Disabled(o.Refresh == nil || s.Loading).OnClick(func() {
				if o.Refresh != nil {
					o.Refresh(ref)
				}
			})
			count := 0
			if s.Loaded {
				count = 1
			}
			CollectionNotice(c, CollectionStatus{Count: count, Unknown: !s.Loaded, Loading: s.Loading, Error: s.Error})
			if !s.Loaded {
				return
			}
			ui.Text(c, data.Coverage+" · "+data.Sampled).TextColor(c.Theme().TextMuted).Selectable()
			ActionGroup(c).FillWidth().Children(func() {
				for i, value := range data.Summary {
					c.Key(i)
					StableValue(c, value).Width(240).MaxWidthPercent(100)
				}
			})
			ui.Text(c, data.Method).Selectable()
			c.Key("usage-bars")
			UsageBars(c, &s.Chart, data.Days, func(day UsageDay) {
				if o.Day != nil {
					o.Day(ref, day)
				}
			})
			c.Key("usage-calendar")
			UsageCalendar(c, &s.Chart, data.Calendar, func(day UsageDay) {
				if o.Day != nil {
					o.Day(ref, day)
				}
			})
		})
	})
}

// UsageRangeDraft keeps explicit range edits separate from adopted host bounds.
// Apply validates without inventing endpoints, swapping bounds or doing I/O.
type UsageRangeDraft struct {
	Start, End time.Time
	Error      string
}

// UsageRange renders native date/time drafts. Apply emits the original supplied
// ref with proposed bounds; host validates its zone/DST policy and starts a read.
func UsageRange(c *ui.Context, d *UsageRangeDraft, applied UsageRef, apply func(UsageRef)) {
	QueryBar(c, func() {
		ui.Column(c).Children(func() { ui.Text(c, "开始（含）"); ui.DateInput(c, &d.Start); ui.TimeInput(c, &d.Start) })
		ui.Column(c).Children(func() { ui.Text(c, "结束（不含）"); ui.DateInput(c, &d.End); ui.TimeInput(c, &d.End) })
		StyleButton(c, ui.Button(c, "应用范围"), ButtonStyle{Variant: Primary}).OnClick(func() {
			if d.Start.IsZero() || d.End.IsZero() || !d.Start.Before(d.End) {
				d.Error = "请提供开始早于结束的完整范围"
				return
			}
			d.Error = ""
			next := applied
			next.Start = d.Start
			next.End = d.End
			if apply != nil {
				apply(next)
			}
		})
		StyleButton(c, ui.Button(c, "取消范围编辑"), ButtonStyle{Variant: Quiet}).OnClick(func() { d.Start = applied.Start; d.End = applied.End; d.Error = "" })
	})
	ui.Text(c, applied.Timezone+" · [开始, 结束) · 日边界由宿主提供").TextColor(c.Theme().TextMuted)
	if d.Error != "" {
		ui.Text(c, d.Error).Role(ui.RoleStatus).TextColor(c.Theme().Danger)
	}
}
