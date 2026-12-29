package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAttachmentAdmission(t *testing.T) {
	for _, op := range []string{"enable", "show", "slot", "remount slot", "enable replace", "replace", "queue", "reuse"} {
		t.Run(op, func(t *testing.T) {
			f, files := draftWithSelectedFile(t)
			shown := ui.NewSignal(op != "enable" && op != "show" && op != "enable replace")
			f.opts.Attachments.Enabled = shown.Get
			removed := 0
			f.opts.Attachments.Dropzone.OnRemove = func(dropzone.Item) { removed++ }
			id := "x"
			queue := func() { f.state.QueueAttachmentAnchor(id, "file", "note.txt") }
			f.opts.DraftBox.OnSlotChange = func(i int) {
				if i == 1 {
					queue()
				}
			}
			f.remount()
			f.MustFocus("Message composer")
			replace := func() { files.Replace([]dropzone.Item{{ID: id, Name: "note.txt"}}) }
			insert := func() { f.state.InsertAttachmentAnchor(id, "file", "note.txt", "[N]", "", -1, -1) }

			switch op {
			case "show":
				replace()
				f.batch(func() { shown.Set(true); ui.Flush(); queue() })
			case "enable":
				f.batch(func() { shown.Set(true); queue() })
			case "enable replace":
				f.batch(func() { shown.Set(true); replace(); queue() })
			case "slot", "remount slot":
				id = "b"
				f.state.SelectDraftSlot(1)
				f.state.ReplaceDraft("other")
				replace()
				f.Frame()
				f.state.SelectDraftSlot(0)
				if op == "remount slot" {
					f.remount()
				}
				f.Frame()
				f.MustFocus("Message composer")
				f.Key(ui.Alt, ui.KeyDown)
			case "reuse":
				f.batch(func() { replace(); insert() })
			default:
				id = "n"
				replace()
				if op == "queue" {
					queue()
				} else {
					insert()
				}
			}
			f.Frame()
			f.Frame()
			if len(f.state.References()) != 1 {
				t.Fatalf("missing label %q", f.state.Text)
			}
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyZ)
			f.Frame()
			if !files.HasItem(id) || len(f.state.References()) != 0 || removed != 0 {
				t.Fatalf("undo %q files=%v removed=%d", f.state.Text, files.Summaries(), removed)
			}
		})
	}
}

func TestReplaceAfterSubmission(t *testing.T) {
	for _, op := range []string{"sync", "async", "plain"} {
		t.Run(op, func(t *testing.T) {
			f, files := draftWithSelectedFile(t)
			if op == "plain" {
				files.Clear()
			}
			clear := func() { files.Clear(); f.state.ReplaceDraft("next") }
			var sent []string
			f.onSubmit = func(e composer.SubmitEvent) {
				sent = append(sent, e.Text)
				if op != "async" {
					clear()
				}
			}
			f.remount()
			f.MustFocus("Message composer")
			f.Type("!")
			f.Key(0, ui.KeyHome)
			f.Type("draft ")
			f.Key(ui.Cmd, ui.KeyEnter)
			f.Frame()
			if op == "async" {
				clear()
				f.Frame()
			}
			f.Key(ui.Cmd, ui.KeyZ)
			f.Frame()
			if len(sent) != 1 || sent[0] != "draft hello!" || f.state.Text != "next" {
				t.Fatalf("sent=%q undo=%q", sent, f.state.Text)
			}
		})
	}
}

func TestClearKeepsMentionHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	f.state.ReplaceDraftWithReferences("@x", []composer.Reference{{ID: "x", Token: "@x", RuneEnd: 2, Trigger: composer.TriggerMention}})
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyEnd)
	f.Type(" prose")
	f.Frame()
	f.state.ClearAttachments(nil)
	f.Frame()
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if f.state.Text != "@x" || len(f.state.References()) != 1 {
		t.Fatalf("undo=%q", f.state.Text)
	}
}

func TestQueuedLabelReplacementKeepsSelectedFiles(t *testing.T) {
	f, files := draftWithSelectedFile(t)
	f.remount()
	files.Replace([]dropzone.Item{{ID: "x", Name: "first.txt"}, {ID: "y", Name: "second.txt"}})
	f.Frame()
	f.state.InsertAttachmentAnchor("x", "file", "first.txt", "[X]", "", 0, 5)
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	f.state.QueueAttachmentAnchor("y", "file", "second.txt")
	f.Frame()
	f.Frame()
	for _, id := range []string{"y", "x", "y"} {
		if files.Len() != 2 || len(f.state.References()) != 1 || f.state.References()[0].ID != id {
			t.Fatalf("want %s, got %q with files %v", id, f.state.Text, files.Summaries())
		}
		if id == "x" {
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		} else {
			f.Key(ui.Cmd, ui.KeyZ)
		}
		f.Frame()
	}
}
