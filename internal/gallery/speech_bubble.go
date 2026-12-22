package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var speechBubbleIDs = []string{"speech-bubble-user", "speech-bubble-placement", "speech-bubble-long"}

const speechBubblePlacementWidth float32 = 400

var speechBubblePlacements = [...]struct {
	alignment speechbubble.Alignment
	textKey   string
}{
	{speechbubble.Start, "StartBody"},
	{speechbubble.Center, "CenterBody"},
	{speechbubble.End, "ShortBody"},
}

func speechBubbleIndex(id string) int { return stringIndex(speechBubbleIDs, id) }

func bubbleCopy(language, key string) string { return galleryText(language, "bubble"+key) }

func speechBubbleText(index int, language string) string {
	if index == 2 {
		return bubbleCopy(language, "LongBody")
	}
	return bubbleCopy(language, "Body")
}

func speechBubbleOptions(index int, language string) speechbubble.Options {
	return speechbubble.Options{
		Text:     prop.Str(speechBubbleText(index, language)),
		Metadata: prop.Str(bubbleCopy(language, "Turn")),
		MaxWidth: 640,
	}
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
				speechbubble.Bubble(speechbubble.Options{Text: prop.Str(bubbleCopy(c.Locale(), placement.textKey)), Alignment: placement.alignment, MaxWidth: speechBubblePlacementWidth})
			}
			return
		}
		text := speechBubbleText(index, c.Locale())
		o := speechBubbleOptions(index, c.Locale())
		o.PreviewLines = 6
		o.SideAction = func() {
			button.CopyButton(bubbleCopy(c.Locale(), "Copy"), text, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
			})
		}
		if lines != nil {
			ui.DynamicOn(func() int { return int(math.Round(lines.Get())) }, func(previewLines int) {
				o := o
				o.PreviewLines = previewLines
				speechbubble.Bubble(o)
			})
			return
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
					Text:      prop.Str(bubbleCopy(locale, item.key)),
					Alignment: item.alignment,
					MaxWidth:  220,
				})
			}
		})
	case 2:
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:         prop.Str(bubbleCopy(locale, "LongBody")),
				Metadata:     prop.Str(bubbleCopy(locale, "Turn")),
				MaxWidth:     260,
				PreviewLines: 2,
			})
		})
	default:
		text := bubbleCopy(locale, "ShortBody")
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:     prop.Str(text),
				Metadata: prop.Str(bubbleCopy(locale, "Turn")),
				MaxWidth: 260,
				SideAction: func() {
					button.CopyButton(bubbleCopy(locale, "Copy"), text, button.CopyButtonOptions{
						Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
					})
				},
			})
		})
	}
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
			tok := theme.TokensOf()
			label := func() string { return bubbleCopy(c.Locale(), "PreviewLines") }
			ui.Text(label)
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					slider.Slider(lines, 2, 12, slider.Options{
						Label:    label,
						Step:     1,
						OnChange: func() { *saved = lines.Peek() },
					})
				})
				ui.Text(func() string {
					return fmt.Sprintf("%d", int(math.Round(lines.Get())))
				}).Style(
					paintutil.BodySize(tok),
					paintutil.SecondaryText(tok),
					style.FontFeatures("tnum"),
					style.SingleLine(true),
					style.NoShrink(true),
					style.MinWidth(28),
					style.TextAlign(style.End),
				)
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:       "usage",
			Title:    bubbleCopy(s.locale, "Usage"),
			Preview:  func(_ float32) { renderSpeechBubbleLines(index, false, lines) },
			Settings: settings,
		}},
		Code: compiledExample(fmt.Sprintf("SpeechBubble-%02d", index+1)),
	}
}

func speechBubbleCatalogEntry(index int) CatalogEntry {
	id := speechBubbleIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 392 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "AI 组件", NavigationModule: "消息与过程", Category: "阅读与媒体", Topic: "speech-bubble", Guide: "speech-bubble", sourceFile: "speech_bubble.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.speechBubbleSections(index) },
	}
}
