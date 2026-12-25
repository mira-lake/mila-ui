package composerexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	composerexamples "github.com/mira-lake/mila-ui/examples/composer"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/working"
)

func sampleExecutionOptions() (
	func() []composer.ExecutionProvider,
	func() []composer.ExecutionModel,
	func() []composer.ExecutionPermission,
) {
	providers := []composer.ExecutionProvider{{ID: "local", Label: "Local", Icon: icons.Cpu()}}
	models := []composer.ExecutionModel{{
		ID:         "balanced",
		Label:      "Balanced",
		ProviderID: "local",
		SupportedEfforts: []slider.ReasoningLevel{
			{ID: "low", Label: "low", ShortLabel: "low"},
			{ID: "high", Label: "high", ShortLabel: "high"},
		},
	}}
	perms := []composer.ExecutionPermission{{ID: "auto", Label: "Auto"}}
	return func() []composer.ExecutionProvider { return providers },
		func() []composer.ExecutionModel { return models },
		func() []composer.ExecutionPermission { return perms }
}

func sampleContextState() *meter.ContextCapacityState {
	return meter.NewContextCapacityState(meter.ContextSnapshot{
		Ref: meter.ContextRef{Session: "s", Window: "w"},
	})
}

func TestComposerExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Composer-01", func(t *testing.T) {
		model := &composerexamples.ShellModel{
			VoicePhase:   ui.NewSignal(recorder.Idle),
			VoiceElapsed: ui.NewSignal(time.Duration(0)),
		}
		defer model.Close()
		var submitted string
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer01(
					model,
					func() {}, func() {}, func() {},
					func(ev composer.SubmitEvent) { submitted = ev.Text },
					func() {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		model.Composer.ReplaceDraft("Draft message")
		tt.Frame()
		if err := tt.Click("Send"); err != nil {
			t.Fatalf("click Send: %v", err)
		}
		if submitted != "Draft message" || model.Composer.Text != "" {
			t.Fatalf("submitted=%q remaining=%q", submitted, model.Composer.Text)
		}
	})

	t.Run("Composer-02", func(t *testing.T) {
		model := &composerexamples.CompletionModel{ShortRefs: ui.NewSignal(true)}
		defer model.Close()
		items := []composer.CompletionItem{
			{ID: "review", Trigger: composer.TriggerCommand, Label: "review", ExecuteOnSelect: true},
		}
		cats := []composer.CompletionCategory{{ID: "file", Label: "Files", Trigger: composer.TriggerMention}}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer02(
					model,
					composerexamples.CompletionPrefs{FolderDrillDown: true, ShowDockRefs: true, TagTintPct: 40},
					func() []composer.CompletionItem { return items },
					func() []composer.CompletionCategory { return cats },
					func(composer.Reference) {},
					func(string, string) {},
					func(string, []composer.Reference) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Message composer"); !ok {
			t.Fatal("missing Message composer editor")
		}
	})

	t.Run("Composer-03", func(t *testing.T) {
		files := dropzone.NewState()
		model := &composerexamples.AttachmentModel{
			Tree: filetree.State{
				Nodes: []*filetree.FileNode{{ID: "readme", Path: "README.md", Name: "README.md"}},
			},
			Files: files,
		}
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer03(model, func(string, []dropzone.ItemSummary, []composer.PastedSnippet, []composer.Reference) {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if !tt.HasText("README.md") {
			t.Fatal("missing workspace FileTree node")
		}
	})

	t.Run("Composer-04", func(t *testing.T) {
		files := dropzone.NewState()
		ctxState := sampleContextState()
		providers, models, perms := sampleExecutionOptions()
		model := &composerexamples.ToolbarModel{
			Files:     files,
			Context:   ctxState,
			ModelID:   ui.NewSignal("balanced"),
			EffortID:  ui.NewSignal("high"),
			SpeedID:   ui.NewSignal("standard"),
			PermID:    ui.NewSignal("auto"),
			Providers: providers,
			Models:    models,
			PermList:  perms,
			Items:     func() []composer.CompletionItem { return nil },
			Remaining: func(string) float64 { return 0.72 },
		}
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer04(
					model,
					func(composer.CompletionItem, string) {},
					func(string) {},
					func([]string) {},
					func(id string) { model.ModelID.Set(id) },
					func(string) {},
					func(id string) { model.EffortID.Set(id) },
					func(id string) { model.SpeedID.Set(id) },
					func(id string) { model.PermID.Set(id) },
					func(meter.ContextRead) {},
					func() {},
					func(composer.SubmitEvent) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Message composer"); !ok {
			t.Fatal("missing toolbar composer")
		}
	})

	t.Run("Composer-05", func(t *testing.T) {
		ctxState := sampleContextState()
		providers, models, perms := sampleExecutionOptions()
		model := &composerexamples.UtilityRailModel{
			Todos: ui.NewSignalFunc([]checklist.TodoItem{
				{ID: "t1", Title: "Verify top tray", Status: checklist.TodoInProgress},
			}, nil),
			GoalStatus: ui.NewSignal(composer.GoalActive),
			GoalTitle:  ui.NewSignal("Ship canonical examples"),
			Tasks: ui.NewSignalFunc([]taskmonitor.Task{
				{ID: "job-1", Title: "go test ./examples/...", Status: taskmonitor.TaskRunning},
			}, nil),
			Context: ctxState,
			WorkingData: func() working.BarData {
				return working.BarData{Visible: true, Status: "Working", Execution: working.ExecutionWorking}
			},
			Execution: composer.ExecutionOptions{
				Providers: providers, Models: models, ModelID: func() string { return "balanced" },
				Permissions: perms, PermissionID: func() string { return "auto" },
			},
		}
		defer model.Close()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer05(model, func() {}, func() {}, func() {}, func(string) {}, func(string) {}, func(composer.SubmitEvent) {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if _, ok := tt.AccessByRole(ui.RoleButton, "Todos"); !ok {
			t.Fatal("missing Todos trigger in top tray")
		}
	})

	t.Run("Composer-06", func(t *testing.T) {
		ctxState := sampleContextState()
		providers, models, perms := sampleExecutionOptions()
		model := &composerexamples.OrchestrationModel{
			QueuePaused: ui.NewSignal(false),
			Context:     ctxState,
			Status:      func() composer.Status { return composer.StatusStreaming },
			IsRunning:   func() bool { return true },
			Execution: composer.ExecutionOptions{
				Providers: providers, Models: models, ModelID: func() string { return "balanced" },
				Permissions: perms, PermissionID: func() string { return "auto" },
			},
		}
		defer model.Close()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer06(
					model,
					composerexamples.OrchestrationPrefs{QueueEnabled: true, ShowBatchCards: true, Priority: composer.QueuePriorityFIFO},
					func(composer.TurnBlock) {},
					func(string) {},
					func(composer.SubmitEvent) {},
					func() {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Message composer"); err != nil {
			t.Fatalf("focus composer: %v", err)
		}
		tt.Type("Follow-up step")
		tt.Key(0, ui.KeyEnter)
		if len(model.Composer.OrchestrationBlocks()) != 1 {
			t.Fatalf("queue len = %d, want 1", len(model.Composer.OrchestrationBlocks()))
		}
	})

	t.Run("Composer-07", func(t *testing.T) {
		files := dropzone.NewState()
		model := &composerexamples.ConversationModel{
			Files:                files,
			Status:               func() composer.Status { return composer.StatusIdle },
			ActiveModelRemaining: func() float64 { return 0.85 },
			ShouldEnqueue:        func(composer.SubmitEvent) bool { return false },
		}
		defer model.Close()
		sent := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer07(
					model,
					composerexamples.ConversationPrefs{SubmitShortcut: composer.SubmitEnter, InlineAnchors: true},
					func(composer.TurnBlock) {},
					func(ev composer.SubmitEvent) { sent = ev.Text },
					func() {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		model.Draft.ReplaceDraft("Complete composer message")
		tt.Frame()
		if err := tt.Click("Send"); err != nil {
			t.Fatalf("click Send: %v", err)
		}
		if sent != "Complete composer message" {
			t.Fatalf("sent = %q", sent)
		}
	})

	t.Run("Composer-08", func(t *testing.T) {
		files := dropzone.NewState()
		model := &composerexamples.SettingsModel{
			Files:          files,
			QueuePaused:    ui.NewSignal(false),
			Status:         func() composer.Status { return composer.StatusIdle },
			RemainingQuota: func() float64 { return 0.6 },
			Candidates:     func() []composer.CompletionItem { return nil },
		}
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				composerexamples.Composer08(
					model,
					composerexamples.SettingsPrefs{
						SubmitShortcut: composer.SubmitModEnter,
						DraftSlots:     3,
						DraftPreview:   true,
						QueueEnabled:   true,
						ShowBatchCards: true,
						InlineAnchors:  true,
						ShowDockRefs:   true,
						PlanTint:       theme.TintPercent(100),
					},
					func(p bool) { model.QueuePaused.Set(p) },
					func(composer.SubmitEvent) {},
					func() {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if _, ok := tt.AccessByRole(ui.RoleTextField, "Message composer"); !ok {
			t.Fatal("missing settings-bound composer")
		}
	})
}

func TestComposerModelCloseNilAndIdempotent(t *testing.T) {
	(*composerexamples.ShellModel)(nil).Close()
	(*composerexamples.CompletionModel)(nil).Close()
	(*composerexamples.AttachmentModel)(nil).Close()
	(*composerexamples.ToolbarModel)(nil).Close()
	(*composerexamples.UtilityRailModel)(nil).Close()
	(*composerexamples.OrchestrationModel)(nil).Close()
	(*composerexamples.ConversationModel)(nil).Close()
	(*composerexamples.SettingsModel)(nil).Close()

	att := &composerexamples.AttachmentModel{Files: dropzone.NewState()}
	att.Close()
	att.Close()
}
