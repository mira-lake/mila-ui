package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const pixelButtonID = "button-pixel"

type pixelButtonDemo struct {
	Done, Long, ReduceMotion, Disabled *ui.Signal[bool]
	due                                *ui.Signal[time.Time]
}

func (d *pixelButtonDemo) init() {
	if d.due != nil {
		return
	}
	d.Done, d.Long = ui.NewSignal(false), ui.NewSignal(false)
	d.ReduceMotion, d.Disabled = ui.NewSignal(false), ui.NewSignal(false)
	d.due = ui.NewSignal(time.Time{})
}

func (d *pixelButtonDemo) busy() bool { return !d.due.Get().IsZero() }

type pixelButtonFamily struct{ Form, Module pixelButtonDemo }

func pixelButtonCopy(locale, key string) string { return galleryText(locale, "pixelButton"+key) }

func (d *pixelButtonDemo) duration() time.Duration {
	if d.Long.Peek() {
		return 30 * time.Second
	}
	return 8 * time.Second
}

func (d *pixelButtonDemo) start() {
	c := ui.Current()
	d.Done.Set(false)
	d.due.Set(c.Now().Add(d.duration()))
}

func (d *pixelButtonDemo) reset() {
	d.due.Set(time.Time{})
	d.Done.Set(false)
}

func (d *pixelButtonDemo) hint(locale string) string {
	switch {
	case d.Disabled.Get():
		return ""
	case d.busy():
		return pixelButtonCopy(locale, "BusyHint")
	case d.Done.Get():
		return pixelButtonCopy(locale, "DoneHint")
	default:
		return pixelButtonCopy(locale, "ReadyHint")
	}
}

func renderPixelButtonExample(d *pixelButtonDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()
	theme.WithReducedMotion(d.ReduceMotion, func() {
		b := pixelbutton.Button(func() string {
			if d.Done.Get() {
				return pixelButtonCopy(c.Locale(), "Done")
			}
			return pixelButtonCopy(c.Locale(), "Action")
		}, pixelbutton.Options{
			Icon: func() *ui.SVG {
				if d.Done.Get() {
					return icons.Check()
				}
				return icons.Sparkles()
			},
			Style: button.Style{Size: button.Small, Busy: d.busy},
		}).Disabled(d.Disabled.Get).Style(style.Dynamic(func() style.Attr {
			tok := tokens.Get()
			t := c.Theme()
			textStyle := style.Of(style.Font(t.Font), style.FontSize(tok.Typography.Body), style.FontWeight(style.Medium))
			w := max(
				c.ShapeText(pixelButtonCopy(c.Locale(), "Action"), textStyle, 0).Width,
				c.ShapeText(pixelButtonCopy(c.Locale(), "Done"), textStyle, 0).Width,
			)
			return style.MinWidth(max(float32(156), w+button.Small.IconSize()+t.Space(1)+2*t.Space(2)+2))
		})).OnClick(d.start)
		bindButtonDeadline(b, d.due, func() {
			d.due.Set(time.Time{})
			d.Done.Set(true)
		})
	})
}

func renderPixelButtonState(d *pixelButtonDemo) {
	d.init()
	c := ui.Current()
	tokens := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(10)).Children(func() {
		renderPixelButtonExample(d)
		ui.Box().Style(
			style.Width(style.Fill), style.MaxWidth(420), style.MinWidth(0),
			style.Align(style.Center), style.Justify(style.Start),
			style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				return style.MinHeight(tok.Typography.Caption * 1.5 * 2)
			}),
		).Children(func() {
			ui.Text(func() string { return d.hint(c.Locale()) }).
				Hidden(d.Disabled).
				Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center), style.LineHeight(1.5)).
				Role(ui.RoleStatus)
		})
	})
}

func renderPixelButtonVariants(d *pixelButtonDemo) {
	c := ui.Current()
	ui.Column().Style(style.Align(style.Start), style.Gap(14)).Children(func() {
		ui.Column().Style(style.Align(style.Start), style.Gap(6)).Children(func() {
			ui.Text(liveText(pixelButtonCopy, "Motion")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10)).Children(func() {
				for _, item := range []struct {
					name   string
					motion pixelbutton.Motion
				}{
					{"Thread", pixelbutton.Thread}, {"Diamond", pixelbutton.Diamond}, {"Stars", pixelbutton.Stars},
				} {
					pixelbutton.Button(liveText(pixelButtonCopy, item.name), pixelbutton.Options{
						Motion: item.motion, Style: button.Style{Size: button.Small},
					}).Disabled(d.Disabled.Get).Style(style.MinWidth(112)).OnClick(func() {})
				}
			})
		})
		ui.Column().Style(style.Align(style.Start), style.Gap(6)).Children(func() {
			ui.Text(liveText(pixelButtonCopy, "Sizes")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.End)).Children(func() {
				for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
					size := size
					pixelbutton.Button(func() string { return pixelButtonSizeWord(c.Locale(), size) }, pixelbutton.Options{
						Style: button.Style{Size: size},
					}).OnClick(func() {})
				}
			})
		})
		ui.Column().Style(style.Align(style.Start), style.Gap(6)).Children(func() {
			ui.Text(liveText(pixelButtonCopy, "Faces")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				pixelbutton.Button(liveText(pixelButtonCopy, "Action"), pixelbutton.Options{
					Icon:  icons.Sparkles,
					Style: button.Style{Size: button.Medium, Variant: button.Primary},
				}).OnClick(func() {})
			})
		})
	})
}

func pixelButtonSizeWord(locale string, size button.Size) string {
	switch size {
	case button.Small:
		return pixelButtonCopy(locale, "Small")
	case button.Large:
		return pixelButtonCopy(locale, "Large")
	default:
		return pixelButtonCopy(locale, "Medium")
	}
}

func (s *State) pixelButtonDetail() documentDetail {
	d := &s.PixelButtons.Form
	if s.Browser.ModuleStageOnly {
		d = &s.PixelButtons.Module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "pixel-button-example",
				Title: pixelButtonCopy(s.locale, "ExampleTitle"),
				Preview: func(_ float32) {
					renderPixelButtonState(d)
				},
				Settings: func() {
					c := ui.Current()
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Long, checkbox.Options{Label: func() string { return pixelButtonCopy(c.Locale(), "LongRun") }})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return pixelButtonCopy(c.Locale(), "ReduceMotion") }})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return pixelButtonCopy(c.Locale(), "Disabled") }})
					})
					ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
						button.Button(liveText(pixelButtonCopy, "Reset"), button.Options{
							Style: button.Style{Size: button.Small, Variant: button.Neutral},
						}).OnClick(d.reset)

						ui.Text(liveText(pixelButtonCopy, "SettingsNote")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
					})
				},
			},
			{
				ID:      "pixel-button-variants",
				Title:   pixelButtonCopy(s.locale, "VariantsTitle"),
				Preview: func(_ float32) { renderPixelButtonVariants(d) },
			},
		},
		Code: compiledExample("PixelButton-01"),
	}
}

func renderPixelButtonPreview() {
	pixelbutton.Button(liveText(pixelButtonCopy, "Action"), pixelbutton.Options{
		Icon:  icons.Sparkles,
		Style: button.Style{Size: button.Small},
	}).Style(style.MinWidth(112)).OnClick(func() {})
}

func pixelButtonCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 741, ID: pixelButtonID, Name: pixelButtonCopy("zh-Hans", "Name"), ShortName: pixelButtonCopy("zh-Hans", "Name"), Purpose: pixelButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Topic: "button", Guide: "button", sourceFile: "button_pixel.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.pixelButtonDetail() }}
}
