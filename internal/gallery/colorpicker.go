package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const colorPickerID = "color-picker"

type colorPickerDemo struct {
	Seeded                      bool
	State                       colorpicker.ColorPickerState
	Color                       ui.Color
	Swatches                    []ui.Color
	Backdrop                    string
	ReadOnly, Disabled, Reduced bool
	code                        exampleCodeCache[colorPickerCodeKey]
}

type colorPickerFamily struct {
	Form, Module, Preview colorPickerDemo
}

type colorPickerCodeKey struct {
	Backdrop                    string
	ReadOnly, Disabled, Reduced bool
}

func colorPickerCopy(language, key string) string {
	return galleryText(language, "colorPickerDemo"+key)
}

func defaultColorPickerSwatches() []ui.Color {
	return []ui.Color{
		ui.Hex("#2867a8"),
		ui.Hex("#a64e35"),
		ui.Hex("#367653"),
		ui.Hex("#946000"),
		ui.Hex("#6f42c1"),
	}
}

func (d *colorPickerDemo) ensureSeeded() {
	if d.Seeded {
		return
	}
	d.Color = ui.Hex("#2563eb")
	d.Swatches = defaultColorPickerSwatches()
	d.Backdrop = "paper"
	d.Seeded = true
}

func (d *colorPickerDemo) backdropColor() (*ui.Color, string) {
	switch d.Backdrop {
	case "dark":
		bg := ui.Hex("#272725")
		return &bg, `bg := ui.Hex("#272725")` + "\n    "
	case "unknown":
		return nil, ""
	default:
		bg := ui.Hex("#ffffff")
		return &bg, `bg := ui.Hex("#ffffff")` + "\n    "
	}
}

func (d *colorPickerDemo) options(c *ui.Context, app *theme.Appearance) colorpicker.ColorPickerOptions {
	d.ensureSeeded()
	bg, _ := d.backdropColor()
	return colorpicker.ColorPickerOptions{
		Label:        colorPickerCopy(c.Locale(), "Label"),
		Background:   bg,
		ShowContrast: true,
		Swatches:     d.Swatches,
		MaxSwatches:  7,
		Appearance:   app,
		ReadOnly:     d.ReadOnly,
		Disabled:     d.Disabled,
		ReduceMotion: d.Reduced,
		OnSwatchesChange: func(next []ui.Color) {
			d.Swatches = next
		},
	}
}

func renderColorPickerPreview(c *ui.Context, d *colorPickerDemo, app *theme.Appearance) {
	d.ensureSeeded()
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(72).Center().Children(func() {
		c.Key("accent-color")
		colorpicker.ColorPicker(c, &d.State, &d.Color, d.options(c, app))
	})
}

func renderColorPicker(c *ui.Context, d *colorPickerDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	bgPtr, _ := d.backdropColor()

	stage := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
	stage.Children(func() {
		wide := stage.Bounds().W == 0 || stage.Bounds().W >= 580
		layout := ui.Row(c).FillWidth().MinWidth(0).Gap(20).AlignItems(ui.Start)
		if !wide {
			layout.Column().AlignItems(ui.Stretch).Gap(16)
		}
		layout.Children(func() {
			c.Key("picker-col")
			ui.Column(c).Shrink(0).MinWidth(0).Gap(10).Children(func() {
				c.Key("accent-color")
				colorpicker.ColorPicker(c, &d.State, &d.Color, d.options(c, app))

				c.Key("host-actions")
				button.ActionGroup(c).Children(func() {
					c.Key("preset-coral")
					button.Button(c, colorPickerCopy(c.Locale(), "PresetCoral"), button.ButtonOptions{
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled || d.ReadOnly},
					}).OnClick(func() {
						d.Color = ui.Hex("#d97757")
						d.State.ResetDraft(d.Color)
					})
					c.Key("reset-default")
					button.Button(c, colorPickerCopy(c.Locale(), "ResetDefault"), button.ButtonOptions{
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled || d.ReadOnly},
					}).OnClick(func() {
						d.Color = ui.Hex("#2563eb")
						d.Swatches = defaultColorPickerSwatches()
						d.State.ResetDraft(d.Color)
					})
					c.Key("clear-draft")
					button.Button(c, colorPickerCopy(c.Locale(), "ClearDraft"), button.ButtonOptions{
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: d.Disabled || d.ReadOnly},
					}).OnClick(func() {
						d.State.SetDraft("")
					})
				})
			})

			c.Key("token-preview")
			cardFace := t.Surface
			cardText := t.Text
			cardMuted := t.TextMuted
			if bgPtr != nil {
				cardFace = *bgPtr
				if bgPtr.R < 80 {
					cardText = ui.Hex("#e8e6e0")
					cardMuted = ui.Hex("#a19e95")
				} else {
					cardText = ui.Hex("#292822")
					cardMuted = ui.Hex("#706d65")
				}
			}
			previewCard := surface.InfoCard(c).Grow(1).MinWidth(0).Padding(16).Gap(12).
				Background(cardFace).Border(1, t.Border)
			previewCard.Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Text(c, colorPickerCopy(c.Locale(), "TokenCardTitle")).
						FontSize(13).FontWeight(600).TextColor(cardText).SingleLine().MinWidth(0)
					ui.Text(c, colorpicker.FormatColor(d.Color, d.State.Format)).
						FontSize(12).FontFeatures("tnum").TextColor(cardMuted).SingleLine().Shrink(0)
				})

				ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					// Accent pill sample: composite translucent accent over cardFace before picking dark/light text.
					opaqueFace := cardFace.Alpha(1)
					pillSurface := colorpicker.Contrast(d.Color, opaqueFace).Composited
					darkCandidate := ui.Hex("#1e1e1c")
					lightCandidate := ui.Hex("#ffffff")
					pillFg := lightCandidate
					if colorpicker.Contrast(darkCandidate, pillSurface).Ratio > colorpicker.Contrast(lightCandidate, pillSurface).Ratio {
						pillFg = darkCandidate
					}
					ui.Row(c).Height(28).Padding(0, 12).Radius(6).AlignItems(ui.Center).
						Background(d.Color).Children(func() {
						ui.Text(c, colorPickerCopy(c.Locale(), "SamplePrimary")).
							FontSize(12).FontWeight(600).TextColor(pillFg).SingleLine()
					})

					// Tinted badge sample on host backdrop: keep label readable even when accent alpha is low.
					solidAccent := d.Color.Alpha(1)
					tintBg := solidAccent.Alpha(0.14)
					tintSurface := colorpicker.Contrast(tintBg, opaqueFace).Composited
					tintFg := solidAccent
					if colorpicker.Contrast(tintFg, tintSurface).Ratio < 4.2 {
						tintFg = cardText
					}
					ui.Row(c).Height(28).Padding(0, 10).Radius(6).AlignItems(ui.Center).
						Background(tintBg).Border(1, solidAccent.Alpha(0.35)).Children(func() {
						ui.Text(c, colorPickerCopy(c.Locale(), "SampleTinted")).
							FontSize(12).FontWeight(600).TextColor(tintFg).SingleLine()
					})
				})

				if bgPtr != nil {
					reading := colorpicker.Contrast(d.Color, *bgPtr)
					ratio := float64(int(reading.Ratio*100+1e-9)) / 100
					ui.Text(c, fmt.Sprintf("%s · %.2f:1", colorPickerCopy(c.Locale(), "ContrastNote"), ratio)).
						FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(cardMuted).LineHeight(1.45)
				} else {
					ui.Text(c, colorPickerCopy(c.Locale(), "UnknownBackdropNote")).
						FontSize(theme.FontCaption).TextColor(cardMuted).LineHeight(1.45)
				}
			})
		})
	})
}

func (d *colorPickerDemo) source() string {
	d.ensureSeeded()
	return d.code.get(colorPickerCodeKey{d.Backdrop, d.ReadOnly, d.Disabled, d.Reduced}, func() string {
		_, bgDecl := d.backdropColor()
		bgArg := "nil"
		if bgDecl != "" {
			bgArg = "&bg"
		}
		return fmt.Sprintf(`// Retain pickerState, accent, and savedSwatches on the window/object model.
%sc.Key("accent-color")
colorpicker.ColorPicker(c, &pickerState, &accent, colorpicker.ColorPickerOptions{
    Label: "Accent",
    Background: %s,
    ShowContrast: true,
    Swatches: savedSwatches,
    ReadOnly: %t, Disabled: %t, ReduceMotion: %t,
    OnChange: applyAccent,
    OnSwatchesChange: func(next []ui.Color) { savedSwatches = next },
})`, bgDecl, bgArg, d.ReadOnly, d.Disabled, d.Reduced)
	})
}

func (s *State) colorPickerSections() []documentSection {
	d := &s.ColorPickers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.ColorPickers.Module
	}
	d.ensureSeeded()
	return []documentSection{
		{ID: "usage", Title: colorPickerCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, colorPickerCopy(c.Locale(), "Description")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			app := s.Appearance
			s.documentExample(c, documentExampleOptions{
				ID:    colorPickerID,
				Label: colorPickerCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderColorPicker(c, d, app)
				},
				Settings: func() {
					c.Key("backdrop-setting")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, colorPickerCopy(c.Locale(), "BackdropLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.Backdrop, []segmented.SegmentOption{
							{ID: "paper", Label: colorPickerCopy(c.Locale(), "BackdropPaper")},
							{ID: "dark", Label: colorPickerCopy(c.Locale(), "BackdropDark")},
							{ID: "unknown", Label: colorPickerCopy(c.Locale(), "BackdropUnknown")},
						}, segmented.SegmentedOptions{
							Label:    colorPickerCopy(c.Locale(), "BackdropLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c, &d.ReadOnly, checkbox.CheckboxOptions{Label: colorPickerCopy(c.Locale(), "ReadOnly")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: colorPickerCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: colorPickerCopy(c.Locale(), "Disabled")})
					})
				},
				Feedback: func() {
					summary := fmt.Sprintf("%s · %d %s",
						colorpicker.FormatColor(d.Color, d.State.Format),
						len(d.Swatches),
						colorPickerCopy(c.Locale(), "SwatchesSuffix"))
					ui.Text(c, summary).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
				},
			})
		}},
		{ID: "contract", Title: colorPickerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, colorPickerCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func colorPickerCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            453,
		ID:               colorPickerID,
		Name:             colorPickerCopy("zh-Hans", "Title"),
		ShortName:        colorPickerCopy("zh-Hans", "Title"),
		Purpose:          colorPickerCopy("zh-Hans", "Description"),
		NavigationGroup:  "基础控件",
		NavigationModule: "颜色选择器",
		Category:         "输入与选择",
		Doc:              "docs/components/color-picker.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.colorPickerSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.colorPickerSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
