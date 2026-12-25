package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/speechbubble"
	"github.com/mira-lake/mila-ui/x/toolcall"
	"github.com/mira-lake/mila-ui/x/working"
)

const speechBubbleTranslationID = "speech-bubble-translation"

type speechBubbleTranslationDemo struct {
	initialized    bool
	cachePolicy    sessioncanvas.CachePolicyState
	cacheMode      *ui.Signal[sessioncanvas.CachePolicyMode]
	sessionView    *ui.Signal[sessioncanvas.TranslationView]
	userOriginal   *ui.Signal[bool]
	thinkView      *ui.Signal[toolcall.TranslationView]
	thinkExpanded  *ui.Signal[bool]
	replyView      *ui.Signal[sessioncanvas.TranslationView]
	replyFlow      markdown.FlowLayout
	clickedTagNote *ui.Signal[string]
	forkCount      *ui.Signal[int]
}

func (d *speechBubbleTranslationDemo) init() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.cacheMode = ui.NewSignal(sessioncanvas.CachePolicyKeepWarm)
	d.sessionView = ui.NewSignal(sessioncanvas.TranslationViewTranslated)
	d.userOriginal = ui.NewSignal(false)
	d.thinkView = ui.NewSignal(toolcall.TranslationViewTranslated)
	d.thinkExpanded = ui.NewSignal(false)
	d.replyView = ui.NewSignal(sessioncanvas.TranslationViewTranslated)
	d.clickedTagNote = ui.NewSignal("")
	d.forkCount = ui.NewSignal(0)
}

func (d *speechBubbleTranslationDemo) roundSnapshot(locale string) working.MetricsSnapshot {
	ref := working.MetricsRef{Session: "translation-demo", Thread: "main", Round: "4", Window: "translation-demo-round"}
	return working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  workCopy(locale, "Completed"),
		Source:   workCopy(locale, "SampleSource"),
		Coverage: workCopy(locale, "SampleCoverage"),
		Observed: "2026-12-25T23:18:00+08:00",
		Metrics: []working.Metric{
			{ID: "model", Label: workCopy(locale, "Metric1"), Value: "Sol", Known: true, Group: workCopy(locale, "GroupIdentity")},
			{ID: "thinking", Label: workCopy(locale, "Metric2"), Value: "high", Known: true, Group: workCopy(locale, "GroupIdentity")},
			{ID: "elapsed", Label: workCopy(locale, "Metric3"), Value: "1m 24s", Compact: "1m 24s", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "total", Label: workCopy(locale, "Metric4"), Value: "24,800", Compact: "24.8k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "speed", Label: workCopy(locale, "Metric5"), Value: "≈ 42", Compact: "≈ 42", Unit: "Token/s", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "hit", Label: workCopy(locale, "Metric6"), Value: "85.7", Compact: "85.7", Unit: "%", Known: true, Group: workCopy(locale, "GroupQuality")},
			{ID: "first", Label: workCopy(locale, "Metric7"), Value: "0.8", Compact: "0.8", Unit: "s", Known: true, Group: workCopy(locale, "GroupQuality")},
			{ID: "input", Label: workCopy(locale, "Metric8"), Value: "22,400", Compact: "22.4k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "read", Label: workCopy(locale, "Metric9"), Value: "19,200", Compact: "19.2k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "write", Label: workCopy(locale, "Metric10"), Value: "0", Compact: "0", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "output", Label: workCopy(locale, "Metric11"), Value: "2,400", Compact: "2.4k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
			{ID: "reasoning", Label: workCopy(locale, "Metric12"), Value: "1,200", Compact: "1.2k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupTokens")},
		},
	}
}

func (d *speechBubbleTranslationDemo) setSessionView(v sessioncanvas.TranslationView) {
	d.sessionView.Set(v)
	orig := v == sessioncanvas.TranslationViewOriginal
	d.userOriginal.Set(orig)
	if orig {
		d.thinkView.Set(toolcall.TranslationViewOriginal)
	} else {
		d.thinkView.Set(toolcall.TranslationViewTranslated)
	}
	d.replyView.Set(v)
}

func verbatimTagForLiteral(text, literal, detail string) []speechbubble.InlineTag {
	idx := strings.Index(text, literal)
	if idx < 0 {
		return nil
	}
	return []speechbubble.InlineTag{{
		ID:     "verbatim-literal",
		Start:  idx,
		End:    idx + len(literal),
		Kind:   speechbubble.TagVerbatim,
		Detail: detail,
	}}
}

func (d *speechBubbleTranslationDemo) preview(_ float32) {
	d.init()
	c := ui.Current()
	locale := c.Locale()
	tokens := theme.TokensOf()

	literal := galleryText(locale, "translationDemoLiteral")
	tagDetail := galleryText(locale, "translationDemoVerbatimDetail")
	userNative := galleryText(locale, "translationDemoUserNative")
	userSentEN := galleryText(locale, "translationDemoUserSentEN")
	replyCode := "\n\n```go\nbutton.Button(" + `"` + literal + `"` + ", button.Options{\n\tStyle: button.Style{Variant: button.Danger},\n})\n```"
	replyOrig := galleryText(locale, "translationDemoReplyOrig") + replyCode
	replyTrans := galleryText(locale, "translationDemoReplyTrans") + replyCode

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(760), style.Gap(theme.SpaceGroup)).Children(func() {
		// Top-right session utility cluster matching CompanionOptions.LeadingActions.
		ui.Row().Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Align(style.Center),
			style.Gap(theme.SpaceControl),
			style.Padding(6, 10),
			style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				return style.Of(
					style.Radius(tok.Radius.Card),
					style.Background(tok.RestingSurface(tok.Surface.Subtle)),
					style.BorderWidth(theme.BorderWidthBase),
					style.BorderColor(tok.Border.Subtle),
				)
			}),
		).Children(func() {
			ui.Text(func() string {
				if d.sessionView.Get() == sessioncanvas.TranslationViewOriginal {
					return galleryText(locale, "translationDemoHeaderOriginal")
				}
				return galleryText(locale, "translationDemoHeaderTranslated")
			}).Style(style.MinWidth(0), style.Grow(1), style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary))
			}))

			ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(func() {
				sessioncanvas.CachePolicyControl(&d.cachePolicy, sessioncanvas.CachePolicyOptions{
					Mode:     d.cacheMode.Get,
					OnChange: d.cacheMode.Set,
				}).Key("translation-demo-cache-policy")
				sessioncanvas.TranslationToggle(sessioncanvas.TranslationToggleOptions{
					View:     d.sessionView.Get,
					OnChange: d.setSessionView,
				}).Key("translation-demo-session-toggle")
			})
		})

		// User message bubble with verbatim protected tag and in-place toggle.
		userText := func() string {
			if d.userOriginal.Get() {
				return userSentEN
			}
			return userNative
		}
		speechbubble.Bubble(speechbubble.Options{
			Text:      userText,
			Alignment: speechbubble.End,
			Metadata: func() string {
				if d.userOriginal.Get() {
					return galleryText(locale, "translationDemoUserMetaEN")
				}
				return galleryText(locale, "translationDemoUserMetaNative")
			},
			InlineTagsReader: func() []speechbubble.InlineTag {
				return verbatimTagForLiteral(userText(), literal, tagDetail)
			},
			OnInlineTagClick: func(tag speechbubble.InlineTag) {
				d.clickedTagNote.Set(tag.Label + " · " + tag.Detail)
			},
			Actions: func() {
				look := button.Style{Variant: button.Quiet, Size: button.Small}
				button.CopyButton(galleryText(locale, "bubbleCopy"), userText, button.CopyButtonOptions{
					Style:       look,
					ExpandLabel: true,
				}).Key("translation-user-copy")
				speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
					ShowingOriginal:     d.userOriginal.Get,
					ShowOriginalLabel:   prop.Str(galleryText(locale, "translationDemoViewSentEN")),
					ShowTranslatedLabel: prop.Str(galleryText(locale, "translationDemoViewUserNative")),
					OnToggle:            func() { d.userOriginal.Set(!d.userOriginal.Peek()) },
				}).Key("translation-user-toggle")
			},
		}).Key("translation-demo-user-bubble")

		// Translated thinking tool card inside the conversation timeline.
		toolcall.Thinking(d.thinkExpanded, toolcall.ThinkingOptions{
			OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoReadyOrigSummary")),
			TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoReadyTransSummary")),
			Status:            prop.Str(galleryText(locale, "thinkingDemoStatusDone")),
			Elapsed:           prop.Str("12.0s"),
			Succeeded:         prop.True,
			TranslationReady:  prop.True,
			View:              d.thinkView.Get,
			OnViewChange:      d.thinkView.Set,
			Style:             toolcall.Soft,
			Detail: func(v toolcall.TranslationView) {
				key := "thinkingDemoReadyOrigBody"
				if v == toolcall.TranslationViewTranslated {
					key = "thinkingDemoReadyTransBody"
				}
				markdown.Reader(nil, galleryText(locale, key), markdown.MarkdownReaderOptions{
					HideHeader: true,
					BodySize:   13,
				})
			},
		}).Key("translation-demo-thinking-card")

		// Assistant reply paired with RoundMetrics and hover-expanding turn actions.
		activeReply := func() string {
			if d.replyView.Get() == sessioncanvas.TranslationViewOriginal {
				return replyOrig
			}
			return replyTrans
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
			sessioncanvas.Reply(nil, replyOrig, sessioncanvas.ReplyOptions{
				Flow:                    &d.replyFlow,
				TranslatedSource:        prop.Str(replyTrans),
				TranslationReady:        prop.True,
				TranslationView:         d.replyView.Get,
				OnTranslationViewChange: d.replyView.Set,
				HideTranslationAction:   true,
			}).Key("translation-demo-reply")

			snap := d.roundSnapshot(locale)
			look := button.Style{Variant: button.Quiet, Size: button.Small}
			working.RoundMetrics(
				func() working.MetricsSnapshot { return snap },
				func() working.MetricsRef { return snap.Ref },
				working.MetricsOptions{
					Actions: func() {
						button.CopyButton(roundMetricsCopy(locale, "ActionCopy"), activeReply, button.CopyButtonOptions{
							Style:       look,
							ExpandLabel: true,
						}).Key("translation-reply-copy")
						button.ExpandingIconButton(roundMetricsCopy(locale, "ActionFork"), icons.GitFork(), look).Key("translation-reply-fork").OnClick(func() {
							d.forkCount.Set(d.forkCount.Peek() + 1)
						})
						speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
							ShowingOriginal: func() bool { return d.replyView.Get() == sessioncanvas.TranslationViewOriginal },
							OnToggle: func() {
								if d.replyView.Peek() == sessioncanvas.TranslationViewOriginal {
									d.replyView.Set(sessioncanvas.TranslationViewTranslated)
								} else {
									d.replyView.Set(sessioncanvas.TranslationViewOriginal)
								}
							},
						}).Key("translation-reply-toggle")
					},
				},
			).Key("translation-demo-round-metrics")

			ui.Show(func() bool { return d.forkCount.Get() > 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("%s (#%d)", roundMetricsCopy(locale, "FeedbackForked"), d.forkCount.Get())
				}).Style(paintutil.MutedCaption(tokens)).Role(ui.RoleStatus)
			})
		})
	})
}

func renderSpeechBubbleTranslationPreview() {
	c := ui.Current()
	locale := c.Locale()
	text := galleryText(locale, "translationDemoUserNative")
	literal := galleryText(locale, "translationDemoLiteral")
	detail := galleryText(locale, "translationDemoVerbatimDetail")
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
		speechbubble.Bubble(speechbubble.Options{
			Text:         prop.Str(text),
			Metadata:     prop.Str("23:18"),
			MaxWidth:     260,
			PreviewLines: 3,
			InlineTags:   verbatimTagForLiteral(text, literal, detail),
		})
	})
}

func (s *State) speechBubbleTranslationSections() documentDetail {
	d := &s.speechBubbleTranslation
	if s.Browser.ModuleStageOnly {
		d = &s.moduleSpeechBubbleTranslation
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   galleryText(s.locale, "translationDemoStageTitle"),
			Preview: d.preview,
		}},
		Code: compiledExample("SpeechBubble-06"),
	}
}

func speechBubbleTranslationCatalogEntry() CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(speechBubbleTranslationID, "-", "_")
	return CatalogEntry{
		Index:            911,
		ID:               speechBubbleTranslationID,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "消息气泡",
		Category:         "阅读与媒体",
		Topic:            "speech-bubble",
		Guide:            "speech-bubble",
		sourceFile:       "speech_bubble_translation.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.speechBubbleTranslationSections() },
	}
}
