package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const toolCallThinkingID = "tool-call-thinking"

type toolCallThinkingDemo struct {
	initialized bool
	globalView  *ui.Signal[string]
	simReady    *ui.Signal[bool]
	expPending  *ui.Signal[bool]
	expRead     *ui.Signal[bool]
	expReady    *ui.Signal[bool]
	expEdit     *ui.Signal[bool]
	expPlan     *ui.Signal[bool]
	expOriginal *ui.Signal[bool]
	viewPending *ui.Signal[card.TranslationView]
	viewReady   *ui.Signal[card.TranslationView]
	viewOrig    *ui.Signal[card.TranslationView]
	readCode    *codeblock.State
	editCode    *codeblock.State
}

func (d *toolCallThinkingDemo) init() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.globalView = ui.NewSignal("translated")
	d.simReady = ui.NewSignal(false)
	d.expPending = ui.NewSignal(false)
	d.expRead = ui.NewSignal(false)
	d.expReady = ui.NewSignal(true)
	d.expEdit = ui.NewSignal(false)
	d.expPlan = ui.NewSignal(false)
	d.expOriginal = ui.NewSignal(false)
	d.viewPending = ui.NewSignal(card.TranslationViewTranslated)
	d.viewReady = ui.NewSignal(card.TranslationViewTranslated)
	d.viewOrig = ui.NewSignal(card.TranslationViewOriginal)
	d.readCode = &codeblock.State{}
	d.readCode.SetLineNumbers(true)
	d.editCode = &codeblock.State{}
	d.editCode.SetLineNumbers(true)
}

func (d *toolCallThinkingDemo) applyGlobal(mode string) {
	d.globalView.Set(mode)
	target := card.TranslationViewTranslated
	if mode == "original" {
		target = card.TranslationViewOriginal
	}
	d.viewPending.Set(target)
	d.viewReady.Set(target)
	d.viewOrig.Set(target)
}

func (d *toolCallThinkingDemo) render(preview bool) {
	d.init()
	c := ui.Current()

	if preview {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(320)).Children(func() {
			card.ThinkingCard(nil, card.ThinkingCardOptions{
				OriginalSummary:   liveGallery("thinkingDemoReadyOrigSummary"),
				TranslatedSummary: liveGallery("thinkingDemoReadyTransSummary"),
				Elapsed:           prop.Str("1m 24s"),
				Succeeded:         prop.True,
				TranslationReady:  prop.True,
				Style:             card.ToolCallSoft,
			})
		})
		return
	}

	const samplePath = "ui/card/tool_call_header.go"
	const sampleReadSource = "metadata.mount(&alive)\nlayout.mountElapsed(o.Elapsed, env.tokens)\nmountToolHeaderStatusSlot(state, statusLabel, split, anim.reveal, trailing, mark)"
	const sampleEditDiff = "@@ -108,2 +108,2 @@\n-layout.mountElapsed(o.Elapsed, env.tokens)\n metadata.mount(&alive)\n+layout.mountElapsed(o.Elapsed, env.tokens)"
	editStats := &card.ToolCallDiffStats{Added: 18, Deleted: 4}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(760), style.Gap(theme.SpaceGroup)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
			segmented.Segmented(d.globalView, func() []segmented.SegmentOption {
				locale := c.Locale()
				return []segmented.SegmentOption{
					{ID: "translated", Label: galleryText(locale, "thinkingDemoSegTranslated")},
					{ID: "original", Label: galleryText(locale, "thinkingDemoSegOriginal")},
				}
			}, segmented.Options{
				Size:     button.Small,
				Label:    liveGallery("thinkingDemoSegLabel"),
				OnChange: d.applyGlobal,
			})
			ui.Spacer()
			button.Button(func() string {
				locale := c.Locale()
				if d.simReady.Get() {
					return galleryText(locale, "thinkingDemoResetWaiting")
				}
				return galleryText(locale, "thinkingDemoFinishTranslation")
			}, button.Options{
				Icon: icons.Languages,
				Style: button.Style{
					Variant: button.Neutral,
					Size:    button.Small,
				},
			}).Key("thinking-sim-toggle").OnClick(func() {
				d.simReady.Set(!d.simReady.Peek())
			})
		})

		ui.DynamicOn(c.Locale, func(locale string) {
			nameWidth := sessionToolNameWidth(locale)
			planSteps := exercisePlan(locale, 3)

			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
				// Card 1: Running thinking card (transitions to settled translated mark without shifting Elapsed).
				card.ThinkingCard(d.expPending, card.ThinkingCardOptions{
					OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoWaitOrigSummary")),
					TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoWaitTransSummary")),
					Status: func() string {
						if d.simReady.Get() {
							return galleryText(locale, "thinkingDemoStatusDone")
						}
						return galleryText(locale, "thinkingDemoStatusWaiting")
					},
					Elapsed:          prop.Str("18.0s"),
					Busy:             func() bool { return !d.simReady.Get() },
					Succeeded:        func() bool { return d.simReady.Get() },
					TranslationReady: func() bool { return d.simReady.Get() },
					HideStatusText:   prop.True,
					NameWidth:        nameWidth,
					View:             d.viewPending.Get,
					OnViewChange:     d.viewPending.Set,
					Style:            card.ToolCallSoft,
					Detail: func(v card.TranslationView) {
						key := "thinkingDemoWaitOrigBody"
						if v == card.TranslationViewTranslated {
							key = "thinkingDemoWaitTransBody"
						}
						markdown.Reader(nil, galleryText(locale, key), markdown.MarkdownReaderOptions{
							HideHeader: true,
							BodySize:   13,
						})
					},
				}).Key("thinking-card-pending")

				// Sibling Read card: aligns Name, Summary, Elapsed, status dot, and chevron with ThinkingCard.
				card.ToolCall(d.expRead, card.ToolCallOptions{
					Name:      prop.Str(galleryText(locale, "callTraceRead")),
					NameWidth: nameWidth,
					Icon:      icons.FileText(),
					IconTone:  card.ToolIconInspect,
					Summary:   prop.Str(samplePath),
					Status:    prop.Str(galleryText(locale, "callDone")),
					Elapsed:   prop.Str("0.4s"),
					Succeeded: prop.True,
					Style:     card.ToolCallSoft,
					Detail: func() {
						codeblock.CodeBlock(d.readCode, sampleReadSource, codeblock.Options{
							Title: prop.Str(samplePath), Language: prop.Str("go"), Controls: true, Copy: true, Embedded: true,
						})
					},
				}).Key("thinking-sibling-read")

				// Card 2: Settled thinking card with translation ready (expanded by default).
				card.ThinkingCard(d.expReady, card.ThinkingCardOptions{
					OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoReadyOrigSummary")),
					TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoReadyTransSummary")),
					Status:            prop.Str(galleryText(locale, "thinkingDemoStatusDone")),
					Elapsed:           prop.Str("1m 24s"),
					Succeeded:         prop.True,
					TranslationReady:  prop.True,
					NameWidth:         nameWidth,
					View:              d.viewReady.Get,
					OnViewChange:      d.viewReady.Set,
					Style:             card.ToolCallSoft,
					Detail: func(v card.TranslationView) {
						key := "thinkingDemoReadyOrigBody"
						if v == card.TranslationViewTranslated {
							key = "thinkingDemoReadyTransBody"
						}
						markdown.Reader(nil, galleryText(locale, key), markdown.MarkdownReaderOptions{
							HideHeader: true,
							BodySize:   13,
						})
					},
				}).Key("thinking-card-ready")

				// Sibling Edit card: shares the same hover TrailingAction status-slot behavior.
				diffAction := makeFileDiffAction(locale, samplePath, func() {
					d.expEdit.Set(!d.expEdit.Peek())
				})
				card.ToolCall(d.expEdit, card.ToolCallOptions{
					Name:           prop.Str(galleryText(locale, "callHeadEditName")),
					NameWidth:      nameWidth,
					Icon:           icons.FilePenLine(),
					IconTone:       card.ToolIconMutate,
					Summary:        prop.Str(samplePath),
					DiffStats:      func() *card.ToolCallDiffStats { return editStats },
					Status:         prop.Str(galleryText(locale, "callDone")),
					Elapsed:        prop.Str("1.2s"),
					Succeeded:      prop.True,
					TrailingAction: func() *card.ToolCallAction { return diffAction },
					Style:          card.ToolCallSoft,
					Detail: func() {
						codeblock.CodeBlock(d.editCode, sampleEditDiff, codeblock.Options{
							Title: prop.Str(samplePath), Language: prop.Str("diff"), Controls: true, Copy: true, Embedded: true,
						})
					},
				}).Key("thinking-sibling-edit")

				// Sibling Plan card: shares the same 16-DIP ResultMark slot at rest.
				card.ToolCall(d.expPlan, card.ToolCallOptions{
					Name:       prop.Str(galleryText(locale, "callPlanName")),
					NameWidth:  nameWidth,
					Icon:       icons.ListTodo(),
					IconTone:   card.ToolIconThink,
					Summary:    prop.Str(planSteps.summary(locale, nil)),
					Status:     prop.Str(galleryText(locale, "callPlanRecorded")),
					Elapsed:    prop.Str("0.3s"),
					Succeeded:  prop.True,
					ResultMark: toolCallPlanMark(planSteps.completed(), len(planSteps)),
					Style:      card.ToolCallSoft,
					Detail:     planSteps.render,
				}).Key("thinking-sibling-plan")

				// Card 3: Settled thinking card currently switched to original text.
				card.ThinkingCard(d.expOriginal, card.ThinkingCardOptions{
					OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoOrigOrigSummary")),
					TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoOrigTransSummary")),
					Status:            prop.Str(galleryText(locale, "thinkingDemoStatusDone")),
					Elapsed:           prop.Str("42.0s"),
					Succeeded:         prop.True,
					TranslationReady:  prop.True,
					NameWidth:         nameWidth,
					View:              d.viewOrig.Get,
					OnViewChange:      d.viewOrig.Set,
					Style:             card.ToolCallSoft,
					Detail: func(v card.TranslationView) {
						key := "thinkingDemoOrigOrigBody"
						if v == card.TranslationViewTranslated {
							key = "thinkingDemoOrigTransBody"
						}
						markdown.Reader(nil, galleryText(locale, key), markdown.MarkdownReaderOptions{
							HideHeader: true,
							BodySize:   13,
						})
					},
				}).Key("thinking-card-original")
			})
		})
	})
}

func (s *State) toolCallThinkingOwner() *toolCallThinkingDemo {
	if s.Browser.ModuleStageOnly {
		return &s.moduleToolCallThinking
	}
	return &s.toolCallThinking
}

func toolCallThinkingEntry() CatalogEntry {
	return toolCallEntry(910, toolCallThinkingID, "thinkingDemoSectionTitle", "tool_call_thinking.go", func(s *State) {
		s.toolCallThinkingOwner().render(false)
	})
}
