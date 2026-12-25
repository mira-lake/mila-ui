package messagenavcore

import (
	"bytes"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	maxTextScratchRunes = 4096
	maxTextScratchBytes = 8192
)

func normalizeQuery(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// QueryRound extracts an exact turn number from a normalized search query.
func QueryRound(query string) (int, bool) {
	s := strings.TrimPrefix(query, "#")
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == '+' {
		s = s[1:]
		if len(s) == 0 {
			return 0, false
		}
	}
	n := 0
	for i := range len(s) {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int(c - '0')
		if n > (math.MaxInt-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	return n, n > 0
}

// MatchesEntry reports whether an anchor satisfies the current directory filters.
func MatchesEntry(e Entry, query string, numbered, chapters, excludeReverted bool) bool {
	if excludeReverted && e.Reverted {
		return false
	}
	if chapters && e.Kind != KindChapter {
		return false
	}
	if numbered {
		if round, numeric := QueryRound(query); numeric {
			return e.Round == round
		}
	}
	if query != "" {
		return strings.Contains(strings.ToLower(e.Label+"\n"+e.Detail+"\n"+e.Meta), query)
	}
	return true
}

// A host can overwrite any entry between builds, including in the same slice.
// Keep a value snapshot and invalidate a row's search text only when one of its
// three searchable fields changes.
type directorySource struct {
	entries []Entry
	folded  []string
}

func (s *directorySource) update(entries EntryCatalog) bool {
	n := 0
	if entries != nil {
		n = entries.EntryCount()
	}
	changed := len(s.entries) != n
	if changed {
		s.entries = resizeEntries(s.entries, n)
		if s.folded != nil {
			s.folded = resizeStrings(s.folded, n)
		}
	}
	for i := range n {
		old := &s.entries[i]
		next := entries.EntryAt(i)
		if *old == next {
			continue
		}
		if s.folded != nil && (old.Label != next.Label || old.Detail != next.Detail || old.Meta != next.Meta) {
			s.folded[i] = ""
		}
		*old = next
		changed = true
	}
	return changed
}

func resizeEntries(rows []Entry, n int) []Entry {
	switch {
	case n > cap(rows):
		next := make([]Entry, n, max(n, cap(rows)*2))
		copy(next, rows)
		return next
	case n > len(rows):
		return rows[:n]
	case cap(rows)/2 > n:
		next := make([]Entry, n)
		copy(next, rows[:n])
		return next
	default:
		clear(rows[n:])
		return rows[:n]
	}
}

func resizeStrings(rows []string, n int) []string {
	switch {
	case n > cap(rows):
		next := make([]string, n, max(n, cap(rows)*2))
		copy(next, rows)
		return next
	case n > len(rows):
		return rows[:n]
	case cap(rows)/2 > n:
		next := make([]string, n)
		copy(next, rows[:n])
		return next
	default:
		clear(rows[n:])
		return rows[:n]
	}
}

func resizeInts(rows []int, n int) []int {
	switch {
	case n > cap(rows):
		next := make([]int, n, max(n, cap(rows)*2))
		copy(next, rows)
		return next
	case n > len(rows):
		return rows[:n]
	case cap(rows)/2 > n:
		next := make([]int, n)
		copy(next, rows[:n])
		return next
	default:
		clear(rows[n:])
		return rows[:n]
	}
}

func (s *directorySource) contains(i int, query string) bool {
	if s.folded == nil {
		s.folded = make([]string, len(s.entries))
	}
	if s.folded[i] == "" {
		e := &s.entries[i]
		s.folded[i] = strings.ToLower(e.Label + "\n" + e.Detail + "\n" + e.Meta)
	}
	return strings.Contains(s.folded[i], query)
}

// DirectoryProjection caches a value snapshot and matching source indices for
// literal case-insensitive, round-number, and chapter-only directory filtering.
// When filtering is active, DirectoryProjection implements EntryCatalog over
// its build-time snapshot so displayed identities stay consistent even if the
// host mutates its slice between build and event dispatch.
type DirectoryProjection struct {
	source             directorySource
	matchIndices       []int
	query              string
	numbered, chapters bool
	maxRound           int
}

// EntryCount returns the number of projected matching entries in the build
// snapshot.
func (p *DirectoryProjection) EntryCount() int {
	if p == nil {
		return 0
	}
	return len(p.matchIndices)
}

// EntryAt returns the snapshot entry at projected position i.
func (p *DirectoryProjection) EntryAt(i int) Entry {
	return p.source.entries[p.matchIndices[i]]
}

// Reset drops all cached snapshots, folded strings, and match indices.
func (p *DirectoryProjection) Reset() {
	if p == nil {
		return
	}
	*p = DirectoryProjection{}
}

// Apply projects entries under query, numbered round matching, and chapter-only
// filtering. When filtered is false, callers should read entries directly
// without indirection; when filtered is true, callers read projected snapshot
// entries via EntryCount and EntryAt.
func (p *DirectoryProjection) Apply(entries EntryCatalog, query string, numbered, chapters bool) (filtered bool, maxRound int) {
	if entries == nil || entries.EntryCount() == 0 {
		*p = DirectoryProjection{}
		return false, 0
	}
	n := entries.EntryCount()
	if query == "" && !chapters {
		*p = DirectoryProjection{}
		if numbered {
			for i := range n {
				maxRound = max(maxRound, entries.EntryAt(i).Round)
			}
		}
		return false, maxRound
	}
	if query == "" {
		p.source.folded = nil
	}
	if !p.source.update(entries) && p.query == query && p.numbered == numbered && p.chapters == chapters {
		return true, p.maxRound
	}
	p.query, p.numbered, p.chapters = query, numbered, chapters
	if cap(p.matchIndices)/2 > n {
		p.matchIndices = nil
	}
	matches := p.matchIndices[:0]
	p.maxRound = 0
	round, numeric := QueryRound(query)
	for i := range p.source.entries {
		e := &p.source.entries[i]
		switch {
		case chapters && e.Kind != KindChapter:
			continue
		case numbered && numeric:
			if e.Round != round {
				continue
			}
		case query != "" && !p.source.contains(i, query):
			continue
		}
		matches = append(matches, i)
		p.maxRound = max(p.maxRound, e.Round)
	}
	p.matchIndices = matches
	return true, p.maxRound
}

func containsLowerFast(text, lowerQuery string) bool {
	if strings.Contains(text, lowerQuery) {
		return true
	}
	return kernelbase.ContainsLower(text, lowerQuery)
}

// SourceText chooses Detail over Label when a non-empty search query matches
// only the detail text.
func SourceText(label, detail, query string) string {
	if query != "" && !containsLowerFast(label, query) && containsLowerFast(detail, query) {
		return detail
	}
	return label
}

// HighlightSpan locates one contiguous byte range [Start, End) in the displayed
// text and indicates whether it matched the active query.
type HighlightSpan = kernelbase.HighlightSpan

// TextScratch holds reusable per-frame buffers for linear-time Unicode-safe
// excerpt and highlight span computation. Oversized inputs use temporary
// buffers for that call only and never pin large backing arrays on State.
type TextScratch struct {
	foldedBytes   []byte
	foldedOffsets []int
	origOffsets   []int
	needleBytes   []byte
	spans         []HighlightSpan
}

// Reset drops all retained text scratch buffers.
func (ts *TextScratch) Reset() {
	if ts == nil {
		return
	}
	*ts = TextScratch{}
}

func (ts *TextScratch) foldText(text, query string) (foldedBytes []byte, foldedOffsets, origOffsets []int, needleBytes []byte) {
	reuseText := ts != nil && len(text) <= maxTextScratchBytes
	if reuseText {
		if cap(ts.foldedBytes) <= maxTextScratchBytes {
			foldedBytes = ts.foldedBytes[:0]
		}
		if cap(ts.foldedOffsets) <= maxTextScratchRunes+1 {
			foldedOffsets = ts.foldedOffsets[:0]
		}
		if cap(ts.origOffsets) <= maxTextScratchRunes+1 {
			origOffsets = ts.origOffsets[:0]
		}
	}
	reuseQuery := ts != nil && len(query) <= maxTextScratchBytes
	if reuseQuery && cap(ts.needleBytes) <= maxTextScratchBytes {
		needleBytes = ts.needleBytes[:0]
	}

	for origByte, r := range text {
		foldedOffsets = append(foldedOffsets, len(foldedBytes))
		origOffsets = append(origOffsets, origByte)
		foldedBytes = utf8.AppendRune(foldedBytes, unicode.ToLower(r))
	}
	foldedOffsets = append(foldedOffsets, len(foldedBytes))
	origOffsets = append(origOffsets, len(text))

	for _, r := range query {
		needleBytes = utf8.AppendRune(needleBytes, unicode.ToLower(r))
	}

	if ts != nil {
		if reuseText && cap(foldedBytes) <= maxTextScratchBytes && cap(foldedOffsets) <= maxTextScratchRunes+1 && cap(origOffsets) <= maxTextScratchRunes+1 {
			ts.foldedBytes = foldedBytes
			ts.foldedOffsets = foldedOffsets
			ts.origOffsets = origOffsets
		}
		if reuseQuery && cap(needleBytes) <= maxTextScratchBytes {
			ts.needleBytes = needleBytes
		}
	}
	return foldedBytes, foldedOffsets, origOffsets, needleBytes
}

func allocSpans(ts *TextScratch, textLen int) (spans []HighlightSpan, keep bool) {
	if ts != nil && textLen <= maxTextScratchBytes && cap(ts.spans) <= maxTextScratchRunes {
		return ts.spans[:0], true
	}
	return nil, false
}

func storeSpans(ts *TextScratch, spans []HighlightSpan, keep bool) {
	if ts != nil && keep && cap(spans) <= maxTextScratchRunes {
		ts.spans = spans
	}
}

// HighlightSpans partitions text into alternating unmatched and matched UTF-8
// byte spans for query in linear time. Rune offsets avoid slicing UTF-8 using
// offsets into a lowercased byte string, whose encoding length can differ from
// the original (for example İ and K).
func HighlightSpans(text, query string, scratch *TextScratch) []HighlightSpan {
	_, spans := matchSpans(text, query, false, scratch, nil)
	return spans
}

// ExcerptHighlightSpans trims leading context more than 8 runes ahead of the
// first case-insensitive match of query in text (prefixing an ellipsis when
// trimmed) and returns the displayed string together with its matched UTF-8
// byte spans in a single linear-time pass. Rune offsets avoid slicing UTF-8
// using offsets into a lowercased byte string, whose encoding length can differ
// from the original (for example İ and K).
func ExcerptHighlightSpans(text, query string, scratch *TextScratch) (string, []HighlightSpan) {
	return matchSpans(text, query, true, scratch, nil)
}

// ExcerptHighlightSpansFit behaves like ExcerptHighlightSpans, but keeps text
// untrimmed from byte 0 whenever fits reports that the prefix through the first
// match (plus trailing ellipsis when tail text follows) fits within the display
// space. When the untrimmed prefix overflows, it trims leading runes ahead of
// the first match (prefixing "…") and keeps up to 8 leading runes that satisfy
// fits; if even "…" plus the first match overflows, it omits the leading
// ellipsis and starts at the match itself so the ellipsis never squeezes out
// the match. A nil fits callback uses the fixed 8-rune rule.
func ExcerptHighlightSpansFit(
	text, query string,
	scratch *TextScratch,
	fits func(prefixEllipsis bool, lead, match string, hasTail bool) bool,
) (string, []HighlightSpan) {
	return matchSpans(text, query, true, scratch, fits)
}

const excerptLeadRunes = 8

func chooseExcerptTrim(
	text string,
	origOffsets []int,
	rStart, rEnd int,
	fits func(prefixEllipsis bool, lead, match string, hasTail bool) bool,
) (trimRune int, prefixEllipsis bool) {
	if rStart <= 0 {
		return 0, false
	}
	if fits == nil {
		trim := max(0, rStart-excerptLeadRunes)
		return trim, trim > 0
	}
	matchStart, matchEnd := origOffsets[rStart], origOffsets[rEnd]
	match := text[matchStart:matchEnd]
	hasTail := matchEnd < len(text)
	if fits(false, text[:matchStart], match, hasTail) {
		return 0, false
	}
	maxLead := min(rStart-1, excerptLeadRunes)
	if fits(true, text[origOffsets[rStart-maxLead]:matchStart], match, hasTail) {
		return rStart - maxLead, true
	}
	lo, hi, bestLead := 0, maxLead-1, -1
	for lo <= hi {
		mid := (lo + hi) / 2
		if fits(true, text[origOffsets[rStart-mid]:matchStart], match, hasTail) {
			bestLead = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if bestLead < 0 {
		return rStart, false
	}
	return rStart - bestLead, true
}

func matchSpans(
	text, query string,
	excerpt bool,
	scratch *TextScratch,
	fits func(prefixEllipsis bool, lead, match string, hasTail bool) bool,
) (string, []HighlightSpan) {
	spans, keepSpans := allocSpans(scratch, len(text))
	if text == "" {
		storeSpans(scratch, spans, keepSpans)
		return "", nil
	}
	if query == "" {
		spans = append(spans, HighlightSpan{Start: 0, End: len(text), Matched: false})
		storeSpans(scratch, spans, keepSpans)
		return text, spans
	}

	foldedBytes, foldedOffsets, origOffsets, needleBytes := scratch.foldText(text, query)
	if len(needleBytes) == 0 || len(needleBytes) > len(foldedBytes) {
		spans = append(spans, HighlightSpan{Start: 0, End: len(text), Matched: false})
		storeSpans(scratch, spans, keepSpans)
		return text, spans
	}

	fStart := bytes.Index(foldedBytes, needleBytes)
	if fStart < 0 {
		spans = append(spans, HighlightSpan{Start: 0, End: len(text), Matched: false})
		storeSpans(scratch, spans, keepSpans)
		return text, spans
	}

	rStart := sort.SearchInts(foldedOffsets, fStart)
	fEnd := fStart + len(needleBytes)
	rEnd := rStart + sort.SearchInts(foldedOffsets[rStart:], fEnd)

	displayText := text
	cutByte := 0
	prefixLen := 0
	if excerpt {
		trimRune, addEllipsis := chooseExcerptTrim(text, origOffsets, rStart, rEnd, fits)
		if trimRune > 0 {
			cutByte = origOffsets[trimRune]
			if addEllipsis {
				displayText = "…" + text[cutByte:]
				prefixLen = len("…")
			} else {
				displayText = text[cutByte:]
			}
		}
	}

	firstStart := origOffsets[rStart] - cutByte + prefixLen
	firstEnd := origOffsets[rEnd] - cutByte + prefixLen
	if firstStart > 0 {
		spans = append(spans, HighlightSpan{Start: 0, End: firstStart, Matched: false})
	}
	spans = append(spans, HighlightSpan{Start: firstStart, End: firstEnd, Matched: true})

	fPos := fEnd
	rPos := rEnd
	for fPos < len(foldedBytes) {
		rel := bytes.Index(foldedBytes[fPos:], needleBytes)
		if rel < 0 {
			break
		}
		nextFStart := fPos + rel
		nextFEnd := nextFStart + len(needleBytes)
		nextRStart := rPos + sort.SearchInts(foldedOffsets[rPos:], nextFStart)
		nextREnd := nextRStart + sort.SearchInts(foldedOffsets[nextRStart:], nextFEnd)

		if nextRStart > rPos {
			spans = append(spans, HighlightSpan{
				Start:   origOffsets[rPos] - cutByte + prefixLen,
				End:     origOffsets[nextRStart] - cutByte + prefixLen,
				Matched: false,
			})
		}
		spans = append(spans, HighlightSpan{
			Start:   origOffsets[nextRStart] - cutByte + prefixLen,
			End:     origOffsets[nextREnd] - cutByte + prefixLen,
			Matched: true,
		})
		fPos = nextFEnd
		rPos = nextREnd
	}
	if rPos < len(origOffsets)-1 {
		spans = append(spans, HighlightSpan{
			Start:   origOffsets[rPos] - cutByte + prefixLen,
			End:     len(displayText),
			Matched: false,
		})
	}

	storeSpans(scratch, spans, keepSpans)
	return displayText, spans
}
