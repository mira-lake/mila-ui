package markdowneditor_test

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestRichEditBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, before, after string }{
		{"space", "Alpha", "Alpha "},
		{"code", "    alpha", "    gamma"},
		{"rule", "First\n\n---\n\nSecond", "---\n\nSecond"},
		{"break", "One  \nTwo\n\nAlpha", "One  \nTwo\n\nAlphax"},
		{"slash", "One\\\nTwo\n\nAlpha", "One\\\nTwo\n\nAlphax"},
		{"html", "One<br>Two\n\nAlpha", "One<br>Two\n\nAlphax"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tail := "\n\n_keep_\n\n* one\n* two\n\n~~~go\nx := 1\n~~~"
			if tc.name != "space" {
				tail += strings.Repeat("\n\n_unchanged_", 5200)
			}
			var s markdowneditor.State
			s.SetMarkdown(tc.before + tail)
			d := s.Document()
			switch tc.name {
			case "code":
				d.SetSelection(0, 5)
				d.InsertText("gamma")
			case "rule":
				d.SetSelection(0, 6)
				d.InsertText("")
			default:
				at := strings.Index(d.Text().String(), "Alpha") + 5
				d.SetSelection(at, at)
				d.InsertText(tc.after[len(tc.before):])
			}
			got := s.Markdown()
			if !strings.HasSuffix(got, tail) || tc.name != "code" && got != tc.after+tail {
				t.Errorf("unexpected source %.80q", got)
			}
			if !reflect.DeepEqual(visibleParagraphs(richtext.ParseMarkdown(got)), visibleParagraphs(richtext.ParseMarkdown(tc.after+tail))) {
				t.Fatalf("readback changed the document, source %.80q", got)
			}
		})
	}
}

func TestRichTypingAcrossSourceBoundaries(t *testing.T) {
	rng := rand.New(rand.NewPCG(72, 10))
	for _, padding := range []int{0, 5200} {
		for _, prefix := range []string{"    abc", "One  \nTwo", "One\\\nTwo", "One<br>Two", "First\n\n---\n\nSecond"} {
			prefix += "\n\n"
			suffix := "\n\n_keep_\n\n* one\n* two" + strings.Repeat("\n\n_unchanged_", padding)
			word := "Alpha"
			var s markdowneditor.State
			s.SetMarkdown(prefix + word + suffix)
			d := s.Document()
			at := strings.Index(d.Text().String(), word) + len(word)
			d.SetSelection(at, at)
			for step := range 12 {
				ch := []string{"a", "b", " ", "   "}[rng.IntN(4)]
				word += ch
				d.InsertText(ch)
				got := s.Markdown()
				if got != prefix+word+suffix {
					t.Fatalf("step %d changed source %.80q", step, got)
				}
				want := visibleParagraphs(d.Text())
				for i := range want {
					if len(want[i].Runs) == 1 && !want[i].Style.CodeBlock {
						want[i].Runs[0].Text = strings.TrimRight(want[i].Runs[0].Text, " ")
					}
				}
				if !reflect.DeepEqual(visibleParagraphs(richtext.ParseMarkdown(got)), want) {
					t.Fatalf("step %d changed rich content %.80q", step, got)
				}
			}
		}
	}
}

func TestRichTypingPastParagraphEnd(t *testing.T) {
	const rest = "\n\n_keep_\n\n* one\n* two"
	var s markdowneditor.State
	s.SetMarkdown("Alpha" + rest)
	d := s.Document()
	d.SetSelection(5, 5)
	for _, part := range []struct{ keys, want string }{
		{" word   ", "Alpha word   "},
		{"\n", "Alpha word   \n\n"},
		{"Next", "Alpha word   \n\nNext"},
	} {
		d.InsertText(part.keys)
		if got := s.Markdown(); got != part.want+rest {
			t.Fatalf("after %q got %q, want %q", part.keys, got, part.want+rest)
		}
	}
}

func TestRichEditKeepsDefinitionsAndGaps(t *testing.T) {
	for _, tc := range []struct{ name, before, after, tail string }{
		{"note", "First paragraph.", "First! paragraph.", "\n\nSecond paragraph with a footnote[^1].\n\nThird paragraph.\n\nFourth paragraph.\n\n[^1]: Important citation."},
		{"link", "First paragraph.", "First! paragraph.", "\n\nClick [here][ref] with _italic_.\n\nMiddle1.\n\nMiddle2.\n\n[ref]: https://example.com"},
		{"heading", "Title\n=====", "# Title\\!", "\n\n[ref]: /url\n\n[x][ref]"},
		{"quote", "> Quote\n>", "> Quote\\!", "\n\n[ref]: /url\n\n[x][ref]"},
		{"blank", "First", "First\\!", "\n   \n_keep_\n\n* one"},
		{"list", "First", "First\\!", "\n   \n* one\n* two"},
		{"decimal", "One&#10;Two\n\nAlpha", "One&#10;Two\n\nAlpha\\!", "\n\n_keep_"},
		{"hex", "One&#x0a;Two\n\nAlpha", "One&#x0a;Two\n\nAlpha\\!", "\n\n_keep_"},
		{"named", "One&NewLine;Two\n\nAlpha", "One&NewLine;Two\n\nAlpha\\!", "\n\n_keep_"},
		{"task", "* [ ]", "- [ ] todo", "\n\n_keep_"},
		{"consecutive", "Alpha", "Alpha\n\n\n\n", "\n\n_keep_\n\n* one"},
		{"delete", "Alpha\n\nBeta", "Alpha", "\n   \n_keep_"},
		{"adjacent", "Alpha\n\nBeta", "Alpha\n\n\n\nBeta\n\n", "\n\n_keep_\n\n* one"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMarkdown(tc.before + tc.tail)
			d := s.Document()
			insert := func(i int, str string) { d.SetSelection(i, i); d.InsertText(str) }
			switch tc.name {
			case "task":
				insert(0, "todo")
			case "consecutive":
				insert(5, "\n\n")
			case "delete":
				d.SetSelection(6, 11)
				d.InsertText("")
			case "adjacent":
				insert(10, "\n")
				insert(5, "\n")
			default:
				insert(max(0, strings.Index(d.Text().String(), "Alpha"))+5, "!")
			}
			if got := s.Markdown(); got != tc.after+tc.tail {
				t.Errorf("got %q, want %q", got, tc.after+tc.tail)
			}
		})
	}
}
