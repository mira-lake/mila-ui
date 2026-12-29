package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestHiddenCheckoutDelivery(t *testing.T) {
	for _, timing := range []string{"before hide", "during hide", "detached", "remounted", "before frame"} {
		for _, action := range []string{"commit", "cancel", "remove"} {
			t.Run(timing+"/"+action, func(t *testing.T) {
				st, files := composer.NewState(), dropzone.NewState()
				t.Cleanup(files.Close)
				t.Cleanup(st.Close)
				show, enabled := ui.NewSignal(true), ui.NewSignal(true)
				h := testkit.NewDeferred(t, func() {
					ui.Show(show.Get, func() {
						composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: enabled.Get, Files: files, Dropzone: dropzone.Options{SingleFile: prop.True}}})
					})
				}, 640, 360)
				h.Frame()
				st.ReplaceDraft("home")
				files.Replace([]dropzone.Item{{ID: "home", Name: "home.txt"}})
				h.Frame()
				id := st.EnqueueBlock("edit", nil, nil).ID
				if !st.CheckoutBlock(id) || !files.EnqueuePNGBytes(nil, "photo.png", tinyTestPNG(t), dropzone.BatchOptions{}) {
					t.Fatal("setup")
				}
				if timing == "detached" || timing == "remounted" {
					show.Set(false)
					h.Frame()
				}
				if timing == "detached" || timing == "before hide" {
					files.FlushAsync()
				}
				enabled.Set(false)
				show.Set(true)
				h.Frame()
				files.FlushAsync()
				if timing != "before frame" {
					h.Frame()
				}
				if files.Len() != 1 || files.Items()[0].Name != "photo.png" {
					t.Fatalf("missing delivery %v", files.Summaries())
				}
				var ok bool
				switch action {
				case "commit":
					ok = st.CommitCheckout()
				case "cancel":
					ok = st.CancelCheckout()
				case "remove":
					_, ok = st.RemoveBlock(id)
				}
				if !ok || st.HasActiveCheckout() || st.Text != "home" || !files.HasItem("home") {
					t.Fatalf("stuck at %q with %v", st.Text, files.Summaries())
				}
				if action == "commit" {
					atts := st.OrchestrationBlocks()[0].Messages[0].Attachments
					if len(atts) != 1 {
						t.Fatalf("queued %v", atts)
					}
					if file, ok := atts[0].File(); !ok || len(file.Data) == 0 {
						t.Fatal("empty photo")
					}
				}
			})
		}
	}
}

func TestDetachedDeliveryHostInput(t *testing.T) {
	for _, mode := range []string{"replace", "add", "enqueue"} {
		t.Run(mode, func(t *testing.T) {
			st, files := composer.NewState(), dropzone.NewState()
			t.Cleanup(files.Close)
			t.Cleanup(st.Close)
			show := ui.NewSignal(true)
			h := testkit.NewDeferred(t, func() {
				ui.Show(show.Get, func() {
					composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files}})
				})
			}, 640, 360)
			h.Frame()
			if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) || !files.EnqueuePNGBytes(nil, "photo.png", tinyTestPNG(t), dropzone.BatchOptions{}) {
				t.Fatal("setup")
			}
			show.Set(false)
			h.Frame()
			switch mode {
			case "replace":
				files.Replace([]dropzone.Item{{ID: "host", Name: "host.txt"}})
			case "add":
				files.AddCandidates([]dropzone.Candidate{{Name: "host.txt", Size: 1}})
			case "enqueue":
				if !files.EnqueuePNGBytes(nil, "host.png", tinyTestPNG(t), dropzone.BatchOptions{}) {
					t.Fatal("host enqueue")
				}
			}
			files.FlushAsync()
			show.Set(true)
			h.Frame()
			n := files.Len()
			if n == 0 || st.CommitCheckout() || !st.CancelCheckout() || files.Len() != n {
				t.Fatalf("changed host selection %v", files.Summaries())
			}
		})
	}
}

func TestCheckoutCancelFeedback(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "home", Name: "home.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	enabled := ui.NewSignal(true)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, Files: files, Dropzone: dropzone.Options{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
		return func() { files.SetError("Upload canceled") }
	}}}
	f.remount()
	st := &f.state
	st.ReplaceDraft("home")
	if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
		t.Fatal("checkout")
	}
	files.AddCandidates([]dropzone.Candidate{{Name: "edit.txt", Size: 1}})
	enabled.Set(false)
	f.Frame()
	if !st.CancelCheckout() || !files.HasItem("home") || files.Error() != "Upload canceled" {
		t.Fatal("restore")
	}
	f.Frame()
	if !st.SelectDraftSlot(1) || files.Len() != 0 {
		t.Fatalf("leaked home file: %v", files.Summaries())
	}
	if !st.SelectDraftSlot(0) || !files.HasItem("home") {
		t.Fatal("lost home")
	}
}

func TestCheckoutDeliveryAndHideInOneInput(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "home", Name: "home.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	enabled := ui.NewSignal(true)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, Files: files, Dropzone: dropzone.Options{SingleFile: prop.True}}
	f.remount()
	st := &f.state
	st.ReplaceDraft("home")
	if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
		t.Fatal("checkout")
	}
	f.Frame()
	var restored bool
	f.batch(func() {
		if !files.EnqueuePNGBytes(nil, "photo.png", tinyTestPNG(t), dropzone.BatchOptions{}) {
			t.Error("enqueue")
		}
		enabled.Set(false)
		files.FlushAsync()
		restored = st.CancelCheckout()
	})
	if !restored || !files.HasItem("home") {
		t.Fatalf("stuck with %v", files.Summaries())
	}
}
