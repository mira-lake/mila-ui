package markdowneditor_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// The parser collapses empty body paragraphs and trims trailing prose space.
func readableParagraphs(text richtext.Text) []richtext.Paragraph {
	var out []richtext.Paragraph
	for _, p := range visibleParagraphs(text) {
		if !p.Style.CodeBlock && len(p.Runs) > 0 {
			i := len(p.Runs) - 1
			p.Runs = slices.Clone(p.Runs)
			p.Runs[i].Text = strings.TrimRight(p.Runs[i].Text, " \t")
			if p.Runs[i].Text == "" {
				p.Runs = p.Runs[:i]
			}
		}
		if len(p.Runs) == 0 {
			p.Runs = nil
		}
		if len(p.Runs) > 0 || p.Style != (richtext.ParagraphStyle{}) {
			out = append(out, p)
		}
	}
	return out
}

func TestRichExportPreservesSourceOrUsesSerializer(t *testing.T) {
	rng := rand.New(rand.NewPCG(198, 314))
	fragments := []string{
		"Title\n=====", "> Quoted\n>", "* one\n* two", "+ three\n+ four", "* [ ] todo",
		"~~~go\nx := 1\n~~~", "    indented", "| Key | Value |\n|---|---|\n| a | b |",
		"---", "One  \nTwo", "One\\\nTwo", "One&#10;Two", "One&NewLine;Two", "_italic_ and *more*",
		"Note[^1]", "[link][ref]",
	}
	targets := []string{
		"Target", "Target\n=====", "> Target", "* Target", "+ Target", "- [ ] Target",
		"~~~\nTarget\n~~~", "    Target", "Target  \nLine", "Target&#10;Line",
		"| Key | Value |\n|---|---|\n| Target | b |", "Target[^1]", "Target [link][ref]",
		"+ Target\n   \n    second", "    indented\n\n    Target",
	}
	keys := []string{"x", " ", "   ", "\n", "\n\n", "new\nline", "!", ""}
	padding := strings.Repeat("\n\n"+strings.Repeat("a", 4096), 16)
	for _, large := range []bool{false, true} {
		local, full := 0, 0
		for sample := range 256 {
			refs := rng.IntN(2) == 0
			n := len(fragments)
			if !refs {
				n -= 2
			}
			side := func() string {
				pieces := make([]string, 1+rng.IntN(6))
				for i := range pieces {
					pieces[i] = fragments[rng.IntN(n)]
				}
				return strings.Join(pieces, "\n\n")
			}
			before := "Start\n\n" + side() + "\n\n"
			after := side() + "\n\n_end_"
			if strings.HasPrefix(after, "    ") {
				after = "After\n\n" + after
			}
			after = []string{"\n\n", "\n   \n", "\n\t\n"}[rng.IntN(3)] + after
			if large {
				after += padding
			}
			if refs {
				after += "\n\n[ref]: /link\n\n[^1]: Citation."
			}
			block := targets[rng.IntN(len(targets))]
			// Adjacent indented lines may form a single code block, or
			// continue a list. Keep the sampled block boundaries unambiguous.
			if strings.HasPrefix(block, "    ") {
				before += "Before\n\n"
			}
			if rng.IntN(2) == 0 {
				for _, str := range []*string{&before, &block, &after} {
					*str = strings.ReplaceAll(*str, "\n", "\r\n")
				}
			}
			var s markdowneditor.State
			raw := before + block + after
			s.SetMarkdown(raw)
			d := s.Document()
			plain := d.Text().String()
			at := utf8.RuneCountInString(plain[:strings.Index(plain, "Target")])
			// Undo after each edit so the original byte interval is known.
			for step := range 8 {
				first := rng.IntN(7)
				last := first + rng.IntN(7-first)
				insert := keys[rng.IntN(len(keys))]
				d.SetSelection(at+first, at+last)
				d.InsertText(insert)
				got := s.Markdown()
				kept := strings.HasPrefix(got, before) && strings.HasSuffix(got, after)
				// A new paragraph between two existing paragraphs can land
				// on either side of a source-only rule. All bytes must survive.
				if !kept && first == last && (first == 0 || first == 6) && strings.Contains(insert, "\n") {
					i := 0
					for i < min(len(raw), len(got)) && got[i] == raw[i] {
						i++
					}
					kept = strings.HasSuffix(got[i:], raw[i:])
				}
				if kept && reflect.DeepEqual(readableParagraphs(richtext.ParseMarkdown(got)), readableParagraphs(d.Text())) {
					local++
				} else if got == d.Text().Markdown() {
					full++
				} else {
					t.Fatalf("large %v sample %d edit %d (%d..%d %q): %q + %q + %.120q became %.320q", large, sample, step, first, last, insert, before, block, after, got)
				}
				if d.CanUndo() {
					d.Undo()
					if s.Markdown() != raw {
						t.Fatalf("sample %d edit %d: undo changed source", sample, step)
					}
				}
			}
		}
		t.Logf("large %v: preserved %d, full %d", large, local, full)
	}
}
