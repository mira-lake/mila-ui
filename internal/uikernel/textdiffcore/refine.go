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
	var out segmentRuns
	budget := refinementBudget{maxFineTokenSum, maxFineTokenProduct}
	coarse := false

	for i := 0; i < len(raw); {
		if raw[i].Kind == Equal {
			out.add(Equal, raw[i].Text)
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
			out.add(Delete, delText)
			out.add(Insert, insText)
			continue
		}
		pairSegs, pairCoarse := budget.refineChangedPair(delText, insText)
		coarse = coarse || pairCoarse
		for _, seg := range pairSegs {
			out.add(seg.Kind, seg.Text)
		}
	}

	segments := shiftTrailingPunctuationInsertions(out.finish())
	assignRuneRanges(segments)
	return Result{Segments: segments, Coarse: coarse}
}

// segmentRuns coalesces adjacent pieces, allocating a builder buffer only
// when a run has more than one piece.
type segmentRuns struct {
	segments []Segment
	joined   strings.Builder
}

func (r *segmentRuns) add(kind Kind, text string) {
	if text == "" {
		return
	}
	if n := len(r.segments); n > 0 && r.segments[n-1].Kind == kind {
		if r.joined.Len() == 0 {
			r.joined.WriteString(r.segments[n-1].Text)
		}
		r.joined.WriteString(text)
		return
	}
	r.finish()
	r.segments = append(r.segments, Segment{Kind: kind, Text: text})
}

func (r *segmentRuns) finish() []Segment {
	if r.joined.Len() != 0 {
		r.segments[len(r.segments)-1].Text = r.joined.String()
		r.joined.Reset()
	}
	return r.segments
}

// All changed pairs in a comparison share the same work limits.
type refinementBudget struct {
	tokens  int
	product int64
}

func (budget *refinementBudget) spend(a, b int) bool {
	cost := int64(a) * int64(b)
	if a+b > budget.tokens || cost > budget.product {
		*budget = refinementBudget{}
		return false
	}
	budget.tokens -= a + b
	budget.product -= cost
	return true
}

func (budget *refinementBudget) refineChangedPair(delText, insText string) ([]Segment, bool) {
	// Once the budget is exhausted only shared edges can refine the pair.
	if (budget.tokens == 0 || budget.product == 0) && delText[0] != insText[0] && delText[len(delText)-1] != insText[len(insText)-1] {
		return []Segment{{Kind: Delete, Text: delText}, {Kind: Insert, Text: insText}}, true
	}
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
	case !budget.spend(len(a), len(b)):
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
		var g group
		var delBuf, insBuf strings.Builder
		for i < len(segs) && segs[i].Kind != Equal {
			s := segs[i]
			dst, buf := &g.ins, &insBuf
			if s.Kind == Delete {
				dst, buf = &g.del, &delBuf
			}
			if *dst == "" {
				*dst = s.Text
			} else if s.Text != "" {
				if buf.Len() == 0 {
					buf.WriteString(*dst)
				}
				buf.WriteString(s.Text)
				*dst = buf.String()
			}
			g.hasText = g.hasText || !isWhitespaceOnly(s.Text)
			i++
		}
		groups = append(groups, g)
	}

	out := make([]Segment, 0, len(segs))
	for i := 0; i < len(groups); i++ {
		g := groups[i]
		if g.unchanged {
			out = append(out, Segment{Kind: Equal, Text: g.text})
			continue
		}
		var del, ins strings.Builder
		for g.hasText && i+2 < len(groups) {
			gap, next := groups[i+1], groups[i+2]
			if !gap.unchanged || !isHorizontalSpaceOnly(gap.text) || next.unchanged || !next.hasText {
				break
			}
			if del.Len() == 0 {
				del.WriteString(g.del)
				ins.WriteString(g.ins)
			}
			del.WriteString(gap.text)
			del.WriteString(next.del)
			ins.WriteString(gap.text)
			ins.WriteString(next.ins)
			i += 2
		}
		if del.Len() != 0 {
			g.del, g.ins = del.String(), ins.String()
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
		p, _ := utf8.DecodeRuneInString(ins)
		if !unicode.IsPunct(p) {
			continue
		}
		nextFirst, _ := utf8.DecodeRuneInString(next)
		if nextFirst != p {
			continue
		}
		insLead := firstGrapheme(ins)
		if insLead == "" || len(insLead) >= len(ins) {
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
	out := segmentRuns{segments: segs[:0]}
	for _, s := range segs {
		out.add(s.Kind, s.Text)
	}
	return out.finish()
}

func firstGrapheme(s string) string {
	if s == "" {
		return ""
	}
	if s[0] < utf8.RuneSelf && (len(s) == 1 || s[1] < utf8.RuneSelf) && !strings.HasPrefix(s, "\r\n") {
		return s[:1]
	}
	const window = 64
	if len(s) > window {
		end := window
		for end > 0 && !utf8.RuneStart(s[end]) {
			end--
		}
		if first := segmentedFirst(s[:end]); len(first) < end {
			return first
		}
	}
	return segmentedFirst(s)
}

func segmentedFirst(s string) string {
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
