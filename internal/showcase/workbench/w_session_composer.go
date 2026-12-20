package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/working"
)

type wbUsageSnap struct {
	remaining float64
	known     bool
}

type wbComposerBindings struct {
	items      ui.Reader[*[]composer.CompletionItem]
	categories []composer.CompletionCategory
	actions    []composer.ToolbarAction
	usage      ui.Reader[wbUsageSnap]
}

func newWBComposerBindings(
	locale string,
	readFiles func() []string,
	readUsage func() wbUsageSnap,
) wbComposerBindings {
	files := ui.NewMemoFunc(func() *[]string {
		return new(readFiles())
	}, func(a, b *[]string) bool { return stringSlicesEqual(*a, *b) })
	items := ui.NewMemo(func() *[]composer.CompletionItem {
		return new(sessionCompletionItems(locale, *files.Get()))
	})
	return wbComposerBindings{
		items:      items,
		categories: sessionCompletionCategories(locale),
		actions:    sessionToolbarActions(locale),
		usage:      ui.NewMemo(readUsage),
	}
}

func wbProviderUsage(exec *sessionExecutionState, lookup func(string) (float64, bool)) wbUsageSnap {
	if lookup == nil {
		return wbUsageSnap{}
	}
	id := exec.activeModel().ProviderID
	if id == "" {
		id = exec.provider
	}
	if id == "" {
		return wbUsageSnap{}
	}
	remaining, known := lookup(id)
	return wbUsageSnap{remaining: remaining, known: known}
}

func (b wbComposerBindings) usageBorder(enabled bool) composer.UsageBorderOptions {
	return composer.UsageBorderOptions{
		Enabled:   enabled,
		Remaining: func() float64 { return b.usage.Get().remaining },
		Unknown:   func() bool { return !b.usage.Get().known },
	}
}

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
	shared := newWBComposerBindings(locale, func() []string {
		if o.WorkspaceFilesFunc != nil {
			return o.WorkspaceFilesFunc()
		}
		return o.WorkspaceFiles
	}, func() wbUsageSnap {
		// The usage border follows the selected model, even when the picker is
		// browsing another provider.
		state.executionRevision.Get()
		return wbProviderUsage(&state.exec, o.ProviderRemaining)
	})
	// Elapsed time updates the working bar independently of the editor.
	running := ui.NewMemo(func() bool { return state.working.turn.Get().running() })
	compact := func() {
		if current() {
			state.requestCompaction(locale)
		}
	}
	opts := composer.Options{
		Placeholder: prop.Str(o.Placeholder),
		Status: func() composer.Status {
			switch {
			case state.compaction.Get().Phase == meter.ContextCompactionRunning:
				return composer.StatusSubmitting
			case running.Get():
				return composer.StatusStreaming
			default:
				return composer.StatusIdle
			}
		},
		SubmitShortcut:     composer.SubmitEnter,
		SendModeVisibility: composer.SendModeHidden,
		MinLines:           2,
		MaxLines:           6,
		ExpandedHeight:     func() float32 { return sessionExpandedHeight },
		CollapseOnSubmit:   true,
		EscapeStop:         composer.EscapeStopDouble,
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
				state.queuePaused.Set(true)
				state.endReply(ui.Current().Now(), working.ExecutionStopped)
			}
		},
		DraftBox:    composer.DraftBoxOptions{Slots: 2},
		Voice:       state.voiceOptions(current),
		Dock:        composer.DockOptions{ShowReferences: prop.True},
		Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: state.files, InlineAnchors: prop.True},
		Completion: composer.CompletionOptions{
			Items:      func() []composer.CompletionItem { return *shared.items.Get() },
			Categories: func() []composer.CompletionCategory { return shared.categories },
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
			Actions:   func() []composer.ToolbarAction { return shared.actions },
			Execution: state.exec.options(locale, current, state.executionRevision),
			Context: composer.ContextOptions{
				State:        state.context,
				ReserveLabel: wbProp(locale, "预留输出", "Reserve"),
				OnCompact:    compact,
			},
		},
		UsageBorder: shared.usageBorder(!o.HideUsageBorder && o.ProviderRemaining != nil),
		Orchestration: composer.OrchestrationOptions{
			Enabled: true, Placement: composer.OrchestrationAboveTopTray,
			Paused: state.queuePaused.Get,
			OnPausedChange: func(paused bool) {
				if current() {
					state.queuePaused.Set(paused)
					state.publishProgress()
					state.dispatchNext(locale)
				}
			},
			OnChange: func() {
				if current() {
					state.dispatchNext(locale)
				}
			},
			OnSteer: func(block composer.TurnBlock) {
				if current() {
					state.dispatchBlock(locale, block)
				}
			},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			if current() {
				handleSessionSubmit(state, locale, ev)
			}
		},
	}
	if o.PlanTint {
		opts.PlanTint = func() theme.Tint { return theme.TintPercent(60) }
	}
	composer.Composer(&state.composer, opts).Key("session-composer")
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
			state.requestCompaction(locale)
			return
		} else if cmd == "/plan" && args == "" {
			state.clearSubmittedDraft()
			state.togglePlan()
			return
		}
	}
	if !state.submitMessage(locale, ev) {
		return
	}

	state.clearSubmittedDraft()
	if state.files != nil {
		state.files.Clear()
	}
}
