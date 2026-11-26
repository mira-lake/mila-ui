package composer_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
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

	// Resuming typing dismisses the floating preview immediately.
	tt.Type("slot two text")
	tt.Advance(220 * time.Millisecond)
	if _, ok := tt.Access("Draft box"); ok {
		t.Fatal("typing should immediately dismiss the floating draft preview")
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
