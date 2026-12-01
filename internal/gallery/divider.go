package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dividerIDs = []string{"divider-single", "divider-double", "divider-filled", "divider-content", "divider-notice", "divider-inset-action"}

type dividerDemo struct {
	Align    string
	Expanded bool
	code     exampleCodeCache[dividerCodeKey]
}

type dividerCodeKey struct {
	Index         int
	Align, Locale string
}

type dividerFamily struct{ Forms, Modules, Previews [6]dividerDemo }

func (f *dividerFamily) demo(index int, preview, module bool) *dividerDemo {
	d := &f.Forms[index]
	if preview {
		d = &f.Previews[index]
	} else if module {
		d = &f.Modules[index]
	}
	if index == 5 && d.Align == "" {
		d.Align = "start"
	}
	return d
}

func dividerCopy(locale, key string) string { return galleryText(locale, "divider"+key) }

func dividerAlign(value string) divider.Alignment {
	switch value {
	case "start":
		return divider.Start
	case "end":
		return divider.End
	default:
		return divider.Center
	}
}

func dividerVariant(index int) divider.Variant {
	if index == 1 {
		return divider.Double
	}
	if index == 2 {
		return divider.Filled
	}
	return divider.Single
}

func renderDivider(c *ui.Context, index int, d *dividerDemo, preview bool) {
	locale := c.Locale()
	ui.Column(c).FillWidth().MaxWidth(640).MinWidth(0).Gap(16).Children(func() {
		activity := func(key, text string) {
			c.Key(key)
			ui.Text(c, dividerCopy(locale, text)).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().Text).LineHeight(1.6)
		}
		if index >= 4 {
			activity("before", "EventBefore")
			c.Key("event")
			divider.Divider(c, dividerEventOptions(c, d, index == 5))
			if index == 4 && d.Expanded {
				c.Key("summary")
				ui.Text(c, dividerCopy(locale, "Summary")).FontSize(theme.TokensOf(c).Typography.Body).
					TextColor(c.Theme().TextMuted).LineHeight(1.7)
			}
			if !preview {
				activity("after", "EventAfter")
			}
			return
		}
		if index == 3 {
			if d.Expanded {
				activity("earlier", "Earlier")
			}
			c.Key("history")
			divider.Divider(c, divider.Options{Align: dividerAlign(d.Align), Content: func() {
				label, icon := "ShowEarlier", icons.ChevronUp()
				if d.Expanded {
					label, icon = "HideEarlier", icons.ChevronDown()
				}
				button.Button(c, dividerCopy(locale, label), button.Options{
					Icon: icon, Style: button.Style{Size: button.Small, Variant: button.Quiet},
				}).Expanded(d.Expanded).OnClick(func() { d.Expanded = !d.Expanded })
			}})
			activity("latest", "Latest")
			if !preview {
				c.Key("unread")
				divider.Divider(c, divider.Options{Align: dividerAlign(d.Align), Content: func() {
					tag.Tag(c, dividerCopy(locale, "Unread"), tag.Options{Tone: tag.TagNeutral, Borderless: true})
				}})
				activity("review", "Review")
			}
			return
		}
		activity("previous", "Previous")
		c.Key("date")
		divider.Divider(c, divider.Options{Variant: dividerVariant(index), Align: dividerAlign(d.Align), Text: dividerCopy(locale, "Today")})
		activity("latest", "Latest")
	})
}

func dividerUsage(index int, d *dividerDemo, locale string) string {
	return d.code.get(dividerCodeKey{index, d.Align, locale}, func() string {
		align := map[divider.Alignment]string{divider.Start: "Start", divider.Center: "Center", divider.End: "End"}[dividerAlign(d.Align)]
		if index >= 4 {
			return dividerEventUsage(index, locale, align)
		}
		if index == 3 {
			return fmt.Sprintf(`// Retain model.Expanded on the window model.
if model.Expanded {
    ui.Text(c, %q)
}
c.Key("history")
divider.Divider(c, divider.Options{
    Align: divider.%s,
    Content: func() {
        label, icon := %q, icons.ChevronUp()
        if model.Expanded {
            label, icon = %q, icons.ChevronDown()
        }
        button.Button(c, label, button.Options{
            Icon: icon,
            Style: button.Style{Size: button.Small, Variant: button.Quiet},
        }).Expanded(model.Expanded).OnClick(func() { model.Expanded = !model.Expanded })
    },
})

divider.Divider(c.Key("unread"), divider.Options{
    Align: divider.%s,
    Content: func() {
        tag.Tag(c, %q, tag.Options{Tone: tag.TagNeutral, Borderless: true})
    },
})`, dividerCopy(locale, "Earlier"), align, dividerCopy(locale, "ShowEarlier"), dividerCopy(locale, "HideEarlier"), align, dividerCopy(locale, "Unread"))
		}
		variant := []string{"Single", "Double", "Filled"}[index]
		return fmt.Sprintf(`divider.Divider(c, divider.Options{
    Variant: divider.%s,
    Align: divider.%s,
    Text: %q,
})`, variant, align, dividerCopy(locale, "Today"))
	})
}

func (s *State) dividerSections(index int) []documentSection {
	d := s.Dividers.demo(index, false, s.Browser.ModuleStageOnly)
	return []documentSection{
		{ID: "usage", Title: dividerCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{
				ID: "usage", Label: dividerCopy(c.Locale(), "Usage"), Code: dividerUsage(index, d, c.Locale()),
				Preview: func() { renderDivider(c, index, d, false) },
				Settings: func() {
					if d.Align == "" {
						d.Align = "center"
					}
					segmented.Segmented(c, &d.Align, []segmented.SegmentOption{
						{ID: "start", Label: dividerCopy(c.Locale(), "Start")},
						{ID: "center", Label: dividerCopy(c.Locale(), "Center")},
						{ID: "end", Label: dividerCopy(c.Locale(), "End")},
					}, segmented.Options{Label: dividerCopy(c.Locale(), "Alignment"), Size: button.Small}).AlignSelf(ui.Start)
				},
			})
		}},
		{ID: "contract", Title: dividerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, dividerCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func dividerCatalogEntry(index int) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(dividerIDs[index], "-", "_")
	return CatalogEntry{
		Index: 722 + index, ID: dividerIDs[index],
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"),
		Purpose:         galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "分隔线", Category: "布局与容器",
		Topic:      "divider",
		sourceFile: "divider.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.dividerSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.dividerSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}

func dividerIndex(id string) int { return slices.Index(dividerIDs, id) }
