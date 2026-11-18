package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const contextPercentID = "context-percent-standard"

func percentCopy(locale, key string) string { return galleryText(locale, "contextPercent"+key) }

type contextPercentCodeKey struct {
	Locale              string
	Used                float64
	Unknown, Categories bool
}
type contextPercentDemo struct {
	Used                             float64
	Unknown, Categories, initialized bool
	locale                           string
	capacity                         *meter.ContextCapacityState
	code                             exampleCodeCache[contextPercentCodeKey]
}
type contextPercentFamily struct{ Form, Preview, Module contextPercentDemo }

func (d *contextPercentDemo) init() {
	if !d.initialized {
		d.Used, d.initialized = 67, true
	}
}

func (d *contextPercentDemo) snapshot(locale, window string) meter.ContextSnapshot {
	d.init()
	if d.capacity != nil && d.locale == locale {
		old := d.capacity.Snapshot()
		if old.Ref.Window == window && old.Used.Amount == d.Used && old.Used.Known == !d.Unknown && (len(old.Categories) > 0) == (d.Categories && !d.Unknown) {
			return old
		}
	}
	v := meter.ContextSnapshot{
		Ref:   meter.ContextRef{Program: "synthetic", Session: "reading-standard", Window: window, Snapshot: "demo", Source: "local-example"},
		Scope: percentCopy(locale, "Scope"), Basis: percentCopy(locale, "Basis"), At: percentCopy(locale, "At"), SourceLabel: percentCopy(locale, "Source"), Body: percentCopy(locale, "Body"),
		Used: meter.ContextAmount{Known: !d.Unknown, Amount: d.Used, Text: fmt.Sprintf("%.1f", d.Used)}, Window: meter.ContextAmount{Known: true, Amount: 100, Text: "100"},
		Remaining: meter.ContextAmount{Known: !d.Unknown, Amount: max(0, 100-d.Used), Text: fmt.Sprintf("%.1f", max(0, 100-d.Used))},
	}
	if d.Categories && !d.Unknown {
		v.CategoriesComparable = true
		v.Categories = []meter.ContextCategory{
			{ID: "messages", Name: percentCopy(locale, "Messages"), Value: meter.ContextAmount{Known: true, Amount: d.Used * .6, Text: fmt.Sprintf("%.1f", d.Used*.6)}},
			{ID: "tools", Name: percentCopy(locale, "Tools"), Value: meter.ContextAmount{Known: true, Amount: d.Used * .4, Text: fmt.Sprintf("%.1f", d.Used*.4)}},
		}
	}
	return v
}

func renderContextPercent(c *ui.Context, d *contextPercentDemo, window string) {
	v := d.snapshot(c.Locale(), window)
	if d.capacity == nil {
		d.capacity = meter.NewContextCapacityState(v)
	} else {
		old := d.capacity.Snapshot()
		if old.Used != v.Used || d.locale != c.Locale() || len(old.Categories) != len(v.Categories) {
			d.capacity.Update(old.Ref, v)
		}
	}
	d.locale = c.Locale()
	ui.Row(c).Wrap().Gap(theme.SpaceSection).AlignItems(ui.Center).Children(func() {
		c.Key("number")
		meter.ContextPercent(c, v).FontSize(theme.FontSection).FontWeight(600)
		c.Key("circle")
		meter.ContextCapacity(c, d.capacity, nil)
	})
}

func contextPercentSource(d *contextPercentDemo, locale string) string {
	d.init()
	return d.code.get(contextPercentCodeKey{locale, d.Used, d.Unknown, d.Categories}, func() string {
		v := d.snapshot(locale, "percent-form")
		code := fmt.Sprintf(`snapshot := meter.ContextSnapshot{
    Scope: %q,
    Basis: %q,
    At: %q,
    SourceLabel: %q,
    Body: %q,
    Used: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
    Window: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
    Remaining: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
}
`, v.Scope, v.Basis, v.At, v.SourceLabel, v.Body,
			v.Used.Known, v.Used.Amount, v.Used.Text,
			v.Window.Known, v.Window.Amount, v.Window.Text,
			v.Remaining.Known, v.Remaining.Amount, v.Remaining.Text)
		if len(v.Categories) > 0 {
			code += "snapshot.CategoriesComparable = true\nsnapshot.Categories = []meter.ContextCategory{\n"
			for _, cat := range v.Categories {
				code += fmt.Sprintf("    {ID: %q, Name: %q, Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q}},\n", cat.ID, cat.Name, cat.Value.Amount, cat.Value.Text)
			}
			code += "}\n"
		}
		return code + "\n// Retain capacity on the original host object, outside View.\ncapacity := meter.NewContextCapacityState(snapshot)\n\n// In View, use the original snapshot and capacity state.\nmeter.ContextPercent(c, snapshot)\nmeter.ContextCapacity(c, capacity, nil)\n\n// The same occupancy tone can be used by other native indicators.\ntone := meter.ContextPercentColor(c, snapshot)\n_ = tone\n"
	})
}

func (s *State) contextPercentSections() []documentSection {
	d := &s.ContextPercents.Form
	window := "percent-form"
	if s.Browser.ModuleStageOnly {
		d, window = &s.ContextPercents.Module, "percent-module"
	}
	return []documentSection{{ID: "usage", Title: percentCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, percentCopy(c.Locale(), "Description")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
		}
		s.documentExample(c, documentExampleOptions{ID: contextPercentID, Label: percentCopy(c.Locale(), "Name"), Code: contextPercentSource(d, c.Locale()), Preview: func() {
			renderContextPercent(c, d, window)
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(theme.SpaceInline).Children(func() {
				for _, item := range []struct {
					name string
					used float64
				}{{"Normal", 67}, {"Elevated", 82}, {"High", 95}, {"Zero", 0}, {"Overflow", 110}} {
					button.Button(c, percentCopy(c.Locale(), item.name), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).OnClick(func() { d.Used, d.Unknown = item.used, false })
				}
			})
			checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: percentCopy(c.Locale(), "Unknown")})
			checkbox.Checkbox(c, &d.Categories, checkbox.CheckboxOptions{Label: percentCopy(c.Locale(), "Categories")})
			ui.Text(c, percentCopy(c.Locale(), "Bands")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		}})
	}}, {ID: "contract", Title: percentCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, percentCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}

func contextPercentCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 230, ID: contextPercentID, Name: percentCopy("zh-Hans", "Name"), ShortName: percentCopy("zh-Hans", "Name"), Purpose: percentCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "读数标准", Category: "数据展示", Doc: "docs/components/context-percent.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.contextPercentSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.contextPercentSections() }}
}
