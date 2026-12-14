package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const pixelButtonID = "button-pixel"

type pixelButtonCodeKey struct {
	locale                  string
	long, disabled, reduced bool
}

type pixelButtonDemo struct {
	Done, Long, ReduceMotion, Disabled *ui.Signal[bool]
	due                                *ui.Signal[time.Time]
	code                               exampleCodeCache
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

func (d *pixelButtonDemo) source(locale string) string {
	key := pixelButtonCodeKey{locale, d.Long.Get(), d.Disabled.Get(), d.ReduceMotion.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, fmt.Sprintf(`// The host owns the job and its result. This example simulates %s of work.
unavailable := ui.NewSignal(%t)
reduced := ui.NewSignal(%t)
theme.WithReducedMotion(reduced, func() {
    button.PixelButton(func() string {
        if done.Get() { return %q }
        return %q
    }, button.PixelButtonOptions{
        Icon: func() *ui.SVG {
            if done.Get() { return icons.Check() }
            return icons.Sparkles()
        },
        Style: button.Style{
            Size: button.Small,
            Busy: running.Get,
        },
    }).Disabled(unavailable.Get).Style(style.MinWidth(156)).OnClick(start)
})`, d.duration(), key.disabled, key.reduced, pixelButtonCopy(locale, "Done"), pixelButtonCopy(locale, "Action")))
}

func renderPixelButtonExample(d *pixelButtonDemo) {
	c := ui.Current()
	theme.WithReducedMotion(d.ReduceMotion, func() {
		b := button.PixelButton(func() string {
			if d.Done.Get() {
				return pixelButtonCopy(c.Locale(), "Done")
			}
			return pixelButtonCopy(c.Locale(), "Action")
		}, button.PixelButtonOptions{
			Icon: func() *ui.SVG {
				if d.Done.Get() {
					return icons.Check()
				}
				return icons.Sparkles()
			},
			Style: button.Style{Size: button.Small, Busy: d.busy},
		}).Disabled(d.Disabled.Get).Style(style.MinWidth(156)).OnClick(d.start)
		bindButtonDeadline(b, d.due, func() {
			d.due.Set(time.Time{})
			d.Done.Set(true)
		})
	})
}

func renderPixelButtonState(d *pixelButtonDemo) {
	d.init()
	c := ui.Current()
	ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
		renderPixelButtonExample(d)
		ui.Text(func() string { return d.hint(c.Locale()) }).Hidden(d.Disabled).Style(style.Grow(1), style.MinWidth(0), buttonCaptionSize(), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
	})
}

func renderPixelButtonVariants(d *pixelButtonDemo) {
	c := ui.Current()
	ui.Column().Style(style.Align(style.Start), style.Gap(14)).Children(func() {
		ui.Column().Style(style.Align(style.Start), style.Gap(6)).Children(func() {
			ui.Text(pixelButtonCopy(c.Locale(), "Motion")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10)).Children(func() {
				for _, item := range []struct {
					name   string
					motion button.PixelMotion
				}{
					{"Thread", button.PixelThread}, {"Diamond", button.PixelDiamond}, {"Stars", button.PixelStars},
				} {
					button.PixelButton(pixelButtonCopy(c.Locale(), item.name), button.PixelButtonOptions{
						Motion: item.motion, Style: button.Style{Size: button.Small},
					}).Disabled(d.Disabled.Get).Style(style.MinWidth(112)).OnClick(func() {})
				}
			})
		})
		ui.Column().Style(style.Align(style.Start), style.Gap(6)).Children(func() {
			ui.Text(pixelButtonCopy(c.Locale(), "Sizes")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.End)).Children(func() {
				for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
					button.PixelButton(pixelButtonSizeWord(c.Locale(), size), button.PixelButtonOptions{
						Style: button.Style{Size: size},
					}).OnClick(func() {})
				}
			})
		})
		ui.Column().Style(style.Align(style.Start), style.Gap(6)).Children(func() {
			ui.Text(pixelButtonCopy(c.Locale(), "Faces")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				button.PixelButton(pixelButtonCopy(c.Locale(), "Action"), button.PixelButtonOptions{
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
	locale := s.locale
	build := func() string {
		return "// Primary pixel field action\n" + d.source(locale) + "\n\n// Motion and size variants\n" + `button.PixelButton(label, button.PixelButtonOptions{
    Motion: button.PixelThread, // PixelDiamond or PixelStars
    Icon:   icon,
    Style:  button.Style{Size: button.Large}, // Small, Medium or Large
})`
	}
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
						button.Button(pixelButtonCopy(c.Locale(), "Reset"), button.Options{
							Style: button.Style{Size: button.Small, Variant: button.Neutral},
						}).OnClick(d.reset)

						ui.Text(pixelButtonCopy(c.Locale(), "SettingsNote")).Style(buttonCaptionSize(), style.TextColor(style.Palette.TextMuted))
					})
				},
			},
			{
				ID:      "pixel-button-variants",
				Title:   pixelButtonCopy(s.locale, "VariantsTitle"),
				Preview: func(_ float32) { renderPixelButtonVariants(d) },
			},
		},
		BuildCode: build,
	}
}

func renderPixelButtonPreview() {
	c := ui.Current()
	button.PixelButton(pixelButtonCopy(c.Locale(), "Action"), button.PixelButtonOptions{
		Icon:  icons.Sparkles,
		Style: button.Style{Size: button.Small},
	}).Style(style.MinWidth(112)).OnClick(func() {})
}

func pixelButtonCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 741, ID: pixelButtonID, Name: pixelButtonCopy("zh-Hans", "Name"), ShortName: pixelButtonCopy("zh-Hans", "Name"), Purpose: pixelButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Topic: "button", Guide: "button", sourceFile: "button_pixel.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.pixelButtonDetail(), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.pixelButtonDetail() }}
}
