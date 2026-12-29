package markdowneditor_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestLargeMarkdownRandomEdits(t *testing.T) {
	for _, tc := range []struct {
		ids      string
		seed     uint64
		trailing bool
	}{{"unique", 17, false}, {"repeated", 43, true}, {"empty", 79, false}} {
		t.Run(tc.ids, func(t *testing.T) {
			rng := rand.New(rand.NewPCG(tc.seed, 1))
			var s markdowneditor.State
			raw := largeMarkdownSample(rng)
			if tc.trailing {
				raw += "\n"
			}
			s.SetMarkdown(raw)
			d := s.Document()
			// Parsing collapses blank lines. Put back real empty editor paragraphs
			// and exercise host-provided identities before the first cached export.
			paras := visibleParagraphs(d.Text())
			for i, p := range paras {
				if len(p.Runs) == 1 && p.Runs[0].Text == "empty" {
					paras[i].Runs = nil
				}
			}
			switch tc.ids {
			case "repeated":
				d.IdentifyParagraphs(func() string { return "same" })
			case "empty":
				d.IdentifyParagraphs(nil)
			}
			d.SetText(richtext.TextOf(paras...))
			if d.Text().Len() <= 64<<10 {
				t.Fatal("sample too small")
			}
			step := 0
			check := func(op string) {
				t.Helper()
				got, want := s.Markdown(), d.Text().Markdown()
				if tc.trailing && want != "" && !strings.HasSuffix(want, "\n") {
					want += "\n"
				}
				if got != want {
					i := 0
					for i < min(len(got), len(want)) && got[i] == want[i] {
						i++
					}
					t.Fatalf("seed %d step %d %s byte %d: got %q, want %q", tc.seed, step, op, i, got[max(0, i-32):min(len(got), i+64)], want[max(0, i-32):min(len(want), i+64)])
				}
				step++
			}
			check("initial")
			for range 4 {
				for _, op := range rng.Perm(6) {
					editLargeMarkdown(d, rng, op, check)
					if rng.IntN(3) == 0 && d.CanUndo() {
						d.Undo()
						check("undo")
						d.Redo()
						check("redo")
					}
				}
			}
		})
	}
}

func largeMarkdownSample(rng *rand.Rand) string {
	blocks := []string{
		"### Topic %s",
		"> Quote %s",
		"- parent\n    - child\n        - nested %s",
		"1. first\n2. second %s",
		"- [x] done\n- [ ] open %s",
		"~~~go\nx := 1\n// %s\n~~~",
		"| key | value |\n| --- | --- |\n| a | %s|",
	}
	body := []string{"empty", "\\# title", "\\- item", "1\\. item", "Body **text** and [link](/url)"}
	var b strings.Builder
	writeBlock := func(i int) {
		fmt.Fprintf(&b, blocks[i]+"\n\n", strings.Repeat("word ", 36+rng.IntN(40)))
	}
	// The first group ends on an empty paragraph. Later groups have at
	// least sixteen non-body paragraphs before each designated final block.
	for range 15 {
		writeBlock(0)
	}
	b.WriteString("empty\n\n\\# plain\n\n")
	for b.Len() < 90<<10 {
		for _, last := range rng.Perm(len(blocks)) {
			for range 16 + rng.IntN(10) {
				writeBlock(rng.IntN(len(blocks)))
				if rng.IntN(4) == 0 {
					b.WriteString("---\n\n")
				}
			}
			writeBlock(last)
			b.WriteString(body[last%len(body)])
			b.WriteString("\n\n")
		}
	}
	return b.String() + "End"
}

func editLargeMarkdown(d *richtext.Document, rng *rand.Rand, op int, check func(string)) {
	var starts, body []int
	for start, p := range d.Text().Paragraphs() {
		p.Style.ID = ""
		if p.Style == (richtext.ParagraphStyle{}) {
			body = append(body, len(starts))
		}
		starts = append(starts, start)
	}
	i := rng.IntN(len(starts) - 3)
	if len(body) > 0 && rng.IntN(2) == 0 {
		i = min(body[rng.IntN(len(body))], len(starts)-4)
	}
	start, next := starts[i], starts[i+1]
	pos := start + rng.IntN(next-start)
	d.SetSelection(pos, pos)
	switch op {
	case 0:
		d.InsertText("a")
		check("type")
	case 1:
		for range 2 + rng.IntN(2) {
			d.InsertText("\n")
			check("enter")
		}
	case 2:
		d.SetSelection(pos, starts[i+2+rng.IntN(2)])
		d.InsertText("")
		check("delete")
	case 3:
		d.SetSelection(next-1, next)
		d.InsertText("")
		check("merge")
	case 4:
		switch rng.IntN(4) {
		case 0:
			d.ToggleQuote()
		case 1:
			d.SetHeading(2)
		case 2:
			d.ToggleList(richtext.Numbers)
		case 3:
			d.ToggleCodeBlock()
		}
		check("style")
	case 5:
		d.Insert(richtext.ParseMarkdown("## Pasted\n\n> quote\n\n1. first\n2. second\n\nTail"))
		check("paste")
	}
}
