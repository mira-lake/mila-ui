package markdowneditor_test

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func BenchmarkRichTypingMiB(b *testing.B) {
	const line = "Ordinary prose with **bold** and [one link](/docs). "
	raw := strings.Repeat(line+strings.Repeat("a", 126-len(line))+"\n\n", 8192)
	for _, op := range []string{"type", "split", "apart"} {
		b.Run(op, func(b *testing.B) {
			var s markdowneditor.State
			s.SetMarkdown(raw)
			d := s.Document()
			middle := d.Text().Len()/2 + 8
			if op == "apart" {
				d.InsertText("first")
				middle = d.Text().Len() - 8
			}
			d.SetSelection(middle, middle)
			if op == "split" {
				d.InsertText("\n")
			}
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

func TestRichStructuralEditsPreserveSurroundingSource(t *testing.T) {
	const head = "---\r\ntitle: Sunny\r\n---\r\n"
	const body = "\n# Notes\n\n*italic* and _other_\n\n\nAlpha.\n\nBeta.\n\nGamma.\n\n* one\n* two\n\n+ third\n+ fourth\n\n| key | value |\n|:---|---:|\n| a | b |\n\n~~~go\nx := 1\n~~~"
	for _, tc := range []struct {
		name, selection, typed, source, want string
	}{
		{"insert", "Alpha.", "Alpha.\nNew.", "Alpha.", "Alpha.\n\nNew."},
		{"delete", "Beta.\n", "", "Beta.\n\n", ""},
		{"join", ".\nBeta", ".Beta", "Alpha.\n\nBeta.", "Alpha.Beta."},
		{"split", "pha.", "\npha.", "Alpha.", "Al\n\npha."},
		{"list", "one", "one\nnew", "* one", "* one\n* new"},
		{"range", "ha.\nBeta.\nGa", "", "Alpha.\n\nBeta.\n\nGamma.", "Alpmma."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
			raw := head + crlf(body)
			var s markdowneditor.State
			s.SetMarkdown(raw)
			d := s.Document()
			at := strings.Index(d.Text().String(), tc.selection)
			if at < 0 {
				t.Fatal("missing text")
			}
			d.SetSelection(at, at+len(tc.selection))
			d.InsertText(tc.typed)
			want := head + crlf(strings.Replace(body, tc.source, tc.want, 1))
			s.SetMode(markdowneditor.ModeSource)
			got := s.Markdown()
			if got != want {
				t.Errorf("source %q, want %q", got, want)
			}
			if !reflect.DeepEqual(visibleParagraphs(richtext.ParseMarkdown(strings.TrimPrefix(got, head))), visibleParagraphs(d.Text())) {
				t.Error("readback changed the rich document")
			}
			s.SetMode(markdowneditor.ModeRich)
			s.Undo()
			if s.Markdown() != raw {
				t.Error("undo changed original bytes")
			}
			s.Redo()
			if s.Markdown() != got {
				t.Error("redo changed exported bytes")
			}
		})
	}
}

func TestRichStructuralEditSequence(t *testing.T) {
	const prefix = "# Notes ###\n\n* first\n* second\n\n\n"
	const suffix = "\n\n\n_keep_ and *this*\n\n~~~txt\nlast\n~~~"
	rng := rand.New(rand.NewPCG(17, 91))
	var s markdowneditor.State
	lines := []string{"alpha", "beta", "gamma"}
	s.SetMarkdown(prefix + strings.Join(lines, "\n\n") + suffix)
	d := s.Document()
	start := strings.Index(d.Text().String(), lines[0])
	for step := range 60 {
		before := strings.Join(lines, "\n")
		from := rng.IntN(len(before))
		to := from + rng.IntN(len(before)-from+1)
		insert := []string{"a", "x\ny", "one\ntwo\nthree"}[rng.IntN(3)]
		d.SetSelection(start+from, start+to)
		d.InsertText(insert)
		lines = strings.Split(before[:from]+insert+before[to:], "\n")
		want := prefix + strings.Join(lines, "\n\n") + suffix
		if got := s.Markdown(); got != want || !reflect.DeepEqual(visibleParagraphs(richtext.ParseMarkdown(got)), visibleParagraphs(d.Text())) {
			t.Fatalf("edit %d at %d..%d: got %q, want %q", step, from, to, got, want)
		}
	}
}

func TestRichEditExpandsAcrossJoinedParagraphs(t *testing.T) {
	const raw = "# Notes ###\n\n_one_\n\nAlpha\n# Beta\nGamma\n\n_tail_"
	var s markdowneditor.State
	s.SetMarkdown(raw)
	d := s.Document()
	at := strings.Index(d.Text().String(), "Beta")
	d.SetSelection(at, at)
	d.SetHeading(0)
	want := strings.Replace(raw, "\n# Beta\n", "\n\nBeta\n\n", 1)
	if got := s.Markdown(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRichDistantSplitsPreserveMiddle(t *testing.T) {
	middle := strings.Repeat("\n\n_keep_ and *this*\n\n* one\n* two\n", 2200)
	var s markdowneditor.State
	s.SetMarkdown("First" + middle + "\nLast")
	d := s.Document()
	d.SetSelection(2, 2)
	d.InsertText("\n")
	end := d.Text().Len() - 2
	d.SetSelection(end, end)
	d.InsertText("\n")
	if got := s.Markdown(); got != "Fi\n\nrst"+middle+"\nLa\n\nst" {
		t.Fatal("splitting two distant paragraphs changed the text between them")
	}
}
