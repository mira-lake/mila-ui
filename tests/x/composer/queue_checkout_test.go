package composer_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestQueueCheckoutSource(t *testing.T) {
	for _, end := range []string{"cancel", "commit", "remove", "clear", "clear user"} {
		t.Run(end, func(t *testing.T) {
			st := composer.NewState()
			files, other := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(files.Close)
			t.Cleanup(other.Close)
			t.Cleanup(st.Close)

			other.Replace([]dropzone.Item{{ID: "external", Name: "external.txt"}})
			source := ui.NewSignal(files)
			tt := testkit.NewDeferred(t, func() {
				ui.DynamicOn(source.Get, func(f *dropzone.State) {
					if f != nil {
						composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: f}})
					}
				})
			}, 640, 360)
			tt.Frame()
			var upload dropzone.UploadAttempt
			cancels := 0
			files.Configure(dropzone.Rules{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { upload = a; return func() { cancels++ } }})
			files.AddCandidates([]dropzone.Candidate{{Name: "home.txt", Data: []byte("home")}})
			id := st.EnqueueSubmission(composer.SubmitEvent{Text: "queued", Attachments: []dropzone.ItemSummary{{ID: "edit", Name: "edit.txt"}}}).ID
			if !st.CheckoutBlock(id) || !files.HasItem("edit") {
				t.Fatal("missing checkout file")
			}
			finish := func() {
				switch end {
				case "cancel":
					st.CancelCheckout()
				case "commit":
					st.CommitCheckout()
				case "remove":
					st.RemoveBlock(id)
				case "clear":
					st.ClearOrchestration()
				case "clear user":
					st.ClearUserOrchestration()
				}
			}
			for _, f := range []*dropzone.State{nil, other} {
				source.Set(f)
				tt.Frame()
				finish()
				if !st.HasStashedDraft() || !files.HasItem("edit") || !other.HasItem("external") {
					t.Fatal("foreign selection consumed or stash lost")
				}
			}
			if !upload.Complete() || cancels != 0 {
				t.Fatal("stashed upload lost")
			}
			source.Set(files)
			tt.Frame()
			finish()
			if st.HasActiveCheckout() || !files.HasItem(upload.ItemID()) || files.HasItem("edit") || files.Items()[0].Status != dropzone.StatusUploaded {
				t.Fatal("failed to restore owner selection")
			}
		})
	}
}

func TestQueueCheckoutReentry(t *testing.T) {
	for _, action := range []string{"add", "exclude", "remove", "replace files"} {
		t.Run(action, func(t *testing.T) {
			st := composer.NewState()
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			t.Cleanup(st.Close)
			files.Replace([]dropzone.Item{{ID: "home", Name: "home.txt"}})
			st.AddDraftAttachment(composer.QueuedAttachment{ID: "old"})
			armed := false
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files, Dropzone: dropzone.Options{OnChange: func(items []dropzone.ItemSummary) {
					if !armed || len(items) > 0 {
						return
					}
					armed = false
					switch action {
					case "add":
						st.AddDraftAttachment(composer.QueuedAttachment{ID: "late"})
					case "exclude":
						st.ToggleDraftAttachmentIncluded("old")
					case "remove":
						st.RemoveDraftAttachment("old")
					case "replace files":
						files.Replace([]dropzone.Item{{ID: "late", Name: "late.txt"}})
					}
				}}}})
			}, 640, 360)
			tt.Frame()
			armed = true
			ok := st.CheckoutBlock(st.EnqueueBlock("queued", nil, nil).ID)
			if action == "replace files" {
				if ok || !files.HasItem("late") {
					t.Fatal("replacement lost")
				}
				return
			}
			if !ok || !st.CancelCheckout() || !files.HasItem("home") {
				t.Fatal("missing restored files")
			}
			cards := st.IncludedDraftAttachments()
			if action == "add" {
				if len(cards) != 2 || cards[1].ID != "late" {
					t.Errorf("cards = %v", cards)
				}
			} else if len(cards) != 0 {
				t.Errorf("included = %v", cards)
			}
		})
	}
}

func TestQueueCheckoutPreparationDuringSync(t *testing.T) {
	for _, action := range []string{"switch", "commit"} {
		t.Run(action, func(t *testing.T) {
			st := composer.NewState()
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			png := makeTestPNG(t, 64, 64, color.RGBA{A: 255})
			started := false
			attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{
				Files: files,
				Dropzone: dropzone.Options{OnChange: func(items []dropzone.ItemSummary) {
					if len(items) == 0 && !started {
						started = files.EnqueuePNGBytes(nil, "new.png", png, dropzone.BatchOptions{})
					}
				}},
			}})
			first := st.EnqueueSubmission(composer.SubmitEvent{
				Text:        "[doc]",
				References:  []composer.Reference{{Trigger: composer.TriggerAttachment, Category: "file", ID: "doc", Token: "[doc]", RuneEnd: 5}},
				Attachments: []dropzone.ItemSummary{{ID: "doc", Name: "doc.txt"}},
			})
			next := st.EnqueueBlock("next", nil, nil)
			if !st.CheckoutBlock(first.ID) || !files.HasItem("doc") || started {
				t.Fatal("expected checkout with the original file")
			}
			// Removing the anchor during reconciliation starts another preparation.
			st.Text = "edited"
			finish := st.CommitCheckout
			if action == "switch" {
				finish = func() bool { return st.CheckoutBlock(next.ID) }
			}
			if ok := finish(); ok || !started || !files.PendingAsync() || st.CheckedOutBlockID() != first.ID || st.Text != "edited" {
				t.Fatalf("ok=%t started=%t pending=%t checkout=%q text=%q", ok, started, files.PendingAsync(), st.CheckedOutBlockID(), st.Text)
			}
			files.FlushAsync()
			if files.Len() != 1 || files.Items()[0].Name != "new.png" || !finish() {
				t.Fatal("could not finish checkout with the prepared image")
			}
		})
	}
}

func TestQueueCheckoutCardOwnership(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	block := st.EnqueueSubmission(composer.SubmitEvent{Text: "queued", PastedSnippets: []composer.PastedSnippet{{ID: "doc", Text: "paste"}}})
	st.AddDraftAttachment(block.Messages[0].Attachments[0])
	st.ToggleDraftAttachmentIncluded("doc")
	if !st.CheckoutBlock(block.ID) || !st.CancelCheckout() {
		t.Fatal("checkout failed")
	}
	if len(st.IncludedDraftAttachments()) != 0 || len(st.DraftAttachments()) != 1 || len(st.PastedSnippets()) != 0 {
		t.Fatal("excluded card changed ownership")
	}
}

func TestQueueCheckoutMergeIDs(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	add := func(name string) string {
		return st.EnqueueBlock("[doc]", []composer.Reference{{Trigger: composer.TriggerAttachment, Category: "file", ID: "doc", Token: "[doc]", RuneEnd: 5}}, []composer.QueuedAttachment{{ID: "doc", Name: name}}).ID
	}
	a, b := add("one"), add("two")
	if !st.MergeBlocks(b, a) || !st.CheckoutBlock(a) {
		t.Fatal("merge checkout failed")
	}
	cards := st.DraftAttachments()
	refs := st.References()
	if len(cards) != 2 || len(refs) != 2 || cards[0].ID == cards[1].ID || refs[1].ID != cards[1].ID {
		t.Fatalf("cards=%v refs=%v", cards, refs)
	}
	st.ToggleDraftAttachmentIncluded(cards[0].ID)
	if len(st.IncludedDraftAttachments()) != 1 || !st.RemoveDraftAttachment(cards[0].ID) || len(st.DraftAttachments()) != 1 {
		t.Fatal("cards not independent")
	}
	st.CancelCheckout()
	if st.OrchestrationBlocks()[0].Messages[1].Attachments[0].ID != "doc" {
		t.Fatal("changed queued ID")
	}
}

func TestQueueCheckoutPendingAnchor(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True}})
	}, 640, 360)
	tt.Frame()
	cards := []composer.QueuedAttachment{{ID: "doc", Kind: "file", Name: "doc.txt"}}
	a, b := st.EnqueueBlock("first", nil, cards), st.EnqueueBlock("second", nil, cards)
	st.CheckoutBlock(a.ID)
	tt.Frame()
	st.QueueAttachmentAnchor("doc", "file", "doc.txt")
	st.CheckoutBlock(b.ID)
	tt.Frame()
	tt.Frame()
	if st.Text != "second" || len(st.References()) != 0 || len(st.OrchestrationBlocks()[0].Messages[0].Attachments) != 1 {
		t.Fatalf("new text=%q, first=%v", st.Text, st.OrchestrationBlocks()[0])
	}
}

func TestQueueCheckoutMergedPayloads(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	add := func(text string) string {
		return st.EnqueueSubmission(composer.SubmitEvent{Text: text,
			Attachments:    []dropzone.ItemSummary{{ID: "doc", Name: text + ".txt"}},
			PastedSnippets: []composer.PastedSnippet{{ID: "paste", Text: text}}}).ID
	}
	a, b := add("first"), add("second")
	if !st.MergeBlocks(b, a) || !st.CheckoutBlock(a) {
		t.Fatal("cannot merge and checkout")
	}
	for range 2 {
		cards, pastes := st.DraftAttachments(), st.PastedSnippets()
		if len(cards) != 2 || len(pastes) != 2 || cards[0].ID == cards[1].ID || pastes[0].ID == pastes[1].ID {
			t.Fatalf("cards=%v pastes=%v", cards, pastes)
		}
		file, ok := cards[1].FileSummary()
		if !ok || file.ID != cards[1].ID {
			t.Fatal("renamed payload mismatch")
		}
		if !st.CommitCheckout() || !st.CheckoutBlock(a) {
			t.Fatal("cannot reopen merged checkout")
		}
	}
}

func TestQueueCheckoutLocalIDs(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	block := st.EnqueueBlock("draft", nil, []composer.QueuedAttachment{{ID: "same", Name: "first"}, {ID: "same", Name: "duplicate"}, {Name: "unnamed"}})
	st.CheckoutBlock(block.ID)
	cards := st.DraftAttachments()
	if len(cards) != 2 || cards[0].Name != "first" || cards[1].ID == "" {
		t.Fatalf("cards=%v", cards)
	}
}

func TestQueueCheckoutRestoreReentry(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	t.Cleanup(st.Close)
	cards := []composer.QueuedAttachment{{ID: "doc", Kind: "file", Name: "card.txt"}}
	first := st.EnqueueBlock("first", nil, nil)
	second := st.EnqueueBlock("second", nil, cards)
	armed := false
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{
			Enabled: prop.True, InlineAnchors: prop.True, Files: files,
			OnAttachmentsChange: func() {
				if armed && files.HasItem("home") {
					armed = false
					if !st.CheckoutBlock(second.ID) {
						t.Fatal("callback checkout failed")
					}
				}
			},
		}})
	}, 640, 360)
	tt.Frame()
	files.Replace([]dropzone.Item{{ID: "home", Name: "home.txt"}})
	st.ReplaceDraft("main")
	st.AddDraftAttachment(cards[0])
	st.QueueAttachmentAnchor("doc", "file", "card.txt")
	if !st.CheckoutBlock(first.ID) {
		t.Fatal("first checkout failed")
	}
	armed = true
	if !st.CancelCheckout() || armed {
		t.Fatal("restore callback missing")
	}
	tt.Frame()
	tt.Frame()
	if st.Text != "second" || len(st.References()) != 0 {
		t.Fatalf("pending request reached second draft: %q", st.Text)
	}
	if !st.CancelCheckout() {
		t.Fatal("second cancel failed")
	}
	tt.Frame()
	tt.Frame()
	if !files.HasItem("home") || len(st.References()) != 1 || st.References()[0].ID != "doc" {
		t.Fatalf("missing restored request: %q %v", st.Text, st.References())
	}
}

func TestQueueCheckoutReboundSelection(t *testing.T) {
	for _, mode := range []string{"detached", "switched", "edited after rebind", "empty home"} {
		t.Run(mode, func(t *testing.T) {
			st := composer.NewState()
			files, other := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(files.Close)
			t.Cleanup(other.Close)
			t.Cleanup(st.Close)
			source := ui.NewSignal(files)
			tt := testkit.NewDeferred(t, func() {
				ui.DynamicOn(source.Get, func(f *dropzone.State) {
					if f != nil {
						composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: f}})
					}
				})
			}, 640, 360)
			tt.Frame()
			if mode != "empty home" {
				files.Replace([]dropzone.Item{{ID: "home", Name: "draft.txt"}})
			}
			st.ReplaceDraft("main")
			id := st.EnqueueSubmission(composer.SubmitEvent{Text: "first", Attachments: []dropzone.ItemSummary{{ID: "edit", Name: "old.txt"}}}).ID
			next := st.EnqueueBlock("second", nil, nil)
			if !st.CheckoutBlock(id) {
				t.Fatal("checkout failed")
			}
			if mode == "switched" {
				source.Set(other)
			} else {
				source.Set(nil)
			}
			tt.Frame()
			replace := func() { files.Replace([]dropzone.Item{{ID: "edit", Name: "new.txt"}}) }
			rebind := func() {
				source.Set(files)
				tt.Frame()
				tt.Frame()
			}
			if mode == "edited after rebind" {
				rebind()
				replace()
				if !st.CancelCheckout() || !files.HasItem("home") {
					t.Fatal("normal edit prevented restore")
				}
				return
			}
			replace()
			rebind()
			for _, end := range []string{"commit", "cancel", "switch", "remove", "clear user", "clear"} {
				switch end {
				case "commit":
					st.CommitCheckout()
				case "cancel":
					st.CancelCheckout()
				case "switch":
					st.CheckoutBlock(next.ID)
				case "remove":
					st.RemoveBlock(id)
				case "clear user":
					st.ClearUserOrchestration()
				case "clear":
					st.ClearOrchestration()
				}
				got := files.Items()
				if st.CheckedOutBlockID() != id || !st.HasStashedDraft() || st.Text != "first" ||
					len(st.OrchestrationBlocks()) != 2 || len(got) != 1 || got[0].Name != "new.txt" {
					t.Fatalf("%s replaced the external selection or ended checkout: %v", end, got)
				}
				source.Set(nil)
				tt.Frame()
				rebind()
			}
		})
	}
}

func TestQueueSendIgnoresDisabledFiles(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	t.Cleanup(st.Close)
	st.ReplaceDraft("draft")
	var sent []composer.SubmitEvent
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Attachments: composer.AttachmentOptions{Enabled: prop.False, Files: files},
			OnSubmit:    func(ev composer.SubmitEvent) { sent = append(sent, ev) },
		})
	}, 810, 460, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	at := tt.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center()
	tt.Press(at, 0)
	files.Replace([]dropzone.Item{{ID: "external", Name: "other.txt"}})
	tt.Release(at)
	if len(sent) != 1 || sent[0].Text != "draft" || len(sent[0].Attachments) != 0 {
		t.Fatalf("sent=%v", sent)
	}
}
