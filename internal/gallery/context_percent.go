package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

const contextPercentID = "context-percent-standard"

func percentCopy(locale, key string) string { return galleryText(locale, "contextPercent"+key) }

type contextPercentCodeKey struct {
	Locale  string
	Used    float64
	Unknown bool
}
type contextPercentDemo struct {
	Used                 float64
	Unknown, initialized bool
	locale               string
	capacity             *mila.ContextCapacityState
	code                 exampleCodeCache[contextPercentCodeKey]
}
type contextPercentFamily struct{ Form, Preview, Module contextPercentDemo }

func (d *contextPercentDemo) init() {
	if !d.initialized {
		d.Used, d.initialized = 67, true
	}
}

func (d *contextPercentDemo) snapshot(locale, window string) mila.ContextSnapshot {
	d.init()
	if d.capacity != nil && d.locale == locale {
		old := d.capacity.Snapshot()
		if old.Ref.Window == window && old.Used.Amount == d.Used && old.Used.Known == !d.Unknown {
			return old
		}
	}
	return mila.ContextSnapshot{
		Ref:   mila.ContextRef{Program: "synthetic", Session: "reading-standard", Window: window, Snapshot: "demo", Source: "local-example"},
		Scope: percentCopy(locale, "Scope"), Basis: percentCopy(locale, "Basis"), At: percentCopy(locale, "At"), SourceLabel: percentCopy(locale, "Source"), Body: percentCopy(locale, "Body"),
		Used: mila.ContextAmount{Known: !d.Unknown, Amount: d.Used, Text: fmt.Sprintf("%.1f", d.Used)}, Window: mila.ContextAmount{Known: true, Amount: 100, Text: "100"},
		Remaining: mila.ContextAmount{Known: !d.Unknown, Amount: max(0, 100-d.Used), Text: fmt.Sprintf("%.1f", max(0, 100-d.Used))},
	}
}

func renderContextPercent(c *ui.Context, d *contextPercentDemo, window string) {
	v := d.snapshot(c.Locale(), window)
	if d.capacity == nil {
		d.capacity = mila.NewContextCapacityState(v)
	} else {
		old := d.capacity.Snapshot()
		if old.Used != v.Used || d.locale != c.Locale() {
			d.capacity.Update(old.Ref, v)
		}
	}
	d.locale = c.Locale()
	ui.Row(c).Wrap().Gap(mila.SpaceSection).AlignItems(ui.Center).Children(func() {
		c.Key("number")
		mila.ContextPercent(c, v).FontSize(mila.FontSection).FontWeight(600)
		c.Key("circle")
		mila.ContextCapacity(c, d.capacity, nil)
	})
}

func contextPercentSource(d *contextPercentDemo, locale string) string {
	d.init()
	return d.code.get(contextPercentCodeKey{locale, d.Used, d.Unknown}, func() string {
		return fmt.Sprintf("snapshot := mila.ContextSnapshot{\n    Used: mila.ContextAmount{Known: %t, Amount: %g},\n    Window: mila.ContextAmount{Known: true, Amount: 100},\n}\nmila.ContextPercent(c, snapshot)\n\n// The same occupancy tone can be used by other native indicators.\ntone := mila.ContextPercentColor(c, snapshot)\n_ = tone", !d.Unknown, d.Used)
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
			ui.Text(c, percentCopy(c.Locale(), "Description")).FontSize(mila.FontBody).TextColor(c.Theme().TextMuted)
		}
		s.documentExample(c, documentExampleOptions{ID: contextPercentID, Label: percentCopy(c.Locale(), "Name"), Code: contextPercentSource(d, c.Locale()), Preview: func() {
			renderContextPercent(c, d, window)
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(mila.SpaceInline).Children(func() {
				for _, item := range []struct {
					name string
					used float64
				}{{"Normal", 67}, {"Elevated", 82}, {"High", 95}, {"Zero", 0}, {"Overflow", 110}} {
					mila.Button(c, percentCopy(c.Locale(), item.name), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Neutral, Size: mila.Small}}).OnClick(func() { d.Used, d.Unknown = item.used, false })
				}
			})
			mila.Checkbox(c, &d.Unknown, mila.CheckboxOptions{Label: percentCopy(c.Locale(), "Unknown")})
			ui.Text(c, percentCopy(c.Locale(), "Bands")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		}})
	}}, {ID: "contract", Title: percentCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, percentCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}

func contextPercentCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 249, ID: contextPercentID, Name: percentCopy("zh-Hans", "Name"), ShortName: percentCopy("zh-Hans", "Name"), Purpose: percentCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "读数标准", Category: "数据展示", Doc: "docs/context-percent.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.contextPercentSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.contextPercentSections() }}
}
