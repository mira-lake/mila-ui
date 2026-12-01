package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const speechBubbleInlineTagsID = "speech-bubble-inline-tags"

type speechBubbleInlineDemo struct {
	Long       bool
	Narrow     bool
	Queued     bool
	ReadOnly   bool
	Expanded   bool
	HasClick   bool
	LastKind   speechbubble.InlineTagKind
	LastLabel  string
	LastDetail string
	TintPct    float64
	TintEdit   settings.SliderEdit
}

func inlineTagAt(text, token, id string, kind speechbubble.InlineTagKind, detail string) (speechbubble.InlineTag, bool) {
	start := strings.Index(text, token)
	if start < 0 {
		return speechbubble.InlineTag{}, false
	}
	return speechbubble.InlineTag{
		ID:     id,
		Start:  start,
		End:    start + len(token),
		Kind:   kind,
		Detail: detail,
	}, true
}

func speechBubbleInlineSample(locale string, long bool) (string, []speechbubble.InlineTag) {
	text := galleryText(locale, "bubbleInlineBody")
	if long {
		text += galleryText(locale, "bubbleInlineLongExtra")
	}
	imgToken, pasteToken := "[截图1]", "[粘贴1]"
	if !strings.HasPrefix(strings.ToLower(locale), "zh") {
		imgToken, pasteToken = "[Image #1]", "[Paste #1]"
	}
	specs := []struct {
		id     string
		token  string
		kind   speechbubble.InlineTagKind
		detail string
	}{
		{"cmd-review", "/review", speechbubble.TagCommand, galleryText(locale, "bubbleInlineDetailCommand")},
		{"skill-visual", "$visual-review", speechbubble.TagSkill, galleryText(locale, "bubbleInlineDetailSkill")},
		{"ref-file", "@ui/speechbubble/inlinetag.go", speechbubble.TagReference, galleryText(locale, "bubbleInlineDetailFile")},
		{"ref-dir", "@internal/gallery/", speechbubble.TagReference, galleryText(locale, "bubbleInlineDetailDir")},
		{"att-image", imgToken, speechbubble.TagAttachment, galleryText(locale, "bubbleInlineDetailImage")},
		{"att-paste", pasteToken, speechbubble.TagAttachment, galleryText(locale, "bubbleInlineDetailPaste")},
	}
	if long {
		specs = append(specs, struct {
			id     string
			token  string
			kind   speechbubble.InlineTagKind
			detail string
		}{
			"ref-long",
			"@packages/conversation/components/messages/speech-bubble-inline-tag-renderer.go",
			speechbubble.TagReference,
			galleryText(locale, "bubbleInlineDetailLongFile"),
		})
	}
	tags := make([]speechbubble.InlineTag, 0, len(specs))
	for _, spec := range specs {
		if tag, ok := inlineTagAt(text, spec.token, spec.id, spec.kind, spec.detail); ok {
			tags = append(tags, tag)
		}
	}
	return text, tags
}

func speechBubbleInlineKindLabel(locale string, kind speechbubble.InlineTagKind) string {
	switch kind {
	case speechbubble.TagCommand:
		return galleryText(locale, "bubbleInlineKindCommand")
	case speechbubble.TagSkill:
		return galleryText(locale, "bubbleInlineKindSkill")
	case speechbubble.TagReference:
		return galleryText(locale, "bubbleInlineKindReference")
	case speechbubble.TagAttachment:
		return galleryText(locale, "bubbleInlineKindAttachment")
	default:
		return ""
	}
}

func speechBubbleInlineKindSymbol(kind speechbubble.InlineTagKind) string {
	switch kind {
	case speechbubble.TagCommand:
		return "speechbubble.TagCommand"
	case speechbubble.TagSkill:
		return "speechbubble.TagSkill"
	case speechbubble.TagReference:
		return "speechbubble.TagReference"
	case speechbubble.TagAttachment:
		return "speechbubble.TagAttachment"
	default:
		return "speechbubble.TagCommand"
	}
}

func speechBubbleInlineMetadata(locale string, queued bool) string {
	if queued {
		return ""
	}
	return bubbleCopy(locale, "Turn")
}

func speechBubbleInlineTagsCode(locale string, d *speechBubbleInlineDemo) string {
	text, tags := speechBubbleInlineSample(locale, d.Long)
	maxW := 640
	if d.Narrow {
		maxW = 390
	}
	previewLines := 6
	if d.Long {
		previewLines = 4
	}
	tintPct := int(math.Round(d.TintEdit.Preview(d.TintPct)))
	var tagLines strings.Builder
	for _, tag := range tags {
		fmt.Fprintf(&tagLines, "        {ID: %q, Start: %d, End: %d, Kind: %s, Detail: %q},\n",
			tag.ID, tag.Start, tag.End, speechBubbleInlineKindSymbol(tag.Kind), tag.Detail)
	}
	onClickSnippet := `    OnInlineTagClick: func(tag speechbubble.InlineTag) {
        handleInlineTag(tag)
    },`
	if d.ReadOnly {
		onClickSnippet = "    // OnInlineTagClick omitted: tags stay quiet and read-only."
	}
	return fmt.Sprintf(`text := %q
c.Key("message-inline-tags")
speechbubble.Bubble(c, speechbubble.Options{
    Text:          text,
    Metadata:      %q,
    MaxWidth:      %d,
    Queued:        %t,
    PreviewLines:  %d,
    InlineTagTint: theme.TintPercent(%d),
    InlineTags: []speechbubble.InlineTag{
%s    },
%s
})`,
		text,
		speechBubbleInlineMetadata(locale, d.Queued),
		maxW,
		d.Queued,
		previewLines,
		tintPct,
		tagLines.String(),
		onClickSnippet,
	)
}

func (s *State) speechBubbleInlineTagsSections() []documentSection {
	return []documentSection{
		{ID: "usage", Title: bubbleCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), "bubbleInlineDescription")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			root := ui.Column(c).FillWidth().MinWidth(0)
			demo := ui.Local(root, "inline-tags-demo", func() speechBubbleInlineDemo {
				return speechBubbleInlineDemo{TintPct: float64(theme.DefaultTintPercent)}
			})
			root.Children(func() {
				locale := c.Locale()
				defaultTint := float64(theme.DefaultTintPercent)
				liveTint := demo.TintEdit.Preview(demo.TintPct)
				s.documentExample(c, documentExampleOptions{
					ID:    speechBubbleInlineTagsID,
					Label: bubbleCopy(locale, "Usage"),
					Code:  speechBubbleInlineTagsCode(locale, demo),
					Preview: func() {
						tok := theme.TokensFor(c.Theme())
						text, tags := speechBubbleInlineSample(locale, demo.Long)
						previewLines := 6
						if demo.Long {
							previewLines = 4
						}
						meta := speechBubbleInlineMetadata(locale, demo.Queued)
						var onClick func(speechbubble.InlineTag)
						if !demo.ReadOnly {
							clickedText := text
							onClick = func(tag speechbubble.InlineTag) {
								label := tag.Label
								if label == "" && tag.Start >= 0 && tag.End <= len(clickedText) && tag.Start < tag.End {
									label = clickedText[tag.Start:tag.End]
								}
								demo.HasClick = true
								demo.LastKind = tag.Kind
								demo.LastLabel = label
								demo.LastDetail = tag.Detail
							}
						}
						stage := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Center)
						stage.Children(func() {
							box := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
							if demo.Narrow {
								box.MaxWidth(390)
							}
							box.Children(func() {
								c.Key("inline-bubble")
								speechbubble.Bubble(c, speechbubble.Options{
									Text:             text,
									Metadata:         meta,
									MaxWidth:         640,
									Queued:           demo.Queued,
									PreviewLines:     previewLines,
									Expanded:         &demo.Expanded,
									InlineTags:       tags,
									InlineTagTint:    theme.TintPercent(float32(liveTint)),
									OnInlineTagClick: onClick,
									Actions: func() {
										button.CopyButton(c, bubbleCopy(locale, "Copy"), text, button.CopyButtonOptions{
											Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
										})
									},
								})
								feedbackText := galleryText(locale, "bubbleInlineFeedbackIdle")
								if demo.ReadOnly {
									feedbackText = galleryText(locale, "bubbleInlineFeedbackReadOnly")
								} else if demo.HasClick {
									feedbackText = galleryText(locale, "bubbleInlineFeedbackClicked", map[string]any{
										"kind":   speechBubbleInlineKindLabel(locale, demo.LastKind),
										"label":  demo.LastLabel,
										"detail": demo.LastDetail,
									})
								}
								c.Key("inline-feedback")
								ui.Row(c).FillWidth().MinWidth(0).Padding(8, 12).Radius(theme.TokensOf(c).Radius.Control).
									Background(tok.Surface.Subtle).Border(1, tok.Border.Subtle).Children(func() {
									ui.Text(c, feedbackText).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Caption).LineHeight(1.5).TextColor(tok.Text.Secondary)
								})
							})
						})
					},
					Settings: func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
							ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(16).GapY(8).Children(func() {
								c.Key("opt-long")
								checkbox.Checkbox(c, &demo.Long, checkbox.Options{Label: galleryText(locale, "bubbleInlineSettingLong")})
								c.Key("opt-narrow")
								checkbox.Checkbox(c, &demo.Narrow, checkbox.Options{Label: galleryText(locale, "bubbleInlineSettingNarrow")})
								c.Key("opt-queued")
								checkbox.Checkbox(c, &demo.Queued, checkbox.Options{Label: galleryText(locale, "bubbleInlineSettingQueued")})
								c.Key("opt-readonly")
								checkbox.Checkbox(c, &demo.ReadOnly, checkbox.Options{Label: galleryText(locale, "bubbleInlineSettingReadOnly")})
							})
							modified := math.Round(demo.TintPct) != defaultTint
							modCount := 0
							if modified {
								modCount = 1
							}
							settings.Section(c.Key("inline-tint-section"), settings.SectionOptions{
								Title:         galleryText(locale, "bubbleInlineTintSectionTitle"),
								ModifiedCount: modCount,
								OnReset:       func() { demo.TintPct = defaultTint },
							}, func(sc *settings.Scope) {
								pct := int(math.Round(liveTint))
								sc.StackedRow(c.Key("tint-intensity"), settings.StackedRowOptions{
									Title:       galleryText(locale, "bubbleInlineTintLabel"),
									Description: galleryText(locale, "bubbleInlineTintDesc"),
									Value:       fmt.Sprintf("%d%%", pct),
									Modified:    modified,
									OnReset:     func() { demo.TintPct = defaultTint },
								}, func() {
									demo.TintEdit.ElasticSlider(c.Key("tint-slider"), &demo.TintPct, 0, 100, slider.ElasticSliderOptions{
										Label: galleryText(locale, "bubbleInlineTintLabel"),
										Step:  5,
										Slim:  true,
									})
									scaleInk := theme.TokensFor(c.Theme()).Text.Muted
									ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
										ui.Text(c, galleryText(locale, "projectNavWorkbenchBadgeTintMono")).FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
										ui.Text(c, galleryText(locale, "bubbleInlineTintDefault")).FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
										ui.Text(c, galleryText(locale, "callIconIntensityVivid")+" 100%").FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
									})
								})
							})
						})
					},
				})
			})
		}},
		{ID: "contract", Title: bubbleCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, galleryText(c.Locale(), "bubbleInlineContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func renderSpeechBubbleInlinePreview(c *ui.Context) {
	locale := c.Locale()
	text, tags := speechBubbleInlineSample(locale, false)
	ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		speechbubble.Bubble(c, speechbubble.Options{
			Text:         text,
			Metadata:     bubbleCopy(locale, "Turn"),
			MaxWidth:     260,
			PreviewLines: 3,
			InlineTags:   tags,
		})
	})
}

func speechBubbleInlineTagsCatalogEntry() CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(speechBubbleInlineTagsID, "-", "_")
	return CatalogEntry{
		Index:            800,
		ID:               speechBubbleInlineTagsID,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "消息气泡",
		Category:         "阅读与媒体",
		Topic:            "speech-bubble",
		sourceFile:       "speech_bubble_inline_tags.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.speechBubbleInlineTagsSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.speechBubbleInlineTagsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
