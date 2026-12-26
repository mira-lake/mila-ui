package composer_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestDisabledContracts(t *testing.T) {
	t.Run("Composer", func(t *testing.T) {
		var st *composer.State
		var status *ui.Signal[composer.Status]
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = composer.NewState()
				t.Cleanup(st.Close)
				st.ReplaceDraft("hello")
				status = ui.NewSignal(composer.StatusIdle)
				fires = 0
				return composer.Composer(st, composer.Options{
					Status:   status.Get,
					OnSubmit: func(composer.SubmitEvent) { fires++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				st.ReplaceDraft("updated")
				status.Set(composer.StatusStreaming)
				h.Frame()
				status.Set(composer.StatusIdle)
			},
			Trigger: func(h *testkit.Harness) {
				for _, node := range h.AccessAll() {
					if node.Role == ui.RoleButton && (node.Name == "Send" || node.Name == "发送") && node.Bounds.W > 0 && node.Bounds.H > 0 {
						h.ClickAt(testkit.AccessCenter(node))
						return
					}
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("ModelPicker", func(t *testing.T) {
		var st *modelpicker.State
		var modelID *ui.Signal[string]
		models := []modelpicker.Model{
			{ID: "alpha", Label: "Alpha", SupportsFast: true},
			{ID: "beta", Label: "Beta"},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &modelpicker.State{}
				t.Cleanup(st.Dismiss)
				modelID = ui.NewSignal("alpha")
				return modelpicker.Picker(st, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: modelID.Get,
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				modelID.Set("beta")
				h.Frame()
				modelID.Set("alpha")
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Alpha"); ok && btn.Bounds.W > 0 && btn.Bounds.H > 0 {
					h.ClickAt(testkit.AccessCenter(btn))
				}
			},
			Fires: func() int {
				if st.Open {
					return 1
				}
				return 0
			},
		})
	})

	t.Run("ModelPanel", func(t *testing.T) {
		var st *modelpicker.State
		var modelID *ui.Signal[string]
		fires := 0
		models := []modelpicker.Model{
			{ID: "alpha", Label: "Alpha"},
			{ID: "beta", Label: "Beta"},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &modelpicker.State{}
				t.Cleanup(st.Dismiss)
				modelID = ui.NewSignal("alpha")
				fires = 0
				return modelpicker.Panel(st, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: modelID.Get,
					OnModelChange: func(id string) {
						fires++
						modelID.Set(id)
					},
				}, 320)
			},
			ChurnInternal: func(h *testkit.Harness) {
				modelID.Set("beta")
				h.Frame()
				modelID.Set("alpha")
			},
			Trigger: func(h *testkit.Harness) {
				if row, ok := h.AccessByRole(ui.RoleListItem, "Beta"); ok && row.Bounds.W > 0 && row.Bounds.H > 0 {
					h.ClickAt(testkit.AccessCenter(row))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("GoalControl", func(t *testing.T) {
		var st *goal.State
		var goalStatus *ui.Signal[goal.Status]
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &goal.State{}
				t.Cleanup(st.Dismiss)
				goalStatus = ui.NewSignal(goal.Active)
				return goal.Popover(st, goal.Options{
					Status: goalStatus.Get,
					Title:  prop.Str("Ship release"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				goalStatus.Set(goal.Completed)
				h.Frame()
				goalStatus.Set(goal.Active)
			},
			Trigger: func(h *testkit.Harness) {
				for _, node := range h.AccessAll() {
					if node.Role == ui.RoleButton && node.HasPopup == ui.PopupDialog && node.Bounds.W > 0 && node.Bounds.H > 0 {
						h.ClickAt(testkit.AccessCenter(node))
						return
					}
				}
			},
			Fires: func() int {
				if st.Open {
					return 1
				}
				return 0
			},
		})
	})
}

func TestStateMutationsPublishSingleNotification(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	files := dropzone.NewState()
	t.Cleanup(files.Close)

	evals := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(state, composer.Options{
				Status: func() composer.Status {
					evals++
					return composer.StatusStreaming
				},
				Attachments: composer.AttachmentOptions{
					Enabled: prop.True,
					Files:   files,
				},
				DraftBox: composer.DraftBoxOptions{
					Slots: 3,
				},
				Orchestration: composer.OrchestrationOptions{
					Enabled: true,
				},
				OnSubmit: func(composer.SubmitEvent) {},
			})
		})
	})
	tt.SettleFrames(2)

	expectDelta := func(name string, want int, fn func()) {
		t.Helper()
		before := evals
		fn()
		if got := evals - before; got != want {
			t.Errorf("%s published %d times, want %d", name, got, want)
		}
		tt.Frame()
	}

	var b1, b2 composer.TurnBlock
	expectDelta("EnqueueBlock", 1, func() {
		b1 = state.EnqueueBlock("first turn", nil, nil)
	})
	expectDelta("EnqueueBlockWithPolicy", 1, func() {
		b2 = state.EnqueueBlockWithPolicy("callback", nil, nil, composer.TurnSourceAgentCallback, composer.QueuePriorityAgentFirst, false)
	})
	expectDelta("EnqueueSubmission", 1, func() {
		state.EnqueueSubmission(composer.SubmitEvent{
			Text:             "submitted turn",
			DraftAttachments: []composer.QueuedAttachment{{ID: "att1", Kind: "file", Name: "doc.md"}},
		})
	})
	expectDelta("EnqueueSubmissionWithPolicy", 1, func() {
		state.EnqueueSubmissionWithPolicy(composer.SubmitEvent{
			Text: "submitted callback",
		}, composer.TurnSourceAgentCallback, composer.QueuePriorityAgentFirst, false)
	})
	expectDelta("TogglePinAction(pin)", 1, func() {
		state.TogglePinAction("plan")
	})
	expectDelta("TogglePinAction(unpin)", 1, func() {
		state.TogglePinAction("plan")
	})
	expectDelta("StepDraftSlot", 1, func() {
		state.StepDraftSlot(1, 3)
	})

	state.ReplaceDraft("pending")
	state.AddDraftAttachment(composer.QueuedAttachment{ID: "d1", Kind: "file", Name: "notes.txt"})
	tt.Frame()
	expectDelta("ClearDraft", 1, func() {
		state.ClearDraft()
	})

	// No-op and rejected mutations publish zero notifications.
	expectDelta("RemoveBlock(missing)", 0, func() {
		if _, ok := state.RemoveBlock("missing"); ok {
			t.Error("expected missing RemoveBlock to return false")
		}
	})
	expectDelta("ReorderBlock(missing)", 0, func() {
		if state.ReorderBlock("missing", 0) {
			t.Error("expected missing ReorderBlock to return false")
		}
	})
	expectDelta("MergeBlocks(self)", 0, func() {
		if state.MergeBlocks(b1.ID, b1.ID) {
			t.Error("expected self MergeBlocks to return false")
		}
	})
	expectDelta("SplitBlock(single)", 0, func() {
		if state.SplitBlock(b2.ID) {
			t.Error("expected single-message SplitBlock to return false")
		}
	})
	expectDelta("SteerBlock(missing)", 0, func() {
		if _, ok := state.SteerBlock("missing"); ok {
			t.Error("expected missing SteerBlock to return false")
		}
	})
	expectDelta("UpdateBatch(missing)", 0, func() {
		if _, ok := state.UpdateBatch("missing", composer.BatchProgress{}); ok {
			t.Error("expected missing UpdateBatch to return false")
		}
	})
	expectDelta("PinAction(empty)", 0, func() {
		if state.PinAction("") {
			t.Error("expected empty PinAction to return false")
		}
	})
	expectDelta("UnpinAction(missing)", 0, func() {
		if state.UnpinAction("missing") {
			t.Error("expected missing UnpinAction to return false")
		}
	})
	expectDelta("RemoveDraftAttachment(missing)", 0, func() {
		if state.RemoveDraftAttachment("missing") {
			t.Error("expected missing RemoveDraftAttachment to return false")
		}
	})
	expectDelta("ConsumeIncludedDraftAttachments(empty)", 0, func() {
		if got := state.ConsumeIncludedDraftAttachments(); len(got) != 0 {
			t.Errorf("expected empty ConsumeIncludedDraftAttachments, got %+v", got)
		}
	})
	expectDelta("StepDraftSlot(delta=0)", 0, func() {
		if state.StepDraftSlot(0, 3) {
			t.Error("expected zero-delta StepDraftSlot to return false")
		}
	})
}

func TestEditorContextMenuStaleStateSafety(t *testing.T) {
	t.Run("ReadOnlyBlocksCutAndPaste", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		state.ReplaceDraft("hello world")
		readOnly := ui.NewSignal(false)

		tt := testkit.NewToolbar(t, 640, 360, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(state, composer.Options{
					ReadOnly: readOnly.Get,
				})
			})
		})
		tt.SetClipboard("sentinel")
		click(t, tt, "Message composer")
		tt.Key(ui.Cmd, ui.KeyA)

		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("RightClick editor: %v", err)
		}
		readOnly.Set(true)
		tt.Frame()
		if err := tt.ChooseMenuItem("Cut"); err != nil {
			t.Fatalf("ChooseMenuItem Cut: %v", err)
		}
		if state.Text != "hello world" || tt.Clipboard() != "sentinel" {
			t.Fatalf("stale Cut mutated read-only draft: text=%q clip=%q", state.Text, tt.Clipboard())
		}

		// Reopen menu while writable, flip ReadOnly, then choose Paste.
		readOnly.Set(false)
		tt.Frame()
		tt.SetClipboard("injected")
		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("RightClick editor for Paste: %v", err)
		}
		readOnly.Set(true)
		tt.Frame()
		if err := tt.ChooseMenuItem("Paste"); err != nil {
			t.Fatalf("ChooseMenuItem Paste: %v", err)
		}
		if state.Text != "hello world" {
			t.Fatalf("stale Paste mutated read-only draft: text=%q", state.Text)
		}
	})

	t.Run("DraftReplacedBlocksStaleCopyAndSlotSwitchBlocksCut", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		state.ReplaceDraft("original text")

		tt := testkit.NewToolbar(t, 640, 360, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(state, composer.Options{
					DraftBox: composer.DraftBoxOptions{Slots: 2},
				})
			})
		})
		tt.SetClipboard("keep-clipboard")
		click(t, tt, "Message composer")
		tt.Key(ui.Cmd, ui.KeyA)

		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("RightClick editor: %v", err)
		}
		state.ReplaceDraft("replaced text")
		tt.Frame()
		if err := tt.ChooseMenuItem("Copy"); err != nil {
			t.Fatalf("ChooseMenuItem Copy: %v", err)
		}
		if tt.Clipboard() != "keep-clipboard" {
			t.Fatalf("stale Copy overwrote clipboard with %q", tt.Clipboard())
		}

		// Open menu on slot 0, switch to slot 1 while open, then click Cut.
		state.SelectDraftSlot(1)
		state.ReplaceDraft("slot two text")
		state.SelectDraftSlot(0)
		tt.Frame()
		click(t, tt, "Message composer")
		tt.Key(ui.Cmd, ui.KeyA)
		if err := tt.RightClick("Message composer"); err != nil {
			t.Fatalf("RightClick editor before slot switch: %v", err)
		}
		state.SelectDraftSlot(1)
		tt.Frame()
		if err := tt.ChooseMenuItem("Cut"); err != nil {
			t.Fatalf("ChooseMenuItem Cut after slot switch: %v", err)
		}
		if state.Text != "slot two text" || tt.Clipboard() != "keep-clipboard" {
			t.Fatalf("stale Cut after slot switch mutated slot 1: text=%q clip=%q", state.Text, tt.Clipboard())
		}
		state.SelectDraftSlot(0)
		if state.Text != "replaced text" {
			t.Fatalf("stale Cut after slot switch mutated slot 0: text=%q", state.Text)
		}
	})
}

func TestStateSettersIdempotentAndSilent(t *testing.T) {
	t.Run("ComposerState", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		state.AddDraftAttachment(composer.QueuedAttachment{ID: "a1", Kind: "file", Name: "report.pdf"})

		evals := 0
		var dockEvents, expandEvents, planEvents int
		var sendModeEvents int
		tt := testkit.NewToolbar(t, 760, 480, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(state, composer.Options{
					Status: func() composer.Status {
						evals++
						return composer.StatusStreaming
					},
					Dock: composer.DockOptions{
						OnCollapsedChange: func(bool) { dockEvents++ },
					},
					OnExpandedChange: func(bool) { expandEvents++ },
					OnPlanModeChange: func(bool) { planEvents++ },
					OnSendModeChange: func(composer.SendMode) { sendModeEvents++ },
					OnSubmit:         func(composer.SubmitEvent) {},
				})
			})
		})
		tt.SettleFrames(2)

		check := func(name string, want int, fn func()) {
			t.Helper()
			before := evals
			fn()
			if got := evals - before; got != want {
				t.Errorf("%s published %d times, want %d", name, got, want)
			}
			tt.Frame()
		}

		check("SetDockCollapsed(true)", 1, func() { state.SetDockCollapsed(true) })
		check("SetDockCollapsed(true) repeat", 0, func() { state.SetDockCollapsed(true) })
		if !state.DockCollapsed {
			t.Fatal("SetDockCollapsed(true) did not update DockCollapsed")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Expand dock (1)"); !ok {
			t.Fatal("SetDockCollapsed(true) did not collapse dock in UI")
		}

		check("SetExpanded(true)", 1, func() { state.SetExpanded(true) })
		check("SetExpanded(true) repeat", 0, func() { state.SetExpanded(true) })
		if !state.Expanded {
			t.Fatal("SetExpanded(true) did not update Expanded")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Collapse composer"); !ok {
			t.Fatal("SetExpanded(true) did not switch expand button to collapse")
		}

		check("SetPlanMode(true)", 1, func() { state.SetPlanMode(true) })
		check("SetPlanMode(true) repeat", 0, func() { state.SetPlanMode(true) })
		if !state.PlanMode {
			t.Fatal("SetPlanMode(true) did not update PlanMode")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Plan mode active"); !ok {
			t.Fatal("SetPlanMode(true) did not show active Plan pill")
		}

		check("SetSendMode(Steer)", 1, func() { state.SetSendMode(composer.SendModeSteer) })
		check("SetSendMode(Steer) repeat", 0, func() { state.SetSendMode(composer.SendModeSteer) })
		if state.SendMode != composer.SendModeSteer {
			t.Fatalf("SendMode = %v, want SendModeSteer", state.SendMode)
		}

		if dockEvents != 0 || expandEvents != 0 || planEvents != 0 || sendModeEvents != 0 {
			t.Fatalf("programmatic setters fired callbacks: dock=%d expand=%d plan=%d mode=%d",
				dockEvents, expandEvents, planEvents, sendModeEvents)
		}
	})

	t.Run("PickerStateAndGoalOwner", func(t *testing.T) {
		execState := &modelpicker.State{}
		t.Cleanup(execState.Dismiss)
		goalState := &goal.State{}
		t.Cleanup(goalState.Dismiss)

		models := []modelpicker.Model{
			{ID: "alpha", Label: "Alpha"},
			{ID: "beta", Label: "Beta"},
		}
		tt := testkit.NewToolbar(t, 760, 560, false, func() {
			testkit.WithReducedMotion(func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					modelpicker.Picker(execState, modelpicker.Options{
						Models:  testkit.Fixed(models),
						ModelID: prop.Str("alpha"),
					})
					goal.Popover(goalState, goal.Options{
						Status: testkit.Fixed(goal.Active),
						Title:  prop.Str("Audit release"),
					})
				})
			})
		})

		execState.SetOpen(true)
		tt.Frame()
		if !execState.Open || !tt.HasText("Beta") {
			t.Fatal("modelpicker.State.SetOpen(true) did not open popover")
		}
		execState.SetQuery("Beta")
		tt.Frame()
		if execState.Query != "Beta" || tt.HasText("Alpha") && !tt.HasText("Beta") {
			t.Fatalf("modelpicker.State.SetQuery did not filter models: query=%q", execState.Query)
		}
		execState.SetQuery("Beta") // idempotent
		execState.SetOpen(false)
		tt.Frame()
		if execState.Open || execState.Query != "" {
			t.Fatalf("modelpicker.State.SetOpen(false) did not reset transient state: open=%v query=%q", execState.Open, execState.Query)
		}

		goalState.SetOpen(true)
		tt.Frame()
		if !goalState.Open || !tt.HasText("Audit release") {
			t.Fatal("goal.State.SetOpen(true) did not open popover")
		}
		goalState.SetOpen(true) // idempotent
		goalState.SetOpen(false)
		tt.Frame()
		if goalState.Open || tt.HasText("Audit release") {
			t.Fatal("goal.State.SetOpen(false) did not close popover")
		}
	})
}

func TestExecutionUnifiedLevelRendererAndContextSnapshot(t *testing.T) {
	t.Run("CustomLevelRendererRemainsMountedAcrossLiveUpdates", func(t *testing.T) {
		var execState modelpicker.State
		t.Cleanup(execState.Dismiss)

		models := []modelpicker.Model{
			{
				ID:           "m1",
				Label:        "Model One",
				SupportsFast: true,
				SupportedEfforts: []modelpicker.Level{
					{ID: "low", Label: "Low"},
					{ID: "high", Label: "High"},
				},
			},
			{
				ID:           "m2",
				Label:        "Model Two",
				SupportsFast: true,
				SupportedEfforts: []modelpicker.Level{
					{ID: "low", Label: "Low"},
					{ID: "max", Label: "Max"},
				},
			},
		}
		modelID := ui.NewSignal("m1")
		effort := ui.NewSignal("low")
		fast := ui.NewSignal(false)
		disabled := ui.NewSignal(false)

		mounts := 0
		var lastCtx modelpicker.LevelContext
		tt := testkit.NewToolbar(t, 760, 480, false, func() {
			testkit.WithReducedMotion(func() {
				modelpicker.Panel(&execState, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: modelID.Get,
					Effort:  effort.Get,
					Fast:    fast.Get,
					RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
						mounts++
						ui.Dynamic(func() {
							cur := ctx.Get()
							lastCtx = *cur
							ui.Text(cur.Model.ID + ":" + cur.SelectedID)
						})
					},
				}, 520).Disabled(disabled)
			})
		})

		if mounts != 1 || lastCtx.Model.ID != "m1" || lastCtx.SelectedID != "low" || lastCtx.Fast || lastCtx.Disabled {
			t.Fatalf("initial custom level ctx = %+v, mounts=%d", lastCtx, mounts)
		}

		effort.Set("high")
		fast.Set(true)
		tt.Frame()
		if mounts != 1 || lastCtx.SelectedID != "high" || !lastCtx.Fast {
			t.Fatalf("after effort+fast update: mounts=%d ctx=%+v", mounts, lastCtx)
		}

		modelID.Set("m2")
		effort.Set("max")
		tt.Frame()
		if mounts != 1 || lastCtx.Model.ID != "m2" || lastCtx.SelectedID != "max" {
			t.Fatalf("after model switch: mounts=%d ctx=%+v", mounts, lastCtx)
		}

		disabled.Set(true)
		tt.SettleFrames(2)
		if mounts != 1 || !lastCtx.Disabled {
			t.Fatalf("after disabled toggle: mounts=%d disabled=%v", mounts, lastCtx.Disabled)
		}
	})

	t.Run("ReasoningLevelRendererAndUnifiedContextSnapshot", func(t *testing.T) {
		compState := composer.NewState()
		t.Cleanup(compState.Close)
		ctxState := sampleComposerContextState()
		compactDisabled := ui.NewSignal(false)
		reserveLabel := ui.NewSignal("Buffer")

		snap := ctxState.Snapshot()
		snap.Buffer = &contextmeter.ContextAmount{Known: true, Amount: 24000, Text: "24k"}
		snap.Compaction = contextmeter.ContextCompaction{Phase: contextmeter.ContextCompactionIdle}
		if !ctxState.Update(snap.Ref, snap) {
			t.Fatal("failed to update context snapshot")
		}

		effort := ui.NewSignal("low")
		fast := ui.NewSignal(false)
		models := []modelpicker.Model{{
			ID:           "alpha",
			Label:        "Alpha",
			SupportsFast: true,
			SupportedEfforts: []modelpicker.Level{
				{ID: "low", Label: "Low"},
				{ID: "high", Label: "High"},
			},
		}}

		tt := testkit.NewToolbar(t, 820, 560, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(compState, composer.Options{
					Toolbar: composer.ToolbarOptions{
						Execution: modelpicker.Options{
							Models:      testkit.Fixed(models),
							ModelID:     prop.Str("alpha"),
							Effort:      effort.Get,
							Fast:        fast.Get,
							RenderLevel: modelpicker.ReasoningLevelRenderer(),
						},
						Context: composer.ContextOptions{
							State:           ctxState,
							CompactDisabled: compactDisabled.Get,
							ReserveLabel:    reserveLabel.Get,
							OnCompact:       func() {},
						},
					},
					OnSubmit: func(composer.SubmitEvent) {},
				})
			})
		})

		click(t, tt, "Alpha · Low")
		if _, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); !ok {
			t.Fatal("missing built-in ReasoningLevelRenderer slider")
		}
		effort.Set("high")
		fast.Set(true)
		tt.Frame()
		if sliderNode, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort"); !ok || sliderNode.Now != 1 {
			t.Fatalf("slider did not update live to high: ok=%v node=%+v", ok, sliderNode)
		}
		tt.Key(0, ui.KeyEscape)

		click(t, tt, "Context capacity 64%")
		if !tt.HasText("Buffer, 24k") {
			t.Fatalf("expected live ReserveLabel and Buffer from ContextSnapshot; texts=%v", tt.Texts())
		}
		reserveLabel.Set("Reserved")
		compactDisabled.Set(true)
		tt.Frame()
		if !tt.HasText("Reserved, 24k") {
			t.Fatalf("expected updated ReserveLabel 'Reserved, 24k'; texts=%v", tt.Texts())
		}
		if btn, ok := tt.AccessByRole(ui.RoleButton, "Compact context"); !ok || !btn.Disabled {
			t.Fatalf("expected CompactDisabled to disable compact action: ok=%v btn=%+v", ok, btn)
		}
		if owned := tt.OwnedWrites(); len(owned) != 0 {
			t.Fatalf("unified ContextSnapshot triggered OwnedWrites: %v", owned)
		}
	})
}
