package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	code                                                exampleCodeCache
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

func sliderDemoOptions(index int) slider.Options {
	var o slider.Options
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
	label := browserLabel(sliderLabelKey(index))
	o := sliderDemoOptions(index)
	o.Label = label
	galleryWithReduced(d.ReduceMotion.Get, func() {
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
				body := paintutil.BodySize(theme.TokensOf())
				ui.Text(label).Style(style.Grow(1), style.MinWidth(0), body, style.FontWeight(500))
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
				type elasticCfg struct {
					segments int
					stepped  bool
				}
				ui.DynamicOn(func() elasticCfg {
					return elasticCfg{segments: sliderDemoSegments(d.Segments.Get()), stepped: d.Stepped.Get()}
				}, func(cfg elasticCfg) {
					var step float64
					if cfg.stepped {
						step = 5
					}
					slider.ElasticSlider(d.Value, 0, 100, slider.ElasticSliderOptions{
						Label:    label,
						Slim:     index == 7,
						Segments: cfg.segments,
						Step:     step,
						Color: func() style.Color {
							if d.Accent.Get() {
								return style.Palette.Accent
							}
							return style.Color{}
						},
					}).Disabled(d.Disabled.Get)
				})
			default:
				ui.DynamicOn(d.HideBubble.Get, func(hide bool) {
					opts := o
					opts.HideBubble = hide
					switch index {
					case 4:
						slider.RangeSlider(d.Low, d.High, 0, 100, opts).Disabled(d.Disabled.Get)
					case 5:
						slider.SliderInput(d.Value, 0, 100, slider.SliderInputOptions{Options: opts, InputLabel: browserLabel("sliderInputLabel")}).Disabled(d.Disabled.Get)
					default:
						slider.Slider(d.Value, 0, 100, opts).Disabled(d.Disabled.Get)
					}
				})
			}
		})
	})
}

func buildSliderCode(index int, d *sliderDemo, language string) string {
	o := sliderDemoOptions(index)
	label := galleryText(language, sliderLabelKey(index))
	wrapReduced := func(body string) string {
		if !d.ReduceMotion.Get() {
			return body
		}
		return fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(body, "\n", "\n    "))
	}
	if index >= 6 {
		color := ""
		if d.Accent.Get() {
			color = " Color: func() style.Color { return style.Palette.Accent },"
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
		call := fmt.Sprintf("slider.ElasticSlider(model.Volume, 0, 100, slider.ElasticSliderOptions{\n    Label: prop.Str(%q), Step: %d,%s%s%s\n}).Disabled(%t)", label, step, slim, segments, color, d.Disabled.Get())
		return "// Initialize model.Volume with ui.NewSignal(60.0).\n" + wrapReduced(call)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "options := slider.Options{Label: prop.Str(%q), Step: %g,\n", label, o.Step)
	if d.HideBubble.Get() {
		b.WriteString("    HideBubble: true,\n")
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
		fmt.Fprintf(&b, "slider.RangeSlider(model.Low, model.High, 0, 100, options).Disabled(%t)", d.Disabled.Get())
	case 5:
		fmt.Fprintf(&b, "slider.SliderInput(model.Value, 0, 100, slider.SliderInputOptions{\n    Options: options, InputLabel: prop.Str(%q),\n}).Disabled(%t)", galleryText(language, "sliderInputLabel"), d.Disabled.Get())
	default:
		fmt.Fprintf(&b, "slider.Slider(model.Value, 0, 100, options).Disabled(%t)", d.Disabled.Get())
	}
	return "// Keep model.Value or model.Low and model.High as *ui.Signal[float64] fields.\n" + wrapReduced(b.String())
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
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("sliderDisabled")})
				if index >= 6 {
					checkbox.Checkbox(d.Accent, checkbox.Options{Label: browserLabel("sliderElasticAccent")})
					checkbox.Checkbox(d.Stepped, checkbox.Options{Label: browserLabel("sliderElasticStep")})
					checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: browserLabel("sliderElasticReduced")})
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
						segLabel := browserLabel("sliderElasticSegments")

						ui.Text(segLabel).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)

						galleryWithReduced(d.ReduceMotion.Get, func() {
							segmented.Segmented(d.Segments, func() []segmented.SegmentOption {
								return []segmented.SegmentOption{
									{ID: "0", Label: galleryText(c.Locale(), "sliderElasticSegmentsAuto")},
									{ID: "24", Label: "24"},
									{ID: "36", Label: "36"},
									{ID: "64", Label: "64"},
								}
							}, segmented.Options{Label: segLabel, Size: button.Small})
						})
					})
				} else {
					checkbox.Checkbox(d.HideBubble, checkbox.Options{Label: browserLabel("sliderHideBubble")})
					checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: browserLabel("sliderElasticReduced")})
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
