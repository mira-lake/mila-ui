package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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

var translationDemoRoundRef = working.MetricsRef{Session: "translation-demo", Thread: "main", Round: "4", Window: "translation-demo-round"}

func (d *speechBubbleTranslationDemo) roundSnapshot(locale string) working.MetricsSnapshot {
	return working.MetricsSnapshot{
		Ref:      translationDemoRoundRef,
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

// The final icon grows toward the reading end, away from Copy and Fork.
// The reply shares its line with readings. Give its actions at most half
// the line, independent of the active language or translation state.
func translationActionToggle(key string, o speechbubble.TranslationToggleOptions, reply ui.Element) {
	c := ui.Current()
	tokens := theme.TokensOf()
	h := button.Small.Height()
	if o.ShowOriginalLabel == nil {
		o.ShowOriginalLabel = i18n.Live(c, "translationShowOriginal")
	}
	if o.ShowTranslatedLabel == nil {
		o.ShowTranslatedLabel = i18n.Live(c, "translationShowTranslated")
	}
	// Match the caption limit in button.ExpandingIconButton.
	const limit = 200
	measure := func(label prop.Text) float32 {
		tok := tokens.Get()
		size := buttonface.FontSize(tok, buttonface.Style{Size: button.Small})
		return buttonface.MeasureLabelWidth(c, tok, label(), size)
	}
	original := ui.NewMemo(func() float32 { return measure(o.ShowOriginalLabel) })
	translated := ui.NewMemo(func() float32 { return measure(o.ShowTranslatedLabel) })
	space := ui.NewMemo(func() float32 { return h + paintutil.NativeSpace(tokens.Get(), 3) })
	reserve := func() float32 {
		return space.Get() + min(limit, max(original.Get(), translated.Get()))
	}
	if reply.Valid() {
		size := reply.Size()
		reserve = func() float32 {
			return max(h, min(h+limit, size.Get().Width/2-2*(h+theme.SpaceHairline)))
		}
	}
	slot := ui.Row().Style(style.Width(reserve), style.MinWidth(h), style.MaxWidth(style.Percent(100)))
	room := slot.Size()
	slot.Children(func() {
		width := func() float32 {
			if prop.ReadBool(o.ShowingOriginal) {
				return translated.Get()
			}
			return original.Get()
		}
		fits := ui.NewMemo(func() bool {
			return width() <= limit && space.Get()+width() <= room.Get().Width
		})
		// Keep the icon anchored even beyond the window midpoint. In a tight
		// slot show the full label in a tooltip instead of clipping it.
		toggle := speechbubble.TranslationToggle(o).Key(key).Style(
			style.InsetStart(0), style.InsetEnd(style.Auto),
			style.Reverse(false), style.PaddingStart(0), style.GapX(0),
			style.Overflow(style.ClipX),
			style.MaxWidth(func() float32 {
				if fits.Get() {
					return room.Get().Width
				}
				return h
			}),
		)
		// ExpandingIconButton owns its native tooltip, including labels
		// above its own limit. Only supply the missing compact caption.
		hover := ui.NewSignal(false).OwnedWrite()
		toggle.OnHover(hover.Set)
		overlay.LabelTip{
			Dynamic: true,
			Text: func() string {
				if prop.ReadBool(o.ShowingOriginal) {
					return o.ShowTranslatedLabel()
				}
				return o.ShowOriginalLabel()
			},
			Blocked: func() bool { return fits.Get() || width() > limit },
			Style:   paintutil.LabelTipStyle(tokens),
		}.Mount(toggle, hover)
	})
}

func (d *speechBubbleTranslationDemo) preview(_ float32) {
	d.init()
	c := ui.Current()
	tokens := theme.TokensOf()

	replyCode := func(locale string) string {
		literal := galleryText(locale, "translationDemoLiteral")
		return "\n\n```go\nbutton.Button(" + `"` + literal + `"` + ", button.Options{\n\tStyle: button.Style{Variant: button.Danger},\n})\n```"
	}
	replyOrig := func() string {
		locale := c.Locale()
		return galleryText(locale, "translationDemoReplyOrig") + replyCode(locale)
	}
	replyTrans := func() string {
		locale := c.Locale()
		return galleryText(locale, "translationDemoReplyTrans") + replyCode(locale)
	}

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
				locale := c.Locale()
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
					Labels: sessioncanvas.CachePolicyLabels{
						Control:           liveGallery("translationDemoCacheControl"),
						EnableAutoCompact: liveGallery("translationDemoCacheEnableAutoCompact"),
						EnableKeepWarm:    liveGallery("translationDemoCacheEnableKeepWarm"),
						ToggleOffTooltip:  liveGallery("translationDemoCacheToggleOffTooltip"),
						MenuTooltip:       liveGallery("translationDemoCacheMenuTooltip"),
						AutoCompact:       liveGallery("translationDemoCacheAutoCompact"),
						KeepWarm:          liveGallery("translationDemoCacheKeepWarm"),
					},
				}).Key("translation-demo-cache-policy")
				sessioncanvas.TranslationToggle(sessioncanvas.TranslationToggleOptions{
					View:     d.sessionView.Get,
					OnChange: d.setSessionView,
				}).Key("translation-demo-session-toggle")
			})
		})

		// User message bubble with verbatim protected tag and in-place toggle.
		userText := func() string {
			locale := c.Locale()
			if d.userOriginal.Get() {
				return galleryText(locale, "translationDemoUserSentEN")
			}
			return galleryText(locale, "translationDemoUserNative")
		}
		speechbubble.Bubble(speechbubble.Options{
			Text:      userText,
			Alignment: speechbubble.End,
			Metadata: func() string {
				locale := c.Locale()
				if d.userOriginal.Get() {
					return galleryText(locale, "translationDemoUserMetaEN")
				}
				return galleryText(locale, "translationDemoUserMetaNative")
			},
			InlineTagsReader: func() []speechbubble.InlineTag {
				locale := c.Locale()
				return verbatimTagForLiteral(
					userText(),
					galleryText(locale, "translationDemoLiteral"),
					galleryText(locale, "translationDemoVerbatimDetail"),
				)
			},
			OnInlineTagClick: func(tag speechbubble.InlineTag) {
				d.clickedTagNote.Set(tag.Label + " · " + tag.Detail)
			},
			Actions: func() {
				button.CopyButton(liveGallery("bubbleCopy"), userText, button.CopyButtonOptions{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				}).Key("translation-user-copy")
				translationActionToggle("translation-user-toggle", speechbubble.TranslationToggleOptions{
					ShowingOriginal:     d.userOriginal.Get,
					ShowOriginalLabel:   liveGallery("translationDemoViewSentEN"),
					ShowTranslatedLabel: liveGallery("translationDemoViewUserNative"),
					OnToggle:            func() { d.userOriginal.Set(!d.userOriginal.Peek()) },
				}, ui.Element{})
			},
		}).Key("translation-demo-user-bubble")

		// Translated thinking tool card inside the conversation timeline.
		toolcall.Thinking(d.thinkExpanded, toolcall.ThinkingOptions{
			OriginalSummary:   liveGallery("thinkingDemoReadyOrigSummary"),
			TranslatedSummary: liveGallery("thinkingDemoReadyTransSummary"),
			Status:            liveGallery("thinkingDemoStatusDone"),
			Elapsed:           prop.Str("12.0s"),
			Succeeded:         prop.True,
			TranslationReady:  prop.True,
			View:              d.thinkView.Get,
			OnViewChange:      d.thinkView.Set,
			Style:             toolcall.Soft,
			Detail:            thinkingBody("thinkingDemoReadyOrigBody", "thinkingDemoReadyTransBody"),
		}).Key("translation-demo-thinking-card")

		// Assistant reply paired with RoundMetrics and turn actions.
		activeReply := func() string {
			if d.replyView.Get() == sessioncanvas.TranslationViewOriginal {
				return replyOrig()
			}
			return replyTrans()
		}
		reply := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl))
		reply.Children(func() {
			sessioncanvas.Reply(nil, replyOrig, sessioncanvas.ReplyOptions{
				Flow:                    &d.replyFlow,
				TranslatedSource:        replyTrans,
				TranslationReady:        prop.True,
				TranslationView:         d.replyView.Get,
				OnTranslationViewChange: d.replyView.Set,
				HideTranslationAction:   true,
			}).Key("translation-demo-reply")

			look := button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}
			working.RoundMetrics(
				func() working.MetricsSnapshot { return d.roundSnapshot(c.Locale()) },
				func() working.MetricsRef { return translationDemoRoundRef },
				working.MetricsOptions{
					Actions: func() {
						button.CopyButton(liveText(roundMetricsCopy, "ActionCopy"), activeReply, button.CopyButtonOptions{
							Style: look,
						}).Key("translation-reply-copy")
						button.IconButton(liveText(roundMetricsCopy, "ActionFork"), icons.GitFork(), look).Key("translation-reply-fork").OnClick(func() {
							d.forkCount.Set(d.forkCount.Peek() + 1)
						})
						translationActionToggle("translation-reply-toggle", speechbubble.TranslationToggleOptions{
							ShowingOriginal: func() bool { return d.replyView.Get() == sessioncanvas.TranslationViewOriginal },
							OnToggle: func() {
								if d.replyView.Peek() == sessioncanvas.TranslationViewOriginal {
									d.replyView.Set(sessioncanvas.TranslationViewTranslated)
								} else {
									d.replyView.Set(sessioncanvas.TranslationViewOriginal)
								}
							},
						}, reply)
					},
				},
			).Key("translation-demo-round-metrics")

			ui.Show(func() bool { return d.forkCount.Get() > 0 }, func() {
				ui.Text(func() string {
					return fmt.Sprintf("%s (#%d)", roundMetricsCopy(c.Locale(), "FeedbackForked"), d.forkCount.Get())
				}).Style(paintutil.MutedCaption(tokens)).Role(ui.RoleStatus)
			})
		})
	})
}

func renderSpeechBubbleTranslationPreview() {
	c := ui.Current()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
		speechbubble.Bubble(speechbubble.Options{
			Text:         liveGallery("translationDemoUserNative"),
			Metadata:     prop.Str("23:18"),
			MaxWidth:     260,
			PreviewLines: 3,
			InlineTagsReader: func() []speechbubble.InlineTag {
				locale := c.Locale()
				return verbatimTagForLiteral(
					galleryText(locale, "translationDemoUserNative"),
					galleryText(locale, "translationDemoLiteral"),
					galleryText(locale, "translationDemoVerbatimDetail"),
				)
			},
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
