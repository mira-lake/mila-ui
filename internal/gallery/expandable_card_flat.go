package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func flatCardCopy(locale, key string) string { return galleryText(locale, "flatSection"+key) }

func flatCardTitle(locale string, long bool) string {
	if long {
		return flatCardCopy(locale, "LongTitle")
	}
	return flatCardCopy(locale, "Documents")
}

func flatCardRows(locale string) [][2]string {
	return [][2]string{
		{flatCardCopy(locale, "Checklist"), flatCardCopy(locale, "Ready")},
		{flatCardCopy(locale, "Guidelines"), flatCardCopy(locale, "Draft")},
		{flatCardCopy(locale, "ReleaseNotes"), flatCardCopy(locale, "Updated")},
	}
}

func flatCardCount(value string) {
	ui.Text(value).Style(cardCaption(), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
}

func renderFlatSections(index int, d *expandableCardDemo) {
	c := ui.Current()
	locale := c.Locale()
	// This host supplies the column boundaries; the sections stay unframed.

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(380), s.Gap(0), s.BorderColor(func() s.Color { t := c.Theme(); return t.Border.Mix(t.Surface, .45) }), s.Background(s.Palette.Background), s.BorderWidth(1, 1, 0, 1)).Children(func() {
		card.ExpandableCard(d.Open, card.ExpandableCardOptions{
			Flat: true, Title: func() string { return flatCardTitle(locale, d.Long.Get()) },
			Summary: func() { flatCardCount("3") },
			Actions: func() {
				button.IconButton(flatCardCopy(locale, "Refresh"), icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).
					OnClick(func() { d.Version.Set(d.Version.Peek() + 1) })
			},
		}, func() {
			for _, pair := range flatCardRows(locale) {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
					ui.Icon(icons.FileText()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))

					ui.Text(pair[0]).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13), s.TextColor(func() s.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) }))

					ui.Text(pair[1]).Style(s.Width(64), s.SingleLine(true), s.TextAlign(s.End), cardCaption(), s.TextColor(s.Palette.TextMuted))
				})
			}
		})
		if index == 5 {
			return
		}

		card.ExpandableCard(d.More, card.ExpandableCardOptions{
			Flat: true, Title: prop.Str(flatCardCopy(locale, "Activity")),
			Summary: func() { flatCardCount("2") },
		}, func() {
			for _, text := range []string{flatCardCopy(locale, "Reviewed"), flatCardCopy(locale, "Published")} {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Width(4), s.Height(4), s.NoShrink(true), s.Radius(2), s.Background(s.Palette.TextMuted), s.Margin(7, 0, 0))

					ui.Text(text).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.TextColor(func() s.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) }))
				})
			}
		})

		card.ExpandableCard(d.EmptyOpen, card.ExpandableCardOptions{
			Flat: true, Title: prop.Str(flatCardCopy(locale, "Saved")),
			Summary: func() { flatCardCount("0") },
		}, func() {
			ui.Text(flatCardCopy(locale, "Empty")).Style(cardCaption(), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func flatSectionsSource(index int, d *expandableCardDemo, locale string) string {
	var b strings.Builder
	b.WriteString(`// Keep Open and More initialized to ui.NewSignal(true) on the model.
// EmptyOpen starts at ui.NewSignal(false), Version at ui.NewSignal(1).
c := ui.Current()
caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
muted := style.TextColor(style.Palette.TextMuted)
secondary := style.TextColor(func() style.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) })
count := func(value string) {
    ui.Text(value).Style(caption, style.FontFeatures("tnum"), muted)
}
ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(380), style.Gap(0),
    style.AlignSelf(style.Start), style.BorderWidth(1, 1, 0, 1), style.Background(style.Palette.Background),
    style.BorderColor(func() style.Color { t := c.Theme(); return t.Border.Mix(t.Surface, .45) })).Children(func() {
`)
	fmt.Fprintf(&b, `    card.ExpandableCard(model.Open, card.ExpandableCardOptions{
        Flat: true, Title: prop.Str(%q),
        Summary: func() { count("3") },
        Actions: func() {
            button.IconButton(%q, icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).
                OnClick(func() { model.Version.Set(model.Version.Peek() + 1) })
        },
    }, func() {
        for _, pair := range [][2]string{
`, flatCardTitle(locale, d.Long.Get()), flatCardCopy(locale, "Refresh"))
	for _, pair := range flatCardRows(locale) {
		fmt.Fprintf(&b, "            {%q, %q},\n", pair[0], pair[1])
	}
	b.WriteString(`        } {
            ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Center)).Children(func() {
                ui.Icon(icons.FileText()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), muted)
                ui.Text(pair[0]).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.FontSize(13), secondary)
                ui.Text(pair[1]).Style(style.Width(64), style.SingleLine(true), style.TextAlign(style.End), caption, muted)
            })
        }
    })
`)
	if index == 6 {
		fmt.Fprintf(&b, `    card.ExpandableCard(model.More, card.ExpandableCardOptions{
        Flat: true, Title: prop.Str(%q), Summary: func() { count("2") },
    }, func() {
        for _, text := range []string{%q, %q} {
            ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
                ui.Box().Style(style.Width(4), style.Height(4), style.NoShrink(true), style.Radius(2), style.Margin(7, 0, 0), style.Background(style.Palette.TextMuted))
                ui.Text(text).Style(style.Grow(1), style.MinWidth(0), style.FontSize(13), secondary)
            })
        }
    })
    card.ExpandableCard(model.EmptyOpen, card.ExpandableCardOptions{
        Flat: true, Title: prop.Str(%q), Summary: func() { count("0") },
    }, func() {
        ui.Text(%q).Style(caption, muted)
    })
`, flatCardCopy(locale, "Activity"), flatCardCopy(locale, "Reviewed"), flatCardCopy(locale, "Published"), flatCardCopy(locale, "Saved"), flatCardCopy(locale, "Empty"))
	}
	b.WriteString("})")
	return b.String()
}
