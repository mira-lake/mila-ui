package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var sliderIDs = []string{"slider", "slider-icons", "slider-step", "slider-marks", "slider-range", "slider-input", "slider-elastic", "slider-elastic-slim"}

func sliderIndex(id string) int { return slices.Index(sliderIDs, id) }

type sliderDemo struct {
	Value, Low, High              float64
	Disabled, HideBubble          bool
	ReduceMotion, Accent, Stepped bool
	Segments                      string
	code                          exampleCodeCache[sliderCodeKey]
}

type sliderFamily struct {
	Forms, Previews [8]sliderDemo
	Modules         [8]*sliderDemo
}

func newSliderDemo() sliderDemo {
	return sliderDemo{Value: 60, Low: 20, High: 80, Segments: "0"}
}

func sliderDemoSegments(id string) int {
	n, err := strconv.Atoi(id)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func newSliderFamily() sliderFamily {
	var f sliderFamily
	for i := range f.Forms {
		f.Forms[i] = newSliderDemo()
		f.Previews[i] = f.Forms[i]
	}
	return f
}

func sliderDemoOptions(index int, d *sliderDemo, language string) slider.Options {
	o := slider.Options{
		Label:        galleryText(language, "sliderLabel"),
		Disabled:     d.Disabled,
		HideBubble:   d.HideBubble,
		ReduceMotion: d.ReduceMotion,
	}
	if index == 1 || index == 5 {
		o.StartIcon, o.EndIcon = icons.Volume1(), icons.Volume2()
	}
	if index == 1 {
		o.FormatBubble = func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
	}
	if index == 2 || index == 3 {
		o.Step = 10
	}
	if index == 3 {
		o.Marks = []slider.SliderMark{{Value: 0, Label: "0"}, {Value: 50, Label: "50"}, {Value: 100, Label: "100"}}
	}
	if index == 4 {
		o.Label, o.Step = galleryText(language, "sliderRangeLabel"), 5
	}
	if index == 5 {
		o.Step = 1
	}
	return o
}

func renderSlider(c *ui.Context, index int, d *sliderDemo) {
	o := sliderDemoOptions(index, d, c.Locale())
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
			if index >= 6 {
				icon := icons.Volume2()
				if d.Value == 0 {
					icon = icons.VolumeX()
				} else if d.Value < 50 {
					icon = icons.Volume1()
				}
				ui.Icon(c, icon).Size(theme.IconDefault, theme.IconDefault).TextColor(c.Theme().TextMuted).AccessHidden(true)
			}
			ui.Text(c, o.Label).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
			value := fmt.Sprintf("%.0f", d.Value)
			if index == 1 || index >= 6 {
				value += "%"
			}
			if index == 4 {
				value = fmt.Sprintf("%.0f – %.0f", d.Low, d.High)
			}
			readout := ui.Text(c, value).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).Shrink(0)
			if index >= 6 {
				readout.Font(theme.TokensOf(c).Typography.MonoFont).Width(48).TextAlign(ui.End)
			} else {
				readout.FontFeatures("tnum")
			}
		})
		c.Key("control")
		switch index {
		case 6, 7:
			elastic := slider.ElasticSliderOptions{
				Label:        o.Label,
				Disabled:     d.Disabled,
				ReduceMotion: d.ReduceMotion,
				Slim:         index == 7,
				Segments:     sliderDemoSegments(d.Segments),
			}
			if d.Accent {
				elastic.Color = c.Theme().Accent
			}
			if d.Stepped {
				elastic.Step = 5
			}
			slider.ElasticSlider(c, &d.Value, 0, 100, elastic)
		case 4:
			slider.RangeSlider(c, &d.Low, &d.High, 0, 100, o)
		case 5:
			slider.SliderInput(c, &d.Value, 0, 100, slider.SliderInputOptions{Options: o, InputLabel: galleryText(c.Locale(), "sliderInputLabel")})
		default:
			slider.Slider(c, &d.Value, 0, 100, o)
		}
	})
}

func buildSliderCode(index int, d *sliderDemo, language string) string {
	o := sliderDemoOptions(index, d, language)
	if index >= 6 {
		color := ""
		if d.Accent {
			color = " Color: c.Theme().Accent,"
		}
		slim := ""
		if index == 7 {
			slim = " Slim: true,"
		}
		segments := ""
		if n := sliderDemoSegments(d.Segments); n > 0 {
			segments = fmt.Sprintf(" Segments: %d,", n)
		}
		step := 0
		if d.Stepped {
			step = 5
		}
		return fmt.Sprintf("c.Key(\"volume\")\nslider.ElasticSlider(c, &model.Volume, 0, 100, slider.ElasticSliderOptions{\n    Label: %q, Step: %d, Disabled: %t, ReduceMotion: %t,%s%s%s\n})", o.Label, step, d.Disabled, d.ReduceMotion, slim, segments, color)
	}
	var b strings.Builder
	b.WriteString("// Keep model.Value (float64), or model.Low/High, outside the view.\nc.Key(\"level\")\n")
	fmt.Fprintf(&b, "options := slider.Options{Label: %q, Step: %g, Disabled: %t,\n", o.Label, o.Step, o.Disabled)
	if o.HideBubble {
		b.WriteString("    HideBubble: true,\n")
	}
	if o.ReduceMotion {
		b.WriteString("    ReduceMotion: true,\n")
	}
	if o.FormatBubble != nil {
		b.WriteString("    FormatBubble: func(v float64) string { return fmt.Sprintf(\"%.0f%%\", v) },\n")
	}
	if o.StartIcon != nil || o.EndIcon != nil {
		fmt.Fprintf(&b, "    StartIcon: %s, EndIcon: %s,\n", iconSource(o.StartIcon), iconSource(o.EndIcon))
	}
	if len(o.Marks) > 0 {
		b.WriteString("    Marks: []slider.SliderMark{\n")
		for _, mark := range o.Marks {
			fmt.Fprintf(&b, "        {Value: %g, Label: %q},\n", mark.Value, mark.Label)
		}
		b.WriteString("    },\n")
	}
	b.WriteString("}\n")
	switch index {
	case 4:
		b.WriteString("slider.RangeSlider(c, &model.Low, &model.High, 0, 100, options)")
	case 5:
		fmt.Fprintf(&b, "slider.SliderInput(c, &model.Value, 0, 100, slider.SliderInputOptions{\n    Options: options, InputLabel: %q,\n})", galleryText(language, "sliderInputLabel"))
	default:
		b.WriteString("slider.Slider(c, &model.Value, 0, 100, options)")
	}
	return b.String()
}

func (s *State) sliderSections(index int) []documentSection {
	d := &s.Sliders.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Sliders.Modules[index]
		if *slot == nil {
			value := newSliderDemo()
			*slot = &value
		}
		d = *slot
	}
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "sliderUsage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "sliderUsage"), Code: sliderCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderSlider(c, index, d) })
		}, Settings: func() {
			checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: galleryText(c.Locale(), "sliderDisabled")})
			if index >= 6 {
				checkbox.Checkbox(c, &d.Accent, checkbox.Options{Label: galleryText(c.Locale(), "sliderElasticAccent")})
				checkbox.Checkbox(c, &d.Stepped, checkbox.Options{Label: galleryText(c.Locale(), "sliderElasticStep")})
				checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: galleryText(c.Locale(), "sliderElasticReduced")})
				ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
					segLabel := galleryText(c.Locale(), "sliderElasticSegments")
					ui.Text(c, segLabel).FontSize(theme.TokensOf(c).Typography.Label).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
					c.Key("elastic-segments")
					segmented.Segmented(c, &d.Segments, []segmented.SegmentOption{
						{ID: "0", Label: galleryText(c.Locale(), "sliderElasticSegmentsAuto")},
						{ID: "24", Label: "24"},
						{ID: "36", Label: "36"},
						{ID: "64", Label: "64"},
					}, segmented.Options{Label: segLabel, Size: button.Small, ReduceMotion: d.ReduceMotion})
				})
			} else {
				checkbox.Checkbox(c, &d.HideBubble, checkbox.Options{Label: galleryText(c.Locale(), "sliderHideBubble")})
				checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: galleryText(c.Locale(), "sliderElasticReduced")})
			}
		}})
	}}, {ID: "contract", Title: galleryText(s.locale, "sliderContractTitle"), Body: func(c *ui.Context, width float32) {
		key := "sliderContract"
		if index >= 6 {
			key = "sliderElasticContract"
		}
		if index == 4 {
			key = "sliderRangeContract"
		} else if index == 5 {
			key = "sliderInputContract"
		}
		ui.Text(c, galleryText(c.Locale(), key)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func sliderCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	alias := 139 + index
	if index >= 6 {
		alias = 255 + index - 6
	}
	return CatalogEntry{Index: alias, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "滑块", Category: "输入与选择", Topic: "slider", sourceFile: "slider.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.sliderSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.sliderSections(index) }}
}
