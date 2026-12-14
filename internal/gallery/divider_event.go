package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func dividerEventAction(d *dividerDemo, popover bool, open *ui.Signal[bool]) {
	locale := ui.Current().Locale()
	tokens := theme.TokensOf()
	label := func() string {
		if !popover && d.Expanded.Get() {
			return dividerCopy(locale, "HideSummary")
		}
		return dividerCopy(locale, "ViewSummary")
	}
	anchor := button.Button(label, button.Options{
		Style: button.Style{Size: button.Small, Variant: button.Quiet},
	}).Style(paintutil.CaptionSize(tokens), s.FontWeight(400), s.Padding(0, theme.SpaceInline),
		paintutil.SecondaryText(tokens))
	if !popover {
		anchor.Expanded(d.Expanded).OnClick(d.toggle)
		return
	}
	// Retire the open request when scrolling hides the trigger so it stays
	// dismissed when the same trigger comes back into view.
	visible := anchor.InView(ui.InViewOptions{})
	ui.Watch(visible.Get, func(shown, prev bool) {
		if prev && !shown {
			open.Set(false)
		}
	})
	anchor.HasPopup(ui.PopupDialog).Expanded(open).OnClick(toggleFlag(open))
	if open.Peek() {
		anchor.Focus()
	}
	title := dividerCopy(locale, "SummaryTitle")
	surface.PopoverWith(anchor, open, surface.PopoverOptions{Role: ui.RoleDialog, Label: prop.Str(title)}, func() {
		body := paintutil.BodySize(tokens)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Grow(1), body, s.FontWeight(600)).Role(ui.RoleHeading)
			button.IconButton(dividerCopy(locale, "CloseSummary"), icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(setFlag(open, false))
		})
		ui.Text(dividerCopy(locale, "Summary")).Style(body, s.TextColor(s.Palette.TextMuted), s.LineHeight(1.7)).Selectable()
	})
}

func dividerEventOptions(d *dividerDemo, inset bool, align divider.Alignment, open *ui.Signal[bool]) divider.Options {
	c := ui.Current()
	o := divider.Options{Align: align, Inset: inset}
	o.Content = func() {
		icon, text := icons.NotebookPen(), "NoteReady"
		if inset {
			icon, text = icons.History(), "ReviewPoint"
		}
		ui.Icon(icon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true)).AccessHidden(true)
		ui.Text(dividerCopy(c.Locale(), text)).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		if inset {
			ui.Text("· 10:42").Style(s.NoShrink(true))
		} else {
			dividerEventAction(d, false, open)
		}
	}
	if inset {
		o.Actions = func() { dividerEventAction(d, true, open) }
	}
	return o
}

func dividerEventUsage(index int, locale, align string) string {
	if index == 5 {
		return dividerPopoverUsage(locale, align)
	}
	return fmt.Sprintf(`// Retain model.Expanded as a *ui.Signal[bool] on this window.
tokens := theme.TokensOf()
renderSummaryAction := func() {
    label := func() string {
        if !model.Expanded.Get() { return %q }
        return %q
    }
    button.Button(label, button.Options{
        Style: button.Style{Size: button.Small, Variant: button.Quiet},
    }).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
        style.FontWeight(400), style.Padding(0, theme.SpaceInline),
        style.TextColor(func() style.Color { return tokens.Get().Text.Secondary })).
        Expanded(model.Expanded).OnClick(func() { model.Expanded.Set(!model.Expanded.Peek()) })
}

divider.Divider(divider.Options{
    Align: divider.%s,
    Content: func() {
        ui.Icon(icons.NotebookPen()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true)).AccessHidden(true)
        ui.Text(%q).Style(style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
        renderSummaryAction()
    },
})
ui.Show(model.Expanded, func() {
    ui.Text(%q).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Body }),
        style.TextColor(style.Palette.TextMuted), style.LineHeight(1.7))
})`, dividerCopy(locale, "ViewSummary"), dividerCopy(locale, "HideSummary"), align,
		dividerCopy(locale, "NoteReady"), dividerCopy(locale, "Summary"))
}

func dividerPopoverUsage(locale, align string) string {
	return fmt.Sprintf(`tokens := theme.TokensOf()
divider.Divider(divider.Options{
    Align: divider.%s,
    Inset: true,
    Content: func() {
        ui.Icon(icons.History()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true)).AccessHidden(true)
        ui.Text(%q).Style(style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
        ui.Text("· 10:42").Style(style.NoShrink(true))
    },
    Actions: func() {
        anchor := button.Button(%q, button.Options{
            Style: button.Style{Size: button.Small, Variant: button.Quiet},
        }).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
            style.FontWeight(400), style.Padding(0, theme.SpaceInline),
            style.TextColor(func() style.Color { return tokens.Get().Text.Secondary }))
        open := ui.NewSignal(false)
        visible := anchor.InView(ui.InViewOptions{})
        ui.Watch(visible.Get, func(shown, _ bool) {
            if !shown { open.Set(false) }
        })
        anchor.HasPopup(ui.PopupDialog).Expanded(open).OnClick(func() { open.Set(!open.Peek()) })
        title := %q
        surface.PopoverWith(anchor, open, surface.PopoverOptions{Role: ui.RoleDialog, Label: prop.Str(title)}, func() {
            body := style.FontSize(func() float32 { return tokens.Get().Typography.Body })
            ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Center)).Children(func() {
                ui.Text(title).Style(style.Grow(1), body, style.FontWeight(600)).Role(ui.RoleHeading)
                button.IconButton(%q, icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).
                    OnClick(func() { open.Set(false) })
            })
            ui.Text(%q).Style(body, style.TextColor(style.Palette.TextMuted), style.LineHeight(1.7)).Selectable()
        })
    },
})`, align, dividerCopy(locale, "ReviewPoint"), dividerCopy(locale, "ViewSummary"),
		dividerCopy(locale, "SummaryTitle"), dividerCopy(locale, "CloseSummary"),
		dividerCopy(locale, "Summary"))
}
