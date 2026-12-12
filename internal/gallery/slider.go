package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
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
	Value, Low, High                                    *ui.Signal[float64]
	Disabled, HideBubble, ReduceMotion, Accent, Stepped *ui.Signal[bool]
	Segments                                            *ui.Signal[string]
	code                                                exampleCodeCache[sliderCodeKey]
}

type sliderFamily struct {
	Forms, Previews [8]sliderDemo
	Modules         [8]*sliderDemo
}

func newSliderDemo() sliderDemo {
	return sliderDemo{
		Value: ui.NewSignal(60.0), Low: ui.NewSignal(20.0), High: ui.NewSignal(80.0), Segments: ui.NewSignal("0"),
		Disabled: ui.NewSignal(false), HideBubble: ui.NewSignal(false), ReduceMotion: ui.NewSignal(false),
		Accent: ui.NewSignal(false), Stepped: ui.NewSignal(false),
	}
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
		f.Previews[i] = newSliderDemo()
	}
	return f
}

func sliderLabelKey(index int) string {
	if index == 4 {
		return "sliderRangeLabel"
	}
	return "sliderLabel"
}

func sliderDemoOptions(index int, d *sliderDemo) slider.Options {
	o := slider.Options{
		DisabledFunc:     d.Disabled.Get,
		HideBubbleFunc:   d.HideBubble.Get,
		ReduceMotionFunc: d.ReduceMotion.Get,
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
		o.Step = 5
	}
	if index == 5 {
		o.Step = 1
	}
	return o
}

func renderSlider(index int, d *sliderDemo) {
	o := sliderDemoOptions(index, d)
	o.LabelFunc = browserLabel(sliderLabelKey(index))
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
			if index >= 6 {
				ui.Icon(func() *ui.SVG {
					v := d.Value.Get()
					if v == 0 {
						return icons.VolumeX()
					}
					if v < 50 {
						return icons.Volume1()
					}
					return icons.Volume2()
				}).Style(style.Size(theme.IconDefault), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
			}
			body := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) })
			ui.Text(o.LabelFunc).Style(style.Grow(1), style.MinWidth(0), body, style.FontWeight(500))
			readout := ui.Text(func() string {
				switch index {
				case 4:
					return fmt.Sprintf("%.0f – %.0f", d.Low.Get(), d.High.Get())
				case 1, 6, 7:
					return fmt.Sprintf("%.0f%%", d.Value.Get())
				default:
					return fmt.Sprintf("%.0f", d.Value.Get())
				}
			}).Style(body, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
			if index >= 6 {
				readout.Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }), style.Width(48), style.TextAlign(style.End))
			} else {
				readout.Style(style.FontFeatures("tnum"))
			}
		})
		switch index {
		case 6, 7:
			slider.ElasticSlider(d.Value, 0, 100, slider.ElasticSliderOptions{
				LabelFunc: o.LabelFunc, DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.ReduceMotion.Get, Slim: index == 7,
				SegmentsFunc: func() int { return sliderDemoSegments(d.Segments.Get()) },
				StepFunc: func() float64 {
					if d.Stepped.Get() {
						return 5
					}
					return 0
				},
				ColorFunc: func() style.Color {
					if d.Accent.Get() {
						return style.Palette.Accent
					}
					return style.Color{}
				},
			})
		case 4:
			slider.RangeSlider(d.Low, d.High, 0, 100, o)
		case 5:
			slider.SliderInput(d.Value, 0, 100, slider.SliderInputOptions{Options: o, InputLabelFunc: browserLabel("sliderInputLabel")})
		default:
			slider.Slider(d.Value, 0, 100, o)
		}
	})
}

func buildSliderCode(index int, d *sliderDemo, language string) string {
	o := sliderDemoOptions(index, d)
	o.Label = galleryText(language, sliderLabelKey(index))
	if index >= 6 {
		color := ""
		if d.Accent.Get() {
			color = " Color: style.Palette.Accent,"
		}
		slim := ""
		if index == 7 {
			slim = " Slim: true,"
		}
		segments := ""
		if n := sliderDemoSegments(d.Segments.Get()); n > 0 {
			segments = fmt.Sprintf(" Segments: %d,", n)
		}
		step := 0
		if d.Stepped.Get() {
			step = 5
		}
		return fmt.Sprintf("// Initialize model.Volume with ui.NewSignal(60.0).\nslider.ElasticSlider(model.Volume, 0, 100, slider.ElasticSliderOptions{\n    Label: %q, Step: %d, Disabled: %t, ReduceMotion: %t,%s%s%s\n})", o.Label, step, d.Disabled.Get(), d.ReduceMotion.Get(), slim, segments, color)
	}
	var b strings.Builder
	b.WriteString("// Keep model.Value or model.Low and model.High as *ui.Signal[float64] fields.\n")
	fmt.Fprintf(&b, "options := slider.Options{Label: %q, Step: %g, Disabled: %t,\n", o.Label, o.Step, d.Disabled.Get())
	if d.HideBubble.Get() {
		b.WriteString("    HideBubble: true,\n")
	}
	if d.ReduceMotion.Get() {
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
		b.WriteString("slider.RangeSlider(model.Low, model.High, 0, 100, options)")
	case 5:
		fmt.Fprintf(&b, "slider.SliderInput(model.Value, 0, 100, slider.SliderInputOptions{\n    Options: options, InputLabel: %q,\n})", galleryText(language, "sliderInputLabel"))
	default:
		b.WriteString("slider.Slider(model.Value, 0, 100, options)")
	}
	return b.String()
}

func (s *State) sliderSections(index int) documentDetail {
	d := &s.Sliders.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Sliders.Modules[index]
		if *slot == nil {
			value := newSliderDemo()
			*slot = &value
		}
		d = *slot
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: galleryText(s.locale, "sliderUsage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(480), style.MinWidth(0)).Children(func() { renderSlider(index, d) })
			},
			Settings: func() {
				c := ui.Current()
				checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: browserLabel("sliderDisabled")})
				if index >= 6 {
					checkbox.Checkbox(d.Accent, checkbox.Options{LabelFunc: browserLabel("sliderElasticAccent")})
					checkbox.Checkbox(d.Stepped, checkbox.Options{LabelFunc: browserLabel("sliderElasticStep")})
					checkbox.Checkbox(d.ReduceMotion, checkbox.Options{LabelFunc: browserLabel("sliderElasticReduced")})
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
						segLabel := browserLabel("sliderElasticSegments")

						ui.Text(segLabel).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Label) }), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)

						segmented.Segmented(d.Segments, func() []segmented.SegmentOption {
							return []segmented.SegmentOption{
								{ID: "0", Label: galleryText(c.Locale(), "sliderElasticSegmentsAuto")},
								{ID: "24", Label: "24"},
								{ID: "36", Label: "36"},
								{ID: "64", Label: "64"},
							}
						}, segmented.Options{LabelFunc: segLabel, Size: button.Small, ReduceMotionFunc: d.ReduceMotion.Get})
					})
				} else {
					checkbox.Checkbox(d.HideBubble, checkbox.Options{LabelFunc: browserLabel("sliderHideBubble")})
					checkbox.Checkbox(d.ReduceMotion, checkbox.Options{LabelFunc: browserLabel("sliderElasticReduced")})
				}
			},
		}},
		BuildCode: func() string { return sliderCode(index, d, s.locale) },
	}
}

func sliderCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	alias := 139 + index
	if index >= 6 {
		alias = 255 + index - 6
	}
	return CatalogEntry{Index: alias, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "滑块", Category: "输入与选择", Topic: "slider", Guide: "slider", sourceFile: "slider.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.sliderSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.sliderSections(index) }}
}
