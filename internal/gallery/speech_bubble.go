package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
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

func renderSpeechBubble(index int, preview bool) {
	renderSpeechBubbleLines(index, preview, nil)
}

func renderSpeechBubbleLines(index int, preview bool, lines *ui.Signal[float64]) {
	c := ui.Current()
	if preview {
		renderSpeechBubblePreview(index)
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		if index == 1 {
			for _, placement := range speechBubblePlacements {
				speechbubble.Bubble(speechbubble.Options{Text: bubbleCopy(c.Locale(), placement.textKey), Alignment: placement.alignment, MaxWidth: speechBubblePlacementWidth})
			}
			return
		}
		o := speechBubbleOptions(index, c.Locale())
		o.PreviewLines = 6
		if lines != nil {
			o.PreviewLinesFunc = func() int { return int(lines.Get()) }
		}
		o.Actions = func() {
			button.CopyButton(bubbleCopy(c.Locale(), "Copy"), o.Text, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
			})
		}
		speechbubble.Bubble(o)
	})
}

func renderSpeechBubblePreview(index int) {
	c := ui.Current()
	locale := c.Locale()
	switch index {
	case 1:
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
			for _, item := range []struct {
				alignment speechbubble.Alignment
				key       string
			}{
				{speechbubble.Start, "PreviewStart"},
				{speechbubble.Center, "PreviewCenter"},
				{speechbubble.End, "PreviewEnd"},
			} {

				speechbubble.Bubble(speechbubble.Options{
					Text:      bubbleCopy(locale, item.key),
					Alignment: item.alignment,
					MaxWidth:  220,
				})
			}
		})
	case 2:
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:         bubbleCopy(locale, "LongBody"),
				Metadata:     bubbleCopy(locale, "Turn"),
				MaxWidth:     260,
				PreviewLines: 2,
			})
		})
	default:
		text := bubbleCopy(locale, "ShortBody")
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:     text,
				Metadata: bubbleCopy(locale, "Turn"),
				MaxWidth: 260,
				Actions: func() {
					button.CopyButton(bubbleCopy(locale, "Copy"), text, button.CopyButtonOptions{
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
				b.WriteString("ui.Column().Style(style.Width(style.Fill), style.Gap(20)).Children(func() {\n")
				for _, placement := range speechBubblePlacements {
					fmt.Fprintf(&b, "    speechbubble.Bubble(speechbubble.Options{\n        Text: %q, Alignment: speechbubble.%s, MaxWidth: %g,\n    })\n", bubbleCopy(language, placement.textKey), placement.symbol, speechBubblePlacementWidth)
				}
				b.WriteString("})")
				forms[index] = b.String()
				continue
			}
			o := speechBubbleOptions(index, language)
			forms[index] = fmt.Sprintf(`speechbubble.Bubble(speechbubble.Options{
    Text: %q, Metadata: %q, MaxWidth: 640, PreviewLines: 6,
    Actions: func() {
        button.CopyButton(%q, %q, button.CopyButtonOptions{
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
		_, resolved, _ := galleryCatalog.Message(language, "bubbleBody")
		forms = speechBubbleUsage()[resolved]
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

func (s *State) speechBubbleSections(index int) documentDetail {
	saved := s.speechBubblePreviewLines(index)
	lines := ui.NewSignal(*saved)
	var settings func()
	if index == 2 {
		settings = func() {
			c := ui.Current()
			ui.Text(bubbleCopy(c.Locale(), "PreviewLines"))
			slider.Slider(lines, 2, 12, slider.Options{Label: func() string { return bubbleCopy(c.Locale(), "PreviewLines") }, Step: 1, OnChange: func() { *saved = lines.Peek() }})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    bubbleCopy(s.locale, "Usage"),
			Preview:  func(_ float32) { renderSpeechBubbleLines(index, false, lines) },
			Settings: settings,
		}},
		BuildCode: func() string {
			return strings.Replace(speechBubbleSource(index, s.locale), "PreviewLines: 6", fmt.Sprintf("PreviewLines: %d", int(lines.Get())), 1)
		},
	}
}

func speechBubbleCatalogEntry(index int) CatalogEntry {
	id := speechBubbleIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 392 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "消息与过程", Category: "阅读与媒体", Topic: "speech-bubble", Guide: "speech-bubble", sourceFile: "speech_bubble.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.speechBubbleSections(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.speechBubbleSections(index), d.ContentWidth)
		},
	}
}
