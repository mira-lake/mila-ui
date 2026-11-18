// Package textdiffcore compares plain text without UI dependencies.
package textdiffcore

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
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
	a, b := tokens(old, words), tokens(next, words)
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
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
	add(Equal, strings.Join(a[:prefix], ""))
	aa, bb := a[prefix:len(a)-suffix], b[prefix:len(b)-suffix]
	// Bound worst-case work deterministically. Common edges have already been
	// removed, so long documents with a small local edit still get fine detail.
	if len(aa)+len(bb) > 8192 || int64(len(aa))*int64(len(bb)) > 1<<20 {
		result.Coarse = true
		add(Delete, strings.Join(aa, ""))
		add(Insert, strings.Join(bb, ""))
	} else {
		ids := map[string]rune{}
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
		left, right := encode(aa), encode(bb)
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
			}
			if op.Type == diffmatchpatch.DiffInsert {
				kind = Insert
			}
			add(kind, text.String())
		}
	}
	add(Equal, strings.Join(a[len(a)-suffix:], ""))
	return result, nil
}

func tokens(text string, words bool) []string {
	var seg segmenter.Segmenter
	seg.InitWithString(text)
	it := seg.GraphemeIterator()
	var out []string
	start, end := 0, 0
	inWord := false
	for it.Next() {
		g := it.Grapheme()
		r := g.Text[0]
		word := words && (unicode.IsLetter(r) || unicode.IsNumber(r)) &&
			!unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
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
			if words && len(g.Text) == 1 && (r == ' ' || r == '\t') && last >= 0 && !hardBreak(out[last]) {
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

func hardBreak(token string) bool {
	switch token {
	case "\r", "\n", "\r\n", "\v", "\f", "\u0085", "\u2028", "\u2029":
		return true
	}
	return false
}
