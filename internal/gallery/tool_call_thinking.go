package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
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
	expReady    *ui.Signal[bool]
	expOriginal *ui.Signal[bool]
	viewPending *ui.Signal[card.TranslationView]
	viewReady   *ui.Signal[card.TranslationView]
	viewOrig    *ui.Signal[card.TranslationView]
}

func (d *toolCallThinkingDemo) init() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.globalView = ui.NewSignal("translated")
	d.simReady = ui.NewSignal(false)
	d.expPending = ui.NewSignal(false)
	d.expReady = ui.NewSignal(true)
	d.expOriginal = ui.NewSignal(false)
	d.viewPending = ui.NewSignal(card.TranslationViewTranslated)
	d.viewReady = ui.NewSignal(card.TranslationViewTranslated)
	d.viewOrig = ui.NewSignal(card.TranslationViewOriginal)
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
	locale := c.Locale()

	if preview {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(320)).Children(func() {
			card.ThinkingCard(nil, card.ThinkingCardOptions{
				OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoReadyOrigSummary")),
				TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoReadyTransSummary")),
				Elapsed:           prop.Str("1m 24s"),
				Succeeded:         prop.True,
				TranslationReady:  prop.True,
				Style:             card.ToolCallSoft,
			})
		})
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(760), style.Gap(theme.SpaceGroup)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
			segmented.Segmented(d.globalView, []segmented.SegmentOption{
				{ID: "translated", Label: galleryText(locale, "thinkingDemoSegTranslated")},
				{ID: "original", Label: galleryText(locale, "thinkingDemoSegOriginal")},
			}, segmented.Options{
				Size:     button.Small,
				Label:    func() string { return galleryText(locale, "thinkingDemoSegLabel") },
				OnChange: d.applyGlobal,
			})
			ui.Spacer()
			button.Button(func() string {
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

		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
			// Card 1: Running / waiting for completion before translating.
			card.ThinkingCard(d.expPending, card.ThinkingCardOptions{
				OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoWaitOrigSummary")),
				TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoWaitTransSummary")),
				Status: func() string {
					if d.simReady.Get() {
						return galleryText(locale, "thinkingDemoStatusDone")
					}
					return galleryText(locale, "thinkingDemoStatusWaiting")
				},
				Elapsed:          prop.Str("0m 18s"),
				Busy:             func() bool { return !d.simReady.Get() },
				Succeeded:        func() bool { return d.simReady.Get() },
				TranslationReady: func() bool { return d.simReady.Get() },
				HideStatusText:   func() bool { return d.simReady.Get() },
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
					})
				},
			}).Key("thinking-card-pending")

			// Card 2: Settled with translation ready (expanded by default).
			card.ThinkingCard(d.expReady, card.ThinkingCardOptions{
				OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoReadyOrigSummary")),
				TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoReadyTransSummary")),
				Elapsed:           prop.Str("1m 24s"),
				Succeeded:         prop.True,
				TranslationReady:  prop.True,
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
					})
				},
			}).Key("thinking-card-ready")

			// Card 3: Settled, currently toggled to original text.
			card.ThinkingCard(d.expOriginal, card.ThinkingCardOptions{
				OriginalSummary:   prop.Str(galleryText(locale, "thinkingDemoOrigOrigSummary")),
				TranslatedSummary: prop.Str(galleryText(locale, "thinkingDemoOrigTransSummary")),
				Elapsed:           prop.Str("0m 42s"),
				Succeeded:         prop.True,
				TranslationReady:  prop.True,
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
					})
				},
			}).Key("thinking-card-original")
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
