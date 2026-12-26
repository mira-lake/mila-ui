// Package textdiffcore compares plain text without UI dependencies.
package textdiffcore

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/sergi/go-diff/diffmatchpatch"
)

// Kind describes a run in a comparison.
type Kind int

const (
	Equal Kind = iota
	Delete
	Insert
)

// Segment retains exact text and half-open rune offsets into both inputs.
type Segment struct {
	Kind                               Kind
	Text                               string
	OldStart, OldEnd, NewStart, NewEnd int
}

// Result contains ordered segments and reports a bounded coarse comparison.
type Result struct {
	Segments []Segment
	Coarse   bool
}

// Compare compares UTF-8 text. Word mode groups non-CJK letters and numbers;
// other units remain Unicode grapheme clusters. Word tokens include following
// spaces and tabs so whitespace alone cannot align unrelated words. It never
// normalizes whitespace.
func Compare(old, next string, words bool) (Result, error) {
	if len(old) > 256<<10 || len(next) > 256<<10 {
		return Result{}, errors.New("textdiff: each input must be at most 256 KiB")
	}
	if !utf8.ValidString(old) || !utf8.ValidString(next) {
		return Result{}, errors.New("textdiff: inputs must be valid UTF-8")
	}
	if old == next {
		if old == "" {
			return Result{}, nil
		}
		n := utf8.RuneCountInString(old)
		return Result{Segments: []Segment{{Kind: Equal, Text: old, OldEnd: n, NewEnd: n}}}, nil
	}
	prefix, suffix := commonLineEdges(old, next)
	a := tokens(old[prefix:len(old)-suffix], words)
	b := tokens(next[prefix:len(next)-suffix], words)
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		prefix += len(a[0])
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		suffix += len(a[len(a)-1])
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	var result Result
	oldAt, newAt := 0, 0
	add := func(kind Kind, text string) {
		if text == "" {
			return
		}
		s := Segment{Kind: kind, Text: text, OldStart: oldAt, NewStart: newAt}
		n := utf8.RuneCountInString(text)
		if kind != Insert {
			oldAt += n
		}
		if kind != Delete {
			newAt += n
		}
		s.OldEnd, s.NewEnd = oldAt, newAt
		result.Segments = append(result.Segments, s)
	}
	add(Equal, old[:prefix])
	// Bound worst-case work deterministically. Common edges have already been
	// removed, so long documents with a small local edit still get fine detail.
	if exceedsFineBudget(a, b) {
		result.Coarse = true
		add(Delete, old[prefix:len(old)-suffix])
		add(Insert, next[prefix:len(next)-suffix])
	} else {
		// Discard tentative gaps if a later word differs.
		n, at := len(result.Segments), oldAt
		if !words || !alignWordGaps(a, b, old[prefix:len(old)-suffix], next[prefix:len(next)-suffix], add) {
			result.Segments = result.Segments[:n]
			oldAt, newAt = at, at
			diffEncodedTokens(a, b, add)
		}
	}
	add(Equal, old[len(old)-suffix:])
	return result, nil
}

const (
	maxFineTokenSum     = 8192
	maxFineTokenProduct = 1 << 20
)

func exceedsFineBudget(a, b []string) bool {
	return len(a)+len(b) > maxFineTokenSum || int64(len(a))*int64(len(b)) > maxFineTokenProduct
}

type wordCursor struct {
	tokens   []string
	trailing int
	boundary segmenter.Segmenter
}

// advance skips complete whitespace tokens and detaches only spaces and
// tabs added by tokenize. A space with a combining mark stays intact.
//
//go:noinline
func (c *wordCursor) advance() (word string, gap int) {
	gap = c.trailing
	for len(c.tokens) > 0 {
		t := c.tokens[0]
		c.tokens = c.tokens[1:]
		if strings.TrimSpace(t) == "" {
			gap += len(t)
			continue
		}
		word = strings.TrimRight(t, " \t")
		// Only the boundary after the final rune can join the first
		// space to a Unicode prepend character. Reuse the two-rune buffer.
		if len(word) < len(t) && t[len(word)] == ' ' && t[len(word)-1] >= utf8.RuneSelf {
			_, n := utf8.DecodeLastRuneInString(word)
			c.boundary.InitWithString(t[len(word)-n : len(word)+1])
			it := c.boundary.GraphemeIterator()
			if it.Next() && len(it.Grapheme().Text) == 2 {
				word = t[:len(word)+1]
			}
		}
		c.trailing = len(t) - len(word)
		return word, gap
	}
	return "", gap
}

// Match repeated words by occurrence before attached whitespace can
// shift an anchor. Unchanged text stays in contiguous source slices.
func alignWordGaps(a, b []string, old, next string, add func(Kind, string)) bool {
	left, right := wordCursor{tokens: a}, wordCursor{tokens: b}
	start, x, y := 0, 0, 0
	for {
		word, i := left.advance()
		other, j := right.advance()
		if word != other {
			return false
		}
		if old[x:x+i] != next[y:y+j] {
			add(Equal, old[start:x])
			add(Delete, old[x:x+i])
			add(Insert, next[y:y+j])
			start = x + i
		}
		x += i + len(word)
		y += j + len(word)
		if word == "" {
			add(Equal, old[start:x])
			return true
		}
	}
}

func diffEncodedTokens(a, b []string, emit func(Kind, string)) {
	ids := make(map[string]rune, min(len(a)+len(b), 256))
	// The 8,192-token bound keeps IDs below the surrogate range.
	texts := []string{""}
	encode := func(tokens []string) []rune {
		out := make([]rune, len(tokens))
		for i, token := range tokens {
			id, ok := ids[token]
			if !ok {
				id = rune(len(texts))
				texts = append(texts, token)
				ids[token] = id
			}
			out[i] = id
		}
		return out
	}
	left, right := encode(a), encode(b)
	dmp := diffmatchpatch.New()
	dmp.DiffTimeout = 0 // The work bound above makes output deterministic.
	for _, op := range dmp.DiffMainRunes(left, right, false) {
		var text strings.Builder
		for _, id := range op.Text {
			text.WriteString(texts[id])
		}
		kind := Equal
		if op.Type == diffmatchpatch.DiffDelete {
			kind = Delete
		} else if op.Type == diffmatchpatch.DiffInsert {
			kind = Insert
		}
		emit(kind, text.String())
	}
}

// commonLineEdges returns byte lengths of equal text that can be skipped
// before tokenization. A hard line break separates both graphemes and words.
func commonLineEdges(old, next string) (prefix, suffix int) {
	limit := min(len(old), len(next))
	head, tail := 0, 0
	for head < limit && old[head] == next[head] {
		head++
	}
	// Reserve the entire common byte prefix. Its last partial line can still
	// contain matching tokens, which take precedence over suffix matches.
	for tail < limit-head && old[len(old)-1-tail] == next[len(next)-1-tail] {
		tail++
	}

	// Cut before a hard break, except for LF. Cutting after LF keeps a CRLF
	// together even when only its CR or LF is shared by both texts.
	boundary := func(text string, i int) int {
		if text[i] == '\n' {
			return i + 1
		}
		return i
	}
	if i := strings.LastIndexAny(old[:head], lineBreakRunes); i >= 0 {
		prefix = boundary(old, i)
	}
	trailing := old[len(old)-tail:]
	if i := strings.IndexAny(trailing, lineBreakRunes); i >= 0 {
		suffix = len(trailing) - boundary(trailing, i)
	}
	return prefix, suffix
}

func tokens(text string, words bool) []string {
	return tokenize(text, words, words)
}

func tokenize(text string, words, attachSpace bool) []string {
	var seg segmenter.Segmenter
	seg.InitWithString(text)
	it := seg.GraphemeIterator()
	var out []string
	start, end := 0, 0
	inWord := false
	for it.Next() {
		g := it.Grapheme()
		r := g.Text[0]
		word := words && (unicode.IsLetter(r) || unicode.IsNumber(r)) && !kernelbase.IsCJKWordRune(r)
		if word && inWord {
			end = g.OffsetInBytes + g.LengthInBytes
			continue
		}
		if inWord {
			out = append(out, text[start:end])
		}
		start, end, inWord = g.OffsetInBytes, g.OffsetInBytes+g.LengthInBytes, word
		if !word {
			last := len(out) - 1
			if attachSpace && len(g.Text) == 1 && (r == ' ' || r == '\t') && last >= 0 && !hardBreak(out[last]) {
				// Extend the original slice, rather than repeatedly copying a
				// long run of whitespace. Line boundaries stay separate.
				out[last] = text[start-len(out[last]) : end]
			} else {
				out = append(out, text[start:end])
			}
		}
	}
	if inWord {
		out = append(out, text[start:end])
	}
	return out
}

const lineBreakRunes = "\r\n\v\f\u0085\u2028\u2029"

func hardBreak(token string) bool {
	r, size := utf8.DecodeRuneInString(token)
	return token == "\r\n" || size == len(token) && strings.ContainsRune(lineBreakRunes, r)
}
