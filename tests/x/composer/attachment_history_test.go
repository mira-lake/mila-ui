package composer_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestMaterialHistory(t *testing.T) {
	for _, op := range []string{"expand", "remove", "cut", "replace source", "submit"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := insertFileAndPaste(t, f)
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			f.Type(" final")
			f.Frame()
			before := f.state.Text
			paste := f.state.PastedSnippets()[0]
			switch op {
			case "expand", "submit":
				click(t, f.Harness, "Preview pasted text (1 lines)")
				click(t, f.Harness, "Restore to editor")
			case "cut":
				f.Key(ui.Cmd, ui.KeyA)
				f.Key(ui.Cmd, ui.KeyX)
			default:
				click(t, f.Harness, "Remove notes.txt")
				if op == "replace source" {
					files.Replace([]dropzone.Item{{ID: "file", Name: "new.txt"}})
				}
			}
			f.Frame()
			after := f.state.Text
			if after == before {
				t.Fatal("edit did not run")
			}
			if op != "remove" {
				click(t, f.Harness, "Message composer")
			}
			f.Key(ui.Cmd, ui.KeyZ)
			f.Frame()
			if op == "replace source" {
				if strings.Contains(f.state.Text, "[File]") || files.Len() != 1 || files.Items()[0].Name != "new.txt" || len(f.state.PastedSnippets()) != 1 {
					t.Fatalf("stale file restored: %q %+v", f.state.Text, files.Items())
				}
				return
			}
			if op == "submit" {
				var sent composer.SubmitEvent
				f.onSubmit = func(ev composer.SubmitEvent) { sent = ev }
				f.Key(ui.Cmd, ui.KeyEnter)
				if len(sent.PastedSnippets) != 1 || sent.Text != before || len(sent.References) != 2 {
					t.Fatalf("submitted %q with %d snippets", sent.Text, len(sent.PastedSnippets))
				}
				return
			}
			data, ok := files.ItemData("file")
			if f.state.Text != before || len(f.state.References()) != 2 || !ok || string(data) != "file contents" || len(f.state.PastedSnippets()) != 1 || f.state.PastedSnippets()[0] != paste {
				t.Fatalf("undo %q files %d snippets %d refs %d, want %q", f.state.Text, files.Len(), len(f.state.PastedSnippets()), len(f.state.References()), before)
			}
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			f.Frame()
			if f.state.Text != after || files.HasItem("file") != (op == "expand") || (len(f.state.PastedSnippets()) == 1) != (op == "remove") {
				t.Fatalf("redo %q files %d snippets %d", f.state.Text, files.Len(), len(f.state.PastedSnippets()))
			}
		})
	}
}

func TestCollapsedPasteStep(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	click(t, f.Harness, "Message composer")
	f.Type("before")
	f.SetClipboard(strings.Repeat("log\n", 12))
	f.Key(ui.Cmd, ui.KeyV)
	f.Frame()
	after := f.state.Text
	if len(f.state.PastedSnippets()) != 1 {
		t.Fatal("paste did not collapse")
	}
	f.Key(ui.Cmd, ui.KeyZ)
	if f.state.Text != "before" || len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("undo paste: %q", f.state.Text)
	}
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if f.state.Text != after || len(f.state.PastedSnippets()) != 1 || len(f.state.References()) != 1 {
		t.Fatalf("redo paste: %q", f.state.Text)
	}
}

func TestUploadHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	var attempts []dropzone.UploadAttempt
	changes := 0
	f.opts.Attachments.Dropzone.OnUpload = func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempts = append(attempts, a); return nil }
	f.opts.Attachments.OnAttachmentsChange = func() { changes++ }
	f.remount()
	rows := files.AddCandidates([]dropzone.Candidate{{Name: "one.txt", Data: []byte("one")}, {Name: "two.txt", Data: []byte("two")}})
	epoch := files.Epoch()
	f.state.InsertAttachmentAnchor(rows[0].ID, "file", "one.txt", "[File]", "File", 0, 0)
	f.Frame()
	click(t, f.Harness, "Remove one.txt")
	click(t, f.Harness, "Message composer")
	changes = 0
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if changes != 1 || files.Epoch() != epoch || files.Len() != 2 || files.Items()[0].ID != rows[0].ID || len(attempts) != 3 || attempts[0].Active() || !attempts[1].Active() || !attempts[2].Active() {
		t.Fatalf("restored rows=%v attempts=%d changes=%d", files.Summaries(), len(attempts), changes)
	}
	attempts[2].Complete()
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	f.Key(ui.Cmd, ui.KeyZ)
	if files.Len() != 2 || files.Items()[0].Status != dropzone.StatusUploaded || len(attempts) != 3 {
		t.Fatalf("completed upload lost: %+v", files.Summaries())
	}
}

func TestImageHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	png := makeTestPNG(t, 8, 8, color.RGBA{R: 180, A: 255})
	row, ok := files.AddPNGBytes("view.png", png)
	if !ok || row.Thumbnail == nil {
		t.Fatal("missing image")
	}
	f.state.InsertAttachmentAnchor(row.ID, "image", row.Name, "[View]", "View", 0, 0)
	f.Frame()
	click(t, f.Harness, "Remove view.png")
	if files.OwnedThumbnailCount() != 0 {
		t.Fatal("removed preview still owned")
	}
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	files.FlushAsync()
	rows := files.Summaries()
	if len(rows) != 1 || rows[0].Thumbnail == nil || rows[0].Thumbnail == row.Thumbnail || files.OwnedThumbnailCount() != 1 {
		t.Fatalf("missing fresh preview: %+v", rows)
	}
}

func TestUnbackedAnchorCannotSubmit(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	f.onSubmit = func(composer.SubmitEvent) { t.Fatal("sent an unbacked reference") }
	f.state.InsertAttachmentAnchor("absent", "paste", "missing", "[Missing]", "Missing", 0, 0)
	f.Frame()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyEnter)
}

func TestClearRetiresNativeAttachmentHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	insertFileAndPaste(t, f)
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyEnd)
	f.Type(" note")
	click(t, f.Harness, "Remove notes.txt")
	f.state.ClearDraft()
	f.Frame()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyZ)
	if f.state.Text != "" {
		t.Fatalf("cleared material leaked into next draft: %q", f.state.Text)
	}
}

func TestSubmitKeepsWholeHistorySteps(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt", Data: []byte("X")}})
	t.Cleanup(files.Close)
	st := composer.NewState()
	st.ReplaceDraftWithReferences("old [X]", []composer.Reference{{ID: "x", Trigger: composer.TriggerAttachment, Category: "file", Token: "[X]", RuneStart: 4, RuneEnd: 7}})
	var sent string
	h := attachHarness(t, st, composer.Options{
		Attachments: composer.AttachmentOptions{Files: files},
		OnSubmit:    func(e composer.SubmitEvent) { sent = e.Text },
		OnTextChange: func(v string) {
			if v == "old " {
				t.Error("published a partial undo")
			}
		},
	})
	h.MustFocus("Message composer")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("N")
	h.Key(ui.Cmd, ui.KeyEnter)
	h.Frame()
	h.Key(ui.Cmd, ui.KeyZ)
	h.Frame()
	undo, n := st.Text, files.Len()
	h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	h.Frame()
	if sent != "N" || undo != "old [X]" || n != 1 || st.Text != "N" || files.Len() != 0 {
		t.Fatalf("sent=%q undo=%q files=%d redo=%q", sent, undo, n, st.Text)
	}
}

func TestLinkedCardHistory(t *testing.T) {
	st := composer.NewState()
	st.ReplaceDraftWithReferences("#model body", []composer.Reference{{ID: "m", Trigger: composer.TriggerEntity, Token: "#model", RuneEnd: 6}})
	card := st.AddDraftAttachment(composer.QueuedAttachment{ID: "m", Kind: "ref", Name: "#model", Subtitle: "detail"})
	var sent composer.SubmitEvent
	h := attachHarness(t, st, composer.Options{OnSubmit: func(e composer.SubmitEvent) { sent = e }})
	h.MustClick("Remove #model")
	h.MustFocus("Message composer")
	for range 2 {
		if st.Text != "body" || len(st.DraftAttachments()) != 0 {
			t.Fatal("incomplete removal")
		}
		h.Key(ui.Cmd, ui.KeyZ)
		if cards := st.DraftAttachments(); len(cards) != 1 || cards[0] != card {
			t.Fatalf("undo %q with cards %v", st.Text, cards)
		}
		h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	}
	h.Key(ui.Cmd, ui.KeyZ)
	h.Key(ui.Cmd, ui.KeyEnter)
	if sent.Text != "#model body" || len(sent.References) != 1 || len(sent.DraftAttachments) != 1 || sent.DraftAttachments[0] != card {
		t.Fatalf("submission %+v", sent)
	}
}

func TestUndoUploadAcrossChange(t *testing.T) {
	for _, op := range []string{"late", "stash"} {
		t.Run(op, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			st := composer.NewState()
			var attempts []dropzone.UploadAttempt
			var stash uint64
			var armed bool
			o := dropzone.Options{
				OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempts = append(attempts, a); return nil },
				OnChange: func(rows []dropzone.ItemSummary) {
					if !armed || len(rows) == 0 {
						return
					}
					armed = false
					if op == "stash" {
						stash = files.StashSelection()
					} else if attempts[0].Complete() {
						t.Error("removed attempt revived")
					}
				},
			}
			h := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Dropzone: o}})
			row := files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Data: []byte("a")}})[0]
			st.InsertAttachmentAnchor(row.ID, "file", row.Name, "[A]", "", -1, -1)
			h.Frame()
			h.MustClick("Remove a.txt")
			h.MustFocus("Message composer")
			if len(attempts) != 1 || attempts[0].Active() || files.Len() != 0 {
				t.Fatal("remove")
			}
			armed = true
			h.Key(ui.Cmd, ui.KeyZ)
			h.Frame()
			if op == "stash" && !files.RestoreSelection(stash) {
				t.Fatal("restore")
			}
			if armed || len(attempts) != 2 || attempts[0].Active() || !attempts[1].Active() {
				t.Fatalf("uploads=%d stash=%d", len(attempts), stash)
			}
		})
	}
}

func TestTextUndoAfterFileEdit(t *testing.T) {
	for _, op := range []string{"reject", "replace"} {
		t.Run(op, func(t *testing.T) {
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt", Data: []byte("x")}})
			t.Cleanup(files.Close)
			st := composer.NewState()
			st.ReplaceDraftWithReferences("old [X]", []composer.Reference{{ID: "x", Trigger: composer.TriggerAttachment, Category: "file", Token: "[X]", RuneStart: 4, RuneEnd: 7}})
			sent := false
			h := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files}, OnSubmit: func(composer.SubmitEvent) { sent = true }})
			h.MustClick("Remove x.txt")
			h.MustFocus("Message composer")
			before := st.Text
			h.Type("more")
			h.Frame()
			if files.Len() != 0 || st.Text == before {
				t.Fatal("missing edit")
			}
			if op == "reject" {
				h.Key(ui.Cmd, ui.KeyEnter)
				if !sent {
					t.Fatal("no submission")
				}
			} else {
				files.Replace(nil)
			}
			h.Frame()
			h.Key(ui.Cmd, ui.KeyZ)
			h.Frame()
			if st.Text != before {
				t.Fatalf("undo=%q want=%q", st.Text, before)
			}
		})
	}
}

func TestLinkedCardAfterChange(t *testing.T) {
	for _, op := range []string{"clear", "clear cards", "redo"} {
		t.Run(op, func(t *testing.T) {
			st := composer.NewState()
			st.ReplaceDraftWithReferences("#model body", []composer.Reference{{ID: "m", Trigger: composer.TriggerEntity, Token: "#model", RuneEnd: 6}})
			if op == "redo" {
				st.AddDraftAttachment(composer.QueuedAttachment{ID: "a", Name: "first"})
			}
			st.AddDraftAttachment(composer.QueuedAttachment{ID: "m", Kind: "ref", Name: "#model"})
			if op == "redo" {
				st.AddDraftAttachment(composer.QueuedAttachment{ID: "c", Name: "last"})
			}
			h := attachHarness(t, st, composer.Options{})
			h.MustClick("Remove #model")
			h.MustFocus("Message composer")
			switch op {
			case "clear":
				st.ClearAttachments(nil)
			case "clear cards":
				st.ClearDraftAttachments()
			case "redo":
				h.Key(ui.Cmd, ui.KeyZ)
				st.ToggleDraftAttachmentIncluded("m")
				st.RemoveDraftAttachment("a")
				h.Frame()
				h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				if len(st.DraftAttachments()) != 1 {
					t.Fatal("missing redo")
				}
			}
			h.Frame()
			h.Key(ui.Cmd, ui.KeyZ)
			cards := st.DraftAttachments()
			if op == "redo" {
				if len(cards) != 2 || cards[0].ID != "m" || st.IsDraftAttachmentIncluded("m") {
					t.Fatalf("cards=%v included=%v", cards, st.IsDraftAttachmentIncluded("m"))
				}
			} else if len(cards) != 0 {
				t.Fatalf("restored cleared cards %v", cards)
			}
		})
	}
}

func TestImageAnchorInteriorDeletion(t *testing.T) {
	for name, key := range map[string]ui.Key{"backspace": ui.KeyBackspace, "delete": ui.KeyDelete} {
		t.Run(name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := mountAttachmentFiles(t, f)
			png := makeTestPNG(t, 8, 8, color.RGBA{R: 180, A: 255})
			row, ok := files.AddPNGBytes("view.png", png)
			if !ok {
				t.Fatal("missing image")
			}
			f.state.InsertAttachmentAnchor(row.ID, "image", row.Name, "[截图1]", "截图1", 0, 0)
			f.Frame()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			f.Key(0, ui.KeyLeft)
			f.Key(0, ui.KeyLeft)
			before := f.state.Text
			f.Compose("ni", 2)
			f.Key(0, ui.KeyBackspace)
			f.Compose("n", 1)
			f.Key(0, ui.KeyEnter)
			if !f.editor.Composing() || f.state.Text != before || files.Len() != 1 {
				t.Fatal("preedit keys changed the draft")
			}
			f.Compose("", 0)
			f.Key(0, key)
			a, b := f.editor.TextSelection()
			if a == b || f.state.Text != before || files.Len() != 1 {
				t.Fatalf("first key left %q, selection %d..%d and %d images", f.state.Text, a, b, files.Len())
			}
			f.Key(0, key)
			if strings.TrimSpace(f.state.Text) != "" || files.Len() != 0 {
				t.Fatalf("confirmed deletion left %q and %d images", f.state.Text, files.Len())
			}
			f.Key(ui.Cmd, ui.KeyZ)
			f.Frame()
			data, ok := files.ItemData(row.ID)
			refs := f.state.References()
			if !ok || string(data) != string(png) || f.state.Text != before || len(refs) != 1 || refs[0].ID != row.ID {
				t.Fatalf("undo restored %q refs=%v image=%t", f.state.Text, refs, ok)
			}
			if a, b := f.state.TextSelection(); a != b {
				t.Errorf("restored anchor still selected %d..%d", a, b)
			}
			f.Type("!")
			if files.Len() != 1 || !strings.Contains(f.state.Text, before) {
				t.Errorf("typing replaced restored image: %q", f.state.Text)
			}
			click(t, f.Harness, "Remove view.png")
			if files.Len() != 0 || !f.editor.Focused() {
				t.Errorf("remove after undo left %d images, focused %v", files.Len(), f.editor.Focused())
			}
		})
	}
}
