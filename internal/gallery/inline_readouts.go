package gallery

import (
	"fmt"
	"slices"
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
	Sample    string
	Inspected int
	Offset    time.Duration
	Live      bool
	Started   time.Time
}

type inlineReadoutFamily struct{ Forms, Modules, Previews [5]inlineReadoutDemo }

func inlineCopy(language, key string) string { return galleryText(language, "inlineReadout"+key) }

var inlineStatsSamples = []diffviewer.DiffStatsOptions{
	{Added: 37, Deleted: 8, Status: diffviewer.StatsComplete},
	{Added: 18446744073709551615, Deleted: 7, Status: diffviewer.StatsComplete},
	{Status: diffviewer.StatsComplete},
	{Added: 12, Status: diffviewer.StatsPartial},
	{Status: diffviewer.StatsPartial},
	{Status: diffviewer.StatsPending},
	{Status: diffviewer.StatsUnknown},
	{Status: diffviewer.StatsBinary},
	{Status: diffviewer.StatsUncountable},
	{Added: 240, Status: diffviewer.StatsComplete},
	{Deleted: 240, Status: diffviewer.StatsComplete},
}

var inlineStatsSampleIDs = []string{"mixed", "large", "zero", "partial", "partial-zero", "pending", "unknown", "binary", "uncountable", "added", "deleted"}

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

func (d *inlineReadoutDemo) now(frame time.Time) time.Time {
	now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC).Add(d.Offset)
	if d.Live {
		now = now.Add(max(0, frame.Sub(d.Started)))
	}
	return now
}

func renderInlineReadout(c *ui.Context, index int, d *inlineReadoutDemo, compact, active bool) {
	frame := c.Now()
	now := d.now(frame)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	root.Children(func() {
		readout := func(c *ui.Context) ui.Element {
			if index < 3 {
				o := d.statistics()
				o.Variant = diffviewer.StatsVariant(index)
				return diffviewer.DiffStats(c, o)
			} else {
				event := time.Date(2032, 6, 18, 11, 59, 10, 0, time.UTC)
				return timer.RelativeTime(c, timer.RelativeTimeOptions{Time: event, Now: now})
			}
		}
		readout(c.Key("standalone"))
		ui.Row(c.Key("composed-row")).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			b := button.StyleButton(c, ui.ButtonBase(c.Key("original-item")), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
				Width(0).Grow(1).MinWidth(0).Padding(0).Justify(ui.Start).Label(inlineCopy(c.Locale(), "Item"))
			b.Children(func() {
				ui.Text(c, inlineCopy(c.Locale(), "Item")).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.FontBody).AccessHidden(true)
			})
			b.OnClick(func() { d.Inspected++ })
			readout(c.Key("trailing")).AlignSelf(ui.Center)
		})
		if compact {
			return
		}
		if index == 4 {
			for i, age := range []time.Duration{0, time.Minute, time.Hour, 24 * time.Hour, 7 * 24 * time.Hour, 35 * 24 * time.Hour, -30 * time.Second, -2 * time.Hour} {
				ui.Row(c.Key(i)).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprint(age)).Grow(1).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					timer.RelativeTime(c, timer.RelativeTimeOptions{Time: now.Add(-age), Now: now})
				})
			}
			timer.RelativeTime(c.Key("unknown"), timer.RelativeTimeOptions{})
		}
		ui.Row(c.Key("controls")).Wrap().Gap(4).Children(func() {
			if index < 3 {
				segmented.Segmented(c.Key("data"), &d.Sample, inlineStatsChoices(c.Locale()), segmented.SegmentedOptions{Label: inlineCopy(c.Locale(), "Data"), Size: button.Small})
			} else {
				button.Button(c.Key("advance"), inlineCopy(c.Locale(), "Advance"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Offset += time.Minute })
				label := "Start"
				if d.Live {
					label = "Pause"
				}
				button.Button(c.Key("clock"), inlineCopy(c.Locale(), label), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() {
					if d.Live {
						d.Offset += max(0, frame.Sub(d.Started))
					} else {
						d.Started = frame
					}
					d.Live = !d.Live
				})
				button.Button(c.Key("reset"), inlineCopy(c.Locale(), "Reset"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Offset = 0; d.Live = false })
			}
		})
		ui.Text(c, fmt.Sprintf(inlineCopy(c.Locale(), "Feedback"), d.Inspected)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
	})
	if index >= 3 {
		refreshTimer(c, root, active && d.Live, time.Second)
	}
}

func (s *State) inlineReadoutSections(index int) []documentSection {
	d := &s.InlineReadouts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.InlineReadouts.Modules[index]
	}
	return []documentSection{{ID: "usage", Title: inlineCopy(s.locale, fmt.Sprintf("Title%d", index)), Body: func(c *ui.Context, _ float32) {
		ui.Text(c, inlineCopy(c.Locale(), "Help")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
		code := ""
		if index < 3 {
			o := d.statistics()
			code = fmt.Sprintf("diffviewer.DiffStats(c.Key(\"original-change\"), diffviewer.DiffStatsOptions{\n    Added: %d, Deleted: %d,\n    Status: diffviewer.%s, Variant: diffviewer.%s,\n})", o.Added, o.Deleted, [...]string{"StatsUnknown", "StatsComplete", "StatsPartial", "StatsPending", "StatsBinary", "StatsUncountable"}[o.Status], [...]string{"StatsNumbers", "StatsBar", "StatsCompact"}[index])
		} else {
			code = "// The application retains event/now and schedules refresh only while visible.\n// Convert event.In(viewerLocation) to select the display zone.\ntimer.RelativeTime(c.Key(\"original-event\"), timer.RelativeTimeOptions{\n    Time: event, Now: now,\n})"
		}
		s.documentExample(c, documentExampleOptions{ID: inlineReadoutIDs[index], Label: inlineCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: code, Preview: func() {
			renderInlineReadout(c, index, d, false, s.Mode == "" || s.Browser.ModuleStageOnly)
		}})
	}}}
}

func inlineReadoutCatalogEntry(index int) CatalogEntry {
	doc, group, module := "diff-statistics", "专业组件", "变更统计"
	if index >= 3 {
		doc, group, module = "relative-time", "基础控件", "事件时间"
	}
	return CatalogEntry{Index: 560 + index, ID: inlineReadoutIDs[index], Name: inlineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: inlineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: inlineCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "数据展示", Doc: "docs/components/" + doc + ".md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.inlineReadoutSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.inlineReadoutSections(index) {
				section.Body(c, size.ContentWidth)
			}
		},
	}
}

func inlineReadoutIndex(id string) int { return slices.Index(inlineReadoutIDs, id) }
