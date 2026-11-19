package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var gaugeIDs = []string{"gauge-basic", "gauge-threshold", "gauge-range", "gauge-compact", "gauge-unavailable", "context-gauge"}

func gaugeIndex(id string) int              { return slices.Index(gaugeIDs, id) }
func gaugeCopy(language, key string) string { return galleryText(language, "gauge"+key) }

type gaugeCodeKey struct {
	Language         string
	Value            float64
	Unknown, Reduced bool
}
type gaugeDemo struct {
	initialized      bool
	Value            float64
	Unknown, Reduced bool
	Replay           int
	code             exampleCodeCache[gaugeCodeKey]
}
type gaugeFamily struct{ Forms, Previews [6]gaugeDemo }

func (d *gaugeDemo) ensure(index int) {
	if !d.initialized {
		d.initialized = true
		d.Value = 67
		if index == 1 {
			d.Value = 72
		}
		if index == 2 {
			d.Value = 40
		}
		if index == 4 {
			d.Value = 0
		}
		d.Unknown = index == 4
	}
}
func gaugeOptions(index int, d *gaugeDemo, language string) gauge.GaugeOptions {
	d.ensure(index)
	o := gauge.GaugeOptions{Label: gaugeCopy(language, "Label"), Value: d.Value, Unknown: d.Unknown, ReduceMotion: d.Reduced}
	switch index {
	case 1:
		o.Label = gaugeCopy(language, "Disk")
		o.Thresholds = gaugeThresholds(language, 0, 70, 90)
	case 2:
		o.Label = gaugeCopy(language, "Temperature")
		o.Min = -20
		o.Max = 120
		o.Value = -20 + d.Value*1.4
		o.Unit = "°C"
		o.Detail = gaugeCopy(language, "RangeDetail")
	case 3:
		o.Compact = true
		o.Decimals = 1
	case 5:
		o.Label = gaugeCopy(language, "Context")
		o.Compact = true
		o.Decimals = 1
		o.Value = d.Value * 2000
		o.Max = 200000
		o.Thresholds = gaugeThresholds(language, 0, 140000, 180000)
	}
	return o
}
func gaugeThresholds(language string, low, warn, critical float64) []gauge.GaugeThreshold {
	return []gauge.GaugeThreshold{{From: low, Tone: gauge.GaugeSuccess, Label: gaugeCopy(language, "Healthy")}, {From: warn, Tone: gauge.GaugeWarning, Label: gaugeCopy(language, "Warning")}, {From: critical, Tone: gauge.GaugeDanger, Label: gaugeCopy(language, "Critical")}}
}
func renderGauge(c *ui.Context, index int, d *gaugeDemo) {
	o := gaugeOptions(index, d, c.Locale())
	if index == 5 {
		ui.Column(c).Gap(theme.SpaceControl).MinWidth(0).Children(func() {
			ui.Text(c, gaugeCopy(c.Locale(), "Context")).FontSize(theme.FontBody).FontWeight(500)
			c.Key(d.Replay)
			gauge.Gauge(c, o).AlignSelf(ui.Start)
			ui.Text(c, fmt.Sprintf("%s / 200,000 tokens", i18n.FormatNumber("en", o.Value, i18n.NumberOptions{Integer: true}))).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		})
	} else {
		c.Key(d.Replay)
		gauge.Gauge(c, o)
	}
}
func (d *gaugeDemo) source(index int, language string) string {
	d.ensure(index)
	return d.code.get(gaugeCodeKey{language, d.Value, d.Unknown, d.Reduced}, func() string {
		o := gaugeOptions(index, d, language)
		var b strings.Builder
		fmt.Fprintf(&b, "gauge.Gauge(c, gauge.GaugeOptions{\n    Label: %q, Value: %g,\n", o.Label, o.Value)
		if o.Min != 0 || o.Max != 0 {
			fmt.Fprintf(&b, "    Min: %g, Max: %g,\n", o.Min, o.Max)
		}
		if o.Unit != "" {
			fmt.Fprintf(&b, "    Unit: %q,\n", o.Unit)
		}
		if o.Detail != "" {
			fmt.Fprintf(&b, "    Detail: %q,\n", o.Detail)
		}
		if o.Compact {
			b.WriteString("    Compact: true, Decimals: 1,\n")
		}
		if o.Unknown {
			b.WriteString("    Unknown: true,\n")
		}
		if o.ReduceMotion {
			b.WriteString("    ReduceMotion: true,\n")
		}
		if len(o.Thresholds) > 0 {
			b.WriteString("    Thresholds: []gauge.GaugeThreshold{\n")
			for _, t := range o.Thresholds {
				fmt.Fprintf(&b, "        {From: %g, Tone: %s, Label: %q},\n", t.From, map[gauge.GaugeTone]string{gauge.GaugeSuccess: "gauge.GaugeSuccess", gauge.GaugeWarning: "gauge.GaugeWarning", gauge.GaugeDanger: "gauge.GaugeDanger"}[t.Tone], t.Label)
			}
			b.WriteString("    },\n")
		}
		b.WriteString("})")
		if index == 5 {
			inner := strings.ReplaceAll(b.String(), "\n", "\n    ")
			b.Reset()
			fmt.Fprintf(&b, "ui.Column(c).Gap(theme.SpaceControl).Children(func() {\n    ui.Text(c, %q).FontSize(theme.FontBody).FontWeight(500)\n    %s.AlignSelf(ui.Start)\n    ui.Text(c, %q).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n})", o.Label, inner, fmt.Sprintf("%s / 200,000 tokens", i18n.FormatNumber("en", o.Value, i18n.NumberOptions{Integer: true})))
		}
		return b.String()
	})
}
func (s *State) gaugeSections(index int) []documentSection {
	d := &s.Gauges.Forms[index]
	d.ensure(index)
	return []documentSection{{ID: "usage", Title: gaugeCopy(s.locale, fmt.Sprintf("Title%d", index)), Body: func(c *ui.Context, width float32) {
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, gaugeCopy(c.Locale(), fmt.Sprintf("Purpose%d", index))).FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		s.documentExample(c, documentExampleOptions{ID: gaugeIDs[index], Label: gaugeCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: d.source(index, c.Locale()), Preview: func() { renderGauge(c, index, d) }, Settings: func() {
			ui.Column(c).FillWidth().MaxWidth(420).Gap(theme.SpaceControl).Children(func() {
				slider.Slider(c, &d.Value, 0, 100, slider.SliderOptions{Label: gaugeCopy(c.Locale(), "DemoValue"), Step: 1})
				ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
					for _, v := range []float64{0, 67, 85, 100} {
						c.Key(int(v))
						button.Button(c, fmt.Sprintf("%.0f%%", v), button.ButtonOptions{}).OnClick(func() { d.Value = v })
					}
					button.Button(c, gaugeCopy(c.Locale(), "Replay"), button.ButtonOptions{}).OnClick(func() { d.Replay++ })
				})
				checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: gaugeCopy(c.Locale(), "Reduced")})
				if index == 4 {
					checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: gaugeCopy(c.Locale(), "Unknown")})
				}
			})
		}})
	}}, {ID: "contract", Title: gaugeCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, gaugeCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}
func gaugeCatalogEntry(index int) CatalogEntry {
	group, module := "专业组件", "环形仪表"
	if index == 5 {
		group, module = "AI 组件", "上下文与用量"
	}
	return CatalogEntry{Index: 372 + index, ID: gaugeIDs[index], Name: gaugeCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: gaugeCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: gaugeCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: group, NavigationModule: module, Category: "数据展示", Doc: "docs/components/gauge.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.gaugeSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.gaugeSections(index) }}
}
