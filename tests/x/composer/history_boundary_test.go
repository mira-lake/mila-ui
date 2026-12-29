package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestMaterialDoubleClick(t *testing.T) {
	f := newCompletionInputTest(t)
	files := insertFileAndPaste(t, f)
	status := ui.NewSignal(composer.StatusIdle)
	f.opts.Status = status.Get
	sent, stopped := 0, 0
	f.opts.OnStop = func() { stopped++ }
	f.onSubmit = func(composer.SubmitEvent) {
		sent++
		f.state.ClearDraft()
		files.Clear()
		status.Set(composer.StatusStreaming)
	}
	f.remount()
	p := f.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center()
	f.ClickAt(p)
	f.ClickAt(p)
	if sent != 1 || stopped != 0 || !f.Focused("Message composer") {
		t.Fatalf("sent=%d stopped=%d focused=%v", sent, stopped, f.Focused("Message composer"))
	}
}

func TestDraftHistoryBoundaries(t *testing.T) {
	for _, op := range []string{"clear attachments", "clear plain", "replace", "replace refs", "replace plain", "clear external"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := mountAttachmentFiles(t, f)
			if !strings.HasSuffix(op, "plain") {
				populateFileAndPaste(t, f, files)
				f.Frame()
			}
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			f.Type("one")
			f.Key(0, ui.KeyHome)
			f.Type("two")
			want := ""
			switch op {
			case "clear attachments":
				f.Key(ui.Cmd, ui.KeyA)
				f.Key(ui.Cmd, ui.KeyX)
				f.state.ClearAttachments(files)
			case "clear external":
				files.Clear()
				f.Frame()
				f.state.ClearDraft()
			case "clear plain":
				f.state.ClearDraft()
			case "replace refs":
				f.state.ReplaceDraftWithReferences("new", nil)
				want = "new"
			case "replace":
				f.state.ReplaceDraft("new")
				want = "new"
			case "replace plain":
				f.state.ReplaceDraft("new")
				want = "one"
			}
			f.Frame()
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyZ)
			if f.state.Text != want || len(f.state.References()) != 0 || op == "clear attachments" && len(f.state.PastedSnippets()) != 0 {
				t.Fatalf("undo %q, want %q", f.state.Text, want)
			}
		})
	}
}

func TestCheckoutHiddenAnchor(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	st := &f.state
	id := st.EnqueueSubmission(composer.SubmitEvent{Text: "edit", Attachments: []dropzone.ItemSummary{{ID: "x", Name: "x.txt"}}}).ID
	if !st.CheckoutBlock(id) {
		t.Fatal("checkout")
	}
	st.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
	f.Frame()
	f.opts.Attachments.Enabled = prop.False
	f.remount()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyEnter)
	b, ok := st.NextDispatchableBlock()
	if st.HasActiveCheckout() || !ok || len(b.Messages[0].References) != 1 || len(b.Messages[0].Attachments) != 1 {
		t.Fatalf("checkout not committed: %+v", b)
	}
}

func TestPrunedFileHistory(t *testing.T) {
	for _, op := range []string{"undo", "replace", "submit", "remove"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := mountAttachmentFiles(t, f)
			files.Replace([]dropzone.Item{{ID: "x", Name: "x.txt"}})
			f.state.ReplaceDraftWithReferences("[X] message", []composer.Reference{{ID: "x", Trigger: composer.TriggerAttachment, Category: "file", Token: "[X]", RuneEnd: 3}})
			f.Frame()
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			f.Type(" note")
			if op == "remove" {
				files.Remove("x")
			} else {
				files.Clear()
			}
			f.Frame()
			if strings.Contains(f.state.Text, "[X]") {
				t.Fatalf("setup %q", f.state.Text)
			}
			switch op {
			case "replace":
				f.state.ReplaceDraft("next")
			case "submit":
				f.Key(ui.Cmd, ui.KeyEnter)
			}
			f.Frame()
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyZ)
			if strings.Contains(f.state.Text, "[X]") || op == "replace" && f.state.Text != "next" {
				t.Fatalf("stale text after undo: %q", f.state.Text)
			}
		})
	}
}
