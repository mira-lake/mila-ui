package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var spoilerIDs = []string{"spoiler-grain", "spoiler-veil", "spoiler-pixel"}
var spoilerCodes = []string{"Spoiler-01", "Spoiler-02", "Spoiler-03"}

type spoilerDemo struct {
	Value, URL spoiler.State
}

type spoilerFamily struct {
	Details, Modules, Previews [3]spoilerDemo
}

func spoilerIndex(id string) int { return stringIndex(spoilerIDs, id) }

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
			ui.Text(func() string {
				if index != 0 {
					return spoilerCopy(language, "Hint")
				}
				if d.Value.Revealed() {
					return spoilerCopy(language, "HideHint")
				}
				return spoilerCopy(language, "RevealHint")
			}).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
		}
	})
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
		Code: compiledExample(spoilerCodes[index]),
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
	}
}
