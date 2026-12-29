package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestUploadDuringPress(t *testing.T) {
	for _, label := range []string{"Send", "Enter · Save", "Esc · Cancel", "Next message", "Previous message"} {
		t.Run(label, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			st.ReplaceDraft("main")
			var attempt dropzone.UploadAttempt
			sent := 0
			h := attachHarness(t, st, composer.Options{
				SubmitShortcut: composer.SubmitEnter,
				Orchestration:  composer.OrchestrationOptions{Enabled: true},
				OnSubmit:       func(composer.SubmitEvent) { sent++ },
				Attachments: composer.AttachmentOptions{
					Files:    files,
					Dropzone: dropzone.Options{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempt = a; return nil }},
				},
			})
			if label != "Send" {
				a, b := st.EnqueueBlock("one", nil, nil), st.EnqueueBlock("two", nil, nil)
				if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
					t.Fatal("checkout failed")
				}
				h.Frame()
				if label == "Previous message" {
					click(t, h, "Next message")
				}
			}
			files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Size: 1}})
			h.Frame()
			at := h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()
			h.Press(at, 0)
			if !attempt.SetProgress(42) {
				t.Fatal("upload missing")
			}
			h.Frame()
			h.Release(at)
			switch label {
			case "Send":
				if sent != 1 {
					t.Fatal("send lost")
				}
			case "Next message":
				if st.Text != "two" {
					t.Fatalf("next lost: %q", st.Text)
				}
			case "Previous message":
				if st.Text != "one" {
					t.Fatalf("previous lost: %q", st.Text)
				}
			default:
				if st.HasActiveCheckout() {
					t.Fatal("checkout still active")
				}
			}
		})
	}
}

func TestSendPressFileReplacement(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "old.txt"}})
	t.Cleanup(files.Close)
	sent := 0
	h := attachHarness(t, composer.NewState(), composer.Options{
		OnSubmit:    func(composer.SubmitEvent) { sent++ },
		Attachments: composer.AttachmentOptions{Files: files},
	})
	at := h.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center()
	h.Press(at, 0)
	files.Replace([]dropzone.Item{{ID: "a", Name: "new.txt"}})
	h.Frame()
	h.Release(at)
	if sent != 0 {
		t.Fatal("sent a replacement selection")
	}
}

func TestUploadChangeDuringPress(t *testing.T) {
	for _, op := range []string{"fail", "retry", "complete", "error", "banner", "rules"} {
		t.Run(op, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			st.ReplaceDraft("main")
			var attempt dropzone.UploadAttempt
			sent := 0
			h := attachHarness(t, st, composer.Options{
				OnSubmit:    func(composer.SubmitEvent) { sent++ },
				Attachments: composer.AttachmentOptions{Files: files, Dropzone: dropzone.Options{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempt = a; return nil }}},
			})
			files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Size: 1}})
			h.Frame()
			id := files.Summaries()[0].ID
			if op == "error" {
				if !attempt.Fail("failed", true) {
					t.Fatal("attempt missing")
				}
				h.Frame()
			}
			at := h.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center()
			h.Press(at, 0)
			switch op {
			case "fail", "retry":
				if !attempt.Fail("failed", true) || op == "retry" && !files.Retry(id) {
					t.Fatal("attempt missing")
				}
			case "complete":
				if !attempt.Complete() {
					t.Fatal("attempt missing")
				}
			case "error":
				if !files.SetItemError(id, "invalid") {
					t.Fatal("item missing")
				}
			case "banner":
				files.SetError("invalid")
			case "rules":
				files.Configure(dropzone.Rules{Accept: ".png"})
			}
			h.Frame()
			h.Release(at)
			if sent != 0 {
				t.Fatal("sent after " + op)
			}
		})
	}
}
