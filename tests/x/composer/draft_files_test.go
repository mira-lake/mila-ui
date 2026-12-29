package composer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestDraftTransferFeedback(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	cancels := 0
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, Dropzone: dropzone.Options{
		OnChange: func(rows []dropzone.ItemSummary) {
			if len(rows) == 0 {
				files.SetError("empty")
			}
		},
		OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { return func() { cancels++ } },
	}}
	f.remount()
	files.AddCandidates([]dropzone.Candidate{{Name: "keep.txt", Size: 1}})
	if !f.state.SelectDraftSlot(1) || !f.state.SelectDraftSlot(0) || files.Len() != 1 || cancels != 0 {
		t.Fatalf("slot %d files %v cancels %d", f.state.DraftSlotIndex(), files.Summaries(), cancels)
	}
}

func TestDraftCheckoutAvailability(t *testing.T) {
	for _, mode := range []string{"feedback", "enable", "added"} {
		t.Run(mode, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			show := ui.NewSignal(true)
			enabled := ui.NewSignal(mode != "enable")
			tt := testkit.NewDeferred(t, func() {
				ui.Show(show.Get, func() {
					composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: enabled.Get, Files: files}})
				})
			}, 640, 360)
			tt.Frame()
			st.ReplaceDraft("home")
			if !st.CheckoutBlock(st.EnqueueBlock("queued", nil, nil).ID) {
				t.Fatal("checkout failed")
			}
			if mode == "enable" {
				enabled.Set(true)
			} else {
				show.Set(false)
				tt.Frame()
				if mode == "added" {
					files.AddCandidates([]dropzone.Candidate{{Name: "host.txt", Size: 1}})
				} else {
					files.SetError("warning")
				}
				show.Set(true)
			}
			tt.Frame()
			if mode == "added" {
				if st.CommitCheckout() || !st.CancelCheckout() || files.Len() != 1 {
					t.Fatal("consumed host selection")
				}
				return
			}
			if !st.CancelCheckout() || st.Text != "home" {
				t.Fatalf("checkout stuck with %q", st.Text)
			}
		})
	}
}

func TestDraftRestoreClose(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files}
	f.opts.Attachments.OnAttachmentsChange = func() {
		if files.Len() > 0 {
			f.state.Close()
		}
	}
	f.opts.DraftBox.OnSlotChange = func(int) { t.Error("slot callback after close") }
	files.Replace([]dropzone.Item{{ID: "a", Name: "a.txt"}})
	f.remount()
	if !f.state.SelectDraftSlot(1) {
		t.Fatal("failed to stash")
	}
	f.Frame()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Alt, ui.KeyUp)
}

func TestCheckoutLateFiles(t *testing.T) {
	for _, end := range []string{"commit", "cancel", "remove", "clear", "host"} {
		t.Run(end, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			enabled := ui.NewSignal(false)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, Files: files}
			f.remount()
			st := &f.state
			st.ReplaceDraft("home")
			id := st.EnqueueBlock("edit", nil, nil).ID
			if !st.CheckoutBlock(id) {
				t.Fatal("checkout")
			}
			if end == "host" {
				files.Replace([]dropzone.Item{{ID: "original", Name: "old.txt"}})
			}
			enabled.Set(true)
			f.Frame()
			if end == "host" {
				if st.CancelCheckout() || !files.HasItem("original") {
					t.Fatal("claimed host file")
				}
				return
			}
			files.AddCandidates([]dropzone.Candidate{{Name: "added.txt", Size: 1}})
			if files.Len() != 1 {
				t.Fatal("file not added")
			}
			switch end {
			case "commit":
				st.CommitCheckout()
			case "cancel":
				st.CancelCheckout()
			case "remove":
				st.RemoveBlock(id)
			case "clear":
				st.ClearAllDraftSlots()
				if st.Text != "" || files.Len() != 0 {
					t.Error("draft not cleared")
				}
				st.CancelCheckout()
			}
			if st.HasActiveCheckout() || files.Len() != 0 {
				t.Fatalf("checkout stuck with %v", files.Summaries())
			}
			if end == "commit" {
				block, ok := st.NextDispatchableBlock()
				if !ok || len(block.Messages[0].Attachments) != 1 {
					t.Fatal("missing committed file")
				}
			}
		})
	}
}

func TestCheckoutDetachedFiles(t *testing.T) {
	for _, mode := range []string{"async", "remove"} {
		t.Run(mode, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			show := ui.NewSignal(true)
			h := testkit.NewDeferred(t, func() {
				ui.Show(show.Get, func() {
					composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Enabled: prop.True}})
				})
			}, 640, 360)
			h.Frame()
			if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout")
			}
			show.Set(false)
			h.Frame()
			if mode == "async" {
				path := filepath.Join(t.TempDir(), "host.txt")
				if err := os.WriteFile(path, []byte("host"), 0600); err != nil {
					t.Fatal(err)
				}
				if !files.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{}) {
					t.Fatal("enqueue")
				}
			} else {
				files.AddCandidates([]dropzone.Candidate{{Name: "temp.txt", Size: 1}})
			}
			show.Set(true)
			h.Frame()
			files.FlushAsync()
			h.Frame()
			if files.Len() != 1 || st.CommitCheckout() {
				t.Fatal("host selection not protected")
			}
			if mode == "remove" {
				files.Remove(files.Summaries()[0].ID)
				h.Frame()
			}
			n := files.Len()
			if st.CommitCheckout() || !st.CancelCheckout() || files.Len() != n {
				t.Fatal("checkout did not preserve the host selection")
			}
		})
	}
}

func TestDraftRestoreFeedback(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	enabled := ui.NewSignal(true)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, Files: files, Dropzone: dropzone.Options{OnChange: func(rows []dropzone.ItemSummary) {
		if len(rows) > 0 {
			files.SetError("needs review")
		}
	}}}
	f.opts.DraftBox.OnSlotChange = func(i int) {
		if i == 0 {
			enabled.Set(false)
		}
	}
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Alt, ui.KeyDown)
	f.Frame()
	f.Key(ui.Alt, ui.KeyUp)
	f.Frame()
	if !files.HasItem("a") || enabled.Peek() {
		t.Fatal("restore failed")
	}
	if !f.state.SelectDraftSlot(1) || files.Len() != 0 {
		t.Fatal("hidden source lost ownership")
	}
}

func TestCheckoutRestoreClose(t *testing.T) {
	for _, end := range []string{"cancel", "commit"} {
		t.Run(end, func(t *testing.T) {
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a.txt"}})
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			closed := false
			f.opts.Orchestration = composer.OrchestrationOptions{Enabled: true, OnChange: func() {
				if closed {
					t.Error("notified after close")
				}
			}}
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, OnAttachmentsChange: func() {
				if files.HasItem("a") {
					f.state.Close()
					closed = true
				}
			}}
			f.remount()
			if !f.state.CheckoutBlock(f.state.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout")
			}
			f.Frame()
			click(t, f.Harness, "Message composer")
			if end == "cancel" {
				f.Key(0, ui.KeyEscape)
			} else {
				f.Key(ui.Cmd, ui.KeyEnter)
			}
			if !closed {
				t.Fatal("restore did not close")
			}
		})
	}
}
