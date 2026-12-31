package composer_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

type orchFixture struct {
	builds      int
	update      func()
	state       *composer.State
	placement   composer.OrchestrationPlacement
	dark        bool
	submits     []composer.SubmitEvent
	steers      []composer.TurnBlock
	steerReason func(composer.TurnBlock) string
	changes     int
	rejects     []string
}

func setupOrchestration(t testing.TB, width, height int, configure func(*orchFixture)) (*orchFixture, *testkit.Harness) {
	f := &orchFixture{
		state:     composer.NewState(),
		placement: composer.OrchestrationAboveTopTray,
	}
	if configure != nil {
		configure(f)
	}
	tt := testkit.NewDeferred(t, func() {
		f.builds++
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
					Enabled:             true,
					Placement:           k.placement,
					SteerDisabledReason: f.steerReason,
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
	if !tt.HasText("2 msg") {
		t.Fatal("expected merged 2 msg badge to render")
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

func TestQueueHintFollowsDraftAndKeepsSendTarget(t *testing.T) {
	for _, width := range []int{360, 760} {
		f, h := setupOrchestration(t, width, 480, nil)
		stop, ok := h.Find("Stop")
		hasHint := func() bool { return slices.Contains(h.Texts(), "Queue") }
		if !ok || hasHint() {
			t.Fatalf("unexpected empty composer at %d: %v", width, h.Texts())
		}
		if err := h.Click("Message composer"); err != nil {
			t.Fatal(err)
		}
		f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "guide", Kind: "file", Name: "guide.md"})
		h.Frame()
		if _, ok := h.Find("Queue message"); !ok || hasHint() != (width == 760) {
			t.Fatalf("attachment-only draft at %d: %v", width, h.Texts())
		}
		f.state.ClearDraft()
		h.Frame()
		h.Type("Review notes")
		send, ok := h.Find("Queue message")
		if !ok || send != stop || hasHint() != (width == 760) {
			t.Fatalf("draft at %d: stop=%v send=%v text=%v", width, stop, send, h.Texts())
		}
		for _, mode := range []composer.SendMode{composer.SendModeSteer, composer.SendModeInterrupt} {
			f.state.SetSendMode(mode)
			h.Frame()
			if hasHint() {
				t.Fatalf("stale queue hint for mode %v", mode)
			}
		}
		f.state.SetSendMode(composer.SendModeQueue)
		h.Frame()
		if err := h.Click("Queue message"); err != nil || len(f.submits) != 1 || f.submits[0].Mode != composer.SendModeQueue {
			t.Fatalf("send after mode switch: %v, events=%v", err, f.submits)
		}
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

	f.state.SetSubmitShortcut(composer.SubmitModEnter)
	tt.Frame()
	tt.Type("next in queue")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Type("steer now")
	tt.Key(ui.Alt, ui.KeyEnter)
	if len(f.submits) != 4 || f.submits[2].Mode != composer.SendModeQueue || f.submits[3].Mode != composer.SendModeSteer {
		t.Fatalf("live switch did not move queue and steer together: %+v", f.submits)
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

	tt := testkit.NewDeferred(t, func() {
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
	want := "Ctrl+↵ · Save"
	if ui.Cmd == ui.Super {
		want = "⌘+↵ · Save"
	}
	if !tt.HasText(want) {
		t.Fatalf("missing checkout shortcut %q", want)
	}
	state.SetSubmitShortcut(composer.SubmitEnter)
	tt.Frame()
	if !tt.HasText("Enter · Save") || tt.HasText(want) || !state.HasActiveCheckout() {
		t.Fatal("checkout did not switch to plain Enter in place")
	}
	state.SetSubmitShortcut(composer.SubmitModEnter)
	tt.Frame()
	if !tt.HasText(want) || tt.HasText("Enter · Save") {
		t.Fatal("checkout did not restore the modified shortcut")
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
	tt := testkit.NewDeferred(t, func() {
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

func TestOrchestrationLocalePreservesFocus(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, nil)
		f.state.EnqueueBarrier("/compact")
	})
	if err := tt.Focus("#1 alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	before := f.builds
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if f.builds != before {
		t.Errorf("switching locale with preview rebuilt view %d -> %d", before, f.builds)
	}
	if !tt.Focused("#1 alpha") || !tt.HasText("独立待发") || !tt.HasText("编排") {
		t.Fatalf("queue focus or preview lost after locale switch: %v", tt.Texts())
	}
	if !f.state.CheckoutBlock(f.state.OrchestrationBlocks()[0].ID) {
		t.Fatal("checkout failed")
	}
	tt.Frame()
	if err := tt.Focus("Esc 取消"); err != nil {
		t.Fatal(err)
	}
	before = f.builds
	tt.SetLocale("en")
	tt.Frame()
	if f.builds != before {
		t.Errorf("switching locale during checkout rebuilt view %d -> %d", before, f.builds)
	}
	if !tt.Focused("Esc · Cancel") || !tt.HasText("Enter · Save") {
		t.Fatalf("checkout actions after locale switch: %v", tt.Texts())
	}
}

func TestOrchestrationLocalePreservesOverview(t *testing.T) {
	_, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, nil)
		for range 12 {
			f.state.EnqueueBlock("next", nil, nil)
		}
	})
	click(t, tt, "Manage queue and batch merge")
	row, ok := tt.AccessByRole(ui.RoleCheckBox, "#1 alpha")
	if !ok {
		t.Fatal("missing overview checkbox")
	}
	tt.ClickAt(row.Bounds.Center())
	if !tt.HasText("1 selected") {
		t.Fatal("overview did not select the first row")
	}
	tt.Scroll(row.Bounds.Center(), 0, 160)
	tt.Advance(200 * time.Millisecond)
	before, ok := tt.AccessByRole(ui.RoleCheckBox, "#6 next")
	if !ok || before.Offscreen {
		t.Fatal("missing scrolled row")
	}
	if first, ok := tt.AccessByRole(ui.RoleCheckBox, "#1 alpha"); !ok || !first.Checked || !first.Offscreen {
		t.Fatalf("expected the checked row above the viewport, got %+v", first)
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if first, ok := tt.AccessByRole(ui.RoleCheckBox, "#1 alpha"); !ok || !first.Checked || !first.Offscreen {
		t.Fatalf("locale switch lost selection or reset scroll: %+v", first)
	}
	if !tt.HasText("已选 1") || !tt.HasText("1 条") || !tt.HasText("合并所选") {
		t.Fatalf("localized overview lost selection: %v", tt.Texts())
	}
	// Localized lines have different heights. Compare the same row after a round trip.
	tt.SetLocale("en")
	tt.Frame()
	after, ok := tt.AccessByRole(ui.RoleCheckBox, "#6 next")
	if !ok || after.Bounds != before.Bounds || !tt.HasText("1 selected") {
		t.Fatalf("overview row moved from %v to %v or lost selection: %v", before.Bounds, after.Bounds, tt.Texts())
	}
}

func TestOrchestrationLocaleWithDraftAttachments(t *testing.T) {
	for _, count := range []int{1, 8} {
		f, tt := setupOrchestration(t, 640, 480, func(f *orchFixture) {
			f.state.EnqueueBlock("alpha", nil, nil)
			for range count {
				f.state.AddDraftAttachment(composer.QueuedAttachment{Kind: "file", Name: "document.md"})
			}
		})
		tt.Frame()
		before := f.builds
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "勾选本次发送携带的附件与引用"); !ok {
			t.Errorf("missing translated attachment selector with %d attachments", count)
		}
		if f.builds != before {
			t.Errorf("switching locale with %d attachments rebuilt view %d -> %d", count, before, f.builds)
		}
	}
}

func TestOrchestrationLocaleKeepsScrolledAttachmentScope(t *testing.T) {
	_, tt := setupOrchestration(t, 640, 480, func(f *orchFixture) {
		for _, name := range []string{"first.md", "second.md", "third.md", "fourth.md", "fifth.md", "sixth.md", "seventh.md", "last.md"} {
			f.state.AddDraftAttachment(composer.QueuedAttachment{Kind: "file", Name: name})
		}
	})
	tt.Frame()
	first, ok := tt.Find("first.md")
	if !ok {
		t.Fatal("missing first attachment")
	}
	// Stay away from the scroll limit since translated toolbar actions change the viewport width.
	tt.Scroll(first.Center(), 200, 0)
	tt.Advance(200 * time.Millisecond)
	if n, ok := tt.AccessByRole(ui.RoleButton, "Remove first.md"); !ok || !n.Offscreen {
		t.Fatal("first attachment did not scroll out of view")
	}
	middle, ok := tt.AccessByRole(ui.RoleButton, "Remove fourth.md")
	if !ok || middle.Offscreen {
		t.Fatal("missing middle attachment")
	}
	click(t, tt, "Select attachments and references for next send")
	if err := tt.Focus("Toggle all"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Toggle all") {
		t.Fatal("scope did not take focus")
	}
	before := dockBuilds(tt)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("本次发送携带范围") || !tt.Focused("全选 / 反选") {
		t.Errorf("attachment scope lost its title or focus after locale switch: %v", tt.Texts())
	}
	if after := dockBuilds(tt); before == 0 || after != before {
		t.Errorf("attachment dock builds on locale switch: %d -> %d", before, after)
	}
	tt.Key(0, ui.KeyEscape)
	after, ok := tt.AccessByRole(ui.RoleButton, "移除 fourth.md")
	if !ok || middle.Bounds != after.Bounds {
		t.Errorf("scrolled attachment moved from %v to %v", middle.Bounds, after.Bounds)
	}
}
