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
