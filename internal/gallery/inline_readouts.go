package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

var inlineReadoutIDs = []string{"inline-stats-numbers", "inline-stats-bar", "inline-stats-compact", "inline-relative-time", "inline-relative-boundaries"}

type inlineReadoutDemo struct {
	Sample, TimeSample *ui.Signal[string]
	Inspected          *ui.Signal[int]
	Offset             *ui.Signal[time.Duration]
	Live               *ui.Signal[bool]
	Started            time.Time
	frame              *ui.Signal[time.Time]
}

func (d *inlineReadoutDemo) init(index int) {
	if d.Sample != nil {
		return
	}
	d.Sample = ui.NewSignal(inlineStatsSampleIDs[0])
	selected := "recent"
	if index == 4 {
		selected = "minute"
	}
	d.TimeSample = ui.NewSignal(selected)
	d.Inspected = ui.NewSignal(0)
	d.Offset = ui.NewSignal(time.Duration(0))
	d.Live = ui.NewSignal(false)
	d.frame = ui.NewSignal(time.Time{})
}

type inlineReadoutFamily struct{ Forms, Modules, Previews [5]inlineReadoutDemo }

func inlineCopy(language, key string) string { return galleryText(language, "inlineReadout"+key) }

var inlineStatsSamples = []diffviewer.DiffCounts{
	{Added: 1280, Deleted: 340, Status: diffviewer.StatsComplete},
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

func (d *inlineReadoutDemo) statistics() diffviewer.DiffCounts {
	index := slices.Index(inlineStatsSampleIDs, d.Sample.Get())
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

func (d *inlineReadoutDemo) eventTime() time.Time {
	sample := d.TimeSample.Get()
	if sample == "unknown" {
		return time.Time{}
	}
	i := slices.Index(inlineTimeIDs, sample)
	if i < 0 || i >= len(inlineTimeAges) {
		i = 0
	}
	return inlineEpoch().Add(-inlineTimeAges[i])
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

func (d *inlineReadoutDemo) now() time.Time {
	now := inlineEpoch().Add(d.Offset.Get())
	if d.Live.Get() {
		now = now.Add(max(0, d.frame.Get().Sub(d.Started)))
	}
	return now
}

func (d *inlineReadoutDemo) clock(root ui.Element, active bool) func() time.Time {
	c := ui.Current()
	if active {
		visible := root.InView(ui.InViewOptions{})
		var cancel func()
		stop := func() {
			if cancel != nil {
				cancel()
				cancel = nil
			}
		}
		ui.OnCleanup(stop)
		var tick func()
		tick = func() {
			d.frame.Set(c.Now())
			cancel = c.After(time.Second, tick)
		}
		ui.Watch(func() bool {
			sample := d.TimeSample.Get()
			return d.Live.Get() && sample != "unknown" && sample != "unknown-now" &&
				!c.WindowHidden().Get() && c.WindowActive().Get() && visible.Get()
		}, func(run, _ bool) {
			stop()
			if run {
				tick()
			}
		})
	}
	return d.now
}

func renderInlineReadout(index int, d *inlineReadoutDemo, compact, active bool) {
	c := ui.Current()
	d.init(index)
	root := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(340), style.MinWidth(0), style.Gap(14))
	var now func() time.Time
	if index >= 3 {
		now = d.clock(root, index == 3 && active)
	}
	root.Children(func() {
		readout := func() ui.Element {
			if index < 3 {
				return diffviewer.DiffStats(func() diffviewer.DiffCounts { return d.statistics() }, diffviewer.DiffStatsOptions{
					Variant: diffviewer.StatsVariant(index),
				})
			}
			return timer.RelativeTime(
				func() time.Time { return d.eventTime() },
				func() time.Time {
					if d.TimeSample.Get() == "unknown-now" {
						return time.Time{}
					}
					return now()
				},
				timer.RelativeTimeOptions{},
			)
		}
		standalone := ui.Row().Key("standalone").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(12))
		if !compact {
			standalone.Style(style.Padding(0, 13))
		}
		standalone.Children(func() {
			if !compact {
				ui.Text(inlineCopy(c.Locale(), "Standalone")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.MinWidth(0))
			}
			readout().Style(style.AlignSelf(style.Center))
		})
		primary := func() {
			c := ui.Current()
			inlineReadoutRow(inlineCopy(c.Locale(), "Item"), func() { d.Inspected.Set(d.Inspected.Peek() + 1) }, func() { readout().Style(style.AlignSelf(style.Center)) })
		}
		if compact {
			primary()
			return
		}
		ui.Column().Key("sidebar").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 12), style.Gap(4), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.6)), style.Background(style.Palette.Background)).Children(func() {
			if index == 4 {
				for _, delta := range []time.Duration{time.Second, 0, -time.Second} {
					if delta == 0 {
						primary()
						continue
					}
					name := "Before"
					if delta < 0 {
						name = "After"
					}
					delta := delta
					label := prop.Str(inlineCopy(c.Locale(), "ReferenceTime"))
					inlineReadoutRow(inlineCopy(c.Locale(), name), nil, func() {
						timer.RelativeTime(
							func() time.Time { return d.eventTime().Add(delta) },
							now,
							timer.RelativeTimeOptions{Label: label},
						).Style(style.AlignSelf(style.Center))
					})
				}
				return
			}
			primary()
			for i, name := range []string{"notes/preview.go", "README.md", "assets/cover.png"} {
				inlineReadoutRow(name, nil, func() {
					c := ui.Current()
					if index < 3 {
						counts := diffviewer.DiffCounts{Added: 2480, Deleted: 1120, Status: diffviewer.StatsComplete}
						if i == 1 {
							counts.Added, counts.Deleted = 0, 0
						}
						if i == 2 {
							counts.Status = diffviewer.StatsBinary
						}
						diffviewer.DiffStats(counts, diffviewer.DiffStatsOptions{
							Variant: diffviewer.StatsVariant(index),
							Label:   prop.Str(inlineCopy(c.Locale(), "ReferenceStats")),
						}).Style(style.AlignSelf(style.Center))
					} else {
						ev := inlineEpoch().Add(-3 * time.Hour)
						if i == 1 {
							ev = inlineEpoch().Add(-40 * 24 * time.Hour)
						}
						if i == 2 {
							ev = time.Time{}
						}
						timer.RelativeTime(
							func() time.Time { return ev },
							now,
							timer.RelativeTimeOptions{Label: prop.Str(inlineCopy(c.Locale(), "ReferenceTime"))},
						).Style(style.AlignSelf(style.Center))
					}
				})
			}
		})
	})
}

func inlineReadoutRow(name string, action func(), trailing func()) {
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(30), style.Gap(12), style.Align(style.Center)).Children(func() {
		if action != nil {
			button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}, Content: func() {
				ui.Text(name).Style(style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), paintutil.BodySize(theme.TokensOf()), style.FontWeight(400)).AccessHidden(true)
			}}).Style(style.Width(0), style.Grow(1), style.MinWidth(0), style.Padding(0), style.Justify(style.Start)).Tooltip(name).OnClick(action)
		} else {
			ui.Text(name).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), paintutil.BodySize(theme.TokensOf())).Tooltip(name)
		}
		trailing()
	})
}

func renderInlineReadoutSettings(index int, d *inlineReadoutDemo) {
	c := ui.Current()
	d.init(index)
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		if index < 3 {
			ui.Text(inlineCopy(c.Locale(), "Data")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			galleryReduced(true, func() {
				segmented.Segmented(d.Sample, inlineStatsChoices(c.Locale()), segmented.Options{Label: func() string { return inlineCopy(c.Locale(), "Data") }, Size: button.Small})
			})
		} else {
			ui.Text(inlineCopy(c.Locale(), "TimeData")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			galleryReduced(true, func() {
				segmented.Segmented(d.TimeSample, inlineTimeChoices(c.Locale(), index), segmented.Options{Label: func() string { return inlineCopy(c.Locale(), "TimeData") }, Size: button.Small})
			})
		}
		if index == 3 {
			ui.Row().Key("controls").Style(style.Wrap(true), style.Gap(4)).Children(func() {
				o := button.Options{Style: button.Style{Size: button.Small}}
				button.Button(inlineCopy(c.Locale(), "Advance"), o).OnClick(func() { d.Offset.Set(d.Offset.Peek() + time.Minute) })
				button.Button(func() string {
					if d.Live.Get() {
						return inlineCopy(c.Locale(), "Pause")
					}
					return inlineCopy(c.Locale(), "Start")
				}, o).OnClick(func() {
					now := c.Now()
					if d.Live.Peek() {
						d.Offset.Set(d.Offset.Peek() + max(0, now.Sub(d.Started)))
					} else {
						d.Started = now
					}
					d.Live.Set(!d.Live.Peek())
				})
				button.Button(inlineCopy(c.Locale(), "Reset"), o).OnClick(func() { d.Offset.Set(0); d.Live.Set(false) })
			})
		}
	})
}

func (d *inlineReadoutDemo) source(index int) string {
	if index < 3 {
		o := d.statistics()
		return fmt.Sprintf("diffviewer.DiffStats(diffviewer.DiffCounts{\n    Added: %d, Deleted: %d,\n    Status: diffviewer.%s,\n}, diffviewer.DiffStatsOptions{\n    Variant: diffviewer.%s,\n})", o.Added, o.Deleted, [...]string{"StatsUnknown", "StatsComplete", "StatsPartial", "StatsPending", "StatsBinary", "StatsUncountable"}[o.Status], [...]string{"StatsNumbers", "StatsBar", "StatsCompact"}[index])
	}
	stamp := func(v time.Time) string {
		if v.IsZero() {
			return "time.Time{}"
		}
		return fmt.Sprintf("time.Date(%d, %d, %d, %d, %d, %d, %d, time.UTC)", v.Year(), v.Month(), v.Day(), v.Hour(), v.Minute(), v.Second(), v.Nanosecond())
	}
	observed := d.now()
	if d.TimeSample.Get() == "unknown-now" {
		observed = time.Time{}
	}
	code := fmt.Sprintf(`// Keep the original event and update now only while visible.
event := %s
now := ui.NewSignal(%s)
`, stamp(d.eventTime()), stamp(observed))
	if index == 4 {
		return code + `for _, delta := range []time.Duration{time.Second, 0, -time.Second} {
    timer.RelativeTime(func() time.Time { return event.Add(delta) }, now.Get, timer.RelativeTimeOptions{})
}`
	}
	return code + "timer.RelativeTime(func() time.Time { return event }, now.Get, timer.RelativeTimeOptions{})"
}

func (s *State) inlineReadoutSections(index int) documentDetail {
	d := &s.InlineReadouts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.InlineReadouts.Modules[index]
	}
	d.init(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: inlineCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderInlineReadout(index, d, false, s.documentStageActive())
			},
			Settings: func() { renderInlineReadoutSettings(index, d) },
			Feedback: func() {
				c := ui.Current()
				ui.Textf(inlineCopy(c.Locale(), "Feedback"), d.Inspected).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			},
		}},
		BuildCode: func() string { return d.source(index) },
	}
}

func inlineReadoutCatalogEntry(index int) CatalogEntry {
	topic, guide, group, module := "diff-statistics", "diff-stats", "专业组件", "变更统计"
	if index >= 3 {
		topic, guide, group, module = "relative-time", "timer", "基础控件", "事件时间"
	}
	return CatalogEntry{Index: 560 + index, ID: inlineReadoutIDs[index], Name: inlineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: inlineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: inlineCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "数据展示", Topic: topic, Guide: guide, sourceFile: "inline_readouts.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.inlineReadoutSections(index) },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.inlineReadoutSections(index), size.ContentWidth)
		},
	}
}

func inlineReadoutIndex(id string) int { return slices.Index(inlineReadoutIDs, id) }
