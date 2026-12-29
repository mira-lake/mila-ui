package composer_test

import (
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
				if st.CancelCheckout() || files.Len() != 1 {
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
