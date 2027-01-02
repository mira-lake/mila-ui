package textdiffcore

import (
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func verifySegmentUTF8SlicesAndMerge(t *testing.T, old, next string, segs []Segment, requireMerged bool) {
	t.Helper()
	verifySegments(t, old, next, segs)
	oldRunes := []rune(old)
	newRunes := []rune(next)
	for i, s := range segs {
		if !utf8.ValidString(s.Text) {
			t.Fatalf("seg[%d]: invalid UTF-8 %q", i, s.Text)
		}
		if requireMerged && i > 0 && segs[i-1].Kind == s.Kind {
			t.Fatalf("seg[%d]: adjacent same kind %v", i, s.Kind)
		}
		if s.Kind != Insert && string(oldRunes[s.OldStart:s.OldEnd]) != s.Text {
			t.Fatalf("seg[%d]: old rune slice mismatch at [%d:%d]", i, s.OldStart, s.OldEnd)
		}
		if s.Kind != Delete && string(newRunes[s.NewStart:s.NewEnd]) != s.Text {
			t.Fatalf("seg[%d]: new rune slice mismatch at [%d:%d]", i, s.NewStart, s.NewEnd)
		}
	}
}

func FuzzCompareSymmetryAndOracle(f *testing.F) {
	f.Add("hello world.\r\nnext line", "hello worlds.\nnext line", true)
	f.Add("a b c", "a  b\tc", true)
	f.Add("café\u2028中文", "cafe\u0301\u2029中文", false)
	f.Add("", "insert only", true)
	f.Add("same\r\ntext", "same\r\ntext", false)
	f.Add("bad\xffutf8", "ok", true)
	f.Add("x\r\ny", "x\ny", true)

	f.Fuzz(func(t *testing.T, old, next string, words bool) {
		if len(old) > 4096 || len(next) > 4096 {
			return
		}
		r1, err1 := Compare(old, next, words)
		r2, err2 := Compare(next, old, words)
		if !utf8.ValidString(old) || !utf8.ValidString(next) {
			if err1 == nil || err2 == nil {
				t.Fatalf("invalid UTF-8 accepted: err1=%v err2=%v", err1, err2)
			}
			return
		}
		if err1 != nil || err2 != nil {
			t.Fatalf("unexpected Compare error: err1=%v err2=%v", err1, err2)
		}
		if r1.Coarse != r2.Coarse {
			t.Fatalf("asymmetric Coarse flag: Compare(old,next)=%v Compare(next,old)=%v", r1.Coarse, r2.Coarse)
		}

		verifySegmentUTF8SlicesAndMerge(t, old, next, r1.Segments, false)
		verifySegmentUTF8SlicesAndMerge(t, next, old, r2.Segments, false)

		if old == next {
			if r1.Coarse {
				t.Fatal("equal inputs produced Coarse=true")
			}
			if old == "" && len(r1.Segments) != 0 {
				t.Fatalf("empty equal inputs produced segments: %+v", r1.Segments)
			}
			if old != "" && (len(r1.Segments) != 1 || r1.Segments[0].Kind != Equal || r1.Segments[0].Text != old) {
				t.Fatalf("equal inputs produced unexpected segments: %+v", r1.Segments)
			}
		}

		if words && !r1.Coarse {
			before := slices.Clone(r1.Segments)
			ref := RefineWordSegments(r1.Segments)
			if !slices.Equal(r1.Segments, before) {
				t.Fatal("RefineWordSegments mutated caller slice")
			}
			verifySegmentUTF8SlicesAndMerge(t, old, next, ref.Segments, true)
		}
	})
}

func FuzzRefineArbitrarySegments(f *testing.F) {
	f.Add([]byte{0, 1, 2, 0, 2, 0}, "end|. Next|. |foo|bar|baz")
	f.Add([]byte{1, 2, 1, 2, 0, 1}, "a |b | |c |d|e")
	f.Add([]byte{0, 2, 0}, "hello|, world|,")
	f.Add([]byte{2, 2, 1, 1, 0, 0}, "a|b|c|d|e|f")
	f.Add([]byte{0, 2, 0}, "x|.\u0301 tail|.\u0301")

	f.Fuzz(func(t *testing.T, kinds []byte, payload string) {
		if len(payload) > 2048 || !utf8.ValidString(payload) {
			return
		}
		if len(kinds) > 40 {
			kinds = kinds[:40]
		}
		parts := strings.Split(payload, "|")
		n := min(len(kinds), len(parts))
		raw := make([]Segment, 0, n)
		var oldBuf, newBuf strings.Builder
		for i := range n {
			k := Kind(kinds[i] % 3)
			txt := parts[i]
			raw = append(raw, Segment{Kind: k, Text: txt})
			if k != Insert {
				oldBuf.WriteString(txt)
			}
			if k != Delete {
				newBuf.WriteString(txt)
			}
		}
		before := slices.Clone(raw)
		refined := RefineWordSegments(raw)
		if !slices.Equal(raw, before) {
			t.Fatal("RefineWordSegments mutated input segments")
		}
		verifySegmentUTF8SlicesAndMerge(t, oldBuf.String(), newBuf.String(), refined.Segments, true)
	})
}

func FuzzAlignIgnoreWhitespace(f *testing.F) {
	f.Add("  a  b\n\tc\n", "a b\n  c\n")
	f.Add("line1\r\n  line2\r\nline3", "line1\nline2\nline4\nline3")
	f.Add("", "hello\n")
	f.Add("same\nline", "same\nline")
	f.Add("a\nb\nc", "x\ny\na\nb\nc")
	f.Add("  中文\t测试  \nnext", "中文 测试\nnext\n")

	f.Fuzz(func(t *testing.T, oldText, newText string) {
		if len(oldText) > 4096 || len(newText) > 4096 {
			return
		}
		alignedOld, alignedNew := AlignIgnoreWhitespace(oldText, newText)
		if alignedNew != newText {
			t.Fatalf("AlignIgnoreWhitespace altered newText: got=%q want=%q", alignedNew, newText)
		}
		if oldText == "" || newText == "" || oldText == newText {
			if alignedOld != oldText {
				t.Fatalf("trivial input altered oldText: got=%q want=%q", alignedOld, oldText)
			}
			return
		}
		if utf8.ValidString(oldText) && utf8.ValidString(newText) && !utf8.ValidString(alignedOld) {
			t.Fatalf("AlignIgnoreWhitespace produced invalid UTF-8 from valid inputs")
		}

		// Line-by-line canonical content preservation invariant.
		origLines := splitLinesPreserveEnding(oldText)
		gotLines := splitLinesPreserveEnding(alignedOld)
		if len(gotLines) != len(origLines) {
			t.Fatalf("line count changed: got=%d want=%d (old=%q new=%q aligned=%q)",
				len(gotLines), len(origLines), oldText, newText, alignedOld)
		}
		for i := range origLines {
			if canonicalDiffLine(gotLines[i]) != canonicalDiffLine(origLines[i]) {
				t.Fatalf("line %d canonical mismatch: got=%q (canon=%q) want=%q (canon=%q)",
					i, gotLines[i], canonicalDiffLine(gotLines[i]), origLines[i], canonicalDiffLine(origLines[i]))
			}
		}

		// Idempotence: bound the second pass to moderate line counts so very
		// dense mismatching seeds do not double quadratic lookahead cost.
		if len(origLines) <= 256 && len(splitLinesPreserveEnding(newText)) <= 256 {
			alignedOld2, alignedNew2 := AlignIgnoreWhitespace(alignedOld, newText)
			if alignedOld2 != alignedOld || alignedNew2 != newText {
				t.Fatalf("AlignIgnoreWhitespace not idempotent:\nfirst =%q\nsecond=%q\nnew   =%q",
					alignedOld, alignedOld2, newText)
			}
		}
	})
}

func FuzzIndexScopes(f *testing.F) {
	f.Add("package p\n\nfunc alpha() {\n\tx := 1\n}\n", 3)
	f.Add("# Heading\n## Sub\n\n/*\nfunc hidden() {\n*/\nfunc visible() {\n  body()\n}\n", 8)
	f.Add("def compute(\n    a,\n    b): # note\n    return a + b\n", 4)
	f.Add("pub(crate) async unsafe fn run<'a>(x: &'a str) {\n    let s = `raw\nfn fake() {\n`;\n}\n", 4)
	f.Add("export default async function render() {\n  const fn = (a, b) => {\n    return a\n  }\n}\n", 3)
	f.Add(".btn:hover {\n  color: red;\n}\n@media screen {\n  body {\n    margin: 0;\n  }\n}\n", 6)
	f.Add("func "+strings.Repeat("长标识符", 30)+"() {\n  x()\n}\n", 2)

	f.Fuzz(func(t *testing.T, src string, queryLine int) {
		if len(src) > 4096 {
			return
		}
		lines := strings.Split(src, "\n")
		if len(lines) > 200 {
			lines = lines[:200]
		}
		orig := slices.Clone(lines)
		idxNil := IndexScopes(nil, lines)
		if !slices.Equal(lines, orig) {
			t.Fatal("IndexScopes(nil, lines) mutated input lines")
		}

		// Reusing a pre-filled dst slice must agree with nil dst.
		dirtyDst := make([]string, len(lines)+4)
		for i := range dirtyDst {
			dirtyDst[i] = "stale-entry"
		}
		idxReuse := IndexScopes(dirtyDst, lines)

		// In-place consumption must agree with nil dst.
		inPlace := slices.Clone(lines)
		idxInPlace := IndexScopes(inPlace, inPlace)

		// Verify blockCommentLines bounds and strict non-overlap.
		blocks := blockCommentLines(lines)
		for i, b := range blocks {
			if b[0] < 0 || b[0] > b[1] || b[1] > len(lines) {
				t.Fatalf("blockCommentLines[%d] out of range: %v (len=%d)", i, b, len(lines))
			}
			if i > 0 && b[0] < blocks[i-1][1] {
				t.Fatalf("blockCommentLines overlapping/unsorted: %v then %v", blocks[i-1], b)
			}
		}

		validInput := utf8.ValidString(src)
		checkAt := func(line int) {
			h1 := idxNil.Enclosing(line)
			h2 := idxReuse.Enclosing(line)
			h3 := idxInPlace.Enclosing(line)
			if h1 != h2 || h1 != h3 {
				t.Fatalf("Enclosing(%d) mismatch: nil=%q reuse=%q inplace=%q", line, h1, h2, h3)
			}
			if line <= 0 || len(lines) == 0 {
				if h1 != "" {
					t.Fatalf("Enclosing(%d) = %q, want empty", line, h1)
				}
			}
			if validInput && !utf8.ValidString(h1) {
				t.Fatalf("Enclosing(%d) tore UTF-8: %q", line, h1)
			}
			if utf8.RuneCountInString(h1) > maxScopeRunes {
				t.Fatalf("Enclosing(%d) exceeded maxScopeRunes (%d): %q", line, maxScopeRunes, h1)
			}
		}

		for i := -2; i <= len(lines)+2; i++ {
			checkAt(i)
		}
		checkAt(queryLine)
		checkAt(math.MinInt)
		checkAt(math.MaxInt)

		if len(lines) > 0 {
			if idxNil.Enclosing(len(lines)+10) != idxNil.Enclosing(len(lines)) {
				t.Fatal("Enclosing past end did not clamp to last line")
			}
		}
	})
}
