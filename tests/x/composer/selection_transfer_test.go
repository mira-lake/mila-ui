package composer_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestInternalImageAfterExternalBinding(t *testing.T) {
	for _, op := range []string{"slot", "checkout"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True}
			f.remount()
			click(t, f.Harness, "Message composer")
			png := tinyTestPNG(t)
			f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
			f.Key(ui.Cmd, ui.KeyV)
			st := &f.state
			st.FlushAttachments()
			f.Frame()
			id := st.References()[0].ID
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f.opts.Attachments.Files = files
			f.remount()
			f.opts.Attachments = composer.AttachmentOptions{}
			f.remount()
			if data, ok := st.AttachmentData(id); !ok || !bytes.Equal(data, png) {
				t.Fatal("missing original image")
			}
			var restored bool
			if op == "slot" {
				restored = st.SelectDraftSlot(1) && st.SelectDraftSlot(0)
			} else {
				restored = st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) && st.CancelCheckout()
			}
			if data, ok := st.AttachmentData(id); !restored || !ok || !bytes.Equal(data, png) {
				t.Fatalf("restored %v, bytes %d", restored, len(data))
			}
		})
	}
}

func TestCancelUploadReplacesHiddenSelection(t *testing.T) {
	f := newCompletionInputTest(t)
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	enabled := ui.NewSignal(true)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, Files: files, OnAttachmentsChange: func() {}, Dropzone: dropzone.Options{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
		return func() {
			enabled.Set(false)
			files.Replace([]dropzone.Item{{ID: "new", Name: "new.txt"}})
		}
	}}}
	f.remount()
	files.AddCandidates([]dropzone.Candidate{{Name: "old.txt", Size: 1}})
	f.batch(func() { f.state.ClearAttachments(files) })
	f.Frame()
	if !files.HasItem("new") {
		t.Fatal("replacement missing")
	}
	f.state.ClearAllDraftSlots()
	if !files.HasItem("new") {
		t.Fatal("cleared replacement")
	}
}

func TestCheckoutResumesOwnedSelection(t *testing.T) {
	for _, mode := range []string{"hidden", "single", "multiple", "delivered"} {
		t.Run(mode, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			show, enabled := ui.NewSignal(true), ui.NewSignal(true)
			h := testkit.NewDeferred(t, func() {
				ui.Show(show.Get, func() {
					composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: enabled.Get, Files: files, Dropzone: dropzone.Options{SingleFile: prop.Flag(mode != "multiple")}}})
				})
			}, 640, 360)
			h.Frame()
			st.ReplaceDraft("home")
			files.Replace([]dropzone.Item{{ID: "home", Name: "home.txt"}})
			h.Frame()
			if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout")
			}
			if mode != "hidden" && !files.EnqueuePNGBytes(nil, "image.png", tinyTestPNG(t), dropzone.BatchOptions{}) {
				t.Fatal("enqueue")
			}
			show.Set(false)
			h.Frame()
			if mode == "delivered" {
				files.FlushAsync()
			}
			enabled.Set(mode != "hidden")
			show.Set(true)
			h.Frame()
			files.FlushAsync()
			h.Frame()
			if mode != "hidden" && files.Len() != 1 {
				t.Fatal("missing image")
			}
			if !st.CommitCheckout() || st.Text != "home" || !files.HasItem("home") {
				t.Fatalf("checkout stuck at %q with %v", st.Text, files.Summaries())
			}
		})
	}
}

func TestSlotAttachmentNotification(t *testing.T) {
	for _, mode := range []string{"file", "paste", "card"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			st := &f.state
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			var slots []int
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, OnAttachmentsChange: func() { slots = append(slots, st.DraftSlotIndex()) }}
			f.remount()
			switch mode {
			case "file":
				files.Replace([]dropzone.Item{{ID: "a", Name: "a.txt"}})
			case "paste":
				st.AddPastedSnippet("payload")
			case "card":
				st.AddDraftAttachment(composer.QueuedAttachment{ID: "card", Name: "card"})
			}
			f.Frame()
			slots = nil
			if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) {
				t.Fatal("switch failed")
			}
			if !slices.Equal(slots, []int{1, 0}) {
				t.Fatalf("notified slots %v", slots)
			}
		})
	}
}

func TestAttachmentAutosaveOnRemount(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	f.state.ReplaceDraft("hello")
	f.state.InsertAttachmentAnchor("x", "file", "", "[x]", "", 5, 5)
	var edits []string
	f.opts.OnTextChange = func(v string) { edits = append(edits, v) }
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True, Files: files, OnAttachmentsChange: func() {
		if files.Len() == 0 {
			f.structID.Set(f.structID.Peek() + 1)
			ui.Flush()
		}
	}}
	f.remount()
	edits = nil
	f.MustFocus("Remove x.txt")
	f.Key(0, ui.KeyEnter)
	f.Frame()
	if files.Len() != 0 || f.state.Text != "hello" || !slices.Equal(edits, []string{"hello"}) {
		t.Fatalf("files %d text %q edits %q", files.Len(), f.state.Text, edits)
	}
}
