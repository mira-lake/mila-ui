package markdown

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestInlineContainerBudget(t *testing.T) {
	const refs = "\n\n[r]: y"
	for _, tc := range []struct{ name, open, close, text, tail string }{
		{"emphasis", "*a ", " z*", "mid", ""},
		{"strong", "**a ", " z**", "mid", ""},
		{"underscores", "_a ", " z_", "mid", ""},
		{"strong underscores", "__a ", " z__", "mid", ""},
		{"strike", "~~a ", " z~~", "mid", ""},
		{"single strike", "~a b~c ", " z~", "mid", ""},
		{"images", "![", "](img)", "mid", ""},
		{"links inside images", "![", "](img)", "[mid](url)", ""},
		{"image reference", "![", "][r]", "mid", refs},
		{"reference", "[ [x][r] ](*a) ", " z*", "mid", refs},
		{"collapsed reference", "[ [r][] ](*a) ", " z*", "mid", refs},
		{"shortcut reference", "[ [r] ](*a) ", " z*", "mid", refs},
		{"vertical tab", "*\v ", " z*", "mid", ""},
		{"next line", "*\u0085 ", " z*", "mid", ""},
		{"line separator", "*\u2028 ", " z*", "mid", ""},
		{"paragraph separator", "*\u2029 ", " z*", "mid", ""},
		{"automatic link", "*a ", " z*", "<https://example.org/mid>", ""},
		{"mixed", "![**a ~~b *c ", " d* e~~ f**](img)", "[mid](url)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Repeat(tc.open, 80) + tc.text + strings.Repeat(tc.close, 80) + tc.tail
			if d := maxInlineDepth(parser.Parse(src).Inlines(1)); d <= maxInlineNestingDepth {
				t.Fatalf("fixture only nested %d levels", d)
			}
			in := parser.Parse(guardInlineDepth(src)).Inlines(1)
			if d := maxInlineDepth(in); d > maxInlineNestingDepth {
				t.Errorf("depth %d", d)
			}
			if !strings.Contains(parser.PlainText(in), "mid") {
				t.Error("lost inner text")
			}
		})
	}
}

func TestCodeVisibleHardBreak(t *testing.T) {
	e := findBlockEntry{kind: findBlockCode, plain: "abc\nfoo\nbar"}
	lay := e.ensureLayout(300, nil, false, false)
	g := codeLayout{lay: lay, bounds: ui.Rect{W: 300, H: lay.Lines[1].Y}}
	for _, q := range []string{"\n", "\nfoo", "foo", "c\nf"} {
		matches := appendLiteralMatches(nil, e.plain, q, 0, -1, len(q))
		want := 0
		for _, m := range matches {
			if len(clipSelection(e.selectionRects(lay, m), 0, 0, g.bounds)) > 0 {
				want++
			}
		}
		if got := len(g.visible(matches)); got != want {
			t.Errorf("%q: visible %d, selected %d", q, got, want)
		}
	}
}

func TestFindMathPaintClipped(t *testing.T) {
	e := findBlockEntry{kind: findBlockMath, parserKind: parser.MathBlock, plain: strings.Repeat("x + ", 10) + "end"}
	matches := appendLiteralMatches(nil, e.plain, "x", 0, -1, 1)
	var show bool
	var el ui.Element
	tt := ui.NewTester(func() {
		el = ui.Column().Style(s.Width(400), s.Height(70))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if show {
				r.W = 100
				e.paintBlockMatches(p, r, matches, 0, findColorsFor(nil), nil, false, false)
			}
		})
	}, 400, 70)
	defer tt.Close()
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	show = true
	el.Repaint()
	tt.Frame()
	after := tt.Image()
	inside, outside := 0, 0
	for i, b := range after.Pix {
		if b != before[i] {
			if (i%after.Stride)/4 >= 100 {
				outside++
			} else {
				inside++
			}
		}
	}
	if inside == 0 || outside != 0 {
		t.Errorf("highlight changed %d channels inside, %d outside", inside, outside)
	}
}

func TestInlineLargeShallowDocuments(t *testing.T) {
	for name, src := range map[string]string{
		"long paragraph":       strings.Repeat("This is a sentence. ", 100000),
		"links":                strings.Repeat("[read](https://example.org/r) ", 40000),
		"wrapped lines":        strings.Repeat("**see** [item](https://example.org)\n", 6000),
		"formatted links":      strings.Repeat("**see** [item_name](https://example.org/a_b) ", 15000),
		"formatted paragraphs": strings.Repeat("**Title** with [link](ref) and ~~strike~~.\n\n", 6000),
		"fence":                "```go\n" + strings.Repeat("x[i] *= a_b; ", 50000) + "\n```",
		"code span":            "See `" + strings.Repeat("x[i] *= a_b; ", 50000) + "` here.",
		"table":                "| A | B |\n| --- | --- |\n" + strings.Repeat("| **one** | [two](url) |\n", 6000),
		"limit":                strings.Repeat("**a ", 64) + "mid" + strings.Repeat(" z**", 64),
	} {
		t.Run(name, func(t *testing.T) {
			if got := guardInlineDepth(src); got != src {
				t.Errorf("changed %d bytes to %d", len(src), len(got))
			}
		})
	}
}

func TestInlineStreamBudget(t *testing.T) {
	var st State
	const nested = 80
	src := ""
	d := parser.New(parser.Default)
	d.SetStreaming(true)
	for _, chunk := range []string{
		strings.Repeat("*a ", 63), "*b ", "*c ", strings.Repeat("*d ", nested-65),
		"mid", " z*", strings.Repeat(" z*", nested-1), "\n\n",
		strings.Repeat("[ [x][r] ](*a) ", nested), "mid", strings.Repeat(" z*", nested), "\n\n[r]: url",
	} {
		src += chunk
		got := st.renderSource(src)
		var fresh State
		if got != fresh.renderSource(src) {
			t.Fatalf("incremental rendering differed at %d bytes", len(src))
		}
		d.Set(got)
		for i := 1; i < d.Len(); i++ {
			if depth := maxInlineDepth(d.Inlines(i)); depth > 64 {
				t.Errorf("%d bytes: streaming depth %d", len(src), depth)
			}
		}
	}
}

func TestInlineStreamNativeReveal(t *testing.T) {
	var st State
	src := ui.NewSignal("plain ")
	tt := ui.NewTester(func() {
		Reader(&st, src, ReaderOptions{Streaming: func() bool { return true }})
	}, 420, 200)
	defer tt.Close()
	tt.Frame()
	src.Set("plain " + strings.Repeat("*a ", 80) + "target")
	tt.Frame()
	if !st.Revealed() {
		t.Error("native reveal can expose an unchecked prefix")
	}
}

func TestInlineMixedAtBoundary(t *testing.T) {
	for _, inner := range []string{"[mid](url)", "![mid](url)", "<https://example.org/mid>", "www.example.org/mid", "[mid](url) and ![](url)"} {
		src := strings.Repeat("*a ", 64) + inner + strings.Repeat(" z*", 64)
		if d := maxInlineDepth(parser.Parse(src).Inlines(1)); d != 65 {
			t.Fatalf("fixture %q depth %d", inner, d)
		}
		if d := maxInlineDepth(parser.Parse(guardInlineDepth(src)).Inlines(1)); d != 64 {
			t.Errorf("%q depth %d", inner, d)
		}
	}
}

func TestInlineProbeBudget(t *testing.T) {
	const n = 80000
	for _, src := range []string{
		strings.Repeat("*a ", n) + "mid" + strings.Repeat(" z*", n),
		strings.Repeat("![", n) + "mid" + strings.Repeat("](url)", n),
	} {
		got := guardInlineDepth(src)
		if got == src || !strings.Contains(got, "mid") {
			t.Fatal("missing bounded fallback")
		}
		if d := maxInlineDepth(parser.Parse(got).Inlines(1)); d > 64 {
			t.Errorf("depth %d", d)
		}
	}
}

func TestInlineStreamHeader(t *testing.T) {
	// Before the table delimiter arrives, the first row is a paragraph.
	header := "plain " + strings.Repeat("*a | ", 80) + "target"
	full := header + "\n" + strings.Repeat("--- | ", 80) + "---\n"
	d := parser.Parse(full)
	if d.Block(1).Kind != parser.Table {
		t.Fatal("fixture not a table")
	}
	var st State
	if got := st.renderSource(full); got != full {
		t.Fatal("rewrote shallow table cells")
	}
	if !st.revealWhole {
		t.Error("table header can be revealed as a deep paragraph")
	}
}

func TestInlineStreamHiddenBracket(t *testing.T) {
	// Hiding a pending label can leave an empty formatting container.
	for _, inner := range []string{"*[*", "**[**", "~~[~~"} {
		src := strings.Repeat("*a ", 64) + inner
		d := parser.New(parser.Default)
		d.SetStreaming(true)
		d.Set(src)
		if depth := maxInlineDepth(d.Inlines(1)); depth != 65 {
			t.Errorf("%q fixture has depth %d", inner, depth)
		}
		d.Set(guardInlineDepth(src))
		if depth := maxInlineDepth(d.Inlines(1)); depth > 64 {
			t.Errorf("%q depth %d", inner, depth)
		}
	}
}
