package markdown

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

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
		"long paragraph":           strings.Repeat("This is a sentence. ", 100000),
		"links":                    strings.Repeat("[read](https://example.org/r) ", 40000),
		"wrapped lines":            strings.Repeat("**see** [item](https://example.org)\n", 6000),
		"multi-word bold":          strings.Repeat("**see it** ", 4100),
		"cjk bold":                 strings.Repeat("**中文加粗** ", 4100),
		"punctuated bold":          strings.Repeat("**word**, ", 4100),
		"spaced asterisks":         strings.Repeat("a * b + ", 16400),
		"underscored urls":         strings.Repeat("[doc](https://example.org/_api) ", 17000),
		"formatted links":          strings.Repeat("**see** [item_name](https://example.org/a_b) ", 5000) + " `x`",
		"code span colon":          "See: `" + strings.Repeat("x[i] *= a_b; ", 16000) + "` here.",
		"code span cjk":            "代码 `" + strings.Repeat("x[i] *= a_b; ", 16000) + "` 结束",
		"code span double tick":    "See ``" + strings.Repeat("x[i] *= a_b; ", 16000) + "`` here.",
		"code span multi":          "a `" + strings.Repeat("x[i] *= a_b; ", 8000) + "` and `" + strings.Repeat("y *= z_w; ", 8000) + "` [ref](url)",
		"fence":                    "```go\n" + strings.Repeat("x[i] *= a_b; ", 50000) + "\n```",
		"table":                    "| A | B |\n| --- | --- |\n" + strings.Repeat("| **one** | [two](url) |\n", 6000),
		"multi-paragraph total":    strings.Repeat("**Title** with [link](ref) and ~~strike~~.\n\n", 6000),
		"multi-paragraph cjk bold": strings.Repeat(strings.Repeat("**中文** ", 2500)+"\n\n", 5),
	} {
		t.Run(name, func(t *testing.T) {
			if got := guardInlineDepth(src); got != src {
				t.Errorf("changed %d bytes to %d", len(src), len(got))
			}
		})
	}
}

func TestInlineDelimiterBoundaryAndFastPath(t *testing.T) {
	for _, tc := range []struct {
		name  string
		token string
	}{
		{"star", "*a "},
		{"underscore", "_a "},
		{"tilde", "~a "},
		{"image", "!["},
	} {
		t.Run(tc.name, func(t *testing.T) {
			atLimit := strings.Repeat(tc.token, maxInlineDelimiters) + "mid"
			var st State
			if got := st.renderSource(atLimit); got != atLimit {
				t.Fatalf("modified input at exact limit %d", maxInlineDelimiters)
			}
			if st.revealWhole {
				t.Fatal("exact limit disabled progressive reveal")
			}
			if allocs := testing.AllocsPerRun(5, func() {
				var fast State
				if fast.guardDepth(atLimit) != atLimit {
					t.Fatal("fast path modified input")
				}
			}); allocs != 0 {
				t.Errorf("fast path allocated %.1f times", allocs)
			}

			overLimit := strings.Repeat(tc.token, maxInlineDelimiters+1) + "mid"
			var over State
			got := over.renderSource(overLimit)
			if got == overLimit || !over.revealWhole {
				t.Fatalf("over limit %d did not engage verbatim fallback (revealWhole=%v)", maxInlineDelimiters+1, over.revealWhole)
			}
			in := parser.Parse(got).Inlines(1)
			if d := maxInlineDepth(in); d != 0 {
				t.Errorf("expected flat text after fallback, got depth %d", d)
			}
			if plain := parser.PlainText(in); plain != overLimit {
				t.Errorf("verbatim text mismatch: got len=%d want len=%d", len(plain), len(overLimit))
			}
		})
	}
}

func TestInlineOverLimitVerbatimAndIsolation(t *testing.T) {
	payload := "[lead] " + strings.Repeat("*a ", maxInlineDelimiters+5) +
		"`x[i] *= a_b` ``c`` <span data_x=\"1\">hi</span> &amp; &#42; $a_1 * b_2$ $$x^2$$ \\(a+b\\) \\[c+d\\] " +
		"[lbl](https://example.org/a_b) ![alt](img.png) https://example.org/p www.example.org \\\\] end `"
	before := "Before **bold** and *italic*."
	after := "After ~~strike~~ and [ok](https://example.org)."
	src := before + "\n\n" + payload + "\n\n" + after

	var st State
	st.Native.Extensions = parser.Default | parser.ExtDollarMath
	got := st.renderSource(src)
	for _, streaming := range []bool{false, true} {
		d := parser.New(st.Native.Extensions)
		d.SetStreaming(streaming)
		d.Set(got)
		if d.Len() != 4 {
			t.Fatalf("streaming=%v: block count = %d, want 4 (root + 3 paragraphs)", streaming, d.Len())
		}
		if d.Block(1).Kind != parser.Paragraph || d.Block(2).Kind != parser.Paragraph || d.Block(3).Kind != parser.Paragraph {
			t.Fatalf("streaming=%v: unexpected block kinds %v %v %v", streaming, d.Block(1).Kind, d.Block(2).Kind, d.Block(3).Kind)
		}
		if !hasInlineKind(d.Inlines(1), parser.Strong) || !hasInlineKind(d.Inlines(1), parser.Emphasis) {
			t.Errorf("streaming=%v: lost formatting in preceding block", streaming)
		}
		in := d.Inlines(2)
		if plain := parser.PlainText(in); plain != payload {
			t.Errorf("streaming=%v: verbatim block altered: got len=%d want len=%d", streaming, len(plain), len(payload))
		}
		for _, n := range in {
			// ExtReferences runs after joinTexts and turns literal "#42"
			// inside "&#42;" into a flat Reference leaf with verbatim text.
			if n.Kind != parser.Text && n.Kind != parser.Reference {
				t.Errorf("streaming=%v: unexpected inline kind %v (%q) in verbatim block", streaming, n.Kind, n.Text)
				break
			}
		}
		if !hasInlineKind(d.Inlines(3), parser.Strikethrough) || !hasInlineKind(d.Inlines(3), parser.Link) {
			t.Errorf("streaming=%v: lost formatting in following block", streaming)
		}
	}

	t.Run("atx heading", func(t *testing.T) {
		headText := strings.Repeat("*a ", maxInlineDelimiters+1) + "`code` [x]"
		doc := "## " + headText + "\n\nNext **bold**."
		var st State
		d := parser.Parse(st.renderSource(doc))
		if d.Block(1).Kind != parser.Heading || d.Block(1).Level != 2 {
			t.Fatalf("heading changed to %v level %d", d.Block(1).Kind, d.Block(1).Level)
		}
		if plain := parser.PlainText(d.Inlines(1)); plain != headText {
			t.Errorf("heading text mismatch: got len=%d want len=%d", len(plain), len(headText))
		}
		if !hasInlineKind(d.Inlines(2), parser.Strong) {
			t.Error("following paragraph lost formatting")
		}
	})

	t.Run("setext heading", func(t *testing.T) {
		headText := strings.Repeat("*a ", maxInlineDelimiters+1) + "`code`"
		doc := headText + "\n===\n\nNext *em*."
		var st State
		d := parser.Parse(st.renderSource(doc))
		if d.Block(1).Kind != parser.Heading || d.Block(1).Level != 1 {
			t.Fatalf("setext heading changed to %v level %d", d.Block(1).Kind, d.Block(1).Level)
		}
		if plain := parser.PlainText(d.Inlines(1)); plain != headText {
			t.Errorf("setext text mismatch: got len=%d want len=%d", len(plain), len(headText))
		}
		if !hasInlineKind(d.Inlines(2), parser.Emphasis) {
			t.Error("following paragraph lost formatting")
		}
	})

	t.Run("table cell", func(t *testing.T) {
		cell := strings.Repeat("*a ", maxInlineDelimiters+1) + `a \| b ` + "`code`"
		doc := "| H1 | H2 |\n| --- | --- |\n| " + cell + " | **ok** |\n"
		var st State
		d := parser.Parse(st.renderSource(doc))
		var cells []int
		for i := 1; i < d.Len(); i++ {
			if d.Block(i).Kind == parser.TableCell {
				cells = append(cells, i)
			}
		}
		if len(cells) != 4 {
			t.Fatalf("table cell count = %d, want 4", len(cells))
		}
		if plain := parser.PlainText(d.Inlines(cells[2])); plain != cell {
			t.Errorf("table cell text mismatch: got len=%d want len=%d", len(plain), len(cell))
		}
		if !hasInlineKind(d.Inlines(cells[3]), parser.Strong) {
			t.Error("sibling table cell lost formatting")
		}
	})

	t.Run("blockquote paragraph", func(t *testing.T) {
		line1 := strings.Repeat("*a ", maxInlineDelimiters/2+10) + "`c1`"
		line2 := strings.Repeat("*b ", maxInlineDelimiters/2+10) + "`c2`"
		doc := "> " + line1 + "\n> " + line2 + "\n\nAfter **bold**."
		var st State
		d := parser.Parse(st.renderSource(doc))
		if d.Block(1).Kind != parser.Quote || d.Block(2).Kind != parser.Paragraph {
			t.Fatalf("unexpected quote layout: %v / %v", d.Block(1).Kind, d.Block(2).Kind)
		}
		want := line1 + " " + line2
		if plain := parser.PlainText(d.Inlines(2)); plain != want {
			t.Errorf("quoted text mismatch: got len=%d want len=%d", len(plain), len(want))
		}
		if !hasInlineKind(d.Inlines(3), parser.Strong) {
			t.Error("paragraph after quote lost formatting")
		}
	})
}

func hasInlineKind(in []parser.Inline, kind parser.InlineKind) bool {
	for _, n := range in {
		if n.Kind == kind {
			return true
		}
	}
	return false
}

func TestInlineStreamIncrementalMatchesWhole(t *testing.T) {
	var st State
	src := ""
	chunks := []string{
		"Intro **bold**.\n\n",
		strings.Repeat("*a ", 16000),
		strings.Repeat("*b ", 16768),
		"*c `code` <tag> &amp; $x$ [lbl](url)\n\n",
		"Tail **still bold**.",
	}
	for _, chunk := range chunks {
		src += chunk
		got := st.renderSource(src)
		var fresh State
		want := fresh.renderSource(src)
		if got != want || st.revealWhole != fresh.revealWhole {
			t.Fatalf("incremental diverged at %d bytes (revealWhole=%v want=%v)", len(src), st.revealWhole, fresh.revealWhole)
		}
	}
}

func TestInlineStreamManyBoldsKeepProgressiveReveal(t *testing.T) {
	var st State
	initial := "开头。\n\n" + strings.Repeat("**参数**、**two words**, **alpha** ", 60) + "\n\n"
	src := ui.NewSignal(initial)
	tt := ui.NewTester(func() {
		Reader(&st, src, ReaderOptions{Streaming: func() bool { return true }})
	}, 420, 200)
	defer tt.Close()
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Frame()

	src.Set(initial + strings.Repeat("后续普通流式回复文字不断到达，", 30))
	tt.Frame()
	if st.revealWhole {
		t.Fatal("ordinary bold-heavy stream disabled progressive reveal")
	}
	if st.Revealed() {
		t.Fatal("expected progressive word reveal on ordinary bold-heavy stream")
	}
}

func TestInlineStreamNonParagraphCounterexamplesRevealWhole(t *testing.T) {
	const over = maxInlineDelimiters + 256
	cases := []struct {
		name    string
		ext     parser.Extensions
		initial string
		full    string
	}{
		{
			name:    "link reference definition",
			ext:     parser.Default,
			initial: "plain\n\n",
			full:    "plain\n\n[r]: https://example.org \"" + strings.Repeat("*a ", over) + "target\"\n",
		},
		{
			name:    "type 7 html block",
			ext:     parser.Default,
			initial: "plain\n\n",
			full:    "plain\n\n<span title=\"" + strings.Repeat("*a ", over) + "target\">\n",
		},
		{
			name:    "frontmatter",
			ext:     parser.Default | parser.ExtFrontmatter,
			initial: "",
			full:    "---\ntitle: " + strings.Repeat("*a ", over) + "target\n---\n",
		},
		{
			name:    "table header row",
			ext:     parser.Default,
			initial: "plain\n\n",
			full:    "plain\n\nhead " + strings.Repeat("*a ", over/2+1) + "| " + strings.Repeat("*a ", over/2+1) + "z\n--- | ---\n",
		},
		{
			name:    "footnote definition label",
			ext:     parser.Default,
			initial: "plain\n\n",
			full:    "plain\n\n[^" + strings.Repeat("*", over) + "中]: ok\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st State
			st.Native.Extensions = tc.ext
			src := ui.NewSignal(tc.initial)
			tt := ui.NewTester(func() {
				Reader(&st, src, ReaderOptions{Streaming: func() bool { return true }})
			}, 420, 200)
			defer tt.Close()
			tt.Frame()

			src.Set(tc.full)
			tt.Frame()
			if !st.revealWhole {
				t.Fatal("expected whole-snapshot reveal above delimiter ceiling")
			}
			if !st.Revealed() {
				t.Fatal("non-paragraph burst did not publish as a whole snapshot")
			}
			if st.displaySource != tc.full {
				t.Errorf("non-inline or shallow-cell block was modified: len %d -> %d", len(tc.full), len(st.displaySource))
			}
		})
	}
}

func TestInlineStreamRecoverProgressiveRevealAfterOverLimit(t *testing.T) {
	var st State
	src := ui.NewSignal("start\n\n")
	tt := ui.NewTester(func() {
		Reader(&st, src, ReaderOptions{Streaming: func() bool { return true }})
	}, 420, 200)
	defer tt.Close()
	tt.Frame()

	src.Set("start\n\n" + strings.Repeat("*a ", maxInlineDelimiters+10) + "tail")
	tt.Frame()
	if !st.revealWhole || !st.Revealed() {
		t.Fatalf("over-limit snapshot did not show at once (revealWhole=%v revealed=%v)", st.revealWhole, st.Revealed())
	}

	// Switching back to an ordinary document must immediately restore progressive reveal.
	base := "Normal start. "
	src.Set(base)
	tt.Frame()
	if st.revealWhole {
		t.Fatal("revealWhole stayed sticky after switching back to normal document")
	}

	src.Set(base + strings.Repeat("streaming prose words ", 40))
	tt.Frame()
	if st.revealWhole {
		t.Fatal("revealWhole re-engaged on normal append")
	}
	if st.Revealed() {
		t.Fatal("progressive reveal did not resume after switching back")
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !st.Revealed() {
		t.Fatal("progressive reveal failed to settle")
	}
}
