package composer_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/x/composer"
)

func pointCenter(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func assertCrossButtonHijackBlocked(t *testing.T, tt *testkit.Harness, other, target ui.Point, count func() int, label string) {
	t.Helper()
	before := count()
	tt.Press(other, 0)
	tt.PressButton(target, 2, 0)
	tt.Release(target)
	tt.ReleaseButton(target, 2)
	tt.Frame()
	if got := count(); got != before {
		t.Fatalf("%s fired on cross-button secondary hijack: %d -> %d", label, before, got)
	}
}

func assertDoubleFlushAncestorDisableBlocked(t *testing.T, tt *testkit.Harness, ancDis *ui.Signal[bool], target ui.Point, count func() int, label string) {
	t.Helper()
	before := count()
	tt.Press(target, 0)
	ancDis.Set(true)
	ui.Flush()
	ancDis.Set(false)
	ui.Flush()
	tt.Release(target)
	tt.Frame()
	if got := count(); got != before {
		t.Fatalf("%s fired after no-layout double-flush ancestor disable/re-enable: %d -> %d", label, before, got)
	}
}

func TestGuardedComposerButtonsBlockHijackAndDoubleFlushDisable(t *testing.T) {
	t.Run("ExecutionPanelButtons", func(t *testing.T) {
		var state composer.ExecutionState
		t.Cleanup(state.Dismiss)
		ancDis := ui.NewSignal(false)
		models := []composer.ExecutionModel{
			{ID: "alpha", Label: "Alpha", ProviderID: "p1"},
			{ID: "beta", Label: "Beta", ProviderID: "p2"},
		}
		providers := []composer.ExecutionProvider{
			{ID: "p1", Label: "Provider One"},
			{ID: "p2", Label: "Provider Two"},
		}
		modelID := ui.NewSignal("alpha")
		provID := ui.NewSignal("p1")
		var modelClicks, starClicks, provClicks int

		tt := newComposerTester(t, 760, 560, false, func() {
			withReducedMotion(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("Other").Style(s.Width(80), s.Height(28)).OnClick(func() {})
					ui.Box().Disabled(ancDis.Get).Style(s.Width(s.Fill)).Children(func() {
						composer.ExecutionPanel(&state, composer.ExecutionOptions{
							Providers:        providersVal(providers),
							Models:           modelsVal(models),
							ProviderID:       provID.Get,
							ModelID:          modelID.Get,
							OnProviderChange: func(id string) { provClicks++; provID.Set(id) },
							OnModelChange:    func(id string) { modelClicks++; modelID.Set(id) },
							OnToggleFavorite: func(id string) { starClicks++ },
						}, 0)
					})
				})
			})
		})
		tt.SettleFrames(2)

		otherPt := pointCenter(executionBounds(t, tt, ui.RoleButton, "Other"))
		provPt := pointCenter(executionBounds(t, tt, ui.RoleButton, "Provider Two"))
		assertCrossButtonHijackBlocked(t, tt, otherPt, provPt, func() int { return provClicks }, "provider button")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, provPt, func() int { return provClicks }, "provider button")

		tt.ClickAt(provPt)
		tt.Frame()
		if provClicks != 1 || provID.Peek() != "p2" {
			t.Fatalf("genuine provider click failed: clicks=%d prov=%q", provClicks, provID.Peek())
		}

		rowPt := pointCenter(executionBounds(t, tt, ui.RoleListItem, "Beta"))
		assertCrossButtonHijackBlocked(t, tt, otherPt, rowPt, func() int { return modelClicks }, "model row")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, rowPt, func() int { return modelClicks }, "model row")

		tt.MoveTo(rowPt)
		tt.Frame()
		starPt := pointCenter(executionBounds(t, tt, ui.RoleButton, "Favorite Beta"))
		assertCrossButtonHijackBlocked(t, tt, otherPt, starPt, func() int { return starClicks }, "star button")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, starPt, func() int { return starClicks }, "star button")

		tt.ClickAt(starPt)
		tt.Frame()
		if starClicks != 1 {
			t.Fatalf("genuine star click failed: starClicks=%d", starClicks)
		}
		tt.ClickAt(rowPt)
		tt.Frame()
		if modelClicks != 1 || modelID.Peek() != "beta" {
			t.Fatalf("genuine model row click failed: clicks=%d model=%q", modelClicks, modelID.Peek())
		}
	})

	t.Run("ToolbarDockAndActions", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		files := dropzone.NewState()
		t.Cleanup(files.Close)
		state.PlanMode = true
		state.PinAction("act-pin")
		ancDis := ui.NewSignal(false)

		var actionClicks, planClicks, retryClicks, removeClicks int
		failUpload := true
		tt := newComposerTester(t, 760, 480, false, func() {
			withReducedMotion(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("Other").Style(s.Width(80), s.Height(28)).OnClick(func() {})
					ui.Box().Disabled(ancDis.Get).Style(s.Width(s.Fill)).Children(func() {
						composer.Composer(state, composer.Options{
							OnPlanModeChange: func(bool) { planClicks++ },
							Toolbar: composer.ToolbarOptions{
								Actions: actionsVal([]composer.ToolbarAction{{
									ID:       "act-pin",
									Label:    "QuickAction",
									Pinnable: true,
								}}),
								OnAction: func(id string) {
									if id == "act-pin" {
										actionClicks++
									}
								},
							},
							Attachments: composer.AttachmentOptions{
								Enabled: prop.True,
								Files:   files,
								Dropzone: dropzone.Options{
									OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
										if failUpload {
											a.Fail("boom", true)
											return nil
										}
										retryClicks++
										a.Complete()
										return nil
									},
									OnRemove: func(dropzone.Item) { removeClicks++ },
								},
							},
						})
					})
				})
			})
		})
		if _, ok := files.AddPNGBytes("shot.png", tinyTestPNG(t)); !ok {
			t.Fatal("failed to add shot.png")
		}
		tt.SettleFrames(2)
		failUpload = false

		otherNode, ok := tt.AccessByRole(ui.RoleButton, "Other")
		if !ok {
			t.Fatal("missing Other button")
		}
		otherPt := pointCenter(otherNode.Bounds)

		actionNode, ok := tt.AccessByRole(ui.RoleButton, "QuickAction")
		if !ok {
			t.Fatal("missing pinned action button")
		}
		actionPt := pointCenter(actionNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, actionPt, func() int { return actionClicks }, "pinned action")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, actionPt, func() int { return actionClicks }, "pinned action")

		planNode, ok := tt.AccessByRole(ui.RoleButton, "Plan mode active")
		if !ok {
			t.Fatal("missing plan mode pill")
		}
		planPt := pointCenter(planNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, planPt, func() int { return planClicks }, "plan pill")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, planPt, func() int { return planClicks }, "plan pill")

		retryNode, ok := tt.AccessByRole(ui.RoleButton, "Retry shot.png")
		if !ok {
			t.Fatal("missing dock retry button")
		}
		retryPt := pointCenter(retryNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, retryPt, func() int { return retryClicks }, "dock retry")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, retryPt, func() int { return retryClicks }, "dock retry")

		rmNode, ok := tt.AccessByRole(ui.RoleButton, "Remove shot.png")
		if !ok {
			t.Fatal("missing dock remove button")
		}
		rmPt := pointCenter(rmNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, rmPt, func() int { return removeClicks }, "dock remove")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, rmPt, func() int { return removeClicks }, "dock remove")

		// Genuine clicks still work (re-locate buttons after Plan pill collapses).
		tt.ClickAt(actionPt)
		tt.Frame()
		tt.ClickAt(planPt)
		tt.Frame()
		retryNode, ok = tt.AccessByRole(ui.RoleButton, "Retry shot.png")
		if !ok {
			t.Fatal("missing dock retry button before genuine click")
		}
		tt.ClickAt(pointCenter(retryNode.Bounds))
		tt.Frame()
		rmNode, ok = tt.AccessByRole(ui.RoleButton, "Remove shot.png")
		if !ok {
			t.Fatal("missing dock remove button before genuine click")
		}
		tt.ClickAt(pointCenter(rmNode.Bounds))
		tt.Frame()
		if actionClicks != 1 || planClicks != 1 || retryClicks != 1 || removeClicks != 1 {
			t.Fatalf("genuine clicks failed: action=%d plan=%d retry=%d remove=%d", actionClicks, planClicks, retryClicks, removeClicks)
		}
	})

	t.Run("OrchestrationMicroActionAndGoalPhaseGuards", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		blk1 := state.EnqueueBlock("first task", nil, nil)
		state.EnqueueBlock("second task", nil, nil)
		var goalState composer.GoalState
		t.Cleanup(goalState.Dismiss)
		goalState.Open = true

		ancDis := ui.NewSignal(false)
		goalPhase := ui.NewSignal(composer.GoalActive)
		var cancelClicks, pauseClicks, orchChanges int

		tt := newComposerTester(t, 820, 560, false, func() {
			withReducedMotion(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("Other").Style(s.Width(80), s.Height(28)).OnClick(func() {})
					ui.Box().Disabled(ancDis.Get).Style(s.Width(s.Fill)).Children(func() {
						composer.Composer(state, composer.Options{
							Orchestration: composer.OrchestrationOptions{
								Enabled:  true,
								OnChange: func() { orchChanges++ },
							},
							TopTray: func() {
								composer.GoalPopover(&goalState, composer.GoalOptions{
									Title:    prop.Str("Ship release"),
									Status:   goalPhase.Get,
									OnPause:  func() { pauseClicks++ },
									OnCancel: func() { cancelClicks++ },
								})
							},
						})
					})
				})
			})
		})
		tt.SettleFrames(2)

		otherNode, ok := tt.AccessByRole(ui.RoleButton, "Other")
		if !ok {
			t.Fatal("missing Other button")
		}
		otherPt := pointCenter(otherNode.Bounds)

		// Goal trigger (in-tree): cross-button hijack AND no-layout double-flush disable/re-enable.
		goalState.Dismiss()
		tt.Frame()
		triggerNode, ok := tt.AccessByRole(ui.RoleButton, "Goal")
		if !ok {
			t.Fatal("missing Goal trigger button")
		}
		triggerPt := pointCenter(triggerNode.Bounds)
		openCount := func() int {
			if goalState.Open {
				return 1
			}
			return 0
		}
		assertCrossButtonHijackBlocked(t, tt, otherPt, triggerPt, openCount, "goal trigger")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, triggerPt, openCount, "goal trigger")

		tt.ClickAt(triggerPt)
		tt.Frame()
		if !goalState.Open {
			t.Fatal("genuine Goal trigger click did not open popover")
		}

		// Goal Pause/Cancel inside popover: cross-button hijack, phase mutation mid-press, and host disable.
		cancelNode, ok := tt.AccessByRole(ui.RoleButton, "Cancel goal")
		if !ok {
			t.Fatal("missing Goal Cancel button")
		}
		cancelPt := pointCenter(cancelNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, cancelPt, func() int { return cancelClicks }, "goal cancel")

		pauseNode, ok := tt.AccessByRole(ui.RoleButton, "Pause")
		if !ok {
			t.Fatal("missing Goal Pause button")
		}
		pausePt := pointCenter(pauseNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, pausePt, func() int { return pauseClicks }, "goal pause")

		tt.Press(pausePt, 0)
		goalPhase.Set(composer.GoalPaused)
		ui.Flush()
		tt.Release(pausePt)
		tt.Frame()
		if pauseClicks != 0 {
			t.Fatalf("goal pause fired across phase mutation: pauseClicks=%d", pauseClicks)
		}
		goalPhase.Set(composer.GoalActive)
		tt.Frame()
		tt.Press(cancelPt, 0)
		goalPhase.Set(composer.GoalPaused)
		ui.Flush()
		tt.Release(cancelPt)
		tt.Frame()
		if cancelClicks != 0 {
			t.Fatalf("goal cancel fired across phase mutation: cancelClicks=%d", cancelClicks)
		}
		goalPhase.Set(composer.GoalActive)
		tt.Frame()
		tt.Press(cancelPt, 0)
		ancDis.Set(true)
		tt.Frame()
		ancDis.Set(false)
		tt.Frame()
		tt.Release(cancelPt)
		tt.Frame()
		if cancelClicks != 0 {
			t.Fatalf("goal cancel fired after ancestor disable: cancelClicks=%d", cancelClicks)
		}
		goalState.Dismiss()
		tt.Frame()

		// Orchestration pill Remove micro-action: hijack, double-flush disable, AND queue mutation mid-press.
		pillBounds := queuePillBounds(t, tt, "#1 first task")
		tt.MoveTo(ui.Point{X: pillBounds.X + 12, Y: pillBounds.Y + pillBounds.H/2})
		tt.Frame()
		rmNode, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
		if !ok {
			t.Fatal("missing orchestration Remove block button")
		}
		rmPt := pointCenter(rmNode.Bounds)
		assertCrossButtonHijackBlocked(t, tt, otherPt, rmPt, func() int { return orchChanges }, "orch remove")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, rmPt, func() int { return orchChanges }, "orch remove")

		// Mutate queue version between press and release -> stale remove must be rejected.
		tt.Press(rmPt, 0)
		state.EnqueueBlock("third task", nil, nil)
		tt.Release(rmPt)
		tt.Frame()
		if len(state.OrchestrationBlocks()) != 3 || state.OrchestrationBlocks()[0].ID != blk1.ID || orchChanges != 0 {
			t.Fatalf("stale orchestration remove fired after queue mutation: blocks=%d changes=%d", len(state.OrchestrationBlocks()), orchChanges)
		}
	})
}

func TestOrchestrationDragDisableReenableNeverCommitsStaleDrop(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	b1 := state.EnqueueBlock("first", nil, nil)
	b2 := state.EnqueueBlock("second", nil, nil)
	ancDis := ui.NewSignal(false)
	changes := 0

	tt := newComposerTester(t, 860, 460, false, func() {
		withReducedMotion(func() {
			ui.Box().Disabled(ancDis.Get).Style(s.Width(s.Fill)).Children(func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled:  true,
						OnChange: func() { changes++ },
					},
				})
			})
		})
	})
	tt.SettleFrames(2)

	a := queuePillBounds(t, tt, "#1 first")
	b := queuePillBounds(t, tt, "#2 second")
	y := a.Y + a.H/2
	dropPt := ui.Point{X: b.X + b.W - 2, Y: y}

	// Lift drag, then toggle ancestor Disabled on/off with double Flush (no layout) and release.
	tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
	tt.MoveTo(dropPt)
	ancDis.Set(true)
	ui.Flush()
	ancDis.Set(false)
	ui.Flush()
	tt.Release(dropPt)
	tt.Frame()

	got := state.OrchestrationBlocks()
	if len(got) != 2 || got[0].ID != b1.ID || got[1].ID != b2.ID || changes != 0 {
		t.Fatalf("disable/re-enable drag committed stale drop: order=[%s,%s] changes=%d", got[0].ID, got[1].ID, changes)
	}

	// Genuine drag still commits cleanly.
	tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
	tt.MoveTo(dropPt)
	tt.Release(dropPt)
	tt.Frame()
	got = state.OrchestrationBlocks()
	if len(got) != 2 || got[0].ID != b2.ID || got[1].ID != b1.ID || changes != 1 {
		t.Fatalf("genuine drag failed after canceled drag: order=[%s,%s] changes=%d", got[0].ID, got[1].ID, changes)
	}
}

func TestStaleContextMenuPasteAndSelectAllBlockedAfterSameSlotReplace(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	state.ReplaceDraft("alpha beta")
	var editor *ui.TextAreaElement

	tt := newComposerTester(t, 680, 360, false, func() {
		withReducedMotion(func() {
			composer.Composer(state, composer.Options{
				Attachments: composer.AttachmentOptions{
					Enabled: prop.True,
					Files:   files,
				},
				OnEditor: func(ed *ui.TextAreaElement) { editor = ed },
			})
		})
	})
	tt.SettleFrames(2)
	if editor == nil {
		t.Fatal("missing editor handle")
	}

	click(t, tt, "Message composer")
	editor.SetTextSelection(0, 5)
	tt.Frame()

	// 1. Different-text ReplaceDraft on same slot blocks stale text Paste.
	if err := tt.RightClick("Message composer"); err != nil {
		t.Fatalf("RightClick: %v", err)
	}
	tt.SetClipboard("INJECTED")
	state.ReplaceDraft("gamma delta")
	tt.Frame()
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatalf("ChooseMenuItem Paste (different text): %v", err)
	}
	if state.Text != "gamma delta" {
		t.Fatalf("stale Paste mutated replaced draft: %q", state.Text)
	}

	// 2. Same-text ReplaceDraft (bumped draftRevision) blocks stale text Paste.
	click(t, tt, "Message composer")
	editor.SetTextSelection(0, 0)
	tt.Frame()
	if err := tt.RightClick("Message composer"); err != nil {
		t.Fatalf("RightClick: %v", err)
	}
	tt.SetClipboard("INJECTED")
	state.ReplaceDraft("gamma delta")
	tt.Frame()
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatalf("ChooseMenuItem Paste (same text): %v", err)
	}
	if state.Text != "gamma delta" {
		t.Fatalf("stale Paste mutated same-text replaced draft: %q", state.Text)
	}

	// 3. Same-text ReplaceDraft blocks stale file clipboard Paste.
	click(t, tt, "Message composer")
	editor.SetTextSelection(0, 0)
	tt.Frame()
	if err := tt.RightClick("Message composer"); err != nil {
		t.Fatalf("RightClick: %v", err)
	}
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
	state.ReplaceDraft("gamma delta")
	tt.Frame()
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatalf("ChooseMenuItem Paste (file): %v", err)
	}
	if files.Len() != 0 || state.Text != "gamma delta" {
		t.Fatalf("stale file Paste mutated draft: files=%d text=%q", files.Len(), state.Text)
	}

	// 4. Same-text ReplaceDraft blocks stale Select All.
	click(t, tt, "Message composer")
	editor.SetTextSelection(0, 0)
	tt.Frame()
	if err := tt.RightClick("Message composer"); err != nil {
		t.Fatalf("RightClick: %v", err)
	}
	state.ReplaceDraft("gamma delta")
	tt.Frame()
	editor.SetTextSelection(2, 2)
	if err := tt.ChooseMenuItem("Select All"); err != nil {
		t.Fatalf("ChooseMenuItem Select All: %v", err)
	}
	lo, hi := editor.TextSelection()
	if lo != hi {
		t.Fatalf("stale Select All changed selection to (%d, %d)", lo, hi)
	}
}

func TestQueuedAnchorsSurviveStateRemountBeforePost(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	state.ReplaceDraft("hello")
	mountRev := ui.NewSignal(0)
	var post func(func())

	tt := newComposerTester(t, 680, 360, false, func() {
		c := ui.Current()
		post = c.Post
		withReducedMotion(func() {
			ui.DynamicOn(mountRev.Get, func(_ int) {
				composer.Composer(state, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled:       prop.True,
						InlineAnchors: prop.True,
					},
				})
			})
		})
	})
	tt.SettleFrames(2)

	// Queue first anchor on mount 0, remount mount 1 before Post runs, then queue second anchor.
	state.AddDraftAttachment(composer.QueuedAttachment{ID: "img-1", Kind: "image", Name: "one.png"})
	state.AddDraftAttachment(composer.QueuedAttachment{ID: "img-2", Kind: "image", Name: "two.png"})
	state.AddDraftAttachment(composer.QueuedAttachment{ID: "img-3", Kind: "image", Name: "three.png"})
	tt.Frame()
	post(func() {
		state.QueueAttachmentAnchor("img-1", "image", "one.png")
		mountRev.Set(1)
		ui.Flush()
		state.QueueAttachmentAnchor("img-2", "image", "two.png")
	})
	tt.SettleFrames(3)

	if !strings.Contains(state.Text, "[Image 1]") || !strings.Contains(state.Text, "[Image 2]") {
		t.Fatalf("queued anchors lost across remount: text=%q refs=%+v", state.Text, state.References())
	}
	if len(state.References()) != 2 {
		t.Fatalf("expected 2 inline anchors after remount, got %+v", state.References())
	}

	// Queueing another anchor afterwards must still flush cleanly (holdAnchors not stuck).
	state.QueueAttachmentAnchor("img-3", "image", "three.png")
	tt.SettleFrames(2)
	if !strings.Contains(state.Text, "[Image 3]") || len(state.References()) != 3 {
		t.Fatalf("subsequent anchor stuck after remount: text=%q refs=%+v", state.Text, state.References())
	}
}

func TestComposerStateSinglePublishAndNoSpuriousNotifications(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)

	var publishes int
	var seenSnapshots []string
	tt := newComposerTester(t, 760, 420, false, func() {
		withReducedMotion(func() {
			composer.Composer(state, composer.Options{
				Status: func() composer.Status {
					publishes++
					seenSnapshots = append(seenSnapshots, state.Text)
					return composer.StatusIdle
				},
				Orchestration: composer.OrchestrationOptions{Enabled: true},
			})
		})
	})
	tt.SettleFrames(2)

	measure := func(name string, want int, fn func()) []string {
		t.Helper()
		before := publishes
		seenSnapshots = seenSnapshots[:0]
		fn()
		if got := publishes - before; got != want {
			t.Errorf("%s published %d times, want %d (snapshots=%q)", name, got, want, seenSnapshots)
		}
		out := slices.Clone(seenSnapshots)
		tt.Frame()
		return out
	}

	// 1. Checkout-from-empty -> CancelCheckout publishes once with final empty text.
	b1 := state.EnqueueBlock("queued alpha", nil, []composer.QueuedAttachment{{ID: "att-1", Kind: "file", Name: "doc.pdf"}})
	tt.Frame()
	if !state.CheckoutBlock(b1.ID) {
		t.Fatal("CheckoutBlock(b1) failed")
	}
	tt.Frame()
	snaps := measure("CancelCheckout from empty", 1, func() {
		if !state.CancelCheckout() {
			t.Fatal("CancelCheckout failed")
		}
	})
	if len(snaps) != 1 || snaps[0] != "" || state.Text != "" || len(state.DraftAttachments()) != 0 {
		t.Fatalf("CancelCheckout exposed intermediate state: snaps=%q text=%q atts=%d", snaps, state.Text, len(state.DraftAttachments()))
	}

	// 2. Checkout-from-empty -> CommitCheckout publishes once with final empty text.
	if !state.CheckoutBlock(b1.ID) {
		t.Fatal("second CheckoutBlock(b1) failed")
	}
	tt.Frame()
	snaps = measure("CommitCheckout from empty", 1, func() {
		if !state.CommitCheckout() {
			t.Fatal("CommitCheckout failed")
		}
	})
	if len(snaps) != 1 || snaps[0] != "" || state.Text != "" {
		t.Fatalf("CommitCheckout exposed intermediate state: snaps=%q text=%q", snaps, state.Text)
	}

	// 3. Checkout-from-empty -> RemoveBlock publishes once with final empty text.
	if !state.CheckoutBlock(b1.ID) {
		t.Fatal("third CheckoutBlock(b1) failed")
	}
	tt.Frame()
	snaps = measure("RemoveBlock checked-out from empty", 1, func() {
		if _, ok := state.RemoveBlock(b1.ID); !ok {
			t.Fatal("RemoveBlock failed")
		}
	})
	if len(snaps) != 1 || snaps[0] != "" || state.Text != "" {
		t.Fatalf("RemoveBlock exposed intermediate state: snaps=%q text=%q", snaps, state.Text)
	}

	// 4. Rejected empty args and already-empty clears emit 0 notifications while preserving returns.
	measure("InsertAttachmentAnchor empty id", 0, func() {
		if state.InsertAttachmentAnchor("", "file", "a", "[a]", "a", 0, 0) {
			t.Fatal("InsertAttachmentAnchor accepted empty id")
		}
	})
	measure("InsertAttachmentAnchor empty token", 0, func() {
		if state.InsertAttachmentAnchor("id-1", "file", "a", "", "a", 0, 0) {
			t.Fatal("InsertAttachmentAnchor accepted empty token")
		}
	})
	measure("ToggleDraftAttachmentIncluded empty id", 0, func() {
		if state.ToggleDraftAttachmentIncluded("") {
			t.Fatal("ToggleDraftAttachmentIncluded accepted empty id")
		}
	})
	measure("ClearDraftAttachments when already empty", 0, func() {
		state.ClearDraftAttachments()
	})

	// 5. UpdateBatch emits 0 notifications on identical normalized progress (including Items), 1 on Item change.
	batch := state.EnqueueBatch("checks", composer.BatchProgress{
		Completed: 1,
		Total:     2,
		Status:    composer.BatchSilent,
		Items:     []string{"lint", "test"},
	})
	tt.Frame()
	measure("UpdateBatch identical normalized progress", 0, func() {
		if _, ok := state.UpdateBatch(batch.ID, composer.BatchProgress{
			Completed: 1,
			Total:     2,
			Status:    composer.BatchSilent,
			Items:     []string{"lint", "test"},
		}); !ok {
			t.Fatal("UpdateBatch failed")
		}
	})
	measure("UpdateBatch changed Items", 1, func() {
		if _, ok := state.UpdateBatch(batch.ID, composer.BatchProgress{
			Completed: 1,
			Total:     2,
			Status:    composer.BatchSilent,
			Items:     []string{"lint", "build"},
		}); !ok {
			t.Fatal("UpdateBatch failed")
		}
	})
}

func TestExecutionLevelRendererKeyAndStaleCallbacks(t *testing.T) {
	t.Run("ClosureRenderersDistinctAndParamsPreserveMount", func(t *testing.T) {
		var state composer.ExecutionState
		t.Cleanup(state.Dismiss)
		mounts := map[string]int{}
		makeRenderer := func(tag string) composer.ExecutionLevelRenderer {
			return func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
				mounts[tag]++
				ui.Text(func() string {
					c := ctx.Get()
					return tag + ":" + c.SelectedID + ":" + c.SpeedID
				})
			}
		}

		modelID := ui.NewSignal("a")
		effort := ui.NewSignal("low")
		speed := ui.NewSignal("std")
		fast := ui.NewSignal(false)
		bKey := ui.NewSignal("v1")
		bTag := ui.NewSignal("beta-v1")

		tt := newComposerTester(t, 760, 520, false, func() {
			withReducedMotion(func() {
				composer.ExecutionPanel(&state, composer.ExecutionOptions{
					Models: func() []composer.ExecutionModel {
						return []composer.ExecutionModel{
							{
								ID: "a", Label: "Alpha",
								SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}},
								SupportedSpeeds: []composer.ExecutionSpeedMode{
									{ID: "std", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
									{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
								},
								RenderLevel: makeRenderer("alpha"),
							},
							{
								ID: "b", Label: "Beta",
								SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}},
								RenderLevel:      makeRenderer(bTag.Get()),
								RenderLevelKey:   bKey.Get(),
							},
						}
					},
					ModelID: modelID.Get,
					Effort:  effort.Get,
					Speed:   speed.Get,
					Fast:    fast.Get,
				}, 0)
			})
		})
		tt.SettleFrames(2)

		if !tt.HasText("alpha:low:std") || mounts["alpha"] != 1 {
			t.Fatalf("alpha renderer did not mount cleanly: mounts=%v", mounts)
		}
		// Effort, speed, and fast changes must NOT remount the level renderer.
		effort.Set("high")
		speed.Set("fast")
		fast.Set(true)
		tt.Frame()
		if !tt.HasText("alpha:high:fast") || mounts["alpha"] != 1 {
			t.Fatalf("parameter update remounted level renderer: mounts=%v", mounts)
		}

		// Switching to model b with same closure function body must mount beta-v1 (no PC collision).
		modelID.Set("b")
		tt.Frame()
		if !tt.HasText("beta-v1:high:") || mounts["beta-v1"] != 1 {
			t.Fatalf("closure renderer collided across models: mounts=%v", mounts)
		}

		// Swapping RenderLevelKey on the same model remounts cleanly.
		bTag.Set("beta-v2")
		bKey.Set("v2")
		tt.Frame()
		if !tt.HasText("beta-v2:high:") || mounts["beta-v2"] != 1 {
			t.Fatalf("RenderLevelKey swap did not remount renderer: mounts=%v", mounts)
		}
	})

	t.Run("StaleContextCallbacksAndSpeedToggleReverify", func(t *testing.T) {
		var state composer.ExecutionState
		t.Cleanup(state.Dismiss)
		modelID := ui.NewSignal("a")
		modelsRev := ui.NewSignal(0)
		models := []composer.ExecutionModel{
			{
				ID: "a", Label: "Alpha",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}},
				SupportedSpeeds: []composer.ExecutionSpeedMode{
					{ID: "std", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
					{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
				},
			},
			{
				ID: "b", Label: "Beta",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}},
			},
		}
		var captured *composer.ExecutionLevelContext
		var efforts, speeds []string
		var fasts []bool
		switchOnSpeed := false

		tt := newComposerTester(t, 760, 520, false, func() {
			withReducedMotion(func() {
				composer.ExecutionPanel(&state, composer.ExecutionOptions{
					Models:  func() []composer.ExecutionModel { modelsRev.Get(); return models },
					ModelID: modelID.Get,
					Effort:  prop.Str("low"),
					Speed:   prop.Str("std"),
					RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
						ui.Dynamic(func() {
							captured = ctx.Get()
							ui.Text(captured.Model.ID)
						})
					},
					OnEffortChange: func(id string) { efforts = append(efforts, id) },
					OnSpeedChange: func(id string) {
						speeds = append(speeds, id)
						if switchOnSpeed {
							modelID.Set("b")
							ui.Flush()
						}
					},
					OnFastChange: func(on bool) { fasts = append(fasts, on) },
				}, 0)
			})
		})
		tt.SettleFrames(2)

		staleA := captured
		if staleA == nil || staleA.Model.ID != "a" {
			t.Fatalf("unexpected captured context: %+v", staleA)
		}

		// Switch a -> b -> a: generation changed, so staleA callbacks must all be rejected.
		modelID.Set("b")
		tt.Frame()
		modelID.Set("a")
		tt.Frame()

		staleA.OnSelect("high")
		staleA.OnSpeedChange("fast")
		staleA.OnFastChange(true)
		if len(efforts) != 0 || len(speeds) != 0 || len(fasts) != 0 {
			t.Fatalf("stale generation callbacks fired: efforts=%v speeds=%v fasts=%v", efforts, speeds, fasts)
		}

		// Current generation context rejects removed effort / speed options.
		freshA := captured
		models = []composer.ExecutionModel{
			{
				ID: "a", Label: "Alpha",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}},
			},
			{ID: "b", Label: "Beta"},
		}
		modelsRev.Set(modelsRev.Peek() + 1)
		tt.Frame()
		freshA.OnSelect("high")
		freshA.OnSpeedChange("fast")
		freshA.OnFastChange(true)
		if len(efforts) != 0 || len(speeds) != 0 || len(fasts) != 0 {
			t.Fatalf("removed capabilities still fired: efforts=%v speeds=%v fasts=%v", efforts, speeds, fasts)
		}

		// Restore speeds on model a; clicking Fast toggle when OnSpeedChange switches model to b
		// must NOT call OnFastChange for b.
		models = []composer.ExecutionModel{
			{
				ID: "a", Label: "Alpha",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}},
				SupportedSpeeds: []composer.ExecutionSpeedMode{
					{ID: "std", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
					{ID: "fast", Label: "Fast", Speed: slider.ReasoningSpeedFast},
				},
			},
			{ID: "b", Label: "Beta"},
		}
		modelsRev.Set(modelsRev.Peek() + 1)
		tt.Frame()
		switchOnSpeed = true
		click(t, tt, "Fast")
		if !slices.Equal(speeds, []string{"fast"}) || len(fasts) != 0 {
			t.Fatalf("speed toggle fired OnFastChange after model switch: speeds=%v fasts=%v", speeds, fasts)
		}
	})
}

func TestExecutionPanelRemountStalePostDoesNotStealPendingSubmit(t *testing.T) {
	var state composer.ExecutionState
	t.Cleanup(state.Dismiss)
	state.Query = "al"
	mountRev := ui.NewSignal(0)
	var picks []string
	var post func(func())
	var curInput *ui.TextInputElement

	models := []composer.ExecutionModel{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}
	tt := newComposerTester(t, 760, 520, false, func() {
		c := ui.Current()
		post = c.Post
		withReducedMotion(func() {
			ui.DynamicOn(mountRev.Get, func(rev int) {
				tag := "m1"
				if rev > 0 {
					tag = "m2"
				}
				composer.ExecutionPanel(&state, composer.ExecutionOptions{
					Models:            modelsVal(models),
					ModelID:           prop.Str("beta"),
					SearchPlaceholder: prop.Str("Filter models"),
					OnSearchInput:     func(inp *ui.TextInputElement) { curInput = inp },
					OnModelChange: func(id string) {
						picks = append(picks, tag+":"+id)
					},
				}, 0)
			})
		})
	})
	tt.SettleFrames(2)
	click(t, tt, "Filter models")

	// Schedule mount 1 submit, remount mount 2 before mount 1's Post runs, and schedule mount 2 submit.
	post(func() {
		tt.Key(0, ui.KeyEnter)
		ui.Flush()
		mountRev.Set(1)
		ui.Flush()
		if curInput != nil {
			curInput.Focus()
		}
		tt.Key(0, ui.KeyEnter)
		ui.Flush()
	})
	tt.SettleFrames(3)

	if !slices.Equal(picks, []string{"m2:alpha"}) {
		t.Fatalf("stale mount Post stole or leaked pendingSubmit: picks=%v", picks)
	}
}

func TestInlineExecutionPanelCloseNotifiesQueryClear(t *testing.T) {
	var state composer.ExecutionState
	t.Cleanup(state.Dismiss)
	state.Query = "alpha"
	mounted := ui.NewSignal(true)
	models := []composer.ExecutionModel{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}

	tt := newComposerTester(t, 760, 520, false, func() {
		withReducedMotion(func() {
			ui.Show(mounted.Get, func() {
				composer.ExecutionPanel(&state, composer.ExecutionOptions{
					Models:  modelsVal(models),
					ModelID: prop.Str("alpha"),
				}, 0)
			})
		})
	})
	tt.SettleFrames(2)
	checkExecutionOptions(t, tt, "Alpha")

	// Close() on mounted inline panel clears Query and notifies live so full list reappears.
	state.Dismiss()
	tt.Frame()
	if state.Query != "" {
		t.Fatalf("Close() did not clear Query: %q", state.Query)
	}
	checkExecutionOptions(t, tt, "Alpha", "Beta")

	// Repeated Close() is a silent no-op.
	state.Dismiss()
	tt.Frame()
	checkExecutionOptions(t, tt, "Alpha", "Beta")

	// Unmounting inline panel with active Query clears Query silently during cleanup.
	state.Query = "beta"
	state.Refresh()
	tt.Frame()
	checkExecutionOptions(t, tt, "Beta")
	mounted.Set(false)
	tt.Frame()
	if state.Query != "" {
		t.Fatalf("unmount cleanup did not clear Query: %q", state.Query)
	}
}
