package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	// This host supplies the column boundaries; the sections stay unframed.

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(380), s.Gap(0), s.BorderColor(func() s.Color { t := c.Theme(); return t.Border.Mix(t.Surface, .45) }), s.Background(s.Palette.Background), s.BorderWidth(1, 1, 0, 1)).Children(func() {
		card.ExpandableCard(d.Open, card.ExpandableCardOptions{
			Flat: true, Title: func() string { return flatCardTitle(c.Locale(), d.Long.Get()) },
			Summary: func() { flatCardCount("3") },
			Actions: func() {
				button.IconButton(liveText(flatCardCopy, "Refresh"), icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).
					OnClick(func() { d.Version.Set(d.Version.Peek() + 1) })
			},
		}, func() {
			for i := 0; i < 3; i++ {
				i := i
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
					ui.Icon(icons.FileText()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))

					ui.Text(func() string { return flatCardRows(c.Locale())[i][0] }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13), s.TextColor(func() s.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) }))

					ui.Text(func() string { return flatCardRows(c.Locale())[i][1] }).Style(s.Width(64), s.SingleLine(true), s.TextAlign(s.End), cardCaption(), s.TextColor(s.Palette.TextMuted))
				})
			}
		})
		if index == 5 {
			return
		}

		card.ExpandableCard(d.More, card.ExpandableCardOptions{
			Flat: true, Title: liveText(flatCardCopy, "Activity"),
			Summary: func() { flatCardCount("2") },
		}, func() {
			for _, key := range []string{"Reviewed", "Published"} {
				key := key
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Width(4), s.Height(4), s.NoShrink(true), s.Radius(2), s.Background(s.Palette.TextMuted), s.Margin(7, 0, 0))

					ui.Text(liveText(flatCardCopy, key)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.TextColor(func() s.Color { t := c.Theme(); return t.Text.Mix(t.TextMuted, .4) }))
				})
			}
		})

		card.ExpandableCard(d.EmptyOpen, card.ExpandableCardOptions{
			Flat: true, Title: liveText(flatCardCopy, "Saved"),
			Summary: func() { flatCardCount("0") },
		}, func() {
			ui.Text(liveText(flatCardCopy, "Empty")).Style(cardCaption(), s.TextColor(s.Palette.TextMuted))
		})
	})
}
