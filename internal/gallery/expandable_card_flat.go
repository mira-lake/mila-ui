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

func renderFlatSections(c *ui.Context, index int, d *expandableCardDemo) {
	locale := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).Gap(0).AlignSelf(ui.Start).Children(func() {
		c.Key("documents")
		card.ExpandableCard(c, &d.Open, card.ExpandableCardOptions{
			Flat: true, Title: flatCardTitle(locale, d.Long),
			Summary: func() {
				ui.Text(c, "3").FontSize(theme.FontCaption).FontFeatures("tnum").
					Padding(0, theme.SpaceMicro).Radius(c.Theme().Radius).Background(c.Theme().Surface)
			},
			Actions: func() {
				button.IconButton(c, flatCardCopy(locale, "Refresh"), icons.RefreshCw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					OnClick(func() { d.Version++ })
			},
		}, func() {
			for i, pair := range flatCardRows(locale) {
				c.Key(i)
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
					ui.Text(c, pair[0]).Grow(1).MinWidth(0).SingleLine().FontSize(theme.FontBody)
					ui.Text(c, pair[1]).Width(64).SingleLine().TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				})
			}
			ui.Text(c, fmt.Sprintf(flatCardCopy(locale, "Revision"), d.Version)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		})
		if index == 5 {
			return
		}
		c.Key("activity")
		card.ExpandableCard(c, &d.More, card.ExpandableCardOptions{
			Flat: true, Title: flatCardCopy(locale, "Activity"),
			Summary: func() { ui.Text(c, "2").FontSize(theme.FontCaption).FontFeatures("tnum") },
		}, func() {
			ui.Text(c, flatCardCopy(locale, "Reviewed")).FontSize(theme.FontBody)
			ui.Text(c, flatCardCopy(locale, "Published")).FontSize(theme.FontBody)
		})
		c.Key("saved")
		card.ExpandableCard(c, &d.EmptyOpen, card.ExpandableCardOptions{
			Flat: true, Title: flatCardCopy(locale, "Saved"),
			Summary: func() { ui.Text(c, "0").FontSize(theme.FontCaption).FontFeatures("tnum") },
		}, func() {
			ui.Text(c, flatCardCopy(locale, "Empty")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		})
	})
}

func flatSectionsSource(index int, d *expandableCardDemo, locale string) string {
	var b strings.Builder
	b.WriteString("// Keep each open value with its original object/window.\nui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).Gap(0).AlignSelf(ui.Start).Children(func() {\n    c.Key(\"documents\")\n")
	fmt.Fprintf(&b, "    card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{\n        Flat: true, Title: %q,\n", flatCardTitle(locale, d.Long))
	b.WriteString("        Summary: func() {\n            ui.Text(c, \"3\").FontSize(theme.FontCaption).FontFeatures(\"tnum\").Padding(0, theme.SpaceMicro).Radius(c.Theme().Radius).Background(c.Theme().Surface)\n        },\n")
	fmt.Fprintf(&b, "        Actions: func() {\n            button.IconButton(c, %q, icons.RefreshCw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).OnClick(func() { model.Version++ })\n        },\n    }, func() {\n", flatCardCopy(locale, "Refresh"))
	b.WriteString("        // Initialize model.Version to 1. Refresh changes local example data.\n        for i, pair := range [][2]string{\n")
	for _, pair := range flatCardRows(locale) {
		fmt.Fprintf(&b, "            {%q, %q},\n", pair[0], pair[1])
	}
	b.WriteString("        } {\n            c.Key(i)\n            ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {\n                ui.Text(c, pair[0]).Grow(1).MinWidth(0).SingleLine().FontSize(theme.FontBody)\n                ui.Text(c, pair[1]).Width(64).SingleLine().TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n            })\n        }\n")
	fmt.Fprintf(&b, "        ui.Text(c, fmt.Sprintf(%q, model.Version)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n    })\n", flatCardCopy(locale, "Revision"))
	if index == 6 {
		fmt.Fprintf(&b, "    c.Key(\"activity\")\n    card.ExpandableCard(c, &model.More, card.ExpandableCardOptions{\n        Flat: true, Title: %q,\n        Summary: func() { ui.Text(c, \"2\").FontSize(theme.FontCaption).FontFeatures(\"tnum\") },\n    }, func() {\n        ui.Text(c, %q).FontSize(theme.FontBody)\n        ui.Text(c, %q).FontSize(theme.FontBody)\n    })\n", flatCardCopy(locale, "Activity"), flatCardCopy(locale, "Reviewed"), flatCardCopy(locale, "Published"))
		fmt.Fprintf(&b, "    c.Key(\"saved\")\n    card.ExpandableCard(c, &model.EmptyOpen, card.ExpandableCardOptions{\n        Flat: true, Title: %q,\n        Summary: func() { ui.Text(c, \"0\").FontSize(theme.FontCaption).FontFeatures(\"tnum\") },\n    }, func() {\n        ui.Text(c, %q).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n    })\n", flatCardCopy(locale, "Saved"), flatCardCopy(locale, "Empty"))
	}
	b.WriteString("})")
	return b.String()
}
