package markdowneditor_test

import (
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUntouchedMarkdownBlocks(t *testing.T) {
	for _, block := range []string{
		"| Mode | Width |\n| --- | --- |\n| Wide | >= 520 DIP |",
		"~~~go\nx\n~~~",
		"* one\n* two",
		"Title\n=====",
		"Use __bold__ and _italic_.",
		"[x][ref]\n\n[ref]: /url",
		"---",
	} {
		var s markdowneditor.State
		raw := "First\n\n" + block + "\n\nLast\n"
		s.SetMarkdown(raw)
		d := s.Document()
		d.InsertText("A")
		d.SetSelection(d.Text().Len(), d.Text().Len())
		d.InsertText("B")
		if want, got := "A"+strings.Replace(raw, "Last", "LastB", 1), s.Markdown(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestRichCaretAfterSourceChange(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("# First\n\nsecond")
	d := s.Document()
	d.SetSelection(12, 12)
	d.InsertText("!")
	s.SetMode(markdowneditor.ModeSource)
	s.SourceState().Select(2, 2)
	s.SourceState().Insert("XY")
	s.SetMode(markdowneditor.ModeRich)
	if a, b := s.Document().Selection(); a != 15 || b != 15 {
		t.Fatalf("selection %d..%d", a, b)
	}
}

func TestRichCaretVisibleAfterSourceChange(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown(strings.Repeat("line\n\n", 50) + "end")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{}, 900, 440)
	doc := s.Document()
	end := doc.Text().Len()
	doc.SetSelection(end, end)
	s.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	s.SourceState().Insert("xy")
	s.SetMode(markdowneditor.ModeRich)
	settleFrames(tt, 8)
	if _, ok := s.Document().CaretRect(); !ok {
		t.Fatal("restored caret outside the viewport")
	}
}

func TestInsertBeforeUntouchedTable(t *testing.T) {
	const table = "| Mode | Width |\n| --- | --- |\n| Wide | >= 520 DIP |"
	var s markdowneditor.State
	s.SetMarkdown("Text\n\n" + table)
	d := s.Document()
	d.SetSelection(4, 4)
	d.InsertText("\n")
	if got := s.Markdown(); got != d.Text().Markdown() || !strings.HasPrefix(got, "Text\n\n\n\n") {
		t.Fatalf("inserted paragraph: %q", got)
	}
	d.InsertText("New")
	if got := s.Markdown(); got != "Text\n\nNew\n\n"+table {
		t.Fatalf("filled paragraph: %q", got)
	}
}
