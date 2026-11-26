package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestOrchestrationMasterPauseToggleAndBatchProgressCard(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)

	state.EnqueueBlock("queued follow-up", nil, nil)
	batch := state.EnqueueBatch("Audit batch", composer.BatchProgress{
		Completed: 5,
		Total:     8,
		Status:    composer.BatchSilent,
		Summary:   "5 subtasks completed silently",
		Items:     []string{"pkg-a done", "pkg-b running"},
	})

	paused := false
	enabled := true
	hideBatch := false
	status := composer.StatusStreaming
	var steered []composer.TurnBlock
	var submitted []composer.SubmitEvent

	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, state, composer.Options{
			Label:  "Prompt",
			Status: status,
			Orchestration: composer.OrchestrationOptions{
				Enabled:        enabled,
				Paused:         paused,
				HideBatchCards: hideBatch,
				OnPausedChange: func(next bool) { paused = next },
				OnSteer:        func(blk composer.TurnBlock) { steered = append(steered, blk) },
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				submitted = append(submitted, ev)
				state.ClearDraft()
			},
			OnStop: func() {
				status = composer.StatusIdle
				paused = true
			},
		})
	}, 760, 480)
	tt.SetLocale("en")

	// Silent batch card is visible in the rail with its progress fraction.
	if _, ok := tt.Find("Audit batch · 5/8"); !ok {
		t.Fatal("silent work batch card 'Audit batch · 5/8' not rendered in orchestration rail")
	}

	// Clicking leftmost master pause button toggles Paused on.
	click(t, tt, "Pause automatic queue dispatch")
	if !paused {
		t.Fatal("clicking pause toggle did not set paused=true")
	}
	if _, ok := tt.Find("Resume queue dispatch"); !ok {
		t.Fatal("pause toggle did not switch to 'Resume queue dispatch'")
	}

	// While idle + paused + empty draft, SendButton remains untouched (disabled Send, never yellow resume).
	status = composer.StatusIdle
	tt.Frame()
	if acc, ok := tt.Access("Send"); !ok || !acc.Disabled {
		t.Fatalf("Send button should remain disabled when idle+paused+empty: ok=%v disabled=%v", ok, acc.Disabled)
	}

	// Typing and submitting while paused still sends without auto-unpausing.
	click(t, tt, "Prompt")
	tt.Type("urgent question")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(submitted) != 1 || submitted[0].Text != "urgent question" || !paused {
		t.Fatalf("submit while paused failed or unexpectedly unpaused: submits=%+v paused=%v", submitted, paused)
	}

	// Clicking leftmost resume button unpauses immediately.
	click(t, tt, "Resume queue dispatch")
	if paused {
		t.Fatal("clicking resume toggle did not clear paused")
	}

	// HideBatchCards hides the batch pill visually while retaining it in State.
	hideBatch = true
	tt.Frame()
	if _, ok := tt.Find("Audit batch · 5/8"); ok {
		t.Fatal("HideBatchCards: true did not hide batch card")
	}
	if state.OrchestrationBatchCount() != 1 {
		t.Fatalf("HideBatchCards removed batch from state: %d", state.OrchestrationBatchCount())
	}

	// Advancing batch to BatchReady shows updated 8/8 fraction.
	hideBatch = false
	if _, ok := state.UpdateBatch(batch.ID, composer.BatchProgress{
		Completed: 8, Total: 8, Status: composer.BatchReady, Summary: "All done",
	}); !ok {
		t.Fatal("UpdateBatch failed")
	}
	tt.Frame()
	if _, ok := tt.Find("Audit batch · 8/8"); !ok {
		t.Fatal("updated batch card 'Audit batch · 8/8' not rendered")
	}

	// Master Orchestration.Enabled = false hides the entire rail and pause toggle.
	enabled = false
	tt.Frame()
	if _, ok := tt.Find("Pause automatic queue dispatch"); ok {
		t.Fatal("disabling orchestration did not hide pause toggle")
	}
	if _, ok := tt.Find("Audit batch · 8/8"); ok {
		t.Fatal("disabling orchestration did not hide batch card")
	}
}
