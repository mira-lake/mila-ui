package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func dividerEventAction(c *ui.Context, d *dividerDemo) {
	label := "ViewSummary"
	if d.Expanded {
		label = "HideSummary"
	}
	button.Button(c.Key("summary-action"), dividerCopy(c.Locale(), label), button.ButtonOptions{
		Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet},
	}).FontSize(theme.FontCaption).FontWeight(400).Padding(0, theme.SpaceInline).
		TextColor(theme.Colors(c.Theme().Dark).Secondary).
		OnClick(func() { d.Expanded = !d.Expanded })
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
			dividerEventAction(c, d)
		}
	}
	if inset {
		o.Action = func() { dividerEventAction(c, d) }
	}
	return o
}

func dividerEventUsage(index int, locale, align string) string {
	content := fmt.Sprintf(`    Content: func() {
        ui.Icon(c, icons.NotebookPen()).Size(14, 14).Shrink(0).AccessHidden(true)
        ui.Text(c, %q).MinWidth(0).SingleLine().Ellipsis("…")
        renderSummaryAction()
    },`, dividerCopy(locale, "NoteReady"))
	inset := ""
	if index == 5 {
		inset = "\n    Inset: true,"
		content = fmt.Sprintf(`    Content: func() {
        ui.Icon(c, icons.History()).Size(14, 14).Shrink(0).AccessHidden(true)
        ui.Text(c, %q).MinWidth(0).SingleLine().Ellipsis("…")
        ui.Text(c, "· 10:42").Shrink(0)
    },
    Action: renderSummaryAction,`, dividerCopy(locale, "ReviewPoint"))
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
    Align: divider.%s,%s
%s
})
if model.Expanded {
    ui.Text(c, %q).FontSize(theme.FontBody).
        TextColor(c.Theme().TextMuted).LineHeight(1.7)
}`, dividerCopy(locale, "ViewSummary"), dividerCopy(locale, "HideSummary"), align, inset, content, dividerCopy(locale, "Summary"))
}
