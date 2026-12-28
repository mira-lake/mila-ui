package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// maxInlineNestingDepth bounds concurrent active inline emphasis and bracket
// openers passed to the native Markdown parser so pathological deeply nested
// input cannot overflow the recursive inline parser or span renderer stack.
// Normal Markdown up to this nesting depth is passed through verbatim.
const (
	maxInlineNestingDepth = 64
	maxGuardBackticks     = 1000
)

type guardOpener struct {
	ch   byte
	n    int
	orig int
}

// Parse block boundaries only. The native inline pass recursively visits
// nested children, so limit openers before asking for any inline trees.
func (st *State) guardDepth(source string) string {
	if len(source) <= maxInlineNestingDepth || strings.Count(source, "[")+strings.Count(source, "*")+strings.Count(source, "_")+strings.Count(source, "~") <= maxInlineNestingDepth {
		return source
	}
	doc := st.parsePrefix(&st.beforeBreaks, source)
	var out strings.Builder
	var copied int
	var stack []guardOpener
	var escapes []int
	var backticks [maxGuardBackticks + 1]int
	escapeAt := func(pos int) {
		if copied == 0 && out.Len() == 0 {
			out.Grow(len(source) + 64)
		}
		out.WriteString(source[copied:pos])
		out.WriteByte('\\')
		out.WriteByte(source[pos])
		copied = pos + 1
	}

	for idx := 1; idx < doc.Len(); idx++ {
		b := doc.Block(idx)
		if b.Kind != parser.Paragraph && b.Kind != parser.TableCell && b.Kind != parser.Heading {
			continue
		}
		var split bool
		stack, escapes, split = guardBlock(source, b.Start, b.End, doc.Extensions(), stack, escapes, &backticks, 2)
		if split {
			stack, escapes, _ = guardBlock(source, b.Start, b.End, doc.Extensions(), stack, escapes, &backticks, 1)
		}
		for _, pos := range escapes {
			escapeAt(pos)
		}
	}
	if copied == 0 && out.Len() == 0 {
		return source
	}
	out.WriteString(source[copied:])
	return out.String()
}

func findLineBackticks(source string, from, end, runLen int, backticks *[maxGuardBackticks + 1]int, scanned *bool) int {
	if runLen > maxGuardBackticks {
		return 0
	}
	if *scanned && backticks[runLen] < from {
		return 0
	}
	for j := from; j < end; {
		rel := strings.IndexByte(source[j:end], '`')
		if rel < 0 {
			break
		}
		j += rel
		k := j
		for k < end && source[k] == '`' {
			k++
		}
		m := k - j
		if m <= maxGuardBackticks && !*scanned {
			backticks[m] = j
		}
		if m == runLen {
			return k
		}
		j = k
	}
	*scanned = true
	return 0
}

func asciiDigit(c byte) bool   { return c >= '0' && c <= '9' }
func asciiLetter(c byte) bool  { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isASCIIAlnum(c byte) bool { return asciiLetter(c) || asciiDigit(c) }

func guardBlock(source string, scanFrom, contentEnd int, ext parser.Extensions, stack []guardOpener, escapes []int, backticks *[maxGuardBackticks + 1]int, unit int) ([]guardOpener, []int, bool) {
	cost := func(n int) int { return (n + unit - 1) / unit }

	stack = stack[:0]
	escapes = escapes[:0]
	depth := 0
	var atoms inlineAtoms
	scannedBackticks := false
	for i := scanFrom; i < contentEnd; {
		c := source[i]
		switch c {
		case '\\', '$':
			if n := atoms.math(source[i:contentEnd], ext); n > 0 {
				i += n
			} else if c == '\\' && i+1 < contentEnd {
				i += 2
			} else {
				i++
			}
		case '`':
			runStart := i
			for i < contentEnd && source[i] == '`' {
				i++
			}
			runLen := i - runStart
			if closePos := findLineBackticks(source, i, contentEnd, runLen, backticks, &scannedBackticks); closePos > 0 {
				i = closePos
			}
		case '<':
			i += max(1, atoms.angle(source[i:contentEnd]))
		case '[':
			if depth >= maxInlineNestingDepth {
				escapes = append(escapes, i)
			} else {
				stack = append(stack, guardOpener{ch: '[', n: 1, orig: 1})
				depth++
			}
			i++
		case ']':
			for j := len(stack) - 1; j >= 0; j-- {
				if stack[j].ch == '[' {
					// A literal closing bracket does not finish any emphasis
					// inside it. Only the inline parser can resolve references.
					stack = append(stack[:j], stack[j+1:]...)
					depth--
					if i+1 < contentEnd && source[i+1] == '(' {
						i += inlineLinkTail(source[i+1 : contentEnd])
					}
					break
				}
			}
			i++
		case '*', '_', '~':
			runStart := i
			for i < contentEnd && source[i] == c {
				i++
			}
			runLen := i - runStart
			if c == '~' && runLen > 2 {
				continue
			}
			prev, next := ' ', ' '
			if runStart > scanFrom {
				prev, _ = utf8.DecodeLastRuneInString(source[scanFrom:runStart])
			}
			if i < contentEnd {
				next, _ = utf8.DecodeRuneInString(source[i:contentEnd])
			}
			ps, ns := unicode.IsSpace(prev), unicode.IsSpace(next)
			pp, np := unicode.IsPunct(prev) || unicode.IsSymbol(prev), unicode.IsPunct(next) || unicode.IsSymbol(next)
			canOpen, canClose := !ns && (!np || ps || pp), !ps && (!pp || ns || np)
			if c == '_' {
				canOpen, canClose = canOpen && (!canClose || pp), canClose && (!canOpen || np)
			} else if (c == '*' || runLen > 1) && (emphasisCJK(prev) || emphasisCJK(next)) {
				canOpen, canClose = !ns, !ps
			}
			if !canOpen && !canClose {
				continue
			}
			rem := runLen
			if canClose {
				for rem > 0 && len(stack) > 0 {
					matchedIdx := -1
					for j := len(stack) - 1; j >= 0; j-- {
						if stack[j].ch == '[' {
							break
						}
						if stack[j].ch == c && (!canOpen || stack[j].orig == runLen) {
							matchedIdx = j
							break
						}
					}
					if matchedIdx < 0 {
						break
					}
					for k := matchedIdx + 1; k < len(stack); k++ {
						depth -= cost(stack[k].n)
					}
					stack = stack[:matchedIdx+1]
					use := 1
					if stack[matchedIdx].n >= 2 && rem >= 2 {
						use = 2
					}
					// A single closer can split a potential strong pair. Recheck
					// this block charging markers individually in that case.
					if use == 1 && stack[matchedIdx].n%2 == 0 && unit == 2 {
						return stack, escapes, true
					}
					stack[matchedIdx].n -= use
					depth -= cost(stack[matchedIdx].n+use) - cost(stack[matchedIdx].n)
					rem -= use
					if stack[matchedIdx].n <= 0 {
						stack = stack[:matchedIdx]
					}
				}
			}
			if rem > 0 && canOpen {
				keep := min(rem, max(0, unit*(maxInlineNestingDepth-depth)))
				if keep > 0 {
					stack = append(stack, guardOpener{ch: c, n: keep, orig: runLen})
					depth += cost(keep)
				}
				for pos := i - (rem - keep); pos < i; pos++ {
					escapes = append(escapes, pos)
				}
			}
		default:
			i++
		}
	}
	return stack, escapes, false
}

func emphasisCJK(r rune) bool {
	if r < 0x2018 {
		return false
	}
	return r <= 0x201f || r >= 0x3000 && r <= 0x303f || r >= 0xff00 && r <= 0xffef ||
		unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana)
}
