// Package dividerexamples contains canonical, compilable Mila UI divider usage examples.
package dividerexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for interactive divider examples.
type Model struct {
	Expanded *ui.Signal[bool]
}

// Divider01 demonstrates a single hairline divider with centered text.
//
//mila:example Divider-01
func Divider01() {
	divider.Divider(divider.Options{
		Variant: divider.Single,
		Align:   divider.Center,
		Text:    prop.Str("Today"),
	})
}

// Divider02 demonstrates a double-line divider with centered text.
//
//mila:example Divider-02
func Divider02() {
	divider.Divider(divider.Options{
		Variant: divider.Double,
		Align:   divider.Center,
		Text:    prop.Str("Today"),
	})
}

// Divider03 demonstrates a filled band divider with centered text.
//
//mila:example Divider-03
func Divider03() {
	divider.Divider(divider.Options{
		Variant: divider.Filled,
		Align:   divider.Center,
		Text:    prop.Str("Today"),
	})
}

// Divider04 demonstrates dividers embedding interactive controls and compact tags.
//
//mila:example Divider-04
func Divider04(model *Model) {
	// Keep model.Expanded as a *ui.Signal[bool] for this window.
	divider.Divider(divider.Options{
		Align: divider.Center,
		Content: func() {
			label := func() string {
				if !model.Expanded.Get() {
					return "Show earlier activity"
				}
				return "Hide earlier activity"
			}
			button.Button(label, button.Options{
				Icon: func() *ui.SVG {
					if model.Expanded.Get() {
						return icons.ChevronDown()
					}
					return icons.ChevronUp()
				},
				Style: button.Style{Size: button.Small, Variant: button.Quiet},
			}).Expanded(model.Expanded).OnClick(func() {
				model.Expanded.Set(!model.Expanded.Peek())
			})
		},
	})
	ui.Show(model.Expanded, func() {
		ui.Text("09:18 · Feedback from the previous review collected.")
	})

	divider.Divider(divider.Options{
		Align: divider.Center,
		Content: func() {
			tag.Tag("3 unread", tag.Options{
				Tone: func() tag.Tone { return tag.Brand },
				Size: tag.Micro,
				Pill: true,
				Dot:  true,
			})
		},
	})
}

// Divider05 demonstrates an event divider that toggles an inline summary below the rule.
//
//mila:example Divider-05
func Divider05(model *Model) {
	// Retain model.Expanded as a *ui.Signal[bool] on this window.
	tokens := theme.TokensOf()
	renderSummaryAction := func() {
		label := func() string {
			if !model.Expanded.Get() {
				return "View summary"
			}
			return "Hide summary"
		}
		button.Button(label, button.Options{
			Style: button.Style{Size: button.Small, Variant: button.Quiet},
		}).Style(
			style.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
			style.FontWeight(400),
			style.Padding(0, theme.SpaceInline),
			style.TextColor(func() style.Color { return tokens.Get().Text.Secondary }),
		).Expanded(model.Expanded).OnClick(func() {
			model.Expanded.Set(!model.Expanded.Peek())
		})
	}

	divider.Divider(divider.Options{
		Align: divider.Center,
		Content: func() {
			ui.Icon(icons.NotebookPen()).Style(
				style.Width(theme.IconSmall),
				style.Height(theme.IconSmall),
				style.NoShrink(true),
			).AccessHidden(true)
			ui.Text("Review notes collected").Style(
				style.MinWidth(0),
				style.SingleLine(true),
				style.Ellipsis("…"),
			)
			renderSummaryAction()
		},
	})
	ui.Show(model.Expanded, func() {
		ui.Text("Align list labels, anchor frequent entries, and quiet secondary actions.").Style(
			style.FontSize(func() float32 { return tokens.Get().Typography.Body }),
			style.TextColor(style.Palette.TextMuted),
			style.LineHeight(1.7),
		)
	})
}

// Divider06 demonstrates an inset divider with a trailing summary popover action.
//
//mila:example Divider-06
func Divider06() {
	tokens := theme.TokensOf()
	divider.Divider(divider.Options{
		Align: divider.Start,
		Inset: true,
		Content: func() {
			ui.Icon(icons.History()).Style(
				style.Width(theme.IconSmall),
				style.Height(theme.IconSmall),
				style.NoShrink(true),
			).AccessHidden(true)
			ui.Text("Review point").Style(
				style.MinWidth(0),
				style.SingleLine(true),
				style.Ellipsis("…"),
			)
			ui.Text("· 10:42").Style(style.NoShrink(true))
		},
		Actions: func() {
			anchor := button.Button("View summary", button.Options{
				Style: button.Style{Size: button.Small, Variant: button.Quiet},
			}).Style(
				style.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
				style.FontWeight(400),
				style.Padding(0, theme.SpaceInline),
				style.TextColor(func() style.Color { return tokens.Get().Text.Secondary }),
			)
			open := ui.NewSignal(false)
			visible := anchor.InView(ui.InViewOptions{})
			ui.Watch(visible.Get, func(shown, _ bool) {
				if !shown {
					open.Set(false)
				}
			})
			anchor.HasPopup(ui.PopupDialog).Expanded(open).OnClick(func() {
				open.Set(!open.Peek())
			})
			title := "Review summary"
			surface.PopoverWith(anchor, open, surface.PopoverOptions{
				Role:  ui.RoleDialog,
				Label: prop.Str(title),
			}, func() {
				body := style.FontSize(func() float32 { return tokens.Get().Typography.Body })
				ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Center)).Children(func() {
					ui.Text(title).Style(style.Grow(1), body, style.FontWeight(600)).Role(ui.RoleHeading)
					button.IconButton("Close summary", icons.X(), button.Style{
						Size:    button.Small,
						Variant: button.Quiet,
					}).OnClick(func() { open.Set(false) })
				})
				ui.Text("Align list labels, anchor frequent entries, and quiet secondary actions.").Style(
					body,
					style.TextColor(style.Palette.TextMuted),
					style.LineHeight(1.7),
				).Selectable()
			})
		},
	})
}
