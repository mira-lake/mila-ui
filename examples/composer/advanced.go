package composerexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/todo"
	"github.com/mira-lake/mila-ui/x/working"
)

// Composer05 demonstrates Composer with a docked WorkingBar TopTray and trailing Todo, Goal, and TaskMonitor popovers.
//
//mila:example Composer-05
func Composer05(
	model *UtilityRailModel,
	pauseGoal, resumeGoal, cancelGoal func(),
	openTaskLog, stopTask func(string),
	handleSubmit func(composer.SubmitEvent),
) {
	// Retain model.Composer (call Close on permanent retirement) and transient popover states
	// model.Todo, model.Goal, model.TasksPopover, and model.Context (call Dismiss on teardown, or model.Close()).
	composer.Composer(&model.Composer, composer.Options{
		TopTray: func() {
			working.Bar(model.WorkingData, working.BarOptions{
				Docked: true,
				Trailing: func() {
					todo.Popover(&model.Todo, model.Todos.Get, todo.Options{})
					goal.Popover(&model.Goal, goal.Options{
						Status:   model.GoalStatus.Get,
						Title:    model.GoalTitle.Get,
						OnPause:  pauseGoal,
						OnResume: resumeGoal,
						OnCancel: cancelGoal,
					})
					taskmonitor.Popover(&model.TasksPopover, model.Tasks.Get, taskmonitor.Options{
						ProcessMode:        true,
						PreferAboveCompact: true,
						OnOpen:             openTaskLog,
						OnStop:             stopTask,
					})
				},
			})
		},
		Toolbar: composer.ToolbarOptions{
			Execution: model.Execution,
			Context:   composer.ContextOptions{State: model.Context},
		},
		OnSubmit: handleSubmit,
	}).Key("chat-composer")
}

// Composer06 demonstrates input orchestration rail above TopTray with pause/resume, steer, and queued submissions.
//
//mila:example Composer-06
func Composer06(
	model *OrchestrationModel,
	prefs OrchestrationPrefs,
	dispatchImmediateTurn func(composer.TurnBlock),
	showBarrierToast func(string),
	steerImmediate func(composer.SubmitEvent),
	stopActiveTurn func(),
) {
	// Retain model on the owning window; on permanent retirement (not temporary hide),
	// close model.Composer and dismiss external model.Context (or call model.Close()).
	// Default placement: single-row ghost orchestration rail above TopTray with master pause/resume and batch cards.
	composer.Composer(&model.Composer, composer.Options{
		Status:             model.Status,
		SendLabel:          model.SendLabel,
		SendHint:           model.SendHint,
		SendModeVisibility: composer.SendModeHidden,
		SubmitShortcut:     composer.SubmitEnter,
		MinLines:           3,
		TopTray:            model.TopTray,
		Orchestration: composer.OrchestrationOptions{
			Enabled:             prefs.QueueEnabled,
			Placement:           composer.OrchestrationAboveTopTray,
			Paused:              model.QueuePaused.Get,
			HasInFlightWork:     model.IsRunning,
			HideBatchCards:      !prefs.ShowBatchCards,
			OnPausedChange:      func(p bool) { model.QueuePaused.Set(p) },
			OnSteer:             dispatchImmediateTurn,
			SteerDisabledReason: model.SteerDisabledReason,
			OnReject:            showBarrierToast,
		},
		Toolbar: composer.ToolbarOptions{
			Execution: model.Execution,
			Context:   composer.ContextOptions{State: model.Context},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			if ev.Mode == composer.SendModeSteer {
				steerImmediate(ev)
				return
			}
			model.Composer.EnqueueSubmissionWithPolicy(
				ev,
				composer.TurnSourceUser, prefs.Priority, prefs.AutoMergeCallbacks,
			)
			model.Composer.ClearDraft()
		},
		OnStop: func() {
			stopActiveTurn()
			model.QueuePaused.Set(true)
		},
	}).Key("chat-composer")
}

// Composer07 demonstrates the complete conversation composer combining toolbar, top tray, attachments, completion, and orchestration.
//
//mila:example Composer-07
func Composer07(
	model *ConversationModel,
	prefs ConversationPrefs,
	steerPending func(composer.TurnBlock),
	send func(composer.SubmitEvent),
	stopCurrentTurn func(),
) {
	// Retain model on the owning window; on permanent retirement (not temporary hide),
	// close model.Draft and external model.Files (or call model.Close()).
	composer.Composer(&model.Draft, composer.Options{
		SendModeVisibility: composer.SendModeHidden,
		Status:             model.Status,
		SubmitShortcut:     prefs.SubmitShortcut,
		CollapseOnSubmit:   prefs.CollapseOnSubmit,
		EscapeStop:         prefs.EscapeStop,
		UsageBorder:        composer.UsageBorderOptions{Enabled: true, Remaining: model.ActiveModelRemaining},
		PlanTint:           func() theme.Tint { return prefs.PlanTint },
		Completion:         model.Completion,
		Attachments: composer.AttachmentOptions{
			Enabled:                  prop.True,
			Files:                    model.Files,
			DisableLongPasteCollapse: prop.Flag(prefs.DisableLongPasteCollapse),
			InlineAnchors:            prop.Flag(prefs.InlineAnchors),
		},
		Toolbar: model.Toolbar,
		TopTray: model.TopTray,
		Orchestration: composer.OrchestrationOptions{
			Enabled:   true,
			Placement: composer.OrchestrationAboveTopTray,
			OnSteer:   steerPending,
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			if model.ShouldEnqueue(ev) {
				model.Draft.EnqueueSubmission(ev)
			} else {
				send(ev)
			}
			model.Draft.ClearDraft()
		},
		OnStop: stopCurrentTurn,
	})
}

// Composer08 demonstrates binding host-owned composer preferences directly onto composer.Options.
//
//mila:example Composer-08
func Composer08(
	model *SettingsModel,
	prefs SettingsPrefs,
	setQueuePaused func(bool),
	sendMessage func(composer.SubmitEvent),
	stopTurn func(),
) {
	// Retain model on the owning window; on permanent retirement (not temporary hide),
	// close model.Composer and external model.Files, and dismiss model.Viewer (or call model.Close()).
	// Bind host settings state directly to composer.Options; Composer owns zero persistence.
	composer.Composer(&model.Composer, composer.Options{
		Status:           model.Status,
		SubmitShortcut:   prefs.SubmitShortcut,
		CollapseOnSubmit: prefs.CollapseOnSubmit,
		EscapeStop:       prefs.EscapeStop,
		DraftBox: composer.DraftBoxOptions{
			Slots:        prefs.DraftSlots,
			PrevShortcut: prefs.DraftPrevChord,
			NextShortcut: prefs.DraftNextChord,
			HidePreview:  !prefs.DraftPreview,
		},
		Orchestration: composer.OrchestrationOptions{
			Enabled:        prefs.QueueEnabled,
			Paused:         model.QueuePaused.Get,
			HideBatchCards: !prefs.ShowBatchCards,
			OnPausedChange: setQueuePaused,
		},
		Attachments: composer.AttachmentOptions{
			Enabled:                  prop.True,
			Files:                    model.Files,
			ImageViewer:              &model.Viewer,
			DisableLongPasteCollapse: prop.Flag(prefs.DisableLongPasteCollapse),
			InlineAnchors:            prop.Flag(prefs.InlineAnchors),
		},
		Dock: composer.DockOptions{
			ShowReferences:   prop.Flag(prefs.ShowDockRefs),
			DefaultCollapsed: prefs.DockCollapsed,
		},
		TagTint:     prefs.TagTint, // zero value follows appearance DefaultTint (40%)
		UsageBorder: composer.UsageBorderOptions{Enabled: true, Remaining: model.RemainingQuota},
		PlanTint:    func() theme.Tint { return prefs.PlanTint }, // zero value keeps the card neutral; theme.TintPercent(100) tints Plan mode
		Completion:  prefs.CompletionOptions(model.Candidates),
		OnSubmit:    sendMessage,
		OnStop:      stopTurn,
	}).Key("chat-composer")
}

// Composer09 demonstrates auto-paired [[...]] verbatim literal protection and the leading "+" menu action.
//
//mila:example Composer-09
func Composer09(state *composer.State, sendMessage func(plain string, spans []composer.VerbatimSpan)) {
	// Retain state on the owning window and call state.Close() on permanent retirement.
	composer.Composer(state, composer.Options{
		SubmitShortcut: composer.SubmitEnter,
		VerbatimWrap:   prop.True,
		Toolbar: composer.ToolbarOptions{
			Actions: func() []composer.ToolbarAction {
				return []composer.ToolbarAction{
					composer.KeepVerbatimAction("Translation"),
				}
			},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			plain, spans := composer.ExtractVerbatimSpans(ev.Text)
			sendMessage(plain, spans)
		},
	}).Key("verbatim-composer")
}
