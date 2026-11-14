package gallery

import (
	"fmt"
	"strings"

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

func flatCardCount(c *ui.Context, value string) {
	ui.Text(c, value).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").
		TextColor(c.Theme().TextMuted).Padding(0, theme.SpaceInline).MinHeight(18).Radius(999).
		Background(c.Theme().Text.Alpha(.06))
}

func renderFlatSections(c *ui.Context, index int, d *expandableCardDemo) {
	locale := c.Locale()
	// This host supplies the column boundaries; the sections stay unframed.
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).Gap(0).AlignSelf(ui.Start).
		BorderWidth(1, 1, 0, 1).BorderColor(c.Theme().Border.Mix(c.Theme().Surface, .45)).
		Background(c.Theme().Background).Children(func() {
		c.Key("documents")
		card.ExpandableCard(c, &d.Open, card.ExpandableCardOptions{
			Flat: true, Title: flatCardTitle(locale, d.Long),
			Summary: func() { flatCardCount(c, "3") },
			Actions: func() {
				button.IconButton(c, flatCardCopy(locale, "Refresh"), icons.RefreshCw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					OnClick(func() { d.Version++ })
			},
		}, func() {
			for i, pair := range flatCardRows(locale) {
				c.Key(i)
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.FileText()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(c.Theme().TextMuted)
					ui.Text(c, pair[0]).Grow(1).MinWidth(0).SingleLine().FontSize(13).TextColor(c.Theme().Text.Mix(c.Theme().TextMuted, .4))
					ui.Text(c, pair[1]).Width(64).SingleLine().TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				})
			}
		})
		if index == 5 {
			return
		}
		c.Key("activity")
		card.ExpandableCard(c, &d.More, card.ExpandableCardOptions{
			Flat: true, Title: flatCardCopy(locale, "Activity"),
			Summary: func() { flatCardCount(c, "2") },
		}, func() {
			for i, text := range []string{flatCardCopy(locale, "Reviewed"), flatCardCopy(locale, "Published")} {
				c.Key(i)
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {
					ui.Box(c).Size(4, 4).Shrink(0).Radius(2).Margin(7, 0, 0).Background(c.Theme().TextMuted)
					ui.Text(c, text).Grow(1).MinWidth(0).FontSize(13).TextColor(c.Theme().Text.Mix(c.Theme().TextMuted, .4))
				})
			}
		})
		c.Key("saved")
		card.ExpandableCard(c, &d.EmptyOpen, card.ExpandableCardOptions{
			Flat: true, Title: flatCardCopy(locale, "Saved"),
			Summary: func() { flatCardCount(c, "0") },
		}, func() {
			ui.Text(c, flatCardCopy(locale, "Empty")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		})
	})
}

func flatSectionsSource(index int, d *expandableCardDemo, locale string) string {
	var b strings.Builder
	b.WriteString("// Initialize model.Open = true and model.Version = 1 once.\n// Keep expansion values with their original object/window.\n")
	if index == 6 {
		b.WriteString("// Initialize model.More = true; model.EmptyOpen starts false.\n")
	}
	b.WriteString("// Count styling belongs to this caller, not to every Summary.\ncount := func(value string) {\n    ui.Text(c, value).FontSize(theme.FontCaption).FontWeight(500).FontFeatures(\"tnum\").TextColor(c.Theme().TextMuted).Padding(0, theme.SpaceInline).MinHeight(18).Radius(999).Background(c.Theme().Text.Alpha(.06))\n}\n")
	b.WriteString("// The host supplies column boundaries; sections stay unframed.\nui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).Gap(0).AlignSelf(ui.Start).BorderWidth(1, 1, 0, 1).BorderColor(c.Theme().Border.Mix(c.Theme().Surface, .45)).Background(c.Theme().Background).Children(func() {\n    c.Key(\"documents\")\n")
	fmt.Fprintf(&b, "    card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{\n        Flat: true, Title: %q,\n        Summary: func() { count(\"3\") },\n", flatCardTitle(locale, d.Long))
	fmt.Fprintf(&b, "        Actions: func() {\n            button.IconButton(c, %q, icons.RefreshCw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).OnClick(func() { model.Version++ })\n        },\n    }, func() {\n", flatCardCopy(locale, "Refresh"))
	b.WriteString("        for i, pair := range [][2]string{\n")
	for _, pair := range flatCardRows(locale) {
		fmt.Fprintf(&b, "            {%q, %q},\n", pair[0], pair[1])
	}
	b.WriteString("        } {\n            c.Key(i)\n            ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {\n                ui.Icon(c, icons.FileText()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(c.Theme().TextMuted)\n                ui.Text(c, pair[0]).Grow(1).MinWidth(0).SingleLine().FontSize(13).TextColor(c.Theme().Text.Mix(c.Theme().TextMuted, .4))\n                ui.Text(c, pair[1]).Width(64).SingleLine().TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n            })\n        }\n    })\n")
	if index == 6 {
		fmt.Fprintf(&b, "    c.Key(\"activity\")\n    card.ExpandableCard(c, &model.More, card.ExpandableCardOptions{\n        Flat: true, Title: %q,\n        Summary: func() { count(\"2\") },\n    }, func() {\n        for i, text := range []string{%q, %q} {\n            c.Key(i)\n            ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {\n                ui.Box(c).Size(4, 4).Shrink(0).Radius(2).Margin(7, 0, 0).Background(c.Theme().TextMuted)\n                ui.Text(c, text).Grow(1).MinWidth(0).FontSize(13).TextColor(c.Theme().Text.Mix(c.Theme().TextMuted, .4))\n            })\n        }\n    })\n", flatCardCopy(locale, "Activity"), flatCardCopy(locale, "Reviewed"), flatCardCopy(locale, "Published"))
		fmt.Fprintf(&b, "    c.Key(\"saved\")\n    card.ExpandableCard(c, &model.EmptyOpen, card.ExpandableCardOptions{\n        Flat: true, Title: %q,\n        Summary: func() { count(\"0\") },\n    }, func() {\n        ui.Text(c, %q).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n    })\n", flatCardCopy(locale, "Saved"), flatCardCopy(locale, "Empty"))
	}
	b.WriteString("})")
	return b.String()
}
