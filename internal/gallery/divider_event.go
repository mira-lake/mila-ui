package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func dividerEventAction(c *ui.Context, d *dividerDemo, popover bool) {
	label := "ViewSummary"
	if !popover && d.Expanded {
		label = "HideSummary"
	}
	anchor := button.Button(c.Key("summary-action"), dividerCopy(c.Locale(), label), button.ButtonOptions{
		Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet},
	}).FontSize(theme.FontCaption).FontWeight(400).Padding(0, theme.SpaceInline).
		TextColor(theme.Colors(c.Theme().Dark).Secondary).
		OnClick(func() {
			if popover {
				d.SummaryOpen = !d.SummaryOpen
			} else {
				d.Expanded = !d.Expanded
			}
		})
	if popover {
		anchor.HasPopup(ui.PopupDialog).Expanded(d.SummaryOpen)
		surface.Popover(c.Key(anchor.ID()), anchor, &d.SummaryOpen, func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, dividerCopy(c.Locale(), "SummaryTitle")).Grow(1).
					FontSize(theme.FontBody).FontWeight(600).Role(ui.RoleHeading)
				button.StyleButton(c, ui.Button(c.Key("summary-close"), ""), button.ButtonStyle{
					Size: button.Small, Variant: button.Quiet, IconOnly: true,
				}).Label(dividerCopy(c.Locale(), "CloseSummary")).Children(func() {
					ui.Icon(c, icons.X()).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
				}).OnClick(func() { d.SummaryOpen = false })
			})
			ui.Text(c, dividerCopy(c.Locale(), "Summary")).FontSize(theme.FontBody).
				TextColor(c.Theme().TextMuted).LineHeight(1.7).Selectable()
		}).Role(ui.RoleDialog).Label(dividerCopy(c.Locale(), "SummaryTitle"))
	}
}

func dividerEventOptions(c *ui.Context, d *dividerDemo, inset bool) divider.Options {
	o := divider.Options{Align: dividerAlign(d.Align), Inset: inset}
	o.Content = func() {
		icon, text := icons.NotebookPen(), "NoteReady"
		if inset {
			icon, text = icons.History(), "ReviewPoint"
		}
		ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		ui.Text(c, dividerCopy(c.Locale(), text)).MinWidth(0).SingleLine().Ellipsis("…")
		if inset {
			ui.Text(c, "· 10:42").Shrink(0)
		} else {
			dividerEventAction(c, d, false)
		}
	}
	if inset {
		o.Action = func() { dividerEventAction(c, d, true) }
	}
	return o
}

func dividerEventUsage(index int, locale, align string) string {
	if index == 5 {
		return dividerPopoverUsage(locale, align)
	}
	return fmt.Sprintf(`// Retain model.Expanded on this window's model.
renderSummaryAction := func() {
    label := %q
    if model.Expanded { label = %q }
    button.Button(c.Key("summary-action"), label, button.ButtonOptions{
        Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet},
    }).FontSize(theme.FontCaption).FontWeight(400).Padding(0, theme.SpaceInline).
        TextColor(theme.Colors(c.Theme().Dark).Secondary).
        OnClick(func() { model.Expanded = !model.Expanded })
}

divider.Divider(c.Key("event"), divider.Options{
    Align: divider.%s,
    Content: func() {
        ui.Icon(c, icons.NotebookPen()).Size(14, 14).Shrink(0).AccessHidden(true)
        ui.Text(c, %q).MinWidth(0).SingleLine().Ellipsis("…")
        renderSummaryAction()
    },
})
if model.Expanded {
    ui.Text(c, %q).FontSize(theme.FontBody).
        TextColor(c.Theme().TextMuted).LineHeight(1.7)
}`, dividerCopy(locale, "ViewSummary"), dividerCopy(locale, "HideSummary"), align,
		dividerCopy(locale, "NoteReady"), dividerCopy(locale, "Summary"))
}

func dividerPopoverUsage(locale, align string) string {
	return fmt.Sprintf(`// Retain model.SummaryOpen on this window's model.
divider.Divider(c.Key("event"), divider.Options{
    Align: divider.%s,
    Inset: true,
    Content: func() {
        ui.Icon(c, icons.History()).Size(14, 14).Shrink(0).AccessHidden(true)
        ui.Text(c, %q).MinWidth(0).SingleLine().Ellipsis("…")
        ui.Text(c, "· 10:42").Shrink(0)
    },
    Action: func() {
        anchor := button.Button(c.Key("summary-action"), %q, button.ButtonOptions{
            Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet},
        }).FontSize(theme.FontCaption).FontWeight(400).Padding(0, theme.SpaceInline).
            TextColor(theme.Colors(c.Theme().Dark).Secondary).
            OnClick(func() { model.SummaryOpen = !model.SummaryOpen })
        anchor.HasPopup(ui.PopupDialog).Expanded(model.SummaryOpen)
        surface.Popover(c.Key(anchor.ID()), anchor, &model.SummaryOpen, func() {
            ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
                ui.Text(c, %q).Grow(1).FontSize(theme.FontBody).
                    FontWeight(600).Role(ui.RoleHeading)
                button.StyleButton(c, ui.Button(c.Key("summary-close"), ""), button.ButtonStyle{
                    Size: button.Small, Variant: button.Quiet, IconOnly: true,
                }).Label(%q).Children(func() {
                    ui.Icon(c, icons.X()).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
                }).OnClick(func() { model.SummaryOpen = false })
            })
            ui.Text(c, %q).FontSize(theme.FontBody).
                TextColor(c.Theme().TextMuted).LineHeight(1.7).Selectable()
        }).Role(ui.RoleDialog).Label(%q)
    },
})`, align, dividerCopy(locale, "ReviewPoint"), dividerCopy(locale, "ViewSummary"),
		dividerCopy(locale, "SummaryTitle"), dividerCopy(locale, "CloseSummary"),
		dividerCopy(locale, "Summary"), dividerCopy(locale, "SummaryTitle"))
}
