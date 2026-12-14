package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var spoilerIDs = []string{"spoiler-grain", "spoiler-veil", "spoiler-pixel"}

type spoilerDemo struct {
	Value, URL spoiler.State
}

type spoilerFamily struct {
	Details, Modules, Previews [3]spoilerDemo
}

func spoilerIndex(id string) int { return slices.Index(spoilerIDs, id) }

func spoilerCopy(language, key string) string { return galleryText(language, "spoiler"+key) }

const spoilerAccount = "reader@example.com"
const spoilerSubscription = "https://example.com/subscription/demo-only"

func spoilerOptions(index int, language string) spoiler.Options {
	o := spoiler.Options{Label: prop.Str(spoilerCopy(language, "Label")), Width: 320}
	switch index {
	case 1:
		o.Variant = spoiler.Veil
		o.Label = prop.Str(spoilerCopy(language, "Account"))
	case 2:
		o.Variant = spoiler.Pixel
	}
	return o
}

func renderSpoilerField(state *spoiler.State, value, label, copyLabel string) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
		ui.Text(label).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Width(style.Fill), style.MaxWidth(352), style.MinWidth(0), style.Gap(4), style.Align(style.Start)).Children(func() {
			spoiler.Text(state, value, spoiler.Options{Label: prop.Str(label), Variant: spoiler.Veil, Width: 320})

			button.CopyButton(copyLabel, value, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
			}).Disabled(func() bool { return !state.Revealed() })
		})
	})
}

func renderSpoiler(index int, d *spoilerDemo, preview bool) {
	c := ui.Current()
	language := c.Locale()
	ui.Column().Style(style.MaxWidth(360), style.MinWidth(0), style.Gap(16)).Children(func() {
		if index == 1 {
			renderSpoilerField(&d.Value, spoilerAccount, spoilerCopy(language, "Account"), spoilerCopy(language, "Copy"))
			if !preview {
				renderSpoilerField(&d.URL, spoilerSubscription, spoilerCopy(language, "Subscription"), spoilerCopy(language, "CopySubscription"))
			}
		} else {
			spoiler.Text(&d.Value, spoilerCopy(language, "Body"), spoilerOptions(index, language))
		}
		if !preview {
			ui.Text(spoilerCopy(language, "Hint")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
		}
	})
}

var spoilerUsage = sync.OnceValue(func() map[string][3]string {
	result := make(map[string][3]string)
	for _, language := range galleryCatalog.Languages() {
		var forms [3]string
		for index := range forms {
			o := spoilerOptions(index, language)
			if index == 1 {
				var code strings.Builder
				code.WriteString("// model.Value and model.URL are retained spoiler.State fields.\nui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {\n")
				fields := []struct{ key, field, value, label, copy string }{
					{"account", "Value", spoilerAccount, prop.ReadText(o.Label), spoilerCopy(language, "Copy")},
					{"subscription", "URL", spoilerSubscription, spoilerCopy(language, "Subscription"), spoilerCopy(language, "CopySubscription")},
				}
				for _, field := range fields {
					fmt.Fprintf(&code, `    ui.Column().Key(%q).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
        ui.Text(%q).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
        ui.Row().Style(style.Width(style.Fill), style.MaxWidth(352), style.MinWidth(0), style.Gap(4), style.Align(style.Start)).Children(func() {

            spoiler.Text(&model.%s, %q, spoiler.Options{
                Label: prop.Str(%q), Variant: spoiler.Veil, Width: 320,
            })

            button.CopyButton(%q, %q, button.CopyButtonOptions{
                Style: button.Style{
                    Variant: button.Quiet, Size: button.Small, IconOnly: true,
                },
            }).Disabled(func() bool { return !model.%s.Revealed() })
        })
    })
`, field.key, field.label, field.field, field.value, field.label, field.copy, field.value, field.field)
				}
				code.WriteString("})")
				forms[index] = code.String()
				continue
			}
			variantName := "spoiler.Grain"
			if index == 2 {
				variantName = "spoiler.Pixel"
			}
			forms[index] = fmt.Sprintf(`// model.Value is a retained spoiler.State for this record and window.

spoiler.Text(&model.Value, %q, spoiler.Options{
    Label: prop.Str(%q), Variant: %s, Width: 320,
})`, spoilerCopy(language, "Body"), prop.ReadText(o.Label), variantName)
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

func (s *State) spoilerSections(index int) documentDetail {
	d := &s.Spoilers.Details[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Spoilers.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: spoilerCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderSpoiler(index, d, false)
			},
		}},
		Code: spoilerSource(index, s.locale),
	}
}

func spoilerCatalogEntry(index int) CatalogEntry {
	id := spoilerIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	page := 413 + index
	if index == 2 {
		page = 769
	}
	return CatalogEntry{Index: page, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "遮盖文本", Category: "阅读与媒体", Topic: "spoiler", Guide: "spoiler", sourceFile: "spoiler.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.spoilerSections(index) },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.spoilerSections(index), size.ContentWidth)
		},
	}
}
