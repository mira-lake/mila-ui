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
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var gaugeIDs = [...]string{"gauge-basic", "gauge-threshold", "gauge-range", "gauge-compact", "gauge-unavailable"}

func gaugeIndex(id string) int              { return slices.Index(gaugeIDs[:], id) }
func gaugeCopy(language, key string) string { return galleryText(language, "gauge"+key) }

type gaugeCodeKey struct {
	Language         string
	Value            float64
	Unknown, Reduced bool
}
type gaugeDemo struct {
	Value            *ui.Signal[float64]
	Unknown, Reduced *ui.Signal[bool]
	Replay           *ui.Signal[int]
	code             exampleCodeCache
}
type gaugeFamily struct{ Forms, Modules, Previews [len(gaugeIDs)]gaugeDemo }

func (d *gaugeDemo) ensure(index int) {
	if d.Value != nil {
		return
	}
	value := 67.0
	switch index {
	case 1:
		value = 72
	case 2:
		value = 36
	case 4:
		value = 0
	}
	d.Value = ui.NewSignal(value)
	d.Unknown = ui.NewSignal(index == 4)
	d.Reduced = ui.NewSignal(false)
	d.Replay = ui.NewSignal(0)
}
func gaugeOptions(index int, d *gaugeDemo, language string) gauge.Options {
	d.ensure(index)
	o := gauge.Options{Label: gaugeCopy(language, "Label"), Value: d.Value.Get(), Unknown: d.Unknown.Get(), ReduceMotion: d.Reduced.Get()}
	switch index {
	case 1:
		o.Label = gaugeCopy(language, "Disk")
		o.Thresholds = gaugeThresholds(language, 0, 70, 90)
	case 2:
		o.Label = gaugeCopy(language, "Temperature")
		o.Min = -20
		o.Max = 120
		o.Unit = "°C"
		o.Detail = gaugeCopy(language, "RangeDetail")
	case 3:
		o.Compact = true
		o.Thresholds = gaugeThresholds(language, 0, 70, 90)
	}
	return o
}
func gaugeThresholds(language string, low, warn, critical float64) []gauge.GaugeThreshold {
	return []gauge.GaugeThreshold{{From: low, Tone: gauge.GaugeSuccess, Label: gaugeCopy(language, "Healthy")}, {From: warn, Tone: gauge.GaugeWarning, Label: gaugeCopy(language, "Warning")}, {From: critical, Tone: gauge.GaugeDanger, Label: gaugeCopy(language, "Critical")}}
}
func renderGauge(index int, d *gaugeDemo) {
	c := ui.Current()
	d.ensure(index)
	locale := c.Locale()
	ui.DynamicOn(d.Replay.Get, func(_ int) {
		o := readers.UntrackValue(func() gauge.Options { return gaugeOptions(index, d, locale) })
		// The static flag forces reduced motion for the entire mount.
		o.ReduceMotion = false
		o.ValueFunc, o.UnknownFunc, o.ReduceMotionFunc = d.Value.Get, d.Unknown.Get, d.Reduced.Get
		gauge.Gauge(o)
	})
}
func (d *gaugeDemo) source(index int, language string) string {
	d.ensure(index)
	cacheKey := gaugeCodeKey{language, d.Value.Get(), d.Unknown.Get(), d.Reduced.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		o := gaugeOptions(index, d, language)
		var b strings.Builder
		fmt.Fprintf(&b, "gauge.Gauge(gauge.Options{\n    Label: %q, Value: %g,\n", o.Label, o.Value)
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
			b.WriteString("    Compact: true,\n")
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
				fmt.Fprintf(&b, "        {From: %g, Tone: %s, Label: %q},\n", t.From, map[gauge.Tone]string{gauge.GaugeSuccess: "gauge.GaugeSuccess", gauge.GaugeWarning: "gauge.GaugeWarning", gauge.GaugeDanger: "gauge.GaugeDanger"}[t.Tone], t.Label)
			}
			b.WriteString("    },\n")
		}
		b.WriteString("})")
		return b.String()
	})
}
func (s *State) gaugeSections(index int) documentDetail {
	d := &s.Gauges.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Gauges.Modules[index]
	}
	d.ensure(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: gaugeCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) {
				renderGauge(index, d)
			},
			Settings: func() {
				c := ui.Current()
				minVal, maxVal := 0.0, 100.0
				presets := []float64{0, 67, 85, 100}
				unit := "%"
				if index == 2 {
					minVal, maxVal = -20, 120
					presets = []float64{-20, 36, 99, 120}
					unit = "°C"
				}
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(420), style.Gap(theme.SpaceControl)).Children(func() {
					slider.Slider(d.Value, minVal, maxVal, slider.Options{Label: gaugeCopy(c.Locale(), "DemoValue"), Step: 1})
					ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
						for _, v := range presets {
							button.Button(fmt.Sprintf("%.0f%s", v, unit), button.Options{}).OnClick(func() { d.Value.Set(v) })
						}
						button.Button(gaugeCopy(c.Locale(), "Replay"), button.Options{}).OnClick(func() { d.Replay.Set(d.Replay.Peek() + 1) })
					})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: gaugeCopy(c.Locale(), "Reduced")})
					if index == 4 {
						checkbox.Checkbox(d.Unknown, checkbox.Options{Label: gaugeCopy(c.Locale(), "Unknown")})
					}
				})
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}
func gaugeCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 372 + index, ID: gaugeIDs[index], Name: gaugeCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: gaugeCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: gaugeCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "环形仪表", Category: "数据展示", Topic: "gauge", Guide: "gauge", sourceFile: "gauge.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.gaugeSections(index), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.gaugeSections(index) }}
}
