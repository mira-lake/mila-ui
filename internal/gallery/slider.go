package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var sliderIDs = []string{"slider", "slider-icons", "slider-step", "slider-marks", "slider-range", "slider-input", "slider-elastic", "slider-elastic-slim"}

func sliderIndex(id string) int { return slices.Index(sliderIDs, id) }

type sliderDemo struct {
	Value, Low, High              float64
	Disabled                      bool
	ReduceMotion, Accent, Stepped bool
	code                          exampleCodeCache[sliderCodeKey]
}

type sliderFamily struct{ Forms, Previews [8]sliderDemo }

func newSliderFamily() sliderFamily {
	var f sliderFamily
	for i := range f.Forms {
		f.Forms[i] = sliderDemo{Value: 60, Low: 20, High: 80}
		f.Previews[i] = f.Forms[i]
	}
	return f
}

func sliderDemoOptions(index int, d *sliderDemo, language string) mila.SliderOptions {
	o := mila.SliderOptions{Label: galleryText(language, "sliderLabel"), Disabled: d.Disabled}
	if index == 1 || index == 5 {
		o.StartIcon, o.EndIcon = icons.Volume1(), icons.Volume2()
	}
	if index == 2 || index == 3 {
		o.Step = 10
	}
	if index == 3 {
		o.Marks = []mila.SliderMark{{Value: 0, Label: "0"}, {Value: 50, Label: "50"}, {Value: 100, Label: "100"}}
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
	ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceInline).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(mila.SpaceControl).Children(func() {
			if index >= 6 {
				icon := icons.Volume2()
				if d.Value == 0 {
					icon = icons.VolumeX()
				} else if d.Value < 50 {
					icon = icons.Volume1()
				}
				ui.Icon(c, icon).Size(mila.IconDefault, mila.IconDefault).TextColor(c.Theme().TextMuted).AccessHidden(true)
			}
			ui.Text(c, o.Label).Grow(1).MinWidth(0).FontSize(mila.FontBody).FontWeight(500)
			value := fmt.Sprintf("%.0f", d.Value)
			if index >= 6 {
				value += "%"
			}
			if index == 4 {
				value = fmt.Sprintf("%.0f – %.0f", d.Low, d.High)
			}
			readout := ui.Text(c, value).FontSize(mila.FontBody).TextColor(c.Theme().TextMuted).Shrink(0)
			if index >= 6 {
				readout.Font("monospace").Width(48).TextAlign(ui.End)
			}
		})
		c.Key("control")
		switch index {
		case 6, 7:
			elastic := mila.ElasticSliderOptions{Label: o.Label, Disabled: d.Disabled, ReduceMotion: d.ReduceMotion, Slim: index == 7}
			if d.Accent {
				elastic.Color = c.Theme().Accent
			}
			if d.Stepped {
				elastic.Step = 5
			}
			mila.ElasticSlider(c, &d.Value, 0, 100, elastic)
		case 4:
			mila.RangeSlider(c, &d.Low, &d.High, 0, 100, o)
		case 5:
			mila.SliderInput(c, &d.Value, 0, 100, mila.SliderInputOptions{SliderOptions: o, InputLabel: galleryText(c.Locale(), "sliderInputLabel")})
		default:
			mila.Slider(c, &d.Value, 0, 100, o)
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
		step := 0
		if d.Stepped {
			step = 5
		}
		return fmt.Sprintf("c.Key(\"volume\")\nmila.ElasticSlider(c, &model.Volume, 0, 100, mila.ElasticSliderOptions{\n    Label: %q, Step: %d, Disabled: %t, ReduceMotion: %t,%s%s\n})", o.Label, step, d.Disabled, d.ReduceMotion, slim, color)
	}
	var b strings.Builder
	b.WriteString("// Keep model.Value (float64), or model.Low/High, outside the view.\nc.Key(\"level\")\n")
	fmt.Fprintf(&b, "options := mila.SliderOptions{Label: %q, Step: %g, Disabled: %t,\n", o.Label, o.Step, o.Disabled)
	if o.StartIcon != nil {
		b.WriteString("    StartIcon: icons.Volume1(), EndIcon: icons.Volume2(),\n")
	}
	if len(o.Marks) > 0 {
		b.WriteString("    Marks: []mila.SliderMark{{Value: 0, Label: \"0\"}, {Value: 50, Label: \"50\"}, {Value: 100, Label: \"100\"}},\n")
	}
	b.WriteString("}\n")
	switch index {
	case 4:
		b.WriteString("mila.RangeSlider(c, &model.Low, &model.High, 0, 100, options)")
	case 5:
		fmt.Fprintf(&b, "mila.SliderInput(c, &model.Value, 0, 100, mila.SliderInputOptions{\n    SliderOptions: options, InputLabel: %q,\n})", galleryText(language, "sliderInputLabel"))
	default:
		b.WriteString("mila.Slider(c, &model.Value, 0, 100, options)")
	}
	return b.String()
}

func (s *State) sliderSections(index int) []documentSection {
	d := &s.Sliders.Forms[index]
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "sliderUsage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "sliderUsage"), Code: sliderCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderSlider(c, index, d) })
		}, Settings: func() {
			mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: galleryText(c.Locale(), "sliderDisabled")})
			if index >= 6 {
				mila.Checkbox(c, &d.Accent, mila.CheckboxOptions{Label: galleryText(c.Locale(), "sliderElasticAccent")})
				mila.Checkbox(c, &d.Stepped, mila.CheckboxOptions{Label: galleryText(c.Locale(), "sliderElasticStep")})
				mila.Checkbox(c, &d.ReduceMotion, mila.CheckboxOptions{Label: galleryText(c.Locale(), "sliderElasticReduced")})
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
		ui.Text(c, galleryText(c.Locale(), key)).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}

func sliderCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	alias := 139 + index
	if index >= 6 {
		alias = 255 + index - 6
	}
	return CatalogEntry{Index: alias, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "滑块", Category: "输入与选择", Doc: "docs/slider.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.sliderSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.sliderSections(index) }}
}
