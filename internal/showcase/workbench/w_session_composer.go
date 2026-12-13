package workbench

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (state *sessionViewState) togglePlan() {
	state.composer.PlanMode = !state.composer.PlanMode
	state.composer.Refresh()
}

func (state *sessionViewState) modelLabel() string {
	state.executionRevision.Get()
	return state.exec.activeModelShortLabel()
}

func renderSessionComposer(state *sessionViewState, o sessionViewOptions, locale string) {
	mount := state.mounted
	current := func() bool { return state.mounted == mount }
	files := ui.NewMemoFunc(func() *[]string {
		if o.WorkspaceFilesFunc != nil {
			return new(o.WorkspaceFilesFunc())
		}
		return new(o.WorkspaceFiles)
	}, func(a, b *[]string) bool { return slices.Equal(*a, *b) })
	items := ui.NewMemo(func() *[]composer.CompletionItem {
		return new(sessionCompletionItems(locale, *files.Get()))
	})
	execution := ui.NewMemo(func() *composer.ExecutionOptions {
		state.executionRevision.Get()
		return new(launchExecutionOptions(state.exec.options(locale), current, state.executionRevision))
	})
	// The usage border follows the selected model, even when the picker is
	// browsing another provider.
	usage := ui.NewMemoFunc(func() *composer.UsageBorderOptions {
		state.executionRevision.Get()
		id := state.exec.activeModel().ProviderID
		if id == "" {
			id = state.exec.provider
		}
		var remaining float64
		var known bool
		if o.ProviderRemaining != nil && id != "" {
			remaining, known = o.ProviderRemaining(id)
		}
		return &composer.UsageBorderOptions{Enabled: known && !o.HideUsageBorder, Remaining: remaining, Unknown: !known}
	}, func(a, b *composer.UsageBorderOptions) bool { return *a == *b })
	// Elapsed time updates the working bar independently of the editor.
	running := ui.NewMemo(func() bool { return state.working.turn.Get().running() })
	compact := func() {
		if current() {
			state.startCompaction(locale)
		}
	}
	base := composer.Options{
		Placeholder:        o.Placeholder,
		SubmitShortcut:     composer.SubmitEnter,
		SendModeVisibility: composer.SendModeHidden,
		MinLines:           2,
		MaxLines:           6,
		ExpandedHeight:     sessionExpandedHeight,
		CollapseOnSubmit:   true,
		EscapeStop:         composer.EscapeStopDouble,
		ReduceMotion:       o.ReduceMotion,
		OnEditor: func(editor *ui.TextAreaElement) {
			ui.OnCleanup(func() {
				// Stop the native caret timer when this draft leaves the window.
				editor.ReadOnly(true)
			})
			if current() {
				state.bindDictation(editor, locale)
			}
		},
		TopTray: func() { renderSessionWorkingTray(state, o, locale) },
		OnStop: func() {
			if current() {
				state.working.stopTurn(ui.Current().Now())
			}
		},
		DraftBox:    composer.DraftBoxOptions{Slots: 2},
		Dock:        composer.DockOptions{ShowReferences: true},
		Attachments: composer.AttachmentOptions{Enabled: true, Files: state.files, InlineAnchors: true},
		Completion: composer.CompletionOptions{
			Categories: sessionCompletionCategories(locale),
			OnCommand: func(item composer.CompletionItem, _ string) {
				if !current() {
					return
				}
				switch item.ID {
				case "cmd-plan":
					state.togglePlan()
				case "cmd-compact":
					compact()
				}
			},
		},
		Toolbar: composer.ToolbarOptions{
			Actions: sessionToolbarActions(locale),
			Context: composer.ContextOptions{
				State:        state.context,
				Buffer:       &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
				ReserveLabel: wbText(locale, "预留输出", "Reserve"),
				ReduceMotion: o.ReduceMotion,
				OnCompact:    compact,
			},
		},
		Orchestration: composer.OrchestrationOptions{Enabled: true, Placement: composer.OrchestrationAboveTopTray},
		OnSubmit: func(ev composer.SubmitEvent) {
			if current() {
				handleSessionSubmit(state, locale, ev)
			}
		},
	}
	if o.PlanTint {
		base.PlanTint = theme.TintPercent(60)
	}
	composer.Composer(&state.composer, composer.Options{OptionsFunc: func() composer.Options {
		opts := base
		opts.Voice = state.voiceOptions(current)
		opts.UsageBorder = *usage.Get()
		opts.Completion.Items = *items.Get()
		opts.Toolbar.Execution = *execution.Get()
		opts.Toolbar.Context.Compaction = *state.compaction.Get()
		switch {
		case opts.Toolbar.Context.Compaction.Phase == meter.ContextCompactionRunning:
			opts.Status = composer.StatusSubmitting
		case running.Get():
			opts.Status = composer.StatusStreaming
		}
		return opts
	}}).Key("session-composer")
}

func (state *sessionViewState) clearSubmittedDraft() {
	state.voice.Set(&sessionVoice{})
	state.composer.ClearDraft()
}

func handleSessionSubmit(state *sessionViewState, locale string, ev composer.SubmitEvent) {
	hasAttachments := len(ev.Attachments) > 0 || len(ev.DraftAttachments) > 0 || len(ev.PastedSnippets) > 0
	if !hasAttachments {
		if cmd, args := splitSessionCommand(ev.Text); cmd == "/compact" && args == "" {
			state.clearSubmittedDraft()
			state.startCompaction(locale)
			return
		} else if cmd == "/plan" && args == "" {
			state.clearSubmittedDraft()
			state.togglePlan()
			return
		}
	}
	if !state.transcript.appendSubmitEvent(ev) {
		return
	}
	state.working.startTurn()
	state.clearSubmittedDraft()
	if state.files != nil {
		state.files.Clear()
	}
}
