package composerexamples

import (
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

// Composer01 demonstrates the core Composer shell with draft slots and voice input hooks.
//
//mila:example Composer-01
func Composer01(
	model *ShellModel,
	startVoice, finishVoice, cancelVoice func(),
	send func(composer.SubmitEvent),
	stopActiveTurn func(),
) {
	// Retain model.Composer (composer.State) on the host window model per conversation; call Close on teardown.
	composer.Composer(&model.Composer, composer.Options{
		SendModeVisibility: composer.SendModeHidden,
		Status:             func() composer.Status { return composer.StatusIdle },
		SubmitShortcut:     composer.SubmitModEnter,
		DraftBox: composer.DraftBoxOptions{
			Slots:       2,
			HidePreview: false,
		},
		Voice: composer.VoiceOptions{
			Enabled:   true,
			Phase:     model.VoicePhase.Get,
			Elapsed:   model.VoiceElapsed.Get,
			OnStart:   startVoice,
			OnConfirm: finishVoice,
			OnCancel:  cancelVoice,
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			model.Composer.ClearDraft()
			send(ev)
		},
		OnStop: stopActiveTurn,
	}).Key("chat-composer")
}

// Composer02 demonstrates command palette completion, category ordering, dock references, and tag tinting.
//
//mila:example Composer-02
func Composer02(
	model *CompletionModel,
	prefs CompletionPrefs,
	indexedCandidates func() []composer.CompletionItem,
	orderedCategories func() []composer.CompletionCategory,
	recordMRU func(composer.Reference),
	runSlashCommand func(id, args string),
	sendWithRefs func(text string, refs []composer.Reference),
) {
	// Retain model.Composer (composer.State) on the host window model per conversation; call Close on teardown.
	composer.Composer(&model.Composer, composer.Options{
		Completion: composer.CompletionOptions{
			Items:                  indexedCandidates,
			Categories:             orderedCategories,
			DisableFolderDrillDown: !prefs.FolderDrillDown,
			DisableShortRefs:       func() bool { return !model.ShortRefs.Get() },
			OnSelect:               recordMRU,
			OnCommand: func(item composer.CompletionItem, args string) {
				runSlashCommand(item.ID, args)
			},
		},
		Dock: composer.DockOptions{
			ShowReferences:   prop.Flag(prefs.ShowDockRefs),
			DefaultCollapsed: prefs.DockCollapsed,
		},
		TagTint: theme.TintPercent(prefs.TagTintPct),
		OnSubmit: func(ev composer.SubmitEvent) {
			sendWithRefs(ev.Text, ev.References)
			model.Composer.ClearDraft()
		},
	}).Key("chat-composer")
}

// Composer03 demonstrates FileTree external drag paired with Composer attachments, pasted snippets, and inline anchors.
//
//mila:example Composer-03
func Composer03(
	model *AttachmentModel,
	sendTurn func(text string, files []dropzone.ItemSummary, pastes []composer.PastedSnippet, refs []composer.Reference),
) {
	// Retain model on the owning window; on permanent retirement (not temporary hide),
	// call model.Composer.Close(), model.Files.Close(), and model.Viewer.Dismiss() (or model.Close()).
	// Enable AllowExternalDrag on FileTree so dragging files or folders into Composer
	// inserts structured @ references with full FileRef metadata in SubmitEvent.References.
	filetree.FileTree(&model.Tree, filetree.Options{
		Multiple:          true,
		ReadOnly:          prop.True,
		AllowExternalDrag: prop.True,
	}).Key("workspace-tree")

	composer.Composer(&model.Composer, composer.Options{
		Attachments: composer.AttachmentOptions{
			Enabled:       prop.True,
			Files:         model.Files,
			ImageViewer:   &model.Viewer,
			InlineAnchors: prop.True,
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			// ev.References preserves @ file mentions (including Meta["path"] and source)
			// as well as inline attachment anchors.
			sendTurn(ev.Text, ev.Attachments, ev.PastedSnippets, ev.References)
			model.Composer.ClearDraft()
			model.Files.Clear()
		},
	}).Key("chat-composer")
}

// Composer04 demonstrates Composer toolbar actions, model execution picker, usage border, and context capacity ring.
//
//mila:example Composer-04
func Composer04(
	model *ToolbarModel,
	applyCommand func(composer.CompletionItem, string),
	handleAction func(string),
	savePinnedIDs func([]string),
	setModel, toggleFav, setEffort, setSpeed, setPerm func(string),
	openContext func(contextmeter.ContextRead),
	compactContext func(),
	handleSubmit func(composer.SubmitEvent),
) {
	// Retain model on the owning window; on permanent retirement (not temporary hide),
	// close model.Composer and external model.Files, and dismiss model.Context (or call model.Close()).
	composer.Composer(&model.Composer, composer.Options{
		UsageBorder: composer.UsageBorderOptions{
			Enabled:   true,
			Remaining: func() float64 { return model.Remaining(model.ModelID.Get()) },
			Style:     composer.UsageBorderMonochrome,
		},
		Completion:  composer.CompletionOptions{Items: model.Items, OnCommand: applyCommand},
		Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: model.Files},
		Toolbar: composer.ToolbarOptions{
			Actions: func() []composer.ToolbarAction {
				return []composer.ToolbarAction{
					{ID: "add-files", Label: "Add images or files", Icon: icons.Paperclip()},
					{ID: "add-folder", Label: "Reference a folder", Completion: composer.TriggerMention, CompletionCategory: "folder"},
					{ID: "mentions", Label: "References", Shortcut: "@", Completion: composer.TriggerMention},
					{ID: "commands", Label: "Commands", Shortcut: "/", Completion: composer.TriggerCommand},
					{ID: "skills", Label: "Skills", Shortcut: "$", Completion: composer.TriggerSkill},
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Toggle: true, Pinnable: true, IsPlanMode: true},
				}
			},
			OnAction:       handleAction,
			OnPinnedChange: savePinnedIDs,
			Execution: modelpicker.Options{
				Providers:          model.Providers,
				Models:             model.Models,
				ModelID:            model.ModelID.Get,
				OnModelChange:      setModel,
				OnToggleFavorite:   toggleFav,
				Effort:             model.EffortID.Get,
				OnEffortChange:     setEffort,
				Speed:              model.SpeedID.Get,
				OnSpeedChange:      setSpeed,
				Permissions:        model.PermList,
				PermissionID:       model.PermID.Get,
				OnPermissionChange: setPerm,
			},
			Context: composer.ContextOptions{
				State:        model.Context,
				ReserveLabel: prop.Str("Reserve"),
				Read:         openContext,
				OnCompact:    compactContext,
			},
		},
		OnSubmit: handleSubmit,
	})
}
