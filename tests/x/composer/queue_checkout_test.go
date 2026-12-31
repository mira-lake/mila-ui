package composer_test

import (
	"image/color"
	"reflect"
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
	f, tt := setupOrchestration(t, 760, 480, nil)
	st := f.state
	t.Cleanup(st.Close)
	add := func(name string) composer.TurnBlock {
		ref := composer.Reference{Trigger: composer.TriggerAttachment, Category: "file", ID: "doc", Token: "[doc]", RuneEnd: 5, Meta: map[string]string{"name": name}}
		return st.EnqueueBlock("[doc]", []composer.Reference{ref}, []composer.QueuedAttachment{{ID: "doc", Name: name}})
	}
	a, b := add("one"), add("two")
	if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
		t.Fatal("merge checkout failed")
	}
	tt.Frame()
	check := func(msg composer.QueuedMessage, included bool) {
		t.Helper()
		cards, refs := st.DraftAttachments(), st.References()
		if !reflect.DeepEqual(cards, msg.Attachments) || !reflect.DeepEqual(refs, msg.References) ||
			st.IsDraftAttachmentIncluded("doc") != included || refs[0].ID != cards[0].ID || refs[0].RuneStart != 0 || refs[0].RuneEnd != 5 {
			t.Fatalf("cards=%v refs=%v, want %+v included=%t", cards, refs, msg, included)
		}
	}
	check(a.Messages[0], true)
	st.ToggleDraftAttachmentIncluded("doc")
	tt.Frame()
	click(t, tt, "Next message")
	check(b.Messages[0], true)
	click(t, tt, "Previous message")
	check(a.Messages[0], false)
	if len(st.IncludedDraftAttachments()) != 0 || !st.RemoveDraftAttachment("doc") || len(st.DraftAttachments()) != 0 {
		t.Fatal("did not remove excluded card")
	}
	tt.Frame()
	click(t, tt, "Next message")
	check(b.Messages[0], true)
	if !st.CancelCheckout() {
		t.Fatal("cannot cancel")
	}
	want := []composer.QueuedMessage{a.Messages[0], b.Messages[0]}
	if got := st.OrchestrationBlocks()[0].Messages; !reflect.DeepEqual(got, want) {
		t.Fatalf("cancel changed queued payloads: %+v", got)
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
	if st.CheckoutBlock(b.ID) {
		t.Fatal("switched before the queued anchor was placed")
	}
	tt.Frame()
	tt.Frame()
	if !st.CheckoutBlock(b.ID) || len(st.OrchestrationBlocks()[0].Messages[0].References) != 1 {
		t.Fatal("switch did not save the first message with its anchor")
	}
	tt.Frame()
	tt.Frame()
	if st.Text != "second" || len(st.References()) != 0 || len(st.OrchestrationBlocks()[0].Messages[0].Attachments) != 1 {
		t.Fatalf("new text=%q, first=%v", st.Text, st.OrchestrationBlocks()[0])
	}
}

func TestQueueCheckoutMergedPayloads(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, nil)
	st := f.state
	t.Cleanup(st.Close)
	add := func(text string) composer.TurnBlock {
		return st.EnqueueSubmission(composer.SubmitEvent{Text: text,
			Attachments:    []dropzone.ItemSummary{{ID: "doc", Name: text + ".txt", Path: text + "/doc.txt"}},
			PastedSnippets: []composer.PastedSnippet{{ID: "paste", Text: text + "\nmore"}}})
	}
	a, b := add("first"), add("second")
	if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
		t.Fatal("cannot merge and checkout")
	}
	want := []composer.QueuedMessage{a.Messages[0], b.Messages[0]}
	for range 2 {
		tt.Frame()
		for i, msg := range want {
			if i > 0 {
				click(t, tt, "Next message")
			}
			cards, pastes := st.DraftAttachments(), st.PastedSnippets()
			if st.Text != msg.Text || len(cards) != 1 || cards[0].ID != "doc" || len(pastes) != 1 ||
				pastes[0].ID != "paste" || pastes[0].Text != msg.Text+"\nmore" {
				t.Fatalf("message %d: text=%q cards=%v pastes=%v", i, st.Text, cards, pastes)
			}
			file, ok := cards[0].FileSummary()
			if !ok || file.ID != cards[0].ID || file.Name != msg.Text+".txt" || file.Path != msg.Text+"/doc.txt" {
				t.Fatalf("message %d file = %+v", i, file)
			}
		}
		if !st.CommitCheckout() {
			t.Fatal("cannot save merged checkout")
		}
		if got, ok := st.NextDispatchableBlock(); !ok || !reflect.DeepEqual(got.Messages, want) {
			t.Fatalf("dispatch changed files or pastes: %+v", got)
		}
		if !st.CheckoutBlock(a.ID) {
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
			for _, end := range []string{"commit", "switch", "remove", "clear user", "clear"} {
				switch end {
				case "commit":
					st.CommitCheckout()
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
			if !st.CancelCheckout() || st.Text != "main" || files.Len() != 1 || files.Items()[0].Name != "new.txt" {
				t.Fatalf("cancel lost host selection: %v", files.Summaries())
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

func TestCheckoutClosedSource(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	st := &f.state
	st.ReplaceDraft("home")
	id := st.EnqueueSubmission(composer.SubmitEvent{Attachments: []dropzone.ItemSummary{{ID: "only", Name: "only.txt"}}}).ID
	if !st.CheckoutBlock(id) || !files.HasItem("only") {
		t.Fatal("missing checkout file")
	}
	files.Close()
	if st.CommitCheckout() {
		t.Fatal("committed a closed selection")
	}
	if !st.CancelCheckout() || st.Text != "home" {
		t.Fatal("failed to restore draft")
	}
	if block, ok := st.NextDispatchableBlock(); !ok || block.ID != id || len(block.Messages[0].Attachments) != 1 {
		t.Fatal("lost queued file")
	}
}

func TestCheckoutDetachedDraft(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	defer files.Close()
	st := composer.NewState()
	defer st.Close()
	show := ui.NewSignal(true)
	tt := testkit.NewDeferred(t, func() {
		ui.Show(show.Get, func() {
			composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files}})
		})
	}, 640, 360)
	tt.Frame()
	show.Set(false)
	tt.Frame()
	id := st.EnqueueBlock("queued", nil, nil).ID
	if st.CheckoutBlock(id) {
		t.Fatal("checked out without the draft file source")
	}
	show.Set(true)
	tt.Frame()
	if !st.CheckoutBlock(id) || !st.CancelCheckout() || !files.HasItem("x") {
		t.Fatal("failed to restore after remount")
	}
}

func TestCheckoutFileAnchorOwnership(t *testing.T) {
	for _, mode := range []string{"temporary", "replace"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := mountAttachmentFiles(t, f)
			st := &f.state
			id := st.EnqueueSubmission(composer.SubmitEvent{Text: "edit", Attachments: []dropzone.ItemSummary{{ID: "x", Name: "x.txt"}}}).ID
			if !st.CheckoutBlock(id) {
				t.Fatal("checkout")
			}
			st.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
			f.Frame()
			if mode == "temporary" {
				other := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "other.txt"}})
				defer other.Close()
				f.opts.Attachments.Files = other
				f.remount()
				f.opts.Attachments.Files = files
				f.remount()
				if len(st.References()) != 1 || !files.HasItem("x") || !other.HasItem("x") {
					t.Fatalf("foreign selection changed %q", st.Text)
				}
			} else {
				f.batch(func() {
					files.Replace([]dropzone.Item{{ID: "x", Name: "new.txt"}})
					if !st.CommitCheckout() {
						t.Fatal("commit failed")
					}
				})
				b, ok := st.NextDispatchableBlock()
				if !ok || b.Messages[0].Text != "edit" || len(b.Messages[0].References) != 0 {
					t.Fatalf("old file anchor survived replacement: %+v", b)
				}
			}
		})
	}
}

func TestCheckoutOwnerRetirement(t *testing.T) {
	for _, mode := range []string{"remount", "disabled", "unmounted", "replacement", "remove", "clear", "clear user"} {
		t.Run(mode, func(t *testing.T) {
			st := composer.NewState()
			defer st.Close()
			a, b := dropzone.NewState(), dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "host.txt"}})
			defer a.Close()
			defer b.Close()
			source := ui.NewSignal(a)
			enabled := ui.NewSignal(true)
			h := testkit.NewDeferred(t, func() {
				ui.DynamicOn(source.Get, func(files *dropzone.State) {
					if files != nil {
						composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Enabled: enabled.Get}})
					}
				})
			}, 640, 360)
			h.Frame()
			st.ReplaceDraft("home")
			id := st.EnqueueSubmission(composer.SubmitEvent{Attachments: []dropzone.ItemSummary{{ID: "x", Name: "old.txt"}}}).ID
			if !st.CheckoutBlock(id) {
				t.Fatal("checkout failed")
			}
			h.Frame()
			if mode == "disabled" {
				enabled.Set(false)
			} else {
				source.Set(nil)
			}
			h.Frame()
			a.Close()
			switch mode {
			case "remount":
				source.Set(a)
			case "replacement":
				source.Set(b)
			}
			h.Frame()
			if st.CommitCheckout() {
				t.Fatal("saved closed selection")
			}
			switch mode {
			case "remove":
				st.RemoveBlock(id)
			case "clear":
				st.ClearOrchestration()
			case "clear user":
				st.ClearUserOrchestration()
			default:
				st.CancelCheckout()
			}
			if st.HasActiveCheckout() || st.Text != "home" || !b.HasItem("x") {
				t.Fatalf("failed to restore home: %q, host files %v", st.Text, b.Summaries())
			}
			enabled.Set(true)
			source.Set(b)
			h.Frame()
			id = st.EnqueueBlock("next", nil, nil).ID
			if !st.CheckoutBlock(id) || !st.CommitCheckout() || !b.HasItem("x") {
				t.Fatal("new checkout blocked after previous owner closed")
			}
		})
	}
}

func TestFileReplacementBeforeFirstFrame(t *testing.T) {
	for _, mode := range []string{"slot", "checkout"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			st := &f.state
			files := mountAttachmentFiles(t, f)
			files.Replace([]dropzone.Item{{ID: "x", Name: "old.txt"}})
			st.ReplaceDraft("body")
			st.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
			f.Frame()
			id := st.EnqueueSubmission(composer.SubmitEvent{Text: st.Text, References: st.References(), Attachments: files.Summaries()}).ID
			f.batch(func() {
				if mode == "checkout" {
					if !st.CheckoutBlock(id) {
						t.Fatal("checkout failed")
					}
				} else if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) {
					t.Fatal("switch failed")
				}
				if len(st.References()) != 1 {
					t.Fatal("missing restored anchor")
				}
				files.Replace([]dropzone.Item{{ID: "x", Name: "new.txt"}})
				if mode == "checkout" {
					if !st.CommitCheckout() {
						t.Fatal("commit failed")
					}
				} else if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) {
					t.Fatal("second switch failed")
				}
			})
			if mode == "checkout" {
				block, ok := st.NextDispatchableBlock()
				if !ok || block.Messages[0].Text != "body" || len(block.Messages[0].References) != 0 {
					t.Fatalf("stale queued anchor: %+v", block)
				}
			} else if st.Text != "body" || len(st.References()) != 0 {
				t.Fatalf("stale slot anchor %q", st.Text)
			}
		})
	}
}
