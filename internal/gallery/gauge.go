package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var gaugeIDs = [...]string{"gauge-basic", "gauge-threshold", "gauge-range", "gauge-compact", "gauge-unavailable"}

func gaugeIndex(id string) int              { return stringIndex(gaugeIDs[:], id) }
func gaugeCopy(language, key string) string { return galleryText(language, "gauge"+key) }

type gaugeDemo struct {
	Value            *ui.Signal[float64]
	Unknown, Reduced *ui.Signal[bool]
	Replay           *ui.Signal[int]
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

type gaugeSpec struct {
	Label      string
	Detail     string
	Unit       string
	Min, Max   float64
	Compact    bool
	Thresholds []gauge.GaugeThreshold
}

func gaugeSpecFor(index int, language string) gaugeSpec {
	sp := gaugeSpec{Label: gaugeCopy(language, "Label")}
	switch index {
	case 1:
		sp.Label = gaugeCopy(language, "Disk")
		sp.Thresholds = gaugeThresholds(language)
	case 2:
		sp.Label = gaugeCopy(language, "Temperature")
		sp.Min = -20
		sp.Max = 120
		sp.Unit = "°C"
		sp.Detail = gaugeCopy(language, "RangeDetail")
	case 3:
		sp.Compact = true
		sp.Thresholds = gaugeThresholds(language)
	}
	return sp
}
func gaugeThresholds(language string) []gauge.GaugeThreshold {
	return []gauge.GaugeThreshold{
		{From: 0, Tone: gauge.Success, Label: gaugeCopy(language, "Healthy")},
		{From: 70, Tone: gauge.Warning, Label: gaugeCopy(language, "Warning")},
		{From: 90, Tone: gauge.Danger, Label: gaugeCopy(language, "Critical")},
		{From: 100, Tone: gauge.Danger, Label: gaugeCopy(language, "Full")},
	}
}

func renderGauge(index int, d *gaugeDemo) {
	c := ui.Current()
	d.ensure(index)
	sp := gaugeSpecFor(index, "en")
	o := gauge.Options{
		Label:   func() string { return gaugeSpecFor(index, c.Locale()).Label },
		Unit:    prop.Str(sp.Unit),
		Compact: sp.Compact,
		Unknown: d.Unknown.Get,
	}
	if sp.Detail != "" {
		o.Detail = func() string { return gaugeSpecFor(index, c.Locale()).Detail }
	}
	if sp.Min != 0 || sp.Max != 0 {
		o.Min = func() float64 { return sp.Min }
		o.Max = func() float64 { return sp.Max }
	}
	if len(sp.Thresholds) > 0 {
		o.Thresholds = func() []gauge.GaugeThreshold { return gaugeThresholds(c.Locale()) }
	}
	galleryWithReduced(d.Reduced, func() {
		ui.DynamicOn(d.Replay.Get, func(_ int) {
			gauge.Gauge(d.Value.Get, o)
		})
	})
}

func renderCompactGaugeRow(d *gaugeDemo) {
	d.ensure(3)
	tokens := theme.TokensOf()
	storage := liveText(usageCopy, "Storage")
	ui.Row().Style(
		style.Width(style.Fill),
		style.MaxWidth(520),
		style.MinWidth(0),
		style.Wrap(true),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
		style.GapX(theme.SpaceGroup),
		style.GapY(theme.SpaceInline),
		style.Padding(theme.SpaceControl, theme.SpaceGroup),
		paintutil.Panel(tokens),
	).Role(ui.RoleGroup).Label(storage).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceControl), style.Grow(1), style.MinWidth(150), style.MaxWidth(style.Percent(100))).Children(func() {
			ui.Icon(icons.HardDrive()).Style(
				style.Width(theme.IconDefault),
				style.Height(theme.IconDefault),
				style.NoShrink(true),
				paintutil.SecondaryText(tokens),
			).AccessHidden(true)
			ui.Column().Style(style.MinWidth(0), style.Gap(theme.SpaceHairline)).Children(func() {
				ui.Text(storage).Style(paintutil.PrimaryBody(tokens), style.FontWeight(style.Medium), style.SingleLine(true), style.Ellipsis("…"))
				ui.Text(func() string {
					used := min(max(d.Value.Get(), 0), 100) * 5
					return fmt.Sprintf("%.0f / 500 GB", used)
				}).Style(paintutil.SecondaryCaption(tokens), style.FontFeatures("tnum"), style.SingleLine(true))
			})
		})
		renderGauge(3, d)
	})
}

func (s *State) gaugeSections(index int) documentDetail {
	d := &s.Gauges.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Gauges.Modules[index]
	}
	d.ensure(index)
	titleKey := fmt.Sprintf("Title%d", index)
	if index == 4 {
		titleKey = "ReadingAvailability"
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: gaugeCopy(s.locale, titleKey),
			Preview: func(_ float32) {
				if index == 3 {
					renderCompactGaugeRow(d)
					return
				}
				renderGauge(index, d)
			},
			Settings: func() {
				c := ui.Current()
				minVal, maxVal := 0.0, 100.0
				presets := []float64{0, 67, 85, 100}
				unit := "%"
				sliderLabel := "DemoValue"
				if index == 2 {
					minVal, maxVal = -20, 120
					presets = []float64{-20, 36, 99, 120}
					unit = "°C"
					sliderLabel = "TemperatureSlider"
				}
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(420), style.Gap(theme.SpaceControl)).Children(func() {
					slider.Slider(d.Value, minVal, maxVal, slider.Options{Label: func() string { return gaugeCopy(c.Locale(), sliderLabel) }, Step: 1})
					ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
						for _, v := range presets {
							button.Button(fmt.Sprintf("%.0f%s", v, unit), button.Options{}).OnClick(func() { d.Value.Set(v) })
						}
						button.Button(liveText(gaugeCopy, "Replay"), button.Options{}).OnClick(func() { d.Replay.Set(d.Replay.Peek() + 1) })
					})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return gaugeCopy(c.Locale(), "Reduced") }})
					if index == 4 {
						checkbox.Checkbox(d.Unknown, checkbox.Options{Label: func() string { return gaugeCopy(c.Locale(), "Unknown") }})
					}
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Gauge-%02d", index+1)),
	}
}
func gaugeCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 372 + index, ID: gaugeIDs[index], Name: gaugeCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: gaugeCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: gaugeCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "环形仪表", Category: "数据展示", Topic: "gauge", Guide: "gauge", sourceFile: "gauge.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.gaugeSections(index) }}
}
