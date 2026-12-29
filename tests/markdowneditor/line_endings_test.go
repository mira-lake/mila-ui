package markdowneditor_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestDuplicateLineKeepsEnding(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("one\nsame\r\nend\n")
	doc := state.Document()
	doc.SetSelection(0, 3)
	doc.InsertText("same")
	doc.SetSelection(10, 13)
	doc.InsertText("END")
	checkBaseline(t, &state, "same\nsame\r\nEND\n", true)
}

func TestShiftedRepeatedLineEndings(t *testing.T) {
	type edit struct {
		start, end int
		text       string
	}
	for _, tc := range []struct {
		name, before, after string
		edits               []edit
	}{
		{"append", "one\nsame\r\nend\n", "same\nsame\r\nend\n\nnew\n", []edit{{0, 3, "same"}, {13, 13, "\nnew"}}},
		{"delete", "top\none\nsame\r\nend\n", "same\nsame\r\nEND\n", []edit{{0, 4, ""}, {0, 3, "same"}, {10, 13, "END"}}},
		{"insert", "dup\nmid\ndup\r\nend\n", "dup\n\ndup\nmid\ndup\r\nEND\n", []edit{{12, 15, "END"}, {0, 0, "dup\n"}}},
		{"insert-blank", "a\r\n\r\nb\r\n\r\nc\n", "a\r\n\r\nx\r\n\r\nb\r\n\r\nC\r\n", []edit{{4, 5, "C"}, {1, 1, "\nx"}}},
		{"blank", "a\n\nb\r\n\r\nc\n", "a\n\nx\n\nb\r\n\r\nC\n", []edit{{4, 5, "C"}, {1, 1, "\nx"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMarkdown(tc.before)
			doc := st.Document()
			for _, e := range tc.edits {
				doc.SetSelection(e.start, e.end)
				doc.InsertText(e.text)
			}
			checkBaseline(t, &st, tc.after, true)
		})
	}
}

func TestSourceConversionBeforeSave(t *testing.T) {
	for _, edited := range []bool{false, true} {
		var state markdowneditor.State
		state.SetMarkdown("a\r\nb\r\nc\n")
		state.SetMode(markdowneditor.ModeSource)
		if edited {
			state.SourceState().Insert("X")
		}
		before := state.Markdown()
		state.SourceState().Buffer.SetLineEnding("\r\n")
		want := before[:len(before)-1] + "\r\n"
		if got := state.Markdown(); got != want {
			t.Errorf("converted text %q, want %q", got, want)
		}
		state.MarkSavedAs(before)
		if !state.Dirty() || !state.SourceState().Buffer.Modified() {
			t.Error("conversion was never saved")
		}
		state.SetMode(markdowneditor.ModeRich)
		if got := state.Markdown(); got != want {
			t.Errorf("after mode switch %q", got)
		}
	}
}

func TestMovedLineKeepsEndingAtEqualLineCount(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("a\n\nb\r\n\nc\n\nd\n")
	d := state.Document()
	d.SetSelection(4, 6)
	d.InsertText("")
	d.SetSelection(0, 0)
	d.InsertText("x\n")
	checkBaseline(t, &state, "x\n\na\n\nb\r\n\nd\n", true)
}

func TestShiftedBlankLineEnding(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("a\n\r\nb\n\nc\n\nd\n")
	d := state.Document()
	d.SetSelection(4, 6)
	d.InsertText("")
	d.SetSelection(0, 0)
	d.InsertText("x\n")
	checkBaseline(t, &state, "x\n\na\n\r\nb\n\nd\n", true)
}

func TestSourceConversionKeepsPendingRichEdit(t *testing.T) {
	for _, tc := range []struct{ name, raw, ending, before, after string }{
		{"crlf", "abc\n", "\r\n", "abc\r\n", "Xabc\r\n"},
		{"lf", "---\r\na: b\n---\nabc\n", "\n", "---\na: b\n---\nabc\n", "---\na: b\n---\nXabc\n"},
		{"mixed-no-trailing", "---\na: b\r\n---\nabc", "\r\n", "---\r\na: b\r\n---\r\nabc", "---\r\na: b\r\n---\r\nXabc"},
		{"cr", "abc\n", "\r", "abc\r", "Xabc\r"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown(tc.raw)
			state.SetMode(markdowneditor.ModeSource)
			src := state.SourceState()
			state.Document().InsertText("X")
			src.Buffer.SetLineEnding(tc.ending)
			if got := state.Markdown(); got != tc.after {
				t.Fatalf("source = %q, want %q", got, tc.after)
			}
			front, _, _ := strings.Cut(tc.before, "abc")
			if got := state.Frontmatter(); got != front {
				t.Fatalf("source frontmatter = %q, want %q", got, front)
			}
			state.SetMode(markdowneditor.ModeRich)
			if got := state.Frontmatter(); got != front {
				t.Fatalf("rich frontmatter = %q, want %q", got, front)
			}
			var changes []string
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
				OnChange: func(md string) { changes = append(changes, md) },
			}, 940, 500)
			checkBaseline(t, &state, tc.after, true)
			state.Undo()
			checkBaseline(t, &state, tc.before, true)
			state.Redo()
			checkBaseline(t, &state, tc.after, true)
			tt.Frame()
			if !slices.Equal(changes, []string{tc.before, tc.after}) {
				t.Fatalf("undo and redo reported %q", changes)
			}
			state.SetMarkdown("next\n")
			state.Document().InsertText("Y")
			checkBaseline(t, &state, "Ynext\n", true)
		})
	}
}
