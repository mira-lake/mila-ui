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

	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		composer.Composer(state, composer.Options{OptionsFunc: func() composer.Options {
			rev.Get()
			return composer.Options{
				Label:  "Prompt",
				Status: status,
				Orchestration: composer.OrchestrationOptions{
					Enabled:        enabled,
					Paused:         paused,
					HideBatchCards: hideBatch,
					OnPausedChange: func(next bool) { paused = next; rev.Set(rev.Peek() + 1) },
					OnSteer:        func(blk composer.TurnBlock) { steered = append(steered, blk) },
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					submitted = append(submitted, ev)
					state.ClearDraft()
				},
				OnStop: func() {
					status = composer.StatusIdle
					paused = true
					rev.Set(rev.Peek() + 1)
				},
			}
		}})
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
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if acc, ok := tt.AccessNamed("Send"); !ok || !acc.Disabled {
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
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if _, ok := tt.Find("Audit batch · 5/8"); ok {
		t.Fatal("HideBatchCards: true did not hide batch card")
	}
	if state.OrchestrationBatchCount() != 1 {
		t.Fatalf("HideBatchCards removed batch from state: %d", state.OrchestrationBatchCount())
	}

	// Advancing batch to BatchReady shows updated 8/8 fraction.
	hideBatch = false
	rev.Set(rev.Peek() + 1)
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
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if _, ok := tt.Find("Pause automatic queue dispatch"); ok {
		t.Fatal("disabling orchestration did not hide pause toggle")
	}
	if _, ok := tt.Find("Audit batch · 8/8"); ok {
		t.Fatal("disabling orchestration did not hide batch card")
	}
}

func TestOrchestrationSystemBlocksProtectedAndVisibleInOverview(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)

	state.EnqueueBlock("user task one", nil, nil)
	state.EnqueueBarrier("/compact")
	cb := state.EnqueueBlockWithPolicy(
		"audit summary ready",
		nil, nil,
		composer.TurnSourceAgentCallback,
		composer.QueuePriorityAgentFirst,
		true,
	)
	batch := state.EnqueueBatch("Audit batch", composer.BatchProgress{
		Completed: 5,
		Total:     8,
		Status:    composer.BatchSilent,
		Summary:   "5 subtasks completed silently",
	})

	// Callback jumped to index 0 ahead of user turn and /compact barrier.
	blocks := state.OrchestrationBlocks()
	if len(blocks) != 4 || blocks[0].ID != cb.ID {
		t.Fatalf("expected callback at index 0, got %+v", blocks)
	}
	if state.CheckoutBlock(cb.ID) {
		t.Fatal("system callback must not allow editor checkout")
	}

	paused := false
	placement := composer.OrchestrationInsideCardTop
	rev := ui.NewSignal(0)
	tt := newTester(t, func() {
		composer.Composer(state, composer.Options{OptionsFunc: func() composer.Options {
			rev.Get()
			return composer.Options{
				Label:  "Prompt",
				Status: composer.StatusStreaming,
				Orchestration: composer.OrchestrationOptions{
					Enabled:        true,
					Placement:      placement,
					Paused:         paused,
					OnPausedChange: func(next bool) { paused = next; rev.Set(rev.Peek() + 1) },
				},
			}
		}})
	}, 860, 480)
	tt.SetLocale("en")
	tt.Frame()

	// Positive control: hovering a normal user turn exposes "Withdraw to edit" and "Remove block".
	userBounds, ok := tt.Find("#1 user task one")
	if !ok {
		t.Fatal("user turn pill not found in inside-card orchestration rail")
	}
	tt.MoveTo(ui.Point{X: userBounds.X + userBounds.W - 10, Y: userBounds.Y + userBounds.H/2})
	tt.Frame()
	if _, found := tt.Find("Withdraw to edit"); !found {
		t.Fatal("positive control: user turn should expose 'Withdraw to edit' on hover")
	}
	if _, found := tt.Find("Remove block"); !found {
		t.Fatal("positive control: user turn should expose 'Remove block' on hover")
	}

	// Hovering a silent batch card must never expose "Remove block" or "Withdraw to edit".
	batchBounds, ok := tt.Find("Audit batch · 5/8")
	if !ok {
		t.Fatal("silent batch pill not found in inside-card orchestration rail")
	}
	tt.MoveTo(ui.Point{X: batchBounds.X + batchBounds.W - 10, Y: batchBounds.Y + batchBounds.H/2})
	tt.Frame()
	if _, found := tt.Find("Remove block"); found {
		t.Fatal("silent batch card must not expose Remove block button on hover")
	}
	if _, found := tt.Find("Withdraw to edit"); found {
		t.Fatal("silent batch card must not expose Withdraw to edit button on hover")
	}

	// Hovering a system callback card must never expose Remove or Withdraw buttons.
	cbBounds, ok := tt.Find("Callback · audit summary ready")
	if !ok {
		t.Fatal("callback pill not found in orchestration rail")
	}
	tt.MoveTo(ui.Point{X: cbBounds.X + cbBounds.W - 10, Y: cbBounds.Y + cbBounds.H/2})
	tt.Frame()
	if _, found := tt.Find("Remove block"); found {
		t.Fatal("system callback must not expose Remove block button on hover")
	}
	if _, found := tt.Find("Withdraw to edit"); found {
		t.Fatal("system callback must not expose Withdraw to edit button on hover")
	}

	// Without OnSteer configured, Ready batch must not expose "Dispatch batch now" (and never delete the batch).
	if _, ok := state.UpdateBatch(batch.ID, composer.BatchProgress{
		Completed: 8, Total: 8, Status: composer.BatchReady, Summary: "batch unique summary 8/8",
	}); !ok {
		t.Fatal("UpdateBatch ready failed")
	}
	tt.Frame()
	readyBounds, ok := tt.Find("Audit batch · 8/8")
	if !ok {
		t.Fatal("ready batch pill not found")
	}
	tt.MoveTo(ui.Point{X: readyBounds.X + readyBounds.W - 10, Y: readyBounds.Y + readyBounds.H/2})
	tt.Frame()
	if _, found := tt.Find("Dispatch batch now"); found {
		t.Fatal("Ready batch must not expose Dispatch batch now when OnSteer is nil")
	}
	if _, found := tt.Find("Withdraw to edit"); found {
		t.Fatal("Ready batch must not expose Withdraw to edit")
	}
	if _, found := tt.Find("Remove block"); found {
		t.Fatal("Ready batch must not expose Remove block")
	}

	// Paused inside-card rail switches toggle cleanly without breaking layout.
	click(t, tt, "Pause automatic queue dispatch")
	if !paused {
		t.Fatal("inside-card pause toggle did not set paused")
	}

	// Overview popover lists system callback and batch as read-only entries, and
	// "Clear all" removes only user-authored turns/barriers while preserving system blocks.
	click(t, tt, "Manage queue and batch merge")
	if !tt.HasText("Callback") || !tt.HasText("Audit batch") {
		t.Fatal("overview popover did not list system callback and work batch")
	}
	click(t, tt, "Clear all")
	remaining := state.OrchestrationBlocks()
	if len(remaining) != 2 || remaining[0].ID != cb.ID || remaining[1].ID != batch.ID {
		t.Fatalf("Clear all in overview popover must preserve system callback and batch: got %+v", remaining)
	}

	// Enabling HideBatchCards mid-hover immediately clears the hidden batch's floating preview.
	hideBatch := false
	tt2 := newTester(t, func() {
		composer.Composer(state, composer.Options{OptionsFunc: func() composer.Options {
			rev.Get()
			return composer.Options{
				Label:        "Prompt",
				Status:       composer.StatusStreaming,
				ReduceMotion: true,
				Orchestration: composer.OrchestrationOptions{
					Enabled:        true,
					HideBatchCards: hideBatch,
				},
			}
		}})
	}, 860, 480)
	tt2.SetLocale("en")
	tt2.Frame()
	bRect, ok := tt2.Find("Audit batch · 8/8")
	if !ok {
		t.Fatal("batch pill not found for hide-preview regression")
	}
	tt2.MoveTo(ui.Point{X: bRect.X + bRect.W/2, Y: bRect.Y + bRect.H/2})
	tt2.Frame()
	if !tt2.HasText("batch unique summary 8/8") {
		t.Fatal("expected hovered batch summary before hiding")
	}
	hideBatch = true
	rev.Set(rev.Peek() + 1)
	tt2.Frame()
	if tt2.HasText("batch unique summary 8/8") {
		t.Fatal("HideBatchCards did not immediately clear hovered batch preview")
	}
}
