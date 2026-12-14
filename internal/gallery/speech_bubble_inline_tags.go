package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const speechBubbleInlineTagsID = "speech-bubble-inline-tags"

type speechBubbleInlineDemo struct {
	Long, Queued, ReadOnly, Expanded *ui.Signal[bool]
	LastTag                          *ui.Signal[*speechbubble.InlineTag]
	InlineTagTint                    *ui.Signal[theme.Tint]
	TintEdit                         settings.SliderEdit
}

func (d *speechBubbleInlineDemo) init() {
	if d.Long != nil {
		return
	}
	d.Long, d.Queued, d.ReadOnly, d.Expanded = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.LastTag = ui.NewSignalFunc(&speechbubble.InlineTag{}, func(a, b *speechbubble.InlineTag) bool { return *a == *b })
	d.InlineTagTint = ui.NewSignal(theme.Tint{})
}

func (d *speechBubbleInlineDemo) previewLines() int {
	if d.Long.Get() {
		return 4
	}
	return 6
}

func (d *speechBubbleInlineDemo) tint() theme.Tint {
	return d.TintEdit.PreviewTint(d.InlineTagTint.Get())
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
	if _, language, _ := galleryCatalog.Message(locale, "bubbleInlineBody"); language == "en" {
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
	d.init()
	text, tags := speechBubbleInlineSample(locale, d.Long.Get())
	queued := d.Queued.Get()
	var tagLines strings.Builder
	for _, tag := range tags {
		fmt.Fprintf(&tagLines, "        {ID: %q, Start: %d, End: %d, Kind: %s, Detail: %q},\n",
			tag.ID, tag.Start, tag.End, speechBubbleInlineKindSymbol(tag.Kind), tag.Detail)
	}
	onClickSnippet := `    OnInlineTagClick: func(tag speechbubble.InlineTag) {
        handleInlineTag(tag)
    },`
	if d.ReadOnly.Get() {
		onClickSnippet = "    // OnInlineTagClick omitted: tags stay quiet and read-only."
	}
	queuedExpr := "prop.False"
	if queued {
		queuedExpr = "prop.True"
	}
	return fmt.Sprintf(`text := %q
speechbubble.Bubble(speechbubble.Options{
    Text:          prop.Str(text),
    Metadata:      prop.Str(%q),
    MaxWidth:      %d,
    Queued:        %s,
    PreviewLines:  %d,
    InlineTagTint: %s,
    InlineTags: []speechbubble.InlineTag{
%s    },
%s
})`,
		text,
		speechBubbleInlineMetadata(locale, queued),
		640,
		queuedExpr,
		d.previewLines(),
		formatTintCodeExpr(d.tint()),
		tagLines.String(),
		onClickSnippet,
	)
}

func (d *speechBubbleInlineDemo) preview(_ float32) {
	locale := ui.Current().Locale()
	bubbleKey := func() uint64 {
		t := d.tint()
		var k uint64
		if d.Long.Get() {
			k |= 1 << 0
		}
		if d.ReadOnly.Get() {
			k |= 1 << 1
		}
		if t.IsSet() {
			k |= 1 << 2
			k |= uint64(math.Float32bits(t.Amount(0))) << 3
		}
		return k
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
			ui.DynamicOn(bubbleKey, func(k uint64) {
				long := k&(1<<0) != 0
				readOnly := k&(1<<1) != 0
				var tint theme.Tint
				if k&(1<<2) != 0 {
					tint = theme.TintAmount(math.Float32frombits(uint32(k >> 3)))
				}
				src, tags := speechBubbleInlineSample(locale, long)
				previewLines := 6
				if long {
					previewLines = 4
				}
				var onClick func(speechbubble.InlineTag)
				if !readOnly {
					onClick = func(tag speechbubble.InlineTag) {
						if tag.Label == "" && tag.Start >= 0 && tag.End <= len(src) && tag.Start < tag.End {
							tag.Label = src[tag.Start:tag.End]
						}
						d.LastTag.Set(new(tag))
					}
				}
				speechbubble.Bubble(speechbubble.Options{
					Text: prop.Str(src), Metadata: func() string { return speechBubbleInlineMetadata(locale, d.Queued.Get()) },
					MaxWidth: 640, Queued: d.Queued.Get, PreviewLines: previewLines, Expanded: d.Expanded,
					InlineTags: tags, InlineTagTint: tint,
					OnInlineTagClick: onClick,
					Actions: func() {
						button.CopyButton(bubbleCopy(locale, "Copy"), src, button.CopyButtonOptions{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
						})
					},
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 12), theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Subtle), style.BorderWidth(1), style.BorderColor(tok.Border.Subtle))
			})).Children(func() {
				ui.Text(func() string {
					if d.ReadOnly.Get() {
						return galleryText(locale, "bubbleInlineFeedbackReadOnly")
					}
					tag := *d.LastTag.Get()
					if tag.ID == "" {
						return galleryText(locale, "bubbleInlineFeedbackIdle")
					}
					return galleryText(locale, "bubbleInlineFeedbackClicked", map[string]any{"kind": speechBubbleInlineKindLabel(locale, tag.Kind), "label": tag.Label, "detail": tag.Detail})
				}).Style(style.MinWidth(0), style.LineHeight(1.5), theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary))
				}))
			})
		})
	})
}

func (d *speechBubbleInlineDemo) settings() {
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(16), style.GapY(8)).Children(func() {
			checkbox.Checkbox(d.Long, checkbox.Options{Label: prop.Str(galleryText(locale, "bubbleInlineSettingLong"))})
			checkbox.Checkbox(d.Queued, checkbox.Options{Label: prop.Str(galleryText(locale, "bubbleInlineSettingQueued"))})
			checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: prop.Str(galleryText(locale, "bubbleInlineSettingReadOnly"))})
		})
		settings.Section(settings.SectionOptions{
			Title: prop.Str(galleryText(locale, "bubbleInlineTintSectionTitle")),
			ModifiedCount: func() int {
				if d.InlineTagTint.Get().IsSet() {
					return 1
				}
				return 0
			},
			OnReset: func() { d.InlineTagTint.Set(theme.Tint{}) },
		}, func(sc *settings.Scope) {
			sc.TintRow(&d.TintEdit, d.InlineTagTint, settings.TintRowOptions{
				Title:       prop.Str(galleryText(locale, "bubbleInlineTintLabel")),
				Description: prop.Str(galleryText(locale, "bubbleInlineTintDesc")),
			})
		})
	})
}

func (s *State) speechBubbleInlineTagsSections() documentDetail {
	d := &s.speechBubbleInline
	if s.Browser.ModuleStageOnly {
		d = &s.moduleSpeechBubbleInline
	}
	d.init()
	return documentDetail{
		Stages:    []documentStage{{ID: "usage", Title: bubbleCopy(s.locale, "Usage"), Preview: d.preview, Settings: d.settings}},
		BuildCode: func() string { return speechBubbleInlineTagsCode(s.locale, d) },
	}
}

func renderSpeechBubbleInlinePreview() {
	c := ui.Current()
	locale := c.Locale()
	text, tags := speechBubbleInlineSample(locale, false)
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
		speechbubble.Bubble(speechbubble.Options{
			Text:         prop.Str(text),
			Metadata:     prop.Str(bubbleCopy(locale, "Turn")),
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
		Guide:            "speech-bubble",
		sourceFile:       "speech_bubble_inline_tags.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.speechBubbleInlineTagsSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.speechBubbleInlineTagsSections(), d.ContentWidth)
		},
	}
}
