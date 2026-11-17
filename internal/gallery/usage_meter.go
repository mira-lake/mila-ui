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

var usageMeterIDs = []string{"usage-basic", "usage-segmented", "usage-compact", "usage-near-limit", "usage-over-limit", "usage-unknown", "context-usage", "capacity-bar", "reading-rows", "cycle-readings"}
var usageMeterNames = []string{"Basic", "Segmented", "Compact", "Near", "Over", "Unknown", "Context", "Bar", "Rows", "Cycle"}

func usageMeterIndex(id string) int       { return slices.Index(usageMeterIDs, id) }
func usageCopy(locale, key string) string { return galleryText(locale, "usage"+key) }

type usageCodeKey struct {
	Locale                           string
	Added, Known, Estimates, Unknown bool
}
type usageDemo struct {
	Added, Known, Expanded, FilesOpen, Estimates, Unknown, initialized bool
	code                                                               exampleCodeCache[usageCodeKey]
}
type usageFamily struct{ Forms, Previews [10]usageDemo }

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

func usageContext(d *usageDemo, locale string) meter.ContextSnapshot {
	values := []float64{200000, 140000, 110000, 80000, 60000}
	ids := []string{"tools", "instructions", "messages", "skills", "files"}
	names := []string{"Tools", "System", "Messages", "Skills", "Files"}
	if d.Added {
		values[2] += 40000
	}
	if d.Estimates {
		values[2] -= 3500
	}
	categories := make([]meter.ContextCategory, 0, len(values))
	for i, value := range values {
		quality := ""
		if d.Estimates {
			quality = "≈"
		}
		categories = append(categories, meter.ContextCategory{ID: ids[i], Name: windowCopy(locale, names[i]), Value: meter.ContextAmount{Known: true, Amount: value, Text: usageSampleNumber(value), Quality: quality}, Color: meter.UsageColor(contextDemoColorSlot(ids[i]))})
	}
	used := 590000.0
	if d.Added {
		used += 40000
	}
	return meter.ContextSnapshot{Used: meter.ContextAmount{Known: !d.Unknown, Amount: used, Text: usageSampleNumber(used)}, Window: meter.ContextAmount{Known: true, Amount: 786400, Text: "786.4k"}, Remaining: meter.ContextAmount{Known: !d.Unknown, Amount: 786400 - used - 33000, Text: usageSampleNumber(786400 - used - 33000)}, Categories: categories, CategoriesComparable: true}
}

func usageContextOptions(d *usageDemo) meter.ContextUsageOptions {
	buffer := meter.ContextAmount{Known: true, Amount: 33000, Text: "33.0k"}
	return meter.ContextUsageOptions{Expanded: &d.Expanded, Buffer: &buffer, FilesExpanded: &d.FilesOpen, Files: []meter.ContextUsageFile{
		{ID: "agents", Name: "AGENTS.md", Value: meter.ContextAmount{Known: true, Amount: 26000, Text: "26.0k"}},
		{ID: "memory", Name: "project-memory.md", Value: meter.ContextAmount{Known: true, Amount: 34000, Text: "34.0k"}},
	}}
}

func usageSampleNumber(v float64) string {
	if v >= 1000 {
		return fmt.Sprintf("%.1fk", v/1000)
	}
	return fmt.Sprintf("%.0f", v)
}

func renderUsageMeter(c *ui.Context, index int, d *usageDemo) {
	d.init()
	width := float32(460)
	if index == 2 {
		width = 300
	}
	if index == 6 {
		width = 360
	}
	root := ui.Column(c).FillWidth().MinWidth(0).AlignSelf(ui.Start)
	if index != 9 {
		root.MaxWidth(width)
	}
	root.Children(func() {
		if index >= 7 {
			renderCapacityReading(c, index, d)
		} else if index == 6 {
			meter.ContextUsagePanel(c, usageContext(d, c.Locale()), usageContextOptions(d))
		} else {
			meter.UsageMeter(c, usageOptions(index, d, c.Locale()))
		}
	})
}

func usageMeterSource(index int, d *usageDemo, locale string) string {
	return d.code.get(usageCodeKey{Locale: locale, Added: d.Added, Known: d.Known, Estimates: d.Estimates, Unknown: d.Unknown}, func() string {
		if index >= 7 {
			return capacityReadingSource(index, d, locale)
		}
		if index == 6 {
			v := usageContext(d, locale)
			o := usageContextOptions(d)
			var b strings.Builder
			b.WriteString("// Keep model.Expanded=true and model.FilesOpen=false on the original object/window.\n")
			fmt.Fprintf(&b, "buffer := meter.ContextAmount{Known: true, Amount: 33000, Text: \"33.0k\"}\nsnapshot := meter.ContextSnapshot{\n    Used: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},\n    Window: meter.ContextAmount{Known: true, Amount: 786400, Text: \"786.4k\"},\n    Remaining: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},\n    CategoriesComparable: true,\n    Detail: %q,\n    Categories: []meter.ContextCategory{\n", v.Used.Known, v.Used.Amount, v.Used.Text, v.Remaining.Known, v.Remaining.Amount, v.Remaining.Text, v.Detail)
			for _, cat := range v.Categories {
				fmt.Fprintf(&b, "        {ID: %q, Name: %q, Color: meter.UsageColor(%d), Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q, Quality: %q}},\n", cat.ID, cat.Name, contextDemoColorSlot(cat.ID), cat.Value.Amount, cat.Value.Text, cat.Value.Quality)
			}
			b.WriteString("    },\n}\nmeter.ContextUsagePanel(c, snapshot, meter.ContextUsageOptions{\n    Expanded: &model.Expanded, Buffer: &buffer, FilesExpanded: &model.FilesOpen,\n    Files: []meter.ContextUsageFile{\n")
			for _, file := range o.Files {
				fmt.Fprintf(&b, "        {ID: %q, Name: %q, Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q}},\n", file.ID, file.Name, file.Value.Amount, file.Value.Text)
			}
			b.WriteString("    },\n})")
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
	return []documentSection{
		{ID: "usage", Title: usageCopy(s.locale, exampleKey), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly && index < 7 {
				ui.Text(c, usageCopy(c.Locale(), usageMeterNames[index]+"Description")).FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: usageMeterIDs[index], Label: usageCopy(c.Locale(), usageMeterNames[index]+"Name"), Code: usageMeterSource(index, d, c.Locale()), Preview: func() { renderUsageMeter(c, index, d) }, Settings: func() {
				if index >= 7 {
					button.ToggleButton(c, &d.Added, usageCopy(c.Locale(), "Consume"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}})
					checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: usageCopy(c.Locale(), "ReadingUnknown")})
				} else if index == 5 {
					checkbox.Checkbox(c, &d.Known, checkbox.CheckboxOptions{Label: usageCopy(c.Locale(), "Known")})
				} else {
					addKey := "Add"
					if index == 6 {
						addKey = "AddMessages"
					}
					button.ToggleButton(c, &d.Added, usageCopy(c.Locale(), addKey), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).AlignSelf(ui.Start)
					if index == 6 {
						checkbox.Checkbox(c, &d.Estimates, checkbox.CheckboxOptions{Label: usageCopy(c.Locale(), "Estimates")})
						checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: usageCopy(c.Locale(), "UnknownContext")})
					}
				}
			}})
		}},
		{ID: "contract", Title: usageCopy(s.locale, contractTitleKey), Body: func(c *ui.Context, width float32) {
			ui.Text(c, usageCopy(c.Locale(), contractKey)).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}
func usageMeterCatalogEntry(index int) CatalogEntry {
	group, module := "基础控件", "用量条"
	if index == 6 {
		group, module = "AI 组件", "上下文与用量"
	}
	page := 238 + index
	if index >= 7 {
		page = 480 + index - 7
	}
	return CatalogEntry{Index: page, ID: usageMeterIDs[index], Name: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), ShortName: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), Purpose: usageCopy("zh-Hans", usageMeterNames[index]+"Description"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Doc: "docs/components/usage-meter.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.usageMeterSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.usageMeterSections(index) }}
}
