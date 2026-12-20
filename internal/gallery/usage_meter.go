package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

var usageMeterIDs = []string{"usage-basic", "usage-segmented", "usage-compact", "usage-near-limit", "usage-over-limit", "usage-unknown", "context-usage", "capacity-bar", "reading-rows", "cycle-readings", "capacity-bar-slim", "reading-rows-slim", "cycle-readings-slim", "capacity-projection", "reading-reset", "reading-stacked", "bar-strip"}
var usageMeterCodes = [...]string{"UsageMeter-01", "UsageMeter-02", "UsageMeter-03", "UsageMeter-04", "UsageMeter-05", "UsageMeter-06", "Context-02", "CapacityBar-01", "ReadingRow-01", "ReadingRow-03", "CapacityBar-02", "ReadingRow-02", "ReadingRow-04", "CapacityBar-03", "ReadingRow-05", "ReadingRow-06", "BarStrip-01"}
var usageMeterNames = []string{"Basic", "Segmented", "Compact", "Near", "Over", "Unknown", "Context", "Bar", "Rows", "Cycle", "SlimBar", "SlimRows", "SlimCycle", "Projection", "ResetRow", "Stacked", "BarStrip"}

func usageMeterIndex(id string) int       { return stringIndex(usageMeterIDs, id) }
func usageCopy(locale, key string) string { return galleryText(locale, "usage"+key) }

type readingLabelMeasureKey struct {
	locale   string
	font     string
	fontSize float32
	slim     bool
}

type usageDemo struct {
	Added, Known, Expanded, Unknown *ui.Signal[bool]
	Step                            *ui.Signal[int]
	Selected                        *ui.Signal[string]
	labelWidth                      *ui.Signal[float32]
	labelMeasureKey                 readingLabelMeasureKey
	labelMeasureW                   float32
}
type usageFamily struct {
	Forms, Modules, Previews [len(usageMeterCodes)]usageDemo
}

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
	if d.Selected == nil {
		d.Selected = ui.NewSignal("current")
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
		v.Categories = append(v.Categories, meter.ContextCategory{ID: ids[i], Name: usageCopy(locale, names[i]), Value: amount(value)})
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

func usageMeterUnknownReservedHeight(tok *theme.Tokens) float32 {
	if tok == nil {
		fallback := theme.TokensFor(nil)
		tok = &fallback
	}
	// Reserve room for the label, headline, track, and remaining-capacity line so
	// toggling unknown and measured zero keeps the title top-aligned without shifting.
	h := (tok.Typography.Body+tok.Typography.Section+tok.Typography.Caption)*theme.LineHeightBody +
		theme.SpaceMicro +
		theme.SpaceControl +
		theme.CapacityTrackHeight +
		theme.SpaceInline +
		theme.SpaceTight
	return float32(math.Ceil(float64(h)))
}

func renderUsageMeterAtWidth(index int, d *usageDemo, availW float32) {
	c := ui.Current()
	d.init()
	width := float32(460)
	switch index {
	case 2:
		width = 300
	case 6:
		width = 360
	case 8, 11:
		width = 520
	case 16:
		// Keep the caption and four capped tiles on the same centered measure.
		width = 400
	}
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	if index != 9 && index != 12 {
		root.Style(style.MaxWidth(width))
	}
	if index == 5 {
		tok := theme.TokensOf()
		root.Style(style.Justify(style.Start), style.MinHeight(func() float32 {
			return usageMeterUnknownReservedHeight(tok.Get())
		}))
	}
	locale := c.Locale()
	root.Children(func() {
		switch {
		case index >= 13:
			renderReadingComparison(index, d, locale)
		case index >= 7:
			renderCapacityReading(index, d, root.Size(), availW)
		case index == 6:
			meter.ContextUsage(func() meter.ContextSnapshot {
				return usageContext(d, locale)
			}, d.Expanded).Style(style.FontFeatures("tnum"))
		default:
			var curSpec usageDemoSpec
			optionsVer := memoVersion(func() bool {
				curSpec = usageOptions(index, d, locale)
				return true
			})
			options := func() usageDemoSpec { optionsVer.Get(); return curSpec }
			optionsVer.Peek()
			spec := curSpec
			opts := meter.UsageMeterOptions{
				Label:   prop.Str(spec.Label),
				Unit:    prop.Str(spec.Unit),
				Unknown: func() bool { return options().Unknown },
				Compact: spec.Compact,
			}
			if len(spec.Segments) > 0 {
				opts.Segments = func() []meter.UsageSegment { return options().Segments }
			}
			meter.UsageMeter(func() float64 { return options().Used }, spec.Limit, opts)
		}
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
		Code: compiledExample(usageMeterCodes[index]),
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
	sourceFile := "usage_meter.go"
	if index >= 16 {
		sourceFile = "reading_comparison.go"
		page = 839
	} else if index >= 13 {
		sourceFile = "reading_comparison.go"
		page = 835 + index - 13
	} else if index >= 10 {
		page = 771 + index - 10
	} else if index >= 7 {
		page = 480 + index - 7
	}
	return CatalogEntry{Index: page, ID: usageMeterIDs[index], Name: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), ShortName: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), Purpose: usageCopy("zh-Hans", usageMeterNames[index]+"Description"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Topic: "usage-meter", Guide: guide, sourceFile: sourceFile, Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.usageMeterDetail(index) }}
}
