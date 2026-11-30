package textdiffcore

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
)

// RefineWordSegments performs a second pass over contiguous changed hunks from
// a non-coarse word comparison, separating spaces and tabs from preceding words
// and punctuation so appending text after punctuation or changing whitespace
// into a line break preserves the unchanged prefix token while collapsing
// isolated horizontal spaces sandwiched between non-whitespace rewrites.
func RefineWordSegments(raw []Segment) Result {
	var out []Segment
	coarse := false
	appendSeg := func(kind Kind, text string) {
		if text == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Kind == kind {
			out[n-1].Text += text
			return
		}
		out = append(out, Segment{Kind: kind, Text: text})
	}

	for i := 0; i < len(raw); {
		if raw[i].Kind == Equal {
			appendSeg(Equal, raw[i].Text)
			i++
			continue
		}
		var delBuf, insBuf strings.Builder
		for i < len(raw) && raw[i].Kind != Equal {
			if raw[i].Kind == Delete {
				delBuf.WriteString(raw[i].Text)
			} else {
				insBuf.WriteString(raw[i].Text)
			}
			i++
		}
		delText, insText := delBuf.String(), insBuf.String()
		if delText == "" || insText == "" {
			appendSeg(Delete, delText)
			appendSeg(Insert, insText)
			continue
		}
		pairSegs, pairCoarse := refineChangedPair(delText, insText)
		coarse = coarse || pairCoarse
		for _, seg := range pairSegs {
			appendSeg(seg.Kind, seg.Text)
		}
	}

	out = shiftTrailingPunctuationInsertions(out)
	assignRuneRanges(out)
	return Result{Segments: out, Coarse: coarse}
}

func refineChangedPair(delText, insText string) ([]Segment, bool) {
	a := tokenize(delText, true, false)
	b := tokenize(insText, true, false)

	var prefixBuf strings.Builder
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		prefixBuf.WriteString(a[0])
		a, b = a[1:], b[1:]
	}
	suffixStart := len(a)
	for suffixStart > 0 && len(b) > 0 && a[suffixStart-1] == b[len(b)-1] {
		suffixStart--
		b = b[:len(b)-1]
	}
	suffixTokens := a[suffixStart:]
	a = a[:suffixStart]

	var out []Segment
	coarse := false
	if prefixBuf.Len() > 0 {
		out = append(out, Segment{Kind: Equal, Text: prefixBuf.String()})
	}
	switch {
	case len(a) == 0 && len(b) == 0:
	case len(a) == 0:
		out = append(out, Segment{Kind: Insert, Text: strings.Join(b, "")})
	case len(b) == 0:
		out = append(out, Segment{Kind: Delete, Text: strings.Join(a, "")})
	case exceedsFineBudget(a, b):
		coarse = true
		out = append(out, Segment{Kind: Delete, Text: strings.Join(a, "")}, Segment{Kind: Insert, Text: strings.Join(b, "")})
	default:
		var middle []Segment
		diffEncodedTokens(a, b, func(kind Kind, text string) {
			middle = append(middle, Segment{Kind: kind, Text: text})
		})
		out = append(out, collapseSandwichedSpace(middle)...)
	}
	if len(suffixTokens) > 0 {
		out = append(out, Segment{Kind: Equal, Text: strings.Join(suffixTokens, "")})
	}
	return out, coarse
}

// collapseSandwichedSpace prevents isolated spaces or tabs from fragmenting
// multi-word replacements when both surrounding changes contain non-whitespace.
func collapseSandwichedSpace(segs []Segment) []Segment {
	type group struct {
		unchanged bool
		text      string
		del, ins  string
		hasText   bool
	}
	var groups []group
	for i := 0; i < len(segs); {
		if segs[i].Kind == Equal {
			groups = append(groups, group{unchanged: true, text: segs[i].Text})
			i++
			continue
		}
		var delBuf, insBuf strings.Builder
		hasText := false
		for i < len(segs) && segs[i].Kind != Equal {
			if segs[i].Kind == Delete {
				delBuf.WriteString(segs[i].Text)
			} else {
				insBuf.WriteString(segs[i].Text)
			}
			if !isWhitespaceOnly(segs[i].Text) {
				hasText = true
			}
			i++
		}
		groups = append(groups, group{del: delBuf.String(), ins: insBuf.String(), hasText: hasText})
	}

	var merged []group
	for i := 0; i < len(groups); i++ {
		g := groups[i]
		if g.unchanged && isHorizontalSpaceOnly(g.text) && len(merged) > 0 && i+1 < len(groups) {
			prev := &merged[len(merged)-1]
			next := groups[i+1]
			if !prev.unchanged && !next.unchanged && prev.hasText && next.hasText {
				prev.del += g.text + next.del
				prev.ins += g.text + next.ins
				prev.hasText = true
				i++
				continue
			}
		}
		merged = append(merged, g)
	}

	out := make([]Segment, 0, len(segs))
	for _, g := range merged {
		if g.unchanged {
			out = append(out, Segment{Kind: Equal, Text: g.text})
			continue
		}
		if g.del != "" {
			out = append(out, Segment{Kind: Delete, Text: g.del})
		}
		if g.ins != "" {
			out = append(out, Segment{Kind: Insert, Text: g.ins})
		}
	}
	return out
}

// shiftTrailingPunctuationInsertions shifts an insertion like
// Equal("end") + Insert(". Next") + Equal(".") to
// Equal("end.") + Insert(" Next.") so appended sentences keep the
// original sentence-ending punctuation unchanged without splitting a grapheme
// cluster (such as punctuation followed by a combining mark).
func shiftTrailingPunctuationInsertions(segs []Segment) []Segment {
	for i := 1; i+1 < len(segs); i++ {
		if segs[i].Kind != Insert || segs[i-1].Kind != Equal || segs[i+1].Kind != Equal {
			continue
		}
		prev, ins, next := segs[i-1].Text, segs[i].Text, segs[i+1].Text
		if prev == "" || next == "" || endsWithSpace(prev) {
			continue
		}
		insLead := firstGrapheme(ins)
		if insLead == "" || len(insLead) >= len(ins) {
			continue
		}
		p, _ := utf8.DecodeRuneInString(insLead)
		if !unicode.IsPunct(p) {
			continue
		}
		after, _ := utf8.DecodeRuneInString(ins[len(insLead):])
		if after != ' ' && after != '\t' && after != '\n' && after != '\r' {
			continue
		}
		nextLead := firstGrapheme(next)
		if nextLead != insLead {
			continue
		}
		segs[i-1].Text = prev + insLead
		segs[i].Text = ins[len(insLead):] + insLead
		segs[i+1].Text = next[len(insLead):]
	}
	out := segs[:0]
	for _, s := range segs {
		if s.Text == "" {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Kind == s.Kind {
			out[n-1].Text += s.Text
			continue
		}
		out = append(out, s)
	}
	return out
}

func firstGrapheme(s string) string {
	if s == "" {
		return ""
	}
	var seg segmenter.Segmenter
	seg.InitWithString(s)
	it := seg.GraphemeIterator()
	if !it.Next() {
		return ""
	}
	g := it.Grapheme()
	return s[g.OffsetInBytes : g.OffsetInBytes+g.LengthInBytes]
}

func assignRuneRanges(segs []Segment) {
	oldAt, newAt := 0, 0
	for i := range segs {
		n := utf8.RuneCountInString(segs[i].Text)
		segs[i].OldStart, segs[i].NewStart = oldAt, newAt
		if segs[i].Kind != Insert {
			oldAt += n
		}
		if segs[i].Kind != Delete {
			newAt += n
		}
		segs[i].OldEnd, segs[i].NewEnd = oldAt, newAt
	}
}

func isHorizontalSpaceOnly(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}

func isWhitespaceOnly(s string) bool {
	return strings.Trim(s, " \t\r\n") == ""
}

func endsWithSpace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
}
