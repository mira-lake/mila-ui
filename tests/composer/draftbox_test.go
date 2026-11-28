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
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/shortcut"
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

	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, state, composer.Options{
			Label:    "Prompt",
			DraftBox: opts,
			Attachments: composer.AttachmentOptions{
				Enabled: true,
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
	if _, ok := tt.Access("Draft box 1/2"); ok {
		t.Fatal("draft indicator should stay hidden when on slot 1 with all other slots empty")
	}
	if _, ok := tt.Access("Draft box"); ok {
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
	if _, ok := tt.Access("Draft box 2/2"); !ok {
		t.Fatal("expected draft indicator 'Draft box 2/2' after switching to slot 2")
	}
	if _, ok := tt.Access("Draft box"); !ok {
		t.Fatal("expected floating preview bar immediately after switching slot")
	}

	// Resuming typing dismisses the floating preview immediately on the same frame.
	tt.Type("slot two text")
	if _, ok := tt.Access("Draft box"); ok {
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
	if _, ok := tt.Access("Draft box 1/2"); !ok {
		t.Fatal("indicator should stay visible on slot 1 when slot 2 holds unsent content")
	}
	// Preview auto-dismisses after the 1.2s hold + fade out.
	tt.Advance(1600 * time.Millisecond)
	if _, ok := tt.Access("Draft box"); ok {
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

	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, state, composer.Options{
			Label:    "Prompt",
			DraftBox: opts,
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
	if _, ok := tt.Access("Draft box 2/6"); !ok {
		t.Fatal("expected ring fallback indicator 'Draft box 2/6' for >4 slots")
	}
	if _, ok := tt.Access("Draft box"); ok {
		t.Fatal("HidePreview: true still rendered floating draft preview")
	}

	// Disabling the draft box hides the indicator and ignores slot shortcuts.
	opts.Disabled = true
	tt.Frame()
	if _, ok := tt.Access("Draft box 2/6"); ok {
		t.Fatal("disabled draft box still rendered indicator")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyDown)
	if state.DraftSlotIndex() != 1 {
		t.Fatalf("disabled draft box still switched slots: idx=%d", state.DraftSlotIndex())
	}
}

func TestDraftBoxReviewHardeningRegressions(t *testing.T) {
	t.Run("isolated_undo_across_slots", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		tt := ui.NewTester(func(c *ui.Context) {
			composer.Composer(c, state, composer.Options{Label: "Prompt"})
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

		tt := ui.NewTester(func(c *ui.Context) {
			composer.Composer(c, state, composer.Options{
				Label: "Prompt",
				Attachments: composer.AttachmentOptions{
					Enabled: true,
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
		tt := ui.NewTester(func(c *ui.Context) {
			composer.Composer(c, activeState, composer.Options{
				Label: "Prompt",
				Attachments: composer.AttachmentOptions{
					Enabled: attEnabled,
					Files:   sharedDZ,
				},
			})
		}, 640, 360)
		tt.Frame()

		// Direction 1: temporary Attachments.Enabled=false while mounted still isolates slot A files from slot B.
		if _, ok := sharedDZ.AddPNGBytes("a.png", tinyTestPNG(t)); !ok {
			t.Fatal("add a.png failed")
		}
		attEnabled = false
		tt.Frame()
		if !stateA.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) while attachments temporarily hidden failed")
		}
		attEnabled = true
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
		tt := ui.NewTester(func(c *ui.Context) {
			composer.Composer(c, state, composer.Options{
				Label: "Prompt",
				Attachments: composer.AttachmentOptions{
					Enabled:       true,
					Files:         files,
					InlineAnchors: true,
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
