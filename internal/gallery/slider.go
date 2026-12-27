package gallery

import (
	"fmt"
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

func sliderIndex(id string) int { return stringIndex(sliderIDs, id) }

type sliderDemo struct {
	Value, Low, High                                    *ui.Signal[float64]
	Disabled, HideBubble, ReduceMotion, Accent, Stepped *ui.Signal[bool]
	Segments                                            *ui.Signal[string]
}

type sliderFamily struct {
	initialized     bool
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

func (f *sliderFamily) ensure() *sliderFamily {
	if f.initialized {
		return f
	}
	for i := range f.Forms {
		f.Forms[i] = newSliderDemo()
		f.Previews[i] = newSliderDemo()
	}
	f.initialized = true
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

// sliderBubbleHeadroom reserves vertical clearance above precision sliders in
// the gallery header-over-track layout so the floating value bubble never
// overlaps the title or trailing readout near either endpoint.
const sliderBubbleHeadroom = theme.SpacePage + theme.SpaceMicro

func renderSlider(index int, d *sliderDemo) {
	label := browserLabel(sliderLabelKey(index))
	o := sliderDemoOptions(index)
	o.Label = label
	rowGap := theme.SpaceInline
	if index < 6 {
		rowGap = sliderBubbleHeadroom
	}
	galleryWithReduced(d.ReduceMotion.Get, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(rowGap)).Children(func() {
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
				if index != 5 {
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
						slider.Input(d.Value, 0, 100, slider.SliderInputOptions{Options: opts, InputLabel: browserLabel("sliderInputLabel")}).Disabled(d.Disabled.Get)
					default:
						slider.Slider(d.Value, 0, 100, opts).Disabled(d.Disabled.Get)
					}
				})
			}
		})
	})
}

func (s *State) sliderSections(index int) documentDetail {
	s.Sliders.ensure()
	d := &s.Sliders.Forms[index]
	reserveFeedback := index == 5 && !s.Browser.ModuleStageOnly
	if s.Browser.ModuleStageOnly {
		slot := &s.Sliders.Modules[index]
		if *slot == nil {
			value := newSliderDemo()
			*slot = &value
		}
		d = *slot
	}
	detail := documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    galleryText(s.locale, "sliderUsage"),
			AlignTop: reserveFeedback,
			Preview: func(_ float32) {
				preview := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(480), style.MinWidth(0))
				if reserveFeedback {
					// Leave room for one error line before settings. Longer
					// messages grow down without moving the slider or editor.
					preview.Style(theme.Style(func(t *theme.Tokens) style.Attr {
						header := t.Typography.Body * theme.LineHeightBody
						return style.MinHeight(header + sliderBubbleHeadroom + theme.ControlHeightMedium + theme.SpaceInline + inputReservedLineHeight(t))
					}))
				}
				preview.Children(func() { renderSlider(index, d) })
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
		Code: compiledExample(fmt.Sprintf("Slider-%02d", index+1)),
	}
	return detail
}

func sliderCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	alias := 139 + index
	if index >= 6 {
		alias = 255 + index - 6
	}
	return CatalogEntry{Index: alias, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "滑块", Category: "输入与选择", Topic: "slider", Guide: "slider", sourceFile: "slider.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.sliderSections(index) }}
}
