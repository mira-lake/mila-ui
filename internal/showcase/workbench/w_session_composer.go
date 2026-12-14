package workbench

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// The usage border follows the selected model, even when the picker is
	// browsing another provider.
	type usageSnap struct {
		remaining float64
		known     bool
	}
	usage := ui.NewMemo(func() usageSnap {
		state.executionRevision.Get()
		id := state.exec.activeModel().ProviderID
		if id == "" {
			id = state.exec.provider
		}
		if o.ProviderRemaining != nil && id != "" {
			remaining, known := o.ProviderRemaining(id)
			return usageSnap{remaining: remaining, known: known}
		}
		return usageSnap{}
	})
	// Elapsed time updates the working bar independently of the editor.
	running := ui.NewMemo(func() bool { return state.working.turn.Get().running() })
	compact := func() {
		if current() {
			state.startCompaction(locale)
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
				state.working.stopTurn(ui.Current().Now())
			}
		},
		DraftBox:    composer.DraftBoxOptions{Slots: 2},
		Voice:       state.voiceOptions(current),
		Dock:        composer.DockOptions{ShowReferences: prop.True},
		Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: state.files, InlineAnchors: prop.True},
		Completion: composer.CompletionOptions{
			Items:      func() []composer.CompletionItem { return *items.Get() },
			Categories: func() []composer.CompletionCategory { return sessionCompletionCategories(locale) },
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
			Actions:   func() []composer.ToolbarAction { return sessionToolbarActions(locale) },
			Execution: state.exec.options(locale, current, state.executionRevision),
			Context: composer.ContextOptions{
				State:        state.context,
				ReserveLabel: wbProp(locale, "预留输出", "Reserve"),
				OnCompact:    compact,
			},
		},
		UsageBorder: composer.UsageBorderOptions{
			Enabled:   !o.HideUsageBorder && o.ProviderRemaining != nil,
			Remaining: func() float64 { return usage.Get().remaining },
			Unknown:   func() bool { return !usage.Get().known },
		},
		Orchestration: composer.OrchestrationOptions{Enabled: true, Placement: composer.OrchestrationAboveTopTray},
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
