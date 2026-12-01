package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const pixelButtonID = "button-pixel"

type pixelButtonDemo struct {
	Busy, Done, Long, ReduceMotion, Disabled bool
	due                                      time.Time
	code                                     exampleCodeCache[string]
}

type pixelButtonFamily struct{ Form, Module pixelButtonDemo }

func pixelButtonCopy(locale, key string) string { return galleryText(locale, "pixelButton"+key) }

func (d *pixelButtonDemo) duration() time.Duration {
	if d.Long {
		return 30 * time.Second
	}
	return 8 * time.Second
}

func (d *pixelButtonDemo) start(c *ui.Context) {
	d.Busy, d.Done = true, false
	d.due = c.Now().Add(d.duration())
}

func (d *pixelButtonDemo) advance(c *ui.Context, visible bool) {
	if !d.Busy || d.due.IsZero() {
		return
	}
	if c.Now().Before(d.due) {
		if visible {
			c.After(d.due.Sub(c.Now()))
		}
		return
	}
	d.Busy, d.Done, d.due = false, true, time.Time{}
}

func (d *pixelButtonDemo) reset() {
	d.Busy, d.Done, d.due = false, false, time.Time{}
}

func (d *pixelButtonDemo) hint(locale string) string {
	switch {
	case d.Disabled:
		return ""
	case d.Busy:
		return pixelButtonCopy(locale, "BusyHint")
	case d.Done:
		return pixelButtonCopy(locale, "DoneHint")
	default:
		return pixelButtonCopy(locale, "ReadyHint")
	}
}

func (d *pixelButtonDemo) source(locale string) string {
	return d.code.get(locale, func() string {
		return fmt.Sprintf(`c.Key("summary")
button.PixelButton(c, %q, button.PixelButtonOptions{
    Icon: icons.Sparkles(), // swap in a check after the host result
    Style: button.Style{
        Size:         button.Small,
        Busy:         running, // the host owns the work
        Disabled:     unavailable,
        ReduceMotion: reduced,
    },
}).MinWidth(156).OnClick(start)`, pixelButtonCopy(locale, "Action"))
	})
}

func renderPixelButtonExample(c *ui.Context, d *pixelButtonDemo) {
	label := pixelButtonCopy(c.Locale(), "Action")
	icon := icons.Sparkles()
	if d.Done {
		label = pixelButtonCopy(c.Locale(), "Done")
		icon = icons.Check()
	}
	c.Key("pixel-action")
	button.PixelButton(c, label, button.PixelButtonOptions{
		Icon: icon,
		Style: button.Style{
			Size:         button.Small,
			Busy:         d.Busy,
			Disabled:     d.Disabled,
			ReduceMotion: d.ReduceMotion,
		},
	}).MinWidth(156).OnClick(func() { d.start(c) })
}

func renderPixelButtonState(c *ui.Context, d *pixelButtonDemo) {
	t := c.Theme()
	ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
		renderPixelButtonExample(c, d)
		if hint := d.hint(c.Locale()); hint != "" {
			// The status sentence is the live region the guide asks hosts to
			// provide; the field itself carries no text.
			ui.Text(c, hint).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).Role(ui.RoleStatus)
		}
	})
}

func renderPixelButtonVariants(c *ui.Context, d *pixelButtonDemo) {
	t := c.Theme()
	ui.Column(c).AlignItems(ui.Center).Gap(14).Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, pixelButtonCopy(c.Locale(), "Motion")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
			ui.Row(c).Wrap().Gap(10).Children(func() {
				for _, item := range []struct {
					name   string
					motion button.PixelMotion
				}{
					{"Thread", button.PixelThread}, {"Diamond", button.PixelDiamond}, {"Stars", button.PixelStars},
				} {
					c.Key(item.name)
					button.PixelButton(c, pixelButtonCopy(c.Locale(), item.name), button.PixelButtonOptions{
						Motion: item.motion, Style: button.Style{Size: button.Small, ReduceMotion: d.ReduceMotion, Disabled: d.Disabled},
					}).MinWidth(112).OnClick(func() {})
				}
			})
		})
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, pixelButtonCopy(c.Locale(), "Sizes")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.End).Children(func() {
				for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
					c.Key(size)
					button.PixelButton(c, pixelButtonSizeWord(c.Locale(), size), button.PixelButtonOptions{
						Style: button.Style{Size: size, ReduceMotion: d.ReduceMotion},
					}).OnClick(func() {})
				}
			})
		})
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, pixelButtonCopy(c.Locale(), "Faces")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				c.Key("primary")
				button.PixelButton(c, pixelButtonCopy(c.Locale(), "Action"), button.PixelButtonOptions{
					Icon:  icons.Sparkles(),
					Style: button.Style{Size: button.Medium, Variant: button.Primary, ReduceMotion: d.ReduceMotion},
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

func (s *State) pixelButtonSections() []documentSection {
	d := &s.PixelButtons.Form
	if s.Browser.ModuleStageOnly {
		d = &s.PixelButtons.Module
	}
	return []documentSection{
		{ID: "pixel-button-example", Title: pixelButtonCopy(s.locale, "ExampleTitle"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, pixelButtonCopy(c.Locale(), "Description")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID: pixelButtonID, Label: pixelButtonCopy(c.Locale(), "Name"),
				Code: d.source(c.Locale()),
				Preview: func() {
					// The detail tree stays mounted when the gallery shows the
					// directory. Reconcile its deadline without waking it there.
					d.advance(c, s.stageActive(c))
					renderPixelButtonState(c, d)
				},
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Long, checkbox.Options{Label: pixelButtonCopy(c.Locale(), "LongRun")})
						checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: pixelButtonCopy(c.Locale(), "ReduceMotion")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: pixelButtonCopy(c.Locale(), "Disabled")})
					})
					ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
						button.Button(c, pixelButtonCopy(c.Locale(), "Reset"), button.Options{
							Style: button.Style{Size: button.Small, Variant: button.Quiet},
						}).OnClick(d.reset)
						ui.Text(c, pixelButtonCopy(c.Locale(), "SettingsNote")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					})
				},
			})
		}},
		{ID: "pixel-button-variants", Title: pixelButtonCopy(s.locale, "VariantsTitle"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, pixelButtonCopy(c.Locale(), "VariantsDescription")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID: "pixel-button-sizes", Label: pixelButtonCopy(c.Locale(), "VariantsTitle"),
				Code: `button.PixelButton(c, label, button.PixelButtonOptions{
    Motion: button.PixelThread, // PixelDiamond or PixelStars
    Icon:  icon,
    Style: button.Style{Size: button.Large}, // Small, Medium or Large
})`,
				Preview: func() { renderPixelButtonVariants(c, d) },
			})
		}},
		{ID: "pixel-button-contract", Title: pixelButtonCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, pixelButtonCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func renderPixelButtonPreview(c *ui.Context) {
	c.Key("pixel")
	button.PixelButton(c, pixelButtonCopy(c.Locale(), "Action"), button.PixelButtonOptions{
		Icon:  icons.Sparkles(),
		Style: button.Style{Size: button.Small},
	}).MinWidth(112).OnClick(func() {})
}

func pixelButtonCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 741, ID: pixelButtonID, Name: pixelButtonCopy("zh-Hans", "Name"), ShortName: pixelButtonCopy("zh-Hans", "Name"), Purpose: pixelButtonCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "按钮", Category: "基础与动作", Topic: "button", sourceFile: "button_pixel.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.pixelButtonSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.pixelButtonSections() }}
}
