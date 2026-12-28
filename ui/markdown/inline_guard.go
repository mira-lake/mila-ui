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
	n, orig                   int
	ch                        byte
	canClose, image, inactive bool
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
	var open [maxInlineNestingDepth]guardOpener
	var escapes []int
	var backticks [maxGuardBackticks + 1]int
	for idx := 1; idx < doc.Len(); idx++ {
		b := doc.Block(idx)
		if b.Kind != parser.Paragraph && b.Kind != parser.TableCell && b.Kind != parser.Heading {
			continue
		}
		for unit := 2; unit > 0; unit-- {
			var split bool
			escapes, split = guardBlock(source[b.Start:b.End], doc.Extensions(), open[:0], escapes, &backticks, unit)
			if !split {
				break
			}
		}
		for _, offset := range escapes {
			pos := b.Start + offset
			if copied == 0 {
				out.Grow(len(source) + 64)
			}
			out.WriteString(source[copied:pos])
			out.WriteByte('\\')
			out.WriteByte(source[pos])
			copied = pos + 1
		}
	}
	if copied == 0 {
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

func guardBlock(source string, ext parser.Extensions, stack []guardOpener, escapes []int, backticks *[maxGuardBackticks + 1]int, unit int) ([]int, bool) {
	contentEnd := len(source)

	escapes = escapes[:0]
	depth := 0
	var atoms inlineAtoms
	scannedBackticks := false
	for i := 0; i < contentEnd; {
		c := source[i]
		switch c {
		case '\\', '$':
			if n := atoms.math(source[i:], ext); n > 0 {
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
			i += max(1, atoms.angle(source[i:]))
		case '!', '[':
			// Consume the image prefix here, so a backslash-escaped bang
			// leaves a normal link opener.
			if c == '!' {
				i++
				if i >= contentEnd || source[i] != '[' {
					continue
				}
			}
			if depth >= maxInlineNestingDepth {
				escapes = append(escapes, i)
			} else {
				stack = append(stack, guardOpener{ch: '[', n: 1, image: c == '!'})
				depth++
			}
			i++
		case ']':
			i++
			for j := len(stack) - 1; j >= 0; j-- {
				op := stack[j]
				if op.ch != '[' {
					continue
				}
				depth--
				if !op.inactive && i < contentEnd && source[i] == '(' {
					if n := inlineLinkTail(source[i:]); n > 0 {
						i += n
						// Emphasis inside a resolved label cannot pair outside it.
						for _, inner := range stack[j+1:] {
							depth -= (inner.n + unit - 1) / unit
						}
						stack = stack[:j]
						if !op.image {
							for k := range stack {
								if stack[k].ch == '[' && !stack[k].image {
									stack[k].inactive = true
								}
							}
						}
						break
					}
				}
				// Literal brackets leave the emphasis delimiters active.
				stack = append(stack[:j], stack[j+1:]...)
				break
			}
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
			if runStart > 0 {
				prev, _ = utf8.DecodeLastRuneInString(source[:runStart])
			}
			if i < contentEnd {
				next, _ = utf8.DecodeRuneInString(source[i:])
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
						op := &stack[j]
						// A dual-purpose run cannot pair across a multiple of three
						// unless both original runs are multiples of three.
						odd := (canOpen || op.canClose) && runLen%3 != 0 && (op.orig+runLen)%3 == 0
						if op.ch == c && !odd {
							matchedIdx = j
							break
						}
					}
					if matchedIdx < 0 {
						break
					}
					for k := matchedIdx + 1; k < len(stack); k++ {
						depth -= (stack[k].n + unit - 1) / unit
					}
					stack = stack[:matchedIdx+1]
					op := &stack[matchedIdx]
					use := min(op.n, rem)
					if c == '~' {
						use = op.n
						rem = 0
					} else {
						// An odd number of markers can split a strong pair.
						// Recheck with individual markers if that happens.
						if unit == 2 && use%2 == 1 && op.n%2 == 0 {
							return escapes, true
						}
						rem -= use
					}
					op.n -= use
					depth -= (use + unit - 1) / unit
					if stack[matchedIdx].n <= 0 {
						stack = stack[:matchedIdx]
					}
				}
			}
			if rem > 0 && canOpen {
				keep := min(rem, max(0, unit*(maxInlineNestingDepth-depth)))
				if keep > 0 {
					stack = append(stack, guardOpener{ch: c, n: keep, orig: runLen, canClose: canClose})
					depth += (keep + unit - 1) / unit
				}
				for pos := i - (rem - keep); pos < i; pos++ {
					escapes = append(escapes, pos)
				}
			}
		default:
			i++
		}
	}
	return escapes, false
}

func emphasisCJK(r rune) bool {
	if r < 0x2018 {
		return false
	}
	return r <= 0x201f || r >= 0x3000 && r <= 0x303f || r >= 0xff00 && r <= 0xffef ||
		unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana)
}
