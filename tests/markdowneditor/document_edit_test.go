package markdowneditor_test

import (
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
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

func TestInsertBeforeUntouchedTable(t *testing.T) {
	const table = "| Mode | Width |\n| --- | --- |\n| Wide | >= 520 DIP |"
	var s markdowneditor.State
	s.SetMarkdown("Text\n\n" + table)
	d := s.Document()
	d.SetSelection(4, 4)
	d.InsertText("\n")
	if got := s.Markdown(); got != "Text\n\n\n\n"+table {
		t.Fatalf("inserted paragraph: %q", got)
	}
	d.InsertText("New")
	if got := s.Markdown(); got != "Text\n\nNew\n\n"+table {
		t.Fatalf("filled paragraph: %q", got)
	}
}
