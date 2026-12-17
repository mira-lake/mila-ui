package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const colorPickerID = "color-picker"

type colorPickerDemo struct {
	State                       colorpicker.State
	Color                       *ui.Signal[style.Color]
	Swatches                    *ui.Signal[*[]style.Color]
	Backdrop                    *ui.Signal[string]
	ReadOnly, Disabled, Reduced *ui.Signal[bool]
}

type colorPickerFamily struct {
	Form, Module, Preview colorPickerDemo
}

func colorPickerCopy(language, key string) string {
	return galleryText(language, "colorPickerDemo"+key)
}

func defaultColorPickerSwatches() []style.Color {
	return []style.Color{
		style.Hex("#2867a8"),
		style.Hex("#a64e35"),
		style.Hex("#367653"),
		style.Hex("#946000"),
		style.Hex("#6f42c1"),
	}
}

func (d *colorPickerDemo) ensureSeeded() {
	if d.Color != nil {
		return
	}
	d.Color = ui.NewSignal(style.Hex("#2563eb"))
	d.Swatches = ui.NewSignalFunc(new(defaultColorPickerSwatches()), func(a, b *[]style.Color) bool {
		if len(*a) != len(*b) {
			return false
		}
		for i := range *a {
			if (*a)[i] != (*b)[i] {
				return false
			}
		}
		return true
	})
	d.Backdrop = ui.NewSignal("paper")
	d.ReadOnly, d.Disabled, d.Reduced = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
}

func (d *colorPickerDemo) backdropColor() style.Color {
	switch d.Backdrop.Get() {
	case "dark":
		return style.Hex("#272725")
	case "unknown":
		return style.Color{}
	default:
		return style.Hex("#ffffff")
	}
}

func (d *colorPickerDemo) options() colorpicker.Options {
	return colorpicker.Options{
		Label:            pickerText("colorPickerDemoLabel"),
		Background:       d.backdropColor,
		ShowContrast:     true,
		Swatches:         func() []style.Color { return *d.Swatches.Get() },
		MaxSwatches:      7,
		ReadOnly:         d.ReadOnly.Get,
		OnSwatchesChange: func(v []style.Color) { d.Swatches.Set(new(v)) },
	}
}

func renderColorPickerPreview(d *colorPickerDemo) {
	d.ensureSeeded()
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(72), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		galleryWithReduced(d.Reduced, func() {
			colorpicker.ColorPicker(&d.State, d.Color, d.options()).Disabled(d.Disabled.Get)
		})
	})
}

func renderColorPicker(d *colorPickerDemo) {
	d.ensureSeeded()
	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16))
	size := stage.Size()
	stage.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Dynamic(func() style.Attr {
			if w := size.Get().Width; w > 0 && w < 580 {
				return style.Of(style.Direction(style.Vertical), style.Align(style.Stretch), style.Gap(16))
			}
			return style.Of(style.Direction(style.Horizontal), style.Align(style.Start), style.Gap(20))
		})).Children(func() {
			ui.Column().Style(style.Gap(10), style.Dynamic(func() style.Attr {
				if w := size.Get().Width; w > 0 && w < 580 {
					return style.Of(style.Width(style.Fill), style.MinWidth(0))
				}
				return style.Of(style.Shrink(0), style.MinWidth(292))
			})).Children(func() {
				galleryWithReduced(d.Reduced, func() {
					colorpicker.ColorPicker(&d.State, d.Color, d.options()).Disabled(d.Disabled.Get)
				})
				button.ActionGroup().Children(func() {
					disabled := func() bool { return d.Disabled.Get() || d.ReadOnly.Get() }
					opts := button.Options{Style: button.Style{
						Variant: button.Quiet, Size: button.Small,
					}}
					button.Button(pickerText("colorPickerDemoPresetCoral"), opts).Disabled(disabled).OnClick(func() {
						d.Color.Set(style.Hex("#d97757"))
						d.State.ResetDraft(d.Color.Peek())
					})
					button.Button(pickerText("colorPickerDemoResetDefault"), opts).Disabled(disabled).OnClick(func() {
						d.Color.Set(style.Hex("#2563eb"))
						d.Swatches.Set(new(defaultColorPickerSwatches()))
						d.State.ResetDraft(d.Color.Peek())
					})
					button.Button(pickerText("colorPickerDemoClearDraft"), opts).Disabled(disabled).OnClick(func() { d.State.SetDraft("") })
				})
			})
			ui.Column().Style(style.Gap(theme.SpaceControl), style.Dynamic(func() style.Attr {
				if w := size.Get().Width; w > 0 && w < 580 {
					return style.Of(style.Width(style.Fill), style.MinWidth(0))
				}
				return style.Of(style.Grow(1), style.MinWidth(0))
			})).Children(func() {
				d.tokenCard()
				d.backdropSwitcher()
			})
		})
	})
}

func (d *colorPickerDemo) backdropSwitcher() {
	c := ui.Current()
	tokens := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
		label := pickerText("colorPickerDemoBackdropLabel")
		ui.Text(label).Style(paintutil.CaptionSize(tokens), style.TextColor(style.Palette.TextMuted))
		galleryWithReduced(d.Reduced, func() {
			segmented.Segmented(d.Backdrop, func() []segmented.SegmentOption {
				loc := c.Locale()
				return []segmented.SegmentOption{
					{ID: "paper", Label: colorPickerCopy(loc, "BackdropPaper")},
					{ID: "dark", Label: colorPickerCopy(loc, "BackdropDark")},
					{ID: "unknown", Label: colorPickerCopy(loc, "BackdropUnknown")},
				}
			}, segmented.Options{Label: label, Size: button.Small})
		})
	})
}

type tokenCardColors struct {
	face, composited, text, muted, primary, tinted style.Color
}

func (d *colorPickerDemo) tokenCard() {
	c := ui.Current()
	tokens := theme.TokensOf()
	var curColors tokenCardColors
	var hasColors bool
	colorsVer := memoVersion(func() bool {
		var palette tokenCardColors
		palette.face = d.backdropColor()
		switch d.Backdrop.Get() {
		case "unknown":
			t := c.Theme()
			palette.face, palette.text, palette.muted = t.Surface, t.Text, t.TextMuted
		case "dark":
			palette.text, palette.muted = style.Hex("#e8e6e0"), style.Hex("#a19e95")
		default:
			palette.text, palette.muted = style.Hex("#292822"), style.Hex("#706d65")
		}
		// Compare the text against the composited surfaces even for a translucent accent.
		accent := d.Color.Get()
		face := theme.WithAlpha8(palette.face, 255)
		pill := colorpicker.Contrast(accent, face).Composited
		palette.composited = pill
		dark, light := style.Hex("#1e1e1c"), style.Hex("#ffffff")
		palette.primary = light
		if colorpicker.Contrast(dark, pill).Ratio > colorpicker.Contrast(light, pill).Ratio {
			palette.primary = dark
		}
		palette.tinted = theme.WithAlpha8(accent, 255)
		tint := colorpicker.Contrast(palette.tinted.Alpha(.14), face).Composited
		if colorpicker.Contrast(palette.tinted, tint).Ratio < 4.2 {
			palette.tinted = palette.text
		}
		if !hasColors || palette != curColors {
			curColors, hasColors = palette, true
			return true
		}
		return false
	})
	getColors := func() tokenCardColors { colorsVer.Get(); return curColors }
	muted := style.TextColor(func() style.Color { return getColors().muted })
	surface.InfoCard().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16), style.Gap(12),
		style.Background(func() style.Color { return getColors().face }), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text(pickerText("colorPickerDemoTokenCardTitle")).Style(style.FontSize(13), style.FontWeight(600),
				style.TextColor(func() style.Color { return getColors().text }), style.SingleLine(true), style.MinWidth(0))
			ui.Text(func() string { return colorpicker.FormatColor(d.Color.Get(), d.State.Format()) }).
				Style(style.FontSize(12), style.FontFeatures("tnum"), muted, style.SingleLine(true), style.Shrink(0))
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			pill := style.Of(style.Height(28), style.Radius(6), style.Align(style.Center))
			label := style.Of(style.FontSize(12), style.FontWeight(600), style.SingleLine(true))
			ui.Row().Style(pill, style.Padding(0, 12), style.Background(d.Color)).Children(func() {
				ui.Text(pickerText("colorPickerDemoSamplePrimary")).Style(label, style.TextColor(func() style.Color { return getColors().primary }))
			})
			ui.Row().Style(pill, style.Padding(0, 10), style.Background(func() style.Color { return theme.WithAlpha8(d.Color.Get(), 255).Alpha(.14) }),
				style.BorderWidth(1), style.BorderColor(func() style.Color { return theme.WithAlpha8(d.Color.Get(), 255).Alpha(.35) })).Children(func() {
				ui.Text(pickerText("colorPickerDemoSampleTinted")).Style(label, style.TextColor(func() style.Color { return getColors().tinted }))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.GapX(theme.SpaceControl), style.GapY(theme.SpaceMicro), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text(func() string {
				bg := d.backdropColor()
				if !bg.IsSet() {
					return colorPickerCopy(c.Locale(), "UnknownBackdropNote")
				}
				reading := colorpicker.Contrast(d.Color.Get(), bg)
				ratio := float64(int(reading.Ratio*100+1e-9)) / 100
				return fmt.Sprintf("%s · %.2f:1", colorPickerCopy(c.Locale(), "ContrastNote"), ratio)
			}).Style(paintutil.CaptionSize(tokens), style.FontFeatures("tnum"), muted, style.LineHeight(1.45))
			ui.Show(func() bool { return d.backdropColor().IsSet() }, func() {
				ui.Row().Style(style.Gap(theme.SpaceMicro), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					paintutil.ContrastSwatch(tokens, func(*theme.Tokens) (style.Color, style.Color, style.Color) {
						palette := getColors()
						return palette.face, palette.composited, palette.muted.Alpha(.35)
					})
					ui.Text(func() string {
						return colorpicker.FormatColor(d.backdropColor(), colorpicker.FormatHex)
					}).Style(paintutil.CaptionSize(tokens), style.FontFeatures("tnum"), muted, style.SingleLine(true))
				})
			})
		})
		ui.Show(func() bool { return d.backdropColor().IsSet() }, func() {
			ui.Text(pickerText("colorPickerDemoContrastExplain")).Style(paintutil.CaptionSize(tokens), muted, style.LineHeight(1.45))
		})
	})
}

func (s *State) colorPickerSections() documentDetail {
	d := &s.ColorPickers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.ColorPickers.Module
	}
	d.ensureSeeded()
	return documentDetail{
		Stages: []documentStage{{
			ID: "usage", Title: colorPickerCopy(s.locale, "Title"),
			Preview: func(_ float32) { renderColorPicker(d) },
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: pickerText("colorPickerDemoReadOnly")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: pickerText("colorPickerDemoReduced")})
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: pickerText("colorPickerDemoDisabled")})
				})
			},
			Feedback: func() {
				c := ui.Current()
				tokens := theme.TokensOf()
				ui.Text(func() string {
					return fmt.Sprintf("%s · %d %s", colorpicker.FormatColor(d.Color.Get(), d.State.Format()), len(*d.Swatches.Get()), colorPickerCopy(c.Locale(), "SwatchesSuffix"))
				}).Role(ui.RoleStatus).Style(paintutil.CaptionSize(tokens), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
			},
		}},
		Code: compiledExample("ColorPicker-01"),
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
		Topic:            "color-picker", Guide: "color-picker",
		sourceFile:  "colorpicker.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.colorPickerSections() },
	}
}
