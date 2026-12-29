package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func draftWithSelectedFile(t *testing.T) (*completionInputTest, *dropzone.State) {
	t.Helper()
	f := newCompletionInputTest(t)
	files := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "x", Name: "x.txt", Data: []byte("data")},
	})
	t.Cleanup(files.Close)
	f.opts.Attachments = composer.AttachmentOptions{
		Enabled:       prop.True,
		InlineAnchors: prop.True,
		Files:         files,
	}
	f.state.ReplaceDraft("hello")
	return f, files
}

func TestInputAfterFilePrune(t *testing.T) {
	f, files := draftWithSelectedFile(t)
	var edits []string
	f.opts.OnTextChange = func(v string) { edits = append(edits, v) }
	f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", -1, -1)
	f.remount()
	f.MustFocus("Message composer")

	files.Remove("x")
	f.Frame()
	f.Type("abc")
	f.Frame()
	f.Type("def")
	f.Frame()

	if f.state.Text != "helloabcdef" || len(edits) < 2 || edits[0] != "hello" || edits[len(edits)-1] != f.state.Text {
		t.Fatalf("draft=%q edits=%q", f.state.Text, edits)
	}
}

func TestSubmitRetainsSelectionAndUndo(t *testing.T) {
	f, _ := draftWithSelectedFile(t)
	var sent []string
	f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) }
	f.remount()
	f.MustFocus("Message composer")

	f.Key(0, ui.KeyHome)
	f.Type("extra")
	f.editor.SetTextSelection(1, 4)
	f.Key(ui.Cmd, ui.KeyEnter)
	f.Frame()

	a, z := f.state.TextSelection()
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()

	if len(sent) != 1 || sent[0] != "extrahello" || a != 1 || z != 4 || f.state.Text != "hello" {
		t.Fatalf("selection=%d..%d undo=%q", a, z, f.state.Text)
	}
}

func TestCollapseRespectsHostFocus(t *testing.T) {
	f := newCompletionInputTest(t)
	f.state.ReplaceDraft("hello")
	out := ui.NewSignal("")
	var focus func()

	f.opts.Footer = func() {
		field := ui.TextInput(out).Label("Outside")
		focus = func() { field.Focus() }
	}
	f.state.SetExpanded(true)
	f.opts.CollapseOnSubmit = true
	f.onSubmit = func(composer.SubmitEvent) { f.state.ClearDraft() }
	f.opts.OnExpandedChange = func(v bool) {
		if !v {
			focus()
		}
	}

	f.remount()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyEnter)
	f.Frame()
	f.Type("outside")

	if out.Peek() != "outside" {
		t.Fatalf("outside=%q draft=%q", out.Peek(), f.state.Text)
	}
}

func TestInputImmediatelyAfterSubmit(t *testing.T) {
	f, _ := draftWithSelectedFile(t)
	f.remount()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	f.batch(func() { f.Key(ui.Cmd, ui.KeyEnter) }, func() { f.Type("B") })
	if f.state.Text != "B" {
		t.Fatalf("draft=%q", f.state.Text)
	}
}

func TestClearEmptyAttachmentsKeepsUndo(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	f.MustFocus("Message composer")
	f.Type("one")
	f.Key(0, ui.KeyHome)
	f.Type("two")
	f.Key(ui.Cmd, ui.KeyA)
	f.state.ClearAttachments(files)
	f.Frame()
	a, z := f.state.TextSelection()
	f.Key(ui.Cmd, ui.KeyZ)
	if a != 0 || z != 6 || f.state.Text != "one" {
		t.Fatalf("selection=%d..%d undo=%q", a, z, f.state.Text)
	}
}

func TestDraftActionsRespectHostFocus(t *testing.T) {
	for _, op := range []string{"clear", "preview", "replace", "attachments"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := insertFileAndPaste(t, f)
			out := ui.NewSignal("")
			var focus func()
			f.opts.Footer = func() { field := ui.TextInput(out).Label("Outside"); focus = func() { field.Focus() } }
			enabled := ui.NewSignal(true)
			f.opts.Attachments.Enabled = enabled.Get
			if op == "preview" {
				f.opts.Attachments.OnAttachmentsChange = func() { enabled.Set(false); focus() }
			}
			f.remount()
			f.MustFocus("Message composer")
			if op == "preview" {
				click(t, f.Harness, "Preview pasted text (1 lines)")
				click(t, f.Harness, "Remove")
			} else {
				f.batch(func() {
					switch op {
					case "clear":
						f.state.ClearDraft()
					case "replace":
						f.state.ReplaceDraft("next")
					case "attachments":
						f.state.ClearAttachments(files)
					}
					focus()
				})
			}
			f.Frame()
			f.Type("outside")
			if out.Peek() != "outside" {
				t.Fatalf("outside=%q draft=%q", out.Peek(), f.state.Text)
			}
		})
	}
}
