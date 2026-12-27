package composer_test

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestImageViewerInvalidatesOnSameIDReplacementAndDisable(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	pngA := makeTestPNG(t, 32, 32, color.RGBA{R: 200, G: 60, B: 60, A: 255})
	pngB := makeTestPNG(t, 32, 32, color.RGBA{R: 60, G: 60, B: 200, A: 255})

	added := f.files.AddCandidates([]dropzone.Candidate{{
		Name:     "old.png",
		MIMEType: "image/png",
		Data:     pngA,
	}})
	if len(added) != 1 {
		t.Fatalf("added = %d, want 1", len(added))
	}
	sameID := added[0].ID
	tt.Frame()

	if err := tt.Click("Inspect image old.png"); err != nil {
		t.Fatalf("open image viewer: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("expected image viewer to open")
	}

	// 1. Replace image with a text file under the exact same ID -> viewer must close.
	f.files.Replace([]dropzone.Item{{
		ID:       sameID,
		Name:     "notes.txt",
		MIMEType: "text/plain",
		Size:     128,
	}})
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("viewer remained open after replacing image with text file under same ID")
	}

	// 2. Replace image with a different bitmap under the exact same ID -> viewer must close.
	addedA := f.files.AddCandidates([]dropzone.Candidate{{Name: "a.png", MIMEType: "image/png", Data: pngA}})
	addedB := f.files.AddCandidates([]dropzone.Candidate{{Name: "b.png", MIMEType: "image/png", Data: pngB}})
	if len(addedA) != 1 || len(addedB) != 1 {
		t.Fatalf("failed to seed images: %d %d", len(addedA), len(addedB))
	}
	itemA, itemB := addedA[0], addedB[0]
	f.files.Replace([]dropzone.Item{itemA})
	tt.Frame()
	if err := tt.Click("Inspect image a.png"); err != nil {
		t.Fatalf("open image viewer on a.png: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("expected image viewer to open on a.png")
	}
	itemB.ID = itemA.ID
	f.files.Replace([]dropzone.Item{itemB})
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("viewer remained open after replacing bitmap under same ID")
	}

	// 3. Disabling attachments while open -> viewer must close.
	if err := tt.Click("Inspect image b.png"); err != nil {
		t.Fatalf("open image viewer on b.png: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("expected image viewer to open on b.png")
	}
	f.attachmentsDisabled = true
	f.update()
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("viewer remained open after disabling Attachments.Enabled")
	}
}

func TestDisablingAttachmentsRestoresStreamingStopAction(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.zeroBoilerplate = true
		f.status = composer.StatusStreaming
	})

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	pngBytes := makeTestPNG(t, 32, 32, color.RGBA{R: 40, G: 160, B: 220, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.state.FlushAttachments()
	tt.Frame()

	if _, ok := tt.Find("Queue message"); !ok {
		t.Fatal("expected Queue message button while screenshot is attached during streaming")
	}

	f.attachmentsDisabled = true
	f.update()
	tt.Frame()

	if _, ok := tt.Find("Stop"); !ok {
		t.Fatal("expected Stop button after disabling Attachments.Enabled with empty text")
	}
	if err := tt.Click("Stop"); err != nil {
		t.Fatalf("click Stop after disabling attachments: %v", err)
	}
	tt.Frame()
	if f.stops != 1 || len(f.submits) != 0 {
		t.Fatalf("stops=%d submits=%d, want stops=1 submits=0", f.stops, len(f.submits))
	}
}

func TestKeyboardTabReachesAttachmentRemoveAndRestoresFocus(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	f.files.AddCandidates([]dropzone.Candidate{
		{Name: "notes.txt", Size: 64, MIMEType: "text/plain"},
		{Name: "plan.md", Size: 128, MIMEType: "text/markdown"},
	})
	tt.Frame()

	reached := false
	for i := 0; i < 16; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("Remove notes.txt") {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("Tab traversal never reached Remove notes.txt")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.files.Len() != 1 {
		t.Fatalf("files after keyboard remove = %d, want 1", f.files.Len())
	}
	if !tt.Focused("Remove plan.md") {
		t.Fatal("expected focus to move to next chip's Remove plan.md after removing notes.txt")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.files.Len() != 0 {
		t.Fatalf("files after removing last chip = %d, want 0", f.files.Len())
	}
	if !tt.Focused("Message composer") {
		t.Fatal("expected focus to return to editor after removing the last attachment chip")
	}
}

func TestLongPasteThresholdBoundariesAndDisableRule(t *testing.T) {
	// Inclusive rune boundary: 599 stays inline, 600 collapses when line threshold is disabled (-1).
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.longChars = 600
		f.longLines = -1
	})
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	underChars := strings.Repeat("a", 599)
	tt.SetClipboard(underChars)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 || f.state.Text != underChars {
		t.Fatalf("599-rune paste should stay inline: snippets=%d len=%d", len(f.state.PastedSnippets()), len(f.state.Text))
	}

	f.state.ClearDraft()
	tt.Frame()
	exactChars := strings.Repeat("b", 600)
	tt.SetClipboard(exactChars)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if len(f.state.PastedSnippets()) != 1 {
		t.Fatalf("exact 600-rune paste with LongPasteLineThreshold=-1 should collapse: snippets=%d", len(f.state.PastedSnippets()))
	}

	// Inclusive line boundary: 9 lines stays inline, 10 lines collapses when char threshold is disabled.
	f2, tt2 := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.longChars = -1
		f.longLines = 10
	})
	if err := tt2.Click("Message composer"); err != nil {
		t.Fatalf("focus editor 2: %v", err)
	}
	nineLines := strings.TrimSuffix(strings.Repeat("x\n", 9), "\n")
	tt2.SetClipboard(nineLines)
	tt2.Key(ui.Ctrl, ui.KeyV)
	tt2.Frame()
	if len(f2.state.PastedSnippets()) != 0 {
		t.Fatalf("9-line paste should stay inline: snippets=%d", len(f2.state.PastedSnippets()))
	}
	f2.state.ClearDraft()
	tt2.Frame()
	tenLines := strings.TrimSuffix(strings.Repeat("y\n", 10), "\n")
	tt2.SetClipboard(tenLines)
	tt2.Key(ui.Ctrl, ui.KeyV)
	tt2.Frame()
	if len(f2.state.PastedSnippets()) != 1 {
		t.Fatalf("exact 10-line paste should collapse: snippets=%d", len(f2.state.PastedSnippets()))
	}

	// Both -1 disables auto-collapse completely.
	f3, tt3 := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.longChars = -1
		f.longLines = -1
	})
	if err := tt3.Click("Message composer"); err != nil {
		t.Fatalf("focus editor 3: %v", err)
	}
	tt3.SetClipboard(exactChars)
	tt3.Key(ui.Ctrl, ui.KeyV)
	tt3.Frame()
	if len(f3.state.PastedSnippets()) != 0 || f3.state.Text != exactChars {
		t.Fatalf("both -1 should disable auto-collapse: snippets=%d len=%d", len(f3.state.PastedSnippets()), len(f3.state.Text))
	}
}

func TestHiddenQueueCheckoutWaitsForFilePreparation(t *testing.T) {
	state := composer.NewState()
	files := dropzone.NewState()
	defer files.Close()
	enabled := true
	var svc *ui.Context
	var submits int
	tt := testkit.NewDeferred(t, func() {
		c := ui.Current()
		svc = c
		composer.Composer(state, composer.Options{
			SubmitShortcut: composer.SubmitEnter,
			Orchestration:  composer.OrchestrationOptions{Enabled: enabled},
			Attachments:    composer.AttachmentOptions{Enabled: prop.True, Files: files},
			OnSubmit:       func(composer.SubmitEvent) { submits++ },
		})
	}, 720, 480)
	tt.SetLocale("en")
	tt.Frame()
	block := state.EnqueueBlock("queued", nil, nil)
	if !state.CheckoutBlock(block.ID) {
		t.Fatal("checkout failed")
	}
	enabled = false
	tt.Frame()
	click(t, tt, "Message composer")
	if !files.EnqueuePNGBytes(svc, "plot.png", makeTestPNG(t, 64, 64, color.RGBA{A: 255}), dropzone.BatchOptions{}) || !files.PendingAsync() {
		t.Fatal("expected pending file")
	}
	if state.CommitCheckout() {
		t.Fatal("checkout committed while file preparation was pending")
	}
	tt.Key(0, ui.KeyEnter)
	files.FlushAsync()
	tt.Frame()
	if state.HasActiveCheckout() {
		tt.Key(0, ui.KeyEnter)
	}
	atts := state.OrchestrationBlocks()[0].Messages[0].Attachments
	if submits != 0 || state.HasActiveCheckout() || len(atts) != 1 || atts[0].Name != "plot.png" {
		t.Fatalf("submits %d checkout %v attachments %+v", submits, state.HasActiveCheckout(), atts)
	}
}

func TestCheckoutRestoresFileOnlyDraft(t *testing.T) {
	for _, tc := range []struct {
		name        string
		switchBlock bool
		finish      func(*composer.State) bool
	}{
		{name: "cancel", finish: (*composer.State).CancelCheckout},
		{name: "commit", finish: (*composer.State).CommitCheckout},
		{name: "switch and cancel", switchBlock: true, finish: (*composer.State).CancelCheckout},
		{name: "remove", finish: func(s *composer.State) bool {
			_, ok := s.RemoveBlock(s.CheckedOutBlockID())
			return ok
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			state := composer.NewState()
			t.Cleanup(state.Close)
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					Attachments:   composer.AttachmentOptions{Enabled: prop.True, Files: files},
				})
			}, 720, 480)
			tt.Frame()

			original := dropzone.Item{ID: "draft-file", Name: "notes.txt", Data: []byte("unsent notes\n")}
			files.Replace([]dropzone.Item{original})
			a := state.EnqueueBlock("first", nil, nil)
			b := state.EnqueueBlock("second", nil, nil)
			if !state.CheckoutBlock(a.ID) || files.Len() != 0 {
				t.Fatal("checkout did not move the file out of the active draft")
			}
			if !state.HasStashedDraft() {
				t.Error("checkout did not report the file-only stash")
			}
			if tc.switchBlock {
				if !state.CheckoutBlock(b.ID) || state.Text != "second" {
					t.Fatal("checkout did not switch to the second block")
				}
				if !state.HasStashedDraft() {
					t.Error("switching blocks lost the file-only stash")
				}
			}
			if !tc.finish(state) || state.HasActiveCheckout() || state.HasStashedDraft() {
				t.Fatal("checkout did not end")
			}
			got := files.Items()
			if len(got) != 1 || got[0].Name != original.Name || !bytes.Equal(got[0].Data, original.Data) {
				t.Fatalf("restored files = %+v, want %q with bytes %q", got, original.Name, original.Data)
			}
			if state.Text != "" {
				t.Fatalf("restored draft text = %q, want empty", state.Text)
			}
		})
	}
}

func TestCheckoutReleasesFileOnlyStashWhenClearedOrClosed(t *testing.T) {
	for _, tc := range []struct {
		name    string
		discard func(*composer.State)
	}{
		{"clear all drafts", (*composer.State).ClearAllDraftSlots},
		{"close", (*composer.State).Close},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			state := composer.NewState()
			t.Cleanup(state.Close)
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					Attachments:   composer.AttachmentOptions{Enabled: prop.True, Files: files},
				})
			}, 720, 480)
			tt.Frame()

			var upload dropzone.UploadAttempt
			cancels := 0
			files.Configure(dropzone.Rules{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
				upload = a
				return func() { cancels++ }
			}})
			files.AddCandidates([]dropzone.Candidate{{Name: "draft.txt", Data: []byte("notes")}})
			block := state.EnqueueBlock("queued", nil, nil)
			if !state.CheckoutBlock(block.ID) || !upload.Active() || cancels != 0 {
				t.Fatal("checkout did not preserve the active upload in the stash")
			}
			tc.discard(state)
			if upload.Active() || cancels != 1 || state.HasStashedDraft() {
				t.Fatalf("discard left a stash or failed to cancel its upload once: cancels = %d", cancels)
			}
			if state.HasActiveCheckout() {
				if !state.CancelCheckout() || state.Text != "" || files.Len() != 0 {
					t.Fatal("cancel restored discarded draft content")
				}
			}
		})
	}
}

func TestCheckoutAttachmentCallbackSeesRestoredDraft(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"empty draft", ""},
		{"stashed draft with excluded attachment", "unsent draft"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			var onChange func()
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True, Files: files,
						OnAttachmentsChange: func() {
							if onChange != nil {
								onChange()
							}
						},
					},
				})
			}, 720, 480)
			tt.SetLocale("en")
			tt.Frame()
			click(t, tt, "Message composer")

			state.ReplaceDraft(tc.text)
			if tc.text != "" {
				state.AddDraftAttachment(composer.QueuedAttachment{ID: "notes", Name: "notes.md"})
				state.ToggleDraftAttachmentIncluded("notes")
			}
			queued := state.EnqueueBlock("pending", nil, nil)
			if !state.CheckoutBlock(queued.ID) {
				t.Fatal("checkout failed")
			}
			files.Replace([]dropzone.Item{{ID: "queued-file", Name: "queued.txt"}})

			calls := 0
			onChange = func() {
				calls++
				if state.Text != tc.text || (tc.text != "" && state.IsDraftAttachmentIncluded("notes")) {
					t.Errorf("attachment callback saw text %q and included attachments %+v", state.Text, state.IncludedDraftAttachments())
				}
				state.ReplaceDraft("下一条")
			}
			if !state.CancelCheckout() || calls != 1 {
				t.Fatalf("cancel checkout called the attachment callback %d times", calls)
			}
			onChange = nil
			tt.Frame()
			tt.Type("!")
			if state.Text != "下一条!" {
				t.Fatalf("typing after the callback produced %q", state.Text)
			}
		})
	}
}

func TestAttachmentNoticeDismissRequiresAvailableComposer(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		name := "direct"
		if ancestor {
			name = "ancestor"
		}
		t.Run(name, func(t *testing.T) {
			var state composer.State
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			files.SetError("Unsupported attachment")
			disabled := ui.NewSignal(true)
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				ui.Column().Style(style.Width(style.Fill)).Disabled(func() bool { return disabled.Get() && ancestor }).Children(func() {
					composer.Composer(&state, composer.Options{
						Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
					}).Disabled(func() bool { return disabled.Get() && !ancestor })
				})
			})
			label := "Dismiss attachment notice"
			notice, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !notice.Disabled {
				t.Fatalf("unavailable notice dismiss = %+v (found %v)", notice, ok)
			}
			r := notice.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if files.Error() == "" {
				t.Fatal("unavailable composer dismissed the notice")
			}
			disabled.Set(false)
			tt.SettleFrames(2)
			click(t, tt, label)
			if files.Error() != "" {
				t.Fatal("available composer did not dismiss the notice")
			}
		})
	}
}

func TestComposerUnavailableRetiresAttachmentPresentations(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "hidden route", "window hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			state.ReplaceDraft("keep this draft")
			state.AddPastedSnippet("first line\nsecond line")
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			png := makeTestPNG(t, 32, 32, color.RGBA{R: 200, A: 255})
			files.AddCandidates([]dropzone.Candidate{{Name: "preview.png", MIMEType: "image/png", Data: png}})
			var viewer imageviewer.State
			unavailable := ui.NewSignal(false)
			tt := testkit.NewToolbar(t, 880, 620, false, func() {
				testkit.WithReducedMotion(func() {
					ui.Column().Style(style.Width(style.Fill)).Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).
						Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).Children(func() {
						composer.Composer(&state, composer.Options{
							Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files, ImageViewer: &viewer},
						}).Disabled(func() bool { return unavailable.Get() && mode == "disabled" })
					})
				})
			})
			setUnavailable := func(value bool) {
				unavailable.Set(value)
				if mode == "window hidden" {
					tt.SetWindowHidden(value)
				}
				tt.SettleFrames(2)
			}

			click(t, tt, "Preview pasted text (2 lines)")
			if !tt.HasText("Pasted text") {
				t.Fatal("pasted-text preview did not open")
			}
			setUnavailable(true)
			setUnavailable(false)
			if tt.HasText("Pasted text") {
				t.Fatal("pasted-text preview reopened after returning")
			}

			click(t, tt, "Inspect image preview.png")
			if !viewer.IsOpen() {
				t.Fatal("attachment viewer did not open")
			}
			setUnavailable(true)
			if viewer.IsOpen() {
				t.Fatal("attachment viewer stayed open while its Composer was unavailable")
			}
			setUnavailable(false)
			if state.Text != "keep this draft" || len(state.PastedSnippets()) != 1 || files.Len() != 1 {
				t.Fatalf("retirement changed the draft or attachments: %q, snippets=%d, files=%d", state.Text, len(state.PastedSnippets()), files.Len())
			}
		})
	}
}

func TestSharedAttachmentViewerRespectsComposerOwnership(t *testing.T) {
	for _, sameID := range []bool{false, true} {
		name := "different item IDs"
		if sameID {
			name = "equal item IDs"
		}
		t.Run(name, func(t *testing.T) {
			var first, second composer.State
			var viewer imageviewer.State
			firstFiles, secondFiles := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(firstFiles.Close)
			t.Cleanup(secondFiles.Close)
			png := makeTestPNG(t, 32, 32, color.RGBA{R: 200, A: 255})
			a := firstFiles.AddCandidates([]dropzone.Candidate{{Name: "first.png", MIMEType: "image/png", Data: png}})[0]
			b := secondFiles.AddCandidates([]dropzone.Candidate{{Name: "second.png", MIMEType: "image/png", Data: png}})[0]
			if !sameID {
				b.ID = a.ID + "-other"
			}
			secondFiles.Replace([]dropzone.Item{b})

			secondEnabled, secondDisabled := ui.NewSignal(true), ui.NewSignal(false)
			tt := testkit.NewToolbar(t, 880, 620, false, func() {
				testkit.WithReducedMotion(func() {
					composer.Composer(&first, composer.Options{
						Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: firstFiles, ImageViewer: &viewer},
					})
					ui.DynamicOn(secondEnabled.Get, func(enabled bool) {
						composer.Composer(&second, composer.Options{
							Attachments: composer.AttachmentOptions{Enabled: prop.Flag(enabled), Files: secondFiles, ImageViewer: &viewer},
						}).Disabled(secondDisabled.Get)
					})
				})
			})
			if _, ok := tt.Find("Inspect image second.png"); !ok {
				t.Fatal("sibling attachment was not initially available")
			}
			click(t, tt, "Inspect image first.png")
			if !viewer.IsOpen() || viewer.Current().Title != "first.png" {
				t.Fatal("the sibling invalidated the first Composer's opening")
			}
			opened := viewer.Request()
			secondEnabled.Set(false)
			tt.Frame()
			if _, ok := tt.Find("Inspect image second.png"); ok || tt.HasText("second.png") {
				t.Error("attachment remained when disabled")
			}
			if !viewer.IsOpen() || viewer.Request() != opened {
				t.Error("disabling sibling attachments closed the viewer")
			}
			secondDisabled.Set(true)
			secondEnabled.Set(true)
			tt.Frame()
			if _, ok := tt.Find("Inspect image second.png"); ok || !tt.HasText("second.png") {
				t.Error("disabled sibling did not show a passive attachment")
			}
			if !viewer.IsOpen() || viewer.Request() != opened || viewer.Current().Origin.Item != a.ID {
				t.Fatal("unavailable sibling retired an opening it did not own")
			}
			firstFiles.Remove(a.ID)
			tt.Frame()
			if viewer.IsOpen() {
				t.Fatal("removing the owner's attachment did not close the viewer")
			}
		})
	}
}

func TestComposerRetiresCallbacksForReplacedFileSource(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	a, b := dropzone.NewState(), dropzone.NewState()
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	source := ui.NewSignal(a)
	mounted := ui.NewSignal(true)
	var attempts []dropzone.UploadAttempt
	var notifications, edits int
	tt := testkit.NewToolbar(t, 740, 460, false, func() {
		ui.Show(mounted.Get, func() {
			ui.DynamicOn(source.Get, func(files *dropzone.State) {
				composer.Composer(state, composer.Options{Attachments: composer.AttachmentOptions{
					Enabled: prop.True, Files: files,
					Dropzone: dropzone.Options{
						OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempts = append(attempts, a); return nil },
						OnChange: func([]dropzone.ItemSummary) { notifications++ },
					},
					OnAttachmentsChange: func() { edits++ },
				}})
			})
		})
	})
	a.AddCandidates([]dropzone.Candidate{{Name: "first.txt", Size: 10}})
	source.Set(b)
	tt.Frame()
	b.AddCandidates([]dropzone.Candidate{{Name: "second.txt", Size: 10}})
	tt.Frame()
	if len(attempts) != 2 || notifications == 0 || edits == 0 {
		t.Fatalf("missing uploads or callbacks: %d %d %d", len(attempts), notifications, edits)
	}
	events, changes := notifications, edits
	if !attempts[0].Complete() {
		t.Fatal("caller-owned upload retired with the composer")
	}
	if notifications != events || edits != changes {
		t.Fatal("old receipt called a retired subscriber")
	}
	if !attempts[1].Complete() || notifications != events+1 || edits != changes+1 {
		t.Fatal("current receipt did not notify the active source once")
	}
	mounted.Set(false)
	tt.Frame()
	events, changes = notifications, edits
	b.AddCandidates([]dropzone.Candidate{{Name: "after.txt", Size: 10}})
	if notifications != events || edits != changes || len(attempts) != 2 {
		t.Fatal("unmounted composer still received file events")
	}
}

func TestPasteBatchPreservesSelections(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	st.ReplaceDraft("abc")
	var ed *ui.TextAreaElement
	tt := attachHarness(t, st, composer.Options{
		OnEditor:    func(e *ui.TextAreaElement) { ed = e },
		Attachments: composer.AttachmentOptions{Files: files},
	})
	dir := t.TempDir()
	paste := func(pos int, name string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("mila-comp-prep-payload"), 0600); err != nil {
			t.Fatal(err)
		}
		data, err := transfer.FileData(path)
		if err != nil {
			t.Fatal(err)
		}
		ed.SetTextSelection(pos, pos)
		tt.Frame()
		tt.SetClipboardData(data)
		tt.Key(ui.Cmd, ui.KeyV)
	}
	ed.Focus()
	tt.Frame()
	probe := blockComposerPreparation(t)
	release := sync.OnceFunc(func() { close(probe.release) })
	defer release()
	paste(0, "first.png")
	select {
	case <-probe.started:
	case <-time.After(3 * time.Second):
		t.Fatal("paste did not start decoding")
	}
	files.AddCandidates([]dropzone.Candidate{{Name: "external.txt", Size: 1}})
	tt.Frame()
	paste(3, "second.txt")
	release()
	files.FlushAsync()
	tt.Frame()
	tt.Frame()
	refs := st.References()
	if len(refs) != 2 || refs[0].Label != "first.png" || refs[0].RuneStart != 0 ||
		refs[1].Label != "second.txt" || refs[1].RuneStart != refs[0].RuneEnd+3 {
		t.Fatalf("paste placements in %q: %v", st.Text, refs)
	}
}

func TestPasteRefusalConsumesTextWithoutClaimingNextFile(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	st.ReplaceDraft("draft")
	tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files}})
	click(t, tt, "Message composer")
	tt.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.URIList, []byte(strings.Repeat("file:///a.txt\r\n", 129))),
		transfer.Bytes(transfer.Text, []byte("fallback")),
	)))
	tt.Key(ui.Cmd, ui.KeyV)
	if files.Error() == "" || files.PendingAsync() {
		t.Fatal("expected refusal at admission")
	}
	files.AddCandidates([]dropzone.Candidate{{Name: "external.txt", Size: 1}})
	tt.Frame()
	tt.Frame()
	if st.Text != "draft" || len(st.References()) != 0 {
		t.Fatalf("refused paste changed draft: %q %v", st.Text, st.References())
	}
}

func TestPasteReceiptCannotEditReplacementDraft(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{
		Files:               files,
		OnAttachmentsChange: func() { st.ReplaceDraft("new draft") },
	}})
	click(t, tt, "Message composer")
	png := makeTestPNG(t, 12, 12, color.RGBA{A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
	tt.Key(ui.Cmd, ui.KeyV)
	files.FlushAsync()
	tt.Frame()
	tt.Frame()
	if files.Len() != 1 || st.Text != "new draft" || len(st.References()) != 0 {
		t.Fatalf("replacement draft: %q %v files=%d", st.Text, st.References(), files.Len())
	}
}

func TestPasteBatchSurvivesHostEdits(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		duringPreparation, inline bool
	}{
		{"preparing", true, true},
		{"without anchors", true, false},
		{"delivering", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			var edited bool
			onChange := func(rows []dropzone.ItemSummary) {
				if edited || len(rows) == 0 {
					return
				}
				edited = true
				files.Remove(rows[0].ID)
				files.AddCandidates([]dropzone.Candidate{{Name: "external.txt", Size: 1}})
			}
			tt := testkit.NewToolbar(t, 860, 480, false, func() {
				composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{
					Enabled: prop.True, Files: files, InlineAnchors: prop.Flag(tc.inline),
					Dropzone: dropzone.Options{OnChange: onChange},
				}})
			})
			click(t, tt, "Message composer")
			dir := t.TempDir()
			a, b := filepath.Join(dir, "a.png"), filepath.Join(dir, "b.txt")
			for _, path := range []string{a, b} {
				if err := os.WriteFile(path, []byte("mila-comp-prep-payload"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			data, err := transfer.FileData(a, b)
			if err != nil {
				t.Fatal(err)
			}
			probe := blockComposerPreparation(t)
			release := sync.OnceFunc(func() { close(probe.release) })
			defer release()
			tt.SetClipboardData(data)
			tt.Key(ui.Cmd, ui.KeyV)
			select {
			case <-probe.started:
			case <-time.After(3 * time.Second):
				t.Fatal("paste did not start decoding")
			}
			if tc.duringPreparation {
				files.AddCandidates([]dropzone.Candidate{{Name: "temporary.txt", Size: 1}})
			}
			release()
			files.FlushAsync()
			tt.Frame()
			tt.Frame()
			want := []string{"b.txt"}
			if tc.duringPreparation {
				want = []string{"a.png", "b.txt"}
			}
			if !edited || files.Len() != len(want)+1 {
				t.Fatalf("unexpected file selection: %v", files.Summaries())
			}
			if !tc.inline {
				want = nil
			}
			refs := st.References()
			if len(refs) != len(want) {
				t.Fatalf("references %v, want %v", refs, want)
			}
			for i, name := range want {
				if refs[i].Label != name {
					t.Fatalf("reference %d = %q, want %q", i, refs[i].Label, name)
				}
			}
		})
	}
}
