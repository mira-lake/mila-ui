package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var sliderIDs = []string{"slider", "slider-icons", "slider-step", "slider-marks", "slider-range", "slider-input"}

func sliderIndex(id string) int { return slices.Index(sliderIDs, id) }

type sliderDemo struct {
	Value, Low, High float64
	Disabled         bool
	code             exampleCodeCache[sliderCodeKey]
}

type sliderFamily struct{ Forms, Previews [6]sliderDemo }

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
			ui.Text(c, o.Label).Grow(1).MinWidth(0).FontSize(mila.FontBody).FontWeight(500)
			value := fmt.Sprintf("%.0f", d.Value)
			if index == 4 {
				value = fmt.Sprintf("%.0f – %.0f", d.Low, d.High)
			}
			ui.Text(c, value).FontSize(mila.FontBody).TextColor(c.Theme().TextMuted).Shrink(0)
		})
		c.Key("control")
		switch index {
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
		}})
	}}, {ID: "contract", Title: galleryText(s.locale, "sliderContractTitle"), Body: func(c *ui.Context, width float32) {
		key := "sliderContract"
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
	return CatalogEntry{Index: 139 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "滑块", Category: "输入与选择", Doc: "docs/slider.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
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
