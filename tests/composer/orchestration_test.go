package composer_test

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type orchFixture struct {
	update    func()
	state     *composer.State
	placement composer.OrchestrationPlacement
	dark      bool
	submits   []composer.SubmitEvent
	steers    []composer.TurnBlock
	changes   int
	rejects   []string
}

func setupOrchestration(t testing.TB, width, height int, configure func(*orchFixture)) (*orchFixture, *testkit.Harness) {
	f := &orchFixture{
		state:     composer.NewState(),
		placement: composer.OrchestrationAboveTopTray,
	}
	if configure != nil {
		configure(f)
	}
	tt := newTester(t, func() {
		c := ui.Current()
		rev := ui.NewSignal(0)
		f.update = func() { rev.Set(rev.Peek() + 1) }
		ui.Watch(rev.Get, func(_, _ int) { c.SetTheme(theme.Theme(f.dark)) })

		type orchMountKey struct {
			state     *composer.State
			placement composer.OrchestrationPlacement
		}
		ui.DynamicOn(func() orchMountKey {
			rev.Get()
			return orchMountKey{state: f.state, placement: f.placement}
		}, func(k orchMountKey) {
			composer.Composer(k.state, composer.Options{
				Status:             statusVal(composer.StatusStreaming),
				SendModeVisibility: composer.SendModeHidden,
				SubmitShortcut:     composer.SubmitEnter,
				MinLines:           3,
				TopTray: func() {
					ui.Text("Working · 12s").Style(s.FontSize(11))
				},
				Orchestration: composer.OrchestrationOptions{
					Enabled:   true,
					Placement: k.placement,
					OnSteer: func(blk composer.TurnBlock) {
						f.steers = append(f.steers, blk)
					},
					OnChange: func() {
						f.changes++
					},
					OnReject: func(reason string) {
						f.rejects = append(f.rejects, reason)
					},
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					f.submits = append(f.submits, ev)
					atts := f.state.ConsumeIncludedDraftAttachments()
					if ev.Mode != composer.SendModeSteer {
						f.state.EnqueueBlock(ev.Text, ev.References, atts)
					}
					f.state.ClearDraft()
				},
			})
		})
	}, float32(width), float32(height))
	tt.SetLocale("en")
	tt.Frame()
	return f, tt
}

func TestOrchestrationPlacementVariantsRender(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("Check icon vertical offset", nil, []composer.QueuedAttachment{
			{ID: "a1", Kind: "image", Name: "icon.png"},
		})
		b2a := f.state.EnqueueBlock("Add folder drill-down tests", nil, nil)
		b2b := f.state.EnqueueBlock("Verify locale parity", nil, nil)
		f.state.MergeBlocks(b2b.ID, b2a.ID)
		f.state.EnqueueBarrier("/compact")
	})

	if !tt.HasText("Queue") {
		t.Fatal("expected above-TopTray orchestration rail label to render")
	}
	if !tt.HasText("/compact") {
		t.Fatal("expected /compact barrier pill to render")
	}
	if !tt.HasText("+2") {
		t.Fatal("expected merged +2 badge to render")
	}

	// Switch to inside-card-top placement and dark theme; must render cleanly.
	f.placement = composer.OrchestrationInsideCardTop
	f.update()
	f.dark = true
	f.update()
	tt.Frame()
	if !tt.HasText("Queue") || !tt.HasText("/compact") {
		t.Fatal("expected inside-card orchestration rail to render in dark mode")
	}
}

func TestOrchestrationEnterEnqueuesAndCtrlEnterSteers(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, nil)

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("queued turn alpha")
	tt.Key(0, ui.KeyEnter)

	if len(f.submits) != 1 {
		t.Fatalf("expected 1 submit on Enter, got %d", len(f.submits))
	}
	if f.submits[0].Mode != composer.SendModeQueue {
		t.Fatalf("expected Enter mode=SendModeQueue, got %v", f.submits[0].Mode)
	}
	if f.state.OrchestrationTurnCount() != 1 {
		t.Fatalf("expected 1 orchestrated turn, got %d", f.state.OrchestrationTurnCount())
	}

	tt.Type("urgent steer note")
	tt.Key(ui.Ctrl, ui.KeyEnter)

	if len(f.submits) != 2 {
		t.Fatalf("expected 2 submits after Ctrl+Enter, got %d", len(f.submits))
	}
	if f.submits[1].Mode != composer.SendModeSteer {
		t.Fatalf("expected Ctrl+Enter mode=SendModeSteer, got %v", f.submits[1].Mode)
	}
	if f.state.OrchestrationTurnCount() != 1 {
		t.Fatalf("expected Ctrl+Enter steer to bypass orchestration queue, got %d turns", f.state.OrchestrationTurnCount())
	}
}

func TestOrchestrationCheckoutAutoStashCommitAndCancel(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.ReplaceDraft("unsent main draft")
		f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "d1", Kind: "file", Name: "spec.md"})
		f.state.EnqueueBlock("first queued turn", nil, []composer.QueuedAttachment{
			{ID: "q1", Kind: "image", Name: "shot.png"},
		})
		f.state.EnqueueBlock("second queued turn", nil, nil)
	})

	blocks := f.state.OrchestrationBlocks()
	if len(blocks) != 2 {
		t.Fatalf("expected 2 queued blocks, got %d", len(blocks))
	}

	// Checkout head block #1 while holding an unsent main draft.
	if !f.state.CheckoutBlock(blocks[0].ID) {
		t.Fatal("CheckoutBlock(#1) failed")
	}
	tt.Frame()

	if !f.state.HasActiveCheckout() || !f.state.HasStashedDraft() {
		t.Fatalf("expected active checkout and stashed draft")
	}
	if f.state.Text != "first queued turn" {
		t.Fatalf("editor did not load checked-out block text: got %q", f.state.Text)
	}
	if !tt.HasText("Draft stashed") {
		t.Fatal("expected checkout banner to display auto-stash hint")
	}
	// Head block checkout MUST pause auto-dispatch.
	if _, ok := f.state.PopNextBlock(); ok {
		t.Fatal("expected PopNextBlock to pause while head block is checked out")
	}

	// Edit in main composer and press Enter to commit in-place and restore stashed draft.
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer during checkout: %v", err)
	}
	tt.Type(" updated")
	tt.Key(0, ui.KeyEnter)

	if f.state.HasActiveCheckout() {
		t.Fatal("Enter should commit checkout and clear checkout state")
	}
	if len(f.submits) != 0 {
		t.Fatalf("Enter during checkout must not trigger OnSubmit; got %d submits", len(f.submits))
	}
	if f.state.Text != "unsent main draft" {
		t.Fatalf("expected stashed draft to be restored, got %q", f.state.Text)
	}
	if len(f.state.DraftAttachments()) != 1 || f.state.DraftAttachments()[0].Name != "spec.md" {
		t.Fatalf("expected stashed attachment spec.md to be restored, got %+v", f.state.DraftAttachments())
	}

	// Head block is now ready to dispatch and carries the edited text.
	next, ok := f.state.NextDispatchableBlock()
	if !ok {
		t.Fatal("expected head block to be dispatchable after commit")
	}
	if !strings.Contains(next.Messages[0].Text, "first queued turn") || !strings.Contains(next.Messages[0].Text, "updated") {
		t.Fatalf("expected committed edit in slot #1, got %q", next.Messages[0].Text)
	}

	// Checkout block #2, edit it, then cancel via Esc -> restores both block #2 and stashed draft.
	if !f.state.CheckoutBlock(blocks[1].ID) {
		t.Fatal("CheckoutBlock(#2) failed")
	}
	tt.Frame()
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer for cancel test: %v", err)
	}
	tt.Type(" discarded")
	tt.Key(0, ui.KeyEscape)

	if f.state.HasActiveCheckout() {
		t.Fatal("Esc should cancel active checkout")
	}
	if f.state.Text != "unsent main draft" {
		t.Fatalf("Esc cancel should restore stashed draft, got %q", f.state.Text)
	}
	after := f.state.OrchestrationBlocks()
	if after[1].Messages[0].Text != "second queued turn" {
		t.Fatalf("Esc cancel should preserve block #2 verbatim, got %q", after[1].Messages[0].Text)
	}
}

func TestOrchestrationBarrierRejectsCrossMergeAndSplitWorks(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, nil)
	b1 := f.state.EnqueueBlock("before barrier A", nil, nil)
	b2 := f.state.EnqueueBlock("before barrier B", nil, nil)
	f.state.EnqueueBarrier("/compact")
	b3 := f.state.EnqueueBlock("after barrier C", nil, nil)
	tt.Frame()

	// Cross-barrier merge must fail.
	if f.state.MergeBlocks(b3.ID, b1.ID) {
		t.Fatal("expected cross-barrier merge to be rejected")
	}

	// Same-side merge succeeds, then SplitBlock restores two separate blocks.
	if !f.state.MergeBlocks(b2.ID, b1.ID) {
		t.Fatal("expected same-side merge to succeed")
	}
	if f.state.OrchestrationTurnCount() != 2 || f.state.OrchestrationMessageCount() != 3 {
		t.Fatalf("unexpected counts after merge: turns=%d msgs=%d", f.state.OrchestrationTurnCount(), f.state.OrchestrationMessageCount())
	}
	if !f.state.SplitBlock(b1.ID) {
		t.Fatal("expected SplitBlock to unmerge turn")
	}
	if f.state.OrchestrationTurnCount() != 3 {
		t.Fatalf("expected 3 turns after split, got %d", f.state.OrchestrationTurnCount())
	}
}

func TestOrchestrationDraftDockScopeFiltering(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "a1", Kind: "image", Name: "keep.png"})
		f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "a2", Kind: "file", Name: "defer.md"})
	})

	if !tt.HasText("keep.png") || !tt.HasText("defer.md") {
		t.Fatal("expected compact toolbar dock chips to render")
	}

	click(t, tt, "defer.md")
	if f.state.IsDraftAttachmentIncluded("a2") {
		t.Fatal("clicking the file chip should exclude it")
	}

	click(t, tt, "Select attachments and references for next send")
	scopeImage, ok := tt.AccessByRole(ui.RoleCheckBox, "keep.png")
	if !ok || !scopeImage.Checked {
		t.Fatal("scope picker should show the included image attachment")
	}
	r := scopeImage.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if f.state.IsDraftAttachmentIncluded("a1") {
		t.Fatal("scope picker should toggle the image attachment")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !f.state.IsDraftAttachmentIncluded("a1") {
		t.Fatal("scope picker should restore the image attachment")
	}
	click(t, tt, "Done")

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("ship with keep only")
	tt.Key(0, ui.KeyEnter)

	if len(f.submits) != 1 {
		t.Fatalf("expected 1 submit, got %d", len(f.submits))
	}
	if len(f.submits[0].DraftAttachments) != 1 || f.submits[0].DraftAttachments[0].ID != "a1" {
		t.Fatalf("expected only included attachment a1 in SubmitEvent, got %+v", f.submits[0].DraftAttachments)
	}
	// Excluded attachment defer.md must remain in the draft dock for a later turn.
	remaining := f.state.DraftAttachments()
	if len(remaining) != 1 || remaining[0].ID != "a2" {
		t.Fatalf("expected excluded attachment a2 to remain in draft dock, got %+v", remaining)
	}
}

func TestOrchestrationCheckoutRespectsSubmitModEnterAndOverviewCheckboxes(t *testing.T) {
	state := composer.NewState()
	state.EnqueueBlock("first queued line", nil, nil)
	state.EnqueueBlock("second queued line", nil, nil)
	blocks := state.OrchestrationBlocks()

	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
			composer.Composer(state, composer.Options{
				Status:         statusVal(composer.StatusStreaming),
				SubmitShortcut: composer.SubmitModEnter,
				Orchestration: composer.OrchestrationOptions{
					Enabled:   true,
					Placement: composer.OrchestrationAboveTopTray,
				},
				OnSubmit: func(composer.SubmitEvent) {},
			})
		})
	}, 720, 480)
	tt.SetLocale("en")
	tt.Frame()

	// Overview popover exposes accessible checkboxes and message count unit.
	click(t, tt, "Manage queue and batch merge")
	cb, ok := tt.AccessByRole(ui.RoleCheckBox, "#1 first queued line")
	if !ok || cb.Checked {
		t.Fatalf("expected unchecked checkbox for #1 in overview popover, got ok=%v checked=%v", ok, cb.Checked)
	}
	if !tt.HasText("1 msg") {
		t.Fatal("expected explicit message count unit in overview popover")
	}
	tt.Key(0, ui.KeyEscape)

	// Checkout #1 under SubmitModEnter: plain Enter inserts a newline instead of committing; Ctrl+Enter commits.
	if !state.CheckoutBlock(blocks[0].ID) {
		t.Fatal("CheckoutBlock(#1) failed")
	}
	tt.Frame()
	if !tt.HasText("Ctrl+↵ · Save") {
		t.Fatal("expected checkout banner to display Ctrl+↵ shortcut under SubmitModEnter")
	}
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if !state.HasActiveCheckout() {
		t.Fatal("plain Enter must not commit checkout when SubmitShortcut == SubmitModEnter")
	}
	tt.Type("second line")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if state.HasActiveCheckout() {
		t.Fatal("Ctrl+Enter should commit checkout under SubmitModEnter")
	}
	updated := state.OrchestrationBlocks()[0].Messages[0].Text
	if !strings.Contains(updated, "\n") || !strings.Contains(updated, "second line") {
		t.Fatalf("expected multiline edit preserved in committed block, got %q", updated)
	}
}

func TestCheckoutSurvivesQueueHide(t *testing.T) {
	state := composer.NewState()
	enabled := ui.NewSignal(true)
	var sent []string
	tt := newTester(t, func() {
		ui.DynamicOn(enabled.Get, func(en bool) {
			composer.Composer(state, composer.Options{
				SubmitShortcut: composer.SubmitEnter,
				Orchestration:  composer.OrchestrationOptions{Enabled: en},
				OnSubmit:       func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) },
			})
		})
	}, 720, 480)
	tt.SetLocale("en")
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		state.ClearOrchestration()
		block := state.EnqueueBlock("queued", nil, nil)
		enabled.Set(true)
		state.ReplaceDraft("ordinary draft")
		tt.Frame()
		if !state.CheckoutBlock(block.ID) {
			t.Fatal("checkout failed")
		}
		state.ReplaceDraft("edited")
		enabled.Set(false)
		tt.Frame()
		click(t, tt, "Message composer")
		tt.Key(0, key)
		if len(sent) != 0 || state.HasActiveCheckout() || state.Text != "ordinary draft" {
			t.Fatalf("hidden queue, key %v: submitted %v, checkout %v, draft %q", key, sent, state.HasActiveCheckout(), state.Text)
		}
		want := "edited"
		if key == ui.KeyEscape {
			want = "queued"
		}
		if got := state.OrchestrationBlocks()[0].Messages[0].Text; got != want {
			t.Fatalf("queue entry = %q, want %q", got, want)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "ordinary draft" {
		t.Fatalf("normal draft after checkout submitted as %v", sent)
	}
}

func TestQueueKeyboardReorderKeepsFocusedBlock(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		for _, name := range []string{"alpha", "beta", "gamma"} {
			f.state.EnqueueBlock(name, nil, nil)
		}
	})
	for i := 0; i < 30 && !tt.Focused("#1 alpha"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("#1 alpha") {
		t.Fatal("could not focus first queue block")
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if !tt.Focused("#2 alpha") || f.changes != 1 || f.state.OrchestrationBlocks()[1].Messages[0].Text != "alpha" {
		t.Fatalf("keyboard reorder crossed block identities: changes %d, blocks %+v", f.changes, f.state.OrchestrationBlocks())
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "alpha" || !f.state.HasActiveCheckout() {
		t.Fatalf("Enter checked out %q", f.state.Text)
	}
}

func TestQueueConsecutiveRemovalAtSamePoint(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement composer.OrchestrationPlacement
	}{
		{"above top tray", composer.OrchestrationAboveTopTray},
		{"inside card", composer.OrchestrationInsideCardTop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setupOrchestration(t, 1040, 480, func(f *orchFixture) {
				f.placement = tc.placement
				f.state.EnqueueBlock("alpha", nil, nil)
				merged := f.state.EnqueueBlock("review attachment and confirm the full title", nil, []composer.QueuedAttachment{
					{ID: "spec", Kind: "file", Name: "spec.md"},
				})
				extra := f.state.EnqueueBlock("check the result", nil, nil)
				f.state.MergeBlocks(extra.ID, merged.ID)
				f.state.EnqueueBarrier("/compact")
				// Cross a digit boundary in both rail counters during removal.
				for range 8 {
					f.state.EnqueueBlock("later turn", nil, nil)
				}
			})
			ids := func() []string {
				var ids []string
				for _, block := range f.state.OrchestrationBlocks() {
					ids = append(ids, block.ID)
				}
				return ids
			}
			removeCenter := func() (float32, float32) {
				t.Helper()
				action, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
				if !ok || action.Offscreen {
					t.Fatalf("missing visible remove action: %+v", action)
				}
				r := action.Bounds
				return r.X + r.W/2, r.Y + r.H/2
			}

			initial := ids()
			first, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
			if !ok || first.Offscreen {
				t.Fatal("missing first queue block")
			}
			tt.MoveTo(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
			tt.Advance(200 * time.Millisecond)
			x, y := removeCenter()
			tt.MoveTo(ui.Point{X: x, Y: y})
			for i := range 3 {
				gotX, gotY := removeCenter()
				if gotX != x || gotY != y {
					t.Fatalf("block %s moved the remove center from (%g, %g) to (%g, %g)", initial[i], x, y, gotX, gotY)
				}
				tt.Press(ui.Point{X: x, Y: y}, 0)
				tt.Release(ui.Point{X: x, Y: y})
				if got := ids(); !slices.Equal(got, initial[i+1:]) || f.changes != i+1 {
					t.Fatalf("click %d should remove only %s: remaining IDs %v, changes %d", i+1, initial[i], got, f.changes)
				}
			}
			t.Logf("removed three queue blocks at (%g, %g) DIP", x, y)
		})
	}
}

func TestQueueRemovalMotionKeepsActionsAnchored(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement composer.OrchestrationPlacement
		reduced   bool
	}{
		{"above top tray", composer.OrchestrationAboveTopTray, false},
		{"inside card", composer.OrchestrationInsideCardTop, false},
		{"reduced motion", composer.OrchestrationInsideCardTop, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
				f.placement = tc.placement
				f.state.EnqueueBlock("first turn", nil, nil)
				f.state.EnqueueBlock("second turn", nil, nil)
			})
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.reduced})
			bounds := func(role ui.AccessRole, label string) ui.Rect {
				t.Helper()
				node, ok := tt.AccessByRole(role, label)
				if !ok || node.Offscreen {
					t.Fatalf("missing visible %q", label)
				}
				return node.Bounds
			}
			titleX := func() float32 {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleText, "second turn")
				title := node.Bounds
				if !ok {
					t.Fatal("missing successor title")
				}
				return title.X
			}

			first := bounds(ui.RoleGroup, "#1 first turn")
			tt.MoveTo(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2})
			tt.Advance(200 * time.Millisecond)
			remove := bounds(ui.RoleButton, "Remove block")
			x, y := remove.X+remove.W/2, remove.Y+remove.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.ClickAt(ui.Point{X: x, Y: y})
			startX := titleX()
			verifySlot := func() {
				t.Helper()
				if got := bounds(ui.RoleGroup, "#1 second turn"); got != first {
					t.Errorf("successor block moved from its slot: %v, want %v", got, first)
				}
				if got := bounds(ui.RoleButton, "Remove block"); got != remove {
					t.Errorf("remove action moved from its slot: %v, want %v", got, remove)
				}
			}
			verifySlot()
			tt.Advance(40 * time.Millisecond)
			midX := titleX()
			verifySlot()
			tt.Advance(200 * time.Millisecond)
			endX := titleX()
			verifySlot()
			if tc.reduced {
				if startX != endX || midX != endX {
					t.Errorf("reduced motion moved the title through %g, %g, %g", startX, midX, endX)
				}
			} else if !(startX > midX && midX > endX && startX-endX <= 8) {
				t.Errorf("title did not glide a short distance into the slot: %g, %g, %g", startX, midX, endX)
			}

			before := bounds(ui.RoleTextField, "Message composer").Y
			tt.ClickAt(ui.Point{X: x, Y: y})
			if f.changes != 2 || len(f.state.OrchestrationBlocks()) != 0 {
				t.Fatal("both deletes should take effect immediately")
			}
			start := bounds(ui.RoleTextField, "Message composer").Y
			tt.Advance(40 * time.Millisecond)
			mid := bounds(ui.RoleTextField, "Message composer").Y
			tt.Advance(200 * time.Millisecond)
			end := bounds(ui.RoleTextField, "Message composer").Y
			if tc.reduced {
				if !(before > end && start == end && mid == end) {
					t.Errorf("reduced motion should clear the empty rail at once: %g, %g, %g, %g", before, start, mid, end)
				}
			} else if !(before == start && start > mid && mid > end) {
				t.Errorf("the empty rail did not close in place: %g, %g, %g, %g", before, start, mid, end)
			}
		})
	}
}

func TestQueueNarrowScrollPreviewAndRemovalFocus(t *testing.T) {
	const barrierLabel = "/compact · Hard barrier"
	const mergedLabel = "#1 review the attachment b…"
	f, tt := setupOrchestration(t, 390, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, nil)
		merged := f.state.EnqueueBlock("review the attachment before merging\nThe full note is available here.", nil, []composer.QueuedAttachment{
			{ID: "spec", Kind: "file", Name: "spec.md"},
		})
		extra := f.state.EnqueueBlock("Check the result separately.", nil, nil)
		f.state.MergeBlocks(extra.ID, merged.ID)
		f.state.EnqueueBarrier("/compact")
	})
	pill := func(name string) ui.AccessInfo {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleGroup, name)
		if !ok {
			t.Fatalf("missing queue pill %q in %q", name, tt.Texts())
		}
		return node
	}
	focusByTab := func(name string) {
		t.Helper()
		for range 30 {
			if node, ok := tt.AccessNamed(name); ok && node.Focused {
				return
			}
			tt.Key(0, ui.KeyTab)
		}
		t.Fatalf("Tab did not reach %q", name)
	}

	if !pill(barrierLabel).Offscreen {
		t.Fatal("the last pill should initially be outside the narrow scroll viewport")
	}
	first := pill("#1 alpha").Bounds
	x, y := first.X+first.W/2, first.Y+first.H/2
	tt.Scroll(ui.Point{X: x, Y: y}, 800, 0)
	barrier := pill(barrierLabel)
	if barrier.Offscreen || !pill("#1 alpha").Offscreen {
		t.Fatalf("horizontal scroll did not reveal the barrier at the end: %+v", barrier)
	}
	tt.MoveTo(ui.Point{X: barrier.Bounds.X + barrier.Bounds.W/2, Y: y})
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Compact now"); !ok {
		t.Fatal("the scrolled barrier should expose its compact action")
	}
	tt.Scroll(ui.Point{X: x, Y: y}, -800, 0)
	tt.MoveTo(ui.Point{X: 0, Y: 460})
	tt.Advance(200 * time.Millisecond)
	if got := pill("#1 alpha").Bounds; got != first {
		t.Fatalf("scrolling back moved the first pill from %v to %v", first, got)
	}

	focusByTab("#1 alpha")
	focusByTab("Remove block")
	tt.Key(0, ui.KeyEnter)
	if merged := pill(mergedLabel); f.changes != 1 || !merged.Focused {
		t.Fatalf("removing the first block should focus the merged successor; changes=%d pill=%+v",
			f.changes, merged)
	}
	tt.Advance(200 * time.Millisecond)
	for _, name := range []string{"review the attachment before merging\nThe full note is available here.", "Check the result separately.", "spec.md"} {
		if !tt.HasText(name) {
			t.Errorf("the merged preview should show %q", name)
		}
	}

	focusByTab("Remove block")
	tt.Key(0, ui.KeyEnter)
	if f.changes != 2 || !tt.Focused(barrierLabel) {
		t.Fatal("removing the merged block should focus the compact barrier")
	}
	focusByTab("Remove block")
	tt.Key(0, ui.KeyEnter)
	if f.changes != 3 || len(f.state.OrchestrationBlocks()) != 0 || !tt.Focused("Message composer") {
		t.Fatal("removing the last block should return focus to the editor")
	}
}

func TestQueueHoverOverlaysTitleAndHighlightsWithdraw(t *testing.T) {
	const title = "Review the attachment and verify the full queue title"
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.dark = true
		f.state.EnqueueBlock(title, nil, nil)
	})
	node, ok := tt.AccessByRole(ui.RoleText, title)
	text := node.Bounds
	if !ok {
		t.Fatal("missing resting queue title")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Withdraw to edit"); ok {
		t.Fatal("the resting block should not expose actions")
	}
	resting := tt.Image()
	tt.MoveTo(ui.Point{X: text.X + 4, Y: text.Y + text.H/2})
	tt.Advance(200 * time.Millisecond)
	remove, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
	if !ok || text.X+text.W <= remove.Bounds.X {
		t.Fatalf("the resting title should extend underneath the action layer: title=%v remove=%v", text, remove.Bounds)
	}
	if got, _ := tt.AccessByRole(ui.RoleText, title); got.Bounds != text {
		t.Fatalf("revealing actions moved the title from %v to %v", text, got)
	}
	steer, ok := tt.AccessByRole(ui.RoleButton, "Send immediately")
	if !ok {
		t.Fatal("missing first action on hover")
	}
	titleInk := func(img *image.RGBA, start, end float32) int {
		var count int
		for y := int(text.Y); y < int(text.Y+text.H); y++ {
			for x := int(start); x < int(end); x++ {
				p := img.RGBAAt(x, y)
				// The title is brighter than the unhovered action glyphs.
				if p.R >= 190 && p.G >= 190 && p.B >= 190 {
					count++
				}
			}
		}
		return count
	}
	edge := steer.Bounds.X
	if titleInk(resting, text.X, edge-8) == 0 || titleInk(resting, edge, text.X+text.W) == 0 {
		t.Fatal("test title should paint on both sides of the action boundary")
	}
	revealed := tt.Image()
	if titleInk(revealed, text.X, edge-8) == 0 {
		t.Error("revealing actions erased the leading title")
	}
	if titleInk(revealed, edge, text.X+text.W) != 0 {
		t.Error("title ink remains underneath the action buttons")
	}
	withdraw, ok := tt.AccessByRole(ui.RoleButton, "Withdraw to edit")
	if !ok {
		t.Fatal("missing withdraw action on hover")
	}
	r := withdraw.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	// Sample beside the glyph to see the control's face under the pointer.
	before := tt.Image().RGBAAt(int(r.X+2), int(y))
	tt.MoveTo(ui.Point{X: x, Y: y})
	after := tt.Image().RGBAAt(int(r.X+2), int(y))
	want := theme.TokensFor(theme.Theme(true)).Surface.Pressed
	if after == before || after.R != want.R || after.G != want.G || after.B != want.B {
		t.Errorf("withdraw face on hover = %v from %v, want %v", after, before, want)
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !f.state.HasActiveCheckout() || f.state.Text != title || f.changes != 1 {
		t.Fatal("clicking the overlaid arrow should withdraw the block to the editor")
	}
}

func TestQueuePillBoundsStayFixedOnHoverAndFocus(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement composer.OrchestrationPlacement
	}{
		{"above top tray", composer.OrchestrationAboveTopTray},
		{"inside card", composer.OrchestrationInsideCardTop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
				f.placement = tc.placement
				alpha := f.state.EnqueueBlock("alpha", nil, nil)
				extra := f.state.EnqueueBlock("extra", nil, nil)
				f.state.MergeBlocks(extra.ID, alpha.ID)
				f.state.EnqueueBlock("beta", nil, nil)
				f.state.EnqueueBarrier("/compact")
			})
			pillBounds := func(name string) ui.Rect {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleGroup, name)
				if !ok || node.Offscreen {
					t.Fatalf("missing visible queue pill %q: %+v", name, node)
				}
				return node.Bounds
			}
			first := pillBounds("#1 alpha")
			second := pillBounds("#2 beta")
			barrier := pillBounds("/compact · Hard barrier")
			if first.W != second.W || second.W != barrier.W {
				t.Fatalf("pill widths differ: merged=%g ordinary=%g barrier=%g", first.W, second.W, barrier.W)
			}
			assertBounds := func(phase string) {
				t.Helper()
				if got := pillBounds("#1 alpha"); got != first {
					t.Errorf("%s changed first pill bounds from %v to %v", phase, first, got)
				}
				if got := pillBounds("#2 beta"); got != second {
					t.Errorf("%s changed second pill bounds from %v to %v", phase, second, got)
				}
				if got := pillBounds("/compact · Hard barrier"); got != barrier {
					t.Errorf("%s changed barrier pill bounds from %v to %v", phase, barrier, got)
				}
			}
			tt.MoveTo(ui.Point{X: first.X + first.W/4, Y: first.Y + first.H/2})
			tt.Advance(70 * time.Millisecond)
			assertBounds("hover transition")
			tt.Advance(200 * time.Millisecond)
			assertBounds("hover")
			if !tt.HasText("Split") {
				t.Fatal("hover did not reveal the merged pill actions")
			}
			tt.MoveTo(ui.Point{X: 0, Y: 400})
			tt.Advance(200 * time.Millisecond)
			assertBounds("hover exit")
			for i := 0; i < 30 && !tt.Focused("#1 alpha"); i++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("#1 alpha") {
				t.Fatal("could not focus first queue pill")
			}
			tt.Advance(70 * time.Millisecond)
			assertBounds("focus transition")
			tt.Advance(200 * time.Millisecond)
			assertBounds("focus")
			if !tt.HasText("Split") {
				t.Fatal("keyboard focus did not reveal the merged pill actions")
			}

			// The neighbor's original center must still be its drop target
			// when the source starts a drag with an open tray.
			tt.Press(ui.Point{X: first.X + first.W/4, Y: first.Y + first.H/2}, 0)
			x, y := second.X+second.W/2, second.Y+second.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			blocks := f.state.OrchestrationBlocks()
			if f.changes != 1 || len(blocks) != 2 || len(blocks[0].Messages) != 3 {
				t.Fatalf("drop at the original neighbor center did not merge the turns: changes=%d blocks=%+v", f.changes, blocks)
			}
		})
	}
}

func TestQueueRemovalAtScrollEndKeepsPointerTarget(t *testing.T) {
	for _, tc := range []struct {
		name      string
		direction ui.Direction
		zoom      float32
		scroll    float32
		reduced   bool
		placement composer.OrchestrationPlacement
	}{
		{"left-to-right", ui.LeftToRight, 1, 2000, false, composer.OrchestrationAboveTopTray},
		{"right-to-left", ui.RightToLeft, 1, -2000, false, composer.OrchestrationAboveTopTray},
		{"zoomed", ui.LeftToRight, 1.25, 2000, false, composer.OrchestrationAboveTopTray},
		{"reduced motion", ui.LeftToRight, 1, 2000, true, composer.OrchestrationAboveTopTray},
		{"inside card", ui.LeftToRight, 1, 2000, false, composer.OrchestrationInsideCardTop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ids []string
			f, tt := setupOrchestration(t, int(490*tc.zoom), 480, func(f *orchFixture) {
				f.placement = tc.placement
				for _, title := range []string{"alpha", "beta", "gamma", "delta", "epsilon"} {
					ids = append(ids, f.state.EnqueueBlock(title, nil, nil).ID)
				}
			})
			tt.SetDirection(tc.direction)
			tt.SetZoom(tc.zoom)
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.reduced})
			bounds := func(role ui.AccessRole, name string) ui.Rect {
				t.Helper()
				item, ok := tt.AccessByRole(role, name)
				if !ok || item.Offscreen {
					t.Fatalf("missing visible %q", name)
				}
				return item.Bounds
			}
			assertQueue := func(wantIDs []string, wantChanges int) {
				t.Helper()
				var gotIDs []string
				for _, block := range f.state.OrchestrationBlocks() {
					gotIDs = append(gotIDs, block.ID)
				}
				if !slices.Equal(gotIDs, wantIDs) || f.changes != wantChanges {
					t.Fatalf("queue IDs %v, changes %d; want %v, changes %d", gotIDs, f.changes, wantIDs, wantChanges)
				}
			}
			first := bounds(ui.RoleGroup, "#1 alpha")
			tt.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}, tc.scroll, 0)
			last := bounds(ui.RoleGroup, "#5 epsilon")
			penultimate := bounds(ui.RoleGroup, "#4 delta")
			tt.MoveTo(ui.Point{X: penultimate.X + penultimate.W/2, Y: penultimate.Y + penultimate.H/2})
			tt.Advance(200 * time.Millisecond)
			remove := bounds(ui.RoleButton, "Remove block")
			x, y := remove.X+remove.W/2, remove.Y+remove.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.ClickAt(ui.Point{X: x, Y: y})
			assertQueue(append(slices.Clone(ids[:3]), ids[4]), 1)
			tt.Advance(250 * time.Millisecond)
			if got := bounds(ui.RoleGroup, "#4 epsilon"); got != penultimate {
				t.Errorf("scrolled successor moved from %v to %v", penultimate, got)
			}
			if got := bounds(ui.RoleButton, "Remove block"); got != remove {
				t.Errorf("scrolled Remove moved from %v to %v", remove, got)
			}
			tt.ClickAt(ui.Point{X: x, Y: y})
			assertQueue(ids[:3], 2)

			// There is no successor. A third click must leave the predecessor alone.
			tt.ClickAt(ui.Point{X: x, Y: y})
			assertQueue(ids[:3], 2)

			tt.MoveTo(ui.Point{X: 0, Y: 470})
			tt.Advance(250 * time.Millisecond)
			if got := bounds(ui.RoleGroup, "#3 gamma"); got != last {
				t.Errorf("leaving the rail should restore its natural scroll end: %v, want %v", got, last)
			}
		})
	}
}

func TestQueuePointerOwnsPreviewWithKeyboardFocusElsewhere(t *testing.T) {
	_, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
		f.state.EnqueueBlock("beta", nil, []composer.QueuedAttachment{{ID: "b", Kind: "file", Name: "beta.pdf"}})
	})
	tabTo := func(role ui.AccessRole, name string) {
		t.Helper()
		for range 30 {
			if item, ok := tt.AccessByRole(role, name); ok && item.Focused {
				return
			}
			tt.Key(0, ui.KeyTab)
		}
		t.Fatalf("Tab did not reach %q", name)
	}
	center := func(role ui.AccessRole, name string) ui.Point {
		t.Helper()
		item, ok := tt.AccessByRole(role, name)
		if !ok || item.Offscreen {
			t.Fatalf("missing visible %q", name)
		}
		return ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}
	}
	preview := func(want string) {
		t.Helper()
		tt.Advance(200 * time.Millisecond)
		item, _ := tt.AccessByRole(ui.RoleTooltip, "")
		if !strings.Contains(item.Name, want) {
			t.Fatalf("preview = %q, want %q", item.Name, want)
		}
	}

	tabTo(ui.RoleGroup, "#2 beta")
	preview("beta.pdf")
	tt.MoveTo(center(ui.RoleGroup, "#1 alpha"))
	preview("alpha.pdf")
	tt.MoveTo(ui.Point{X: 0, Y: 460})
	preview("beta.pdf")

	tabTo(ui.RoleButton, "Remove block")
	preview("Remove block")
	tt.MoveTo(center(ui.RoleButton, "Send immediately"))
	preview("Send immediately")
}

func TestQueuePresentationEndsWhenRailBecomesUnavailable(t *testing.T) {
	for _, mode := range []string{"queue disabled", "filtered queue disabled", "hidden route", "window hidden", "disabled ancestor"} {
		t.Run(mode, func(t *testing.T) {
			state := composer.NewState()
			state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
			unavailable := ui.NewSignal(false)
			tt := newTester(t, func() {
				ui.Column().Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).
					Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).Children(func() {
					ui.DynamicOn(func() bool {
						return !(unavailable.Get() && (mode == "queue disabled" || mode == "filtered queue disabled"))
					}, func(en bool) {
						composer.Composer(state, composer.Options{
							TopTray: func() { ui.Text("Top tray") },
							Orchestration: composer.OrchestrationOptions{
								Enabled:        en,
								HideBatchCards: mode == "filtered queue disabled",
							},
						})
					})
				})
			}, 760, 480)
			tt.SetLocale("en")
			tt.Frame()

			setUnavailable := func(value bool) {
				if mode == "window hidden" {
					tt.SetWindowHidden(value)
				} else {
					unavailable.Set(value)
					tt.SettleFrames(2)
				}
			}
			hoverFirst := func() {
				t.Helper()
				first, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
				if !ok || first.Offscreen {
					t.Fatal("queue block must be visible")
				}
				r := first.Bounds
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(200 * time.Millisecond)
				if !tt.HasText("alpha.pdf") {
					t.Fatal("queue preview must be visible before hiding")
				}
			}

			hoverFirst()
			setUnavailable(true)
			if item, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok && !item.Offscreen {
				t.Errorf("unavailable queue kept its preview: %q", item.Name)
			}
			setUnavailable(false)
			hoverFirst()

			remove, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
			if !ok || remove.Offscreen {
				t.Fatal("missing visible Remove")
			}
			r := remove.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			setUnavailable(true)
			setUnavailable(false)
			reopened, open := tt.AccessByRole(ui.RoleTextField, "Message composer")
			tt.Advance(250 * time.Millisecond)
			settled, done := tt.AccessByRole(ui.RoleTextField, "Message composer")
			if !open || !done || reopened.Bounds != settled.Bounds {
				t.Errorf("empty rail resumed closing after it became available: %v, settled %v", reopened.Bounds, settled.Bounds)
			}
		})
	}
}

func TestQueueOverviewClosesWhenMutationBecomesUnavailable(t *testing.T) {
	for _, mode := range []string{"disabled", "read-only", "disabled ancestor", "late disabled ancestor"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			state.EnqueueBlock("alpha", nil, nil)
			state.EnqueueBlock("beta", nil, nil)
			unavailable := ui.NewSignal(false)
			changes, rejects := 0, 0
			tt := newComposerTester(t, 760, 480, false, func() {
				parent := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).
					Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" })
				parent.Children(func() {
					comp := composer.Composer(&state, composer.Options{
						ReadOnly: func() bool { return unavailable.Get() && mode == "read-only" },
						Orchestration: composer.OrchestrationOptions{
							Enabled:  true,
							OnChange: func() { changes++ },
							OnReject: func(string) { rejects++ },
						},
					})
					if mode == "disabled" {
						comp.Disabled(unavailable)
					}
				})
				if mode == "late disabled ancestor" {
					parent.Disabled(unavailable)
				}
			})
			const trigger = "Manage queue and batch merge"
			click(t, tt, trigger)
			for _, label := range []string{"#1 alpha", "#2 beta"} {
				row, ok := tt.AccessByRole(ui.RoleCheckBox, label)
				if !ok {
					t.Fatalf("missing queue selection row %q", label)
				}
				r := row.Bounds
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				row, ok = tt.AccessByRole(ui.RoleCheckBox, label)
				if !ok || !row.Checked {
					t.Fatalf("queue row %q did not select", label)
				}
			}
			action := "Merge selected"
			if mode == "disabled" {
				action = "Clear all"
			}
			r, ok := tt.Find(action)
			if !ok {
				t.Fatalf("missing queue action %q", action)
			}

			// Release a press on the old popup in the frame that availability changes.
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			unavailable.Set(true)
			tt.Release(ui.Point{X: x, Y: y})
			tt.Frame()
			if btn, ok := tt.AccessByRole(ui.RoleButton, trigger); !ok || !btn.Disabled || btn.Expanded {
				t.Fatalf("unavailable overflow trigger = %+v (found %v)", btn, ok)
			}
			if tt.HasText("Merge selected") || tt.HasText("Clear all") {
				t.Fatal("queue overview stayed open while unavailable")
			}
			if len(state.OrchestrationBlocks()) != 2 || changes != 0 || rejects != 0 {
				t.Fatalf("unavailable overflow action mutated the queue or called the host: blocks=%v change=%d reject=%d", state.OrchestrationBlocks(), changes, rejects)
			}
			unavailable.Set(false)
			tt.SettleFrames(2)
			if tt.HasText("Clear all") {
				t.Fatal("the unavailable overview reopened")
			}
			click(t, tt, trigger)
			if !tt.HasText("Clear all") {
				t.Fatal("queue overview could not reopen on demand")
			}
		})
	}
}

func TestQueueReorderRTL(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source int
		target func([]ui.Rect) float32
		want   []string
	}{
		{"visual right end", 2, func(r []ui.Rect) float32 { return r[0].X + r[0].W + 3 }, []string{"gamma", "alpha", "beta"}},
		{"middle gap", 0, func(r []ui.Rect) float32 { return (r[1].X + r[2].X + r[2].W) / 2 }, []string{"beta", "alpha", "gamma"}},
		{"visual left end", 0, func(r []ui.Rect) float32 { return r[2].X - 3 }, []string{"beta", "gamma", "alpha"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state composer.State
			names := []string{"alpha", "beta", "gamma"}
			for _, name := range names {
				state.EnqueueBlock(name, nil, nil)
			}
			changes := 0
			tt := newComposerTester(t, 850, 480, false, func() {
				ui.Column().Style(s.Width(s.Fill)).Style(s.Pose(s.Transform{ScaleX: .9, ScaleY: .9})).Children(func() {
					withReducedMotion(func() {
						composer.Composer(&state, composer.Options{
							Orchestration: composer.OrchestrationOptions{
								Enabled: true, OnChange: func() { changes++ },
							},
						})
					})
				})
			})
			tt.SetDirection(ui.RightToLeft)
			tt.SetScale(1.25)
			tt.Frame()
			var bounds []ui.Rect
			for _, label := range []string{"#1 alpha", "#2 beta", "#3 gamma"} {
				pill, ok := tt.AccessByRole(ui.RoleGroup, label)
				if !ok || pill.Offscreen {
					t.Fatalf("missing visible pill %q", label)
				}
				bounds = append(bounds, pill.Bounds)
			}
			if !(bounds[0].X > bounds[1].X && bounds[1].X > bounds[2].X) {
				t.Fatalf("RTL queue bounds = %v", bounds)
			}
			from := bounds[tc.source]
			x, y := tc.target(bounds), from.Y+from.H/2
			tt.Press(ui.Point{X: from.X + from.W/2, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			var got []string
			for _, block := range state.OrchestrationBlocks() {
				got = append(got, block.Messages[0].Text)
			}
			if changes != 1 || !slices.Equal(got, tc.want) {
				t.Fatalf("drag produced %v in %d changes, want %v", got, changes, tc.want)
			}
		})
	}
}

func TestQueueKeyboardReorderRTL(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, nil)
		f.state.EnqueueBlock("beta", nil, nil)
	})
	tt.SetDirection(ui.RightToLeft)
	for i := 0; i < 30 && !tt.Focused("#1 alpha"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("#1 alpha") {
		t.Fatal("could not focus first RTL queue block")
	}
	tt.Key(ui.Alt, ui.KeyLeft)
	if !tt.Focused("#2 alpha") || f.state.OrchestrationBlocks()[1].Messages[0].Text != "alpha" {
		t.Fatalf("Alt+Left did not move the focused block visually left: %+v", f.state.OrchestrationBlocks())
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if !tt.Focused("#1 alpha") || f.state.OrchestrationBlocks()[0].Messages[0].Text != "alpha" || f.changes != 2 {
		t.Fatalf("Alt+Right did not move it back: %+v (%d changes)", f.state.OrchestrationBlocks(), f.changes)
	}
}

func TestQueueDragRetiresWhenComposerBecomesUnavailable(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "hidden route", "window hidden", "read only", "rail disabled"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			alpha := state.EnqueueBlock("alpha", nil, nil)
			beta := state.EnqueueBlock("beta", nil, nil)
			unavailable := ui.NewSignal(false)
			changes, rejects := 0, 0
			tt := newComposerTester(t, 760, 480, false, func() {
				ui.Column().Style(s.Width(s.Fill)).Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).
					Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).Children(func() {
					withReducedMotion(func() {
						ui.DynamicOn(func() bool {
							return !(unavailable.Get() && mode == "rail disabled")
						}, func(en bool) {
							comp := composer.Composer(&state, composer.Options{
								ReadOnly: func() bool { return unavailable.Get() && mode == "read only" },
								Orchestration: composer.OrchestrationOptions{
									Enabled:  en,
									OnChange: func() { changes++ },
									OnReject: func(string) { rejects++ },
								},
							})
							if mode == "disabled" {
								comp.Disabled(unavailable)
							}
						})
					})
				})
			})
			first, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
			second, ok2 := tt.AccessByRole(ui.RoleGroup, "#2 beta")
			if !ok || !ok2 {
				t.Fatal("missing queue pills")
			}
			a, b := first.Bounds, second.Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(ui.Point{X: a.X + a.W/2, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			lifted, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
			if !ok || lifted.Bounds.X <= a.X {
				t.Fatal("queue drag did not lift the source toward its target")
			}
			unavailable.Set(true)
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			unavailable.Set(false)
			if mode == "window hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			// Move the still-held pointer inside the merge target after restoring the rail.
			tt.MoveTo(ui.Point{X: x + 12, Y: y})
			tt.Release(ui.Point{X: x + 12, Y: y})
			if got := state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != alpha.ID || changes != 0 || rejects != 0 {
				t.Fatalf("retired drag: blocks=%v changes=%d rejects=%d", got, changes, rejects)
			}

			// A fresh press can still move the first block past the second.
			x = b.X + b.W - 2
			tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			if got := state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != beta.ID || changes != 1 || rejects != 0 {
				t.Fatalf("fresh drag: blocks=%v changes=%d rejects=%d", got, changes, rejects)
			}
		})
	}
}

func TestInstanceReducedQueueTracksPointer(t *testing.T) {
	reduced := ui.NewSignal(true)
	var state composer.State
	state.EnqueueBlock("alpha", nil, nil)
	state.EnqueueBlock("beta", nil, nil)
	tt := newComposerTester(t, 760, 480, false, func() {
		theme.WithReducedMotion(reduced, func() {
			composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	bounds := func() ui.Rect {
		e, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
		if !ok {
			t.Fatal("missing dragged pill")
		}
		return e.Bounds
	}
	b := bounds()
	x, y := b.X+b.W/2, b.Y+b.H/2
	for _, end := range []string{"escape", "cancel", "release", "toggle"} {
		reduced.Set(end != "toggle")
		tt.Frame()
		tt.Press(ui.Point{X: x, Y: y}, 0)
		for _, dx := range []float32{12, 30, 18} {
			tt.MoveTo(ui.Point{X: x + dx, Y: y})
			if !reduced.Peek() {
				reduced.Set(true)
				tt.Frame()
			}
			if got := bounds().X - b.X; math.Abs(float64(got-dx)) > 1 {
				t.Fatalf("%s: pointer moved %.1f DIP, pill moved %.1f", end, dx, got)
			}
		}
		switch end {
		case "escape":
			tt.Key(0, ui.KeyEscape)
			tt.Release(ui.Point{X: x + 18, Y: y})
		case "cancel":
			tt.CancelPress()
		default:
			tt.Release(ui.Point{X: x + 18, Y: y})
		}
		if bounds().X != b.X {
			t.Fatalf("%s retained translation", end)
		}
	}
}

func TestOrchestrationSummaryThreeDigitFitsWithoutEllipsis(t *testing.T) {
	for _, tc := range []struct {
		locale string
		want   string
	}{
		{"en", "100t · 101m"},
		{"zh-Hans", "100t · 101m"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			state := composer.NewState()
			b1 := state.EnqueueBlock("first turn", nil, nil)
			var measured float32
			tt := newTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				measured = ui.ShapeRichText([]ui.Span{{Text: tc.want}}, s.Of(s.FontSize(theme.TokensOf().Peek().Typography.Micro),
					s.FontWeight(500),
					s.FontFeatures("tnum")), 0).Width
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled:   true,
						Placement: composer.OrchestrationInsideCardTop,
					},
				})
			}, 760, 320, testkit.WithReduceMotion(true))
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			firstBefore, ok := tt.AccessByRole(ui.RoleGroup, "#1 first turn")
			if !ok {
				t.Fatal("missing initial pill #1")
			}

			// Grow queue to 100 turns / 101 messages (first turn merged with 2 messages, plus 99 single turns).
			bExtra := state.EnqueueBlock("merged second", nil, nil)
			if !state.MergeBlocks(bExtra.ID, b1.ID) {
				t.Fatal("failed to merge extra message into first block")
			}
			for i := 2; i <= 100; i++ {
				state.EnqueueBlock("turn item", nil, nil)
			}
			tt.Frame()
			tt.Frame()

			firstAfter, ok := tt.AccessByRole(ui.RoleGroup, "#1 first turn")
			if !ok {
				t.Fatal("missing pill #1 after growing to 100 turns")
			}
			if firstAfter.Bounds.X != firstBefore.Bounds.X {
				t.Fatalf("%s: scroll track start shifted from X=%g to X=%g when counts grew to 3 digits", tc.locale, firstBefore.Bounds.X, firstAfter.Bounds.X)
			}

			summaryRect, ok := tt.Find(tc.want)
			if !ok {
				t.Fatalf("%s: missing summary text %q", tc.locale, tc.want)
			}
			if summaryRect.W+0.5 < measured {
				t.Fatalf("%s: summary %q clipped/ellipsized: rendered W=%.1f < natural measured W=%.1f", tc.locale, tc.want, summaryRect.W, measured)
			}
		})
	}
}
