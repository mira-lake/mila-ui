package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestRichDismissKeepsSavedUndo(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("abc")

	h := testkit.New(t, func() {
		markdowneditor.MarkdownEditor(&s, markdowneditor.Options{})
	})
	h.SetLocale("en")
	h.MustFocus("Markdown editor")

	h.Type("x")
	s.MarkSaved()
	if !s.CanUndo() {
		t.Fatal("missing original edit")
	}

	h.Key(ui.Cmd, ui.KeyA)
	h.Compose("pin", 3)
	h.Frame()

	if !s.Composing() {
		t.Fatal("no preedit")
	}

	s.Dismiss()
	h.Frame()

	if s.Composing() || s.Markdown() != "xabc" {
		t.Fatal(s.Markdown())
	}

	if s.CanRedo() {
		t.Fatal("dismissed replacement can be redone")
	}
	canUndo := s.CanUndo()
	h.MustFocus("Markdown editor")
	h.Key(ui.Cmd, ui.KeyZ)

	if got := s.Markdown(); !canUndo || got != "abc" {
		t.Fatalf("CanUndo=%t undo got %q", canUndo, got)
	}
	h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if s.Markdown() != "xabc" || s.CanRedo() {
		t.Fatal("redo reached the dismissed replacement")
	}
}
