package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

var usageMeterIDs = []string{"usage-basic", "usage-segmented", "usage-compact", "usage-near-limit", "usage-over-limit", "usage-unknown", "context-usage"}
var usageMeterNames = []string{"Basic", "Segmented", "Compact", "Near", "Over", "Unknown", "Context"}

func usageMeterIndex(id string) int       { return slices.Index(usageMeterIDs, id) }
func usageCopy(locale, key string) string { return galleryText(locale, "usage"+key) }

type usageCodeKey struct {
	Locale       string
	Added, Known bool
}
type usageDemo struct {
	Added, Known, Expanded, initialized bool
	code                                exampleCodeCache[usageCodeKey]
}
type usageFamily struct{ Forms, Previews [7]usageDemo }

func (d *usageDemo) init() {
	if !d.initialized {
		d.Expanded = true
		d.initialized = true
	}
}

func usageOptions(index int, d *usageDemo, locale string) mila.UsageMeterOptions {
	o := mila.UsageMeterOptions{Label: usageCopy(locale, "Storage"), Unit: "GB", Used: 12.4, Limit: 20}
	if index == 1 || index == 2 || index == 4 {
		o.Segments = []mila.UsageSegment{{ID: "docs", Label: usageCopy(locale, "Documents"), Value: 4.2}, {ID: "photos", Label: usageCopy(locale, "Photos"), Value: 6.1}, {ID: "backup", Label: usageCopy(locale, "Backups"), Value: 2.1}}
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

func usageContext(d *usageDemo, locale string) mila.ContextSnapshot {
	categories := []mila.ContextCategory{}
	values := []float64{15200, 9800, 244800, 9500, 2500, 102, 59}
	ids := []string{"tools", "instructions", "messages", "skills", "files", "environment", "other"}
	names := []string{"Tools", "Instructions", "Messages", "Skills", "Files", "Environment", "Other"}
	if d.Added {
		values[2] += 40000
	}
	for i, value := range values {
		categories = append(categories, mila.ContextCategory{ID: ids[i], Name: usageCopy(locale, names[i]), Value: mila.ContextAmount{Known: true, Amount: value, Text: usageSampleNumber(value), Quality: "≈"}})
	}
	used := 318400.0
	if d.Added {
		used += 40000
	}
	return mila.ContextSnapshot{Used: mila.ContextAmount{Known: true, Amount: used, Text: usageSampleNumber(used)}, Window: mila.ContextAmount{Known: true, Amount: 500000, Text: "475k"}, Categories: categories, CategoriesComparable: true, Detail: usageCopy(locale, "ContextScope")}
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
	ui.Column(c).FillWidth().MaxWidth(width).MinWidth(0).AlignSelf(ui.Start).Children(func() {
		if index == 6 {
			mila.ContextUsage(c, usageContext(d, c.Locale()), &d.Expanded)
		} else {
			mila.UsageMeter(c, usageOptions(index, d, c.Locale()))
		}
	})
}

func usageMeterSource(index int, d *usageDemo, locale string) string {
	return d.code.get(usageCodeKey{locale, d.Added, d.Known}, func() string {
		if index == 6 {
			v := usageContext(d, locale)
			var b strings.Builder
			b.WriteString("// Keep expanded with the original object/window, initially true.\n")
			fmt.Fprintf(&b, "snapshot := mila.ContextSnapshot{\n    Used: mila.ContextAmount{Known: true, Amount: %g, Text: %q},\n    Window: mila.ContextAmount{Known: true, Amount: 500000, Text: \"475k\"},\n    CategoriesComparable: true,\n    Detail: %q,\n    Categories: []mila.ContextCategory{\n", v.Used.Amount, v.Used.Text, v.Detail)
			for _, cat := range v.Categories {
				fmt.Fprintf(&b, "        {ID: %q, Name: %q, Value: mila.ContextAmount{Known: true, Amount: %g, Text: %q, Quality: \"≈\"}},\n", cat.ID, cat.Name, cat.Value.Amount, cat.Value.Text)
			}
			b.WriteString("    },\n}\nmila.ContextUsage(c, snapshot, &model.Expanded)")
			return b.String()
		}
		o := usageOptions(index, d, locale)
		var b strings.Builder
		fmt.Fprintf(&b, "mila.UsageMeter(c, mila.UsageMeterOptions{\n    Label: %q, Unit: %q, Used: %g, Limit: %g,\n", o.Label, o.Unit, o.Used, o.Limit)
		if o.Compact {
			b.WriteString("    Compact: true,\n")
		}
		if o.Unknown {
			b.WriteString("    Unknown: true,\n")
		}
		if len(o.Segments) > 0 {
			b.WriteString("    Segments: []mila.UsageSegment{\n")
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
	return []documentSection{
		{ID: "usage", Title: usageCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, usageCopy(c.Locale(), usageMeterNames[index]+"Description")).FontSize(mila.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: usageMeterIDs[index], Label: usageCopy(c.Locale(), usageMeterNames[index]+"Name"), Code: usageMeterSource(index, d, c.Locale()), Preview: func() { renderUsageMeter(c, index, d) }, Settings: func() {
				if index == 5 {
					mila.Checkbox(c, &d.Known, mila.CheckboxOptions{Label: usageCopy(c.Locale(), "Known")})
				} else {
					mila.ToggleButton(c, &d.Added, usageCopy(c.Locale(), "Add"), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Neutral, Size: mila.Small}}).AlignSelf(ui.Start)
				}
			}})
		}},
		{ID: "contract", Title: usageCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, usageCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}
func usageMeterCatalogEntry(index int) CatalogEntry {
	group, module := "基础控件", "用量条"
	if index == 6 {
		group, module = "场景组合", "上下文与用量"
	}
	return CatalogEntry{Index: 216 + index, ID: usageMeterIDs[index], Name: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), ShortName: usageCopy("zh-Hans", usageMeterNames[index]+"Name"), Purpose: usageCopy("zh-Hans", usageMeterNames[index]+"Description"), NavigationGroup: group, NavigationModule: module, Category: "反馈与状态", Doc: "docs/usage-meter.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.usageMeterSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.usageMeterSections(index) }}
}
