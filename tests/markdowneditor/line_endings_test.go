package markdowneditor_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestRichLineEndings(t *testing.T) {
	for _, tc := range []struct{ name, original, after string }{
		{"lf", "first\nsecond\nthird\n", "first\nsecond\nthird\n"},
		{"lfBlocks", "first\n\nsecond\n\nthird\n", "first\n\nsecond\n\nthird\n"},
		{"crlf", "first\r\nsecond\r\nthird\r\n", "first\r\nsecond\r\nthird\r\n"},
		{"crlfBlocks", "first\r\n\r\nsecond\r\n\r\nthird\r\n", "first\r\n\r\nsecond\r\n\r\nthird\r\n"},
		{"mixed", "first\r\nsecond\nthird\r\n", "first\r\nsecond\nthird\r\n"},
		{"mixedBlocks", "first\r\n\r\nsecond\n\nthird\r\n", "first\r\n\r\nsecond\n\nthird\r\n"},
		{"tie", "first\r\nsecond\nthird", "first\nsecond\nthird"},
		{"majority", "first\nsecond\r\nthird\r\n", "first\r\nsecond\r\nthird\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMarkdown(tc.original)
			checkBaseline(t, &s, tc.original, false)
			s.Document().InsertText("prefix")
			want := "prefix" + tc.after
			checkBaseline(t, &s, want, true)
			s.MarkSavedAs(want)
			checkBaseline(t, &s, want, false)
			s.Undo()
			checkBaseline(t, &s, tc.original, true)
			s.Redo()
			checkBaseline(t, &s, want, false)
		})
	}
}

func TestRichInsertParagraphLineEndings(t *testing.T) {
	const header = "---\r\nname: sample\r\n---\r\n"
	const body = "first\n\nsecond\r\n\r\nthird\n"
	var s markdowneditor.State
	s.SetMarkdown(header + body)
	s.Document().InsertText("intro\n")
	checkBaseline(t, &s, header+"intro\r\n\r\n"+body, true)
}
