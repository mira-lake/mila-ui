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
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/modelpicker"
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
	t.Run("ModelPanelButtons", func(t *testing.T) {
		var state modelpicker.State
		t.Cleanup(state.Dismiss)
		ancDis := ui.NewSignal(false)
		models := []modelpicker.Model{
			{ID: "alpha", Label: "Alpha", ProviderID: "p1"},
			{ID: "beta", Label: "Beta", ProviderID: "p2"},
		}
		providers := []modelpicker.Provider{
			{ID: "p1", Label: "Provider One"},
			{ID: "p2", Label: "Provider Two"},
		}
		modelID := ui.NewSignal("alpha")
		provID := ui.NewSignal("p1")
		var modelClicks, starClicks, provClicks int

		tt := testkit.NewToolbar(t, 760, 560, false, func() {
			testkit.WithReducedMotion(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("Other").Style(s.Width(80), s.Height(28)).OnClick(func() {})
					ui.Box().Disabled(ancDis.Get).Style(s.Width(s.Fill)).Children(func() {
						modelpicker.Panel(&state, modelpicker.Options{
							Providers:        testkit.Fixed(providers),
							Models:           testkit.Fixed(models),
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

		otherPt := pointCenter(testkit.Bounds(t, tt, ui.RoleButton, "Other"))
		provPt := pointCenter(testkit.Bounds(t, tt, ui.RoleButton, "Provider Two"))
		assertCrossButtonHijackBlocked(t, tt, otherPt, provPt, func() int { return provClicks }, "provider button")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, provPt, func() int { return provClicks }, "provider button")

		tt.ClickAt(provPt)
		tt.Frame()
		if provClicks != 1 || provID.Peek() != "p2" {
			t.Fatalf("genuine provider click failed: clicks=%d prov=%q", provClicks, provID.Peek())
		}

		rowPt := pointCenter(testkit.Bounds(t, tt, ui.RoleListItem, "Beta"))
		assertCrossButtonHijackBlocked(t, tt, otherPt, rowPt, func() int { return modelClicks }, "model row")
		assertDoubleFlushAncestorDisableBlocked(t, tt, ancDis, rowPt, func() int { return modelClicks }, "model row")

		tt.MoveTo(rowPt)
		tt.Frame()
		starPt := pointCenter(testkit.Bounds(t, tt, ui.RoleButton, "Favorite Beta"))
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
		tt := testkit.NewToolbar(t, 760, 480, false, func() {
			testkit.WithReducedMotion(func() {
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
		var goalState goal.State
		t.Cleanup(goalState.Dismiss)
		goalState.Open = true

		ancDis := ui.NewSignal(false)
		goalPhase := ui.NewSignal(goal.Active)
		var cancelClicks, pauseClicks, orchChanges int

		tt := testkit.NewToolbar(t, 820, 560, false, func() {
			testkit.WithReducedMotion(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.ButtonBase().Label("Other").Style(s.Width(80), s.Height(28)).OnClick(func() {})
					ui.Box().Disabled(ancDis.Get).Style(s.Width(s.Fill)).Children(func() {
						composer.Composer(state, composer.Options{
							Orchestration: composer.OrchestrationOptions{
								Enabled:  true,
								OnChange: func() { orchChanges++ },
							},
							TopTray: func() {
								goal.Popover(&goalState, goal.Options{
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
		goalPhase.Set(goal.Paused)
		ui.Flush()
		tt.Release(pausePt)
		tt.Frame()
		if pauseClicks != 0 {
			t.Fatalf("goal pause fired across phase mutation: pauseClicks=%d", pauseClicks)
		}
		goalPhase.Set(goal.Active)
		tt.Frame()
		tt.Press(cancelPt, 0)
		goalPhase.Set(goal.Paused)
		ui.Flush()
		tt.Release(cancelPt)
		tt.Frame()
		if cancelClicks != 0 {
			t.Fatalf("goal cancel fired across phase mutation: cancelClicks=%d", cancelClicks)
		}
		goalPhase.Set(goal.Active)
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

	tt := testkit.NewToolbar(t, 860, 460, false, func() {
		testkit.WithReducedMotion(func() {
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

	tt := testkit.NewToolbar(t, 680, 360, false, func() {
		testkit.WithReducedMotion(func() {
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

	tt := testkit.NewToolbar(t, 680, 360, false, func() {
		c := ui.Current()
		post = c.Post
		testkit.WithReducedMotion(func() {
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
	tt := testkit.NewToolbar(t, 760, 420, false, func() {
		testkit.WithReducedMotion(func() {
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
