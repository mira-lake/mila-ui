package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var spoilerIDs = []string{"spoiler-grain", "spoiler-veil", "spoiler-account"}

type spoilerDemo struct {
	Value, URL spoiler.State
}

type spoilerFamily struct {
	Details, Previews [3]spoilerDemo
}

func spoilerIndex(id string) int { return slices.Index(spoilerIDs, id) }

func spoilerCopy(language, key string) string { return galleryText(language, "spoiler"+key) }

const spoilerAccount = "reader@example.com"
const spoilerSubscription = "https://example.com/subscription/demo-only"

func spoilerOptions(index int, language string) spoiler.Options {
	o := spoiler.Options{Label: spoilerCopy(language, "Label"), Width: 320}
	if index > 0 {
		o.Variant = spoiler.Veil
	}
	if index == 2 {
		o.Label = spoilerCopy(language, "Account")
	}
	return o
}

func renderSpoilerField(c *ui.Context, state *spoiler.State, value, label, copyLabel string) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		ui.Text(c, label).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		ui.Row(c).FillWidth().MaxWidth(352).MinWidth(0).Gap(4).AlignItems(ui.Start).Children(func() {
			c.Key("value")
			spoiler.Text(c, state, value, spoiler.Options{Label: label, Variant: spoiler.Veil, Width: 320})
			c.Key("copy")
			button.CopyButton(c, copyLabel, value, button.CopyButtonOptions{
				Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, Disabled: !state.Revealed},
			})
		})
	})
}

func renderSpoiler(c *ui.Context, index int, d *spoilerDemo, preview bool) {
	language := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		if index == 2 {
			c.Key("account")
			renderSpoilerField(c, &d.Value, spoilerAccount, spoilerCopy(language, "Account"), spoilerCopy(language, "Copy"))
			if !preview {
				c.Key("subscription")
				renderSpoilerField(c, &d.URL, spoilerSubscription, spoilerCopy(language, "Subscription"), spoilerCopy(language, "CopySubscription"))
			}
		} else {
			c.Key("value")
			spoiler.Text(c, &d.Value, spoilerCopy(language, "Body"), spoilerOptions(index, language))
		}
		if !preview {
			ui.Text(c, spoilerCopy(language, "Hint")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).LineHeight(1.6)
		}
	})
}

var spoilerUsage = sync.OnceValue(func() map[string][3]string {
	result := make(map[string][3]string)
	for _, language := range galleryCatalog.Languages() {
		var forms [3]string
		for index := range forms {
			o := spoilerOptions(index, language)
			variant := "Grain"
			if o.Variant == spoiler.Veil {
				variant = "Veil"
			}
			value := spoilerCopy(language, "Body")
			if index == 2 {
				value = spoilerAccount
			}
			forms[index] = fmt.Sprintf(`// model.Value is a retained spoiler.State for this record and window.
c.Key("value")
spoiler.Text(c, &model.Value, %q, spoiler.Options{
    Label: %q, Variant: spoiler.%s, Width: 320,
})`, value, o.Label, variant)
			if index == 2 {
				var code strings.Builder
				code.WriteString("// model.Value and model.URL are retained spoiler.State fields.\nui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {\n")
				fields := []struct{ key, field, value, label, copy string }{
					{"account", "Value", spoilerAccount, o.Label, spoilerCopy(language, "Copy")},
					{"subscription", "URL", spoilerSubscription, spoilerCopy(language, "Subscription"), spoilerCopy(language, "CopySubscription")},
				}
				for _, field := range fields {
					fmt.Fprintf(&code, `    c.Key(%q)
    ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
        ui.Text(c, %q).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
        ui.Row(c).FillWidth().MaxWidth(352).MinWidth(0).Gap(4).AlignItems(ui.Start).Children(func() {
            c.Key("value")
            spoiler.Text(c, &model.%s, %q, spoiler.Options{
                Label: %q, Variant: spoiler.Veil, Width: 320,
            })
            c.Key("copy")
            button.CopyButton(c, %q, %q, button.CopyButtonOptions{
                Style: button.ButtonStyle{
                    Variant: button.Quiet, Size: button.Small, IconOnly: true,
                    Disabled: !model.%s.Revealed,
                },
            })
        })
    })
`, field.key, field.label, field.field, field.value, field.label, field.copy, field.value, field.field)
				}
				code.WriteString("})")
				forms[index] = code.String()
			}
		}
		result[language] = forms
	}
	return result
})

func spoilerSource(index int, language string) string {
	forms, ok := spoilerUsage()[language]
	if !ok {
		forms = spoilerUsage()["zh-Hans"]
	}
	return forms[index]
}

func (s *State) spoilerSections(index int) []documentSection {
	return []documentSection{
		{ID: "usage", Title: spoilerCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{
				ID: spoilerIDs[index], Label: spoilerCopy(c.Locale(), "Usage"), Code: spoilerSource(index, c.Locale()),
				Preview: func() { renderSpoiler(c, index, &s.Spoilers.Details[index], false) },
			})
		}},
		{ID: "contract", Title: spoilerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, spoilerCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func spoilerCatalogEntry(index int) CatalogEntry {
	id := spoilerIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 395 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "遮盖文本", Category: "阅读与媒体", Doc: "docs/components/spoiler.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.spoilerSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.spoilerSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}
