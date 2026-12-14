package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var usageMeterIDs = []string{"usage-basic", "usage-segmented", "usage-compact", "usage-near-limit", "usage-over-limit", "usage-unknown", "context-usage", "capacity-bar", "reading-rows", "cycle-readings", "capacity-bar-slim", "reading-rows-slim", "cycle-readings-slim"}
var usageMeterNames = []string{"Basic", "Segmented", "Compact", "Near", "Over", "Unknown", "Context", "Bar", "Rows", "Cycle", "SlimBar", "SlimRows", "SlimCycle"}

func usageMeterIndex(id string) int       { return slices.Index(usageMeterIDs, id) }
func usageCopy(locale, key string) string { return galleryText(locale, "usage"+key) }

type readingLabelMeasureKey struct {
	locale   string
	font     string
	fontSize float32
	slim     bool
}

type usageCodeKey struct {
	Locale                          string
	Added, Known, Expanded, Unknown bool
	Step                            int
	LabelWidth                      float32
}
type usageDemo struct {
	Added, Known, Expanded, Unknown *ui.Signal[bool]
	Step                            *ui.Signal[int]
	labelWidth                      *ui.Signal[float32]
	labelMeasureKey                 readingLabelMeasureKey
	labelMeasureW                   float32
	code                            exampleCodeCache
}
type usageFamily struct{ Forms, Modules, Previews [13]usageDemo }

func (d *usageDemo) init() {
	if d.Added == nil {
		d.Added = ui.NewSignal(false)
	}
	if d.Known == nil {
		d.Known = ui.NewSignal(false)
	}
	if d.Expanded == nil {
		d.Expanded = ui.NewSignal(true)
	}
	if d.Unknown == nil {
		d.Unknown = ui.NewSignal(false)
	}
	if d.Step == nil {
		d.Step = ui.NewSignal(0)
	}
	if d.labelWidth == nil {
		d.labelWidth = ui.NewSignal(float32(0))
	}
}

type usageDemoSpec struct {
	Label    string
	Unit     string
	Used     float64
	Limit    float64
	Unknown  bool
	Compact  bool
	Segments []meter.UsageSegment
}

func usageOptions(index int, d *usageDemo, locale string) usageDemoSpec {
	o := usageDemoSpec{Label: usageCopy(locale, "Storage"), Unit: "GB", Used: 12.4, Limit: 20}
	if index == 1 || index == 2 || index == 4 {
		o.Segments = []meter.UsageSegment{{ID: "docs", Label: usageCopy(locale, "Documents"), Value: 4.2}, {ID: "photos", Label: usageCopy(locale, "Photos"), Value: 6.1}, {ID: "backup", Label: usageCopy(locale, "Backups"), Value: 2.1}}
	}
	if index == 2 {
		o.Compact = true
	}
	if index == 3 {
		o.Used = 18.6
	}
	if index == 4 {
		o.Limit = 10
	}
	if index == 5 {
		o.Used = 0
		o.Unknown = d.Known == nil || !d.Known.Get()
	}
	if d.Added != nil && d.Added.Get() {
		o.Used += 4
		if len(o.Segments) > 0 {
			o.Segments[1].Value += 4
		}
	}
	return o
}

// These assignments belong to the context demos, not to the public component.
func contextDemoColorSlot(id string) int {
	switch id {
	case "instructions", "system":
		return 1
	case "messages":
		return 2
	case "files":
		return 3
	case "skills":
		return 4
	case "summary":
		return 5
	default:
		return 0
	}
}

const usageContextBuffer = 28000.0

// Each snapshot supplies an exact breakdown whose categories sum to Used and
// whose Used + Remaining + Buffer equals Window.
func usageContext(d *usageDemo, locale string) meter.ContextSnapshot {
	d.init()
	const window = 500000.0
	values := []float64{16000, 8000, 276000, 10000, 8000, 1200, 800}
	used := 320000.0
	at := "2025-01-01 09:00 UTC"
	snapshotID := "context-breakdown-1"
	if d.Added.Get() {
		values = []float64{16000, 8000, 419000, 8000, 7000, 1200, 800}
		used = 460000
		at = "2025-01-01 09:15 UTC"
		snapshotID = "context-breakdown-2"
	}
	amount := func(value float64) meter.ContextAmount {
		return meter.ContextAmount{Known: true, Amount: value, Text: usageSampleNumber(value)}
	}
	buffer := meter.ContextAmount{Known: true, Amount: usageContextBuffer, Text: usageSampleNumber(usageContextBuffer)}
	v := meter.ContextSnapshot{
		Ref:   meter.ContextRef{Program: "editor", Session: "workspace", Snapshot: snapshotID, Request: snapshotID},
		Scope: "Editor", Basis: usageCopy(locale, "Observed"), At: at,
		SourceLabel: usageCopy(locale, "NativeSource"),
		Used:        amount(used), Window: amount(window), Remaining: amount(window - used - usageContextBuffer),
		Buffer:               &buffer,
		CategoriesComparable: true,
	}
	ids := []string{"tools", "instructions", "messages", "skills", "files", "environment", "other"}
	names := []string{"ContextTools", "ContextInstructions", "ContextMessages", "ContextSkills", "ContextFiles", "ContextEnvironment", "ContextOther"}
	for i, value := range values {
		v.Categories = append(v.Categories, meter.ContextCategory{ID: ids[i], Name: usageCopy(locale, names[i]), Value: amount(value), Color: meter.UsageColor(i)})
	}
	v.Used.Known, v.Remaining.Known = !d.Unknown.Get(), !d.Unknown.Get()
	return v
}

func usageSampleNumber(v float64) string {
	if v >= 1000 {
		return fmt.Sprintf("%.1fk", v/1000)
	}
	return fmt.Sprintf("%.0f", v)
}

func renderUsageMeter(index int, d *usageDemo) {
	renderUsageMeterAtWidth(index, d, 0)
}

func renderUsageMeterAtWidth(index int, d *usageDemo, availW float32) {
	c := ui.Current()
	d.init()
	width := float32(460)
	if index == 2 {
		width = 300
	}
	if index == 6 {
		width = 360
	}
	if index == 8 || index == 11 {
		width = 520
	}
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	if index != 9 && index != 12 {
		root.Style(style.MaxWidth(width))
	}
	locale := c.Locale()
	root.Children(func() {
		switch {
		case index >= 7:
			renderCapacityReading(index, d, root.Size(), availW)
		case index == 6:
			meter.ContextUsage(func() meter.ContextSnapshot {
				snapshot := usageContext(d, locale)
				for i := range snapshot.Categories {
					snapshot.Categories[i].Color = meter.UsageColorFor(c.Theme(), i)
				}
				return snapshot
			}, d.Expanded)
		default:
			options := readers.MemoFunc(func() usageDemoSpec { return usageOptions(index, d, locale) }, nil)
			spec := options.Peek()
			opts := meter.UsageMeterOptions{
				Label:   prop.Str(spec.Label),
				Unit:    prop.Str(spec.Unit),
				Unknown: func() bool { return options.Get().Unknown },
				Compact: spec.Compact,
			}
			if len(spec.Segments) > 0 {
				opts.Segments = func() []meter.UsageSegment { return options.Get().Segments }
			}
			meter.UsageMeter(func() float64 { return options.Get().Used }, spec.Limit, opts)
		}
	})
}

func usageMeterSource(index int, d *usageDemo, locale string) string {
	d.init()
	cacheKey := usageCodeKey{Locale: locale, Added: d.Added.Get(), Known: d.Known.Get(), Expanded: d.Expanded.Get(), Unknown: d.Unknown.Get(), Step: d.Step.Get(), LabelWidth: d.labelWidth.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		if index >= 7 {
			return capacityReadingSource(index, d, locale)
		}
		if index == 6 {
			v := usageContext(d, locale)
			var b strings.Builder
			fmt.Fprintf(&b, "c := ui.Current()\nexpanded := ui.NewSignal(%t)\n", d.Expanded.Get())
			fmt.Fprintf(&b, "buffer := meter.ContextAmount{Known: true, Amount: %g, Text: %q}\n", usageContextBuffer, usageSampleNumber(usageContextBuffer))
			fmt.Fprintf(&b, "snapshot := func() meter.ContextSnapshot {\n    return meter.ContextSnapshot{\n        Ref: meter.ContextRef{Program: %q, Session: %q, Snapshot: %q, Request: %q},\n        Scope: %q, Basis: %q, At: %q, SourceLabel: %q,\n        Used: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},\n        Window: meter.ContextAmount{Known: true, Amount: %g, Text: %q},\n        Remaining: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},\n        Buffer: &buffer,\n        CategoriesComparable: true,\n        Categories: []meter.ContextCategory{\n", v.Ref.Program, v.Ref.Session, v.Ref.Snapshot, v.Ref.Request, v.Scope, v.Basis, v.At, v.SourceLabel, v.Used.Known, v.Used.Amount, v.Used.Text, v.Window.Amount, v.Window.Text, v.Remaining.Known, v.Remaining.Amount, v.Remaining.Text)
			for i, cat := range v.Categories {
				fmt.Fprintf(&b, "            {ID: %q, Name: %q, Color: meter.UsageColorFor(c.Theme(), %d), Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q}},\n", cat.ID, cat.Name, i, cat.Value.Amount, cat.Value.Text)
			}
			b.WriteString("        },\n    }\n}\nmeter.ContextUsage(snapshot, expanded)")
			return b.String()
		}
		o := usageOptions(index, d, locale)
		var b strings.Builder
		fmt.Fprintf(&b, "meter.UsageMeter(%g, %g, meter.UsageMeterOptions{\n    Label: prop.Str(%q), Unit: prop.Str(%q),\n", o.Used, o.Limit, o.Label, o.Unit)
		if o.Compact {
			b.WriteString("    Compact: true,\n")
		}
		if o.Unknown {
			b.WriteString("    Unknown: prop.True,\n")
		}
		if len(o.Segments) > 0 {
			b.WriteString("    Segments: func() []meter.UsageSegment {\n        return []meter.UsageSegment{\n")
			for _, seg := range o.Segments {
				fmt.Fprintf(&b, "            {ID: %q, Label: %q, Value: %g},\n", seg.ID, seg.Label, seg.Value)
			}
			b.WriteString("        }\n    },\n")
		}
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) usageMeterDetail(index int) documentDetail {
	d := &s.UsageMeters.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.UsageMeters.Modules[index]
	}
	d.init()
	exampleKey := "Example"
	if index >= 7 {
		exampleKey = "ReadingExample"
	}
	var code func() string
	if !s.Browser.ModuleStageOnly {
		code = func() string { return usageMeterSource(index, d, s.locale) }
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   usageCopy(s.locale, exampleKey),
			Preview: func(width float32) { renderUsageMeterAtWidth(index, d, width) },
			Settings: func() {
				c := ui.Current()
				if index >= 7 {
					if capacityReadingBaseKind(index) == 7 {
						button.Button(usageCopy(c.Locale(), "Consume"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Style(style.AlignSelf(style.Start)).OnClick(func() {
							d.Step.Set((d.Step.Peek() + 1) % 3)
						})
					} else {
						button.ToggleButton(d.Added, usageCopy(c.Locale(), "Consume"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Style(style.AlignSelf(style.Start))
					}
					checkbox.Checkbox(d.Unknown, checkbox.Options{Label: func() string { return usageCopy(c.Locale(), "ReadingUnknown") }})
				} else if index == 5 {
					checkbox.Checkbox(d.Known, checkbox.Options{Label: func() string { return usageCopy(c.Locale(), "Known") }})
				} else {
					addKey := "Add"
					if index == 6 {
						addKey = "SwitchSnapshot"
					}
					button.ToggleButton(d.Added, usageCopy(c.Locale(), addKey), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Style(style.AlignSelf(style.Start))
					if index == 6 {
						checkbox.Checkbox(d.Unknown, checkbox.Options{Label: func() string { return usageCopy(c.Locale(), "UnknownContext") }})
					}
				}
			},
		}},
		BuildCode: code,
	}
}
func usageMeterCatalogEntry(index int) CatalogEntry {
	group, module := "基础控件", "用量条"
	guide := "usage-meter"
	if index == 6 {
		group, module = "AI 组件", "上下文与用量"
		guide = "context-meter"
	}
	page := 238 + index
	if index >= 10 {
		page = 771 + index - 10
	} else if index >= 7 {
		page = 480 + index - 7
	}
	return CatalogEntry{Index: page, ID: usageMeterIDs[index], Name: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), ShortName: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), Purpose: usageCopy("zh-Hans", usageMeterNames[index]+"Description"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Topic: "usage-meter", Guide: guide, sourceFile: "usage_meter.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.usageMeterDetail(index), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.usageMeterDetail(index) }}
}
