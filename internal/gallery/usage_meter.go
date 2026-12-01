package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	Locale                string
	Added, Known, Unknown bool
	Step                  int
}
type usageDemo struct {
	Added, Known, Expanded, Unknown, initialized bool
	Step                                         int
	labelMeasureKey                              readingLabelMeasureKey
	labelMeasureW                                float32
	code                                         exampleCodeCache[usageCodeKey]
}
type usageFamily struct{ Forms, Previews [13]usageDemo }

func (d *usageDemo) init() {
	if !d.initialized {
		d.Expanded = true
		d.initialized = true
	}
}

func usageOptions(index int, d *usageDemo, locale string) meter.UsageMeterOptions {
	o := meter.UsageMeterOptions{Label: usageCopy(locale, "Storage"), Unit: "GB", Used: 12.4, Limit: 20}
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
		o.Unknown = !d.Known
	}
	if d.Added {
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

// Each snapshot supplies both its displayed total and its category estimates.
func usageContext(d *usageDemo, locale string) meter.ContextSnapshot {
	values := []float64{16000, 8000, 240000, 10000, 4000, 160, 80}
	used := 320000.0
	at := "2025-01-01 09:00 UTC"
	snapshotID := "context-breakdown-1"
	if d.Added {
		values = []float64{16000, 8000, 390000, 5000, 6000, 160, 80}
		used = 460000
		at = "2025-01-01 09:15 UTC"
		snapshotID = "context-breakdown-2"
	}
	amount := func(value float64) meter.ContextAmount {
		return meter.ContextAmount{Known: true, Amount: value, Text: usageSampleNumber(value)}
	}
	v := meter.ContextSnapshot{
		Ref:   meter.ContextRef{Program: "editor", Session: "workspace", Snapshot: snapshotID, Request: snapshotID},
		Scope: "Editor", Basis: usageCopy(locale, "Observed"), At: at,
		SourceLabel: usageCopy(locale, "NativeSource"),
		Used:        amount(used), Window: amount(500000), Remaining: amount(500000 - used),
		CategoriesComparable: true, CategoriesEstimated: true,
	}
	ids := []string{"tools", "instructions", "messages", "skills", "files", "environment", "other"}
	names := []string{"ContextTools", "ContextInstructions", "ContextMessages", "ContextSkills", "ContextFiles", "ContextEnvironment", "ContextOther"}
	for i, value := range values {
		quantity := amount(value)
		quantity.Quality = "≈"
		v.Categories = append(v.Categories, meter.ContextCategory{ID: ids[i], Name: usageCopy(locale, names[i]), Value: quantity, Color: meter.UsageColor(i)})
	}
	v.Used.Known, v.Remaining.Known = !d.Unknown, !d.Unknown
	return v
}

func usageContextOptions(d *usageDemo) meter.ContextUsageOptions {
	return meter.ContextUsageOptions{Expanded: &d.Expanded}
}

func usageSampleNumber(v float64) string {
	if v >= 1000 {
		return fmt.Sprintf("%.1fk", v/1000)
	}
	return fmt.Sprintf("%.0f", v)
}

func renderUsageMeter(c *ui.Context, index int, d *usageDemo) {
	renderUsageMeterAtWidth(c, index, d, 0)
}

func renderUsageMeterAtWidth(c *ui.Context, index int, d *usageDemo, availW float32) {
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
	root := ui.Column(c).FillWidth().MinWidth(0)
	if index != 9 && index != 12 {
		root.MaxWidth(width)
	}
	effectiveW := availW
	if effectiveW <= 0 {
		effectiveW = root.LayoutBounds().W
	}
	root.Children(func() {
		if index >= 7 {
			renderCapacityReading(c, index, d, effectiveW)
		} else if index == 6 {
			meter.ContextUsagePanel(c, usageContext(d, c.Locale()), usageContextOptions(d))
		} else {
			meter.UsageMeter(c, usageOptions(index, d, c.Locale()))
		}
	})
}

func usageMeterSource(index int, d *usageDemo, locale string) string {
	return d.code.get(usageCodeKey{Locale: locale, Added: d.Added, Known: d.Known, Unknown: d.Unknown, Step: d.Step}, func() string {
		if index >= 7 {
			return capacityReadingSource(index, d, locale)
		}
		if index == 6 {
			v := usageContext(d, locale)
			var b strings.Builder
			b.WriteString("// Retain model.Expanded=true on the original object/window.\n")
			fmt.Fprintf(&b, "snapshot := meter.ContextSnapshot{\n    Ref: meter.ContextRef{Program: %q, Session: %q, Snapshot: %q, Request: %q},\n    Scope: %q, Basis: %q, At: %q, SourceLabel: %q,\n    Used: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},\n    Window: meter.ContextAmount{Known: true, Amount: %g, Text: %q},\n    Remaining: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},\n    CategoriesComparable: true, CategoriesEstimated: true,\n    Categories: []meter.ContextCategory{\n", v.Ref.Program, v.Ref.Session, v.Ref.Snapshot, v.Ref.Request, v.Scope, v.Basis, v.At, v.SourceLabel, v.Used.Known, v.Used.Amount, v.Used.Text, v.Window.Amount, v.Window.Text, v.Remaining.Known, v.Remaining.Amount, v.Remaining.Text)
			for i, cat := range v.Categories {
				fmt.Fprintf(&b, "        {ID: %q, Name: %q, Color: meter.UsageColor(%d), Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q, Quality: %q}},\n", cat.ID, cat.Name, i, cat.Value.Amount, cat.Value.Text, cat.Value.Quality)
			}
			b.WriteString("    },\n}\nmeter.ContextUsagePanel(c, snapshot, meter.ContextUsageOptions{Expanded: &model.Expanded})")
			return b.String()
		}
		o := usageOptions(index, d, locale)
		var b strings.Builder
		fmt.Fprintf(&b, "meter.UsageMeter(c, meter.UsageMeterOptions{\n    Label: %q, Unit: %q, Used: %g, Limit: %g,\n", o.Label, o.Unit, o.Used, o.Limit)
		if o.Compact {
			b.WriteString("    Compact: true,\n")
		}
		if o.Unknown {
			b.WriteString("    Unknown: true,\n")
		}
		if len(o.Segments) > 0 {
			b.WriteString("    Segments: []meter.UsageSegment{\n")
			for _, seg := range o.Segments {
				fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %g},\n", seg.ID, seg.Label, seg.Value)
			}
			b.WriteString("    },\n")
		}
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) usageMeterSections(index int) []documentSection {
	d := &s.UsageMeters.Forms[index]
	d.init()
	exampleKey, contractKey, contractTitleKey := "Example", "Contract", "ContractTitle"
	if index >= 7 {
		exampleKey, contractKey, contractTitleKey = "ReadingExample", "ReadingContract", "ReadingContractTitle"
	}
	var reuse []documentReuse
	if index == 6 {
		reuse = []documentReuse{{Code: "ExpandableCard-08", DescriptionKey: "usageContextReuseStrip"}}
	}
	return []documentSection{
		{ID: "usage", Title: usageCopy(s.locale, exampleKey), Reuse: reuse, Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly && index < 7 {
				ui.Text(c, usageCopy(c.Locale(), usageMeterNames[index]+"Description")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: usageMeterIDs[index], Label: usageCopy(c.Locale(), usageMeterNames[index]+"Name"), Code: usageMeterSource(index, d, c.Locale()), Preview: func() { renderUsageMeterAtWidth(c, index, d, width) }, Settings: func() {
				if index >= 7 {
					if capacityReadingBaseKind(index) == 7 {
						button.Button(c, usageCopy(c.Locale(), "Consume"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).AlignSelf(ui.Start).OnClick(func() {
							d.Step = (d.Step + 1) % 3
						})
					} else {
						button.ToggleButton(c, &d.Added, usageCopy(c.Locale(), "Consume"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).AlignSelf(ui.Start)
					}
					checkbox.Checkbox(c, &d.Unknown, checkbox.Options{Label: usageCopy(c.Locale(), "ReadingUnknown")})
				} else if index == 5 {
					checkbox.Checkbox(c, &d.Known, checkbox.Options{Label: usageCopy(c.Locale(), "Known")})
				} else {
					addKey := "Add"
					if index == 6 {
						addKey = "SwitchSnapshot"
					}
					button.ToggleButton(c, &d.Added, usageCopy(c.Locale(), addKey), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).AlignSelf(ui.Start)
					if index == 6 {
						checkbox.Checkbox(c, &d.Unknown, checkbox.Options{Label: usageCopy(c.Locale(), "UnknownContext")})
					}
				}
			}})
		}},
		{ID: "contract", Title: usageCopy(s.locale, contractTitleKey), Body: func(c *ui.Context, width float32) {
			ui.Text(c, usageCopy(c.Locale(), contractKey)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}
func usageMeterCatalogEntry(index int) CatalogEntry {
	group, module := "基础控件", "用量条"
	if index == 6 {
		group, module = "AI 组件", "上下文与用量"
	}
	page := 238 + index
	if index >= 10 {
		page = 771 + index - 10
	} else if index >= 7 {
		page = 480 + index - 7
	}
	return CatalogEntry{Index: page, ID: usageMeterIDs[index], Name: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), ShortName: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), Purpose: usageCopy("zh-Hans", usageMeterNames[index]+"Description"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Topic: "usage-meter", sourceFile: "usage_meter.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.usageMeterSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.usageMeterSections(index) }}
}
