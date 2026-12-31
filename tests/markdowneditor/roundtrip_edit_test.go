package markdowneditor_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func visibleParagraphs(text richtext.Text) []richtext.Paragraph {
	var out []richtext.Paragraph
	for _, p := range text.Paragraphs() {
		p.Style.ID = ""
		out = append(out, p)
	}
	return out
}

func TestEditMarkdownRoundTrip(t *testing.T) {
	const table = "| Mode | Width |\n| --- | --- |\n| Wide | >= 520 DIP |"
	documents := map[string]string{
		"table":      table + "\n\nLast",
		"setext":     "Title\n=====\n\nLast",
		"atx":        "# Title ###\n\nLast",
		"quote":      "> Quote\n>\n\nLast",
		"backslash":  "A\\\nB\n\n>\n\nLast",
		"spaces":     "A  \nB\n\n> ---\n\nLast",
		"html":       "A<br>B\n\n[^1]:\n\nLast",
		"breakTable": "A\\\nB\n\n" + table + "\n\nLast",
		"footnote":   "First[^1]\n\n[^1]: note\n\nLast",
		"startDef":   "[ref]: /url\n\nFirst\n\n[x][ref]",
		"midDef":     "First\n\n[ref]: /url\n\n[x][ref]",
		"endDef":     "First\n\n[x][ref]\n\n[ref]: /url",
		"rule":       "First\n\n---\n\nLast",
		"list":       "* one\n* two\n\nLast",
		"code":       "~~~go\none\ntwo\n~~~\n\nLast",
	}
	for name, body := range documents {
		for _, ending := range []string{"none", "lf", "crlf"} {
			raw := body
			if ending != "none" {
				raw += "\n"
			}
			if ending == "crlf" {
				raw = strings.ReplaceAll(raw, "\n", "\r\n")
			}
			for _, op := range []string{"replace", "firstEnd", "secondEnd", "style", "bold", "before", "middle", "after", "deleteLast", "deleteFirst", "join", "blank"} {
				t.Run(name+"/"+ending+"/"+op, func(t *testing.T) {
					var s markdowneditor.State
					s.SetMarkdown(raw)
					d := s.Document()
					before := d.Text().String()
					first := strings.IndexByte(before, '\n')
					last := strings.LastIndexByte(before, '\n')
					insert := func(i int, text string) { d.SetSelection(i, i); d.InsertText(text) }
					remove := func(a, b int) { d.Edit(func(e *richtext.Edit) { e.Replace(a, b, richtext.Text{}) }) }
					switch op {
					case "replace":
						a, n, word := 0, 1, "X"
						if name == "table" {
							a, n, word = strings.Index(before, "Wide"), 4, "Narrow"
						}
						d.SetSelection(a, a+n)
						d.InsertText(word)
					case "firstEnd":
						insert(first, "!")
					case "secondEnd":
						_, end := d.Text().ParagraphRange(first + 1)
						insert(end, "1")
					case "style":
						if name == "quote" {
							d.ToggleQuote()
						} else if name == "atx" || name == "setext" {
							d.SetHeading(0)
						} else {
							d.SetHeading(2)
						}
					case "bold":
						d.SetSelection(0, 1)
						d.ToggleBold()
					case "before":
						insert(0, "New\n")
					case "middle":
						insert(first, "\nNew")
					case "after":
						insert(len(before), "\nAfter")
					case "deleteLast":
						remove(last, len(before))
					case "deleteFirst":
						remove(0, first+1)
					case "join":
						remove(first, first+1)
					case "blank":
						insert(first, "\n")
					}
					got := s.Markdown()
					want := visibleParagraphs(d.Text())
					// A blank body paragraph adds a separator. Markdown
					// collapses it without changing either neighboring block.
					if op == "blank" && strings.Contains(strings.ReplaceAll(got, "\r\n", "\n"), "\n\n\n\n") && len(want[1].Runs) == 0 && want[1].Style == (richtext.ParagraphStyle{}) {
						want = append(want[:1], want[2:]...)
					}
					if !reflect.DeepEqual(visibleParagraphs(richtext.ParseMarkdown(got)), want) {
						full := d.Text().Markdown()
						if ending != "none" && full != "" && !strings.HasSuffix(full, "\n") {
							full += "\n"
						}
						if strings.ReplaceAll(got, "\r\n", "\n") != full {
							t.Errorf("read back %q, expected %q or full export %q", got, d.Text().String(), full)
						} else {
							t.Logf("full export cannot reproduce rich text: %q", full)
						}
					}
					if name == "table" && op == "replace" && strings.Contains(got, "DIP | |") {
						t.Errorf("extra table cell in %q", got)
					}
					if name == "quote" && op == "style" && strings.Contains(got, "\n>") {
						t.Errorf("residual quote in %q", got)
					}
					if op == "blank" && name == "rule" && !s.Dirty() {
						t.Error("insertion lost")
					}
					d.Undo()
					if got := s.Markdown(); got != raw {
						t.Errorf("undo: %q, want %q", got, raw)
					}
				})
			}
		}
	}
}

func BenchmarkMarkdownKeystroke(b *testing.B) {
	for name, line := range map[string]string{
		"body":  "Some ordinary text with **bold** characters and [a link](/url) in the paragraph.",
		"break": "Some ordinary text with **bold** characters and  \na hard line break in the paragraph.",
	} {
		b.Run(name, func(b *testing.B) {
			var s markdowneditor.State
			s.SetMarkdown("First\n\n" + strings.Repeat(line+"\n\n", 200000/(len(line)+2)) + "Last")
			d := s.Document()
			d.InsertText("x")
			s.Markdown()
			b.ResetTimer()
			for b.Loop() {
				d.InsertText("x")
				s.Markdown()
			}
		})
	}
}

func TestLargeMarkdownExportMatchesSerializer(t *testing.T) {
	const sample = "## Topic\n\n> Quote\n\n- item\n- sub\n\n~~~go\nx\n~~~\n\n| Key | Value |\n| --- | --- |\n| a | b |\n\n"
	var s markdowneditor.State
	raw := strings.Repeat(sample+strings.Repeat("Prose **marked** [link](/url)\n\n", 25), 85) + "Last"
	s.SetMarkdown(raw)
	d := s.Document()
	for _, offset := range []int{0, d.Text().Len() / 2, d.Text().Len(), 10} {
		d.SetSelection(offset, offset)
		d.InsertText("edit\ntext")
		got := s.Markdown()
		if offset == 0 && !strings.HasSuffix(got, raw[len("## Topic"):]) {
			t.Fatal("splitting the first heading changed subsequent blocks")
		}
		if richtext.ParseMarkdown(got).Markdown() != d.Text().Markdown() {
			t.Fatalf("export differs after editing at %d", offset)
		}
	}
}

func TestRichEditPreservesOtherSourceBlocks(t *testing.T) {
	const body = "---\ntitle: Sunny\n---\n\n# Notes\n\nAlpha.\n\n\n* one\n* two\n\n+ third\n+ fourth\n\n*italic* and _other_\n\n| key | value |\n|:---|---:|\n| a | b |\n\n~~~go\nx := 1\n~~~\n\nAlpha.\n"
	for _, word := range []string{"Notes", "Alpha.", "two", "third", "x := 1"} {
		t.Run(word, func(t *testing.T) {
			raw := strings.ReplaceAll(body, "\n", "\r\n")
			var s markdowneditor.State
			s.SetMarkdown(raw)
			d := s.Document()
			at := strings.LastIndex(d.Text().String(), word)
			if at < 0 {
				t.Fatal("missing text")
			}
			d.SetSelection(at, at+len(word))
			d.InsertText("Edited")
			start := strings.LastIndex(raw, word)
			want := raw[:start] + "Edited" + raw[start+len(word):]
			s.SetMode(markdowneditor.ModeSource)
			if got := s.Markdown(); got != want {
				t.Errorf("source after edit %q, want %q", got, want)
			}
		})
	}
}

func TestLargeRichCodeEditPreservesOtherBlocks(t *testing.T) {
	raw := "* one\n* two\n\n~~~go\nvalue\n~~~\n\n" + strings.Repeat("_unchanged_\n\n", 5200)
	var s markdowneditor.State
	s.SetMarkdown(raw)
	d := s.Document()
	start := strings.Index(d.Text().String(), "value")
	d.SetSelection(start, start+5)
	d.InsertText("changed")
	if s.Markdown() != strings.Replace(raw, "value", "changed", 1) {
		t.Fatal("editing one code line rewrote other source blocks")
	}
}
