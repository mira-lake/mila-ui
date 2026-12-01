package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var speechBubbleIDs = []string{"speech-bubble-user", "speech-bubble-placement", "speech-bubble-long"}

const speechBubblePlacementWidth float32 = 400

var speechBubblePlacements = [...]struct {
	alignment       speechbubble.Alignment
	symbol, textKey string
}{
	{speechbubble.Start, "Start", "StartBody"},
	{speechbubble.Center, "Center", "CenterBody"},
	{speechbubble.End, "End", "ShortBody"},
}

func speechBubbleIndex(id string) int { return slices.Index(speechBubbleIDs, id) }

func bubbleCopy(language, key string) string { return galleryText(language, "bubble"+key) }

func speechBubbleOptions(index int, language string) speechbubble.Options {
	o := speechbubble.Options{Text: bubbleCopy(language, "Body"), Metadata: bubbleCopy(language, "Turn"), MaxWidth: 640}
	if index == 2 {
		o.Text = bubbleCopy(language, "LongBody")
	}
	return o
}

func renderSpeechBubble(c *ui.Context, index int, preview bool) {
	renderSpeechBubbleLines(c, index, preview, 6)
}

func renderSpeechBubbleLines(c *ui.Context, index int, preview bool, lines int) {
	if preview {
		renderSpeechBubblePreview(c, index)
		return
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(20).Children(func() {
		if index == 1 {
			for i, placement := range speechBubblePlacements {
				c.Key(i)
				speechbubble.Bubble(c, speechbubble.Options{Text: bubbleCopy(c.Locale(), placement.textKey), Alignment: placement.alignment, MaxWidth: speechBubblePlacementWidth})
			}
			return
		}
		o := speechBubbleOptions(index, c.Locale())
		o.PreviewLines = lines
		o.Actions = func() {
			button.CopyButton(c, bubbleCopy(c.Locale(), "Copy"), o.Text, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
			})
		}
		speechbubble.Bubble(c, o)
	})
}

func renderSpeechBubblePreview(c *ui.Context, index int) {
	locale := c.Locale()
	switch index {
	case 1:
		ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
			for i, item := range []struct {
				alignment speechbubble.Alignment
				key       string
			}{
				{speechbubble.Start, "PreviewStart"},
				{speechbubble.Center, "PreviewCenter"},
				{speechbubble.End, "PreviewEnd"},
			} {
				c.Key(i)
				speechbubble.Bubble(c, speechbubble.Options{
					Text:      bubbleCopy(locale, item.key),
					Alignment: item.alignment,
					MaxWidth:  220,
				})
			}
		})
	case 2:
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			speechbubble.Bubble(c, speechbubble.Options{
				Text:         bubbleCopy(locale, "LongBody"),
				Metadata:     bubbleCopy(locale, "Turn"),
				MaxWidth:     260,
				PreviewLines: 2,
			})
		})
	default:
		text := bubbleCopy(locale, "ShortBody")
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			speechbubble.Bubble(c, speechbubble.Options{
				Text:     text,
				Metadata: bubbleCopy(locale, "Turn"),
				MaxWidth: 260,
				Actions: func() {
					button.CopyButton(c, bubbleCopy(locale, "Copy"), text, button.CopyButtonOptions{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
					})
				},
			})
		})
	}
}

var speechBubbleUsage = sync.OnceValue(func() map[string][3]string {
	result := make(map[string][3]string)
	for _, language := range galleryCatalog.Languages() {
		var forms [3]string
		for index := range forms {
			if index == 1 {
				var b strings.Builder
				b.WriteString("ui.Column(c).FillWidth().Gap(20).Children(func() {\n")
				for i, placement := range speechBubblePlacements {
					fmt.Fprintf(&b, "    c.Key(%d)\n    speechbubble.Bubble(c, speechbubble.Options{\n        Text: %q, Alignment: speechbubble.%s, MaxWidth: %g,\n    })\n", i, bubbleCopy(language, placement.textKey), placement.symbol, speechBubblePlacementWidth)
				}
				b.WriteString("})")
				forms[index] = b.String()
				continue
			}
			o := speechBubbleOptions(index, language)
			forms[index] = fmt.Sprintf(`c.Key("message-73")
speechbubble.Bubble(c, speechbubble.Options{
    Text: %q, Metadata: %q, MaxWidth: 640, PreviewLines: 6,
    Actions: func() {
        button.CopyButton(c, %q, %q, button.CopyButtonOptions{
            Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
        })
    },
})`, o.Text, o.Metadata, bubbleCopy(language, "Copy"), o.Text)
		}
		result[language] = forms
	}
	return result
})

func speechBubbleSource(index int, language string) string {
	forms, ok := speechBubbleUsage()[language]
	if !ok {
		forms = speechBubbleUsage()["zh-Hans"]
	}
	return forms[index]
}

func (s *State) speechBubblePreviewLines(index int) *float64 {
	lines := &s.speechBubbleLines[index]
	if s.Browser.ModuleStageOnly {
		lines = &s.moduleSpeechBubbleLines[index]
	}
	if *lines == 0 {
		*lines = 6
	}
	return lines
}

func (s *State) speechBubbleSections(index int) []documentSection {
	return []documentSection{
		{ID: "usage", Title: bubbleCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, bubbleCopy(c.Locale(), fmt.Sprintf("Description%d", index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			root := ui.Column(c).FillWidth().MinWidth(0)
			lines := s.speechBubblePreviewLines(index)
			root.Children(func() {
				o := documentExampleOptions{ID: speechBubbleIDs[index], Label: bubbleCopy(c.Locale(), "Usage"),
					Code:    strings.Replace(speechBubbleSource(index, c.Locale()), "PreviewLines: 6", fmt.Sprintf("PreviewLines: %d", int(*lines)), 1),
					Preview: func() { renderSpeechBubbleLines(c, index, false, int(*lines)) },
				}
				if index == 2 {
					o.Settings = func() {
						ui.Text(c, bubbleCopy(c.Locale(), "PreviewLines"))
						slider.Slider(c, lines, 2, 12, slider.Options{Label: bubbleCopy(c.Locale(), "PreviewLines"), Step: 1})
					}
				}
				s.documentExample(c, o)
			})
		}},
		{ID: "contract", Title: bubbleCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, bubbleCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func speechBubbleCatalogEntry(index int) CatalogEntry {
	id := speechBubbleIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 392 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "消息与过程", Category: "阅读与媒体", Topic: "speech-bubble", sourceFile: "speech_bubble.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.speechBubbleSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.speechBubbleSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
