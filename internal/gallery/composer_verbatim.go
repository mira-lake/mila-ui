package gallery

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

const composerVerbatimID = "composer-verbatim"

type verbatimSentMessage struct {
	id         int
	nativeText string
	sentEN     string
	spans      []composer.VerbatimSpan
	showSentEN *ui.Signal[bool]
}

type composerVerbatimDemo struct {
	initialized bool
	locale      string
	Composer    composer.State
	sent        *ui.Signal[*[]verbatimSentMessage]
	nextID      int
	draftText   *ui.Signal[string]
}

func initialVerbatimDraftRefs(text string) []composer.Reference {
	var refs []composer.Reference
	add := func(id string, trigger composer.TriggerKind, category, token, label, subtitle string) {
		idx := strings.Index(text, token)
		if idx < 0 {
			return
		}
		start := utf8.RuneCountInString(text[:idx])
		end := start + utf8.RuneCountInString(token)
		refs = append(refs, composer.Reference{
			ID:        id,
			Trigger:   trigger,
			Category:  category,
			Token:     token,
			FullToken: token,
			Label:     label,
			Subtitle:  subtitle,
			RuneStart: start,
			RuneEnd:   end,
		})
	}
	add("file-button", composer.TriggerMention, "file", "@ui/button/button.go", "button.go", "ui/button/button.go")
	add("skill-verify", composer.TriggerSkill, "skill", "$verify", "verify", "Run verification suite")
	return refs
}

func (d *composerVerbatimDemo) init(locale string) {
	if !d.initialized {
		d.initialized = true
		d.locale = locale
		initial := galleryText(locale, "composerVerbatimInitialDraft")
		d.Composer.ReplaceDraftWithReferences(initial, initialVerbatimDraftRefs(initial))
		d.draftText = ui.NewSignal(initial).OwnedWrite()
		empty := []verbatimSentMessage(nil)
		d.sent = ui.NewSignal(&empty)
		return
	}
	if locale == "" || d.locale == locale {
		return
	}
	prev := galleryText(d.locale, "composerVerbatimInitialDraft")
	if d.draftText.Peek() == prev {
		next := galleryText(locale, "composerVerbatimInitialDraft")
		d.Composer.ReplaceDraftWithReferences(next, initialVerbatimDraftRefs(next))
		d.draftText.Set(next)
	}
	d.locale = locale
}

func (d *composerVerbatimDemo) close() {
	d.Composer.Close()
}

func buildSimulatedEnglishPrompt(plain string, spans []composer.VerbatimSpan) string {
	if len(spans) == 0 {
		return "[Translated English prompt] " + plain
	}
	parts := make([]string, 0, len(spans))
	for _, sp := range spans {
		parts = append(parts, sp.Content)
	}
	return "Apply the requested UI update while keeping verbatim literals: " + strings.Join(parts, ", ")
}

func verbatimTagsForMessage(text string, spans []composer.VerbatimSpan, detail string) []speechbubble.InlineTag {
	if len(spans) == 0 {
		return nil
	}
	tags := make([]speechbubble.InlineTag, 0, len(spans))
	searchFrom := 0
	for i, sp := range spans {
		if sp.Content == "" {
			continue
		}
		if sp.PlainStart >= 0 && sp.PlainEnd <= len(text) && text[sp.PlainStart:sp.PlainEnd] == sp.Content {
			tags = append(tags, speechbubble.InlineTag{
				ID:     fmt.Sprintf("verbatim-%d", i),
				Start:  sp.PlainStart,
				End:    sp.PlainEnd,
				Kind:   speechbubble.TagVerbatim,
				Detail: detail,
			})
			searchFrom = sp.PlainEnd
			continue
		}
		if idx := strings.Index(text[searchFrom:], sp.Content); idx >= 0 {
			start := searchFrom + idx
			tags = append(tags, speechbubble.InlineTag{
				ID:     fmt.Sprintf("verbatim-%d", i),
				Start:  start,
				End:    start + len(sp.Content),
				Kind:   speechbubble.TagVerbatim,
				Detail: detail,
			})
			searchFrom = start + len(sp.Content)
		}
	}
	return tags
}

func renderComposerVerbatim(d *composerVerbatimDemo, preview bool) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.init(locale) })
	tokens := theme.TokensOf()

	if preview {
		composer.Composer(&d.Composer, composer.Options{
			Placeholder:   liveGallery("composerVerbatimPlaceholder"),
			VerbatimWrap:  prop.True,
			DisableExpand: true,
			MinLines:      2,
			MaxLines:      3,
			Toolbar: composer.ToolbarOptions{
				Actions: func() []composer.ToolbarAction {
					return []composer.ToolbarAction{
						composer.KeepVerbatimAction(galleryText(c.Locale(), "composerVerbatimGroup")),
					}
				},
			},
		}).Key("composer-verbatim-preview")
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(760), style.Gap(theme.SpaceGroup)).Children(func() {
		// Sent messages echoed with stripped brackets and purple verbatim chips.
		ui.Show(func() bool { return len(*d.sent.Get()) > 0 }, func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
				ui.For(func() []verbatimSentMessage { return *d.sent.Get() }, func(m verbatimSentMessage) int { return m.id }, func(m verbatimSentMessage) {
					msgText := func() string {
						if m.showSentEN.Get() {
							return m.sentEN
						}
						return m.nativeText
					}
					speechbubble.Bubble(speechbubble.Options{
						Text:      msgText,
						Alignment: speechbubble.End,
						Metadata: func() string {
							locale := c.Locale()
							if m.showSentEN.Get() {
								return galleryText(locale, "translationDemoUserMetaEN")
							}
							return galleryText(locale, "translationDemoUserMetaNative")
						},
						InlineTagsReader: func() []speechbubble.InlineTag {
							return verbatimTagsForMessage(msgText(), m.spans, galleryText(c.Locale(), "translationDemoVerbatimDetail"))
						},
						Actions: func() {
							speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
								ShowingOriginal:     m.showSentEN.Get,
								ShowOriginalLabel:   liveGallery("translationDemoViewSentEN"),
								ShowTranslatedLabel: liveGallery("translationDemoViewUserNative"),
								OnToggle:            func() { m.showSentEN.Set(!m.showSentEN.Peek()) },
							}).Key(fmt.Sprintf("verbatim-sent-toggle-%d", m.id))
						},
					}).Key(fmt.Sprintf("verbatim-sent-%d", m.id))
				})
			})
		})

		// Live extraction inspector showing the exact protected spans detected in the draft.
		ui.Row().Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Wrap(true),
			style.Align(style.Center),
			style.Gap(theme.SpaceInline),
			style.Padding(8, 12),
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
			ui.Text(liveGallery("composerVerbatimLiveLabel")).Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(style.Medium), style.TextColor(tok.Text.Secondary))
			}))
			ui.DynamicOn(d.draftText.Get, func(raw string) {
				_, spans := composer.ExtractVerbatimSpans(raw)
				if len(spans) == 0 {
					ui.Text(liveGallery("composerVerbatimLiveEmpty")).Style(style.Dynamic(func() style.Attr {
						tok := tokens.Get()
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
					}))
					return
				}
				for i, sp := range spans {
					badge.Text(sp.Content, badge.Options{
						Subtle: true,
						Icon:   icons.Lock,
						Size:   badge.Small,
						Color:  func() style.Color { return tokens.Get().Accent.Purple.Mark },
					}).Key(fmt.Sprintf("verbatim-chip-%d", i))
				}
			})
		})

		// Interactive composer with [[...]] auto-pairing and "+" menu "Keep verbatim".
		composer.Composer(&d.Composer, composer.Options{
			Placeholder:    liveGallery("composerVerbatimPlaceholder"),
			SubmitShortcut: composer.SubmitEnter,
			VerbatimWrap:   prop.True,
			Completion: composer.CompletionOptions{
				Items: func() []composer.CompletionItem {
					return []composer.CompletionItem{
						{
							ID:         "file-button",
							Trigger:    composer.TriggerMention,
							Category:   "file",
							Label:      "button.go",
							ShortToken: "ui/button/button.go",
							Subtitle:   "ui/button",
						},
						{
							ID:         "file-thinking",
							Trigger:    composer.TriggerMention,
							Category:   "file",
							Label:      "thinking.go",
							ShortToken: "x/toolcall/thinking.go",
							Subtitle:   "x/toolcall",
						},
						{
							ID:       "skill-verify",
							Trigger:  composer.TriggerSkill,
							Category: "skill",
							Label:    "verify",
							Subtitle: "Run verification suite",
						},
						{
							ID:       "skill-review",
							Trigger:  composer.TriggerSkill,
							Category: "skill",
							Label:    "visual-review",
							Subtitle: "Inspect layout and contrast",
						},
					}
				},
			},
			Toolbar: composer.ToolbarOptions{
				Actions: func() []composer.ToolbarAction {
					locale := c.Locale()
					ctxGroup := galleryText(locale, "composerVerbatimCtxGroup")
					transGroup := galleryText(locale, "composerVerbatimGroup")
					return []composer.ToolbarAction{
						{
							ID:         "mentions",
							Label:      galleryText(locale, "composerVerbatimActionMention"),
							Icon:       icons.AtSign(),
							Shortcut:   "@",
							Group:      ctxGroup,
							Completion: composer.TriggerMention,
						},
						{
							ID:         "skills",
							Label:      galleryText(locale, "composerVerbatimActionSkill"),
							Icon:       icons.WandSparkles(),
							Shortcut:   "$",
							Group:      ctxGroup,
							Completion: composer.TriggerSkill,
						},
						composer.KeepVerbatimAction(transGroup),
					}
				},
			},
			OnTextChange: func(text string) {
				d.draftText.Set(text)
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				plain, spans := composer.ExtractVerbatimSpans(ev.Text)
				plain = strings.TrimSpace(plain)
				if plain == "" {
					return
				}
				d.nextID++
				cur := *d.sent.Peek()
				next := append(append([]verbatimSentMessage(nil), cur...), verbatimSentMessage{
					id:         d.nextID,
					nativeText: plain,
					sentEN:     buildSimulatedEnglishPrompt(plain, spans),
					spans:      spans,
					showSentEN: ui.NewSignal(false),
				})
				d.sent.Set(&next)
				d.Composer.Text = ""
				d.Composer.Refresh()
				d.draftText.Set("")
			},
		}).Key("composer-verbatim-editor")
	})
}

func (s *State) composerVerbatimSections() documentDetail {
	d := &s.Composers.VerbatimForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.VerbatimModule
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:      "verbatim",
			Title:   galleryText(s.locale, "composerVerbatimTitle"),
			Preview: func(_ float32) { renderComposerVerbatim(d, false) },
		}},
		Code: compiledExample("Composer-09"),
	}
}

func composerVerbatimCatalogEntry() CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(composerVerbatimID, "-", "_")
	return CatalogEntry{
		Index:            912,
		ID:               composerVerbatimID,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_verbatim.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerVerbatimSections() },
	}
}
