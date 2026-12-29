package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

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
