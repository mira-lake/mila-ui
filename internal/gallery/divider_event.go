package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func dividerEventAction(d *dividerDemo, popover bool, open *ui.Signal[bool]) {
	c := ui.Current()
	label := func() string {
		if !popover && d.Expanded.Get() {
			return dividerCopy(c.Locale(), "HideSummary")
		}
		return dividerCopy(c.Locale(), "ViewSummary")
	}
	if !popover {
		button.Button(label, button.Options{
			Icon: func() *ui.SVG {
				if d.Expanded.Get() {
					return icons.ChevronUp()
				}
				return icons.ChevronDown()
			},
			Style: button.Style{Size: button.Compact, Variant: button.Quiet},
		}).Expanded(d.Expanded).OnClick(d.toggle)
		return
	}
	tokens := theme.TokensOf()
	anchor := button.Button(label, button.Options{
		Style: button.Style{Size: button.Small, Variant: button.Quiet},
	}).Style(paintutil.CaptionSize(tokens), s.FontWeight(400), s.Padding(0, theme.SpaceInline),
		paintutil.SecondaryText(tokens))
	// Retire the open request when scrolling hides the trigger so it stays
	// dismissed when the same trigger comes back into view.
	gate := overlay.TrackAvailability(anchor, nil, nil)
	ui.Watch(func() bool { return gate.Get().InView }, func(shown, prev bool) {
		if prev && !shown {
			open.Set(false)
		}
	})
	anchor.HasPopup(ui.PopupDialog).Expanded(open).OnClick(toggleFlag(open))
	if open.Peek() {
		anchor.Focus()
	}
	title := liveText(dividerCopy, "SummaryTitle")
	surface.PopoverWith(anchor, open, surface.PopoverOptions{Role: ui.RoleDialog, Label: title}, func() {
		body := paintutil.BodySize(tokens)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Grow(1), body, s.FontWeight(600)).Role(ui.RoleHeading)
			button.IconButton(liveText(dividerCopy, "CloseSummary"), icons.X(), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(setFlag(open, false))
		})
		ui.Text(liveText(dividerCopy, "Summary")).Style(body, s.TextColor(s.Palette.TextMuted), s.LineHeight(1.7)).Selectable()
	})
}

func dividerEventOptions(d *dividerDemo, inset bool, align divider.Alignment, open *ui.Signal[bool]) divider.Options {
	o := divider.Options{Align: align, Inset: inset}
	o.Content = func() {
		icon, text := icons.NotebookPen(), "NoteReady"
		if inset {
			icon, text = icons.History(), "ReviewPoint"
		}
		ui.Icon(icon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true)).AccessHidden(true)
		ui.Text(liveText(dividerCopy, text)).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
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
