package textdiff

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
	"github.com/sergi/go-diff/diffmatchpatch"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
)

// Granularity chooses the units used to compare text.
type Granularity int

const (
	// Words compares non-CJK letter/number runs as words, keeps punctuation
	// and whitespace tokens distinct so trailing spaces do not invalidate
	// unchanged words or punctuation, and compares CJK by grapheme.
	Words Granularity = iota
	// Characters compares Unicode grapheme clusters, keeping emoji intact.
	Characters
)

// Kind describes a segment's relationship to the two source strings.
type Kind int

const (
	// Unchanged appears in both source strings.
	Unchanged Kind = iota
	// Deleted appears only in the original string.
	Deleted
	// Inserted appears only in the replacement string.
	Inserted
)

// Segment contains exact text and half-open rune offsets into both inputs.
// A deleted segment has an empty replacement range; an inserted segment has
// an empty original range. These are rune offsets, not UTF-8 bytes or UTF-16.
type Segment struct {
	Kind                               Kind
	Text                               string
	OldStart, OldEnd, NewStart, NewEnd int
}

// Comparison is an immutable plain-text snapshot, safe to share between views.
// Its zero value compares two empty strings. Construct outside the render loop.
type Comparison struct {
	original, replacement string
	segments              []Segment
	wsText                []string
	coarse                bool
}

// Compare creates a comparison without normalizing whitespace or line endings.
// It rejects invalid UTF-8, unknown granularity and inputs above 256 KiB each.
// Large changed regions use a coarse replacement with common edges preserved;
// Coarse reports that choice. Input strings are never truncated. Compute large
// comparisons off the UI thread and publish to the original document owner.
func Compare(original, replacement string, granularity Granularity) (*Comparison, error) {
	if granularity != Words && granularity != Characters {
		return nil, fmt.Errorf("textdiff: unknown granularity %d", granularity)
	}
	r, err := textdiffcore.Compare(original, replacement, granularity == Words)
	if err != nil {
		return nil, err
	}
	c := &Comparison{original: original, replacement: replacement, coarse: r.Coarse}
	if len(r.Segments) > 0 {
		if granularity == Words && !r.Coarse {
			segs, refinedCoarse := refineWordSegments(r.Segments)
			c.segments = segs
			c.coarse = r.Coarse || refinedCoarse
		} else {
			c.segments = make([]Segment, len(r.Segments))
			for i, s := range r.Segments {
				c.segments[i] = Segment{Kind: Kind(s.Kind), Text: s.Text, OldStart: s.OldStart, OldEnd: s.OldEnd, NewStart: s.NewStart, NewEnd: s.NewEnd}
			}
		}
		c.initWhitespaceDisplay()
	}
	return c, nil
}

func (c *Comparison) initWhitespaceDisplay() {
	for i, s := range c.segments {
		if s.Kind == Unchanged || !isWhitespaceOnly(s.Text) {
			continue
		}
		if c.wsText == nil {
			c.wsText = make([]string, len(c.segments))
		}
		c.wsText[i] = formatWhitespaceMarkers(s.Text, s.Kind)
	}
}

func (c *Comparison) whitespaceDisplay(i int) string {
	if c != nil && i >= 0 && i < len(c.wsText) && c.wsText[i] != "" {
		return c.wsText[i]
	}
	if c != nil && i >= 0 && i < len(c.segments) {
		return formatWhitespaceMarkers(c.segments[i].Text, c.segments[i].Kind)
	}
	return ""
}

// formatWhitespaceMarkers turns pure ASCII whitespace/line-break runs into
// visible symbols (· space, → tab, ⏎ line break). Inserted line breaks retain
// a real trailing LF so subsequent text wraps to the next line.
func formatWhitespaceMarkers(text string, kind Kind) string {
	var b strings.Builder
	b.Grow(len(text) * 4)
	for i := 0; i < len(text); {
		switch text[i] {
		case ' ':
			b.WriteRune('·')
			i++
		case '\t':
			b.WriteRune('→')
			i++
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			b.WriteRune('⏎')
			if kind == Inserted {
				b.WriteByte('\n')
			}
		case '\n':
			i++
			b.WriteRune('⏎')
			if kind == Inserted {
				b.WriteByte('\n')
			}
		default:
			b.WriteByte(text[i])
			i++
		}
	}
	return b.String()
}

// refineWordSegments separates spaces and tabs from preceding words and
// punctuation within changed hunks so appending text after punctuation or
// changing whitespace into a line break preserves the unchanged prefix token.
func refineWordSegments(raw []textdiffcore.Segment) ([]Segment, bool) {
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
		if raw[i].Kind == textdiffcore.Equal {
			appendSeg(Unchanged, raw[i].Text)
			i++
			continue
		}
		var delBuf, insBuf strings.Builder
		for i < len(raw) && raw[i].Kind != textdiffcore.Equal {
			if raw[i].Kind == textdiffcore.Delete {
				delBuf.WriteString(raw[i].Text)
			} else {
				insBuf.WriteString(raw[i].Text)
			}
			i++
		}
		delText, insText := delBuf.String(), insBuf.String()
		if delText == "" || insText == "" {
			appendSeg(Deleted, delText)
			appendSeg(Inserted, insText)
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
	return out, coarse
}

func refineChangedPair(delText, insText string) ([]Segment, bool) {
	a := wordTokens(delText)
	b := wordTokens(insText)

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
		out = append(out, Segment{Kind: Unchanged, Text: prefixBuf.String()})
	}
	switch {
	case len(a) == 0 && len(b) == 0:
	case len(a) == 0:
		out = append(out, Segment{Kind: Inserted, Text: strings.Join(b, "")})
	case len(b) == 0:
		out = append(out, Segment{Kind: Deleted, Text: strings.Join(a, "")})
	case len(a)+len(b) > 8192 || int64(len(a))*int64(len(b)) > 1<<20:
		coarse = true
		out = append(out, Segment{Kind: Deleted, Text: strings.Join(a, "")}, Segment{Kind: Inserted, Text: strings.Join(b, "")})
	default:
		ids := make(map[string]rune, len(a)+len(b))
		texts := []string{""}
		encode := func(tokens []string) []rune {
			encoded := make([]rune, len(tokens))
			for i, tok := range tokens {
				id, ok := ids[tok]
				if !ok {
					id = rune(len(texts))
					texts = append(texts, tok)
					ids[tok] = id
				}
				encoded[i] = id
			}
			return encoded
		}
		dmp := diffmatchpatch.New()
		dmp.DiffTimeout = 0
		ops := dmp.DiffMainRunes(encode(a), encode(b), false)
		middle := make([]Segment, 0, len(ops))
		for _, op := range ops {
			var buf strings.Builder
			for _, id := range op.Text {
				buf.WriteString(texts[id])
			}
			kind := Unchanged
			if op.Type == diffmatchpatch.DiffDelete {
				kind = Deleted
			} else if op.Type == diffmatchpatch.DiffInsert {
				kind = Inserted
			}
			middle = append(middle, Segment{Kind: kind, Text: buf.String()})
		}
		out = append(out, collapseSandwichedSpace(middle)...)
	}
	if len(suffixTokens) > 0 {
		out = append(out, Segment{Kind: Unchanged, Text: strings.Join(suffixTokens, "")})
	}
	return out, coarse
}

// wordTokens splits text into non-CJK word runs and individual Unicode grapheme
// clusters without merging spaces or tabs onto the preceding token.
func wordTokens(text string) []string {
	var seg segmenter.Segmenter
	seg.InitWithString(text)
	it := seg.GraphemeIterator()
	var out []string
	start, end := 0, 0
	inWord := false
	for it.Next() {
		g := it.Grapheme()
		r := g.Text[0]
		word := (unicode.IsLetter(r) || unicode.IsNumber(r)) &&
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
			out = append(out, text[start:end])
		}
	}
	if inWord {
		out = append(out, text[start:end])
	}
	return out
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
		if segs[i].Kind == Unchanged {
			groups = append(groups, group{unchanged: true, text: segs[i].Text})
			i++
			continue
		}
		var delBuf, insBuf strings.Builder
		hasText := false
		for i < len(segs) && segs[i].Kind != Unchanged {
			if segs[i].Kind == Deleted {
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
			out = append(out, Segment{Kind: Unchanged, Text: g.text})
			continue
		}
		if g.del != "" {
			out = append(out, Segment{Kind: Deleted, Text: g.del})
		}
		if g.ins != "" {
			out = append(out, Segment{Kind: Inserted, Text: g.ins})
		}
	}
	return out
}

// shiftTrailingPunctuationInsertions shifts an insertion like
// Unchanged("end") + Inserted(". Next") + Unchanged(".") to
// Unchanged("end.") + Inserted(" Next.") so appended sentences keep the
// original sentence-ending punctuation unchanged without splitting a grapheme
// cluster (such as punctuation followed by a combining mark).
func shiftTrailingPunctuationInsertions(segs []Segment) []Segment {
	for i := 1; i+1 < len(segs); i++ {
		if segs[i].Kind != Inserted || segs[i-1].Kind != Unchanged || segs[i+1].Kind != Unchanged {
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
		if segs[i].Kind != Inserted {
			oldAt += n
		}
		if segs[i].Kind != Deleted {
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

// Original returns the original input verbatim, including whitespace.
func (c *Comparison) Original() string { return c.original }

// Replacement returns the replacement input verbatim, including whitespace.
func (c *Comparison) Replacement() string { return c.replacement }

// Segments returns a detached, ordered copy of the comparison's segments.
func (c *Comparison) Segments() []Segment { return slices.Clone(c.segments) }

// Coarse reports whether the changed region exceeded the fine-comparison budget.
func (c *Comparison) Coarse() bool { return c.coarse }
