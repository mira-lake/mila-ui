package composer_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/x/composer"
)

func tinyTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			img.SetNRGBA(x, y, color.NRGBA{R: 40, G: 120, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestDraftBoxFullIsolationIndicatorAndPreviewLifecycle(t *testing.T) {
	state := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(func() {
		state.Close()
		files.Close()
	})

	opts := composer.DraftBoxOptions{Slots: 2}
	var slotChanges []int
	opts.OnSlotChange = func(idx int) { slotChanges = append(slotChanges, idx) }

	tt := testkit.NewDeferred(t, func() {
		composer.Composer(state, composer.Options{
			Label:    prop.Str("Prompt"),
			DraftBox: opts,
			Attachments: composer.AttachmentOptions{
				Enabled: prop.True,
				Files:   files,
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				state.ClearDraft()
				files.Clear()
			},
		})
	}, 680, 480)
	tt.SetLocale("en")

	// Reveal-on-demand: hidden on slot 1 when all other slots are empty.
	if _, ok := tt.AccessNamed("Draft box 1/2"); ok {
		t.Fatal("draft indicator should stay hidden when on slot 1 with all other slots empty")
	}
	if _, ok := tt.AccessNamed("Draft box"); ok {
		t.Fatal("floating preview should be closed initially")
	}

	// Populate slot 0 with text, pasted snippet, draft attachment, and PNG file.
	click(t, tt, "Prompt")
	tt.Type("slot one prompt")
	state.AddPastedSnippet("line1\nline2\nline3")
	state.AddDraftAttachment(composer.QueuedAttachment{ID: "da-1", Kind: "file", Name: "notes.md"})
	if _, ok := files.AddPNGBytes("shot-1.png", tinyTestPNG(t)); !ok {
		t.Fatal("failed to add png to slot 0")
	}
	tt.Frame()

	// Switch to slot 1 via Alt+Down -> indicator appears, preview toast appears, slot 1 is completely isolated.
	tt.Key(ui.Alt, ui.KeyDown)
	if state.DraftSlotIndex() != 1 || state.Text != "" || len(state.PastedSnippets()) != 0 ||
		len(state.DraftAttachments()) != 0 || files.Len() != 0 {
		t.Fatalf("slot 1 not isolated: idx=%d text=%q pastes=%d draftAtts=%d files=%d",
			state.DraftSlotIndex(), state.Text, len(state.PastedSnippets()), len(state.DraftAttachments()), files.Len())
	}
	if len(slotChanges) != 1 || slotChanges[0] != 1 {
		t.Fatalf("OnSlotChange = %+v, want [1]", slotChanges)
	}
	if _, ok := tt.AccessNamed("Draft box 2/2"); !ok {
		t.Fatal("expected draft indicator 'Draft box 2/2' after switching to slot 2")
	}
	if _, ok := tt.AccessNamed("Draft box"); !ok {
		t.Fatal("expected floating preview bar immediately after switching slot")
	}

	// Resuming typing dismisses the floating preview immediately on the same frame.
	tt.Type("slot two text")
	if _, ok := tt.AccessNamed("Draft box"); ok {
		t.Fatal("typing should immediately dismiss the floating draft preview on the same frame")
	}

	// Switch back to slot 0 via Alt+Up -> every piece of slot 0 is restored verbatim.
	tt.Key(ui.Alt, ui.KeyUp)
	if state.DraftSlotIndex() != 0 || state.Text != "slot one prompt" ||
		len(state.PastedSnippets()) != 1 || len(state.DraftAttachments()) != 1 || files.Len() != 1 {
		t.Fatalf("slot 0 not restored cleanly: idx=%d text=%q pastes=%d draftAtts=%d files=%d",
			state.DraftSlotIndex(), state.Text, len(state.PastedSnippets()), len(state.DraftAttachments()), files.Len())
	}
	// Indicator stays visible on slot 0 because slot 1 holds unsent text.
	if _, ok := tt.AccessNamed("Draft box 1/2"); !ok {
		t.Fatal("indicator should stay visible on slot 1 when slot 2 holds unsent content")
	}
	// Preview auto-dismisses after the 1.2s hold + fade out.
	tt.Advance(1600 * time.Millisecond)
	if _, ok := tt.AccessNamed("Draft box"); ok {
		t.Fatal("floating draft preview did not auto-dismiss after timeout")
	}
}

func TestDraftBoxCustomShortcutsDisableAndRingFallback(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)

	opts := composer.DraftBoxOptions{
		Slots:        6,
		PrevShortcut: shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyUp),
		NextShortcut: shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyDown),
		HidePreview:  true,
	}

	rev := ui.NewSignal(0)
	tt := testkit.NewDeferred(t, func() {
		ui.DynamicOn(rev.Get, func(_ int) {
			composer.Composer(state, composer.Options{
				Label:    prop.Str("Prompt"),
				DraftBox: opts,
			})
		})
	}, 680, 480)
	tt.SetLocale("en")

	click(t, tt, "Prompt")
	tt.Type("first")

	// Default Alt+Down is ignored when custom shortcut is configured.
	tt.Key(ui.Alt, ui.KeyDown)
	if state.DraftSlotIndex() != 0 {
		t.Fatalf("default Alt+Down fired despite custom shortcut override: idx=%d", state.DraftSlotIndex())
	}

	// Custom Ctrl+Shift+Down switches to slot 2 of 6 and suppresses preview (HidePreview: true).
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyDown)
	if state.DraftSlotIndex() != 1 {
		t.Fatalf("custom NextShortcut did not advance slot: idx=%d", state.DraftSlotIndex())
	}
	if _, ok := tt.AccessNamed("Draft box 2/6"); !ok {
		t.Fatal("expected ring fallback indicator 'Draft box 2/6' for >4 slots")
	}
	if _, ok := tt.AccessNamed("Draft box"); ok {
		t.Fatal("HidePreview: true still rendered floating draft preview")
	}

	// Disabling the draft box (Slots: 1) hides the indicator and ignores slot shortcuts.
	opts.Slots = 1
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if _, ok := tt.AccessNamed("Draft box 2/6"); ok {
		t.Fatal("disabled draft box still rendered indicator")
	}
	click(t, tt, "Prompt")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyDown)
	if state.DraftSlotIndex() != 1 {
		t.Fatalf("disabled draft box still switched slots: idx=%d", state.DraftSlotIndex())
	}
}

func TestDraftBoxReviewHardeningRegressions(t *testing.T) {
	t.Run("isolated_undo_across_slots", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{Label: prop.Str("Prompt")})
		}, 640, 360)
		tt.SetLocale("en")
		click(t, tt, "Prompt")
		tt.Type("private")
		tt.Type("!")
		tt.Key(ui.Alt, ui.KeyDown)
		if state.DraftSlotIndex() != 1 || state.Text != "" {
			t.Fatalf("expected empty slot 1, got idx=%d text=%q", state.DraftSlotIndex(), state.Text)
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		if state.Text != "" {
			t.Fatalf("Ctrl+Z in empty slot 1 leaked slot 0 text: %q", state.Text)
		}
	})

	t.Run("preserve_live_upload_and_thumbnail_across_slots", func(t *testing.T) {
		state := composer.NewState()
		files := dropzone.NewState()
		t.Cleanup(func() {
			state.Close()
			files.Close()
		})
		starts, cancels := 0, 0
		var activeAttempt dropzone.UploadAttempt
		thumb, err := ui.DecodeBitmap(tinyTestPNG(t))
		if err != nil {
			t.Fatalf("decode thumb: %v", err)
		}
		t.Cleanup(thumb.ReleasePixels)

		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{
				Label: prop.Str("Prompt"),
				Attachments: composer.AttachmentOptions{
					Enabled: prop.True,
					Files:   files,
					Dropzone: dropzone.Options{
						OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
							starts++
							activeAttempt = a
							return func() { cancels++ }
						},
					},
				},
			})
		}, 640, 360)
		tt.SetLocale("en")
		tt.Frame()

		added := files.AddCandidates([]dropzone.Candidate{{
			Name: "preview.png", Size: 128, MIMEType: "image/png", Thumbnail: thumb,
		}})
		if len(added) != 1 || starts != 1 || cancels != 0 {
			t.Fatalf("initial upload start failed: added=%d starts=%d cancels=%d", len(added), starts, cancels)
		}

		// Switch to slot 1 and back to slot 0 while upload is running: must NOT cancel or lose thumbnail.
		if !state.SelectDraftSlot(1) || files.Len() != 0 || cancels != 0 {
			t.Fatalf("slot 1 switch canceled upload or leaked files: len=%d cancels=%d", files.Len(), cancels)
		}
		if !activeAttempt.SetProgress(60) {
			t.Fatal("in-flight upload progress failed while stashed in slot 0")
		}
		if !state.SelectDraftSlot(0) {
			t.Fatal("failed to return to slot 0")
		}
		items := files.Items()
		if len(items) != 1 || items[0].Status != dropzone.StatusUploading || items[0].Thumbnail != thumb || cancels != 0 {
			t.Fatalf("restored slot 0 lost upload or thumbnail: items=%+v cancels=%d", items, cancels)
		}
		if !activeAttempt.Complete() {
			t.Fatal("UploadAttempt.Complete() failed after round-trip slot switch")
		}
		if items := files.Items(); len(items) != 1 || items[0].Status != dropzone.StatusUploaded {
			t.Fatalf("completed upload did not update item: %+v", items)
		}
	})

	t.Run("unmounted_state_cannot_mutate_rebound_dropzone_and_disabled_toggle_isolated", func(t *testing.T) {
		stateA := composer.NewState()
		stateB := composer.NewState()
		sharedDZ := dropzone.NewState()
		t.Cleanup(func() {
			stateA.Close()
			stateB.Close()
			sharedDZ.Close()
		})
		activeState := stateA
		attEnabled := true
		rev := ui.NewSignal(0)
		tt := testkit.NewDeferred(t, func() {
			ui.DynamicOn(rev.Get, func(_ int) {
				composer.Composer(activeState, composer.Options{
					Label: prop.Str("Prompt"),
					Attachments: composer.AttachmentOptions{
						Enabled: prop.Flag(attEnabled),
						Files:   sharedDZ,
					},
				})
			})
		}, 640, 360)
		tt.Frame()

		// Direction 1: temporary Attachments.Enabled=false while mounted still isolates slot A files from slot B.
		if _, ok := sharedDZ.AddPNGBytes("a.png", tinyTestPNG(t)); !ok {
			t.Fatal("add a.png failed")
		}
		attEnabled = false
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if !stateA.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) while attachments temporarily hidden failed")
		}
		attEnabled = true
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if sharedDZ.Len() != 0 {
			t.Fatalf("slot B inherited slot A files across Attachments.Enabled toggle: len=%d", sharedDZ.Len())
		}
		if !stateA.SelectDraftSlot(0) || sharedDZ.Len() != 1 {
			t.Fatalf("slot A did not restore its file: len=%d", sharedDZ.Len())
		}

		// Direction 2: swapping composer from stateA to stateB revokes stateA's write authority on sharedDZ.
		sharedDZ.Clear()
		activeState = stateB
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if _, ok := sharedDZ.AddPNGBytes("b.png", tinyTestPNG(t)); !ok {
			t.Fatal("add b.png failed")
		}
		stateA.SelectDraftSlot(1)
		if sharedDZ.Len() != 1 {
			t.Fatalf("unmounted stateA mutated stateB's shared dropzone: len=%d", sharedDZ.Len())
		}
	})

	t.Run("clear_all_pending_anchors_bounds_and_counts", func(t *testing.T) {
		state := composer.NewState()
		files := dropzone.NewState()
		t.Cleanup(func() {
			state.Close()
			files.Close()
		})
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{
				Label: prop.Str("Prompt"),
				Attachments: composer.AttachmentOptions{
					Enabled:       prop.True,
					Files:         files,
					InlineAnchors: prop.True,
				},
			})
		}, 640, 360)
		tt.SetLocale("en")
		tt.Frame()

		// Pending anchor in slot 0 must not leak into slot 1.
		sn := state.AddPastedSnippet("secret paste\nline2")
		state.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
		if !state.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) failed")
		}
		tt.Frame()
		if state.Text != "" || len(state.References()) != 0 {
			t.Fatalf("pending anchor leaked from slot 0 into slot 1: text=%q refs=%+v", state.Text, state.References())
		}

		// Unchecked draft attachment reports identical AttachmentCount active vs inactive.
		att := state.AddDraftAttachment(composer.QueuedAttachment{ID: "unchecked-1", Kind: "file", Name: "u.md"})
		state.ToggleDraftAttachmentIncluded(att.ID)
		activeSum := state.DraftSlotSummaries(2)[1]
		if !state.SelectDraftSlot(0) {
			t.Fatal("SelectDraftSlot(0) failed")
		}
		inactiveSum := state.DraftSlotSummaries(2)[1]
		if activeSum.AttachmentCount != inactiveSum.AttachmentCount || activeSum.AttachmentCount != 1 {
			t.Fatalf("AttachmentCount drifted active=%d vs inactive=%d", activeSum.AttachmentCount, inactiveSum.AttachmentCount)
		}

		// Bounds safety: huge index must not overflow or panic, and shrinking to 1 marks slot 0 active.
		if state.SelectDraftSlot(int(^uint(0) >> 1)) {
			t.Fatal("SelectDraftSlot(MaxInt) should be rejected")
		}
		if !state.SelectDraftSlot(5) {
			t.Fatal("SelectDraftSlot(5) failed")
		}
		if single := state.DraftSlotSummaries(1); len(single) != 1 || !single[0].Active {
			t.Fatalf("DraftSlotSummaries(1) must report Active:true for current draft: %+v", single)
		}

		// ClearAllDraftSlots clears unchecked attachments, bound files, and checkout stashed draft while keeping queued turns.
		state.ReplaceDraft("main draft")
		if _, ok := files.AddPNGBytes("c.png", tinyTestPNG(t)); !ok {
			t.Fatal("add c.png failed")
		}
		q := state.EnqueueBlock("queued turn", nil, nil)
		if !state.CheckoutBlock(q.ID) {
			t.Fatal("CheckoutBlock failed")
		}
		state.ClearAllDraftSlots()
		if !state.CancelCheckout() {
			t.Fatal("CancelCheckout failed")
		}
		if state.Text != "" || files.Len() != 0 || len(state.DraftAttachments()) != 0 || state.OrchestrationTurnCount() != 1 {
			t.Fatalf("ClearAllDraftSlots left stale data or dropped queue: text=%q files=%d atts=%d turns=%d",
				state.Text, files.Len(), len(state.DraftAttachments()), state.OrchestrationTurnCount())
		}
	})
}

func TestDraftPreviewFirstLineLimit(t *testing.T) {
	full := strings.Repeat("界", 48)
	for _, tc := range []struct{ text, want string }{
		{"\n\u2003\n one\u2003\t two\r\nthree", "one two"},
		{full + "  \nnext", full},
		{full + "界", strings.Repeat("界", 47) + "…"},
		{strings.Repeat("界", 47) + " x", strings.Repeat("界", 47) + "…"},
		{"\t\n\u2003", ""},
	} {
		state := composer.NewState()
		state.Text = tc.text
		got := state.DraftSlotSummaries(1)[0].Preview
		state.Close()
		if got != tc.want {
			t.Errorf("preview for %q = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestDraftSlotSwapBoundaryContracts(t *testing.T) {
	t.Run("same_display_text_different_ref_meta_and_external_isolation", func(t *testing.T) {
		s := composer.NewState()
		t.Cleanup(s.Close)

		metaA := map[string]string{"owner": "slot-a", "path": "/a/file.go"}
		metaB := map[string]string{"owner": "slot-b", "path": "/b/file.go"}
		s.ReplaceDraftWithReferences("@x ", []composer.Reference{{
			ID: "a", Trigger: composer.TriggerMention, Token: "@x", RuneStart: 0, RuneEnd: 2, Meta: metaA,
		}})
		if !s.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) failed")
		}
		s.ReplaceDraftWithReferences("@x ", []composer.Reference{{
			ID: "b", Trigger: composer.TriggerMention, Token: "@x", RuneStart: 0, RuneEnd: 2, Meta: metaB,
		}})

		// Mutate caller's input maps and returned snapshots: slots must remain isolated.
		metaA["owner"] = "mutated"
		metaB["owner"] = "mutated"
		gotB := s.References()
		if len(gotB) != 1 || gotB[0].ID != "b" || gotB[0].Meta["owner"] != "slot-b" {
			t.Fatalf("slot 1 refs = %+v", gotB)
		}
		gotB[0].Meta["owner"] = "corrupted-b"

		if !s.SelectDraftSlot(0) {
			t.Fatal("SelectDraftSlot(0) failed")
		}
		gotA := s.References()
		if len(gotA) != 1 || gotA[0].ID != "a" || gotA[0].Meta["owner"] != "slot-a" {
			t.Fatalf("slot 0 refs = %+v", gotA)
		}
		gotA[0].Meta["owner"] = "corrupted-a"

		if !s.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) round-trip failed")
		}
		gotB2 := s.References()
		if len(gotB2) != 1 || gotB2[0].ID != "b" || gotB2[0].Meta["owner"] != "slot-b" {
			t.Fatalf("slot 1 refs after round-trip = %+v", gotB2)
		}
	})

	t.Run("round_trip_A_B_A_isolates_native_undo_history", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{Label: prop.Str("Prompt")})
		}, 640, 360, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		click(t, tt, "Prompt")
		tt.Type("alpha")
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyEnd)
		tt.Type(" beta")
		if state.Text != "alpha beta" {
			t.Fatalf("unexpected text before switch: %q", state.Text)
		}
		// Positive control: undo actually reverts the last edit in slot 0 before switching.
		tt.Key(ui.Cmd, ui.KeyZ)
		if state.Text == "alpha beta" {
			t.Fatalf("positive control failed: Cmd+Z did not undo before slot switch (%q)", state.Text)
		}
		tt.Type(" beta")
		beforeSwitch := state.Text

		// Switch to slot 1, type in slot 1, verify slot 1 text, then switch back to slot 0.
		tt.Key(ui.Alt, ui.KeyDown)
		if state.DraftSlotIndex() != 1 || !tt.Focused("Prompt") {
			t.Fatalf("slot 1 switch lost focus or slot: idx=%d focused=%v", state.DraftSlotIndex(), tt.Focused("Prompt"))
		}
		tt.Type("slot two")
		if state.Text != "slot two" {
			t.Fatalf("slot 1 text = %q, want %q", state.Text, "slot two")
		}
		tt.Key(ui.Alt, ui.KeyUp)
		if state.DraftSlotIndex() != 0 || state.Text != beforeSwitch || !tt.Focused("Prompt") {
			t.Fatalf("return to slot 0: idx=%d text=%q want=%q focused=%v", state.DraftSlotIndex(), state.Text, beforeSwitch, tt.Focused("Prompt"))
		}
		// Returning to slot 0 mounts a fresh editorEpoch so previous instance undo is not reused.
		tt.Key(ui.Cmd, ui.KeyZ)
		if state.Text != beforeSwitch {
			t.Fatalf("A->B->A reused previous editor undo: got %q, want %q", state.Text, beforeSwitch)
		}
		// Positive control after return: fresh edit in slot 0 can be undone, confirming input & undo work.
		tt.Type(" gamma")
		if state.Text != beforeSwitch+" gamma" {
			t.Fatalf("post-return typing failed: %q", state.Text)
		}
		tt.Key(ui.Cmd, ui.KeyZ)
		if state.Text != beforeSwitch {
			t.Fatalf("post-return positive undo failed: got %q, want %q", state.Text, beforeSwitch)
		}
	})

	t.Run("checkout_cancel_preserves_slot_and_stash", func(t *testing.T) {
		state := composer.NewState()
		files := dropzone.NewState()
		t.Cleanup(func() {
			state.Close()
			files.Close()
		})
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{
				Label:       prop.Str("Prompt"),
				Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
			})
		}, 640, 360, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		state.ReplaceDraft("slot zero")
		if !state.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) failed")
		}
		state.ReplaceDraft("slot one draft")
		if _, ok := files.AddPNGBytes("one.png", tinyTestPNG(t)); !ok {
			t.Fatal("add one.png failed")
		}
		blk := state.EnqueueBlock("queued edit", nil, nil)
		if !state.CheckoutBlock(blk.ID) {
			t.Fatal("CheckoutBlock failed")
		}
		if state.SelectDraftSlot(0) {
			t.Fatal("SelectDraftSlot must be blocked during active checkout")
		}
		state.ReplaceDraft("abandoned checkout edit")
		if !state.CancelCheckout() {
			t.Fatal("CancelCheckout failed")
		}
		if state.DraftSlotIndex() != 1 || state.Text != "slot one draft" || files.Len() != 1 {
			t.Fatalf("checkout cancel did not restore slot 1: idx=%d text=%q files=%d", state.DraftSlotIndex(), state.Text, files.Len())
		}
		if !state.SelectDraftSlot(0) || state.Text != "slot zero" || files.Len() != 0 {
			t.Fatalf("slot 0 lost after checkout cancel: text=%q files=%d", state.Text, files.Len())
		}
	})

	t.Run("stash_single_release_on_close_and_clear_all_and_consistent_notify", func(t *testing.T) {
		for _, mode := range []string{"close", "clear_all"} {
			t.Run(mode, func(t *testing.T) {
				state := composer.NewState()
				files := dropzone.NewState()
				t.Cleanup(func() {
					state.Close()
					files.Close()
				})
				cancels := 0
				var observedSlots []int
				tt := testkit.NewDeferred(t, func() {
					composer.Composer(state, composer.Options{
						Label: prop.Str("Prompt"),
						Attachments: composer.AttachmentOptions{
							Enabled: prop.True,
							Files:   files,
							Dropzone: dropzone.Options{
								OnChange: func([]dropzone.ItemSummary) {
									observedSlots = append(observedSlots, state.DraftSlotIndex())
								},
								OnUpload: func(_ dropzone.Item, _ dropzone.UploadAttempt) func() {
									return func() { cancels++ }
								},
							},
						},
					})
				}, 640, 360, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				files.AddCandidates([]dropzone.Candidate{{Name: "a.bin", Size: 64}})
				if !state.SelectDraftSlot(1) {
					t.Fatal("SelectDraftSlot(1) failed")
				}
				files.AddCandidates([]dropzone.Candidate{{Name: "b.bin", Size: 64}})
				if !state.SelectDraftSlot(0) {
					t.Fatal("SelectDraftSlot(0) failed")
				}
				if cancels != 0 {
					t.Fatalf("slot swaps canceled uploads: %d", cancels)
				}
				// Restore of slot 0 must fire notifyChange after active slot is 0.
				if len(observedSlots) == 0 || observedSlots[len(observedSlots)-1] != 0 {
					t.Fatalf("notifyChange observed inconsistent slot index: %+v", observedSlots)
				}

				if mode == "close" {
					state.Close()
					state.Close() // idempotent: stashed upload canceled at most once
					// Slot 1 was stashed; slot 0 lives in caller-owned dropzone until files.Close().
					if cancels != 1 {
						t.Fatalf("Close cancels = %d, want 1", cancels)
					}
				} else {
					state.ClearAllDraftSlots()
					// Both stashed slot 1 and active slot 0 files are cleared once.
					if cancels != 2 {
						t.Fatalf("ClearAllDraftSlots cancels = %d, want 2", cancels)
					}
					state.Close()
					if cancels != 2 {
						t.Fatalf("Close after ClearAllDraftSlots double-released stash: %d", cancels)
					}
				}
			})
		}
	})

	t.Run("callback_replace_draft_during_stash_rolls_back_files_while_clear_discards", func(t *testing.T) {
		for _, tc := range []struct {
			name         string
			action       string
			wantFiles    int
			wantCancels  int
			wantText     string
			testCheckout bool
		}{
			{name: "select_replace_draft", action: "replace", wantFiles: 1, wantCancels: 0, wantText: "replaced text"},
			{name: "select_clear_attachments", action: "clear_attachments", wantFiles: 0, wantCancels: 1, wantText: "slot 0"},
			{name: "select_clear_draft", action: "clear_draft", wantFiles: 0, wantCancels: 1, wantText: ""},
			{name: "checkout_replace_draft", action: "replace", wantFiles: 1, wantCancels: 0, wantText: "replaced text", testCheckout: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				state := composer.NewState()
				files := dropzone.NewState()
				t.Cleanup(func() {
					state.Close()
					files.Close()
				})
				cancels := 0
				armed := false
				fired := false
				tt := testkit.NewDeferred(t, func() {
					composer.Composer(state, composer.Options{
						Label: prop.Str("Prompt"),
						Attachments: composer.AttachmentOptions{
							Enabled: prop.True,
							Files:   files,
							Dropzone: dropzone.Options{
								OnChange: func([]dropzone.ItemSummary) {
									if !armed || fired {
										return
									}
									fired = true
									switch tc.action {
									case "replace":
										state.ReplaceDraft("replaced text")
									case "clear_attachments":
										state.ClearAttachments(files)
									case "clear_draft":
										state.ClearDraft()
									}
								},
								OnUpload: func(_ dropzone.Item, _ dropzone.UploadAttempt) func() {
									return func() { cancels++ }
								},
							},
						},
					})
				}, 640, 360, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				state.ReplaceDraft("slot 0")
				added := files.AddCandidates([]dropzone.Candidate{{Name: "keep.png", Size: 64, MIMEType: "image/png"}})
				if len(added) != 1 {
					t.Fatalf("add candidate failed: %+v", added)
				}
				origID := added[0].ID
				var blkID string
				if tc.testCheckout {
					blkID = state.EnqueueBlock("queued", nil, nil).ID
				}

				armed = true
				var ok bool
				if tc.testCheckout {
					ok = state.CheckoutBlock(blkID)
				} else {
					ok = state.SelectDraftSlot(1)
				}
				if ok {
					t.Fatal("operation should abort when sync callback mutates draft")
				}
				if !fired {
					t.Fatal("expected sync OnChange callback to fire during StashSelection")
				}
				if state.DraftSlotIndex() != 0 || state.HasActiveCheckout() {
					t.Fatalf("unexpected slot/checkout state: slot=%d checkout=%v", state.DraftSlotIndex(), state.HasActiveCheckout())
				}
				if state.Text != tc.wantText {
					t.Fatalf("state.Text = %q, want %q", state.Text, tc.wantText)
				}
				if cancels != tc.wantCancels {
					t.Fatalf("upload cancels = %d, want %d", cancels, tc.wantCancels)
				}
				items := files.Items()
				if len(items) != tc.wantFiles {
					t.Fatalf("files len = %d, want %d", len(items), tc.wantFiles)
				}
				if tc.wantFiles == 1 && items[0].ID != origID {
					t.Fatalf("restored file ID = %q, want %q", items[0].ID, origID)
				}
			})
		}
	})

	t.Run("per_slot_anchor_sequences_survive_other_slot_clear", func(t *testing.T) {
		state := composer.NewState()
		files := dropzone.NewState()
		t.Cleanup(func() {
			state.Close()
			files.Close()
		})
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{
				Label: prop.Str("Prompt"),
				Attachments: composer.AttachmentOptions{
					Enabled:       prop.True,
					Files:         files,
					InlineAnchors: prop.True,
				},
			})
		}, 680, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		// Populate slot 0 with 1st paste, 1st image, and 1st file anchors.
		p1 := state.AddPastedSnippet("first paste\nline2")
		state.QueueAttachmentAnchor(p1.ID, "paste", p1.Preview)
		img1 := state.AddDraftAttachment(composer.QueuedAttachment{ID: "img-1", Kind: "image", Name: "shot1.png"})
		state.QueueAttachmentAnchor(img1.ID, "image", img1.Name)
		f1 := state.AddDraftAttachment(composer.QueuedAttachment{ID: "file-1", Kind: "file", Name: "doc1.txt"})
		state.QueueAttachmentAnchor(f1.ID, "file", f1.Name)
		tt.Frame()

		if state.AnchorToken(p1.ID) != "[Paste 1]" || state.AnchorBadge(p1.ID) != "Paste 1" ||
			state.AnchorToken(img1.ID) != "[Image 1]" || state.AnchorBadge(img1.ID) != "Image 1" ||
			state.AnchorToken(f1.ID) != "[File 1]" || state.AnchorBadge(f1.ID) != "File 1" {
			t.Fatalf("initial anchors mismatch: paste=%q/%q img=%q/%q file=%q/%q",
				state.AnchorToken(p1.ID), state.AnchorBadge(p1.ID),
				state.AnchorToken(img1.ID), state.AnchorBadge(img1.ID),
				state.AnchorToken(f1.ID), state.AnchorBadge(f1.ID))
		}

		// Switch to slot 1 and clear slot 1; slot 0's sequence counters must remain intact.
		if !state.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) failed")
		}
		state.ClearDraft()
		tt.Frame()

		if !state.SelectDraftSlot(0) {
			t.Fatal("SelectDraftSlot(0) failed")
		}
		tt.Frame()

		// Insert 2nd paste, 2nd image, and 2nd file in slot 0: must allocate #2, never duplicate #1.
		p2 := state.AddPastedSnippet("second paste\nline2")
		state.QueueAttachmentAnchor(p2.ID, "paste", p2.Preview)
		img2 := state.AddDraftAttachment(composer.QueuedAttachment{ID: "img-2", Kind: "image", Name: "shot2.png"})
		state.QueueAttachmentAnchor(img2.ID, "image", img2.Name)
		f2 := state.AddDraftAttachment(composer.QueuedAttachment{ID: "file-2", Kind: "file", Name: "doc2.txt"})
		state.QueueAttachmentAnchor(f2.ID, "file", f2.Name)
		tt.Frame()

		if state.AnchorToken(p2.ID) != "[Paste 2]" || state.AnchorBadge(p2.ID) != "Paste 2" ||
			state.AnchorToken(img2.ID) != "[Image 2]" || state.AnchorBadge(img2.ID) != "Image 2" ||
			state.AnchorToken(f2.ID) != "[File 2]" || state.AnchorBadge(f2.ID) != "File 2" {
			t.Fatalf("second anchors duplicated #1: paste=%q/%q img=%q/%q file=%q/%q",
				state.AnchorToken(p2.ID), state.AnchorBadge(p2.ID),
				state.AnchorToken(img2.ID), state.AnchorBadge(img2.ID),
				state.AnchorToken(f2.ID), state.AnchorBadge(f2.ID))
		}
		refsByID := map[string]composer.Reference{}
		for _, r := range state.References() {
			refsByID[r.ID] = r
		}
		for _, check := range []struct {
			id, tok, seq string
		}{
			{p1.ID, "[Paste 1]", "1"}, {p2.ID, "[Paste 2]", "2"},
			{img1.ID, "[Image 1]", "1"}, {img2.ID, "[Image 2]", "2"},
			{f1.ID, "[File 1]", "1"}, {f2.ID, "[File 2]", "2"},
		} {
			r, ok := refsByID[check.id]
			if !ok || r.Token != check.tok || r.Meta["anchor_seq"] != check.seq {
				t.Fatalf("ref %s = %+v (ok=%v), want token=%q seq=%q", check.id, r, ok, check.tok, check.seq)
			}
		}
	})

	t.Run("overwrite_anchor_prunes_orphan_mapping_across_slot_roundtrip", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)

		if !state.InsertAttachmentAnchor("att-a", "file", "a.txt", "[Custom A]", "Badge A", 0, 0) {
			t.Fatal("insert A failed")
		}
		if state.AnchorToken("att-a") != "[Custom A]" || state.AnchorBadge("att-a") != "Badge A" {
			t.Fatalf("A anchor = %q / %q", state.AnchorToken("att-a"), state.AnchorBadge("att-a"))
		}
		// Overwrite A's full rune range with B (keeping B's custom badge).
		if !state.InsertAttachmentAnchor("att-b", "file", "b.txt", "[Custom B]", "Badge B", 0, len([]rune(state.Text))) {
			t.Fatal("overwrite A->B failed")
		}
		if state.AnchorToken("att-a") != "" || state.AnchorBadge("att-a") != "" {
			t.Fatalf("orphan anchor A survived overwrite: token=%q badge=%q", state.AnchorToken("att-a"), state.AnchorBadge("att-a"))
		}
		if !state.SelectDraftSlot(1) || !state.SelectDraftSlot(0) {
			t.Fatal("round-trip slot switch failed")
		}
		refs := state.References()
		if len(refs) != 1 || refs[0].ID != "att-b" {
			t.Fatalf("refs after round-trip = %+v, want only att-b", refs)
		}
		if state.AnchorToken("att-a") != "" || state.AnchorBadge("att-a") != "" {
			t.Fatalf("orphan anchor A leaked after round-trip: token=%q badge=%q", state.AnchorToken("att-a"), state.AnchorBadge("att-a"))
		}
		if state.AnchorToken("att-b") != "[Custom B]" || state.AnchorBadge("att-b") != "Badge B" {
			t.Fatalf("surviving anchor B lost custom badge: token=%q badge=%q", state.AnchorToken("att-b"), state.AnchorBadge("att-b"))
		}
	})

	t.Run("viewer_invalidates_synchronously_on_slot_switch_and_clear_without_touching_external_reopen", func(t *testing.T) {
		for _, op := range []string{"switch", "clear_attachments", "clear_all", "external_reopen"} {
			t.Run(op, func(t *testing.T) {
				state := composer.NewState()
				files := dropzone.NewState()
				viewer := &imageviewer.State{}
				t.Cleanup(func() {
					state.Close()
					files.Close()
					viewer.Dismiss()
				})
				thumb, err := ui.DecodeBitmap(tinyTestPNG(t))
				if err != nil {
					t.Fatalf("decode thumb: %v", err)
				}
				t.Cleanup(thumb.ReleasePixels)

				tt := testkit.NewDeferred(t, func() {
					composer.Composer(state, composer.Options{
						Label: prop.Str("Prompt"),
						Attachments: composer.AttachmentOptions{
							Enabled:     prop.True,
							Files:       files,
							ImageViewer: viewer,
						},
					})
				}, 680, 420, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()

				files.AddCandidates([]dropzone.Candidate{{Name: "photo.png", Size: 64, MIMEType: "image/png", Thumbnail: thumb}})
				tt.Frame()
				click(t, tt, "Inspect image photo.png")
				tt.Frame()
				if !viewer.IsOpen() {
					t.Fatal("expected imageviewer to be open before operation")
				}

				switch op {
				case "switch":
					if !state.SelectDraftSlot(1) {
						t.Fatal("SelectDraftSlot(1) failed")
					}
					// Must be closed synchronously BEFORE any subsequent Frame().
					if viewer.IsOpen() {
						t.Fatal("imageviewer stayed open immediately after SelectDraftSlot")
					}
				case "clear_attachments":
					state.ClearAttachments(files)
					if viewer.IsOpen() {
						t.Fatal("imageviewer stayed open immediately after ClearAttachments")
					}
				case "clear_all":
					state.ClearAllDraftSlots()
					if viewer.IsOpen() {
						t.Fatal("imageviewer stayed open immediately after ClearAllDraftSlots")
					}
				case "external_reopen":
					extReq := viewer.Open(imageviewer.Item{
						Origin: imageviewer.Origin{Source: "external-gallery", Item: "ext-1"},
						Image:  thumb,
						Title:  "External photo",
					})
					if !state.SelectDraftSlot(1) {
						t.Fatal("SelectDraftSlot(1) failed")
					}
					if !viewer.IsOpen() || viewer.Request() != extReq {
						t.Fatal("SelectDraftSlot closed an externally reopened imageviewer")
					}
					state.ClearAllDraftSlots()
					if !viewer.IsOpen() || viewer.Request() != extReq {
						t.Fatal("ClearAllDraftSlots closed an externally reopened imageviewer")
					}
				}
			})
		}
	})
}
