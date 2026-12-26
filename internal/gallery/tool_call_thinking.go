package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

const toolCallThinkingID = "tool-call-thinking"

type toolCallThinkingDemo struct {
	initialized bool
	globalView  *ui.Signal[string]
	simReady    *ui.Signal[bool]
	elapsed     *ui.Signal[int]
	expPending  *ui.Signal[bool]
	expRead     *ui.Signal[bool]
	expReady    *ui.Signal[bool]
	expEdit     *ui.Signal[bool]
	expPlan     *ui.Signal[bool]
	expOriginal *ui.Signal[bool]
	expFailed   *ui.Signal[bool]
	viewPending *ui.Signal[toolcall.TranslationView]
	viewReady   *ui.Signal[toolcall.TranslationView]
	viewOrig    *ui.Signal[toolcall.TranslationView]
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
	d.elapsed = ui.NewSignal(18)
	d.expPending = ui.NewSignal(false)
	d.expRead = ui.NewSignal(false)
	d.expReady = ui.NewSignal(true)
	d.expEdit = ui.NewSignal(false)
	d.expPlan = ui.NewSignal(false)
	d.expOriginal = ui.NewSignal(false)
	d.expFailed = ui.NewSignal(false)
	d.viewPending = ui.NewSignal(toolcall.TranslationViewTranslated)
	d.viewReady = ui.NewSignal(toolcall.TranslationViewTranslated)
	d.viewOrig = ui.NewSignal(toolcall.TranslationViewOriginal)
	d.readCode = &codeblock.State{}
	d.readCode.SetLineNumbers(true)
	d.editCode = &codeblock.State{}
	d.editCode.SetLineNumbers(true)
}

func (d *toolCallThinkingDemo) applyGlobal(mode string) {
	d.globalView.Set(mode)
	target := toolcall.TranslationViewTranslated
	if mode == "original" {
		target = toolcall.TranslationViewOriginal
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
			toolcall.Thinking(nil, toolcall.ThinkingOptions{
				OriginalSummary:   liveGallery("thinkingDemoReadyOrigSummary"),
				TranslatedSummary: liveGallery("thinkingDemoReadyTransSummary"),
				Elapsed:           prop.Str("1m 24s"),
				Succeeded:         prop.True,
				TranslationReady:  prop.True,
				Style:             toolcall.Soft,
			})
		})
		return
	}

	const samplePath = "x/toolcall/header.go"
	const sampleReadSource = "metadata.mount(&alive)\nlayout.mountElapsed(o.Elapsed, env.tokens)\nmountToolHeaderStatusSlot(state, statusLabel, split, anim.reveal, trailing, mark)"
	const sampleEditDiff = "@@ -108,2 +108,2 @@\n-layout.mountElapsed(o.Elapsed, env.tokens)\n metadata.mount(&alive)\n+layout.mountElapsed(o.Elapsed, env.tokens)"
	editStats := &toolcall.DiffStats{Added: 18, Deleted: 4}

	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(760), style.Gap(theme.SpaceGroup))
	bindElapsedClock(stage, func() int {
		if d.simReady.Get() {
			return 0
		}
		return 1
	}, nil, func(steps int) { d.elapsed.Set(d.elapsed.Peek() + steps) })
	stage.Children(func() {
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
				if d.simReady.Peek() {
					d.elapsed.Set(18)
				}
				d.simReady.Set(!d.simReady.Peek())
			})
		})

		ui.DynamicOn(c.Locale, func(locale string) {
			nameWidth := sessionToolNameWidth(locale)
			planSteps := exercisePlan(locale, 3)

			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
				// Card 1: Running thinking card (transitions to settled translated mark without shifting Elapsed).
				toolcall.Thinking(d.expPending, toolcall.ThinkingOptions{
					OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoWaitOrigSummary")),
					TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoWaitTransSummary")),
					Status: func() string {
						if d.simReady.Get() {
							return galleryText(locale, "thinkingDemoStatusDone")
						}
						return galleryText(locale, "thinkingDemoStatusWaiting")
					},
					Elapsed:          func() string { return toolCallElapsed(time.Duration(d.elapsed.Get()) * time.Second) },
					Busy:             func() bool { return !d.simReady.Get() },
					Succeeded:        func() bool { return d.simReady.Get() },
					TranslationReady: func() bool { return d.simReady.Get() },
					HideStatusText:   prop.True,
					NameWidth:        nameWidth,
					View:             d.viewPending.Get,
					OnViewChange:     d.viewPending.Set,
					Style:            toolcall.Soft,
					Detail:           thinkingBody("thinkingDemoWaitOrigBody", "thinkingDemoWaitTransBody"),
				}).Key("thinking-card-pending")

				// Sibling Read card: aligns Name, Summary, Elapsed, status dot, and chevron with Thinking.
				toolcall.ToolCall(d.expRead, toolcall.Options{
					Name:      prop.Str(galleryText(locale, "callTraceRead")),
					NameWidth: nameWidth,
					Icon:      icons.FileText(),
					IconTone:  toolcall.IconInspect,
					Summary:   prop.Str(samplePath),
					Status:    prop.Str(galleryText(locale, "callDone")),
					Elapsed:   prop.Str("0.4s"),
					Succeeded: prop.True,
					Style:     toolcall.Soft,
					Detail: func() {
						codeblock.CodeBlock(d.readCode, sampleReadSource, codeblock.Options{
							Title: prop.Str(samplePath), Language: prop.Str("go"), Controls: true, Copy: true, Embedded: true,
						})
					},
				}).Key("thinking-sibling-read")

				// Card 2: Settled thinking card with translation ready (expanded by default).
				toolcall.Thinking(d.expReady, toolcall.ThinkingOptions{
					OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoReadyOrigSummary")),
					TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoReadyTransSummary")),
					Status:            prop.Str(galleryText(locale, "thinkingDemoStatusDone")),
					Elapsed:           prop.Str("1m 24s"),
					Succeeded:         prop.True,
					TranslationReady:  prop.True,
					NameWidth:         nameWidth,
					View:              d.viewReady.Get,
					OnViewChange:      d.viewReady.Set,
					Style:             toolcall.Soft,
					Detail:            thinkingBody("thinkingDemoReadyOrigBody", "thinkingDemoReadyTransBody"),
				}).Key("thinking-card-ready")

				// The edit card retains its independent diff action.
				diffAction := makeFileDiffAction(locale, samplePath, func() {
					d.expEdit.Set(!d.expEdit.Peek())
				})
				toolcall.ToolCall(d.expEdit, toolcall.Options{
					Name:           prop.Str(galleryText(locale, "callHeadEditName")),
					NameWidth:      nameWidth,
					Icon:           icons.FilePenLine(),
					IconTone:       toolcall.IconMutate,
					Summary:        prop.Str(samplePath),
					DiffStats:      func() *toolcall.DiffStats { return editStats },
					Status:         prop.Str(galleryText(locale, "callDone")),
					Elapsed:        prop.Str("1.2s"),
					Succeeded:      prop.True,
					TrailingAction: func() *toolcall.Action { return diffAction },
					Style:          toolcall.Soft,
					Detail: func() {
						codeblock.CodeBlock(d.editCode, sampleEditDiff, codeblock.Options{
							Title: prop.Str(samplePath), Language: prop.Str("diff"), Controls: true, Copy: true, Embedded: true,
						})
					},
				}).Key("thinking-sibling-edit")

				// Sibling Plan card: shares the same 16-DIP ResultMark slot at rest.
				toolcall.ToolCall(d.expPlan, toolcall.Options{
					Name:       prop.Str(galleryText(locale, "callPlanName")),
					NameWidth:  nameWidth,
					Icon:       icons.ListTodo(),
					IconTone:   toolcall.IconThink,
					Summary:    prop.Str(planSteps.summary(locale, nil)),
					Status:     prop.Str(galleryText(locale, "callPlanRecorded")),
					Elapsed:    prop.Str("0.3s"),
					Succeeded:  prop.True,
					ResultMark: toolCallPlanMark(planSteps.completed(), len(planSteps)),
					Style:      toolcall.Soft,
					Detail:     planSteps.render,
				}).Key("thinking-sibling-plan")

				// Card 3: Settled thinking card currently switched to original text.
				toolcall.Thinking(d.expOriginal, toolcall.ThinkingOptions{
					OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoOrigOrigSummary")),
					TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoOrigTransSummary")),
					Status:            prop.Str(galleryText(locale, "thinkingDemoStatusDone")),
					Elapsed:           prop.Str("42.0s"),
					Succeeded:         prop.True,
					TranslationReady:  prop.True,
					NameWidth:         nameWidth,
					View:              d.viewOrig.Get,
					OnViewChange:      d.viewOrig.Set,
					Style:             toolcall.Soft,
					Detail:            thinkingBody("thinkingDemoOrigOrigBody", "thinkingDemoOrigTransBody"),
				}).Key("thinking-card-original")

				toolcall.Thinking(d.expFailed, toolcall.ThinkingOptions{
					OriginalSummary:  liveGallery("thinkingDemoFailedSummary"),
					Elapsed:          prop.Str("26.0s"),
					Failed:           prop.True,
					TranslationReady: prop.False,
					NameWidth:        nameWidth,
					Style:            toolcall.Soft,
					Detail:           thinkingBody("thinkingDemoFailedBody", ""),
				}).Key("thinking-card-failed")
			})
		})
	})
}

// Render short traces on the enclosing card surface.
func thinkingBody(original, translated string) func(toolcall.TranslationView) {
	return func(view toolcall.TranslationView) {
		key := original
		if view == toolcall.TranslationViewTranslated && translated != "" {
			key = translated
		}
		options := markdown.ReadingMarkdown()
		options.Theme.FontSize = 13
		nativemd.View(liveGallery(key), &options).Element.Style(style.Width(style.Fill), style.MinWidth(0))
	}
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
