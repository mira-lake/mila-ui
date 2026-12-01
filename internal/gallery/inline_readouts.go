package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

var inlineReadoutIDs = []string{"inline-stats-numbers", "inline-stats-bar", "inline-stats-compact", "inline-relative-time", "inline-relative-boundaries"}

type inlineReadoutDemo struct {
	Sample     string
	TimeSample string
	Inspected  int
	Offset     time.Duration
	Live       bool
	Started    time.Time
}

type inlineReadoutFamily struct{ Forms, Modules, Previews [5]inlineReadoutDemo }

func inlineCopy(language, key string) string { return galleryText(language, "inlineReadout"+key) }

var inlineStatsSamples = []diffviewer.DiffStatsOptions{
	{Added: 37, Deleted: 8, Status: diffviewer.StatsComplete},
	{Added: 12480, Deleted: 392, Status: diffviewer.StatsComplete},
	{Status: diffviewer.StatsComplete},
	{Added: 12, Status: diffviewer.StatsPartial},
	{Status: diffviewer.StatsPartial},
	{Status: diffviewer.StatsPending},
	{Status: diffviewer.StatsUnknown},
	{Status: diffviewer.StatsBinary},
	{Status: diffviewer.StatsUncountable},
	{Added: 240, Status: diffviewer.StatsComplete},
	{Deleted: 240, Status: diffviewer.StatsComplete},
	{Added: 18446744073709551615, Deleted: 7, Status: diffviewer.StatsComplete},
}

var inlineStatsSampleIDs = []string{"mixed", "large", "zero", "partial", "partial-zero", "pending", "unknown", "binary", "uncountable", "added", "deleted", "extreme"}

func (d *inlineReadoutDemo) statistics() diffviewer.DiffStatsOptions {
	if d.Sample == "" {
		d.Sample = inlineStatsSampleIDs[0]
	}
	index := slices.Index(inlineStatsSampleIDs, d.Sample)
	if index < 0 {
		index = 0
	}
	return inlineStatsSamples[index]
}

func inlineStatsChoices(language string) []segmented.SegmentOption {
	options := make([]segmented.SegmentOption, len(inlineStatsSampleIDs))
	for i, id := range inlineStatsSampleIDs {
		options[i] = segmented.SegmentOption{ID: id, Label: inlineCopy(language, fmt.Sprintf("Sample%d", i))}
	}
	return options
}

var inlineTimeIDs = []string{"recent", "minute", "hour", "day", "week", "date", "year", "future", "unknown", "unknown-now"}
var inlineTimeAges = []time.Duration{50 * time.Second, time.Minute, time.Hour, 24 * time.Hour, 7 * 24 * time.Hour, 35 * 24 * time.Hour, 366 * 24 * time.Hour, -2 * time.Hour}

func inlineEpoch() time.Time { return time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC) }

func (d *inlineReadoutDemo) eventTime(index int, now time.Time) timer.RelativeTimeOptions {
	if d.TimeSample == "" {
		d.TimeSample = "recent"
		if index == 4 {
			d.TimeSample = "minute"
		}
	}
	i := slices.Index(inlineTimeIDs, d.TimeSample)
	o := timer.RelativeTimeOptions{Time: inlineEpoch().Add(-50 * time.Second), Now: now}
	if i >= 0 && i < len(inlineTimeAges) {
		o.Time = inlineEpoch().Add(-inlineTimeAges[i])
	}
	if d.TimeSample == "unknown" {
		o.Time = time.Time{}
	}
	if d.TimeSample == "unknown-now" {
		o.Now = time.Time{}
	}
	return o
}

func inlineTimeChoices(language string, index int) []segmented.SegmentOption {
	options := []segmented.SegmentOption{}
	for i, id := range inlineTimeIDs {
		if index == 4 && (i < 1 || i > 5) {
			continue
		}
		options = append(options, segmented.SegmentOption{ID: id, Label: inlineCopy(language, fmt.Sprintf("Time%d", i))})
	}
	return options
}

func (d *inlineReadoutDemo) now(frame time.Time) time.Time {
	now := inlineEpoch().Add(d.Offset)
	if d.Live {
		now = now.Add(max(0, frame.Sub(d.Started)))
	}
	return now
}

func renderInlineReadout(c *ui.Context, index int, d *inlineReadoutDemo, compact, active bool) {
	now := d.now(c.Now())
	root := ui.Column(c).FillWidth().MaxWidth(340).MinWidth(0).Gap(14)
	root.Children(func() {
		readout := func(c *ui.Context, label string) ui.Element {
			if index < 3 {
				o := d.statistics()
				o.Variant = diffviewer.StatsVariant(index)
				o.Label = label
				return diffviewer.DiffStats(c, o)
			}
			o := d.eventTime(index, now)
			o.Label = label
			return timer.RelativeTime(c, o)
		}
		standalone := ui.Row(c.Key("standalone")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12)
		if !compact {
			standalone.Padding(0, 13)
		}
		standalone.Children(func() {
			if !compact {
				ui.Text(c, inlineCopy(c.Locale(), "Standalone")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Grow(1).MinWidth(0)
			}
			readout(c.Key("reading"), "").AlignSelf(ui.Center)
		})
		primary := func(c *ui.Context) {
			inlineReadoutRow(c, inlineCopy(c.Locale(), "Item"), func() { d.Inspected++ }, func(c *ui.Context) { readout(c, "").AlignSelf(ui.Center) })
		}
		if compact {
			primary(c.Key("primary"))
			return
		}
		ui.Column(c.Key("sidebar")).FillWidth().MinWidth(0).Padding(8, 12).Gap(4).Radius(8).
			Border(1, c.Theme().Border.Alpha(.6)).Background(c.Theme().Background).Children(func() {
			if index == 4 {
				o := d.eventTime(index, now)
				for i, delta := range []time.Duration{time.Second, 0, -time.Second} {
					if delta == 0 {
						primary(c.Key("primary"))
						continue
					}
					name := "Before"
					if delta < 0 {
						name = "After"
					}
					r := o
					r.Time = o.Time.Add(delta)
					r.Label = inlineCopy(c.Locale(), "ReferenceTime")
					inlineReadoutRow(c.Key(i), inlineCopy(c.Locale(), name), nil, func(c *ui.Context) { timer.RelativeTime(c, r).AlignSelf(ui.Center) })
				}
				return
			}
			primary(c.Key("primary"))
			for i, name := range []string{"notes/preview.go", "README.md", "assets/cover.png"} {
				inlineReadoutRow(c.Key(i), name, nil, func(c *ui.Context) {
					if index < 3 {
						o := diffviewer.DiffStatsOptions{Added: 84, Deleted: 19, Status: diffviewer.StatsComplete, Variant: diffviewer.StatsVariant(index), Label: inlineCopy(c.Locale(), "ReferenceStats")}
						if i == 1 {
							o.Added, o.Deleted = 0, 0
						}
						if i == 2 {
							o.Status = diffviewer.StatsBinary
						}
						diffviewer.DiffStats(c, o).AlignSelf(ui.Center)
					} else {
						o := timer.RelativeTimeOptions{Time: inlineEpoch().Add(-3 * time.Hour), Now: now, Label: inlineCopy(c.Locale(), "ReferenceTime")}
						if i == 1 {
							o.Time = inlineEpoch().Add(-40 * 24 * time.Hour)
						}
						if i == 2 {
							o.Time = time.Time{}
						}
						timer.RelativeTime(c, o).AlignSelf(ui.Center)
					}
				})
			}
		})
	})
	if index == 3 {
		o := d.eventTime(index, now)
		refreshTimer(c, root, active && d.Live && !o.Time.IsZero() && !o.Now.IsZero(), time.Second)
	}
}

func inlineReadoutRow(c *ui.Context, name string, action func(), trailing func(*ui.Context)) {
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(30).Gap(12).AlignItems(ui.Center).Children(func() {
		if action != nil {
			b := button.StyleButton(c, ui.ButtonBase(c.Key("original-item")), button.Style{Variant: button.Quiet, Size: button.Small}).
				Width(0).Grow(1).MinWidth(0).Padding(0).Justify(ui.Start).Label(name).Tooltip(name)
			b.Children(func() {
				ui.Text(c, name).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.TokensOf(c).Typography.Body).FontWeight(400).AccessHidden(true)
			})
			b.OnClick(action)
		} else {
			ui.Text(c, name).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.TokensOf(c).Typography.Body).Tooltip(name)
		}
		trailing(c.Key("trailing"))
	})
}

func renderInlineReadoutSettings(c *ui.Context, index int, d *inlineReadoutDemo) {
	frame := c.Now()
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		if index < 3 {
			ui.Text(c, inlineCopy(c.Locale(), "Data")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			segmented.Segmented(c.Key("data"), &d.Sample, inlineStatsChoices(c.Locale()), segmented.Options{Label: inlineCopy(c.Locale(), "Data"), Size: button.Small, ReduceMotion: true})
		} else {
			ui.Text(c, inlineCopy(c.Locale(), "TimeData")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			segmented.Segmented(c.Key("time-data"), &d.TimeSample, inlineTimeChoices(c.Locale(), index), segmented.Options{Label: inlineCopy(c.Locale(), "TimeData"), Size: button.Small, ReduceMotion: true})
		}
		if index == 3 {
			ui.Row(c.Key("controls")).Wrap().Gap(4).Children(func() {
				button.Button(c.Key("advance"), inlineCopy(c.Locale(), "Advance"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Offset += time.Minute })
				label := "Start"
				if d.Live {
					label = "Pause"
				}
				button.Button(c.Key("clock"), inlineCopy(c.Locale(), label), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
					if d.Live {
						d.Offset += max(0, frame.Sub(d.Started))
					} else {
						d.Started = frame
					}
					d.Live = !d.Live
				})
				button.Button(c.Key("reset"), inlineCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Offset = 0; d.Live = false })
			})
		}
	})
}

func (s *State) inlineReadoutSections(index int) []documentSection {
	d := &s.InlineReadouts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.InlineReadouts.Modules[index]
	}
	return []documentSection{{ID: "usage", Title: inlineCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
		if !s.Browser.ModuleStageOnly {
			helpKey := "Help"
			if index >= 3 {
				helpKey = "TimeHelp"
			}
			ui.Text(c, inlineCopy(c.Locale(), helpKey)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		code := ""
		if index < 3 {
			o := d.statistics()
			code = fmt.Sprintf("diffviewer.DiffStats(c.Key(\"original-change\"), diffviewer.DiffStatsOptions{\n    Added: %d, Deleted: %d,\n    Status: diffviewer.%s, Variant: diffviewer.%s,\n})", o.Added, o.Deleted, [...]string{"StatsUnknown", "StatsComplete", "StatsPartial", "StatsPending", "StatsBinary", "StatsUncountable"}[o.Status], [...]string{"StatsNumbers", "StatsBar", "StatsCompact"}[index])
		} else {
			code = "// The application retains event/now and schedules refresh only while visible.\n// Convert event.In(viewerLocation) to select the display zone.\ntimer.RelativeTime(c.Key(\"original-event\"), timer.RelativeTimeOptions{\n    Time: event, Now: now,\n})"
			if d.TimeSample == "unknown" {
				code = strings.Replace(code, "Time: event", "Time: time.Time{}", 1)
			}
			if d.TimeSample == "unknown-now" {
				code = strings.Replace(code, "Now: now", "Now: time.Time{}", 1)
			}
			if index == 4 {
				code = "// One original event, inspected before/at/after the chosen age boundary.\nfor i, delta := range []time.Duration{time.Second, 0, -time.Second} {\n    timer.RelativeTime(c.Key(i), timer.RelativeTimeOptions{Time: event.Add(delta), Now: now})\n}"
			}
		}
		s.documentExample(c, documentExampleOptions{ID: inlineReadoutIDs[index], Label: inlineCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: code, Preview: func() {
			renderInlineReadout(c, index, d, false, s.stageActive(c))
		}, Settings: func() { renderInlineReadoutSettings(c, index, d) }, Feedback: func() {
			ui.Text(c, fmt.Sprintf(inlineCopy(c.Locale(), "Feedback"), d.Inspected)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		}})
	}}}
}

func inlineReadoutCatalogEntry(index int) CatalogEntry {
	topic, group, module := "diff-statistics", "专业组件", "变更统计"
	if index >= 3 {
		topic, group, module = "relative-time", "基础控件", "事件时间"
	}
	return CatalogEntry{Index: 560 + index, ID: inlineReadoutIDs[index], Name: inlineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: inlineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: inlineCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "数据展示", Topic: topic, sourceFile: "inline_readouts.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.inlineReadoutSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.inlineReadoutSections(index) {
				section.Body(c, size.ContentWidth)
			}
		},
	}
}

func inlineReadoutIndex(id string) int { return slices.Index(inlineReadoutIDs, id) }
