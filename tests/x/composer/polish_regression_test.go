package composer_test

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestOrchestrationNarrowPauseKeepsFirstPillAndPopoverPerItemRemove(t *testing.T) {
	t.Run("narrow_first_pill_remove_reachable_unpaused_and_paused", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		state.EnqueueBlock("first narrow turn", nil, nil)
		state.EnqueueBlock("second narrow turn", nil, nil)

		paused := ui.NewSignal(false)
		changes := 0
		tt := testkit.NewDeferred(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				composer.Composer(state, composer.Options{
					Status: statusVal(composer.StatusStreaming),
					TopTray: func() {
						ui.Text("Working").Style(s.FontSize(theme.TokensOf().Peek().Typography.Caption))
					},
					Orchestration: composer.OrchestrationOptions{
						Enabled:        true,
						Placement:      composer.OrchestrationAboveTopTray,
						Paused:         paused.Get,
						OnPausedChange: paused.Set,
						OnSteer:        func(composer.TurnBlock) {},
						OnChange:       func() { changes++ },
					},
				})
			})
		}, 390, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		// Compact counter notation remains intact.
		if !tt.HasText("2T·2 msgs") {
			t.Fatalf("expected compact queue counter '2T·2 msgs', got texts %q", tt.Texts())
		}

		for _, stateName := range []string{"unpaused", "paused"} {
			paused.Set(stateName == "paused")
			tt.Frame()
			first, ok := tt.AccessByRole(ui.RoleGroup, "#1 first narrow turn")
			if !ok || first.Offscreen {
				t.Fatalf("%s: first narrow pill missing or offscreen: %+v", stateName, first)
			}
			if first.Bounds.X+first.Bounds.W > 390 {
				t.Fatalf("%s: first narrow pill overflows 390px viewport: %+v", stateName, first.Bounds)
			}
			tt.MoveTo(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
			tt.Frame()
			rm, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
			if !ok || rm.Offscreen || rm.Bounds.X+rm.Bounds.W > 390 {
				t.Fatalf("%s: narrow first pill Remove action clipped or offscreen: %+v", stateName, rm)
			}
			tt.MoveTo(ui.Point{X: 4, Y: 4})
			tt.Frame()
		}

		// Clicking Remove on the narrow paused pill removes only the first turn.
		first, _ := tt.AccessByRole(ui.RoleGroup, "#1 first narrow turn")
		tt.MoveTo(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
		tt.Frame()
		rm, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
		if !ok {
			t.Fatal("missing Remove block on hovered narrow pill")
		}
		tt.ClickAt(ui.Point{X: rm.Bounds.X + rm.Bounds.W/2, Y: rm.Bounds.Y + rm.Bounds.H/2})
		if changes != 1 || state.OrchestrationTurnCount() != 1 {
			t.Fatalf("narrow pill delete did not remove first turn: changes=%d turns=%d", changes, state.OrchestrationTurnCount())
		}
	})

	t.Run("overview_popover_per_item_delete_protects_system_blocks", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)

		cb := state.EnqueueBlockWithPolicy(
			"callback report ready",
			nil, nil,
			composer.TurnSourceAgentCallback,
			composer.QueuePriorityAgentFirst,
			true,
		)
		u1 := state.EnqueueBlock("first user turn", nil, nil)
		u2 := state.EnqueueBlock("second user turn", nil, nil)
		state.EnqueueBarrier("/compact")
		batch := state.EnqueueBatch("Audit batch", composer.BatchProgress{
			Completed: 4,
			Total:     6,
			Status:    composer.BatchSilent,
		})

		changes := 0
		tt := testkit.NewDeferred(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{
					Status: statusVal(composer.StatusStreaming),
					Orchestration: composer.OrchestrationOptions{
						Enabled:        true,
						Placement:      composer.OrchestrationAboveTopTray,
						OnPausedChange: func(bool) {},
						OnChange:       func() { changes++ },
					},
				})
			})
		}, 390, 520, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		// Check out u1 to verify its overview delete button stays disabled while checked out.
		if !state.CheckoutBlock(u1.ID) {
			t.Fatal("CheckoutBlock(u1) failed")
		}
		tt.Frame()

		click(t, tt, "Manage queue and batch merge")

		// System callback and work batch must not expose per-item remove actions.
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleButton && strings.HasPrefix(node.Name, "Remove ") {
				if strings.Contains(node.Name, "callback") || strings.Contains(node.Name, "Audit batch") {
					t.Fatalf("system-managed block exposed remove button in overview: %q", node.Name)
				}
			}
		}

		rmCheckedOut, ok := tt.AccessByRole(ui.RoleButton, "Remove #1 first user turn")
		if !ok || !rmCheckedOut.Disabled {
			t.Fatalf("checked-out turn remove button should be present and disabled: ok=%v node=%+v", ok, rmCheckedOut)
		}

		// Delete second user turn individually from the overview popover.
		click(t, tt, "Remove #2 second user turn")
		if changes != 1 {
			t.Fatalf("expected 1 OnChange after popover user turn delete, got %d", changes)
		}
		for _, blk := range state.OrchestrationBlocks() {
			if blk.ID == u2.ID {
				t.Fatal("second user turn was not deleted from overview popover")
			}
		}

		// Delete /compact barrier individually from the overview popover.
		click(t, tt, "Remove /compact · Hard barrier")
		if changes != 2 {
			t.Fatalf("expected 2 OnChange calls after barrier delete, got %d", changes)
		}

		// System callback, checked-out user turn, and batch card must all survive.
		blocks := state.OrchestrationBlocks()
		if len(blocks) != 3 || blocks[0].ID != cb.ID || blocks[1].ID != u1.ID || blocks[2].ID != batch.ID {
			t.Fatalf("unexpected remaining blocks after selective popover deletions: %+v", blocks)
		}
	})
}

func TestExpandToggleHasPlaceholderClearanceLTRAndRTL(t *testing.T) {
	const longPlaceholder = "Plan mode — describe the architecture changes, edge cases, and acceptance criteria to check next…"
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			tok := appearance.Tokens()
			state := composer.NewState()
			t.Cleanup(state.Close)
			var editorBounds ui.Rect

			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(appearance)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12)).Direction(dir).Children(func() {
					composer.Composer(state, composer.Options{
						Placeholder: prop.Str(longPlaceholder),
						OnEditor: func(ed *ui.TextAreaElement) {
							ui.Watch(ed.Size().Get, func(_, _ ui.Size) { editorBounds = ed.Bounds() })
						},
						OnSubmit: func(composer.SubmitEvent) {},
					})
				})
			}, 390, 360, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			badge, ok := tt.AccessByRole(ui.RoleButton, "Expand composer")
			if !ok {
				t.Fatal("missing Expand composer toggle")
			}
			send, ok := tt.AccessByRole(ui.RoleButton, "Send")
			if !ok {
				t.Fatal("missing Send button")
			}
			if dir == ui.LeftToRight {
				if math.Abs(float64((editorBounds.X+editorBounds.W)-(send.Bounds.X+send.Bounds.W))) > 1 {
					t.Fatalf("LTR editor right edge %.1f != Send right edge %.1f", editorBounds.X+editorBounds.W, send.Bounds.X+send.Bounds.W)
				}
			} else {
				if math.Abs(float64(editorBounds.X-send.Bounds.X)) > 1 {
					t.Fatalf("RTL editor left edge %.1f != Send left edge %.1f", editorBounds.X, send.Bounds.X)
				}
			}

			// Move pointer away so the expand badge itself paints 0 pixels; any non-surface
			// pixel inside badge.Bounds would mean placeholder text collided with the badge slot.
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			if px := countNonSurfacePixels(t, tt, badge.Bounds, tok.Surface.Raised); px != 0 {
				t.Fatalf("%s: placeholder text bled into expand toggle corner (%d non-surface pixels in %+v)", dir, px, badge.Bounds)
			}

			// Hovering reveals the badge cleanly without shifting editor bounds.
			before := editorBounds
			tt.MoveTo(ui.Point{X: editorBounds.X + editorBounds.W/2, Y: editorBounds.Y + 12})
			tt.Frame()
			if editorBounds != before {
				t.Fatalf("%s: hovering expand toggle shifted editor bounds %+v -> %+v", dir, before, editorBounds)
			}
			if px := countNonSurfacePixels(t, tt, badge.Bounds, tok.Surface.Raised); px == 0 {
				t.Fatalf("%s: hovering editor did not reveal expand badge", dir)
			}

			// With a nonempty second draft slot, hovering slides the draft-slot indicator
			// inward beside the expand toggle; both must sit clear of placeholder text.
			state.SelectDraftSlot(1)
			state.ReplaceDraft("stashed draft in slot two")
			state.SelectDraftSlot(0)
			tt.MoveTo(ui.Point{X: editorBounds.X + editorBounds.W/2, Y: editorBounds.Y + 12})
			tt.Frame()
			ind, ok := tt.AccessByRole(ui.RoleStatus, "Draft box 1/2")
			if !ok {
				t.Fatalf("%s: missing Draft box 1/2 indicator", dir)
			}
			if ind.Bounds.X < badge.Bounds.X+badge.Bounds.W && badge.Bounds.X < ind.Bounds.X+ind.Bounds.W {
				t.Fatalf("%s: draft indicator %+v overlapped expand badge %+v", dir, ind.Bounds, badge.Bounds)
			}
			// Move pointer away while keeping slot 2 nonempty: the expand badge hides and the
			// indicator returns to the corner, leaving shiftedRect bare so any non-surface
			// pixel inside shiftedRect proves placeholder text collided with the shifted slot.
			shiftedRect := ind.Bounds
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			if px := countNonSurfacePixels(t, tt, shiftedRect, tok.Surface.Raised); px != 0 {
				t.Fatalf("%s: placeholder text bled into shifted draft-indicator slot (%d non-surface pixels in %+v, badge=%+v)",
					dir, px, shiftedRect, badge.Bounds)
			}
		})
	}
}

func TestAttachmentDockNarrowOverflowCueAndScroll(t *testing.T) {
	t.Run("numbered_overflow_count_tracks_scroll_and_clears_when_wide", func(t *testing.T) {
		f, tt := setupAttachments(t, 390, 420, func(f *attachmentFixture) {
			f.state.ReplaceDraft("check attachments")
		})
		f.files.AddPNGBytes("shot-alpha.png", makeTestPNG(t, 20, 20, color.RGBA{R: 210, G: 70, B: 60, A: 255}))
		f.files.AddPNGBytes("shot-beta.png", makeTestPNG(t, 20, 20, color.RGBA{G: 180, B: 90, A: 255}))
		f.files.AddCandidates([]dropzone.Candidate{{Name: "trace-report.log", Size: 2048}})
		f.state.AddPastedSnippet("stack line 1\nstack line 2\nstack line 3")
		// The overflow control consumes the measured chip and viewport widths.
		tt.SettleFrames(4)

		if tt.FrameRequested() || tt.Animating() {
			t.Fatal("narrow attachment dock with overflow cue did not settle")
		}

		send, ok := tt.AccessByRole(ui.RoleButton, "Send")
		if !ok {
			t.Fatal("missing Send button")
		}
		findOverflowCue := func() (ui.AccessInfo, bool) {
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleButton && strings.HasPrefix(node.Name, "Show ") && strings.HasSuffix(node.Name, "more attachments") {
					return node, true
				}
			}
			return ui.AccessInfo{}, false
		}
		cue, foundCue := findOverflowCue()
		if !foundCue || cue.Offscreen {
			t.Fatalf("expected visible +N overflow cue button at 390px, got found=%v node=%+v texts=%q", foundCue, cue, tt.Texts())
		}
		if cue.Bounds.X+cue.Bounds.W > send.Bounds.X {
			t.Fatalf("dock overflow cue %+v overlapped Send button %+v", cue.Bounds, send.Bounds)
		}
		// At 390px with 4 chips, verify the exact hidden count before and after scrolling.
		if cue.Name != "Show 2 more attachments" || !tt.HasText("+2") {
			t.Fatalf("expected exact '+2' ('Show 2 more attachments') cue before scroll, got name=%q texts=%q", cue.Name, tt.Texts())
		}

		// Clicking the +N cue scrolls the dock forward to reveal clipped trailing chips without moving Send.
		firstChipBefore, _ := tt.Find("Remove shot-alpha.png")
		tt.ClickAt(ui.Point{X: cue.Bounds.X + cue.Bounds.W/2, Y: cue.Bounds.Y + cue.Bounds.H/2})
		tt.Frame()
		firstChipAfter, _ := tt.Find("Remove shot-alpha.png")
		if firstChipAfter.X >= firstChipBefore.X {
			t.Fatalf("clicking +N overflow cue did not advance dock scroll: before=%+v after=%+v", firstChipBefore, firstChipAfter)
		}
		// The second image must appear in full before advancing to the file.
		body := tt.MustAccessByRole(ui.RoleButton, "Inspect image shot-beta.png")
		remove := tt.MustAccessByRole(ui.RoleButton, "Remove shot-beta.png")
		if body.Bounds.W != body.UnclippedBounds.W || remove.Bounds.W != remove.UnclippedBounds.W {
			t.Fatalf("second image clipped after paging: %v %v", body.Bounds, remove.Bounds)
		}
		if page, ok := findOverflowCue(); !ok || page.Name != "Show 2 more attachments" {
			t.Fatalf("expected two hidden centers on the second page: %+v", page)
		}
		// A partial manual scroll brings the last center into view.
		tt.Scroll(remove.Bounds.Center(), 56, 0)
		tt.Frame()
		afterCue, ok := findOverflowCue()
		if !ok || afterCue.Name != "Show 1 more attachments" || !tt.HasText("+1") {
			t.Fatalf("expected exact '+1' ('Show 1 more attachments') cue after scrolling to trailing chips, got ok=%v name=%q texts=%q", ok, afterCue.Name, tt.Texts())
		}
		sendAfter, _ := tt.AccessByRole(ui.RoleButton, "Send")
		if sendAfter.Bounds != send.Bounds {
			t.Fatalf("clicking +N overflow cue shifted Send button: %+v -> %+v", send.Bounds, sendAfter.Bounds)
		}

		// Widening back to 860px removes the overflow cue cleanly.
		tt.Resize(860, 420)
		tt.SettleFrames(2)
		if node, ok := findOverflowCue(); ok {
			t.Fatalf("wide dock should not keep overflow cue: %+v", node)
		}
	})

	t.Run("clipped_edge_with_both_centers_visible_uses_unnumbered_scroll_affordance", func(t *testing.T) {
		f, tt := setupAttachments(t, 348, 420, func(f *attachmentFixture) {
			f.state.ReplaceDraft("two wide chips")
		})
		f.files.AddCandidates([]dropzone.Candidate{
			{Name: "very-long-attachment-alpha-report.json", Size: 1024},
			{Name: "very-long-attachment-beta-report.json", Size: 1024},
		})
		tt.SettleFrames(4)

		// Both 144-DIP chips exceed the ~260-DIP track by >20 DIP while both chip
		// centers remain inside the ~229-DIP viewport; the cue must stay unnumbered ("Scroll attachments").
		scrollCue, ok := tt.AccessByRole(ui.RoleButton, "Scroll attachments")
		if !ok || scrollCue.Offscreen {
			t.Fatalf("expected unnumbered 'Scroll attachments' cue when both chip centers are visible, got ok=%v node=%+v texts=%q", ok, scrollCue, tt.Texts())
		}
		if tt.HasText("+1") {
			t.Fatalf("must not fabricate +1 when zero chip centers are hidden; texts=%q", tt.Texts())
		}
		firstBefore, _ := tt.Find("Remove very-long-attachment-alpha-report.json")
		tt.ClickAt(ui.Point{X: scrollCue.Bounds.X + scrollCue.Bounds.W/2, Y: scrollCue.Bounds.Y + scrollCue.Bounds.H/2})
		tt.Frame()
		firstAfter, _ := tt.Find("Remove very-long-attachment-alpha-report.json")
		if firstAfter.X >= firstBefore.X {
			t.Fatalf("clicking unnumbered scroll cue did not advance dock scroll: before=%+v after=%+v", firstBefore, firstAfter)
		}
	})
}

func TestAdjacentInlineAnchorsInsertSeparatingSpaceAndPreserveProse(t *testing.T) {
	t.Run("direct_adjacent_leading_and_trailing", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)

		// First anchor inserted after prose gets no extra space.
		st.ReplaceDraft("Check:")
		st.InsertAttachmentAnchor("p1", "paste", "log", "[Paste 1]", "Paste 1", -1, -1)
		if st.Text != "Check:[Paste 1]" {
			t.Fatalf("unexpected space after plain prose: %q", st.Text)
		}

		// Second anchor inserted immediately after tracked [Paste 1] gets a clean separating space.
		st.InsertAttachmentAnchor("i2", "image", "shot.png", "[Image 2]", "Image 2", -1, -1)
		if st.Text != "Check:[Paste 1] [Image 2]" {
			t.Fatalf("adjacent trailing anchor missing separating space: %q", st.Text)
		}

		// Inserting a third anchor immediately before tracked [Paste 1] adds a trailing space without doubling.
		pastePos := strings.Index(st.Text, "[Paste 1]")
		st.InsertAttachmentAnchor("f3", "file", "spec.md", "[File 3]", "File 3", pastePos, pastePos)
		if st.Text != "Check:[File 3] [Paste 1] [Image 2]" {
			t.Fatalf("adjacent leading anchor spacing wrong: %q", st.Text)
		}

		refs := st.References()
		if len(refs) != 3 || refs[0].Token != "[File 3]" || refs[1].Token != "[Paste 1]" || refs[2].Token != "[Image 2]" {
			t.Fatalf("tracked references out of sync after spaced anchor inserts: %+v", refs)
		}
		runes := []rune(st.Text)
		for _, ref := range refs {
			if got := string(runes[ref.RuneStart:ref.RuneEnd]); got != ref.Token {
				t.Fatalf("ref rune slice mismatch for %q: got %q", ref.Token, got)
			}
		}
	})

	t.Run("ordinary_bracketed_prose_gets_no_unsolicited_space", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)

		st.ReplaceDraft("[docs](url)")
		afterBracket := len("[docs]")
		st.InsertAttachmentAnchor("img1", "image", "shot.png", "[Image 1]", "Image 1", afterBracket, afterBracket)
		if st.Text != "[docs][Image 1](url)" {
			t.Fatalf("literal ']' in Markdown link caused unsolicited space: %q", st.Text)
		}

		st.ReplaceDraft("[docs](url)")
		st.InsertAttachmentAnchor("img2", "image", "shot.png", "[Image 2]", "Image 2", 0, 0)
		if st.Text != "[Image 2][docs](url)" {
			t.Fatalf("literal '[' in Markdown link caused unsolicited space: %q", st.Text)
		}

		// Direct host Text mutation replacing an old anchor must reconcile stale spans
		// before deciding adjacent spacing.
		st.ReplaceDraft("")
		st.InsertAttachmentAnchor("a", "image", "a.png", "[A]", "A", 0, 0)
		st.Text = "cat"
		st.InsertAttachmentAnchor("b", "image", "b.png", "[B]", "B", 3, 3)
		if st.Text != "cat[B]" {
			t.Fatalf("stale ref after direct host text replacement caused unsolicited space: %q", st.Text)
		}

		// Direct host Text mutation shifting a surviving anchor must still insert a
		// separating space when appending right after the shifted token.
		st.ReplaceDraft("")
		st.InsertAttachmentAnchor("a2", "image", "a2.png", "[A]", "A", 0, 0)
		st.Text = "hi [A]"
		st.InsertAttachmentAnchor("b2", "image", "b2.png", "[B]", "B", 6, 6)
		if st.Text != "hi [A] [B]" {
			t.Fatalf("shifted surviving anchor missed separator space: %q", st.Text)
		}
	})

	t.Run("queued_same_frame_anchors_order_and_spacing", func(t *testing.T) {
		st := composer.NewState()
		files := dropzone.NewState()
		t.Cleanup(func() {
			st.Close()
			files.Close()
		})
		st.ReplaceDraft("Review ")

		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				Attachments: composer.AttachmentOptions{
					Enabled:       prop.True,
					Files:         files,
					InlineAnchors: prop.True,
				},
			})
		}, 640, 320, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		sn := st.AddPastedSnippet("line1\nline2\nline3")
		st.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
		img, ok := files.AddPNGBytes("shot.png", makeTestPNG(t, 16, 16, color.RGBA{B: 200, A: 255}))
		if !ok {
			t.Fatal("AddPNGBytes failed")
		}
		st.QueueAttachmentAnchor(img.ID, "image", img.Name)
		tt.Frame()

		if st.Text != "Review [Paste 1] [Image 1]" {
			t.Fatalf("same-frame queued anchors order/spacing = %q, want %q", st.Text, "Review [Paste 1] [Image 1]")
		}
		if strings.Contains(st.Text, "  ") {
			t.Fatalf("unexpected double space in %q", st.Text)
		}
		// Keep a short delay check to confirm no pending animation frames.
		tt.Advance(50 * time.Millisecond)
		if tt.FrameRequested() || tt.Animating() {
			t.Fatal("anchor sync left unexpected pending frame")
		}
	})
}
