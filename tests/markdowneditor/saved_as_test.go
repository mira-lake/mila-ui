package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func checkBaseline(t *testing.T, s *markdowneditor.State, text string, dirty bool) {
	t.Helper()
	if got := s.Markdown(); got != text || s.Dirty() != dirty {
		t.Fatalf("Markdown=%q dirty=%t, want %q dirty=%t", got, s.Dirty(), text, dirty)
	}
	if s.Mode() == markdowneditor.ModeSource && s.SourceState().Buffer.Modified() != dirty {
		t.Fatalf("source Modified disagrees with Dirty for %q", text)
	}
}

func TestRestoredSourceBaseline(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeSource, markdowneditor.ModeRich} {
		t.Run(string(mode), func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(mode)
			s.RestoreDraft("A", "B")
			s.SetMode(markdowneditor.ModeSource)
			checkBaseline(t, &s, "B", true)
			if s.CanUndo() {
				t.Fatal("draft load added undo step")
			}
		})
	}
}

func TestDelayedSourceBaseline(t *testing.T) {
	var s markdowneditor.State
	s.SetMode(markdowneditor.ModeSource)
	s.SetMarkdown("A")
	s.SourceState().Insert("B")
	confirm := s.SaveConfirmation()
	s.Undo()
	confirm()
	checkBaseline(t, &s, "A", true)
	s.Redo()
	checkBaseline(t, &s, "BA", false)
}

func TestMarkSavedAsHistory(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeSource, markdowneditor.ModeRich} {
		t.Run(string(mode), func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(mode)
			s.RestoreDraft("A", "B")
			var changes int
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(string) { changes++ }}, 940, 500)
			focus(t, tt, "Draft")
			replace := func(text string) { tt.Key(ui.Cmd, ui.KeyA); tt.Type(text); tt.Frame() }
			replace("C")
			older := s.SaveConfirmation()
			tt.Key(ui.Cmd, ui.KeyA)
			client := tt.TextInputState().Client
			before := client.Selection()
			n := changes
			s.MarkSavedAs("B")
			older()
			tt.Frame()
			checkBaseline(t, &s, "C", true)
			if n != changes || !access(t, tt, "Draft").Focused || client.Selection() != before || !s.CanUndo() {
				t.Fatal("confirmation disturbed edit state")
			}
			s.Undo()
			checkBaseline(t, &s, "B", false)
			s.MarkSavedAs("B")
			s.Redo()
			checkBaseline(t, &s, "C", true)
			s.Undo()
			replace("A")
			checkBaseline(t, &s, "A", true)
		})
	}
}

func TestMarkSavedAsDuringComposition(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeSource, markdowneditor.ModeRich} {
		t.Run(string(mode), func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(mode)
			s.RestoreDraft("A", "B")
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
			focus(t, tt, "Draft")
			tt.Compose("ni", 2)
			tt.Frame()
			s.MarkSavedAs("B")
			tt.Frame()
			if !s.Composing() {
				t.Fatal("confirmation ended composition")
			}
			tt.Compose("", 0)
			tt.Frame()
			checkBaseline(t, &s, "B", false)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("A")
			tt.Frame()
			checkBaseline(t, &s, "A", true)
		})
	}
}

func TestMarkSavedAsRetainedSource(t *testing.T) {
	for _, saved := range []string{"B\r\nline\nend", "B\r\nline\r\nend"} {
		t.Run(saved, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(markdowneditor.ModeSource)
			s.RestoreDraft("A", saved)
			st := s.SourceState()
			st.Insert("C")
			buf := st.Buffer
			s.SetMode(markdowneditor.ModeRich)
			s.MarkSavedAs(saved)
			s.SetMode(markdowneditor.ModeSource)
			if buf != st.Buffer {
				t.Fatal("unchanged source was replaced")
			}
			s.Undo()
			checkBaseline(t, &s, saved, false)
			s.SetMode(markdowneditor.ModeRich)
			s.Document().InsertText("D")
			s.MarkSavedAs("B\nline\nend")
			if !buf.Modified() {
				t.Fatal("retained source ignored line endings")
			}
			s.SetMode(markdowneditor.ModeSource)
			if buf == st.Buffer || !st.Buffer.Modified() || !s.Dirty() {
				t.Fatal("rebuilt source lost baseline")
			}
		})
	}
}

func TestMarkSavedAsWithoutEditor(t *testing.T) {
	var s *markdowneditor.State
	s.MarkSavedAs("A")
	s = new(markdowneditor.State)
	var dirty bool
	testkit.New(t, func() { ui.Watch(s.Dirty, func(next, _ bool) { dirty = next }) })
	s.MarkSavedAs("B")
	if !dirty || s.SourceState().Buffer != nil {
		t.Fatal("missing dirty update or eager source load")
	}
	s.SetMarkdown("A")
	s.Document().InsertText("B")
	s.Undo()
	s.MarkSavedAs("B")
	if !dirty || !s.CanRedo() {
		t.Fatal("confirmation after undo lost dirty state or redo")
	}
}

func TestConfirmationAfterStateReuse(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("A")
	confirm := state.SaveConfirmation()
	state = markdowneditor.State{}
	state.SetMarkdown("B")
	confirm()
	if state.Dirty() {
		t.Fatal("a retired save changed the replacement baseline")
	}
}
