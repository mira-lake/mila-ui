// Package spoilerexamples contains canonical, compilable Mila UI spoiler usage examples.
package spoilerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned spoiler visibility states for one record and window.
type Model struct {
	Value spoiler.State
	URL   spoiler.State
}

// Spoiler01 demonstrates grain-textured click-to-reveal spoiler text.
//
//mila:example Spoiler-01
func Spoiler01(model *Model) {
	// Retain model.Value (spoiler.State) per record and window.
	spoiler.Text(&model.Value, "The unopened letter was written by her future self.", spoiler.Options{
		Label:   prop.Str("Story detail"),
		Variant: spoiler.Grain,
		Width:   320,
	})
}

// Spoiler02 demonstrates frosted veil spoiler fields paired with reveal-gated copy buttons.
//
//mila:example Spoiler-02
func Spoiler02(model *Model) {
	// Retain model.Value and model.URL (spoiler.State) on the owning model.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		ui.Column().Key("account").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
			ui.Text("Subscription account").Style(
				theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }),
				style.TextColor(style.Palette.TextMuted),
			)
			ui.Row().Style(style.Width(style.Fill), style.MaxWidth(352), style.MinWidth(0), style.Gap(4), style.Align(style.Start)).Children(func() {
				spoiler.Text(&model.Value, "reader@example.com", spoiler.Options{
					Label:   prop.Str("Subscription account"),
					Variant: spoiler.Veil,
					Width:   320,
				})
				button.CopyButton("Copy account", "reader@example.com", button.CopyButtonOptions{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Small,
						IconOnly: true,
					},
				}).Disabled(func() bool { return !model.Value.Revealed() })
			})
		})
		ui.Column().Key("subscription").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
			ui.Text("Subscription link").Style(
				theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }),
				style.TextColor(style.Palette.TextMuted),
			)
			ui.Row().Style(style.Width(style.Fill), style.MaxWidth(352), style.MinWidth(0), style.Gap(4), style.Align(style.Start)).Children(func() {
				spoiler.Text(&model.URL, "https://example.com/subscription/demo-only", spoiler.Options{
					Label:   prop.Str("Subscription link"),
					Variant: spoiler.Veil,
					Width:   320,
				})
				button.CopyButton("Copy subscription link", "https://example.com/subscription/demo-only", button.CopyButtonOptions{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Small,
						IconOnly: true,
					},
				}).Disabled(func() bool { return !model.URL.Revealed() })
			})
		})
	})
}

// Spoiler03 demonstrates pixel-grid click-to-reveal spoiler text.
//
//mila:example Spoiler-03
func Spoiler03(model *Model) {
	// Retain model.Value (spoiler.State) per record and window.
	spoiler.Text(&model.Value, "The unopened letter was written by her future self.", spoiler.Options{
		Label:   prop.Str("Story detail"),
		Variant: spoiler.Pixel,
		Width:   320,
	})
}
