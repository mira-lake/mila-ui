package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestHiddenRemovalAfterRemount(t *testing.T) {
	f, _ := draftWithSelectedFile(t)
	enabled := ui.NewSignal(true)
	f.opts.Attachments.Enabled = enabled.Get
	f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", -1, -1)

	var calls []string
	f.opts.OnTextChange = func(text string) { calls = append(calls, "old:"+text) }
	f.opts.Attachments.OnAttachmentsChange = func() {
		calls = append(calls, "attachments")
		f.opts.OnTextChange = func(text string) { calls = append(calls, "new:"+text) }
		f.structID.Set(f.structID.Peek() + 1)
		ui.Flush()
	}
	var submitted []composer.SubmitEvent
	f.onSubmit = func(ev composer.SubmitEvent) { submitted = append(submitted, ev) }

	f.remount()
	enabled.Set(false)
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	f.Type("z")
	f.Frame()

	if len(calls) != 2 || calls[0] != "attachments" || calls[1] != "new:z" {
		t.Fatalf("calls=%q", calls)
	}
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(submitted) != 1 || submitted[0].Text != "z" || len(submitted[0].References) != 0 {
		t.Fatalf("submitted=%+v", submitted)
	}
}

func TestPasteUndoAfterRemount(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	var calls []string
	armed := false
	f.opts.OnTextChange = func(v string) { calls = append(calls, "old:"+v) }
	f.opts.Attachments.OnAttachmentsChange = func() {
		if armed {
			armed = false
			f.opts.OnTextChange = func(v string) { calls = append(calls, "new:"+v) }
			calls = append(calls, "attachments")
			f.structID.Set(f.structID.Peek() + 1)
			ui.Flush()
		}
	}
	f.remount()
	f.MustFocus("Message composer")
	f.Type("hello")
	f.SetClipboard(strings.Repeat("log\n", 12))
	f.Key(ui.Cmd, ui.KeyV)
	f.Frame()
	if len(f.state.PastedSnippets()) != 1 {
		t.Fatal("paste")
	}
	calls = nil
	armed = true
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if f.state.Text != "hello" || len(calls) != 2 || calls[0] != "attachments" || calls[1] != "new:"+f.state.Text {
		t.Fatalf("calls=%q text=%q", calls, f.state.Text)
	}
}
